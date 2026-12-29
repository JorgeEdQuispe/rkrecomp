package main

import (
	"image"
	"sort"
	"strings"

	"rakion/internal/rkassets"
)

// Use the same bounded working grid for the catalogue, tessellator and
// runtime height field. Sample texel areas rather than aliasing fine paint.
func reviewSize(bounds image.Rectangle) image.Point {
	w, h := bounds.Dx(), bounds.Dy()
	scale := max(128, w, h)
	return image.Pt(max(1, w*128/scale), max(1, h*128/scale))
}

func sampleAtlas(src *image.NRGBA, size image.Point) *image.Gray {
	out := image.NewGray(image.Rectangle{Max: size})
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			var sum, n int
			for j := y * src.Rect.Dy() / size.Y; j < max(y*src.Rect.Dy()/size.Y+1, (y+1)*src.Rect.Dy()/size.Y); j++ {
				for i := x * src.Rect.Dx() / size.X; i < max(x*src.Rect.Dx()/size.X+1, (x+1)*src.Rect.Dx()/size.X); i++ {
					c := src.NRGBAAt(src.Rect.Min.X+i, src.Rect.Min.Y+j)
					sum += (54*int(c.R) + 183*int(c.G) + 19*int(c.B)) >> 8
					n++
				}
			}
			out.Pix[y*out.Stride+x] = byte(sum / n)
		}
	}
	return out
}

// Rasterise actual first-LOD UV triangles. Empty atlas space, even a bright
// painted border just outside an island, is not part of the equipment.
func markSurface(mask *image.Gray, m *rkassets.Mesh, s rkassets.Surface) {
	if s.UVMap < 0 || s.UVMap >= len(m.UVMaps) {
		return
	}
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	uv := m.UVMaps[s.UVMap]
	for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
		a, b, c := uv[tri[0]], uv[tri[1]], uv[tri[2]]
		x0, y0 := a[0]*float32(w), a[1]*float32(h)
		x1, y1 := b[0]*float32(w), b[1]*float32(h)
		x2, y2 := c[0]*float32(w), c[1]*float32(h)
		area := (x1-x0)*(y2-y0) - (y1-y0)*(x2-x0)
		if abs32(area) < 1e-7 {
			continue
		}
		for y := max(0, int(min(y0, y1, y2))); y <= min(h-1, int(max(y0, y1, y2))); y++ {
			for x := max(0, int(min(x0, x1, x2))); x <= min(w-1, int(max(x0, x1, x2))); x++ {
				u, v := float32(x)+.5-x0, float32(y)+.5-y0
				p, q := (u*(y2-y0)-v*(x2-x0))/area, ((x1-x0)*v-(y1-y0)*u)/area
				if p >= 0 && q >= 0 && p+q <= 1 {
					mask.Pix[y*mask.Stride+x] = 255
				}
			}
		}
	}
}

func physicalSurface(s rkassets.SurfaceVisibility) bool {
	return (s.Alpha == rkassets.Opaque || s.Alpha == rkassets.Cutout) && s.Transparency == 0
}

func maskCutouts(mask *image.Gray, src *image.NRGBA) {
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if src.NRGBAAt(src.Rect.Min.X+x*src.Rect.Dx()/w, src.Rect.Min.Y+y*src.Rect.Dy()/h).A < 128 {
				mask.Pix[y*mask.Stride+x] = 0
			}
		}
	}
}

func occupiedAtlas(parts []rkassets.CostumePart, ref string, override *image.NRGBA, size image.Point) *image.Gray {
	mask := image.NewGray(image.Rectangle{Max: size})
	for _, part := range parts {
		if part.TextureOverrides[ref] != override {
			continue
		}
		for _, s := range part.Mesh.Surfaces {
			if physicalSurface(s.Visibility) && part.Textures[strings.ToLower(s.Texture)] == ref {
				markSurface(mask, part.Mesh, s)
			}
		}
	}
	return mask
}

func findRidges(luma, mask *image.Gray, rigidity func(float32, float32) float32) [][4]int {
	type match struct {
		ridge [4]int
		score float64
	}
	var matches []match
	w, h := luma.Rect.Dx(), luma.Rect.Dy()
	for y := 6; y < h-6; y++ {
		for x := 6; x < w-6; x++ {
			if mask.GrayAt(x, y).Y == 0 || rigidity(float32(x)/float32(w), float32(y)/float32(h)) < .50 {
				continue
			}
			for _, d := range [...][2]int{{1, 0}, {0, 1}, {1, 1}, {-1, 1}} {
				dx, dy := d[0], d[1]
				var contrast [2]int
				for k := -3; k <= 3; k++ {
					a, b := x+k*dx, y+k*dy
					if mask.GrayAt(a+2*dy, b-2*dx).Y == 0 || mask.GrayAt(a-2*dy, b+2*dx).Y == 0 {
						contrast = [2]int{}
						break
					}
					mid := int(luma.GrayAt(a, b).Y)
					left, right := int(luma.GrayAt(a+2*dy, b-2*dx).Y), int(luma.GrayAt(a-2*dy, b+2*dx).Y)
					// A bright crest with a darker neighbour on *both* sides
					// is stronger evidence than a single colour boundary.
					contrast[0] += min(mid-left, mid-right)
					contrast[1] += left - right
				}
				if contrast[0] < 7*13 {
					continue
				}
				if contrast[1] < 0 {
					dx, dy = -dx, -dy
				}
				matches = append(matches, match{[4]int{x, y, dx, dy}, float64(contrast[0])})
			}
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	var ridges [][4]int
	for _, m := range matches {
		near := false
		for _, r := range ridges {
			if absInt(r[0]-m.ridge[0]) < 11 && absInt(r[1]-m.ridge[1]) < 11 {
				near = true
				break
			}
		}
		if !near {
			ridges = append(ridges, m.ridge)
		}
		if len(ridges) == 8 {
			break
		}
	}
	return ridges
}

// Full-surface low relief, independent of detected plate edges. Suppress
// baked light gradients with a local mean and fade toward empty UV space.
func baseRelief(src *image.NRGBA, mask *image.Gray) *image.Gray {
	luma := sampleAtlas(src, mask.Rect.Size())
	out := image.NewGray(luma.Rect)
	w, h := luma.Rect.Dx(), luma.Rect.Dy()
	for y := 2; y < h-2; y++ {
		for x := 2; x < w-2; x++ {
			k := y*luma.Stride + x
			if mask.Pix[k] == 0 {
				continue
			}
			var around, count int
			for _, o := range [...]int{-2, 2, -2 * w, 2 * w, -1, 1, -w, w} {
				if mask.Pix[k+o] != 0 {
					around += int(luma.Pix[k+o])
					count++
				}
			}
			if count < 7 {
				continue
			}
			relief := min(1, max(0, .30+float32(int(luma.Pix[k])-around/count)/85))
			out.Pix[k] = byte(relief * 113 * float32(count-6) / 2)
		}
	}
	return out
}

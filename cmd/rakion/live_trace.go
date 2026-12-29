package main

import (
	"image"
	"image/color"
	"math"
	"slices"
)

// Reduce the paint once, keeping the original GPU albedo at full resolution.
// Use a box average when reducing and nearest sampling for small replacements.
func reliefPaint(src *image.NRGBA, size image.Point) *image.NRGBA {
	dst := image.NewNRGBA(image.Rectangle{Max: size})
	for y := 0; y < size.Y; y++ {
		top := y * src.Rect.Dy() / size.Y
		bottom := max(top+1, (y+1)*src.Rect.Dy()/size.Y)
		for x := 0; x < size.X; x++ {
			left := x * src.Rect.Dx() / size.X
			right := max(left+1, (x+1)*src.Rect.Dx()/size.X)
			var r, g, b, a, n uint64
			for sy := top; sy < bottom; sy++ {
				for sx := left; sx < right; sx++ {
					c := src.NRGBAAt(src.Rect.Min.X+sx, src.Rect.Min.Y+sy)
					r += uint64(c.R) * uint64(c.A)
					g += uint64(c.G) * uint64(c.A)
					b += uint64(c.B) * uint64(c.A)
					a += uint64(c.A)
					n++
				}
			}
			if a > 0 {
				dst.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / n)})
			}
		}
	}
	return dst
}

// Marching squares: edges numbered clockwise (top, right, bottom, left).
// Keep diagonally touching islands separate. Segment endpoints are in the
// doubled raster grid, so no rounding is needed to find their intersections.
var contourEdges = [16][]int{
	1: {3, 0}, 2: {0, 1}, 3: {3, 1}, 4: {1, 2}, 5: {3, 0, 1, 2}, 6: {0, 2}, 7: {3, 2},
	8: {2, 3}, 9: {2, 0}, 10: {0, 1, 2, 3}, 11: {1, 2}, 12: {1, 3}, 13: {0, 1}, 14: {3, 0},
}

func liveVectorLayer(src *image.NRGBA, mask *image.Gray) *image.RGBA {
	labels, luma := traceLabels(src, mask)
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	// Drop specks smaller than five texels, as the offline curve fitter does.
	seen := make([]bool, len(labels))
	var island []int
	for i, id := range labels {
		if id == 0 || seen[i] {
			continue
		}
		island = append(island[:0], i)
		seen[i] = true
		for j := 0; j < len(island); j++ {
			p := island[j]
			x, y := p%w, p/w
			for _, d := range [...]image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				q := image.Pt(x+d.X, y+d.Y)
				if !q.In(mask.Rect) {
					continue
				}
				k := q.Y*w + q.X
				if !seen[k] && labels[k] == id {
					island = append(island, k)
					seen[k] = true
				}
			}
		}
		if len(island) <= 4 {
			for _, p := range island {
				labels[p] = 0
			}
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2*w, 2*h))
	covered := false
	for id := byte(1); id <= compactHighlight; id++ {
		sum, count := 0, 0
		for i, c := range labels {
			if c == id {
				sum += int(luma[i])
				count++
			}
		}
		if count == 0 {
			continue
		}
		rows := make([][]float64, 2*h)
		at := func(x, y int) int {
			if x >= 0 && y >= 0 && x < w && y < h && labels[y*w+x] == id {
				return 1
			}
			return 0
		}
		for y := -1; y < h; y++ {
			for x := -1; x < w; x++ {
				edges := contourEdges[at(x, y)|at(x+1, y)<<1|at(x+1, y+1)<<2|at(x, y+1)<<3]
				mx, my := 2*x+2, 2*y+2
				mid := [4]image.Point{{mx, my - 1}, {mx + 1, my}, {mx, my + 1}, {mx - 1, my}}
				for j := 0; j < len(edges); j += 2 {
					a, b := mid[edges[j]], mid[edges[j+1]]
					if a.Y > b.Y {
						a, b = b, a
					}
					for row := max(0, a.Y); row < min(len(rows), b.Y); row++ {
						t := (float64(row-a.Y) + .5) / float64(b.Y-a.Y)
						rows[row] = append(rows[row], float64(a.X)+t*float64(b.X-a.X))
					}
				}
			}
		}
		height := uint8(traceHeight(id, sum, count))
		for y, crossings := range rows {
			slices.Sort(crossings)
			for i := 1; i < len(crossings); i += 2 {
				for x := max(0, int(math.Ceil(crossings[i-1]-.5))); x < min(2*w, int(math.Ceil(crossings[i]-.5))); x++ {
					dst.SetRGBA(x, y, color.RGBA{height, height, height, 255})
					covered = true
				}
			}
		}
	}
	// Feather coverage and premultiplied height together for a rounded lip.
	if !covered {
		return nil
	}
	return blurContour(blurContour(dst, true), false)
}

func blurContour(src *image.RGBA, horizontal bool) *image.RGBA {
	dst := image.NewRGBA(src.Rect)
	for y := 0; y < src.Rect.Dy(); y++ {
		for x := 0; x < src.Rect.Dx(); x++ {
			var h, a int
			for k, weight := range [...]int{1, 4, 6, 4, 1} {
				u, v := x, y
				if horizontal {
					u += k - 2
				} else {
					v += k - 2
				}
				p := src.RGBAAt(u, v)
				h += weight * int(p.R)
				a += weight * int(p.A)
			}
			value := uint8((h + 8) / 16)
			dst.SetRGBA(x, y, color.RGBA{value, value, value, uint8((a + 8) / 16)})
		}
	}
	return dst
}

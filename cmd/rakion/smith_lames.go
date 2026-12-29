package main

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"rakion/internal/rkassets"
)

const smithLameAtlas = "modelssv/players/blacksmith/standard/01_body/body_08/blacksmith_body.tex"

// Lower edges traced on the original 512x256 body atlas, in texels. The
// left and right halves of the back use the same UV island. Paint highlights,
// buckles and cloth are deliberately absent from this height field.
var lameEdges = [][][2]float32{
	{{105, 61}, {119, 64}, {133, 68}, {145, 75}, {153, 81}, {160, 88}},
	{{123, 65}, {132, 76}, {140, 80}, {150, 84}, {160, 94}},
	{{134, 79}, {140, 89}, {150, 93}, {160, 102}},
	{{135, 104}, {142, 108}, {151, 114}, {160, 121}},
	{{139, 121}, {146, 125}, {153, 130}, {160, 136}},
	{{139, 136}, {146, 140}, {153, 145}, {160, 151}},
	{{139, 153}, {146, 157}, {153, 161}, {160, 165}},
}

func smithLameHeightMap() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, 512, 256))
	for row, edge := range lameEdges {
		for x := int(edge[0][0]); x < int(edge[len(edge)-1][0]); x++ {
			u := float32(x) + .5
			i := 1
			for edge[i][0] < u {
				i++
			}
			a, b := edge[i-1], edge[i]
			line := a[1] + (u-a[0])*(b[1]-a[1])/(b[0]-a[0])
			end := min(1, (u-edge[0][0])/3)
			for y := int(line) - 11; y <= int(line)+2; y++ {
				// A gradual rise across the plate and a steep return at its lip.
				d := line - (float32(y) + .5)
				h := max(0, min(1-d/11, (d+2)/3))
				h = h * h * (3 - 2*h)
				if row < 3 {
					h *= .70 // the narrow gold trims sit closer to the plate
				}
				k := y*img.Stride + x
				img.Pix[k] = max(img.Pix[k], byte(255*h*end))
			}
		}
	}
	// Also store the signed height gradients per atlas texel. Filtering
	// these channels lets narrow bevels soften naturally in the distance.
	return img
}

func packPlateHeight(img *image.Gray, radius int, surfaces smithSurfaceMap, contact *garmentContact) *image.NRGBA {
	result := image.NewNRGBA(img.Bounds())
	// Attenuate the composed field before differentiating: the mesh, the
	// shadow and the bevel normal must all see the same cloth/plate boundary.
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			m := surfaces.response(x, y, img.Rect.Size())
			k := y*img.Stride + x
			if contact == nil {
				img.Pix[k] = byte(float32(img.Pix[k]) * m.depth)
			}
			result.SetNRGBA(x, y, color.NRGBA{0, 128, 128, byte(255 * m.gloss)})
		}
	}
	region := img.Bounds().Inset(1)
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			k := y*img.Stride + x
			r := radius
			if contact != nil {
				d := contact.distance.Pix[k]
				if d == 0 {
					continue
				} // smooth bare skin beside the bevel
				// Resolve narrow ties without sharpening the rest of the atlas.
				r = min(radius, 1+int(d)/24)
			}
			if x < r || y < r || x+r >= img.Rect.Dx() || y+r >= img.Rect.Dy() {
				continue
			}
			dx := (int(img.Pix[k+r]) - int(img.Pix[k-r])) / r
			dy := (int(img.Pix[k+r*img.Stride]) - int(img.Pix[k-r*img.Stride])) / r
			i := result.PixOffset(x, y)
			result.Pix[i], result.Pix[i+1], result.Pix[i+2] = img.Pix[k], uint8(max(0, min(255, 128+dx))), uint8(max(0, min(255, 128+dy)))
		}
	}
	return result
}

// Sample the whole worn surface, with shorter edges near detected ridges.
// The decision uses both endpoints, so neighbours agree on a shared edge.
// Record the midpoint parents: interpolating *after* skinning keeps every
// inserted point on its posed triangle even when the spine bends.
func tessellateLames(part rkassets.CostumePart) (*rkassets.Mesh, [][2]int) {
	source := part.Mesh
	type region struct {
		bounds image.Rectangle
		step   float32
	}
	type patch struct {
		size    image.Point
		regions []region
		garment *garmentContact
	}
	patches := map[int]patch{}
	for i, surface := range source.Surfaces {
		ref := part.Textures[strings.ToLower(surface.Texture)]
		if surface.UVMap < 0 || surface.UVMap >= len(source.UVMaps) || playerFinish(ref, surface.Visibility) == paintedFinish {
			continue
		}
		if a, ok := playerCatalog[ref]; ok && a.Models > 0 {
			p := patch{size: a.Size}
			if load := garmentContacts[ref]; load != nil {
				p.garment = load()
			}
			if part.TextureOverrides[ref] == nil {
				for _, ridge := range a.Ridges {
					p.regions = append(p.regions, region{ridgeRegion(ridge), 2.5})
				}
				if ref == smithLameAtlas {
					p.regions = append(p.regions, region{image.Rect(26, 12, 41, 42), .625})
				}
				if layer := smithLayers[ref]; layer != nil {
					for _, bounds := range layer().regions {
						p.regions = append(p.regions, region{bounds, 2.5})
					}
				}
			}
			patches[i] = p
		}
	}
	if len(patches) == 0 {
		return source, nil
	}
	mesh := *source
	mesh.Positions = slices.Clone(source.Positions)
	mesh.Normals = slices.Clone(source.Normals)
	mesh.UVMaps = slices.Clone(source.UVMaps)
	for i := range mesh.UVMaps {
		mesh.UVMaps[i] = slices.Clone(mesh.UVMaps[i])
	}
	mesh.Surfaces = slices.Clone(source.Surfaces)
	mesh.Triangles = nil
	cache := make(map[[2]int]int)
	var parents [][2]int
	middle := func(a, b int) int {
		key := [2]int{min(a, b), max(a, b)}
		if i, ok := cache[key]; ok {
			return i
		}
		i := len(mesh.Positions)
		cache[key] = i
		parents = append(parents, key)
		mesh.Positions = append(mesh.Positions, mean3(mesh.Positions[a], mesh.Positions[b]))
		mesh.Normals = append(mesh.Normals, mean3(mesh.Normals[a], mesh.Normals[b]))
		for j, coords := range mesh.UVMaps {
			p, q := coords[a], coords[b]
			mesh.UVMaps[j] = append(coords, [2]float32{(p[0] + q[0]) * .5, (p[1] + q[1]) * .5})
		}
		return i
	}
	for i, s := range source.Surfaces {
		tris := source.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount]
		start := len(mesh.Triangles)
		if patch, ok := patches[i]; ok {
			w, h := float32(patch.size.X), float32(patch.size.Y)
			var split func([3]int)
			split = func(tri [3]int) {
				edge := -1
				longest := float32(0)
				for j, a := range tri {
					b := tri[(j+1)%3]
					p, q := mesh.UVMaps[s.UVMap][a], mesh.UVMaps[s.UVMap][b]
					// UV islands can magnify a tiny strip of metal to half
					// the atlas. Stop when the physical edge is smaller
					// than a bevel; the fragment normal still uses the full
					// height map. Use only edge quantities on shared edges.
					va, vb := mesh.Positions[a], mesh.Positions[b]
					ex, ey, ez := va[0]-vb[0], va[1]-vb[1], va[2]-vb[2]
					minEdge := float32(.045)
					step := float32(8)
					if patch.garment != nil && patch.garment.crosses(p, q) {
						minEdge = .007
						step = w / float32(patch.garment.distance.Rect.Dx())
					}
					if ex*ex+ey*ey+ez*ez < minEdge*minEdge {
						continue
					}
					for _, region := range patch.regions {
						r := region.bounds
						if min(p[0], q[0])*w <= float32(r.Max.X) && max(p[0], q[0])*w >= float32(r.Min.X) &&
							min(p[1], q[1])*h <= float32(r.Max.Y) && max(p[1], q[1])*h >= float32(r.Min.Y) {
							step = min(step, region.step)
						}
					}
					dx, dy := (p[0]-q[0])*w, (p[1]-q[1])*h
					if length := dx*dx + dy*dy; length > step*step && length > longest {
						longest, edge = length, j
					}
				}
				if edge == -1 {
					mesh.Triangles = append(mesh.Triangles, tri)
					return
				}
				a, b, c := tri[edge], tri[(edge+1)%3], tri[(edge+2)%3]
				m := middle(a, b)
				split([3]int{a, m, c})
				split([3]int{m, b, c})
			}
			for _, tri := range tris {
				split(tri)
			}
		} else {
			mesh.Triangles = append(mesh.Triangles, tris...)
		}
		mesh.Surfaces[i].FirstTriangle = start
		mesh.Surfaces[i].TriangleCount = len(mesh.Triangles) - start
	}
	return &mesh, parents
}

func mean3(a, b [3]float32) [3]float32 {
	return [3]float32{(a[0] + b[0]) * .5, (a[1] + b[1]) * .5, (a[2] + b[2]) * .5}
}

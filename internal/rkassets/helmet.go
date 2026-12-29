package rkassets

import "strings"

// Face and fringe use one Ninja_Head surface. Follow the welded v292 hair
// island from hair-only texels, including the UV seam at the ends of locks.
// The disconnected face island never becomes a second head in Chaos.
func ninjaHair(body CostumePart) CostumePart {
	m := body.Mesh
	type point = [3]float32
	links := map[point][]point{}
	hair := map[point]bool{}
	var queue []point
	for _, s := range m.Surfaces {
		if !strings.EqualFold(s.Texture, "ninja_head") {
			continue
		}
		for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
			for k, i := range tri {
				a, b := m.Positions[i], m.Positions[tri[(k+1)%3]]
				links[a] = append(links[a], b)
				links[b] = append(links[b], a)
				if m.UVMaps[s.UVMap][i][0] > .5 && !hair[a] {
					hair[a] = true
					queue = append(queue, a)
				}
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, b := range links[queue[i]] {
			if !hair[b] {
				hair[b] = true
				queue = append(queue, b)
			}
		}
	}
	body.Mesh = costumeSubmesh(m, func(s Surface, t [3]int) bool {
		return strings.EqualFold(s.Texture, "ninja_head") && hair[m.Positions[t[0]]]
	})
	body.Tint.A = 0 // the body dye does not dye the hair
	return body
}

// The full-face ninja mask was authored on the very same vertices as the
// bare face. Give the shell clearance around the cheeks and nose in socket
// space, keeping the authored eye line. The other masks use the same socket.
func fitNinjaMask(m *Mesh, socket bindMatrix) {
	inverse := socket.inverseRigid()
	for i, p := range m.Positions {
		v := inverse.point(p)
		v[0] *= 1.065
		v[2] = v[2]*1.065 - .002
		m.Positions[i] = socket.point(v)
		n := inverse.direction(m.Normals[i])
		n[0] /= 1.065
		n[2] /= 1.065
		m.Normals[i] = socket.direction(n)
	}
}

// The ninja has no separate Hair.SMC: face and fringe share the head
// surface. The face island ends at U=.374. Sweep the front locks back and
// up at the brow when a mask is worn, leaving the ears, crown and nape.
func tuckNinjaFringe(m *Mesh, socket bindMatrix) {
	inverse := socket.inverseRigid()
	moved := make([]bool, len(m.Positions))
	for _, s := range m.Surfaces {
		if !strings.EqualFold(s.Texture, "ninja_head") {
			continue
		}
		for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
			for _, i := range tri {
				if moved[i] || m.UVMaps[s.UVMap][i][0] < .374 {
					continue
				}
				moved[i] = true
				v := inverse.point(m.Positions[i])
				front := max(float32(0), min(1, (-v[2]-.016)/.061))
				brow := max(float32(0), min(1, (.093-v[1])/.060))
				v[1] += .023 * front * brow
				v[2] += .008 * front * brow
				m.Positions[i] = socket.point(v)
			}
		}
	}
}

// The v292 Chaos crest is a separate strip on the centreline, from
// the forehead to the nape (at most 11 mm either side in the bind pose).
// Omit its triangles under an equipped helmet. Keep the underlying
// scalp, face and vertex indices, including their animation weights.
func removeSmithHelmetCrest(m *Mesh) {
	omitCostumeFaces(m, func(_ Surface, tri [3]int) bool {
		for _, index := range tri {
			p := m.Positions[index]
			if p[0] < -.012 || p[0] > .012 || p[1] < 2.10 {
				return false
			}
		}
		return true
	})
}

func omitCostumeFaces(m *Mesh, omit func(Surface, [3]int) bool) {
	triangles := m.Triangles[:0]
	for i, surface := range m.Surfaces {
		first := len(triangles)
		for _, tri := range m.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
			if !omit(surface, tri) {
				triangles = append(triangles, tri)
			}
		}
		m.Surfaces[i].FirstTriangle = first
		m.Surfaces[i].TriangleCount = len(triangles) - first
	}
	m.Triangles = triangles
}

// The two separate scalp meshes are rigid attachments. Clip only their
// crown inside the Santa cap, in Helmet_D's local space. Moving the
// original hairline vertices would open a seam against the face and ears.
func hairUnderCap(src *Mesh, brim, slope float32) *Mesh {
	distance := func(v [3]float32) float32 { return v[1] - (brim + slope*v[2]) }
	dst := &Mesh{UVMaps: make([][][2]float32, len(src.UVMaps))}
	for _, surface := range src.Surfaces {
		first := len(dst.Triangles)
		for _, triangle := range src.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
			var polygon [4]int // a triangle cut by a plane has at most four corners
			n := 0
			add := func(a, b int, t float32) {
				v, w := src.Positions[a], src.Positions[b]
				polygon[n] = len(dst.Positions)
				n++
				for k := range v {
					v[k] += (w[k] - v[k]) * t
				}
				dst.Positions = append(dst.Positions, v)
				if len(src.Normals) > 0 {
					normal, end := src.Normals[a], src.Normals[b]
					for k := range normal {
						normal[k] += (end[k] - normal[k]) * t
					}
					dst.Normals = append(dst.Normals, normal)
				}
				for k, uv := range src.UVMaps {
					u, v := uv[a], uv[b]
					dst.UVMaps[k] = append(dst.UVMaps[k], [2]float32{u[0] + (v[0]-u[0])*t, u[1] + (v[1]-u[1])*t})
				}
			}
			prev := triangle[2]
			for _, cur := range triangle {
				a, b := distance(src.Positions[prev]), distance(src.Positions[cur])
				if a < 0 && b > 0 || a > 0 && b < 0 {
					add(prev, cur, -a/(b-a))
				}
				if b <= 0 {
					add(cur, cur, 0)
				}
				prev = cur
			}
			for j := 2; j < n; j++ {
				dst.Triangles = append(dst.Triangles, [3]int{polygon[0], polygon[j-1], polygon[j]})
			}
		}
		surface.FirstTriangle = first
		surface.TriangleCount = len(dst.Triangles) - first
		dst.Surfaces = append(dst.Surfaces, surface)
	}
	return dst
}

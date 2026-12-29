package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A roof seam (half-edge) or a pendant face (area). Its visibility rays
// start on the cavern side of the emitting surface.
type iceEmitter struct {
	center, half, inward rl.Vector3
	area                 float32
}

func mammothIceProp(ref string) bool {
	return strings.HasPrefix(ref, "modelssv/objects/") && arenaMaterials[ref] == arenaIce
}

// The pendant over the pool and the column to its north are brushwork.
// Their faces use the floor TEX, so select whole triangles in each formation.
func mammothLuminousIce(ref string, mesh *rkassets.Mesh, tri [3]int) bool {
	if ref == "texturessv/levels/mammoth/m_icicle.tex" || mammothIceProp(ref) {
		return true
	}
	if ref != "texturessv/levels/mammoth/ice_floor.tex" {
		return false
	}
	for _, bounds := range [...][2][3]float32{
		{{-18, 0, -16}, {-2, 15, -2}},
		{{-18, .25, 15.2}, {3.5, 16.95, 32.53}},
	} {
		inside := true
		for _, i := range tri {
			p := mesh.Positions[i]
			lo, hi := bounds[0], bounds[1]
			if p[0] < lo[0] || p[0] > hi[0] || p[1] < lo[1] || p[1] > hi[1] || p[2] < lo[2] || p[2] > hi[2] {
				inside = false
				break
			}
		}
		if inside {
			return true
		}
	}
	return false
}

// Placed props are already in world space. Collect facets facing the same
// direction into one light per side, keeping the shadow origin on an actual
// outer face rather than at an average point inside the mesh.
func mammothPropEmitters(parts []rkassets.CostumePart) []iceEmitter {
	var lights []iceEmitter
	for _, part := range parts {
		mesh := part.Mesh
		for _, surface := range mesh.Surfaces {
			if !mammothIceProp(part.Textures[strings.ToLower(surface.Texture)]) {
				continue
			}
			var sides [6]iceEmitter
			var largest [6]float32
			for _, tri := range mesh.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
				a, b, c := worldPoint(mesh.Positions[tri[0]]), worldPoint(mesh.Positions[tri[1]]), worldPoint(mesh.Positions[tri[2]])
				cross := rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a))
				area := .5 * rl.Vector3Length(cross)
				if area < .001 {
					continue
				}
				n := rl.Vector3Normalize(cross)
				projections := [...]float32{n.X, -n.X, n.Y, -n.Y, n.Z, -n.Z}
				side := 0
				for i, component := range projections {
					if component > projections[side] {
						side = i
					}
				}
				light := &sides[side]
				light.area += area * projections[side]
				if area > largest[side] {
					largest[side] = area
					light.center = rl.Vector3Scale(rl.Vector3Add(rl.Vector3Add(a, b), c), 1.0/3)
					light.inward = rl.Vector3Scale(n, .18)
				}
			}
			for _, light := range sides {
				if light.area == 0 {
					continue
				}
				if surface.Visibility.Alpha == rkassets.Cutout {
					// These cards depict thin, separated icicles. Only the
					// painted ice transmits light, from both sides of the sheet.
					light.area *= .25
					if surface.Visibility.DoubleSided {
						back := light
						back.inward = rl.Vector3Negate(light.inward)
						lights = append(lights, back)
					}
				}
				lights = append(lights, light)
			}
		}
	}
	return lights
}

func mammothEmitters(parts []rkassets.CostumePart) []iceEmitter {
	type edge = [2]rl.Vector3
	roof := make(map[edge]bool)
	type wallEdge struct {
		edge
		normal rl.Vector3
	}
	var walls []wallEdge
	var emitters []iceEmitter
	for _, part := range parts {
		mesh := part.Mesh
		for _, s := range mesh.Surfaces {
			ref := part.Textures[strings.ToLower(s.Texture)]
			isWall := ref == "texturessv/levels/mammoth/ice_wall.tex"
			isIcicle := ref == "texturessv/levels/mammoth/m_icicle.tex"
			if !isWall && !isIcicle && ref != "texturessv/levels/mammoth/ice_floor.tex" {
				continue
			}
			for _, tri := range mesh.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
				a, b, c := worldPoint(mesh.Positions[tri[0]]), worldPoint(mesh.Positions[tri[1]]), worldPoint(mesh.Positions[tri[2]])
				cross := rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a))
				n := rl.Vector3Normalize(cross)
				if !isIcicle && mammothLuminousIce(ref, mesh, tri) {
					// Sample the emitting surface on the cavern side for the
					// spill; its visible glow is applied to the whole material.
					center := rl.Vector3Scale(rl.Vector3Add(rl.Vector3Add(a, b), c), 1.0/3)
					area := .5 * rl.Vector3Length(cross)
					if area > .001 {
						emitters = append(emitters, iceEmitter{center: center, inward: rl.Vector3Scale(n, .25), area: area})
					}
					continue
				}
				for k, e := range [...]edge{{a, b}, {b, c}, {c, a}} {
					if isIcicle {
						// The masked brush is a hanging sheet. Place the
						// transmission inside its upper third, below the roof.
						bottom := worldPoint(mesh.Positions[tri[(k+2)%3]])
						if abs32(e[0].Y-e[1].Y) < .01 && e[0].Y-bottom.Y > 1 && rl.Vector3Distance(e[0], e[1]) > .1 {
							center := rl.Vector3Lerp(e[0], e[1], .5)
							center.Y -= .28 * (center.Y - bottom.Y)
							emitters = append(emitters, iceEmitter{center: center, half: rl.Vector3Scale(rl.Vector3Subtract(e[1], e[0]), .38)})
						}
					} else if !isWall && n.Y < -.6 {
						roof[e], roof[edge{e[1], e[0]}] = true, true
					} else if isWall {
						// Keep exact source vertices until the matching pass.
						walls = append(walls, wallEdge{e, n})
					}
				}
			}
		}
	}
	for _, wall := range walls {
		a, b := wall.edge[0], wall.edge[1]
		if !roof[wall.edge] {
			continue
		}
		delta := rl.Vector3Subtract(b, a)
		length := rl.Vector3Length(delta)
		if length < 3 {
			continue
		}
		// Leave opaque ice at each end instead of outlining the entire room.
		mid := rl.Vector3Lerp(a, b, .5)
		span := min(length*.70, 16)
		pieces := int(math.Ceil(float64(span / 5)))
		step := rl.Vector3Scale(delta, span/(length*float32(pieces)))
		for i := range pieces {
			center := rl.Vector3Add(mid, rl.Vector3Scale(step, float32(i)+.5-float32(pieces)*.5))
			inward := rl.Vector3Add(rl.Vector3Scale(wall.normal, .65), rl.Vector3{Y: -.72})
			emitters = append(emitters, iceEmitter{center: center, half: rl.Vector3Scale(step, .5), inward: inward})
		}
	}
	return emitters
}

package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A curved blade's bounding box can end in empty space beside the blade.
// Use the actual vertex farthest from the grip for the flame and its ribbon.
func bladeTip(parts []rkassets.CostumePart) rl.Vector3 {
	var tip rl.Vector3
	var reach float32
	for _, part := range parts {
		for _, v := range part.Mesh.Positions {
			p := rl.NewVector3(v[0], v[1], v[2])
			if d := rl.Vector3LengthSqr(p); d > reach {
				tip, reach = p, d
			}
		}
	}
	return tip
}

// Place the fire on the equipped mesh once, in grip space. Sampling inside
// long triangles covers the shaft and the broad faces of a hammer even when
// the model has no intermediate vertices. Shared edges need only one flame.
func weaponFlameSites(parts []rkassets.CostumePart, bounds rl.BoundingBox) []rl.Vector3 {
	spacing := max(float32(.13), rl.Vector3Distance(bounds.Min, bounds.Max)/14)
	var sites []rl.Vector3
	add := func(p rl.Vector3) {
		for _, q := range sites {
			if rl.Vector3DistanceSqr(p, q) < spacing*spacing {
				return
			}
		}
		sites = append(sites, p)
	}
	for _, part := range parts {
		mesh := part.Mesh
		vertex := func(i int) rl.Vector3 {
			v := mesh.Positions[i]
			return rl.NewVector3(v[0], v[1], v[2])
		}
		for _, face := range mesh.Triangles {
			a, b, c := vertex(int(face[0])), vertex(int(face[1])), vertex(int(face[2]))
			length := max(rl.Vector3Distance(a, b), rl.Vector3Distance(b, c), rl.Vector3Distance(c, a))
			steps := max(1, int(math.Ceil(float64(length/spacing))))
			for row := 0; row <= steps; row++ {
				t := float32(row) / float32(steps)
				left, right := rl.Vector3Lerp(a, b, t), rl.Vector3Lerp(a, c, t)
				for col := 0; col <= row; col++ {
					add(rl.Vector3Lerp(left, right, float32(col)/float32(max(1, row))))
				}
			}
		}
	}
	return sites
}

// Mauls are mounted along local Y. The broad striking faces, unlike the
// counterweight at the far end of the handle, extend sideways from that axis.
type maulHead struct {
	inner, outer rl.Vector3
	vertices     []rl.Vector3
}

func measureMaulHead(parts []rkassets.CostumePart) maulHead {
	var radiusSq float32
	for _, part := range parts {
		for _, v := range part.Mesh.Positions {
			radiusSq = max(radiusSq, v[0]*v[0]+v[2]*v[2])
		}
	}
	var head maulHead
	var bounds rl.BoundingBox
	for _, part := range parts {
		for _, v := range part.Mesh.Positions {
			if v[0]*v[0]+v[2]*v[2] < radiusSq*.25 {
				continue
			}
			p := rl.NewVector3(v[0], v[1], v[2])
			if len(head.vertices) == 0 {
				bounds.Min, bounds.Max = p, p
			}
			bounds.Min = rl.NewVector3(min(bounds.Min.X, p.X), min(bounds.Min.Y, p.Y), min(bounds.Min.Z, p.Z))
			bounds.Max = rl.NewVector3(max(bounds.Max.X, p.X), max(bounds.Max.Y, p.Y), max(bounds.Max.Z, p.Z))
			head.vertices = append(head.vertices, p)
		}
	}
	head.inner = rl.Vector3Lerp(bounds.Min, bounds.Max, .5)
	head.outer = head.inner
	head.inner.Y, head.outer.Y = bounds.Min.Y, bounds.Max.Y
	return head
}

// Split the mesh into four slabs. A single socket-space box includes the
// air underneath a curved katana and makes a maul's shaft as wide as its head.
// Include cut edges, since a long blade triangle can span several slabs.
func weaponSections(parts []rkassets.CostumePart, bounds rl.BoundingBox) []rl.BoundingBox {
	lo := [3]float32{bounds.Min.X, bounds.Min.Y, bounds.Min.Z}
	hi := [3]float32{bounds.Max.X, bounds.Max.Y, bounds.Max.Z}
	axis := 0
	for i := 1; i < 3; i++ {
		if hi[i]-lo[i] > hi[axis]-lo[axis] {
			axis = i
		}
	}
	var boxes []rl.BoundingBox
	for slab := range 4 {
		width := (hi[axis] - lo[axis]) / 4
		a, b := lo[axis]+float32(slab)*width, lo[axis]+float32(slab+1)*width
		minimum := [3]float32{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}
		maximum := [3]float32{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
		include := func(point [3]float32) {
			for k := range point {
				minimum[k] = min(minimum[k], point[k])
				maximum[k] = max(maximum[k], point[k])
			}
		}
		for _, part := range parts {
			mesh := part.Mesh
			for _, tri := range mesh.Triangles {
				for i, v := range tri {
					p, q := mesh.Positions[v], mesh.Positions[tri[(i+1)%3]]
					if p[axis] >= a && p[axis] <= b {
						include(p)
					}
					for _, cut := range [2]float32{a, b} {
						if cut <= min(p[axis], q[axis]) || cut >= max(p[axis], q[axis]) {
							continue
						}
						t := (cut - p[axis]) / (q[axis] - p[axis])
						var point [3]float32
						for k := range point {
							point[k] = p[k] + t*(q[k]-p[k])
						}
						include(point)
					}
				}
			}
		}
		if maximum[axis] >= minimum[axis] {
			boxes = append(boxes, rl.BoundingBox{Min: rl.NewVector3(minimum[0], minimum[1], minimum[2]), Max: rl.NewVector3(maximum[0], maximum[1], maximum[2])})
		}
	}
	return boxes
}

package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Thousands of feet and wall probes revisit the same short XZ intervals.
// Index existing triangles (including stacked floors) by column; a margin
// admits steps across a column boundary. Longer sight rays use the BVH.
const probeMargin = 2

type collisionCells struct {
	x, z, scale  float32
	width, depth int
	columns      [][]*collisionFace
	walls        [][]rl.BoundingBox
}

func newCollisionCells(tree *collisionTree) *collisionCells {
	if tree == nil {
		return nil
	}
	size := rl.Vector3Subtract(tree.box.Max, tree.box.Min)
	scale := max(float32(3), max(size.X, size.Z)/256)
	g := &collisionCells{x: tree.box.Min.X, z: tree.box.Min.Z, scale: scale, width: 1 + int(size.X/scale), depth: 1 + int(size.Z/scale)}
	g.columns = make([][]*collisionFace, g.width*g.depth)
	g.walls = make([][]rl.BoundingBox, len(g.columns))
	var add func(*collisionTree)
	add = func(t *collisionTree) {
		if t.left != nil {
			add(t.left)
			add(t.right)
			return
		}
		for i := range t.faces {
			f := &t.faces[i]
			wall := abs32(rl.Vector3Normalize(rl.Vector3CrossProduct(f.ab, f.ac)).Y) < .55
			const pad = probeMargin + .002
			x0, x1 := max(0, int((f.bounds.Min.X-pad-g.x)/scale)), min(g.width-1, int((f.bounds.Max.X+pad-g.x)/scale))
			z0, z1 := max(0, int((f.bounds.Min.Z-pad-g.z)/scale)), min(g.depth-1, int((f.bounds.Max.Z+pad-g.z)/scale))
			for z := z0; z <= z1; z++ {
				for x := x0; x <= x1; x++ {
					id := z*g.width + x
					g.columns[id] = append(g.columns[id], f)
					if wall {
						g.walls[id] = append(g.walls[id], f.bounds)
					}
				}
			}
		}
	}
	add(tree)
	return g
}

func (g *collisionCells) trace(ray rl.Ray, limit *float32, order *int, hit *rl.RayCollision) bool {
	start := ray.Position
	delta := rl.Vector3Scale(ray.Direction, *limit)
	if max(abs32(delta.X), abs32(delta.Z)) > probeMargin {
		return false
	}
	x, z := int(math.Floor(float64((start.X-g.x)/g.scale))), int(math.Floor(float64((start.Z-g.z)/g.scale)))
	if x < 0 || x >= g.width || z < 0 || z >= g.depth {
		return false
	}
	end := rl.Vector3Add(start, delta)
	const pad = .001
	lo := rl.Vector3{X: min(start.X, end.X), Y: min(start.Y, end.Y), Z: min(start.Z, end.Z)}
	hi := rl.Vector3{X: max(start.X, end.X), Y: max(start.Y, end.Y), Z: max(start.Z, end.Z)}
	for _, f := range g.columns[z*g.width+x] {
		box := f.bounds
		if box.Min.Y > hi.Y+pad || box.Max.Y < lo.Y-pad || box.Min.X > hi.X+pad || box.Max.X < lo.X-pad || box.Min.Z > hi.Z+pad || box.Max.Z < lo.Z-pad {
			continue
		}
		f.intersect(ray, limit, order, hit)
	}
	return true
}

// All six rays can be rejected together if the whole horizontal sweep
// fits inside one padded column and neither probe height can hit a wall.
// A possible contact still runs the original per-ray nearest-hit tests.
func (c *collisionCells) clearSweep(pos, side, dir rl.Vector3, length, low, high float32) bool {
	if dir.Y != 0 {
		return false
	}
	dx, dz := dir.X*length, dir.Z*length
	sx, sz := abs32(side.X), abs32(side.Z)
	if max(sx+abs32(dx), sz+abs32(dz)) > probeMargin {
		return false
	}
	x, z := int(math.Floor(float64((pos.X-c.x)/c.scale))), int(math.Floor(float64((pos.Z-c.z)/c.scale)))
	if x < 0 || x >= c.width || z < 0 || z >= c.depth {
		return false
	}
	x0, x1 := pos.X-sx+min(0, dx)-.001, pos.X+sx+max(0, dx)+.001
	z0, z1 := pos.Z-sz+min(0, dz)-.001, pos.Z+sz+max(0, dz)+.001
	y0, y1 := pos.Y+low, pos.Y+high
	for _, box := range c.walls[z*c.width+x] {
		if box.Min.X > x1 || box.Max.X < x0 || box.Min.Z > z1 || box.Max.Z < z0 {
			continue
		}
		if box.Min.Y <= y0+.001 && box.Max.Y >= y0-.001 || box.Min.Y <= y1+.001 && box.Max.Y >= y1-.001 {
			return false
		}
	}
	return true
}

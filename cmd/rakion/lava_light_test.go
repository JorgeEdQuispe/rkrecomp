package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Projected rays must agree with the collision trace even at a shared edge
// and where a solid shelf hides only part of an inclined molten triangle.
func TestLavaProjectionOcclusion(t *testing.T) {
	a, b, c, d := rl.NewVector3(-2, 0, -2), rl.NewVector3(2, .4, -2), rl.NewVector3(2, .4, 2), rl.NewVector3(-2, 0, 2)
	faces := appendFace(nil, a, b, c)
	faces = appendFace(faces, a, c, d)
	faces = appendFace(faces, a, b, c) // coincident collision face, emitter wins ties
	faces = appendFace(faces, rl.NewVector3(-2, 1, -2), rl.NewVector3(0, 1, -2), rl.NewVector3(0, 1, 2))
	tree := buildCollisionTree(faces)
	const size, spacing, reach = 17, .25, 4.5
	origin := rl.NewVector3(-2, 2, -2)
	for _, dir := range []rl.Vector3{down, rl.Vector3Normalize(rl.NewVector3(.43, -1, -.27))} {
		depth := make([]float32, size*size)
		for i := range faces {
			projectLavaFace(&faces[i], i < 2, dir, origin, spacing, reach, size, size, depth)
		}
		for i, d := range depth {
			p := rl.Vector3Add(origin, rl.NewVector3(float32(i%size)*spacing, 0, float32(i/size)*spacing))
			dist, order := float32(reach), 0
			var hit rl.RayCollision
			tree.trace(rl.NewRay(p, dir), &dist, &order, &hit)
			if !hit.Hit || order >= 2 {
				dist = 0
			}
			if d != dist {
				t.Fatalf("ray %v in cell %d: molten depth %v, want %v", dir, i, d, dist)
			}
		}
	}
}

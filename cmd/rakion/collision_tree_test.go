package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Compare the accelerated path against the original nearest-triangle query,
// including parallel rays, separate floors, back faces and finite sight lines.
func TestStaticCollisionTree(t *testing.T) {
	var positions []float32
	var indices []uint16
	for _, y := range []float32{0, 4} {
		for x := 0; x < 12; x++ {
			i := uint16(len(positions) / 3)
			a := float32(x)
			positions = append(positions, a, y, 0, a+1, y+.25, 0, a, y, 1, a+1, y+.25, 1)
			indices = append(indices, i, i+2, i+1, i+1, i+2, i+3)
		}
	}
	mesh := rl.Mesh{VertexCount: int32(len(positions) / 3), TriangleCount: int32(len(indices) / 3), Vertices: &positions[0], Indices: &indices[0]}
	tree := buildCollisionTree(appendCollisionFaces(nil, mesh))
	cells := newCollisionCells(tree)
	for x := -1.; x < 13; x += .37 {
		for _, y := range []float32{-1, 2, 4, 7} {
			for _, dir := range []rl.Vector3{up, down, {X: 1}, rl.Vector3Normalize(rl.Vector3{X: 1, Y: -.7})} {
				ray := rl.NewRay(rl.NewVector3(float32(x), y, .44), dir)
				// Query triangles individually: CPU vertices/indices here are Go
				// slices and never need uploading to a graphics context.
				var want rl.RayCollision
				for i := 0; i < len(indices); i += 3 {
					vertex := func(index uint16) rl.Vector3 {
						p := positions[int(index)*3:]
						return rl.NewVector3(p[0], p[1], p[2])
					}
					h := rl.GetRayCollisionTriangle(ray, vertex(indices[i]), vertex(indices[i+1]), vertex(indices[i+2]))
					if h.Hit && (!want.Hit || h.Distance < want.Distance) {
						want = h
					}
				}
				for _, limit := range []float32{1, 8, math.MaxFloat32} {
					var got rl.RayCollision
					best, order := limit, 0
					tree.trace(ray, &best, &order, &got)
					bestCell, orderCell := limit, 0
					var cellHit rl.RayCollision
					if cells.trace(ray, &bestCell, &orderCell, &cellHit) && (got != cellHit || orderCell != order) {
						t.Fatalf("ray %+v limit %g: columns %+v, tree %+v", ray, limit, cellHit, got)
					}
					if got.Hit != (want.Hit && want.Distance <= limit) || got.Hit && (abs32(got.Distance-want.Distance) > .0001 || rl.Vector3Distance(got.Normal, want.Normal) > .0001) {
						t.Fatalf("ray %+v limit %g: got %+v, native %+v", ray, limit, got, want)
					}
				}
			}
		}
	}
}

// The fast rejection must be conservative on ramps, high lips, stacked
// slabs, diagonal approaches, cell boundaries and sweeps past the margin.
func TestWallSweepMatchesIndividualRays(t *testing.T) {
	var faces []collisionFace
	for i := 0; i < 7; i++ {
		x, z := float32(i*2), float32(i%3)*1.3
		slope := []float32{0, .1, 1, 1.51, 1.53, 2, 4}[i]
		base := float32(i%3) * .67
		a, b := rl.NewVector3(x, base, z), rl.NewVector3(x+.2, base, z+3)
		c, d := rl.NewVector3(x+slope, base+1, z), rl.NewVector3(x+slope+.2, base+1, z+3)
		faces = appendFace(faces, a, b, c)
		faces = appendFace(faces, c, b, d)
	}
	tree := buildCollisionTree(faces)
	full := geometry{staticCollision: tree, collisionMeshes: []collisionMesh{}}
	fast := full
	fast.probeCells = newCollisionCells(tree)
	hits, skips, total := 0, 0, 0
	for i := range 50000 {
		pos := rl.NewVector3(float32(i*11%161)*.1-.5, float32(i%5)*.29, float32(i*13%61)*.1-.3)
		yaw := float64(i%31) * 2 * math.Pi / 31
		dir := rl.NewVector3(float32(math.Cos(yaw)), 0, float32(math.Sin(yaw)))
		r := []float32{.11, .32, .49, .76, 1.2}[i%5]
		length := []float32{.005, .11, .63, 1.75}[i%4]
		side := rl.NewVector3(-dir.Z*r, 0, dir.X*r)
		if fast.probeCells.clearSweep(pos, side, dir, length+r, .45, 1.55) {
			skips++
		}
		a := full.wallContact(pos, dir, length, r, .45, 1.55)
		b := fast.wallContact(pos, dir, length, r, .45, 1.55)
		if a != b {
			t.Fatalf("input %d, %+v vs %+v", i, a, b)
		}
		if a.Hit {
			hits++
		}
		total++
	}
	if hits == 0 || skips == 0 {
		t.Fatal(hits, skips)
	}
	t.Logf("%d sweeps, %d contacts, %d empty envelopes", total, hits, skips)
}

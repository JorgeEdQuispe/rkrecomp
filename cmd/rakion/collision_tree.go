package main

import (
	"cmp"
	"slices"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Static scenery is queried by feet, walls, weapons and sight lines every
// tick. Partition the original triangles once; moving doors stay separate.
type collisionFace struct {
	a, ab, ac rl.Vector3
	bounds    rl.BoundingBox
	order     int
}

type collisionTree struct {
	box         rl.BoundingBox
	faces       []collisionFace
	left, right *collisionTree
}

func appendCollisionFaces(faces []collisionFace, mesh rl.Mesh) []collisionFace {
	if mesh.Vertices == nil {
		return faces
	}
	positions := unsafe.Slice((*rl.Vector3)(unsafe.Pointer(mesh.Vertices)), mesh.VertexCount)
	var indices []uint16
	if mesh.Indices != nil {
		indices = unsafe.Slice(mesh.Indices, mesh.TriangleCount*3)
	}
	for i := 0; i < int(mesh.TriangleCount)*3; i += 3 {
		j, k, l := i, i+1, i+2
		if indices != nil {
			j, k, l = int(indices[j]), int(indices[k]), int(indices[l])
		}
		a, b, c := positions[j], positions[k], positions[l]
		faces = appendFace(faces, a, b, c)
	}
	return faces
}

func appendFace(faces []collisionFace, a, b, c rl.Vector3) []collisionFace {
	box := rl.BoundingBox{Min: rl.Vector3Min(a, rl.Vector3Min(b, c)), Max: rl.Vector3Max(a, rl.Vector3Max(b, c))}
	return append(faces, collisionFace{a, rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a), box, len(faces)})
}

func indexCliffSurfaces(triangles [][3][3]float32) *collisionTree {
	faces := make([]collisionFace, 0, len(triangles))
	for _, tri := range triangles {
		faces = appendFace(faces, worldPoint(tri[0]), worldPoint(tri[1]), worldPoint(tri[2]))
	}
	return buildCollisionTree(faces)
}

func buildCollisionTree(faces []collisionFace) *collisionTree {
	if len(faces) == 0 {
		return nil
	}
	box := faces[0].bounds
	for _, f := range faces[1:] {
		box.Min = rl.Vector3Min(box.Min, f.bounds.Min)
		box.Max = rl.Vector3Max(box.Max, f.bounds.Max)
	}
	margin := rl.Vector3{X: .001, Y: .001, Z: .001}
	tree := &collisionTree{box: rl.BoundingBox{Min: rl.Vector3Subtract(box.Min, margin), Max: rl.Vector3Add(box.Max, margin)}}
	if len(faces) <= 8 {
		tree.faces = faces
		return tree
	}
	extent := rl.Vector3Subtract(box.Max, box.Min)
	center := func(b rl.BoundingBox) float32 {
		if extent.X >= max(extent.Y, extent.Z) {
			return b.Min.X + b.Max.X
		}
		if extent.Z >= extent.Y {
			return b.Min.Z + b.Max.Z
		}
		return b.Min.Y + b.Max.Y
	}
	slices.SortFunc(faces, func(a, b collisionFace) int { return cmp.Compare(center(a.bounds), center(b.bounds)) })
	mid := len(faces) / 2
	tree.left, tree.right = buildCollisionTree(faces[:mid]), buildCollisionTree(faces[mid:])
	return tree
}

func (tree *collisionTree) trace(ray rl.Ray, limit *float32, order *int, hit *rl.RayCollision) {
	if !intersectsBox(ray.Position, ray.Direction, tree.box, *limit) {
		return
	}
	if tree.left != nil {
		tree.left.trace(ray, limit, order, hit)
		tree.right.trace(ray, limit, order, hit)
		return
	}
	for i := range tree.faces {
		tree.faces[i].intersect(ray, limit, order, hit)
	}
}

func (f *collisionFace) intersect(ray rl.Ray, limit *float32, order *int, hit *rl.RayCollision) {
	const epsilon = .000001
	p := rl.Vector3CrossProduct(ray.Direction, f.ac)
	det := rl.Vector3DotProduct(f.ab, p)
	if abs32(det) < epsilon {
		return
	}
	inv := 1 / det
	tv := rl.Vector3Subtract(ray.Position, f.a)
	u := rl.Vector3DotProduct(tv, p) * inv
	if u < 0 || u > 1 {
		return
	}
	q := rl.Vector3CrossProduct(tv, f.ab)
	v := rl.Vector3DotProduct(ray.Direction, q) * inv
	if v < 0 || u+v > 1 {
		return
	}
	d := rl.Vector3DotProduct(f.ac, q) * inv
	if d <= epsilon || d > *limit || d == *limit && hit.Hit && f.order >= *order {
		return
	}
	*limit, *order = d, f.order
	*hit = rl.RayCollision{Hit: true, Distance: d, Point: rl.Vector3Add(ray.Position, rl.Vector3Scale(ray.Direction, d)), Normal: rl.Vector3Normalize(rl.Vector3CrossProduct(f.ab, f.ac))}
}

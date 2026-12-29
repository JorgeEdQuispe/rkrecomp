package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

func TestDecorSightThroughFirstPillar(t *testing.T) {
	plane := func(faces []collisionFace, z float32) []collisionFace {
		return appendFace(faces, rl.NewVector3(-5, -4, z), rl.NewVector3(5, -4, z), rl.NewVector3(0, 6, z))
	}
	g := &geometry{cameraBlockers: buildCollisionTree(plane(plane(nil, 2), 6))}
	eye := rl.Vector3{Y: 1}
	dir := rl.Vector3{Z: 1}
	if g.hitWithin(eye, dir, 8).Hit || !g.cameraBlocked(eye, dir, 4) {
		t.Fatal("a purely visual obstruction affected physical collision or failed to mask a label")
	}
	s := scene{onFloor: true, actor: &geometry{}, level: g, lights: &sceneLights{}}
	cam := rl.NewCamera3D(eye, rl.Vector3Add(eye, dir), up, 50, rl.CameraPerspective)
	g.cutaway = s.decorView(cam, rl.Vector3{Z: 4})
	if g.cutaway.length != 4 || g.cameraBlocked(eye, dir, 4) || !g.cameraBlocked(eye, dir, 7) {
		t.Fatal("cutaway must stop beyond the hero")
	}
	if !g.cameraBlocked(eye, rl.Vector3Normalize(rl.Vector3{X: 1, Z: 1}), 4) {
		t.Fatal("a label off the side of the cutaway is visible through the pillar")
	}
	g.staticCollision = buildCollisionTree(plane(nil, 3))
	if !g.cameraBlocked(eye, dir, 4) {
		t.Fatal("label visible through a real wall")
	}
	if cut := s.decorView(cam, rl.Vector3{Z: 1}); cut.length != 0 {
		t.Fatal("distant decor started a cutaway")
	}
}

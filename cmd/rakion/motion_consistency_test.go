package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A flat test lane with a vertical wall. No window or installation required.
func motionLane(wallZ float32) *geometry {
	var faces []collisionFace
	quad := func(a, b, c, d rl.Vector3) {
		faces = appendFace(faces, a, b, c)
		faces = appendFace(faces, a, c, d)
	}
	quad(rl.NewVector3(-40, 0, -40), rl.NewVector3(-40, 0, 40), rl.NewVector3(40, 0, 40), rl.NewVector3(40, 0, -40))
	quad(rl.NewVector3(-40, 0, wallZ), rl.NewVector3(40, 0, wallZ), rl.NewVector3(40, 6, wallZ), rl.NewVector3(-40, 6, wallZ))
	return &geometry{collisionMeshes: []collisionMesh{}, staticCollision: buildCollisionTree(faces)}
}

func TestEndOfTravelAtWall(t *testing.T) {
	const wallZ = -4.12
	level := motionLane(wallZ)
	for _, hz := range []int{12, 20, 30, 60, 120, 144, 240} {
		for _, jump := range []bool{false, true} {
			s := scene{onFloor: true, level: level}
			for f := range hz {
				s.movePlayer(rl.Vector3{Z: -1}, 1/float32(hz), runSpeed, jump && f == 0)
			}
			if gap := s.pos.Z - wallZ - s.heroBody().radius; gap < -.0001 || gap > .001 {
				t.Errorf("%d Hz jump=%t: stopped %.4f m from the wall", hz, jump, gap)
			}
			before := s.pos
			for range hz {
				s.movePlayer(rl.Vector3{X: 1, Z: -1}, 1/float32(hz), runSpeed, false)
			}
			if abs32(s.pos.X-runSpeed/math.Sqrt2) > .001 || abs32(s.pos.Z-before.Z) > .001 {
				t.Errorf("%d Hz: slide lost its tangent from %v to %v", hz, before, s.pos)
			}
		}
	}
}

func TestPadMovementTransitions(t *testing.T) {
	for _, layout := range []controls{classic, modern} {
		s := scene{controls: layout}
		normal := float32(travelSpeed)
		if layout == classic {
			normal = runSpeed
		}
		forward, right := rl.Vector3{Z: -1}, rl.Vector3{X: 1}
		sprint := normal * (runSpeed / travelSpeed)
		for _, step := range []struct {
			pad                padMotion
			key, want          rl.Vector3
			speed              float32
			sprinting, walking bool
		}{
			{padMotion{walk: forward}, rl.Vector3{}, forward, normal, false, false},
			{padMotion{walk: forward, sprintPressed: true}, rl.Vector3{}, forward, sprint, true, false},
			{padMotion{walk: right}, rl.Vector3{}, right, sprint, true, false},
			{padMotion{walk: right, dpad: true}, rl.Vector3{}, right, 1.5, false, true},
			{padMotion{walk: forward}, rl.Vector3{}, forward, normal, false, false},
			{padMotion{walk: forward, sprintPressed: true}, rl.Vector3{}, forward, sprint, true, false},
			{padMotion{walk: forward}, right, right, normal, false, false},
			{padMotion{walk: forward, sprintPressed: true}, rl.Vector3{}, forward, sprint, true, false},
			{padMotion{}, rl.Vector3{}, rl.Vector3{}, normal, false, false},
			{padMotion{walk: forward}, rl.Vector3{}, forward, normal, false, false},
		} {
			walk, speed, slow := s.travelInput(step.key, step.pad, false)
			if walk != step.want || abs32(speed-step.speed) > .001 || s.padSprinting != step.sprinting || slow != step.walking {
				t.Fatalf("%s %+v: walk=%v speed=%.3f sprint=%v slow=%v", layout, step, walk, speed, s.padSprinting, slow)
			}
		}
	}
	var s scene
	for i, z := range []float32{-.1, -.66, -.63, -.7, -.44, -.29, -1, -.23, -.58, -.81, 0} {
		if s.padForwardPress(z) != (i == 1 || i == 9) {
			t.Errorf("unwanted or missing double-tap edge at sample %d, Z=%.2f", i, z)
		}
	}
}

func TestDirectionalTravel(t *testing.T) {
	level := motionLane(-30)
	for i := range classes {
		c := &classes[i]
		for _, layout := range []controls{classic, modern} {
			s := scene{controls: layout, level: level, onFloor: true, actor: &geometry{class: c}, yaw: math.Pi / 3}
			s.actor.chaosForm = &geometry{class: c}
			for _, chaos := range []float32{0, 10} {
				level.setChaosTime(chaos)
				for _, hz := range []int{30, 60, 120} {
					dt := 1 / float32(hz)
					for octant := range 8 {
						dir := rl.Vector3RotateByAxisAngle(rl.Vector3{Z: -1}, up, -float32(octant)*math.Pi/4)
						world := rl.Vector3RotateByAxisAngle(dir, up, float32(s.yaw))
						s.pos = rl.Vector3{}
						s.guarding = false
						input, speed, _ := s.travelInput(dir, padMotion{}, true)
						apex := float32(0)
						for f := range hz {
							s.movePlayer(input, dt, speed, f == 0)
							apex = max(apex, s.pos.Y)
						}
						if rl.Vector3Distance(s.pos, rl.Vector3Scale(world, s.classSpeed(runSpeed))) > .001 || s.jumping || abs32(apex-2.401) > .004 {
							t.Fatalf("%s %s %d Hz chaos=%v direction=%d jump at %v, peak=%.4f", c.id, layout, hz, chaos, octant, s.pos, apex)
						}
						before := s.pos
						s.movePlayer(rl.Vector3Negate(input), dt, speed, false)
						if rl.Vector3DotProduct(world, rl.Vector3Subtract(before, s.pos)) < speed*dt-.0001 {
							t.Fatalf("%s reversal lag at %d Hz", c.id, hz)
						}
						s.facing, s.guarding = float32(s.yaw)*rl.Rad2deg, true
						before = s.pos
						state := s.movePlayer(input, dt, speed, true)
						want, dist := defending, float32(0)
						if c.id == "blacksmith" && chaos == 0 {
							want, dist = firstGuardStep+movementState(octant), s.classSpeed(guardSpeed)*dt
						}
						if state != want || abs32(rl.Vector3Distance(before, s.pos)-dist) > .0001 || s.jumping || s.facing != float32(s.yaw)*rl.Rad2deg {
							t.Fatalf("%s direction %d guard=%d expected %d from %v to %v", c.id, octant, state, want, before, s.pos)
						}
						s.guarding = false
						if state = s.movePlayer(input, dt, speed, false); state != striding || s.jumping {
							t.Fatalf("%s: jump leaked through guard", c.id)
						}
					}
				}
			}
		}
	}
}

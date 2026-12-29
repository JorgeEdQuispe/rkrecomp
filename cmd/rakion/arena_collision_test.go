package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292ArenaObstacles(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 arena geometry")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(320, 240, "Arena collision")
	defer rl.CloseWindow()
	for _, tc := range []struct {
		name string
		// A horizontal probe toward the middle of each placed obstacle.
		centres []rl.Vector3
	}{
		{"Icefield", []rl.Vector3{
			{X: 56, Y: 5.5, Z: -62.5},  // snow tree
			{X: -2.25, Y: 5, Z: 88.75}, // intact column
			{X: -9.5, Y: 5, Z: 81.5},   // broken shaft
			{X: -4.1, Y: 5.2, Z: 72.3}, // fallen fragment
			{X: -.8, Y: 5.5, Z: 75},    // ruined base
			{X: -11.6, Y: 5, Z: 59},    // rock01
			{X: -64.4, Y: 5, Z: 59},    // rock02
		}},
		{"Castle", []rl.Vector3{{X: -22.625, Y: 1, Z: 5}}},
		{"Draco", []rl.Vector3{{X: -173.5, Y: 1, Z: -152}, {X: -157, Y: 1, Z: -145.75}}},
		{"Altar", []rl.Vector3{{X: -3.625, Y: 1, Z: -3.625}, {X: -3.5, Y: 8, Z: -54.5}, {X: 7.75, Y: 8, Z: -77.25}}},
		{"EightArenas", []rl.Vector3{{X: 11.125, Y: 1, Z: 16}}},
		{"Gravity", []rl.Vector3{{X: 33, Y: 1, Z: 12}}},
		{"Snake", nil},
		{"Lava", nil},
		{"AnotherTomb", nil},
	} {
		// Keep all native window and model operations on the locked thread.
		i, err := arenaIndex(tc.name)
		if err != nil {
			t.Fatal(err)
		}
		s := scene{arenaIndex: i, radius: 5}
		if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
			t.Fatal(tc.name, err)
		}
		func() {
			defer s.level.unload()
			for _, c := range tc.centres {
				feet := rl.Vector3Subtract(c, rl.Vector3{X: 4, Y: 1})
				h := s.level.wallContact(feet, rl.Vector3{X: 1}, 4, .32, .46, 1.55)
				if !h.Hit || h.Distance >= 4 || abs32(h.Normal.Y) >= .55 {
					t.Errorf("%s: missing obstacle at %v: %+v", tc.name, c, h)
				}
			}
			switch tc.name {
			case "AnotherTomb":
				// Follow the central walkway straight towards the furnace.
				for _, jump := range []bool{false, true} {
					s.pos = rl.NewVector3(0, .25, 19)
					s.jumping = false
					for frame := range 120 {
						s.travel(rl.Vector3{Z: 1}, 1./60, runSpeed, jump && frame == 22)
					}
					if s.pos.Z < 24 || s.pos.Z >= 25 || abs32(s.pos.Y-.25) > .01 {
						t.Errorf("AnotherTomb: furnace approach (jump=%v) ended at %v", jump, s.pos)
					}
				}
			case "Snake":
				s.actor, s.mouseLook, s.pitch, s.yaw = &geometry{}, true, restingPitch, 0
				// The shoulder camera looks back across two 0.5 m steps.
				// Before the fix they stopped walking and hid the hero.
				for _, fps := range []int{12, 60, 144} {
					dt := 1 / float32(fps)
					s.pos, s.cameraFollowing = rl.NewVector3(26, 8.5, 46), false
					for _, sign := range []float32{1, -1} {
						for range fps / 3 {
							s.movePlayer(rl.Vector3{Z: sign}, dt, travelSpeed, false)
							s.followCamera(dt)
							if s.jumping || s.cameraActorFade > 0 {
								t.Fatalf("Snake at %d FPS: lost footing or visibility at %v, fade %.2f", fps, s.pos, s.cameraActorFade)
							}
						}
						want := rl.NewVector3(26, 8.5, 46)
						if sign > 0 {
							want.Y, want.Z = 9.5, 46+travelSpeed/3
						}
						if rl.Vector3Distance(s.pos, want) > .01 {
							t.Fatalf("Snake at %d FPS: walked to %v, want %v", fps, s.pos, want)
						}
					}
				}
			case "Castle":
				// Walk towards the freestanding column, then through the
				// gap beside it, in both mirrored halls.
				for _, sign := range []float32{-1, 1} {
					start := rl.NewVector3(sign*75.625, 8, -sign*58)
					dir := rl.Vector3{X: sign}
					s.pos = start
					for range 60 {
						s.travel(dir, 1./60, runSpeed, false)
					}
					travel := (s.pos.X - start.X) * sign
					if travel < 2 || travel > 3 {
						t.Errorf("Castle: expected to stop at the column from %v, reached %v", start, s.pos)
					}
					start.Z += sign * 3
					s.pos = start
					for range 60 {
						s.travel(dir, 1./60, runSpeed, false)
					}
					if (s.pos.X-start.X)*sign < 6 {
						t.Errorf("Castle: blocked in the gap beside the column at %v", s.pos)
					}
				}
				// Cross the iron railing at player height, from each side.
				for _, sign := range []float32{-1, 1} {
					at := rl.NewVector3(-23.195+sign, 7, -10)
					h := s.level.wallContact(at, rl.Vector3{X: -sign}, 1, .32, .46, 1.55)
					if !h.Hit || abs32(h.Distance-1) > .01 {
						t.Errorf("Castle: missed platform railing from %v: %+v", at, h)
					}
				}
			case "Icefield":
				// Cross the row of ruins toward a shaft, then between shafts.
				for _, route := range []struct{ z, minX, maxX float32 }{
					{88.75, -4, -3}, // stop at the shaft
					{85, 1.6, 1.7},  // full walking distance through the gap
				} {
					s.pos = s.level.hit(rl.NewVector3(-5, 7, route.z), down).Point
					for range 60 {
						s.travel(rl.Vector3{X: 1}, 1./60, travelSpeed, false)
					}
					if s.pos.X < route.minX || s.pos.X > route.maxX {
						t.Errorf("Icefield: unexpected movement past ruins at z=%g: %v", route.z, s.pos)
					}
				}
				for _, route := range []struct {
					start, dir rl.Vector3
					travel     float32
				}{
					{rl.NewVector3(65.5, 4, -23), rl.Vector3{Z: -1}, 30},
					{rl.NewVector3(57, 4, 0), rl.Vector3{X: -1}, 24},
				} {
					s.pos = s.level.hit(rl.Vector3Add(route.start, up), down).Point
					s.jumping = false
					for range int(route.travel * 10) {
						s.jumpStep(1./60, false)
						s.moveOnMap(route.dir, .1)
					}
					if rl.Vector3DotProduct(rl.Vector3Subtract(s.pos, route.start), route.dir) < route.travel-.1 {
						t.Errorf("Icefield: passage from %v blocked at %v", route.start, s.pos)
					}
					for range int(route.travel * 10) {
						s.jumpStep(1./60, false)
						s.moveOnMap(rl.Vector3Negate(route.dir), .1)
					}
					if floorDistance(s.pos, route.start) > .1 {
						t.Errorf("Icefield: return to %v blocked at %v", route.start, s.pos)
					}
				}
				// Approach the green ridge perpendicular to its low edge.
				edge := rl.NewVector3(60.5, 4.75, 5.75)
				out := rl.Vector3Normalize(rl.Vector3{X: 7.5, Z: 7})
				for _, jump := range []bool{false, true} {
					s.pos = rl.Vector3Subtract(edge, rl.Vector3Scale(out, 2))
					s.pos = s.level.hit(rl.Vector3Add(s.pos, up), down).Point
					s.jumping = false
					for frame := range 90 {
						s.jumpStep(1./60, jump && frame == 0)
						s.moveOnMap(out, runSpeed/60)
					}
					progress := rl.Vector3DotProduct(rl.Vector3Subtract(s.pos, edge), out)
					if progress > 0 || progress < -1 {
						t.Errorf("Icefield: ridge approach (jump=%v) ended %.2f m beyond edge", jump, progress)
					}
				}
			case "Gravity":
				s.pos = rl.NewVector3(12, 0, -13.5)
				for tier, z := range []float32{-16.5, -20} {
					for frame := range 90 {
						s.jumpStep(1./60, frame == 0)
						if s.pos.Z > z {
							s.moveOnMap(rl.Vector3{Z: -1}, runSpeed/60)
						}
					}
					if s.jumping || abs32(s.pos.Y-float32(tier+1)*2.5) > .02 {
						t.Errorf("Gravity: jump to tier %d ended at %v", tier+1, s.pos)
					}
				}
			case "Lava":
				for _, pos := range []rl.Vector3{{X: 22, Y: 1, Z: -24}, {X: 24, Y: 3, Z: -24}} {
					h := s.level.hit(rl.Vector3Add(pos, up), down)
					if !h.Hit || abs32(h.Point.Y-pos.Y) > .01 {
						t.Errorf("Lava: missing platform top at %v: %+v", pos, h)
					}
				}
			}
		}()
	}
}

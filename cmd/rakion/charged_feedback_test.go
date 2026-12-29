package main

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Draw just the receiver: a brighter sprite or a wider outline must not
// pass as light cast onto the floor. The archer has a neutral white ribbon.
func TestV292ArcherLightSpill(t *testing.T) {
	withPracticeHeroes(t, []int{3}, func(t *testing.T, s *scene) {
		s.lights = newSceneLights(s.shader)
		if s.lights == nil {
			t.Fatal("scene shader unavailable")
		}
		defer s.lights.close()
		s.level.duel.chargeTime = chargeHoldDelay + s.actor.motion.play.ClipTime("Swing_Draw")
		s.updatePlayerPose(s.actor, drawingStrike, rl.Vector3{}, 1./60, 1)
		s.sampleSwingTrail(s.actor, drawingStrike, 1./60)
		f := &s.level.combatFX
		if s.weaponFirePower() == 0 || f.edges != 1 {
			t.Fatal("expected a burning weapon without a swing trail")
		}
		head := f.trail[0]
		floor := head.outer
		floor.Y = s.pos.Y
		cam := rl.NewCamera3D(rl.Vector3Add(floor, rl.NewVector3(0, 4, 3)), floor, up, 60, rl.CameraPerspective)
		target := rl.LoadRenderTexture(240, 160)
		defer rl.UnloadRenderTexture(target)
		render := func(aura chaosAuraMode) []color.RGBA {
			s.lighting(cam, s.actor, s.pos, s.facing, nil, aura)
			rl.BeginTextureMode(target)
			rl.ClearBackground(slate)
			rl.BeginMode3D(cam)
			s.level.drawScenery()
			rl.EndMode3D()
			rl.EndTextureMode()
			img := rl.LoadImageFromTexture(target.Texture)
			defer rl.UnloadImage(img)
			pixels := rl.LoadImageColors(img)
			defer rl.UnloadImageColors(pixels)
			return slices.Clone(pixels)
		}
		for _, classic := range []bool{false, true} {
			s.classicLight = classic
			f.edges = 0
			base := render(auraOff)
			check := func(name string, pixels []color.RGBA, warm bool) {
				t.Helper()
				changed := 0
				for i, p := range pixels {
					r, b := int(p.R)-int(base[i].R), int(p.B)-int(base[i].B)
					if r > 8 && ((warm && r > b+5) || (!warm && b > 8)) {
						changed++
					}
				}
				if changed < 100 {
					t.Fatalf("%s (classic=%t): only %d lit floor pixels", name, classic, changed)
				}
			}
			f.edges, f.trailMove = 1, drawingStrike
			check("charge", render(auraOff), true)
			f.trail[1] = head
			f.trail[1].outer.X += 1
			f.edges, f.trailMove = 2, meleeStrike
			check("ribbon", render(auraOff), false)
			f.edges = 0
			check("Chaos", render(auraTransformed), false)
			if !slices.Equal(base, render(auraOff)) {
				t.Fatal("combat light remained after the effects ended")
			}
		}
	})
}

func TestV292ChargeSteps(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		clearPracticeLane(t, s)
		play := s.actor.motion.play
		draw, shoot := play.ClipTime("Swing_Draw"), play.ClipTime("Swing_Shoot")
		rate := s.actor.class.meleeRate()
		for _, dt := range []float32{1. / 30, 1. / 60, 1. / 120, 1. / 240} {
			s.pos, s.yaw = rl.Vector3{}, .8
			forward := rl.Vector3Negate(cameraDirection(s.yaw, 0))
			d := &s.level.duel
			released := false
			for frame := 0; frame < int(10/dt); frame++ {
				// Stay still for an extra standby cycle before releasing.
				release := !released && d.chargeTime > chargeHoldDelay+draw+1
				state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
				click, alt := s.combatInput(dt, padMotion{secondary: attackButton{pressed: frame == 0, held: !released && !release, released: release}})
				s.fight(dt, &state, click, alt)
				released = released || release
				want := play.ClipTravel("Swing_Draw", 0, d.chargeTime-chargeHoldDelay)
				if released {
					if d.playerAttack != chargedStrike {
						t.Fatal("release did not start Swing_Shoot")
					}
					want = play.ClipTravel("Swing_Draw", 0, draw) + play.ClipTravel("Swing_Shoot", 0, shoot-d.playerWait*rate)
				}
				if dist := floorDistance(s.pos, rl.Vector3Scale(forward, want)); dist > .002 {
					t.Fatalf("%s at %.0f Hz, frame %d: charge position off by %.3f m", s.actor.class.id, 1/dt, frame, dist)
				}
				if released && d.playerWait == 0 {
					break
				}
			}
			if !released || d.playerWait > 0 {
				t.Fatal("charge did not finish")
			}
		}
	})
}

func TestV292ChargeAfterBasic(t *testing.T) {
	withPracticeHeroes(t, []int{1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, dt := range []float32{1. / 30, 1. / 120} {
			s.pos, s.yaw = rl.Vector3{}, .7
			if err := s.startPracticeTarget(nil); err != nil {
				t.Fatal(err)
			}
			d := &s.level.duel
			if dt < .01 {
				d.facing += 180 // also strike the dummy from behind
			}
			m := s.actor.motion
			impact := 0
			released := false
			hitWhileRising := false
			wave := s.groundSkill(chargedStrike)
			for frame := 0; frame < int(6/dt); frame++ {
				// Press R2 during Swing_1, then hold it across recovery.
				release := !released && d.chargeTime > chargeHoldDelay+m.play.ClipTime("Swing_Draw")
				pad := padMotion{
					primary:   attackButton{pressed: frame == 0},
					secondary: attackButton{pressed: frame == 2, held: frame >= 2 && !released && !release, released: release},
				}
				released = released || release
				state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
				click, alt := s.combatInput(dt, pad)
				before := d.practice.hits
				if dt < .01 && !wave && impact == 2 && d.blade.cut == 3 && !d.knockedDown {
					// The last cut must also interrupt a get-up already in flight.
					d.knockedDown, d.reactionClip, d.reactionTime = true, "Rise_Front", 0
				}
				rising := d.reactionClip == "Rise_Front"
				s.updateEncounter(dt, &state, click, alt, false)
				if released && d.practice.hits > before {
					impact++
					if wave {
						origin := s.level.combatFX.ground
						if origin != d.strike.origin || abs32(origin.Y-s.pos.Y) > .05 {
							t.Fatalf("maul did not hit the floor away from the hero: %v hero %v", origin, s.pos)
						}
						s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
						s.sampleSwingTrail(s.actor, state, dt)
						checkRenderedMaulImpact(t, s, origin)
						t.Logf("martillo: centro a %.2f m del héroe", floorDistance(origin, s.pos))
						break
					}
					if d.lastBlade.cut != impact || impact == 3 && (!d.knockedDown || !strings.Contains(d.reactionClip, "Down") || d.reactionTime > 2*dt) {
						t.Fatalf("cut %d: %s at %.3f", impact, d.reactionClip, d.reactionTime)
					}
					if impact == 3 {
						hitWhileRising = rising
						break
					}
				}
				if d.chargeTime >= chargeHoldDelay {
					state = drawingStrike
				}
				rate := float32(1)
				if meleeTimed(state) {
					rate = s.actor.class.meleeRate()
				}
				s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, rate)
				s.sampleSwingTrail(s.actor, state, dt)
			}
			want := 3
			if wave {
				want = 1
			}
			if !released || impact != want {
				t.Fatalf("%s at %.0f Hz: R2 after R1 registered %d/%d", s.actor.class.id, math.Round(float64(1/dt)), impact, want)
			}
			if !wave && dt < .01 && !hitWhileRising {
				t.Fatal("third cut did not exercise the get-up case")
			}
		}
	})
}

func checkRenderedMaulImpact(t *testing.T, s *scene, origin rl.Vector3) {
	t.Helper()
	a := s.actor
	hand, ok := a.weaponPose(0)
	if !ok {
		t.Fatal("missing rendered maul")
	}
	mat := rl.MatrixMultiply(affineMatrix(hand), placedModel(a.model.Transform, s.playerDrawPos(), s.poseFacing()))
	lowest := rl.Vector3{Y: math.MaxFloat32}
	for _, mesh := range a.weapons[0].GetMeshes() {
		coords := unsafe.Slice(mesh.Vertices, int(mesh.VertexCount)*3)
		for i := 0; i < len(coords); i += 3 {
			p := rl.Vector3Transform(rl.NewVector3(coords[i], coords[i+1], coords[i+2]), mat)
			if p.Y < lowest.Y {
				lowest = p
			}
		}
	}
	if lowest.Y > origin.Y+.05 || floorDistance(lowest, origin) > .15 {
		t.Fatalf("wave %v appeared away from rendered hammer face %v", origin, lowest)
	}
	f := &s.level.combatFX
	if f.edges < 2 {
		t.Fatal("maul has no visible trail at impact")
	}
	edge := f.trail[f.edges-1]
	mid := rl.Vector3Lerp(edge.inner, edge.outer, .5)
	local := rl.Vector3Transform(mid, rl.MatrixInvert(mat))
	// The standard maul's block is at +Y; the longer -Y end is the handle.
	if local.Y < .1 || local.Y > .64 || abs32(local.X) > .39 || abs32(local.Z) > .13 {
		t.Fatalf("trail misses rendered maul head: socket-space midpoint %v", local)
	}
}

func TestV292ChargeAgainstPracticeBody(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1}, func(t *testing.T, s *scene) {
		if s.actor.class.id != "swordman" {
			return
		}
		d := &s.level.duel
		if !d.active || d.practice == nil {
			t.Fatal("lost the body on class change")
		}
		d.practice.demo = false
		start := s.pos
		face := rl.Vector3Subtract(d.pos, s.pos)
		face.Y = 0
		s.facing = facingDirection(face)
		s.yaw = float64(s.facing) * rl.Deg2rad
		const dt = 1. / 60
		at := int((s.actor.motion.play.ClipTime("Swing_Draw")+chargeHoldDelay)/dt) + 2
		released := false
		closest := floorDistance(d.pos, start)
		for frame := range at + 160 {
			state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
			click, alt := s.combatInput(dt, padMotion{secondary: attackButton{pressed: frame == 0, held: frame < at, released: frame == at}})
			s.fight(dt, &state, click, alt)
			released = released || d.playerAttack == chargedStrike
			closest = min(closest, floorDistance(s.pos, d.pos))
			if s.heroBody().overlaps(d.movementBody()) || rl.Vector3DotProduct(rl.Vector3Subtract(d.pos, s.pos), face) <= 0 {
				t.Fatalf("charge crossed the target at frame %d", frame)
			}
		}
		clearance := closest - s.heroBody().radius - d.foe().radius
		if !released || clearance > .002 || d.practice.hits == 0 {
			t.Errorf("blocked charge: released %v gap %.4f hits %d", released, clearance, d.practice.hits)
		}
	})
}

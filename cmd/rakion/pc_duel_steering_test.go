package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestDuelMapPins(t *testing.T) {
	at := rl.NewVector2(17, -5)
	d := duelMapOffset(at, rl.Vector2Add(at, rl.NewVector2(3, 4)), 160, true)
	if abs32(rl.Vector2Distance(d, at)-13) > .001 || d.X < at.X || d.Y < at.Y {
		t.Fatal("nearby rival is hidden or on the wrong side", d)
	}
	far := rl.NewVector2(130, 120)
	if duelMapOffset(at, far, 160, true) != far || rl.Vector2Length(duelMapOffset(rl.Vector2{}, far, 54, false)) > 44.001 {
		t.Fatal("map or radar edges")
	}
}

// Compare against the same clip without steering so root movement cannot
// mask an excessive slide. Exercise both seats and multiple simulation rates.
func TestV292DuelSteering(t *testing.T) {
	r := setupDuelRound(t)
	angle := func(a, b float32) float32 { return abs32(float32(math.Remainder(float64(a-b), 360))) }
	for id, c := range classes {
		for seat := range 2 {
			r.state.Next[seat] = uint8(id)
			for _, hz := range []int{30, 60, 120} {
				dt := float32(1) / float32(hz)
				tick := func(in duelControls) duelFighter {
					var command [2]duelControls
					command[seat] = in
					r.step(command, dt)
					return r.state.Fighters[seat]
				}
				b := &r.bodies[seat]
				r.reset()
				initial := tick(duelControls{Attack: true, Side: 1})
				if abs32(angle(initial.BodyYaw, initial.Facing)-90) > .002 || !isCombo(movementState(initial.Pose)) {
					t.Fatalf("%s J%d %d Hz: swing ignored side input (pose %d, heading %v / %v)", c.id, seat+1, hz, initial.Pose, initial.BodyYaw, initial.Facing)
				}
				for frame := 1; frame <= hz/5; frame++ {
					f := tick(duelControls{Turn: 1})
					goal := min(float32(8), 45*dt*float32(frame))
					if abs32(angle(f.BodyYaw, initial.BodyYaw)-goal) > .003 || angle(f.Facing, initial.Facing) < goal || angle(b.facing, f.BodyYaw) > .001 {
						t.Fatalf("%s J%d %d Hz: frame %d, camera %.2f, correction %.3f (want %.3f)", c.id, seat+1, hz, frame, angle(f.Facing, initial.Facing), angle(f.BodyYaw, initial.BodyYaw), goal)
					}
				}
				tick(duelControls{Jump: true})
				if !b.jumping || b.level.duel.blade != nil || b.level.duel.comboQueued {
					t.Fatalf("%s J%d: jumping kept a pending cut", c.id, seat+1)
				}
				endpoint := func(in duelControls) rl.Vector3 {
					r.reset()
					last := tick(duelControls{Attack: true, Forward: -1})
					for j := 0; b.level.duel.playerWait > 0 && j < 2*hz; j++ {
						last = tick(in)
					}
					return last.Pos
				}
				idle, slide := endpoint(duelControls{}), endpoint(duelControls{Forward: -1, Sprint: true})
				if dist := floorDistance(slide, idle); abs32(dist-meleeSlideDistance) > .002 {
					t.Errorf("%s J%d %d Hz: extra travel %.4f", c.id, seat+1, hz, dist)
				}
			}
		}
	}
}

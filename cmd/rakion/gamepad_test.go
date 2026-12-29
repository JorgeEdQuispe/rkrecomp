package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestStickMovement(t *testing.T) {
	for _, tc := range []struct{ x, y, length float32 }{
		{0, 0, 0}, {.15, .15, 0}, {0, -.61, .5}, {1, 0, 1}, {-1, -1, 1},
	} {
		got := stickInput(tc.x, tc.y, .22)
		if abs32(rl.Vector2Length(got)-tc.length) > .0001 || got.X*tc.x < 0 || got.Y*tc.y < 0 {
			t.Errorf("stick (%g,%g): got %v, want length %g in input direction", tc.x, tc.y, got, tc.length)
		}
	}
}

func TestPrimaryAttackAcrossDevices(t *testing.T) {
	press := attackButton{pressed: true, held: true}
	hold := attackButton{held: true}
	release := attackButton{released: true}
	for _, tc := range []struct{ pad, mouse, want attackButton }{
		{press, attackButton{}, press},
		{hold, press, hold},
		{release, hold, hold},
		{attackButton{}, release, release},
		{release, press, hold},
	} {
		if got := tc.pad.combined(tc.mouse); got != tc.want {
			t.Errorf("pad %+v, mouse %+v: got %+v, want %+v", tc.pad, tc.mouse, got, tc.want)
		}
	}
}

func TestPadPace(t *testing.T) {
	for _, tc := range []struct {
		strength                 float32
		classic, sprinting, dpad bool
		wantSpeed                float32
		wantWalk                 bool
	}{
		{.3, true, false, false, .75, true},
		{.6, true, false, false, 1.5, true},
		{.8, true, false, false, (1.5 + runSpeed) / 2, false},
		{1, true, false, false, runSpeed, false},
		{1, true, true, false, runSpeed * runSpeed / travelSpeed, false},
		{1, false, false, false, travelSpeed, false},
		{1, false, true, false, runSpeed, false},
		{1, true, false, true, 1.5, true},
	} {
		pad := padMotion{walk: rl.Vector3{Z: -tc.strength}, dpad: tc.dpad}
		scale, walking := pad.pace(tc.classic, tc.sprinting)
		if speed := scale * tc.strength; abs32(speed-tc.wantSpeed) > .0001 || walking != tc.wantWalk {
			t.Errorf("%+v: speed %g, walking %t", tc, speed, walking)
		}
	}
}

func TestPadRollAndArenaShortcut(t *testing.T) {
	p := padMotion{leftTriggerPressed: true}
	if p.roll(&geometry{}) || !p.roll(&geometry{practiceFloor: true}) || !p.roll(&geometry{waves: &waveRun{}}) || !p.roll(&geometry{tower: &towerRun{}}) {
		t.Fatal("neutral L2 should start a duel only in an arena")
	}
	p.walk.X = .5
	if !p.roll(&geometry{}) {
		t.Fatal("directional L2 restarted a duel")
	}
	p.leftTriggerPressed = false
	if p.roll(&geometry{practiceFloor: true}) {
		t.Fatal("rolled without pressing L2")
	}
}

func TestV292PadRoll(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, z := range []float32{-1, 0, 1} {
			resetMotionTarget(t, s, false)
			d := &s.level.duel
			d.pos.Z = -10
			before := s.pos
			pad := padMotion{leftTriggerPressed: true, walk: rl.Vector3{Z: z}}
			s.stepPlayer(1./60, rl.Vector3{}, pad, nil, false, false)
			want := rollFront
			if z > 0 {
				want = rollBack
			}
			if d.playerAttack != want || d.playerWait <= 0 || d.practice == nil {
				t.Fatalf("%s z=%g, roll=%d expected %d, remaining %.3f,single %t", s.actor.class.id, z, d.playerAttack, want, d.playerWait, d.practice != nil)
			}
			for frame := 0; frame < 180 && d.playerWait > 0; frame++ {
				s.stepPlayer(1./60, rl.Vector3{}, padMotion{}, nil, false, false)
			}
			if d.playerWait > 0 || floorDistance(before, s.pos) < .2 || (s.pos.Z > before.Z) != (z > 0) {
				t.Errorf("%s z=%g: %v to %v, cooldown %.3f", s.actor.class.id, z, before, s.pos, d.playerWait)
			}
		}
	})
}

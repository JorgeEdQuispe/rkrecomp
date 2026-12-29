package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestPadTrialInput(t *testing.T) {
	var r padTrial
	r.resetDevice(1, "A")
	r.step = padRelax
	r.scores[0][1] = 5
	r.scores[1][1] = 8
	r.resetDevice(1, "A")
	if r.step != padRelax || r.scores[0][1] != 5 {
		t.Fatal("same controller lost progress")
	}
	for _, slot := range []int32{2, 2, -1, 1} {
		name := "B"
		if slot == 2 && r.slot == 2 {
			name = "C"
		}
		r.resetDevice(slot, name)
		if r.step != 0 || r.scores[0][1] != 0 || r.scores[1][1] != 8 {
			t.Fatal("input crossed devices", r)
		}
		r.step = padStrike
		r.scores[0][1] = 6
	}
	s := scene{actor: &geometry{class: &classes[1]}, level: &geometry{practiceFloor: true}}
	r.step = padLeft
	r.tuning = standardInput
	r.input = padMotion{look: rl.Vector2{X: .55}, walk: rl.Vector3{X: -1}}
	if r.matches(&s, false, false, true) {
		t.Fatal("a wall stopped the actor")
	}
	r.speed = 3
	if r.matches(&s, false, false, false) {
		t.Fatal("camera did not turn")
	}
	if !r.matches(&s, false, false, true) {
		t.Fatal("did not see real turn")
	}
	r.input.dpad = true
	if r.matches(&s, false, false, true) {
		t.Fatal("D-pad substituted for stick")
	}
}

func TestV292PadTrial(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	g := gallery{mode: modeOptions{lesson: practiceFree, targets: practiceTargets()}}
	if err := g.enterLesson(&s); err != nil {
		t.Fatal(err)
	}
	s.mouseLook = true
	before := activeInput
	t.Cleanup(func() { activeInput = before })
	for _, layout := range []controls{modern, classic} {
		s.controls = layout
		for _, fps := range []int{30, 60, 120} {
			dt := float32(1) / float32(fps)
			for i, c := range classes {
				if err := s.selectClass(i); err != nil {
					t.Fatal(err)
				}
				for _, tuning := range []inputTuning{standardInput, {WalkZone: 50, LookZone: 50, StickSpeed: 25, MouseSpeed: 100}} {
					activeInput = tuning
					s.actor.equip(1)
					s.showHitboxes = true
					s.startPadTrial()
					r := s.checkingPad()
					for range fps {
						s.measurePad(dt, stickPair{}, padMotion{})
					}
					if r.step != 0 {
						t.Fatal("no device confirmed idle")
					}
					r.demo = true
					s.resetPadTrial()
					for tick := 0; tick < fps*13 && r.step < len(padTasks); tick++ {
						raw, pad := r.example(&s)
						s.measurePad(dt, raw, pad)
					}
					if r.step < len(padTasks) || r.scores[1][i] != 8 || r.scores[0][i] != 0 {
						t.Fatalf("%s %s at %d Hz, tuning %+v, stalled at step %d (%.2fs, speed %.2f, held %.2f), action %d clip %s, airborne %v, sprint %v, wait %.2f", c.id, layout, fps, tuning, r.step, r.elapsed, r.speed, r.held, s.level.duel.playerAttack, s.actor.motion.play.Name(), s.jumping, s.padSprinting, s.level.duel.playerWait)
					}
					s.endPadTrial()
					if s.checkingPad() != nil || s.padSprinting || s.guarding || !s.showHitboxes || s.actor.weaponSlot != 1 {
						t.Fatal("controls or loadout not restored")
					}
				}
			}
			t.Logf("%s %d Hz: all classes, both dead zones, no device receipts", layout, fps)
		}
	}
}

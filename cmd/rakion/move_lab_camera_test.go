package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func checkLabProjection(t *testing.T, l *moveLab, w, h int32) int {
	t.Helper()
	l.cameraFor(float32(w)/float32(h), float32(h))
	n := len(l.run.victims)
	top, bottom := float32(118), float32(h-168)
	if l.clean {
		top, bottom = 0, float32(h)
	}
	right := float32(w)
	if l.group && h > 640 && !l.clean {
		right -= 217
	}
	for frame, p := range l.framing.poses {
		cam := l.framing.camera(frame, 1)
		check := func(box rl.BoundingBox) {
			for _, x := range [2]float32{box.Min.X, box.Max.X} {
				for _, y := range [2]float32{box.Min.Y, box.Max.Y} {
					for _, z := range [2]float32{box.Min.Z, box.Max.Z} {
						point := rl.GetWorldToScreenEx(rl.NewVector3(x, y, z), cam, w, h)
						if !(point.X > 0 && point.X < right && point.Y >= top && point.Y < bottom) {
							t.Fatalf("%s %+v group=%t frame=%d %dx%d outside [%g,%g] at %v", l.world.actor.class.id, l.moves[l.move], l.group, frame, w, h, top, bottom, point)
						}
					}
				}
			}
		}
		check(p.body)
		check(p.weapon)
		for _, b := range p.victims[:n] {
			check(b)
		}
	}
	return len(l.framing.poses)
}

// The skyward grips and long Chaos swings cover more space than the
// character's standing pose, particularly with the controls on screen.
func TestV292MoveLabFraming(t *testing.T) {
	withPracticeHeroes(t, []int{0}, func(t *testing.T, src *scene) {
		l, err := newMoveLab(src, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		defer l.close()
		var moves, frames, views, signalMoves, signalFrames int
		for i := range classes {
			for j := range l.moves {
				l.move = j
				for _, l.group = range []bool{false, true} {
					if err := l.measure(); err != nil {
						t.Fatal(err)
					}
					moves++
					if len(l.framing.poses) != l.duration+1 {
						t.Fatal("camera samples", l.run.cmd)
					}
					for _, view := range []struct {
						w, h        int32
						orbit, tilt float64
						clean       bool
					}{{1070, 580, 0, 0, false}, {1070, 732, 1.5, -.15, false}, {1600, 900, -.48, .24, false}, {1280, 960, 2.03, .65, true}} {
						l.orbit, l.tilt, l.clean = view.orbit, view.tilt, view.clean
						views += checkLabProjection(t, l, view.w, view.h)
					}
					l.orbit, l.tilt, l.clean = 0, 0, false
					s := l.world
					var first int
					var initial weaponEffects
					for l.run.frame < l.duration {
						l.advance(1)
						frames++
						a := s.activeActor()
						fx := s.level.combatFX.weapon
						if signals := a.motion.weaponSignals(); signals != fx.flags {
							t.Fatalf("missing %s %s %s flags at %d: %v, want %v", a.class.id, l.run.form, l.run.cmd, l.run.frame, fx.flags, signals)
						}
						if fx.flags != (weaponSignals{}) {
							signalFrames++
							if first == 0 {
								first, initial = l.run.frame, fx
								signalMoves++
							}
						}
					}
					if first > 0 {
						if err := l.seek(first); err != nil {
							t.Fatal(err)
						}
						fx := s.level.combatFX.weapon
						if initial.flags != fx.flags || initial.count != fx.count || rl.Vector3DistanceSqr(initial.tip, fx.tip) > .0001 {
							t.Fatal("weapon effect changed after seek", s.actor.class.id, l.run.form, l.run.cmd, first, initial.tip, fx.tip)
						}
					}
				}
			}
			if i+1 < len(classes) {
				if err := l.nextClass(); err != nil {
					t.Fatal(err)
				}
			}
		}
		if moves != 174 || signalMoves < 72 {
			t.Fatal("moves", moves, signalMoves)
		}
		t.Logf("%d moves, %d frames, %d views, %d moves with effects (%d frames)", moves, frames, views, signalMoves, signalFrames)
	})
}

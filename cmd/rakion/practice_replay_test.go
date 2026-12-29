package main

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestPracticeReplayClock(t *testing.T) {
	s := scene{onFloor: true, level: &geometry{practiceFloor: true}, actor: &geometry{class: &classes[0], motion: &actorMotion{}}}
	var r practiceReplay
	var cam rl.Camera3D
	for _, speed := range []int{30, 60, 120} {
		for j := 0; j < speed*15; j++ {
			s.pos.X = float32(j)
			r.capture(&s, 1/float32(speed), practiceInput{}, cam)
		}
		end := r.at(r.n - 1)
		first := r.at(0)
		if end.pos.X != float32(speed*15-1) || end.time-first.time > 12.00001 || end.time-first.time < 11.95 || r.n > reviewFrames {
			t.Fatal("ring", speed, first.time, end.time, r.n)
		}
		if made := testing.AllocsPerRun(20, func() { r.capture(&s, 1/float32(speed), practiceInput{}, cam) }); made != 0 {
			t.Fatal("allocated on ring wrap", made)
		}
		r.at(3).hits = 2
		r.at(r.n / 2).hits = 1
		r.start(&s)
		if !r.open || r.cursor != r.n/2 || r.playing {
			t.Fatal("last impact", r.cursor)
		}
		r.nextContact(-1)
		if r.cursor != 3 {
			t.Fatal("previous impact")
		}
		r.nextContact(-1)
		if r.cursor != r.n/2 {
			t.Fatal("loop impact")
		}
		r.scrub(-.1)
		if r.cursor != 0 {
			t.Fatal("range", r.cursor)
		}
		for i, rate := range reviewRates {
			r.scrub(1.5)
			if r.cursor != r.n-1 {
				t.Fatal("end", r.cursor)
			}
			r.rate = i
			r.toggle()
			for range 20 {
				r.tick(.05)
			}
			if math.Abs(r.at(r.cursor).time-r.at(0).time-rate) > .04 {
				t.Fatal("playback rate", speed, rate, r.cursor)
			}
			r.goTo(r.n - 2)
			r.toggle()
			r.tick(.2)
			r.tick(.2)
			if r.playing || r.cursor != r.n-1 {
				t.Fatal("played past end")
			}
		}
		r.close()
		if r.open {
			t.Fatal("failed to return")
		}
		s.actor = &geometry{class: &classes[1], motion: &actorMotion{}}
		if r.ready(&s) {
			t.Fatal("old recording on a different model")
		}
		r.capture(&s, .03, practiceInput{}, cam)
		if r.n != 1 || r.ready(&s) {
			t.Fatal("old data after class change")
		}
	}

}

func TestPracticeReplaySnapshot(t *testing.T) {
	g := &geometry{practiceFloor: true}
	s := scene{onFloor: true, level: g, actor: &geometry{class: &classes[0], motion: &actorMotion{}}}
	g.combatFX.ballistics = []ballisticFlight{{age: .13}}
	g.combatFX.shots = []linearShot{{left: .15}}
	g.combatFX.contacts = []contactFlash{{left: .2}}
	g.combatFX.spent = []spentWeapon{{left: .4}}
	g.cast.bombs = []bombFlight{{age: .54}}
	var f reviewFrame
	f.save(&s, practiceInput{}, rl.Camera3D{})
	g.combatFX.shots[0].left = 0
	g.combatFX.contacts[0].left = 0
	g.combatFX.spent[0].left = 0
	g.combatFX.ballistics[0].age = 0
	g.cast.bombs[0].age = 0
	if f.effects.ballistics[0].age != .13 || f.effects.shots[0].left != .15 || f.effects.contacts[0].left != .2 || f.effects.spent[0].left != .4 || f.cast.bombs[0].age != .54 {
		t.Fatal("cached frame still uses live projectile storage")
	}
	for state := standing; state < firstGuardStep+8; state++ {
		f.rig.body.state = state
		if f.label() == "" || f.label() == "Movimiento" {
			t.Fatal("missing label", state)
		}
	}
}

func TestV292PracticeReplay(t *testing.T) {
	cases, frames := 0, 0
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		for _, group := range []bool{false, true} {
			for _, move := range moveSequences(s.actor) {
				run, err := move.start(s, practiceTargets()[0], group)
				if err != nil {
					t.Fatal(err)
				}
				var r practiceReplay
				var results moveResults
				var snapshot [][3]float32
				name := ""
				index := -1
				hits, damage := 0, 0
				for !run.complete(s) && run.frame < 600 {
					p := run.advance(s)
					results.observe(run.victims)
					r.capture(s, demoStep, practiceInput{left: p.primary, right: p.secondary}, s.viewCamera())
					if r.n != run.frame {
						t.Fatal("lost frame", move, r.n, run.frame)
					}
					f := r.at(r.n - 1)
					if f.count != len(run.victims) {
						t.Fatal("count", f.count)
					}
					hits += f.hits
					damage += f.damage
					if index < 0 || f.hits > 0 {
						index = r.n - 1
						m := s.activeActor().motion
						snapshot = slices.Clone(m.play.Positions)
						name = m.play.Name()
					}
					frames++
				}
				if !run.complete(s) || hits != results.hits || damage != results.damage {
					t.Fatal("incorrect totals", move, group, hits, damage, results)
				}
				a := s.activeActor()
				live := slices.Clone(a.motion.play.Positions)
				liveName := a.motion.play.Name()
				time, here, yaw := a.motion.time, s.pos, s.yaw
				r.start(s)
				if !r.open || hits > 0 && r.cursor != index {
					t.Fatal("opening frame", move, r.cursor, index)
				}
				r.goTo(index)
				var view scene
				var level geometry
				var world waveRun
				var enemies [6]stageCreature
				r.place(s, &view, &level, &world, &enemies)
				got := view.activeActor().motion.play
				if got.Name() != name || !slices.Equal(snapshot, got.Positions) || r.camera().Fovy <= 0 || view.level == s.level || view.effects != nil {
					t.Fatal("incorrect pose", move, name, got.Name())
				}
				if group {
					for i, c := range view.level.waves.enemies {
						if c.pos != r.at(index).targets[i].pos || &view.level.waves.enemies[i] == &s.level.waves.enemies[i] {
							t.Fatal("crossed targets", i)
						}
					}
				}
				r.close()
				if !slices.Equal(live, a.motion.play.Positions) || liveName != a.motion.play.Name() || time != a.motion.time || here != s.pos || yaw != s.yaw {
					t.Fatal("live pose changed", move, liveName, a.motion.play.Name(), time, a.motion.time)
				}
				cases++
			}
		}
		if err := s.startPractice(); err != nil {
			t.Fatal(err)
		}
		s.level.setChaosTime(0)
	})
	if cases != 174 {
		t.Fatal(cases)
	}
	t.Log("reviewed", cases, "runs", frames, "frames")
}

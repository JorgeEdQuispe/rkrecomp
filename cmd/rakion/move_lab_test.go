package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292MoveLab(t *testing.T) {
	withPracticeHeroes(t, []int{0}, func(t *testing.T, src *scene) {
		host, target := src.actor, src.level.duel.model.Meshes
		src.pos.X = 2
		src.actor.equip(1)
		l, err := newMoveLab(src, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		defer l.close()
		s := l.world
		if l.run.form != "secundaria" || s.actor == host || s.level == src.level || !s.level.practiceFloor || !s.level.measures.hidden {
			t.Fatal("missing private practice floor or weapon")
		}
		count := 0
		for i := range classes {
			if s.actor.class != &classes[i] {
				t.Fatal("unexpected class", i)
			}
			for j, move := range l.moves {
				count++
				l.move = j
				for _, l.group = range []bool{false, true} {
					if err := l.measure(); err != nil {
						t.Fatalf("%s/%+v: %v", s.actor.class.id, move, err)
					}
					for device := range 4 {
						name, keys := l.run.lesson(s.actor.class, device)
						if name == "" || keys == "" {
							t.Fatalf("missing controls for %s/%+v, device %d", s.actor.class.id, move, device)
						}
					}
					if len(l.marks) == 0 || l.marks[0].frame != 1 || l.run.frame != 0 || l.results.damage != 0 || l.duration < 60 {
						t.Fatalf("invalid sequence %+v", move)
					}
					if l.report.origin != s.pos {
						t.Fatal("report did not preserve initial hero position", move)
					}
					if l.group && s.actor.class.id == "ninja" && move.form == "secundaria" {
						v := &l.report
						switch move.cmd {
						case "I":
							// The central shuriken strikes slot 6 in front, with the lateral rays striking 4 and 5.
							if v.formationOffset() != 4 || v.positionName(5) != "6    Más cerca" || v.records[5].start.Z >= v.origin.Z {
								t.Fatal("wrong reference for the fan", v.origin, v.records[5].start)
							}
							for j, target := range v.records {
								if (target.total > 0) != (j >= 3) {
									t.Fatalf("fan slot %d, damage %d", j+1, target.total)
								}
							}
						case "carga":
							if v.formationOffset() != 0 || v.positionName(5) != "6    Espalda" || v.records[5].start.Z <= v.origin.Z {
								t.Fatal("descending stars did not start in the group", v.origin)
							}
						}
					}
					mesh := l.run.center.model.Meshes
					if err := l.seek(l.duration); err != nil {
						t.Fatal(err)
					}
					want := l.results
					if len(l.report.records) != len(l.run.victims) {
						t.Fatal("stale victim list")
					}
					total, falls, projectiles := 0, 0, 0
					for i, rec := range l.report.records {
						total += rec.total
						falls += rec.downCount
						if rec.blocked || floorDistance(l.run.victims[i].pos, rec.start) != rec.distance {
							t.Fatalf("wrong final state for %s/%+v #%d", s.actor.class.id, move, i)
						}
						for j, e := range rec.events {
							projectiles += int(e.projectiles)
							l.report.target, l.report.event = i, j
							at, ok := l.report.eventPosition()
							if !ok || at < 1 || at > l.duration || at != e.frame+1 {
								t.Fatal("invalid event position", e, at, l.duration)
							}
						}
					}
					if projectiles != want.projectiles || move.form == "secundaria" && move.cmd == "carga" && projectiles != map[bool]int{true: 6, false: 1}[l.group] {
						t.Fatalf("incorrect number of projectiles in %s/%+v: %d vs %d", s.actor.class.id, move, projectiles, want.projectiles)
					}
					if total != want.damage || falls != want.falls {
						t.Fatalf("%s/%+v group=%t: report %d/%d, live counts %+v", s.actor.class.id, move, l.group, total, falls, want)
					}
					wantPos, camera := s.pos, l.cameraFor(1.6, 660)
					if !l.run.complete(s) || camera.Fovy < 1 || math.IsNaN(float64(camera.Position.X)) {
						t.Fatalf("incomplete run %s/%+v", s.actor.class.id, move)
					}
					if (move.cmd == "combo" || move.cmd == "salto+I" && !l.group) && want.hits == 0 {
						t.Fatalf("no contacts in %s/%+v", s.actor.class.id, move)
					}
					if err := l.seek(l.duration / 2); err != nil {
						t.Fatal(err)
					}
					if l.tick(.2) != 0 || !l.paused {
						t.Fatal("paused demonstration advanced")
					}
					if err := l.seek(0); err != nil {
						t.Fatal(err)
					}
					if l.run.center.model.Meshes != mesh || l.run.frame != 0 || l.results != (moveResults{}) {
						t.Fatal("rewind did not clear counters and retain the mesh")
					}
					l.paused = false
					for n := 0; n < maxDemoFrames*2 && l.run.frame < l.duration; n++ {
						l.tick(1. / 37)
					}
					if l.results != want || s.pos != wantPos || l.run.frame != l.duration {
						t.Fatalf("%s/%+v group=%t: replay produced %+v at %v, expected %+v at %v", s.actor.class.id, move, l.group, l.results, s.pos, want, wantPos)
					}
				}
			}
			if err := l.nextClass(); err != nil {
				t.Fatal(err)
			}
		}
		if count != 87 {
			t.Fatal(count, "sequences")
		}
		l.group = false
		l.move = 4
		for _, frame := range []int{10, 40} {
			l.jumpAt = frame
			if err := l.measure(); err != nil {
				t.Fatal(err)
			}
			l.advance(l.duration)
			if (l.results.hits > 0) != (frame == 40) {
				t.Fatalf("mage aerial attack at %d: %+v", frame, l.results)
			}
		}
		l.move = 2 // Tornado has a fall with zero HP loss, then a release.
		if err := l.measure(); err != nil {
			t.Fatal(err)
		}
		report := &l.report
		for _, i := range []int{1, 0, 1} {
			if err := l.apply(src, labControls{action: "informe", frame: -1}); err != nil {
				t.Fatal(err)
			}
			if !report.open || report.target != 0 || len(report.records[0].events) != 2 {
				t.Fatal("Tornado has an unexpected timeline", report)
			}
			report.event = i
			if err := l.apply(src, labControls{action: "evento", frame: -1}); err != nil {
				t.Fatal(err)
			}
			if report.open || !report.marker || !l.paused || l.run.frame != []int{52, 116}[i] || l.run.center.knockedDown != (i == 0) || l.results.damage != 0 {
				t.Fatalf("report or seek error at %d: %+v", l.run.frame, report)
			}
		}
		l.move = 1 // Blessing has no hostile effect.
		if err := l.measure(); err != nil {
			t.Fatal(err)
		}
		if _, ok := report.eventPosition(); ok || report.marker || report.open {
			t.Fatal("stale event after changing moves")
		}
		l.move = 0
		for i := range l.targets {
			l.group = i%2 != 0
			l.target = i
			if err := l.measure(); err != nil {
				t.Fatal(l.targets[i].id, err)
			}
			if len(l.run.victims) == 6 != l.group || l.run.center.foe().name != l.targets[i].foe.name {
				t.Fatal("incorrect victim or formation", i)
			}
		}
		if err := l.seek(41); err != nil {
			t.Fatal(err)
		}
		saved := l.results
		for range 2 {
			if err := l.practice(src); err != nil {
				t.Fatal(err)
			}
			if !l.manual || l.run.frame != 0 || l.returnTo != 41 {
				t.Fatal("manual practice did not keep the return frame")
			}
			s.stepPlayer(.02, rl.Vector3{X: 1}, padMotion{}, nil, true, false)
		}
		if err := l.seek(l.returnTo); err != nil {
			t.Fatal(err)
		}
		if l.manual || l.run.frame != 41 || l.results != saved {
			t.Fatal("did not return to the same frame")
		}
		l.close()
		if src.actor != host || src.pos.X != 2 || src.actor.weaponSlot != 1 || src.level.duel.model.Meshes != target || src.level.waves != nil {
			t.Fatal("changed the host exercise")
		}
		t.Logf("%d movements, two formations and %d opponents", count, len(l.targets))
	})
}

package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func firePractice() *scene {
	s := &scene{level: motionLane(-34), actor: &geometry{class: &classes[0]}, mouseLook: true, onFloor: true}
	s.actor.chaosForm = &geometry{class: s.actor.class}
	foe := &opponent{character: true, radius: .19, height: 2}
	s.level.waves = &waveRun{enemies: []stageCreature{
		{encounter: encounter{stageFoe: foe, pos: rl.Vector3{Z: -12}, enemyHP: 500}},
		{encounter: encounter{stageFoe: foe, pos: rl.Vector3{X: -.85, Z: -6}, enemyHP: 500}},
	}}
	s.level.duel.startVitals(s.actor.class)
	s.level.duel.chaos.charge = 1
	s.level.setChaosTime(20)
	return s
}

func TestGuidedFire(t *testing.T) {
	for _, hz := range []int{20, 30, 60, 120, 144, 240} {
		for _, test := range []struct {
			mode string
			want [2]int
		}{
			{"crossing", [2]int{19, 19}}, {"ally", [2]int{38, 0}}, {"one wall", [2]int{19, 0}},
			{"covered", [2]int{}}, {"behind", [2]int{}}, {"dash", [2]int{}}, {"turn", [2]int{38}},
			{"warp", [2]int{}}, {"moving", [2]int{38}}, {"near lock", [2]int{38}},
		} {
			s := firePractice()
			e := s.level.waves.enemies
			first, second := &e[0].encounter, &e[1].encounter
			e[1].friendly = test.mode != "crossing"
			switch test.mode {
			case "near lock":
				first.pos.X = .83
			case "behind":
				first.pos.Z = 12
			case "covered", "one wall":
				right := float32(-.43)
				if test.mode == "covered" {
					right = 6
				}
				a, b, c, d := rl.NewVector3(-6, 0, -6), rl.NewVector3(right, 0, -6), rl.NewVector3(right, 4, -6), rl.NewVector3(-6, 4, -6)
				s.level.staticCollision = buildCollisionTree(appendFace(appendFace(nil, a, b, c), a, c, d))
			}
			wantLock := test.mode != "behind" && test.mode != "covered"
			marker := s.sightMarker()
			if marker.locked != wantLock {
				t.Fatalf("%s %d Hz: lock %v", test.mode, hz, marker)
			}
			s.launchChaosFire()
			q := &s.level.combatFX.fire
			if q.aim != marker.point || !q.view.flying() {
				t.Fatal("different reticle and launch positions")
			}
			if test.mode == "turn" {
				s.yaw = 3.14
			}
			if test.mode == "warp" {
				first.pos.X = 13
			}
			var damage [2]int
			for tick := range 2 * hz {
				dt := 1 / float32(hz)
				if test.mode == "moving" {
					first.pos.X += 5 * dt
				}
				if test.mode == "dash" {
					first.pos.X += 14 * dt
				}
				hits := s.advanceChaosFire(dt)
				for i, p := range []*encounter{first, second} {
					h := hits[p]
					if h.damage > 0 && (!h.knock || h.direct != 0 || float32(tick+1)*dt < .12) {
						t.Fatal("invalid fire impact", test.mode, tick, h)
					}
					damage[i] += h.damage
				}
			}
			if damage != test.want || q.view.visible() {
				t.Errorf("%s %d Hz: %v, want %v, visible %v", test.mode, hz, damage, test.want, q.view.visible())
			}
		}
	}
}

func TestV292GuidedDuel(t *testing.T) {
	r := setupDuelRound(t)
	r.state.FullStart = true
	for _, hz := range []int{30, 60, 120} {
		for k := range 2 {
			for _, reverse := range []bool{true, false} {
				r.state.Next[k], r.state.Next[1-k] = 0, 1
				r.reset()
				seen, burst, live := false, false, false
				if reverse {
					r.state.Fighters[k].Facing += 180
				}
				for f := range 3 * hz {
					var in [2]duelControls
					in[k] = duelControls{Chaos: f == 0, Heavy: f >= 2 && f < hz}
					in[1-k].Guard = true
					r.step(in, 1/float32(hz))
					v := r.state.Fighters[k].Effects.Fire
					if v != r.bodies[k].level.combatFX.fire.view {
						t.Fatal("fire disagreement", f)
					}
					seen = seen || v.flying()
					burst = burst || v.Bolts[0].Flash > 0
					live = v.visible()
					if f <= hz && r.state.Fighters[1-k].HP < 150 {
						t.Fatal("applied fire on release")
					}
				}
				got := r.state.Fighters[1-k]
				if (got.HP < 150) == reverse || !seen || !burst || live {
					t.Errorf("%d Hz seat %d reversed=%t: %d hp, %d armor, flight=%t burst=%t live=%t", hz, k, reverse, got.HP, got.Armor, seen, burst, live)
				}
			}
		}
	}
}

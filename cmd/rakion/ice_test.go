package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestIceFloor(t *testing.T) {
	lane := motionLane(-2.5)
	stack := lane.iceLine(rl.Vector3{}, 0, false)
	if stack[2] != stack[4] || stack[2].Z <= -2.5 || stack[2].Z >= -2.2 || stack[0].Z != -.55 {
		t.Fatal("ice at wall", stack)
	}
	for _, height := range []float32{0, .49, -.55, -1, .65} {
		var faces []collisionFace
		floor := func(start, end, y float32) {
			a, b := rl.NewVector3(-6, y, start), rl.NewVector3(-6, y, end)
			c, d := rl.NewVector3(6, y, end), rl.NewVector3(6, y, start)
			faces = appendFace(faces, a, b, c)
			faces = appendFace(faces, a, c, d)
		}
		floor(-1.86, 1, 0)
		floor(-7, -1.86, height)
		g := geometry{staticCollision: buildCollisionTree(faces), collisionMeshes: []collisionMesh{}}
		path := g.iceLine(rl.Vector3{}, 0, false)
		if height <= .5 && height >= -.6 {
			if abs32(path[4].Y-height) > .0001 || abs32(path[4].Z+4.55) > .0001 {
				t.Fatal("on step", height, path)
			}
		} else if path[2] != path[4] || path[2].Z < -1.86 || path[2].Z > -1.66 {
			t.Fatal("ledge", height, path)
		}
	}
	from := rl.NewVector3(1, 1.25, -.7)
	for _, p := range lane.iceLine(from, 20, true) {
		if p != from {
			t.Fatal("mid-air spell advanced", p)
		}
	}
}

func TestTripleIce(t *testing.T) {
	for _, hz := range []int{20, 30, 60, 120, 144, 240} {
		for _, pitch := range []float64{-.65, 0, .65} {
			s := scene{level: motionLane(-4.2), actor: &geometry{class: &classes[0]}, pitch: pitch}
			s.actor.chaosForm = &geometry{class: s.actor.class}
			m := &waveRun{}
			s.level.waves = m
			s.level.setChaosTime(20)
			foe := &opponent{character: true, radius: .15, height: 1.75}
			for k, p := range []rl.Vector3{{Z: -1.54}, {Z: -3.59}, {Z: -3.59, X: .68}, {Z: -3.59, X: -.68}, {Z: -4.51}, {Z: 1.55}, {Z: -1.54}, {Z: -3.59, Y: 2.55}, {Z: -3.4, X: 2.1}} {
				m.enemies = append(m.enemies, stageCreature{encounter: encounter{enemyHP: 999, pos: p, stageFoe: foe}, friendly: k == 6})
			}
			var damage, contacts [9]int
			dt, state := 1/float32(hz), standing
			for tick := 0; tick < hz; tick++ {
				s.stepCombatFX(dt)
				_, hits := s.chaosStep(dt, &state, tick == 0, false, nil)
				for i := range m.enemies {
					if h := hits[&m.enemies[i].encounter]; h.damage > 0 {
						if h.direct != h.damage || !h.knock || float32(tick)*dt+1e-5 < 11./60+iceInterval {
							t.Fatalf("%d Hz: early or weak hit at %d, %+v", hz, tick, h)
						}
						damage[i] += h.damage
						contacts[i]++
					}
				}
			}
			if damage != [9]int{66, 22, 22, 22} || contacts != [9]int{1, 1, 1, 1} {
				t.Fatalf("%d Hz %.2f: damage %v, hits %v", hz, pitch, damage, contacts)
			}
		}
	}
}

func TestIceArmor(t *testing.T) {
	var d encounter
	d.startVitals(&classes[1])
	d.receiveDamage(63, 42) // simultaneous 21 damage from a physical attack
	if d.playerHP != 97 || d.playerArmor != 140 || d.hurtArmor != 10 || d.hurtHP != 53 {
		t.Fatal(d.playerHP, d.playerArmor)
	}
	d.receiveDamage(120, 120)
	if d.playerHP != 0 || d.playerArmor != 140 || d.hurtArmor != 0 || d.hurtHP != 97 {
		t.Fatal("overkill consumed armor")
	}
}

func TestV292IceInDuel(t *testing.T) {
	r := setupDuelRound(t)
	r.state.FullStart = true
	for _, hz := range []int{30, 60, 120, 240} {
		for k := range 2 {
			r.state.Next[k], r.state.Next[1-k] = 0, 1
			r.reset()
			dt := 1 / float32(hz)
			first, seen := -1, false
			for f := 0; f < 2*hz; f++ {
				var in [2]duelControls
				in[k] = duelControls{Chaos: f == 0, Attack: f == 2, Hold: f == 2}
				in[1-k].Guard = true
				r.step(in, dt)
				p := r.state.Fighters[1-k]
				fx := r.state.Fighters[k].Effects
				if fx.GroundLeft > 0 {
					seen = true
					if fx.Ice.Lines != 3 || fx.Ice != r.bodies[k].level.combatFX.ice {
						t.Fatal("unsynchronized ice")
					}
				}
				if p.Armor != 150 {
					t.Fatal("ice removed armor", hz, k, p.Armor)
				}
				if p.HP < 150 && first < 0 {
					first = f
				}
			}
			if !seen || first < 0 || float32(first-2)*dt < .1832 {
				t.Fatal("missing or early ice", hz, k, first)
			}
		}
	}
}

func TestV292IceInBattle(t *testing.T) {
	r := setupDuelRound(t)
	for _, caster := range []int{0, 1} {
		a := battleWithRigs(r)
		m := a.players[caster].body.level.waves
		seat := 1 - caster
		for i := range a.players {
			a.players[i].shield = 0
			a.syncPlayer(i)
		}
		a.refreshView(caster)
		c := &m.enemies[0]
		before := c.enemyHP
		c.enemyHP -= 52
		d := &a.players[seat].body.level.duel
		hp, ap := d.playerHP, d.playerArmor
		a.resolveHit(m, 0, before, 42, meleeStrike, 1./60)
		if d.playerHP != hp-47 || d.playerArmor != ap-5 || a.players[caster].damage != 52 {
			t.Fatalf("seat %d: %d HP %d AP %d dealt", caster, hp-d.playerHP, ap-d.playerArmor, a.players[caster].damage)
		}
	}
}

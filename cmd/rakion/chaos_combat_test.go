package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestClassMovementRelativeToNinja(t *testing.T) {
	originalRun := map[string]float32{"ninja": 9.5, "swordman": 9.375, "blacksmith": 9, "battlebow": 8.75, "mage": 8.125}
	for i := range classes {
		class := &classes[i]
		s := scene{actor: &geometry{class: class}, level: &geometry{}}
		s.actor.chaosForm = &geometry{class: class}
		for _, duration := range []float32{0, chaosDuration} {
			s.level.setChaosTime(duration)
			wantRun := originalRun[class.id] * .95
			if diff := abs32(s.classSpeed(runSpeed) - wantRun); diff > .0001 {
				t.Fatalf("%s, Chaos %v: run speed %v", class.id, duration, s.classSpeed(runSpeed))
			}
			if diff := abs32(s.classSpeed(travelSpeed) - wantRun*7/9.5); diff > .0001 {
				t.Fatalf("%s, Chaos %v: trot speed %v", class.id, duration, s.classSpeed(travelSpeed))
			}
		}
	}
}

func TestChaosWaveImpact(t *testing.T) {
	hero := &geometry{class: &classes[0]}
	hero.chaosForm = &geometry{class: hero.class}
	m := &waveRun{target: -1, data: &rkassets.WaveStage{Limit: 30}}
	s := scene{actor: hero, level: &geometry{waves: m, duel: encounter{playerHP: 100}}}
	for i := range 4 {
		m.enemies = append(m.enemies, stageCreature{
			encounter: encounter{enemyHP: 50, pos: rl.NewVector3(float32(i), 0, -4)},
			dummy:     true, friendly: i == 1, immortal: i == 2, chaos: 1,
		})
	}
	s.level.setChaosTime(chaosDuration)
	state := standing
	m.update(&s, .05, &state, false, true, false)
	if !s.level.combatFX.fire.view.flying() || m.enemies[0].enemyHP != 50 || m.kills != 0 || m.cp != 0 || m.chaosPoints != 0 {
		t.Fatal("double fire applied damage or rewards before impact")
	}
	for range 6 {
		m.update(&s, .05, &state, false, false, false)
	}
	if m.kills != 1 || m.cp != killCP || m.chaosPoints != 1 || m.enemies[0].hitMove != "range_shoot_r" {
		t.Fatalf("double fire: kills %d, CP %d, Chaos %d, move %q", m.kills, m.cp, m.chaosPoints, m.enemies[0].hitMove)
	}
	for _, c := range m.enemies[1:] {
		if c.enemyHP != 50 {
			t.Fatalf("unexpected splash damage: %d", c.enemyHP)
		}
	}
}

func TestChaosPrayerRecipients(t *testing.T) {
	ally := opponent{hp: 150, character: true}
	cell := opponent{hp: 150}
	m := &waveRun{}
	for _, v := range []struct {
		foe      *opponent
		friendly bool
		hp       int
		distance float32
	}{
		{&ally, true, 50, 10}, {&ally, true, 145, 1}, {&ally, true, 50, 10.1},
		{&ally, false, 50, 1}, {&cell, true, 50, 1}, {&ally, true, 0, 1},
	} {
		m.enemies = append(m.enemies, stageCreature{encounter: encounter{stageFoe: v.foe, enemyHP: v.hp, pos: rl.Vector3{Z: v.distance}}, friendly: v.friendly})
	}
	s := scene{actor: &geometry{class: &classes[0]}, level: &geometry{waves: m, duel: encounter{playerHP: 10, playerArmor: 5}}}
	s.actor.chaosForm = &geometry{class: s.actor.class}
	s.level.setChaosTime(30)
	both := attackButton{pressed: true, held: true}
	s.chaosInput(.01, both, both, true)
	state := standing
	s.chaosStep(.01, &state, false, false, nil)
	for i, want := range []int{95, 150, 50, 50, 95, 0} {
		if got := m.enemies[i].enemyHP; got != want {
			t.Fatalf("prayer recipient %d: hp %d, want %d", i, got, want)
		}
	}
	if state != chaosPrayer || s.level.duel.playerHP != 10 || s.level.duel.playerArmor != 5 || len(s.level.combatFX.heals) != 3 {
		t.Fatal("wrong prayer effects")
	}
}

func TestDamageByVictim(t *testing.T) {
	for _, v := range []struct {
		class                  int
		move                   movementState
		strength, cell, avatar int
	}{
		{0, projection, 50, 53, 45}, {1, thrust, 35, 40, 35}, {2, attacking, 25, 23, 23},
		{3, attacking, 45, 37, 36}, {4, chargedStrike, 65, 96, 81}, {4, backGrip, 60, 85, 72},
	} {
		c := &classes[v.class]
		if cell, avatar := c.hitDamage(v.strength, v.move, &opponent{}), c.hitDamage(v.strength, v.move, &opponent{character: true}); cell != v.cell || avatar != v.avatar {
			t.Fatalf("%s %d: cell=%d character=%d", c.id, v.move, cell, avatar)
		}
	}
}

func TestChaosTechniques(t *testing.T) {
	for i := range classes {
		class := &classes[i]
		t.Run(class.id, func(t *testing.T) {
			target := encounter{pos: rl.NewVector3(0, 0, -2), enemyHP: 500}
			m := &waveRun{target: 0, enemies: []stageCreature{{encounter: target}, {encounter: target, friendly: true}}}
			s := scene{actor: &geometry{class: class}, level: &geometry{waves: m}}
			s.actor.chaosForm = &geometry{class: class}
			s.level.setChaosTime(chaosDuration)
			targetPtr := &m.enemies[0].encounter
			state := standing
			cast := func(primary, secondary bool) chaosImpact {
				active, hits := s.chaosStep(.05, &state, primary, secondary, targetPtr)
				if !active || hits[&m.enemies[1].encounter].damage != 0 {
					t.Fatalf("Chaos inactive or damaged ally: %v", hits)
				}
				return hits[targetPtr]
			}
			switch class.id {
			case "battlebow":
				for frame := range 21 {
					got := cast(true, false).damage
					if (frame%10 == 0) != (got == 25) {
						t.Fatalf("quick shot frame %d: damage %d", frame, got)
					}
				}
				s.level.duel.playerWait = 0
				s.level.combatFX.chaosTraces = nil
				if !cast(false, true).knock || len(s.level.combatFX.chaosTraces) != 5 {
					t.Fatal("missing five-arrow fan")
				}
			case "mage":
				if cast(true, false).damage != 0 {
					t.Fatal("ice preceded the windup")
				}
				damage := 0
				for range 13 {
					hit := cast(false, false)
					damage += hit.damage
				}
				if s.level.combatFX.ice.Lines != 3 || damage != 75 {
					t.Fatal("missing projection", damage)
				}
				s.level.duel.playerWait = 0
				if hit := cast(false, true); hit.damage != 0 || !s.level.combatFX.fire.view.flying() {
					t.Fatal("instant hit", hit)
				}
				if hit := s.advanceChaosFire(.15)[targetPtr]; hit.damage != 44 || !hit.knock {
					t.Fatal("double fire", hit)
				}
			case "ninja":
				cast(false, true)
				if len(s.level.combatFX.chaosTraces) != 0 {
					t.Fatal("volley before launch")
				}
				cast(false, false)
				if len(s.level.combatFX.chaosTraces) != 9 {
					t.Fatal("first volley")
				}
				for range 8 {
					cast(false, false)
				}
				if len(s.level.combatFX.chaosTraces) != 18 {
					t.Fatal("second volley")
				}
			case "blacksmith":
				targetPtr.pos.Z = -4.9
				for range 2 {
					if cast(true, false).damage != 0 {
						t.Fatal("early shockwave")
					}
					s.level.duel.playerWait = 0
				}
				if !cast(true, false).knock || s.level.combatFX.ringRadius != 5 {
					t.Fatal("missing third-hit shockwave")
				}
			case "swordman":
				if hit := cast(false, true); hit.damage == 0 || hit.knock {
					t.Fatal("charged dash", hit)
				}
				s.level.duel.playerWait = 0
				both := attackButton{held: true, pressed: true}
				left, right := s.chaosInput(.05, both, both, true)
				if hit := cast(left, right); state != guardSpecial || !hit.knock {
					t.Fatal("missing stab finisher", hit)
				}
			}
			s.level.setChaosTime(0)
			if active, hits := s.chaosStep(.05, &state, false, false, targetPtr); active || len(hits) != 0 || s.level.duel.playerWait != 0 {
				t.Fatal("technique survived expiration")
			}
		})
	}
}

func TestChaosShotAfterTransformation(t *testing.T) {
	// The last cast can still be flying when the transformation ends.
	// Tutorial contacts must identify the projectile, not the current pose.
	for _, hz := range []int{20, 30, 60, 120, 240} {
		hero := &geometry{class: &classes[0]}
		hero.chaosForm = &geometry{class: hero.class}
		m := &waveRun{target: -1, data: &rkassets.WaveStage{Limit: 30}}
		s := scene{actor: hero, level: &geometry{waves: m, duel: encounter{playerHP: 100}}}
		m.enemies = []stageCreature{{encounter: encounter{enemyHP: 100, pos: rl.Vector3{Z: -12}}, dummy: true}}
		s.level.setChaosTime(.12)
		state := standing
		dt := 1 / float32(hz)
		for tick := range hz {
			m.update(&s, dt, &state, false, tick == 0, false)
			if tick < hz/6 && m.enemies[0].enemyHP != 100 {
				t.Fatal("premature damage")
			}
		}
		foe := m.enemies[0]
		if foe.enemyHP != 56 || foe.hitMove != "range_shoot_r" || s.level.combatFX.fire.view.visible() {
			t.Errorf("%d Hz: health %d, clip %q, last impact %.3f", hz, foe.enemyHP, foe.hitMove, foe.hitTime)
		}
	}
}

package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The arena brain must feed the same button edges and charge clock as a
// human. A visible pair of flames alone is not a damaging Fire Ball.
func TestArenaMageCasting(t *testing.T) {
	for _, hz := range []int{20, 30, 60, 120} {
		for _, difficulty := range []int{trainingBot, regularBot, veteranBot} {
			a := testBattle(soloBattle)
			a.lineup[0].difficulty = difficulty
			s := a.players[0].body
			s.actor = &geometry{class: &classes[0], weaponSlot: 1, integratedWeapon: true}
			s.mouseLook = true
			s.level.collisionMeshes = []collisionMesh{}
			s.level.duel.startVitals(s.actor.class)
			target := &a.field.enemies[0].encounter
			target.pos = rl.Vector3{Z: -10}
			target.enemyHP = 100
			dt := 1 / float32(hz)
			var fire, bomb int
			for tick := 0; tick < 7*hz; tick++ {
				pad, _, _ := a.botInput(0, dt)
				s.readCombat(dt, pad, false)
				c := &s.level.cast
				if c.flying == fireBall && c.held < fireBallCharge {
					t.Fatalf("%d Hz, difficulty %d: released after %.3f s", hz, difficulty, c.held)
				}
				for _, hit := range s.spellStep(dt) {
					if !hit.reaches(s.level, target) {
						continue
					}
					switch hit.spell {
					case fireBall:
						fire++
					case magicBomb:
						bomb++
					}
				}
				s.advancePlayerSwing(&s.level.duel, dt)
			}
			if fire != 1 || bomb < 1 {
				t.Fatalf("%d Hz, difficulty %d: %d fire hits, %d bomb hits", hz, difficulty, fire, bomb)
			}
		}
	}
}

func TestBotInterruptedCast(t *testing.T) {
	const dt = float32(1. / 60)
	for _, skill := range []int{trainingBot, regularBot, veteranBot} {
		a := testBattle(soloBattle)
		a.lineup[0].difficulty = skill
		s := a.players[0].body
		s.actor = &geometry{class: &classes[0], weaponSlot: 1, integratedWeapon: true}
		s.mouseLook = true
		s.level.collisionMeshes = []collisionMesh{}
		d := &s.level.duel
		d.startVitals(s.actor.class)
		a.field.enemies[0].pos.Z = -10
		a.field.enemies[0].enemyHP = 100
		for range 8 {
			pad, _, _ := a.botInput(0, dt)
			s.readCombat(dt, pad, false)
		}
		if s.level.cast.charging != fireBall {
			t.Fatal("missing first charge")
		}
		// A real standing hit cancels the charge and plays a reaction.
		s.level.cast.charging = noSpell
		d.playerAttack, d.playerWait = struckStanding, .25
		for tick := 0; tick < 15; tick++ {
			pad, _, _ := a.botInput(0, dt)
			if pad.secondary.held || pad.secondary.released != (tick == 0) {
				t.Fatalf("skill %d: stale input on frame %d: %+v", skill, tick, pad.secondary)
			}
			s.readCombat(dt, pad, false)
			d.playerWait = max(0, d.playerWait-dt)
		}
		d.playerAttack, d.playerWait = standing, 0
		for range 60 {
			pad, _, _ := a.botInput(0, dt)
			s.readCombat(dt, pad, false)
			if s.level.cast.charging == fireBall {
				break
			}
		}
		if s.level.cast.charging != fireBall || s.level.cast.held > 0 {
			t.Fatalf("skill %d: did not restart from zero", skill)
		}
	}
}

func TestVeteranRecoveryButtons(t *testing.T) {
	for hero := range classes {
		for slot := range 2 {
			a := testBattle(soloBattle)
			a.lineup[0].difficulty = veteranBot
			s := a.players[0].body
			s.actor = &geometry{class: &classes[hero], weaponSlot: slot, integratedWeapon: true}
			s.mouseLook = true
			s.level.collisionMeshes = []collisionMesh{}
			s.level.duel.startVitals(s.actor.class)
			s.level.duel.playerAttack, s.level.duel.playerWait = fallBack, .6
			a.field.enemies[0].pos.Z = -1
			a.field.enemies[0].enemyHP = 100
			// Even an interrupted draw has to be released before a new
			// button press can register as the wake-up attack.
			a.players[0].brain = battleBrain{lastPrimary: true, hold: .35}
			presses := 0
			for frame := range 6 {
				pad, _, _ := a.botInput(0, 1./60)
				if frame == 0 && !pad.primary.released {
					t.Fatal("stale primary after knockdown")
				}
				if pad.primary.pressed || pad.secondary.pressed {
					presses++
				}
				s.readCombat(1./60, pad, false)
			}
			if s.level.duel.wakeChoice != riseAttack || presses != 1 {
				t.Errorf("%s slot %d: %d counterattacks, wake choice %d", classes[hero].id, slot, presses, s.level.duel.wakeChoice)
			}
		}
	}
}

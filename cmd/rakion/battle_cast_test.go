package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Start the final frame of a real charge with the enemy now in melee
// range. The button release must reach combat before a weapon switch.
func TestV292BotRelease(t *testing.T) {
	r := setupDuelRound(t)
	const dt = 1. / 60
	for _, actor := range r.roster[0] {
		a := testBattle(soloBattle)
		p, target := &a.players[0], a.avatar(1)
		a.lineup[0].difficulty = veteranBot
		b := p.body
		actor.equip(1)
		b.actor, b.mouseLook = actor, true
		b.level.collisionMeshes = []collisionMesh{}
		d, c := &b.level.duel, &b.level.cast
		d.startVitals(actor.class)
		target.stageFoe = &opponent{character: true, radius: .3, height: 1.8}
		target.pos.Z, target.facing, target.enemyHP = -1, 180, 130
		p.brain = battleBrain{hold: dt / 2, wait: .16}
		switch actor.class.id {
		case "mage":
			c.charging, c.held = fireBall, fireBallCharge
			p.brain.secondary, p.brain.lastSecondary = true, true
		case "ninja":
			d.chargeTime = rainCharge
			p.brain.secondary, p.brain.lastSecondary = true, true
		default:
			d.bowDrawn, d.bowHeld, p.brain.lastPrimary = true, bowDrawTime, true
		}
		pad, _, jump := a.botInput(0, dt)
		if jump || pad.guardHeld || actor.changingWeapon() || actor.weaponSlot != 1 {
			t.Errorf("%s discarded the charge at release", actor.class.id)
			continue
		}
		primary, _ := b.readCombat(dt, pad, false)
		switch actor.class.id {
		case "mage":
			if c.flying != fireBall || c.charging != noSpell {
				t.Fatal("lost fireball on release")
			}
		case "ninja":
			if d.request != fallingStars {
				t.Fatal("lost shuriken rain on release")
			}
		default:
			if !primary || d.bowDrawn {
				t.Fatal("lost ranged attack", actor.class.id)
			}
		}
	}
}

func TestV292BotDagger(t *testing.T) {
	r := setupDuelRound(t)
	actor := r.roster[0][1]
	for _, tc := range []struct {
		skill    int
		distance float32
		swap     bool
	}{{regularBot, 15, false}, {veteranBot, 15, true}, {veteranBot, 19, false}} {
		a := testBattle(soloBattle)
		b, target := a.players[0].body, a.avatar(1)
		a.lineup[0].difficulty = tc.skill
		actor.equip(0)
		b.actor, b.mouseLook = actor, true
		b.level.collisionMeshes = []collisionMesh{}
		a.route = buildArenaPath(b.level)
		b.level.duel.startVitals(actor.class)
		target.stageFoe = &opponent{character: true, radius: .3, height: 1.8}
		target.pos.Z, target.enemyHP = -tc.distance, 130
		pad, _, _ := a.botInput(0, 1./60)
		if (actor.weaponSlot == 1) != tc.swap || pad.primary.pressed || pad.secondary.pressed {
			t.Fatal("unexpected dagger approach", tc, actor.weaponSlot)
		}
	}
}

func TestV292BotGolemApproach(t *testing.T) {
	actor := setupDuelRound(t).roster[0][0]
	for _, tc := range []struct {
		skill         int
		carrier       bool
		distance      float32
		start, expect int
	}{
		{regularBot, false, 45, 0, 0}, // Keep running towards the distant gold golem.
		{regularBot, true, 45, 1, 1},  // The sword bearer can disappear through a portal.
		{veteranBot, false, 18, 0, 1}, // Ready a spell on a clear approach.
		{veteranBot, false, 10, 0, 0}, // Already close enough to commit to the wand.
		{regularBot, false, 10, 1, 1}, // No need to put away a ready casting weapon.
		{trainingBot, false, 10, 0, 1},
	} {
		a := testBattle(golemBattle)
		a.lineup[0].difficulty = tc.skill
		b := a.players[0].body
		actor.equip(tc.start)
		b.actor, b.mouseLook = actor, true
		b.level.collisionMeshes = []collisionMesh{}
		a.route = buildArenaPath(b.level)
		b.level.duel.startVitals(actor.class)
		target := &a.field.enemies[a.gold]
		if tc.carrier {
			target.enemyHP, a.carrier = 0, 1
			target = a.avatar(1)
			target.class, target.enemyHP = "swordman", 130
			target.stageFoe = &opponent{character: true, radius: .3, height: 1.8}
		}
		target.pos = rl.Vector3{Z: -tc.distance}
		pad, _, _ := a.botInput(0, 1./60)
		if actor.weaponSlot != tc.expect || tc.distance > 30 && pad.walk == (rl.Vector3{}) {
			t.Errorf("%+v: equipped %d, movement %v", tc, actor.weaponSlot, pad.walk)
		}
	}
}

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

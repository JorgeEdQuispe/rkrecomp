package main

import "log"

// A fighter earns the same beads as the human. Spend them in a live
// engagement, never while running across the map, swapping or getting up.
func (a *arenaBattle) tryBotChaos(i int, target *stageCreature, dist float32, visible bool) {
	p := &a.players[i]
	b := p.body
	d, m := &b.level.duel, b.level.waves
	if i == 0 && !a.series.cpu || a.lineup[i].difficulty == trainingBot || p.chaosUnavailable ||
		!m.chaosReady() || a.field.finished || !visible || target.friendly ||
		target.enemyHP <= 0 || target.immortal || b.jumping || b.actor.changingWeapon() ||
		p.brain.hold > 0 || d.playerWait > 0 || d.bowDrawn || b.level.cast.charging != noSpell {
		return
	}
	reach := float32(5)
	switch b.actor.class.id {
	case "battlebow":
		reach = 24
	case "ninja", "mage":
		reach = 12
	}
	if dist > reach {
		return
	}
	if err := b.actor.prepareChaos(b.shader); err != nil {
		log.Print(err)
		p.chaosUnavailable = true
		return
	}
	m.activateChaos()
	b.activeActor().motion.hasPoseYaw = false
	p.brain = battleBrain{lastDamage: p.damage}
	b.guarding = false
	a.announce(p.name + "   ·   Caos")
}

func (a *arenaBattle) needsPrayer(i int) bool {
	for j := range a.players {
		if a.prayerTarget(i, j) {
			d := &a.players[j].body.level.duel
			if 10*d.playerHP <= 7*d.hero.maxHealth() {
				return true
			}
		}
	}
	return false
}

// Use button edges and the regular combat clock. The bot may lose a
// charge to a hit, miss its target or strike a wall just like the hero.
func (a *arenaBattle) chooseChaosAttack(i int, target *stageCreature, dist float32) {
	p := &a.players[i]
	b, brain := p.body, &p.brain
	d := &b.level.duel
	id := b.actor.class.id
	if d.playerWait > 0 {
		// Queue the next melee link, never a charge during recovery.
		if d.comboBranchAt > 0 && !d.comboQueued {
			brain.hold, brain.wait = .08, .28
		}
		return
	}
	brain.hold, brain.wait = .08, .31
	special := false
	switch id {
	case "battlebow":
		special = dist < chaosMeleeReach && brain.turn%3 == 1
		brain.secondary = brain.turn%3 == 0
		brain.hold, brain.wait = .61, .79
	case "mage":
		special = a.needsPrayer(i)
		brain.secondary = dist > 4.4 || brain.turn%3 == 0
	case "ninja":
		special = dist < chaosMeleeReach && brain.turn%4 == 0
		brain.secondary = dist > 2.5 || target.guardsFrom(b.pos)
	default:
		special = dist < chaosMeleeReach && brain.turn%5 == 0
		brain.secondary = target.guardsFrom(b.pos) || brain.turn%7 == 0
	}
	if special {
		brain.chord = true
		brain.hold, brain.wait = .08, .85
	} else if brain.secondary {
		brain.hold, brain.wait = chaosChargeTime+.08, 1.05
	}
}

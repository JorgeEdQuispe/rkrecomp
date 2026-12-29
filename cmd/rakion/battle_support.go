package main

import rl "github.com/gen2brain/raylib-go/raylib"

// A wave enemy is a view of HP + armour, reordered for each observer.
// Always heal the actual player so refreshing a view cannot undo the spell.
func (a *arenaBattle) prayerTarget(caster, ally int) bool {
	p, q := &a.players[caster], &a.players[ally]
	if caster == ally || p.team != q.team || q.body.jumping || !prayerContact(p.body.pos, q.body.pos) {
		return false
	}
	d := &q.body.level.duel
	return d.playerHP > 0 && d.playerHP < d.hero.maxHealth()
}

func (a *arenaBattle) collectBlessings(caster int) {
	p := &a.players[caster]
	b := &p.body.level.blessings
	remaining := b.lights[:0]
	for _, light := range b.lights {
		// Check the caster first, then allies, even if the caster is waiting
		// for a respawn. Each light can be picked up exactly once.
		used := false
		for order := range a.players {
			i := (caster + order) % len(a.players)
			q := &a.players[i]
			if q.team != p.team {
				continue
			}
			g := q.body.level
			if light.collect(q.body.pos, &g.duel.playerHP, g.duel.hero.maxHealth(), &g.combatFX, healingPlayer) {
				a.syncPlayer(i)
				used = true
				break
			}
		}
		if !used {
			remaining = append(remaining, light)
		}
	}
	b.lights = remaining
}

func (a *arenaBattle) strikeBlessings(attacker int, strike combatSample) {
	p := &a.players[attacker]
	source := rl.Vector3Add(p.body.pos, up)
	for i := range a.players {
		q := &a.players[i]
		if q.team != p.team && len(q.body.level.blessings.lights) > 0 {
			q.body.strikeBlessings(source, strike)
		}
	}
}

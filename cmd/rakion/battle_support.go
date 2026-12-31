package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Seek only a reachable nearby heal. Use the shared item state and the
// team's lights, so several bots cannot consume different copies of a vial.
// Collection still requires ordinary foot contact in the battle loop.
func (a *arenaBattle) seekHeal(seat int, threat float32) rl.Vector3 {
	p := &a.players[seat]
	b, r := p.body, &p.brain
	d := &b.level.duel
	if a.lineup[seat].difficulty == trainingBot || seat == a.carrier || threat < 4 ||
		a.order != orderFree && p.team == 0 && a.canOrder() ||
		b.jumping || b.actor.changingWeapon() || d.playerWait > 0 || r.hold > 0 || r.block > 0 ||
		d.playerHP <= 0 || d.playerHP > d.hero.maxHealth()-20 || d.bowDrawn || b.level.cast.charging != noSpell {
		return rl.Vector3{}
	}
	radius := float32(3.5)
	if d.playerHP*2 < d.hero.maxHealth() || a.isLeader(seat) {
		radius = 6
	}
	radius = min(radius, threat*.65)
	var walk rl.Vector3
	consider := func(feet rl.Vector3) {
		delta := rl.Vector3Subtract(feet, b.pos)
		if abs32(delta.Y) > maxStepUp {
			return
		}
		delta.Y = 0
		distance := rl.Vector3Length(delta)
		if distance < .05 || distance >= radius {
			return
		}
		dir := rl.Vector3Scale(delta, 1/distance)
		if b.botLane(dir, distance) {
			radius, walk = distance, dir
		}
	}
	for _, item := range a.players[0].body.level.items.placements {
		if !item.collected {
			m := item.transform
			consider(rl.NewVector3(m.M12, m.M13, m.M14))
		}
	}
	for i := range a.players {
		if ally := &a.players[i]; ally.team == p.team {
			for _, light := range ally.body.level.blessings.lights {
				consider(rl.Vector3Subtract(light.pos, rl.Vector3{Y: .55}))
			}
		}
	}
	return rl.Vector3RotateByAxisAngle(walk, up, -float32(b.yaw))
}

// Leave a light on the route when the mage or a nearby teammate has
// lost enough health to use it. The wand needs a long uninterrupted draw.
// Check every local threat even if orders point at a distant objective.
func (a *arenaBattle) prepareBlessing(seat int) bool {
	p := &a.players[seat]
	b, r := p.body, &p.brain
	g, d := b.level, &b.level.duel
	if a.lineup[seat].difficulty == trainingBot || seat == a.carrier ||
		a.order != orderFree && p.team == 0 && a.canOrder() ||
		!b.basicMeleeReady() || b.actor.class.id != "mage" || b.actor.motion.play == nil ||
		d.playerWait > 0 || d.chargeTime > 0 || d.hurtLeft > 0 || r.hold > 0 || r.wait > 0 ||
		r.block > 0 || r.technique > 0 || r.lastSecondary || g.blessings.casts >= 4 {
		return false
	}
	needed := false
	for j := range a.players {
		q := &a.players[j]
		if q.team != p.team {
			continue
		}
		for _, light := range q.body.level.blessings.lights {
			if rl.Vector3DistanceSqr(b.pos, light.pos) < 5*5 {
				return false
			}
		}
		ally := &q.body.level.duel
		if ally.playerHP > 0 && ally.playerHP <= ally.hero.maxHealth()-25 &&
			(j == seat || a.avatar(j).canSeeWithin(g, b.pos, 3.5)) {
			needed = true
		}
	}
	if !needed {
		return false
	}
	for i := range g.waves.enemies {
		c := &g.waves.enemies[i]
		if !c.friendly && c.enemyHP > 0 &&
			(rl.Vector3DistanceSqr(c.pos, b.pos) < 7*7 || c.canSeeWithin(g, b.pos, 22)) {
			return false
		}
	}
	r.startCharge(b)
	r.change, r.technique, r.advance = r.wait, 8, 0
	return true
}

func (r *battleBrain) startCharge(b *scene) {
	r.chord, r.secondary = false, true
	r.hold = chargeHoldDelay + b.actor.motion.play.ClipTime("Swing_Draw") + .06
	r.wait = r.hold + .35
}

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

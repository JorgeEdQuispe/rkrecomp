package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (r *pcRound) arenaEffects(dt float32) {
	for i := range r.bodies {
		b, f := &r.bodies[i], &r.state.Fighters[i]
		d := &b.level.duel
		f.BurnLeft = max(0, f.BurnLeft-dt)
		r.gateWait[i] = max(0, r.gateWait[i]-dt)
		if d.playerHP <= 0 {
			continue
		}
		if r.gateWait[i] == 0 && f.Held == 0 && r.state.Fighters[1-i].Held == 0 && b.enterArenaPortal() {
			f.Portals++
			r.gateWait[i] = .5
			f.Pos, f.Facing = b.pos, b.facing
			r.bodies[1-i].level.duel.pushLeft = 0
		}
		if f.BurnLeft < .00001 && !b.jumping && b.level.inLava(b.pos) && !d.specialProtected() && !d.recoveryProtected() {
			d.takeHit(35)
			f.BurnLeft = .5
			f.HitPoint, f.HitLeft, f.Blocked = rl.Vector3Add(b.pos, up), contactFlashLife, false
		}
	}
	// If two injured fighters enter the trigger at once the nearest
	// gets the vial. At a perfect tie, wait for one to come closer.
	for j, item := range r.bodies[0].level.items.placements {
		bit := uint64(1) << j
		if r.state.Taken&bit != 0 {
			continue
		}
		box := item.triggerBox()
		which, best := -1, float32(1000)
		for i := range r.bodies {
			b := &r.bodies[i]
			d := &b.level.duel
			if d.playerHP <= 0 || d.playerHP >= d.hero.maxHealth() || !box.contains(b.pos) {
				continue
			}
			dist := rl.Vector3DistanceSqr(b.pos, box.center)
			if abs32(dist-best) < .00001 {
				which = -1
			} else if dist < best {
				which, best = i, dist
			}
		}
		if which >= 0 {
			b := &r.bodies[which]
			d := &b.level.duel
			b.level.combatFX.restoreHealth(healingPlayer, &d.playerHP, d.hero.maxHealth(), 25)
			r.state.Taken |= bit
		}
	}
}

func (p *pickupProgress) showDuelItems(taken uint64) {
	p.collected = 0
	for i := range p.placements {
		v := &p.placements[i]
		v.collected = taken&(uint64(1)<<i) != 0
		if v.collected {
			p.collected++
		}
	}
}

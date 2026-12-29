package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Enemy HP, stagger and position are shared. A blade window, in contrast,
// belongs to the attacker. Save it separately so two overlapping swings
// cannot make each other hit twice.
func (p *stageParty) swapContacts(seat int) {
	f := p.field
	stash := p.seats[seat].contacts
	if n := len(f.enemies) - len(stash); n > 0 {
		stash = append(stash, make([]*bladeWindow, n)...)
		p.seats[seat].contacts = stash
	}
	for i := range f.enemies {
		c := &f.enemies[i]
		stash[i], c.lastBlade = c.lastBlade, stash[i]
	}
}

func (p *stageParty) tick(dt float32, state *movementState, click, staff, cycle bool) {
	m := p.field
	host := p.seats[0].body
	if m.elapsed >= float32(m.data.Limit) || p.alive() == 0 {
		m.elapsed = min(m.elapsed, float32(m.data.Limit))
		m.finish(host, false)
		return
	}
	p.syncViews()
	for i := range p.seats {
		b := p.seats[i].body
		if i > 0 {
			b.level.hitChain.advance(dt)
			b.stepCombatFX(dt)
		}
		if b.level.duel.playerHP > 0 {
			b.collectBlessings()
			b.level.waves.checkPortal(b)
		}
	}
	m.events(host)
	if m.finished {
		return
	}
	host.advanceDoors(dt)
	p.syncViews()
	for i := range p.seats {
		b := p.seats[i].body
		if b.level.duel.playerHP > 0 {
			b.level.waves.stageSupplies(b, m)
		}
	}
	for i := 1; i < len(p.seats); i++ {
		seat := &p.seats[i]
		b := seat.body
		b.controls, b.fieldOfView = host.controls, host.fieldOfView
		if b.level.duel.playerHP > 0 {
			seat.controls.drive(b, dt)
			w := b.level.waves
			if w.pushing {
				m.pushing, w.pushing = true, false
			}
		} else {
			seat.controls.rotate(b, dt)
			b.updatePlayerPose(b.activeActor(), defeated, rl.Vector3{}, dt, 1)
		}
	}
	d := &host.level.duel
	m.chooseTarget(host.pos, cycle && !d.techniqueLocked() && !((isCombo(d.playerAttack) || d.playerAttack == jumpStrike) && d.playerWait > d.contactTime()))
	m.resolveCombat(host, dt, state, click, staff)
	if !m.finished && (p.alive() == 0 || m.data.Mode == "butchery" && m.kills >= m.data.Goal) {
		m.finish(host, false)
	}
	p.syncViews()
	p.watch(0, cycle)
	for i := 1; i < len(p.seats); i++ {
		seat := &p.seats[i]
		p.watch(i, seat.controls.next || seat.controls.keys.Chaos)
		b := seat.body
		b.followCamera(dt)
		b.lastCamera = b.viewCamera()
	}
}

// Choose a visible living target, keeping an attack in flight aimed at
// its original player. Scripted allies and cells still participate in
// faction combat and a cell follows its own summoner between encounters.
func (p *stageParty) playerTarget(index int) int {
	m := p.field
	c := &m.enemies[index]
	if c.friendly {
		return c.cellOwner
	}
	if c.attackWindup > 0 && index < len(p.targets) && p.targets[index] > 0 {
		i := p.targets[index] - 1
		if p.seats[i].body.level.duel.playerHP > 0 {
			return i
		}
		c.attackWindup = 0
	}
	best := -1
	distance := float32(1e30)
	for i := range p.seats {
		b := p.seats[i].body
		if b.level.duel.playerHP <= 0 {
			continue
		}
		d := rl.Vector3DistanceSqr(c.pos, b.pos)
		if d > 144 && m.data.ID > 11 && len(b.level.rooms[c.room]) > 0 && !b.level.inRoom(c.room, b.pos) {
			d += 1e6
		}
		if d >= distance {
			continue
		}
		if !c.canTarget(b.level, b.pos) {
			d += 400
		}
		if d < distance {
			distance, best = d, i
		}
	}
	return best
}

func (p *stageParty) npcStep(i int, dt float32) string {
	m := p.field
	c := &m.enemies[i]
	seat := p.playerTarget(i)
	if seat < 0 {
		return c.idleClip()
	}
	b := p.seats[seat].body
	visible := c.canTarget(b.level, b.pos)
	var clip string
	if m.factions {
		clip = m.stepFaction(b, i, dt, visible)
	} else {
		clip = m.fightPlayer(b, c, dt, visible)
	}
	if n := len(m.enemies) - len(p.targets); n > 0 {
		p.targets = append(p.targets, make([]int, n)...)
	}
	p.targets[i] = 0
	if c.attackWindup > 0 && !c.friendly {
		p.targets[i] = seat + 1
	}
	return clip
}

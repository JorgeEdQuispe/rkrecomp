package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The local player sees all the AI seats in roster order. A bot sees the
// same list with its own slot replaced by the human. Keeping that mapping
// fixed preserves per-attacker projectile contacts and blade windows.
func (a *arenaBattle) avatar(seat int) *stageCreature {
	if seat == 0 {
		return &a.human
	}
	return &a.field.enemies[seat-1]
}

func (a *arenaBattle) syncPlayer(seat int) {
	p := &a.players[seat]
	b, c := p.body, a.avatar(seat)
	d, v := &b.level.duel, b.activeActor()
	c.pos, c.facing = b.pos, b.facing
	c.model, c.motion, c.stageFoe = v.model, v.motion, &p.foe
	c.class, c.name, c.tint = v.class.id, p.name, rl.White
	c.friendly = p.team == 0
	c.marked = a.isLeader(seat) || seat == a.carrier
	c.immortal = p.shield > a.field.elapsed || d.recoveryProtected() || d.specialProtected()
	c.gripProtected = c.hold != nil || b.jumping || b.actor.changingWeapon() || (d.playerAttack == frontGrip || d.playerAttack == backGrip) && d.playerWait > 0 || b.actor != v || d.recovering() || c.immortal
	c.enemyHP = d.playerHP + d.playerArmor
	if d.playerHP <= 0 {
		c.enemyHP = 0
	}
	c.clip, c.time = v.motion.play.Name(), v.motion.time
	c.bodyClip, c.bodyTime = c.clip, c.time
	c.knockedDown = d.recovering()
	c.reactionClip = ""
	c.stunLeft = 0
}

func (a *arenaBattle) refreshView(seat int) {
	p := &a.players[seat]
	m := p.body.level.waves
	m.elapsed = a.field.elapsed
	if seat != 0 {
		count := len(a.field.enemies)
		if cap(m.enemies) < count {
			tmp := make([]stageCreature, count, count+6)
			copy(tmp, m.enemies)
			m.enemies = tmp
		} else {
			m.enemies = m.enemies[:count]
		}
		for i := range m.enemies {
			c := &a.field.enemies[i]
			friend := c.friendly && p.team == 0
			if i < len(a.players)-1 {
				victim := i + 1
				if victim == seat {
					victim = 0
				}
				c = a.avatar(victim)
				friend = p.team == a.players[victim].team
			} else if c.cellSlot != 0 {
				friend = p.team == a.players[c.cellOwner].team
			}
			last := m.enemies[i].lastBlade
			m.enemies[i] = *c
			m.enemies[i].lastBlade = last
			m.enemies[i].pushLeft = 0
			m.enemies[i].friendly = friend
		}
	}
	if a.mode == golemBattle {
		for side, i := range a.masters {
			m.enemies[i].friendly = side == p.team
			m.enemies[i].immortal = seat != a.carrier && !a.openMasters
		}
		hp := a.goldHP[p.team]
		if a.carrier >= 0 || a.openMasters {
			hp = 0
		}
		m.enemies[a.gold].enemyHP = hp
	}
}

func (a *arenaBattle) hitPlayer(attacker, victim, damage int, fall bool, from rl.Vector3) int {
	return a.hitFighter(attacker, victim, damage, 0, fall, from)
}

func (a *arenaBattle) hitFighter(attacker, victim, damage, direct int, fall bool, from rl.Vector3) int {
	p := &a.players[victim]
	if a.field.finished || attacker >= 0 && a.players[attacker].team == p.team {
		return 0
	}
	b := p.body
	d := &b.level.duel
	if damage <= 0 || d.playerHP <= 0 || p.shield > a.field.elapsed || d.recoveryProtected() || d.specialProtected() {
		return 0
	}
	first := d.hurtLeft <= .3
	d.receiveDamage(damage, direct)
	b.injurySound(d, first)
	dealt := d.hurtHP + d.hurtArmor
	if attacker >= 0 {
		attacking := &a.players[attacker]
		attacking.damage += dealt
		attacking.creditHalf(dealt)
		if dealt > 0 {
			p.assistUntil[attacker] = a.field.elapsed + assistSeconds
		}
		if victim == a.carrier {
			attacking.objectiveDamage += dealt
		}
	}
	if d.playerHP <= 0 {
		b.guarding = false
		b.playerCue("death_voice")
		a.onKill(attacker, victim)
	} else if a.avatar(victim).hold == nil && attacker != lavaSource && (!fall || !b.knockPlayerDown(b.faces(from))) && a.field.elapsed >= p.staggerAfter {
		b.startStandingHit()
		// Damage still counts during recoil. Give a defender a window to
		// counter or block a volley before another standing interruption.
		if d.inStandingHit() {
			p.staggerAfter = a.field.elapsed + d.playerWait + .72
		}
	}
	a.syncPlayer(victim)
	return dealt
}

func (a *arenaBattle) resolveHit(m *waveRun, i, before, direct int, move movementState, dt float32) {
	c := &m.enemies[i]
	diff := before - c.enemyHP
	c.enemyHP = before
	if !c.friendly && !a.field.finished {
		a.applyMotion(m, i, move)
	}
	if diff <= 0 || c.friendly || c.immortal || a.field.finished {
		c.practiceHit.update(0, dt)
		return
	}
	p := &a.players[m.seat]
	if i < len(a.players)-1 {
		victim := i + 1
		if victim == m.seat {
			victim = 0
		}
		// The contact window already decided whether this particular cut
		// trips the target. A charged blade has two standing hits before
		// the third cut. Holds release their victims on their own clock.
		diff = a.hitFighter(m.seat, victim, diff, direct, c.knockedDown, p.body.pos)
		a.recordImpact(m.seat, victim, diff, nil, nil)
	} else {
		diff = a.hitCreature(m.seat, i, diff)
		a.recordImpact(m.seat, -1, diff, nil, &a.field.enemies[i])
	}
	if diff <= 0 {
		return
	}
	if c.hold != nil && c.hold.attacker == m.seat && move == c.hold.move {
		c.hold.landed = true
		real, _ := a.targetBody(m.seat, i)
		real.gripped, real.afterGripFall = false, c.afterGripFall
	}
	p.body.level.hitChain.record(diff)
	if m.seat == 0 && c.practiceHit.update(diff, dt) {
		p.body.level.combatFX.damage.record(c.hitAnchor(), diff)
	}
}

func (a *arenaBattle) hitCreature(seat, index, damage int) int {
	if a.field.finished || damage <= 0 {
		return 0
	}
	p := &a.players[seat]
	c := &a.field.enemies[index]
	if c.cellSlot > 0 && p.team == a.players[c.cellOwner].team {
		return 0
	}
	if index == a.gold {
		if a.carrier >= 0 || a.openMasters {
			return 0
		}
		damage = min(damage, a.goldHP[p.team])
		a.goldHP[p.team] -= damage
		if a.goldHP[p.team] == 0 {
			a.carrier, a.expires = seat, a.field.elapsed+goldenSeconds
			p.goalXP++
			a.rewardCell(p, c)
			a.field.cellLight(c, c.pos, true)
			a.announce(fmt.Sprintf("Espada dorada   /   %s", p.name))
			c.clip, c.time, c.enemyHP = "Die", 0, 0
			a.refreshGolemRoutes()
		} else {
			c.enemyHP = a.goldHP[0]
		}
	} else {
		if c.enemyHP <= 0 || a.mode == golemBattle && (index == a.masters[0] || index == a.masters[1]) && (seat != a.carrier && !a.openMasters || index == a.masters[p.team]) {
			return 0
		}
		damage = min(damage, c.enemyHP)
		c.enemyHP -= damage
		if c.enemyHP == 0 {
			c.clip, c.time = "Die", 0
			a.rewardCell(p, c)
			a.field.cellLight(c, c.pos, true)
			if a.mode == golemBattle && index == a.masters[1-p.team] {
				a.masterKill = true
				p.body.level.waves.gainArenaChaos(2)
				a.finish(p.team, "Gólem maestro destruido")
			}
		}
	}
	p.damage += damage
	if c.enemyHP == 0 && damage > 0 && (index != a.gold || a.carrier == seat) {
		p.body.cellDeath(c.foe().name, rl.Vector3Add(c.pos, up))
	}
	p.creditHalf(damage)
	if a.mode == golemBattle && (index == a.gold || index == a.masters[0] || index == a.masters[1]) {
		p.objectiveDamage += damage
	}
	return damage
}

func (a *arenaBattle) checkClock() {
	m := a.field
	if m.elapsed >= float32(m.data.Limit) {
		m.elapsed = float32(m.data.Limit)
		a.timeout()
		return
	}
	if a.mode == golemBattle && !a.openMasters && float32(m.data.Limit)-m.elapsed <= 30 {
		a.openMasters, a.carrier, a.expires = true, -1, 0
		m.enemies[a.gold].enemyHP = 0
		a.refreshGolemRoutes()
		a.announce("Últimos 30 s   ·   Todos tienen la espada")
	} else if a.carrier >= 0 && m.elapsed >= a.expires {
		a.restoreGold()
		a.announce("La espada expiró. El gólem dorado ha vuelto.")
	}
}

func (a *arenaBattle) tick(s *scene, dt float32, state *movementState, click, staff, cycle bool) {
	m := a.field
	a.checkClock()
	if m.finished {
		return
	}
	for i := range a.players {
		p := &a.players[i]
		if p.revive > 0 && m.elapsed >= p.revive {
			p.reset(a.respawnPoint(i))
			p.shield = m.elapsed + 1.5
			c := a.avatar(i)
			*c = stageCreature{}
			if i == 0 {
				s.guarding = false
				*state = standing
				click, staff = false, false
			}
		}
		a.syncPlayer(i)
		a.checkLava(i)
		if m.finished {
			return
		}
	}
	a.advancePushes(dt)
	first := 1
	if a.series.cpu {
		first = 0
	} else if s.level.duel.playerHP > 0 && a.human.hold == nil {
		if s.enterArenaPortal() {
			a.transportCells(0)
		}
		a.refreshView(0)
		m.chooseTarget(s.pos, cycle)
		m.resolveCombat(s, dt, state, click, staff)
		a.syncPlayer(0)
	} else if a.mode == golemBattle {
		a.watchTeammate(cycle)
	}
	for i := first; i < len(a.players) && !m.finished; i++ {
		p := &a.players[i]
		b := p.body
		guest := b.level.waves.guest()
		if guest != nil {
			b.level.hitChain.advance(dt)
			if a.avatar(i).hold == nil {
				b.stepCombatFX(dt)
			}
		}
		if a.avatar(i).heldLeft <= 0 {
			a.summonBot(i)
		}
		c := a.avatar(i)
		if b.level.duel.playerHP <= 0 {
			b.updatePlayerPose(b.actor, defeated, rl.Vector3{}, dt, 1)
		} else if c.hold != nil {
			if i != 0 {
				b.stepCombatFX(dt)
			}
		} else if c.heldStep(dt) {
			motion := b.actor.motion
			if motion.play.Name() != c.heldClip && motion.play.Select(c.heldClip) {
				motion.time = 0
			}
			motion.time = min(motion.play.LastFrameTime(), motion.time+float64(dt))
			motion.sample(b.actor.model)
			if c.heldLeft <= 0 && c.knockedDown {
				b.knockPlayerDown(false)
			}
		} else {
			a.refreshView(i)
			if guest != nil {
				a.guestStep(guest, dt)
			} else {
				a.botStep(i, dt)
			}
			if b.enterArenaPortal() {
				p.brain.runner = routeRunner{}
				a.transportCells(i)
			}
		}
		a.syncPlayer(i)
	}
	for i := len(a.players) - 1; i < len(m.enemies) && !m.finished; i++ {
		a.npcStep(i, dt)
	}
	a.updateHolds(dt)
	for _, g := range a.guests {
		a.followGuest(g, dt)
	}
	if !a.series.cpu && s.level.duel.playerHP <= 0 && a.mode == golemBattle && !m.finished {
		a.watchTeammate(false)
	}
	for i := range a.players {
		b := a.players[i].body
		d := &b.level.duel
		if !m.finished {
			a.collectBlessings(i)
		}
		if m.finished || d.playerHP <= 0 {
			continue
		}
		if d.playerHP < d.hero.maxHealth() {
			if n, _ := s.level.items.collectWithSound(b.pos, b.effects); n > 0 {
				b.level.combatFX.restoreHealth(healingPlayer, &d.playerHP, d.hero.maxHealth(), 25*n)
				a.syncPlayer(i)
			}
		}
	}
}

func (a *arenaBattle) respawnPoint(seat int) rkassets.BattlePoint {
	p := &a.players[seat]
	sites := a.route.level.sites
	points := sites.Solo
	if a.mode != soloBattle {
		points = a.startLine(&sites, p.team)
	}
	best, clearance := p.base, float32(-1)
	for j := range points {
		pt := points[(j+p.deaths+seat)%len(points)]
		h := a.route.level.hit(rl.Vector3Add(worldPoint(pt.Position), up), down)
		if !h.Hit || h.Distance > 2.5 {
			continue
		}
		pt.Position = [3]float32{h.Point.X, h.Point.Y, h.Point.Z}
		free := float32(22 * 22)
		for i := range a.players {
			if i == seat || a.players[i].body.level.duel.playerHP <= 0 {
				continue
			}
			free = min(free, rl.Vector3DistanceSqr(h.Point, a.players[i].body.pos))
		}
		if free > clearance {
			best, clearance = pt, free
		}
	}
	return best
}

func (a *arenaBattle) npcStep(index int, dt float32) {
	c := &a.field.enemies[index]
	if c.enemyHP == 0 {
		return
	}
	s := a.players[0].body
	owner := a.players[c.cellOwner].body
	clip := "Idle00"
	if h := c.hold; h != nil {
		by := &a.players[h.attacker].body.level.duel
		if by.playerHP <= 0 || by.playerAttack != h.move || by.playerWait <= 0 {
			c.heldLeft = 0
			c.hold, c.gripped, c.gripProtected = nil, false, false
		}
	}
	if c.heldStep(dt) {
		clip = c.heldClip
		if c.heldLeft == 0 {
			c.hold, c.gripProtected = nil, false
		}
	} else if c.knockedDown || c.stunLeft > 0 {
		clip = c.idleClip()
	} else if c.cellSlot != 0 && c.clip == "Recall" && c.time < 1 {
		clip = "Recall"
	} else if target, ok := a.npcGoal(index); ok {
		c.lockedTarget = target
		if target.creature {
			other := &a.field.enemies[target.index]
			clip = c.stepEnemy(s, other.pos, true, dt, other.bodyBoxes, func(damage int, part contactBox) {
				if dealt := a.npcStrike(index, target.index, damage); dealt > 0 {
					a.recordImpact(-1, -1, dealt, c, other)
					s.emitContact(contactFlash{point: part.center, part: part})
					if c.cellSlot != 0 && c.cellOwner == 0 {
						s.level.combatFX.damage.record(part.center, dealt)
					}
				}
			})
		} else {
			seat := target.index
			b := a.players[seat].body
			clip = c.stepEnemy(s, b.pos, true, dt, b.playerBoxes, func(damage int, part contactBox) {
				blocked := b.guarding && b.faces(c.pos)
				if !blocked {
					attacker := -1
					if c.cellSlot > 0 {
						attacker = c.cellOwner
					}
					assassin := attacker >= 0 && seat == a.carrier
					dealt := a.hitPlayer(attacker, seat, damage, false, c.pos)
					a.recordImpact(attacker, seat, dealt, c, nil)
					if assassin && b.level.duel.playerHP == 0 {
						a.players[attacker].goalXP++
						owner.level.waves.addCP(200, owner.actor.class)
					}
				}
				s.emitContact(contactFlash{point: part.center, part: part, blocked: blocked})
			})
		}
	} else if c.attackWindup > 0 {
		// Finish a committed strike at its original aim even if the
		// victim died or took cover. Never transfer it to a newcomer.
		clip = c.stepEnemy(s, c.aim, false, dt, nil, nil)
	} else if c.cellSlot != 0 && owner.level.duel.playerHP > 0 && floorDistance(c.pos, owner.pos) > 2 {
		dir := rl.Vector3Subtract(owner.pos, c.pos)
		dir.Y = 0
		if c.chase(s, rl.Vector3Normalize(dir), dt, 0) {
			clip = c.foe().move
		}
	} else {
		c.attackWindup = 0
	}
	clip, at := c.hitPose(clip, dt)
	if clip != c.clip {
		c.clip, c.time = clip, 0
	}
	c.time += float64(dt)
	if at >= 0 {
		c.time = at
	}
	c.bodyClip, c.bodyTime = c.clip, c.time
}

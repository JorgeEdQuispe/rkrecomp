package main

// Use the attacker's clock, so an early or late seat cannot shorten a
// hold by a tick. The victim's animation is sampled from that same clock.
type battleHold struct {
	attacker int
	move     movementState
	duration float32
	landed   bool
}

func (m *waveRun) heldInBattle() bool {
	return m != nil && m.battle != nil && m.seat < len(m.battle.players) && m.battle.avatar(m.seat).hold != nil
}

func (a *arenaBattle) holdTarget(m *waveRun, target *encounter, move movementState) {
	for i := range m.enemies {
		c := &m.enemies[i]
		if &c.encounter != target {
			continue
		}
		real, b := a.targetBody(m.seat, i)
		c.hold = &battleHold{attacker: m.seat, move: move, duration: c.heldLeft}
		real.hold = c.hold
		real.gripProtected, real.gripped = true, true
		real.heldLeft, real.heldClip, real.facing = c.heldLeft, c.heldClip, c.facing
		real.pushLeft, real.attackWindup, real.afterGripFall = 0, 0, ""
		if b != nil {
			d := &b.level.duel
			d.resetChain()
			d.cancelDraw()
			d.playerAttack, d.playerWait, d.chargeTime, d.blade = standing, 0, 0, nil
			d.request, d.chord = standing, chordTiming{}
			d.discardPrimary, d.discardSecondary = true, true
			b.level.cast.charging = noSpell
			b.guarding, b.facing, b.jumpBuffer = false, c.facing, 0
			b.actor.motion.hasPoseYaw = false
			p := &a.players[b.level.waves.seat]
			// Discard the interrupted inputs. Retain the recovery cooldown
			// so a grab cannot force the same wake-up attack every time.
			p.brain = battleBrain{lastDamage: p.damage, nextCounter: p.brain.nextCounter}
		}
		return
	}
}

func (a *arenaBattle) updateHolds(dt float32) {
	for seat := range a.players {
		c := a.avatar(seat)
		h := c.hold
		if h == nil {
			continue
		}
		b := a.players[seat].body
		by := &a.players[h.attacker].body.level.duel
		if by.playerAttack != h.move || by.playerWait <= 0 || by.playerHP <= 0 || b.level.duel.playerHP <= 0 {
			c.hold, c.heldLeft, c.gripped, c.afterGripFall = nil, 0, false, ""
			if h.landed && b.level.duel.playerHP > 0 {
				b.knockPlayerDown(h.move == frontGrip)
			}
		} else {
			c.heldLeft = by.playerWait
			m := b.actor.motion
			if m.play.Name() != c.heldClip {
				m.play.Select(c.heldClip)
				c.heldClip = m.play.Name()
			}
			m.state = struckStanding
			m.time = min(m.play.LastFrameTime(), float64(max(0, h.duration-by.playerWait)))
			m.aiming, m.aimPitch = false, 0
			m.sampleActor(b.actor.model, dt, b.playerDrawPos(), b.facing)
			b.actor.sampleWeapon(dt, b.playerDrawPos(), b.facing)
		}
		a.syncPlayer(seat)
	}
}

func (m *waveRun) canStrike(c *stageCreature, move movementState, s *scene) bool {
	if m.battle == nil {
		return true
	}
	if c.immortal {
		return move == guardSpecial && c.lastBlade == s.level.duel.strike.window && s.actor.class.id == "mage"
	}
	if move == frontGrip || move == backGrip {
		return c.hold != nil && c.hold.attacker == m.seat && c.hold.move == move && !c.hold.landed
	}
	return true
}

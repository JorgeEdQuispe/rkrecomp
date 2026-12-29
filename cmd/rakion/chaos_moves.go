package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const chaosChargeTime = .7

// Times on the action track are clip seconds. Only the cooldown and the
// player's button hold use wall-clock seconds.
type chaosCombat struct {
	form           *geometry
	iced           map[int]uint8 // ice columns that already reached each victim
	charge         float32
	special        bool
	clip           string
	duration, rate float32
	pulses         []float32 // instantaneous releases, separate from swept weapon windows
}

func (s *scene) chaosInput(dt float32, primary, secondary attackButton, chord bool) (bool, bool) {
	d := &s.level.duel
	c := &d.chaos
	if s.guarding {
		c.charge, c.special = 0, false
		d.discardSecondary = secondary.held
		d.resetChain()
		return false, false
	}
	id := s.actor.class.id
	left := primary.pressed
	if id == "battlebow" {
		left = primary.held
	}
	if !s.jumping && chord && d.canStartChord(dt) {
		d.resetChain()
		d.playerWait, d.blade = 0, nil
		c.special, c.charge = true, 0
		d.discardPrimary, d.discardSecondary = primary.held, secondary.held
		return false, false
	}
	if d.playerWait > 0 {
		c.charge = 0
		return left, false
	}
	if secondary.held && !s.jumping {
		before := c.charge
		c.charge = min(1.2, c.charge+dt)
		// Avoid losing a charge held for exactly 0.7 s to float rounding.
		if c.charge+1e-5 >= chaosChargeTime {
			c.charge = max(c.charge, chaosChargeTime)
		}
		if before == 0 {
			d.resetChain()
			s.effects.emit("action/swing", soundSource{anchor: playerWeapon})
		}
		s.facing = float32(s.yaw) * rl.Rad2deg
		if a := s.activeActor(); a.motion != nil && (id == "blacksmith" || id == "swordman") {
			s.moveWithClip("Swing_Draw", before, c.charge, s.facing)
		}
		return false, false
	}
	fire := secondary.released && !s.jumping && c.charge >= chaosChargeTime
	c.charge = 0
	return left, fire
}

// Consume a single input and advance the shared player timeline once, even
// when a formation contains several potential victims.
func (s *scene) chaosStep(dt float32, state *movementState, primary, secondary bool, target *encounter) (bool, map[*encounter]chaosImpact) {
	d := &s.level.duel
	c := &d.chaos
	form := s.activeActor()
	if form == nil || form == s.actor {
		if c.form != nil {
			*c = chaosCombat{}
			d.playerWait, d.playerAttack = 0, standing
			d.resetChain()
			d.blade = nil
		}
		return false, nil
	}
	if c.form != form {
		*c = chaosCombat{form: form, special: c.special, charge: c.charge}
		d.resetChain()
		d.blade = nil
		d.playerWait, d.chargeTime, d.request = 0, 0, standing
		d.cancelDraw()
		s.level.cast.charging = noSpell
	}
	id := form.class.id
	d.comboLeft = max(0, d.comboLeft-dt)
	previous := d.playerWait
	d.playerWait = max(0, previous-dt)
	if d.playerWait < 1e-5 {
		d.playerWait = 0
	}
	if previous > 0 {
		if primary && d.comboBranchAt > 0 {
			if d.comboQueued && d.playerAttack == meleeStrike {
				d.thirdBasicQueued = true
			}
			d.comboQueued = true
		}
		busy := d.playerWait > 0 && (!d.comboQueued || d.playerWait > d.comboBranchAt)
		if busy {
			*state = d.playerAttack
		}
		if c.clip != "" {
			if hits := s.advanceChaosMove(previous, target); len(hits) != 0 {
				return true, hits
			}
		}
		if busy {
			return true, nil
		}
	}
	if c.charge > 0 {
		*state = drawingStrike
		if id == "battlebow" || id == "mage" {
			*state = drawingFireBall
		}
		return true, nil
	}
	if s.guarding || !(primary || secondary || c.special || d.comboQueued) {
		return true, nil
	}
	move := meleeStrike
	switch {
	case c.special:
		move = guardSpecial
		switch id {
		case "ninja":
			move = phoenix
		case "mage":
			move = chaosPrayer
		}
	case secondary:
		move = chargedStrike
		if id == "mage" || id == "battlebow" {
			move = castingFireBall
		}
	case id == "battlebow":
		move = attacking
	case s.jumping && id != "mage" && form.motion != nil && form.motion.play.ClipTime("Swing_Jumping") > 0:
		move = jumpStrike
	case id != "mage" && d.comboLeft > 0:
		switch d.playerAttack {
		case meleeStrike:
			move = comboTwo
		case comboTwo:
			move = comboThree
		}
	}
	c.special = false
	*state = move
	return true, s.startChaosMove(move, target)
}

func (s *scene) startChaosMove(move movementState, target *encounter) map[*encounter]chaosImpact {
	d := &s.level.duel
	c := &d.chaos
	form := c.form
	id := form.class.id
	c.pulses = c.pulses[:0]
	c.clip, c.duration, c.rate = strikeClip(move), .6, 1
	if meleeTimed(move) {
		c.rate = s.combatClass().meleeRate()
	}
	switch move {
	case attacking:
		c.clip, c.duration = "", .5 // Quick Shot fires twice per second.
	case castingFireBall:
		c.clip, c.duration = "Range_Shoot_R", 1
	case phoenix, chaosPrayer, guardSpecial:
		c.clip, c.duration = "Swing_Invincible", 2.3
	case chargedStrike:
		c.duration = 1.633
	}
	queueThird := move == comboTwo && d.thirdBasicQueued
	d.resetChain()
	d.comboQueued = queueThird
	d.blade, d.protectedWait = nil, [2]float32{}
	if m := form.motion; m != nil {
		if length := m.play.ClipTime(c.clip); length > 0 {
			c.duration = length
		}
		if m.state == move {
			m.time = 0
		}
		if c.clip == "Swing_Invincible" {
			d.clipProtection(m, c.clip, c.rate)
		}
	}
	d.playerAttack, d.playerWait = move, c.duration/c.rate
	if isCombo(move) && id != "mage" {
		d.comboLeft = d.playerWait + .5
		if m := form.motion; m != nil && move != comboThree {
			if at, ok := m.play.ClipFlagTime(c.clip, "KEY_Flag", false); ok && at > 0 && at < c.duration {
				d.comboBranchAt = (c.duration - at) / c.rate
			}
		}
	}
	if id != "mage" && (id != "battlebow" || move == guardSpecial) {
		s.facing = float32(s.yaw) * rl.Rad2deg
		if (isCombo(move) || move == jumpStrike) && s.moveDirection != (rl.Vector3{}) {
			s.facing = facingDirection(s.moveDirection)
		}
		if form.motion != nil {
			form.motion.poseYaw = s.facing
		}
		s.playerCue(strings.ToLower(c.clip))
	}
	switch {
	case id == "mage" && move == meleeStrike:
		s.facing = float32(s.yaw) * rl.Rad2deg
		start := float32(11. / 60)
		if m := form.motion; m != nil {
			m.poseYaw = s.facing
			if at, ok := m.play.ClipFlagTime(c.clip, "Dummy03_Switch", true); ok {
				start = at
			}
		}
		for i := range iceSpikes {
			c.pulses = append(c.pulses, start+float32(i)*iceInterval)
		}
		return nil
	case id == "mage" || id == "battlebow" && move != guardSpecial:
		return s.chaosStrike(move, target, true)
	case move == phoenix || id == "ninja" && move == chargedStrike:
		spans := [][2]float32{{.05, .183}, {.45, .583}}
		if move == phoenix {
			spans = [][2]float32{{.417, 1.117}}
		}
		if form.motion != nil {
			spans = form.motion.play.ClipFlagWindows(c.clip, "HIT_Flag")
		}
		for _, span := range spans {
			c.pulses = append(c.pulses, span[0])
			if move == phoenix {
				for at := span[0] + .22; at <= span[1]; at += .22 {
					c.pulses = append(c.pulses, at)
				}
			}
		}
		return nil
	case form.motion == nil:
		return s.chaosStrike(move, target, true)
	case move == comboThree && (id == "blacksmith" || id == "ninja") || id == "battlebow":
		// The ninja's third clip has no hit flag. The forward lunge
		// stops at 0.50 s, before its short retreat.
		at, ok := form.motion.play.ClipFlagTime(c.clip, "HIT_Flag", true)
		if !ok {
			at = .5
		}
		c.pulses = append(c.pulses, at)
	default:
		s.openBlade(d, move)
	}
	return nil
}

func (s *scene) advanceChaosMove(previous float32, target *encounter) map[*encounter]chaosImpact {
	d := &s.level.duel
	c := &d.chaos
	from, to := c.duration-previous*c.rate, c.duration-d.playerWait*c.rate
	// Stop at the contact before moving a victim out of the way. Advancing
	// either body by a whole frame here makes close hits depend on FPS.
	at := to
	if w := d.currentBlade(previous); w != nil && w.open > from {
		at = min(to, w.open)
	} else if len(c.pulses) > 0 {
		at = max(from, min(to, c.pulses[0]))
	}
	if c.form.motion != nil {
		s.moveWithClip(c.clip, from, at, s.facing)
		if at < to {
			defer s.moveWithClip(c.clip, at, to, s.facing)
		}
	}
	if len(c.pulses) > 0 && to+1e-5 >= c.pulses[0] {
		c.pulses = c.pulses[1:]
		if c.form.class.id == "mage" && d.playerAttack == meleeStrike {
			return s.strikeIce(iceSpikes - 1 - len(c.pulses))
		}
		return s.chaosStrike(d.playerAttack, target, len(c.pulses) == 0)
	}
	q, ok := s.bladeStep(d, previous)
	if !ok {
		return nil
	}
	move := d.playerAttack
	last := q.window.next == nil
	knock := last && (move == comboThree || move == guardSpecial || move == chargedStrike && c.form.class.id == "blacksmith" ||
		move == jumpStrike && c.form.class.basicKnockdown(move))
	strength := 35
	if move == guardSpecial && c.form.class.id == "swordman" {
		strength = 20
	}
	hits := make(map[*encounter]chaosImpact)
	s.chaosMeleeContacts(hits, q, strength, move, knock, false)
	if knock && len(hits) > 0 {
		var push float32
		switch {
		case c.form.class.id == "swordman":
			push = .8
		case move == chargedStrike && c.form.class.id == "blacksmith":
			push = 2.4
		}
		if push > 0 {
			s.pushChaosTargets(hits, push, (to-at)/c.rate)
		}
	}
	return hits
}

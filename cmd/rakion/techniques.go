package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const gripReach = 1.5
const chargeHoldDelay = .16        // distinguish a tap before starting Swing_Draw
const tornadoPlantTime = 25.0 / 30 // Swing_Invincible: staff plants after the flourish
const tornadoCastTime = 2
const tornadoWallTime = 3

// The staff is off-centre when planted. Use its lowest visible mesh point
// in that pose and project it onto the tread under the weapon.
func (s *scene) tornadoSeedPoint() rl.Vector3 {
	a := s.actor
	pose := a.motion.play.PoseAt(strikeClip(guardSpecial), tornadoPlantTime)
	hand, ok := weaponHand(a.class.gear[0].bone, pose)
	if !ok || len(a.flameSites) == 0 {
		return s.pos
	}
	mat := rl.MatrixMultiply(affineMatrix(hand), placedModel(a.model.Transform, s.playerDrawPos(), s.facing))
	lowest := rl.Vector3{Y: math.MaxFloat32}
	for _, site := range a.flameSites {
		if p := rl.Vector3Transform(site, mat); p.Y < lowest.Y {
			lowest = p
		}
	}
	probe := rl.NewVector3(lowest.X, max(lowest.Y, s.pos.Y)+maxStepUp, lowest.Z)
	if floor := s.level.hitWithin(probe, down, probe.Y-s.pos.Y+maxStepUp); floor.Hit {
		return floor.Point
	}
	return s.pos
}

func (d *encounter) specialProtected() bool {
	return (d.playerAttack == guardSpecial || d.playerAttack == thrustRight || d.playerAttack == phoenix || d.playerAttack == chaosPrayer) && d.playerWait > d.protectedWait[0] && d.playerWait <= d.protectedWait[1]
}

func (d *encounter) clipProtection(m *actorMotion, clip string, rate float32) {
	d.protectedWait = [2]float32{}
	if spans := m.play.ClipFlagWindows(clip, "NoDamage_Switch"); len(spans) > 0 {
		duration := m.play.ClipTime(clip)
		d.protectedWait = [2]float32{(duration - spans[0][1]) / rate, (duration - spans[0][0]) / rate}
	}
}

func (s *scene) tornadoBlocks(d *encounter, next rl.Vector3) bool {
	if m := s.level.waves; m != nil && m.battle != nil {
		return m.battle.windBlocksCell(m, d, next)
	}
	fx := &s.level.combatFX
	inward := func(center rl.Vector3, radius float32) bool {
		after := floorDistance(next, center)
		return radius > 0 && abs32(next.Y-center.Y) < 2 && after < radius+d.foe().radius && after < floorDistance(d.pos, center)
	}
	center, growing, _ := s.formingTornado()
	if !inward(center, growing) && !(fx.tornadoLeft > 0 && inward(fx.tornadoPos, tornadoRadius)) {
		return false
	}
	hostile := false
	s.hostiles(func(target *encounter) { hostile = hostile || target == d })
	return hostile
}

func (s *scene) repelFromTornado(d *encounter, wind combatSample) {
	if m := s.level.waves; m != nil && m.battle != nil && d.stationary {
		return
	}
	center := wind.origin
	radius := d.foe().radius
	if abs32(d.pos.Y-center.Y) >= 2 || floorDistance(d.pos, center) > wind.reach+radius {
		return
	}
	// A single fall per cast, but follow the expanding edge every frame.
	if d.lastBlade != wind.window {
		s.meleeReaction(d, guardSpecial, false, true)
		d.lastBlade = wind.window
	}
	dir := rl.Vector3Subtract(d.pos, center)
	dir.Y = 0
	distance := rl.Vector3Length(dir)
	if distance > .001 {
		dir = rl.Vector3Scale(dir, 1/distance)
	} else {
		dir = rl.Vector3Negate(cameraDirection(float64(s.facing)*rl.Deg2rad, 0))
	}
	// Sweep short steps so an expulsion cannot cross a wall or cliff.
	// Keep the victim facing the same way throughout its fall.
	facing := d.facing
	for left := wind.reach + radius - distance; left > .001; {
		step := min(.2, left)
		if !d.tryStep(s, dir, step, radius, 0) {
			break
		}
		left -= step
	}
	d.facing = facing
}

// Sample primary-weapon techniques once per frame, with or without a target.
func (s *scene) techniqueInput(dt float32, grip, press, held, release bool) bool {
	d := &s.level.duel
	d.request = standing
	if !s.mouseLook || s.jumping || s.guarding || s.activeActor() != s.actor ||
		s.actor.gear() == nil || s.actor.weaponSlot != 0 || s.actor.motion == nil || d.playerWait > 0 || !s.canAttack() {
		d.chargeTime = 0
		return false
	}
	if grip {
		d.request, d.chargeTime = frontGrip, 0
		return true
	}
	if press || held || d.chargeTime > 0 {
		previous := d.chargeTime
		if held {
			d.chargeTime += min(dt, .05)
			if d.chargeTime > chargeHoldDelay {
				s.moveWithClip("Swing_Draw", previous-chargeHoldDelay, d.chargeTime-chargeHoldDelay, float32(s.yaw)*rl.Rad2deg)
			}
		}
		if previous < chargeHoldDelay && d.chargeTime >= chargeHoldDelay {
			s.effects.emit("action/swing", soundSource{anchor: playerWeapon})
			if s.actor.class.id != "mage" {
				s.playerCue("swing_draw_voice")
			}
		}
		if release {
			if duration := s.actor.motion.play.ClipTime("Swing_Draw"); duration > 0 && d.chargeTime-chargeHoldDelay >= duration {
				d.request = chargedStrike
			}
			d.chargeTime = 0
		} else if !held {
			d.chargeTime = 0
		}
		return true
	}
	return false
}

func (d *encounter) techniqueLocked() bool {
	if d.playerWait <= 0 {
		return false
	}
	switch d.playerAttack {
	case frontGrip, backGrip, drawingStrike, chargedStrike, missedGrip, projection, guardSpecial, fallingStars, thrust, thrustRight, phoenix, chaosPrayer:
		return true
	}
	return d.rolling() || d.playerAttack.isRecovery()
}

// Some rigs prefix the victim track with the weapon stance. The v292
// heroes have a back reaction for a mage, but no dedicated frontal one.
func gripReaction(m *actorMotion, move movementState, attacker string) string {
	if m == nil || m.play == nil {
		return "Idle00"
	}
	name := "Struck_HoldFront_"
	if move == backGrip {
		name = "Struck_HoldBack_"
	}
	d := encounter{motion: m}
	for _, clip := range []string{name + attacker, "Struck_FrontDown", "Struck_Front"} {
		if match := d.reactionName(clip); match != "" {
			return match
		}
	}
	return "Idle00"
}

func (d *encounter) canBeGripped() bool {
	return d != nil && !d.gripProtected && d.dropRemaining <= 0 && d.foe().height <= 2.5
}

func (s *scene) startTechnique(player, target *encounter, visible bool, state *movementState) {
	move := player.request
	player.request = standing
	clip := strikeClip(move)
	if move == frontGrip {
		s.rememberContact(s.gripBox())
	}
	if move == frontGrip && (!visible || !target.canBeGripped() || !s.gripBox().touches(target.bodyBoxes())) {
		move, clip = missedGrip, "Holding"
	} else if move == frontGrip {
		toPlayer := rl.Vector3Subtract(s.pos, target.pos)
		forward := rl.Vector3Negate(cameraDirection(float64(target.facing)*math.Pi/180, 0))
		clip = "HoldFront"
		if rl.Vector3DotProduct(forward, toPlayer) < 0 {
			move, clip = backGrip, "HoldBack"
		}
	}
	duration := s.actor.motion.play.ClipTime(clip)
	if duration <= 0 {
		return
	}
	if meleeTimed(move) {
		duration /= s.combatClass().meleeRate()
	}
	player.resetChain()
	switch move {
	case thrust, thrustRight:
		s.playerCue(strings.ToLower(clip))
	case chargedStrike:
		s.playerCue("swing_shoot")
	case projection:
		s.playerCue("stab")
	case frontGrip, backGrip:
		if s.actor.class.id == "ninja" {
			if move == frontGrip {
				s.playerCue("hold_front")
			} else {
				s.playerCue("hold_back")
			}
		}
	}
	if move == frontGrip || move == backGrip {
		s.facing = facingDirection(rl.Vector3Subtract(target.pos, s.pos))
		target.facing = s.facing
		if move == frontGrip {
			target.facing += 180
		}
		if s.actor.class.id == "mage" {
			s.level.combatFX.grip = gripIce{Base: target.pos, Height: target.hudHeight()}
		}
		target.heldClip = gripReaction(target.motion, move, s.actor.class.id)
		target.heldLeft, target.attackWindup = duration, 0
		target.afterGripFall = ""
		target.gripped = true
		if m := s.level.waves; m != nil && m.battle != nil {
			m.battle.holdTarget(m, target, move)
		}
		target.enemyWait = max(target.enemyWait, .5)
	}
	player.playerAttack, player.playerWait, player.impactAt = move, duration, duration*.55
	if move == thrust || move == thrustRight {
		s.openBlade(player, move)
		if move == thrustRight {
			player.clipProtection(s.actor.motion, clip, s.combatClass().meleeRate())
		}
	}
	if t, ok := s.actor.motion.play.ClipFlagTime(clip, "HIT_Flag", true); ok {
		player.impactAt = duration - t/s.combatClass().meleeRate()
		if move == fallingStars {
			player.impactAt = duration - t
		}
	}
	if move == chargedStrike {
		if s.groundSkill(move) {
			if at, ok := s.maulContactTime(); ok {
				player.impactAt = duration - at/s.combatClass().meleeRate()
			}
		}
		s.openBlade(player, move)
	}
	if move == guardSpecial {
		s.playerCue("swing_invincible")
		s.facing = float32(s.yaw) * rl.Rad2deg
		rate := s.combatClass().meleeRate()
		player.clipProtection(s.actor.motion, clip, rate)
		if s.actor.class.id == "mage" {
			player.blade = &bladeWindow{move: guardSpecial}
			// No HIT or NoDamage track: protect the two-second cast; the
			// persistent wall has its own lifetime after the staff is planted.
			player.impactAt = max(0, duration-tornadoCastTime/rate)
			player.protectedWait = [2]float32{player.impactAt, duration}
			player.tornadoSeed = s.tornadoSeedPoint()
		} else {
			s.openBlade(player, move)
		}
	}
	*state = move
}

func (d *encounter) heldStep(dt float32) bool {
	if d.heldLeft <= 0 {
		return false
	}
	d.heldLeft = max(0, d.heldLeft-dt)
	if d.heldLeft == 0 {
		d.gripped = false
		if d.afterGripFall != "" {
			if d.enemyHP > 0 {
				d.reactionClip, d.reactionTime, d.knockedDown = d.afterGripFall, 0, true
				d.attackWindup = 0
			}
			d.afterGripFall = ""
		}
	}
	return true
}

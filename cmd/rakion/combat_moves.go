package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func isCombo(move movementState) bool {
	return move == meleeStrike || move >= comboTwo && move <= comboFourRight
}

func comboClip(move movementState) string {
	switch move {
	case comboTwo:
		return "Swing_2"
	case comboThree:
		return "Swing_3"
	case comboFour:
		return "Swing_4"
	case comboTwoRight:
		return "Swing_2_R"
	case comboThreeRight:
		return "Swing_3_R"
	case comboFourRight:
		return "Swing_4_R"
	default:
		return "Swing_1"
	}
}

func (d *encounter) resetChain() {
	d.comboQueued = false
	d.thirdBasicQueued = false
	d.rightFinisherPending, d.queuedRight = standing, standing
	d.comboBranchAt = 0
	d.comboLeft, d.forwardTap, d.projectionWindow = 0, 0, 0
}

func (s *scene) normalPrimaryEquipped() bool {
	a := s.actor
	return a != nil && a == s.activeActor() && a.motion != nil && !a.changingWeapon() &&
		a.weaponSlot == 0 && a.gear() != nil
}

func (s *scene) basicMeleeReady() bool {
	return !s.guarding && !s.jumping && s.normalPrimaryEquipped()
}

// A short swing with a ranged weapon has one live hit window. It uses
// the same movement constraints as a primary cut, but has no combo links.
func (s *scene) groundedSwing() bool {
	a := s.actor
	return !s.guarding && !s.jumping && a != nil && a == s.activeActor() &&
		a.motion != nil && !a.changingWeapon() && a.gear() != nil
}

func (c *playerClass) lastBasicSwing() movementState {
	switch c.id {
	case "ninja":
		return comboFour
	case "swordman":
		return comboThree
	default:
		return comboTwo
	}
}

func (c *playerClass) basicKnockdown(move movementState) bool {
	if move == comboFourRight {
		return c.id == "ninja"
	}
	if move == comboTwoRight {
		return c.id == "blacksmith"
	}
	if move == jumpStrike {
		return c.id == "swordman" || c.id == "blacksmith" || c.id == "battlebow"
	}
	return move == c.lastBasicSwing() && (c.id == "ninja" || c.id == "swordman" || c.id == "blacksmith")
}

func (c *playerClass) rightFinisher(after movementState) movementState {
	switch {
	case after == meleeStrike && (c.id == "swordman" || c.id == "blacksmith"):
		return comboTwoRight
	case after == comboTwo && (c.id == "swordman" || c.id == "ninja"):
		return comboThreeRight
	case after == comboThree && c.id == "ninja":
		return comboFourRight
	}
	return standing
}

func (a *actorMotion) comboImpactTime(move movementState) (float32, bool) {
	if move == comboFourRight {
		// Swing_4_R has no blade hit. Frame 26 (30 Hz) is the first
		// planted crouch after the downstroke; THUNDER_Flag is the windup.
		return 26.0 / 30, true
	}
	return a.play.ClipFlagTime(comboClip(move), "HIT_Flag", true)
}

// Blade contacts are sampled before the next draw; turn the posed weapon
// together with the player instead of sweeping along the previous heading.
func (s *scene) faceMelee(yaw float32) {
	s.facing, s.actor.motion.poseYaw = yaw, yaw
}

func (s *scene) comboInput(click, short bool) bool {
	actor := s.activeActor()
	if actor == nil || actor.weaponSlot != 0 || actor.motion == nil {
		return false
	}
	gear := actor.gear()
	return gear != nil && (short || click && !gear.ranged)
}

// The v292 skeleton decides how many links the equipped class can perform.
// Link each class during its own authored follow-through.
func (s *scene) swing(d *encounter) {
	move := meleeStrike
	duration := float32(1)
	actor := s.activeActor()
	if d.comboQueued && d.queuedRight != standing && s.basicMeleeReady() && d.queuedRight == actor.class.rightFinisher(d.playerAttack) {
		move = d.queuedRight
	} else if actor.motion != nil && actor.weaponSlot == 0 && d.comboLeft > 0 && isCombo(d.playerAttack) && d.playerAttack < comboFour {
		next := comboTwo
		if d.playerAttack != meleeStrike {
			next = d.playerAttack + 1
		}
		if t := actor.motion.play.ClipTime(comboClip(next)); t > 0 {
			move, duration = next, t
		}
	}
	clip := comboClip(move)
	rate := s.combatClass().meleeRate()
	cue := strings.ToLower(clip)
	if move == comboTwoRight {
		cue = "swing_2" // v292 has no Swing_2_R WAV or voice
	} else if move == comboFourRight {
		cue = "swing_4"
	} else if move == comboThreeRight {
		cue = "swing_3"
		if actor.class.id == "ninja" {
			cue = "swing_3_2"
		}
	}
	d.comboBranchAt = 0
	impact := duration * .3
	if actor.motion != nil {
		if t := actor.motion.play.ClipTime(clip); t > 0 {
			duration, impact = t, t*.3
		}
		if t, ok := actor.motion.comboImpactTime(move); ok {
			impact = t
		}
	}
	if s.basicMeleeReady() && move < comboTwoRight && move != actor.class.lastBasicSwing() {
		if branch, ok := actor.motion.play.ClipFlagTime(clip, "KEY_Flag", false); ok && branch > impact && branch < duration {
			d.comboBranchAt = (duration - branch) / rate
		}
	}
	if s.maulSwing(move) {
		s.playerCue(cue + "_voice")
	} else {
		s.playerCue(cue)
	}
	d.playerAttack, d.playerWait, d.impactAt = move, duration/rate, (duration-impact)/rate
	d.comboLeft, d.comboQueued = d.playerWait+.35, false
	// Carry rapid presses across the authored link frames. A held D is
	// only a reservation: it cannot trigger its finisher until released.
	if move == comboTwo || move == comboThree {
		d.comboQueued = move == comboTwo && d.thirdBasicQueued || d.queuedRight != standing && d.queuedRight == actor.class.rightFinisher(move)
		if !d.thirdBasicQueued && d.rightFinisherPending != actor.class.rightFinisher(move) {
			d.rightFinisherPending = standing
		}
	} else {
		d.rightFinisherPending, d.queuedRight = standing, standing
	}
	d.thirdBasicQueued = false
	if s.groundedSwing() {
		yaw := float32(s.yaw) * rl.Rad2deg
		if s.moveDirection != (rl.Vector3{}) {
			yaw = facingDirection(s.moveDirection)
		}
		s.faceMelee(yaw)
	}
	s.openBlade(d, move)
}

func (s *scene) maulSwing(move movementState) bool {
	a := s.actor
	return (move == meleeStrike || move == comboTwo || move == comboTwoRight) && a != nil && a == s.activeActor() && a.class != nil && a.class.id == "blacksmith" && a.weaponSlot == 0 && a.motion != nil
}

func (s *scene) shurikenEquipped() bool {
	actor := s.activeActor()
	return actor != nil && actor == s.actor && actor.gear() != nil && actor.gear().clipPrefix == "Shuriken"
}

func (d *encounter) rolling() bool {
	return d.playerWait > 0 && (d.playerAttack == rollFront || d.playerAttack == rollBack)
}

func (a *geometry) rollDuration(clip string) float32 {
	if duration := a.motion.play.ClipTime(a.gear().clipPrefix + "_" + clip); duration > 0 {
		return duration
	}
	return a.motion.play.ClipTime(clip)
}

func (s *scene) startRoll(back bool) {
	d := &s.level.duel
	a := s.activeActor()
	if !s.mouseLook || !s.canAttack() || a == nil || a != s.actor || a.motion == nil || a.gear() == nil || s.jumping || s.guarding || d.playerWait > 0 || s.level.cast.charging != noSpell || d.chargeTime > 0 || d.bowDrawn {
		return
	}
	move, clip, cue := rollFront, "RollFront", "action/rollfront"
	if back {
		move, clip, cue = rollBack, "RollBack", "action/rollback"
	}
	duration := a.rollDuration(clip)
	if duration <= 0 {
		return
	}
	d.resetChain()
	d.playerAttack, d.playerWait = move, duration
	s.facing = float32(s.yaw) * rl.Rad2deg
	s.effects.emit(cue, soundSource{anchor: playerBody})
}

func (s *scene) advanceInput(dt float32, forward, click, secondary bool) bool {
	d := &s.level.duel
	if !s.normalPrimaryEquipped() || s.guarding || s.jumping || d.playerWait > 0 {
		d.forwardTap, d.projectionWindow = 0, 0
		return false
	}
	d.forwardTap = max(0, d.forwardTap-dt)
	d.projectionWindow = max(0, d.projectionWindow-dt)
	if forward {
		if d.forwardTap > 0 {
			d.projectionWindow = .32
		}
		d.forwardTap = .32
	}
	if (click || secondary) && d.projectionWindow > 0 {
		move := thrust
		if secondary {
			move = thrustRight
		} else if s.actor.class.id == "mage" {
			move = projection
		}
		if s.actor.motion.play.ClipTime(strikeClip(move)) == 0 {
			return false
		}
		d.request = move
		s.facing = float32(s.yaw) * rl.Rad2deg
		d.forwardTap, d.projectionWindow = 0, 0
		return true
	}
	return false
}

func (s *scene) groundSkill(move movementState) bool {
	return move == projection || move == chargedStrike && s.actor != nil && s.actor.class != nil && s.actor.class.id == "blacksmith"
}

// Local footprint: a strip in front of the wand or a circle around the maul.
// The same cover test applies to every hostile caught in it.
func (s *scene) hitGroundSkill(target *encounter, move movementState, q combatSample) bool {
	part, hit := q.firstPart(target.bodyBoxes())
	if !hit {
		return false
	}
	source := s.pos
	if move == chargedStrike {
		source = q.origin
	}
	if !target.canSeeWithin(s.level, source, 6) {
		return false
	}
	damage := 65
	if move == projection {
		damage = 50
	}
	target.enemyHP = max(0, target.enemyHP-s.combatClass().hitDamage(damage, move, target.foe()))
	if move == chargedStrike {
		s.showMeleeHit(target, move, part, false, false)
	} else if target.motion != nil {
		s.showMeleeHit(target, move, part, true, true)
	}
	return true
}

func (s *scene) throwShot(player, target *encounter, move movementState, visible bool) {
	player.playerAttack, player.playerWait = move, 1
	player.comboQueued = false
	if s.actor.class != nil {
		s.playerCue(shotSounds[s.actor.class.id])
	}
	origin, forward := s.shotRay()
	s.facing = facingDirection(forward)
	if s.shurikenEquipped() {
		s.throwStars(player, move)
		player.shurikenUsed++
		player.shurikenRefill = shurikenReload
		player.playerWait = shurikenInterval
		if player.shurikenUsed == shurikenCapacity {
			player.playerWait = shurikenReload
		}
		if m := s.actor.motion; m != nil && m.state == move {
			m.time = 0
		}
		return
	}
	if weapon := s.ballisticWeapon(); weapon != "" {
		fx := &s.level.combatFX
		fx.ballistics = append(fx.ballistics, s.newBallisticFlight(weapon))
		player.bowHeld = 0
		return
	}
	from := origin
	actor := s.activeActor()
	if gear := actor.gear(); gear != nil && actor.motion != nil {
		hand := rl.Vector3Transform(rl.Vector3{}, actor.weaponTransform(gear))
		from = rl.Vector3Add(s.pos, rl.Vector3RotateByAxisAngle(hand, up, s.poseFacing()*rl.Deg2rad))
	}
	reach := s.shotRange()
	player.bowHeld = 0
	var normal rl.Vector3
	end := rl.Vector3Add(origin, rl.Vector3Scale(forward, reach))
	dist, ok := float32(0), false
	if visible && target != nil {
		dist, ok = shotBodyDistance(target, origin, forward)
	}
	if ok && dist <= reach && !s.level.hitWithin(origin, forward, dist).Hit {
		end = rl.Vector3Add(origin, rl.Vector3Scale(forward, dist))
		strength := 25
		if gear := actor.gear(); gear != nil && gear.clipPrefix == "Wand" {
			strength = 24
		}
		target.enemyHP = max(0, target.enemyHP-s.combatClass().hitDamage(strength, move, target.foe()))
		s.contactAt(end, false)
	} else if wall := s.level.hitWithin(origin, forward, reach); wall.Hit {
		end = wall.Point
		normal = wall.Normal
	}
	if s.showHitboxes {
		s.level.combatFX.contactSample = combatSample{origin: origin, end: end, ray: true, left: sampleTime}
	}
	fx := &s.level.combatFX
	shot := linearShot{from: from, to: end, normal: normal, duration: .16}
	if gear := s.activeActor().gear(); gear != nil {
		shot.weapon = gear.clipPrefix
	}
	shot.from.Y += s.stepOffset
	if shot.hasModel(actor) {
		shot.duration = max(.12, rl.Vector3Distance(shot.from, end)/46)
	}
	shot.left = shot.duration
	fx.shots = append(fx.shots, shot)
}

func (s *scene) throwStars(player *encounter, move movementState) {
	origin, forward := s.shotRay()
	count, strength := 3, 25
	var grid [9]rl.Vector3
	if move == fallingStars {
		count, strength = 9, 12
		origin = rainOrigin(s.pos)
		grid = starGrid(s.yaw, s.pitch)
		s.playerCue("throwdagger")
	}
	hand := origin
	if a := s.actor; a.motion != nil && a.gear() != nil {
		grip := rl.Vector3Transform(rl.Vector3{}, a.weaponTransform(a.gear()))
		hand = rl.Vector3Add(s.playerDrawPos(), rl.Vector3RotateByAxisAngle(grip, up, s.poseFacing()*rl.Deg2rad))
	}
	for i := range count {
		dir := grid[i]
		if move != fallingStars {
			dir = rl.Vector3RotateByAxisAngle(forward, up, float32(i-count/2)*12*rl.Deg2rad)
		}
		target, dist, normal := s.shotSurface(origin, dir, s.shotRange())
		end := rl.Vector3Add(origin, rl.Vector3Scale(dir, dist))
		shot := linearShot{weapon: "Shuriken", from: hand, to: end, normal: normal, duration: max(.12, rl.Vector3Distance(hand, end)/46)}
		shot.left = shot.duration
		s.level.combatFX.shots = append(s.level.combatFX.shots, shot)
		if s.showHitboxes {
			s.traceContact(origin, end, 0)
		}
		if target != nil {
			damage := s.combatClass().hitDamage(strength, attacking, target.foe())
			if target.guardsFrom(origin) {
				s.contactAt(end, true)
				if move != fallingStars {
					continue
				}
				damage = max(1, damage/2)
			}
			if player.starHits == nil {
				player.starHits = make(map[*encounter]int)
			}
			player.starHits[target] += damage
			if s.lab {
				target.practiceHit.pending++
			}
		}
	}
}

func (s *scene) shotRange() float32 {
	if actor := s.activeActor(); actor != nil && actor.weaponSlot == 1 {
		if gear := actor.gear(); gear != nil {
			switch gear.clipPrefix {
			case "Dagger", "Shuriken":
				return 18
			case "Mace":
				return fireBallSpeed * spellLifetime
			}
		}
	}
	return 8
}

func (s *scene) shotRay() (rl.Vector3, rl.Vector3) {
	return rl.Vector3Add(s.pos, up), rl.Vector3Negate(cameraDirection(s.yaw, s.pitch))
}

func (s *scene) hostiles(visit func(*encounter)) {
	if m := s.level.waves; m != nil {
		for i := range m.enemies {
			c := &m.enemies[i]
			if !c.friendly && c.enemyHP > 0 {
				visit(&c.encounter)
			}
		}
	} else if d := &s.level.duel; d.active && d.enemyHP > 0 {
		visit(d)
	}
}

// First creature intersecting the shot before the scenery. A covered target,
// a creature behind the player or an ally cannot receive the projectile.
func (s *scene) firstShotContact(from, dir rl.Vector3, reach float32) (*encounter, float32) {
	target, end, _ := s.shotSurface(from, dir, reach)
	return target, end
}

func (s *scene) shotSurface(from, dir rl.Vector3, reach float32) (*encounter, float32, rl.Vector3) {
	end := reach
	var normal rl.Vector3
	if wall := s.level.hitWithin(from, dir, reach); wall.Hit {
		end = wall.Distance
		normal = wall.Normal
	}
	var nearest *encounter
	s.hostiles(func(e *encounter) {
		dist, hit := shotBodyDistance(e, from, dir)
		if hit && dist < end {
			nearest, end = e, dist
			normal = rl.Vector3{}
		}
	})
	return nearest, end, normal
}

func (s *scene) aimedOpponent(player *encounter) *encounter {
	if player.request == frontGrip {
		var nearest *encounter
		best := float32(1e30)
		reach := s.gripBox()
		s.hostiles(func(e *encounter) {
			dist := rl.Vector3Distance(e.pos, s.pos)
			if dist <= best && e.canBeGripped() && e.canTarget(s.level, s.pos) && reach.touches(e.bodyBoxes()) {
				best, nearest = dist, e
			}
		})
		return nearest
	}
	if s.ballisticWeapon() != "" {
		return nil // resolve the throw when it arrives
	}
	from, dir := s.shotRay()
	reach := s.shotRange()
	if s.activeActor() != s.actor {
		reach = bowRange
	}
	aim, _ := s.firstShotContact(from, dir, reach)
	return aim
}

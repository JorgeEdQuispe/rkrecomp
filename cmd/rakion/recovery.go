package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (move movementState) isRecovery() bool { return move >= fallFront && move <= riseAttack }

func (d *encounter) recovering() bool {
	return d.playerWait > 0 && d.playerAttack.isRecovery()
}

func (d *encounter) recoveryProtected() bool {
	return d.recovering() && d.playerWait > d.protectedWait[0] && d.playerWait <= d.protectedWait[1]
}

func (m *actorMotion) recoveryClip(move movementState) string {
	name := [...]string{"Struck_FrontDown", "Struck_BackDown", "Rise", "RollFront", "RollBack", "RollFront", "RollFront", "Swing_Rising"}[move-fallFront]
	if clip := m.stance + "_" + name; m.play.ClipTime(clip) > 0 {
		return clip
	}
	return name
}

// Called only after a hostile hit has passed visibility, contact and guard.
// The local heavy strike and the Blazer's push are distinct reactions.
func (s *scene) creatureImpact(foe *encounter) {
	switch creatureFamily(foe.foe().name) {
	case "taurus":
		if s.knockPlayerDown(s.faces(foe.pos)) {
			s.jumping, s.verticalSpeed = true, 4 // local lift from the horn strike
			return
		}
	case "blazer":
		away := rl.Vector3Subtract(s.pos, foe.pos)
		away.Y = 0
		if rl.Vector3LengthSqr(away) > .001 {
			s.moveOnMap(rl.Vector3Normalize(away), .35)
		}
	}
	s.startStandingHit()
}

func (d *encounter) inStandingHit() bool {
	return d.playerAttack == struckStanding && d.playerWait > 0
}

// Walk away during a standing hit, but finish the rig's reaction before
// accepting another attack. Falls and committed techniques have their own clocks.
func (s *scene) startStandingHit() {
	d, a := &s.level.duel, s.activeActor()
	if a == nil || a.motion == nil || a.motion.play == nil || s.jumping || d.techniqueLocked() || a.changingWeapon() {
		return
	}
	m := a.motion
	if !m.stanceClip("Struck_Left") {
		return
	}
	m.state, m.time = struckStanding, 0
	d.playerAttack, d.playerWait = struckStanding, float32(m.play.LastFrameTime())
	d.resetChain()
	d.cancelDraw()
	d.blade, d.request, d.chargeTime = nil, standing, 0
	d.chaos = chaosCombat{}
	if a != s.actor {
		d.chaos.form = a
	}
	s.guarding, s.level.cast.charging = false, noSpell
}

func (s *scene) knockPlayerDown(front bool) bool {
	d, a := &s.level.duel, s.actor
	if a == nil || a != s.activeActor() || a.class == nil || a.motion == nil || d.playerHP <= 0 || d.recoveryProtected() || d.recovering() && (d.playerAttack == fallFront || d.playerAttack == fallBack) {
		return false
	}
	move := fallBack
	if front {
		move = fallFront
	}
	if !s.startRecovery(move) {
		return false
	}
	d.resetChain()
	d.cancelDraw()
	d.chargeTime, d.request, d.wakeChoice = 0, standing, riseInPlace
	s.guarding, s.jumpBuffer, s.level.cast.charging = false, 0, noSpell
	return true
}

func (s *scene) startRecovery(move movementState) bool {
	d, m := &s.level.duel, s.actor.motion
	clip := m.recoveryClip(move)
	length := m.play.ClipTime(clip)
	if length <= 0 {
		return false
	}
	rate := float32(1)
	if move == riseAttack {
		rate = s.combatClass().meleeRate()
	}
	d.playerAttack, d.playerWait = move, length/rate
	d.blade, d.impactAt = nil, 0
	d.clipProtection(m, clip, rate)
	switch move {
	case riseForward, riseLeft, riseRight:
		s.effects.emit("action/rollfront", soundSource{anchor: playerBody})
	case riseBackward:
		s.effects.emit("action/rollback", soundSource{anchor: playerBody})
	case riseAttack:
		s.playerCue("swing_rising")
		// A single window identifies the entire sweep for all victims.
		w := &bladeWindow{move: move, duration: length, rate: rate}
		if spans := m.play.ClipFlagWindows(clip, "HIT_Flag"); len(spans) > 0 {
			w.open, w.close = spans[0][0], spans[0][1]
		} else {
			// The ninja's pulse coincides with the end of the visual
			// disappearance. Dummy01 is a visibility track, not a hit flag.
			w.open = length / 2
			if at, ok := m.play.ClipFlagTime(clip, "Dummy01_Switch", false); ok {
				w.open = at
			}
			w.close = w.open
		}
		d.blade = w
	}
	return true
}

func (s *scene) chooseRecovery(primary, secondary bool, dir rl.Vector3) {
	d := &s.level.duel
	if d.playerAttack != fallFront && d.playerAttack != fallBack || d.wakeChoice == riseAttack {
		return
	}
	right := s.actor.class.id == "swordman" && s.actor.weaponSlot == 0
	switch {
	case right && secondary || !right && primary:
		d.wakeChoice = riseAttack
	case abs32(dir.X) > .3 && abs32(dir.X) > abs32(dir.Z):
		d.wakeChoice = riseRight
		if dir.X < 0 {
			d.wakeChoice = riseLeft
		}
	case dir.Z < -.3:
		d.wakeChoice = riseForward
	case dir.Z > .3:
		d.wakeChoice = riseBackward
	default:
		d.wakeChoice = riseInPlace
	}
}

// The normal rigs have no lateral roll clip. Turn the forward roll for
// both root travel and the visible pose, preserving the actor's heading.
func (move movementState) rollFacing(facing float32) float32 {
	switch move {
	case riseLeft:
		return facing + 90
	case riseRight:
		return facing - 90
	}
	return facing
}

func (s *scene) advanceRecovery(d *encounter, previous float32) bool {
	move := d.playerAttack
	if move == fallFront || move == fallBack {
		if d.playerWait == 0 {
			if s.jumping {
				// In the low-gravity shaft the floor can be more than ten
				// seconds away. After the full knockdown clip, let both
				// players and bots steer again if landing is still distant.
				// A queued wake-up strike requires ground contact.
				if accel := s.level.accelerationAt(s.pos); accel < gravity {
					// Look one second ahead and keep at least a metre for landing.
					drop := max(float32(1), -s.verticalSpeed+accel/2)
					if !s.level.hitWithin(rl.Vector3Add(s.pos, up), down, 1+drop).Hit {
						d.playerAttack, d.wakeChoice = standing, riseInPlace
						return false
					}
				}
				d.playerWait = .001 // hold the final fallen pose until grounded
			} else if !s.startRecovery(d.wakeChoice) {
				d.playerAttack = standing
			}
		}
		return false
	}
	clip := s.actor.motion.recoveryClip(move)
	rate := float32(1)
	if move == riseAttack {
		rate = d.blade.rate
	}
	end := s.actor.motion.play.ClipTime(clip)
	from, to := end-previous*rate, end-d.playerWait*rate
	s.moveWithClip(clip, from, to, move.rollFacing(s.facing))
	if d.playerWait == 0 {
		d.playerAttack = standing
	}
	if move != riseAttack || s.jumping {
		return false
	}
	w := d.blade
	if from >= w.close || to < w.open {
		return false
	}
	// The wake-up sweep reaches all sides, including a Nak at the feet.
	origin := rl.Vector3Add(s.pos, rl.Vector3{Y: .45})
	d.strike = combatSample{origin: origin, reach: meleeReach, window: w}
	if s.actor.class.id == "ninja" {
		s.level.combatFX.ninjaBlastPos, s.level.combatFX.ninjaBlastLeft = s.pos, ninjaBlastLife
		s.effects.playAt("npcs/npcsoulcannon/explosion", s.pos)
	}
	s.rememberContact(d.strike)
	return true
}

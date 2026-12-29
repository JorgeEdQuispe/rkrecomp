package main

import rl "github.com/gen2brain/raylib-go/raylib"

type chaosImpact struct {
	damage int
	knock  bool
	stun   bool
	direct int // part of damage that goes straight to HP
	push   float32
}

const chaosMeleeReach = 2.2

type chaosTrace struct {
	start, end rl.Vector3
	color      rl.Color
}

func (s *scene) chaosStrike(move movementState, target *encounter, last bool) map[*encounter]chaosImpact {
	id := s.actor.class.id
	from := rl.Vector3Add(s.pos, up)
	dir := rl.Vector3Negate(cameraDirection(float64(s.facing)*rl.Deg2rad, 0))
	if id == "mage" || id == "battlebow" || id == "ninja" && move == chargedStrike {
		dir = rl.Vector3Negate(cameraDirection(s.yaw, s.pitch))
		s.facing = facingDirection(dir)
	}
	fx := &s.level.combatFX
	if move == chaosPrayer {
		s.effects.playAt("effects/healing", s.pos)
		if s.level.waves != nil {
			s.castPrayer()
		} else {
			// Solo practice and two-window duels have no allies. Use the shared
			// room effect clock to draw the spell in both clients.
			fx.chaosRing(s.pos, prayerRadius, healMint)
			fx.ringLeft = prayerSeconds
			fx.prayerFloor = nil
		}
		return nil
	}
	hits := make(map[*encounter]chaosImpact)
	switch {
	case id == "battlebow" && move == guardSpecial:
		q := combatSample{origin: rl.Vector3Add(s.pos, rl.Vector3{Y: .65}), reach: chaosMeleeReach}
		s.chaosMeleeContacts(hits, q, 25, move, false, false)
		fx.chaosRing(s.pos, chaosMeleeReach, rl.SkyBlue)
		fx.ringLeft = archerRayTime
	case id == "battlebow":
		count := 1
		cue := "shootarrow"
		if move == castingFireBall {
			count = 5
			cue = "shootarrow_multi_chaos"
		}
		s.chaosFan(hits, from, dir, count, 5, bowRange, 30, count > 1, count > 1, rl.White)
		s.playerCue(cue)
	case id == "mage" && move == castingFireBall:
		s.launchChaosFire()
	case id == "ninja" && move == chargedStrike:
		s.chaosFan(hits, from, dir, 9, 4, bowRange, 8, true, false, rl.Red)
		s.playerCue("throwdagger")
	case move == phoenix:
		q := combatSample{origin: rl.Vector3Add(s.pos, rl.Vector3{Y: .65}), reach: chaosMeleeReach}
		s.chaosMeleeContacts(hits, q, 18, guardSpecial, true, false)
		fx.chaosRing(s.pos, chaosMeleeReach, rl.Orange)
	default:
		radius := float32(chaosMeleeReach)
		knock := move == comboThree || last && (move == guardSpecial || move == chargedStrike && id == "blacksmith")
		area := move == comboThree && (id == "blacksmith" || id == "ninja")
		var q combatSample
		if area {
			radius = 2.8
			if id == "blacksmith" {
				radius = 5
			}
			fx.chaosRing(s.pos, radius, rl.Orange)
			if id == "blacksmith" {
				fx.ringLeft = chaosHammerLife
			}
			q = combatSample{origin: s.pos, reach: radius}
		} else {
			q = s.meleeSample(move, radius)
		}
		damage := 35
		if id == "swordman" && move == guardSpecial {
			damage = 20
		}
		s.chaosMeleeContacts(hits, q, damage, move, knock, area && id == "blacksmith")
	}
	if move == phoenix || id == "ninja" && move == chargedStrike {
		for e, h := range hits {
			h.direct = h.damage
			hits[e] = h
		}
	}
	return hits
}

func (s *scene) chaosMeleeContacts(hits map[*encounter]chaosImpact, q combatSample, damage int, move movementState, knock, groundOnly bool) {
	s.rememberContact(q)
	s.hostiles(func(e *encounter) {
		if groundOnly && (e.dropRemaining > 0 || e.foe().name == "Dragon") {
			return
		}
		if q.window != nil && e.lastBlade == q.window || !e.canTarget(s.level, s.pos) {
			return
		}
		part, ok := q.firstPart(e.bodyBoxes())
		if !ok {
			return
		}
		if s.showHitboxes {
			s.level.combatFX.confirmPart(part)
		}
		e.lastBlade = q.window
		if isCombo(move) && move != comboThree && e.guardsFrom(s.pos) {
			s.contactAt(part.center, true)
			return
		}
		hits[e] = chaosImpact{damage: s.combatClass().hitDamage(damage, move, e.foe()), knock: knock,
			stun: move == guardSpecial && s.actor.class.id == "battlebow"}
	})
}

func (s *scene) chaosFan(hits map[*encounter]chaosImpact, from, forward rl.Vector3, count int, degrees, reach float32, damage int, knock, bypassGuard bool, tint rl.Color) {
	fx := &s.level.combatFX
	for i := range count {
		angle := float32(i-count/2) * degrees * rl.Deg2rad
		dir := rl.Vector3RotateByAxisAngle(forward, up, angle)
		nearest, end := s.firstShotContact(from, dir, reach)
		point := rl.Vector3Add(from, rl.Vector3Scale(dir, end))
		if nearest != nil {
			if !bypassGuard && nearest.guardsFrom(from) {
				s.contactAt(point, true)
			} else {
				if s.lab {
					nearest.practiceHit.pending++
				}
				hits[nearest] = chaosImpact{damage: hits[nearest].damage + s.combatClass().hitDamage(damage, attacking, nearest.foe()), knock: knock}
			}
		}
		fx.chaosTraces = append(fx.chaosTraces, chaosTrace{from, point, tint})
	}
	fx.traceLeft = .15
}

func (s *scene) applyChaosHit(e *encounter, hit chaosImpact) {
	if hit.damage == 0 {
		return
	}
	e.enemyHP = max(0, e.enemyHP-hit.damage)
	if hit.knock && e.enemyHP > 0 {
		e.attackWindup = 0
		s.meleeReaction(e, guardSpecial, false, true)
		if !e.knockedDown {
			e.heldLeft, e.heldClip = .7, "Idle00"
		}
	} else if hit.stun && e.enemyHP > 0 && !e.knockedDown {
		s.meleeReaction(e, guardSpecial, false, false)
		e.stun()
	} else if move := s.level.duel.playerAttack; e.enemyHP > 0 && (isCombo(move) || move == chargedStrike || move == guardSpecial || move == jumpStrike) {
		// Ordinary contact plays a reaction without cancelling the target's
		// action. Stuns and knockdowns have separate recovery rules.
		s.meleeReaction(e, move, true, false)
	}
	s.contactFX(e.pos, false)
}

func (s *scene) pushChaosTargets(hits map[*encounter]chaosImpact, distance, dt float32) {
	push := func(e *encounter) {
		hit := hits[e]
		if !hit.knock || e.enemyHP <= hit.damage || e.dropRemaining > 0 {
			return
		}
		// Locally controlled opponents are mirrors of another body. Only
		// the owner can move it after simultaneous contacts are resolved.
		if e.stationary {
			hit.push = distance
			hits[e] = hit
			return
		}
		away := rl.Vector3Subtract(e.pos, s.pos)
		away.Y = 0
		if rl.Vector3LengthSqr(away) > .001 {
			e.pushDir, e.pushLeft = rl.Vector3Normalize(away), distance
			e.advancePush(s, dt)
		}
	}
	if m := s.level.waves; m != nil {
		for i := range m.enemies {
			e := &m.enemies[i]
			if !e.immortal {
				push(&e.encounter)
				m.pushing = m.pushing || e.pushLeft > 0
			}
		}
	} else {
		push(&s.level.duel)
	}
}

// Move a thrown victim in short grounded steps, stopping at the first body,
// ledge or wall. A stage sentry and an airborne enemy stay in place.
func (e *encounter) advancePush(s *scene, dt float32) {
	travel := min(e.pushLeft, 9*dt)
	for travel > 0 {
		step := min(.1, travel)
		facing := e.facing
		if e.enemyHP <= 0 || e.stationary || e.dropRemaining > 0 || !e.tryStep(s, e.pushDir, step, e.foe().radius, 0) {
			e.pushLeft = 0
			break
		}
		e.facing = facing
		e.pushLeft = max(0, e.pushLeft-step)
		travel -= step
	}
}

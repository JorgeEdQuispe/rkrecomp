package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type battleBrain struct {
	runner                                   routeRunner
	bank                                     *routeNode
	change, wait, hold, block                float32
	secondary, lastPrimary, lastSecondary    bool
	chord, seekingHeal, coveringMage         bool
	turn                                     int
	attempts, lastDamage                     int
	approach, defend, technique, nextCounter float32
	closeAt                                  rl.Vector3
	closeIdle                                float32
	focus                                    int     // one-based slot in this fighter's view
	blockedCell                              int     // one-based summoned creature in this fighter's view
	retryCell                                float32 // match time at which to retry a hidden summon
	track                                    botTrack
	advance                                  int
}

func (b *battleBrain) buttons(pad *padMotion, primary, secondary bool) {
	pad.primary = attackButton{primary && !b.lastPrimary, primary, !primary && b.lastPrimary}
	pad.secondary = attackButton{secondary && !b.lastSecondary, secondary, !secondary && b.lastSecondary}
	b.lastPrimary, b.lastSecondary = primary, secondary
}

// A nearby threat can pull a guard away from the objective. The carrier
// keeps moving toward the opposing master while the escort engages.
func (a *arenaBattle) botGoal(seat int) *stageCreature {
	p := &a.players[seat]
	b := p.body
	m := b.level.waves
	var primary, near *stageCreature
	rangeBest := float32(math.MaxFloat32)
	best := rangeBest
	for i := range m.enemies {
		c := &m.enemies[i]
		if c.friendly || c.enemyHP <= 0 || a.mode == golemBattle && (i == a.masters[0] || i == a.masters[1]) {
			continue
		}
		if c.cellSlot != 0 && p.brain.blockedCell == i+1 && a.field.elapsed < p.brain.retryCell && !c.canSeeWithin(b.level, b.pos, 30) {
			continue
		}
		other := i + 1
		if other == seat {
			other = 0
		}
		if a.isLeader(other) || a.carrier >= 0 && other == a.carrier {
			primary = c
		}
		d, score := a.botPriority(seat, i, other, c)
		if score < best {
			best, rangeBest, near = score, d, c
		}
	}
	if goal := a.orderedGoal(seat, near, rangeBest); goal != nil {
		return goal
	}
	if a.mode == golemBattle {
		if a.carrier == seat || a.openMasters {
			return &m.enemies[a.masters[1-p.team]]
		}
		if a.carrier < 0 {
			primary = &m.enemies[a.gold]
			if near != primary && rangeBest <= 7 && a.contestGold(seat, primary, rangeBest) {
				return primary
			}
		} else if a.players[a.carrier].team == p.team && rangeBest > 7 {
			// Follow a friendly carrier without making it a combat target.
			slot := a.carrier
			if slot == 0 {
				slot = seat
			}
			return &m.enemies[slot-1]
		}
	}
	if primary != nil && (rangeBest > 7 || near == nil || primary == near) {
		return primary
	}
	return near
}

func (p *battlePlayer) enemiesInReach() int {
	count := 0
	m := p.body.level.waves
	for i := range m.enemies {
		c := &m.enemies[i]
		if !c.friendly && !c.immortal && c.enemyHP > 0 && c.canSeeWithin(p.body.level, p.body.pos, 2.25) {
			count++
		}
	}
	return count
}

func (p *battlePlayer) aimAt(c *stageCreature) {
	b := p.body
	target := c.bodyAim()
	from := rl.Vector3Add(b.pos, up)
	gear := b.actor.gear().clipPrefix
	if b.activeActor() != b.actor {
		gear = "" // Chaos fans are rays without projectile drop.
	}
	if gear == "Bow" && b.level.duel.bowHeld >= .2 {
		from = b.newBallisticFlight("Bow").pos
	}
	target = p.shotLead(gear, from, target)
	delta := rl.Vector3Subtract(target, from)
	distance := math.Hypot(float64(delta.X), float64(delta.Z))
	yaw := math.Atan2(float64(-delta.X), float64(-delta.Z))
	// Keep the last safe aim if tracking a runner would turn the charged
	// shuriken retreat toward a drop.
	if b.level.duel.chargeTime > 0 && b.shurikenEquipped() && yaw != b.yaw && !b.rainRetreat(yaw) {
		return
	}
	b.yaw = yaw
	rise := float64(delta.Y)
	switch gear {
	case "Bow":
		seconds := p.arrowTime(distance)
		rise += .5 * flightGravity * seconds * seconds
	case "Axe":
		seconds := distance / 18
		rise += .5*flightGravity*seconds*seconds - 4*seconds
	case "Mace":
		if b.level.cast.charging == magicBomb {
			// Aim the fully charged bomb from the same height and with the
			// same launch velocity as flyBomb. Fire Ball follows a direct ray.
			v := bombVelocity(rl.Vector3{X: 1}, fireBallCharge)
			flight := distance / float64(v.X)
			for range 3 {
				rise = float64(delta.Y) + .5*flightGravity*flight*(flight+float64(spellTick)) - float64(v.Y)*flight
				flight = math.Hypot(distance, rise) / float64(v.X)
			}
		}
	}
	b.pitch = -math.Atan2(rise, distance)
	if b.level.duel.playerWait <= 0 {
		b.facing = float32(b.yaw) * rl.Rad2deg
	}
}

// Count only attempts to walk. Jumping and holding guard suspend the check.
func (r *battleBrain) stalled(b *scene, dt float32) bool {
	if b.jumping || floorDistance(b.pos, r.closeAt) > .18 {
		r.closeIdle, r.closeAt = 0, b.pos
	} else if r.block == 0 {
		r.closeIdle += dt
		if r.closeIdle > .36 {
			r.closeIdle = 0
			return true
		}
	}
	return false
}

// An order or a new sword bearer can change the rally point mid-draw.
// Resolve offensive charges before turning to an ally. A charged mage
// staff heals allies, so it can stay aimed at the escort target.
func (p *battlePlayer) escortTarget(ally *stageCreature) *stageCreature {
	b, brain := p.body, &p.brain
	d, cast := &b.level.duel, &b.level.cast
	if !d.bowDrawn && cast.charging == noSpell && (d.chargeTime == 0 || b.actor.class.id == "mage") {
		return ally
	}
	enemies := b.level.waves.enemies
	if slot := brain.focus - 1; slot >= 0 && slot < len(enemies) {
		c := &enemies[slot]
		if !c.friendly && !c.immortal && c.enemyHP > 0 && c.canSeeWithin(b.level, b.pos, 30) {
			return c
		}
	}
	// The old target is gone. Redirect a prepared missile to the nearest
	// visible threat in range before falling back to the escort.
	if d.bowDrawn || cast.charging != noSpell {
		reach := float32(16)
		if b.actor.class.id == "battlebow" {
			reach = 30
		} else if b.actor.class.id == "mage" {
			reach = 21
		}
		var best *stageCreature
		for i := range enemies {
			c := &enemies[i]
			if c.friendly || c.immortal || c.enemyHP <= 0 || !c.canSeeWithin(b.level, b.pos, reach) {
				continue
			}
			reach, best = rl.Vector3Distance(b.pos, c.pos), c
		}
		if best != nil {
			return best
		}
	}
	d.cancelDraw()
	d.chargeTime, cast.charging = 0, noSpell
	brain.hold, brain.secondary, brain.chord = 0, false, false
	return ally
}

func (a *arenaBattle) botInput(i int, dt float32) (padMotion, float32, bool) {
	p := &a.players[i]
	b, brain := p.body, &p.brain
	difficulty := a.lineup[i].difficulty
	d := &b.level.duel
	brain.change = max(0, brain.change-dt)
	brain.wait = max(0, brain.wait-dt)
	brain.block = max(0, brain.block-dt)
	brain.hold = max(0, brain.hold-dt)
	brain.approach = max(0, brain.approach-dt)
	brain.defend = max(0, brain.defend-dt)
	brain.technique = max(0, brain.technique-dt)
	// A hit clears the actor's draw or charge. Release its input too,
	// so the next attack starts with a fresh press after the reaction.
	if (d.inStandingHit() || d.recovering()) && brain.hold > 0 {
		brain.hold, brain.chord, brain.secondary = 0, false, false
		brain.wait = min(brain.wait, .29)
		if difficulty == trainingBot {
			brain.wait = max(brain.wait, .63)
		}
	}
	if p.damage > brain.lastDamage {
		brain.lastDamage, brain.attempts = p.damage, 0
	}
	brain.seekingHeal = false
	speed := b.classSpeed(runSpeed)
	var pad padMotion
	var jump bool
	if !b.jumping {
		brain.bank = nil
	}
	if b.level.lavaPool != nil && !d.techniqueLocked() {
		if brain.bank == nil && b.level.inLava(b.pos) {
			brain.bank = a.route.lavaBank(b.pos)
		}
		if bank := brain.bank; bank != nil {
			dir := rl.Vector3Subtract(bank.pos, b.pos)
			dir.Y = 0
			speed = min(speed, rl.Vector3Length(dir)/max(dt, .001))
			pad.walk = rl.Vector3RotateByAxisAngle(rl.Vector3Normalize(dir), up, -float32(b.yaw))
			brain.runner, brain.track = routeRunner{}, botTrack{}
			brain.focus, brain.advance, brain.hold, brain.block = 0, 0, 0, 0
			brain.buttons(&pad, false, false)
			d.cancelDraw()
			return pad, speed, !b.jumping
		}
	}
	target := a.botGoal(i)
	if target != nil && target.friendly {
		target = p.escortTarget(target)
	}

	if target != nil {
		dist := floorDistance(b.pos, target.pos)
		visible := target.canSeeWithin(b.level, b.pos, 30) && abs32(target.pos.Y-b.pos.Y) < max(1.65, dist*.65)
		// On the release frame, the combat handler still needs the equipped
		// weapon. Switching, jumping or guarding here would discard the
		// finished charge before readCombat sees the button come up.
		if brain.hold == 0 && (brain.lastPrimary || brain.lastSecondary) && !b.jumping && d.playerWait <= 0 &&
			(d.bowDrawn || d.chargeTime > 0 || b.level.cast.charging != noSpell) {
			p.observe(target, visible && !target.friendly, dt)
			p.aimAt(target)
			brain.buttons(&pad, false, false)
			return pad, 0, false
		}
		if walk := a.seekHeal(i, dist); walk != (rl.Vector3{}) {
			pad.walk, brain.seekingHeal = walk, true
			brain.advance, brain.track = 0, botTrack{}
			brain.buttons(&pad, false, false)
			return pad, speed, false
		}
		a.tryBotChaos(i, target, dist, visible)
		transformed := b.activeActor() != b.actor
		fireRange := float32(0)
		switch b.actor.class.id {
		case "battlebow":
			fireRange = 26
			if difficulty == veteranBot {
				fireRange = 30
			}
		case "mage":
			fireRange = 13
		case "blacksmith":
			fireRange = 11
		case "swordman":
			fireRange = 12
			// Equip the dagger before a closing opponent reaches melee.
			// Leave a margin inside its 18-unit flight limit.
			if difficulty == veteranBot && !transformed && target.foe().character {
				fireRange = 16
			}
		case "ninja":
			fireRange = 14
		}
		mage := !transformed && b.actor.class.id == "mage"
		brain.coveringMage = mage && difficulty == veteranBot && !target.friendly &&
			target.foe().character && target.class != "mage" && a.coverCaster(i, target)
		if mage && difficulty != trainingBot {
			fireRange = 21
			if dist >= 7 && a.prepareBlessing(i) {
				brain.buttons(&pad, false, true)
				return pad, 0, false
			}
		}
		// A just-released spell can still hit. Close the gap after missed
		// casts against mobile fighters, not while a bomb is in flight.
		missed := mage && brain.attempts >= 2 && target.foe().character &&
			b.level.cast.flying == noSpell && len(b.level.cast.bombs) == 0
		if (brain.attempts >= 4 || missed) && brain.hold <= 0 && d.playerWait <= 0 {
			brain.attempts, brain.approach = 0, 5
		}
		ranged := b.actor.weaponSlot == 1
		if transformed {
			switch b.actor.class.id {
			case "battlebow", "mage", "ninja":
				ranged = true
			default:
				ranged = false
			}
		}
		if difficulty == veteranBot && visible && !transformed && p.evadeRush(target, dist) {
			brain.buttons(&pad, false, false)
			return pad, 0, false
		}
		if difficulty == veteranBot && visible && !target.friendly && brain.hold == 0 && !b.jumping {
			// Answer a knockdown through the same recovery buttons as the player.
			if d.playerAttack == fallFront || d.playerAttack == fallBack {
				p.recoverButtons(&pad, dist, a.field.elapsed)
				return pad, 0, false
			}
			if !ranged && d.playerWait <= 0 {
				p.guardThreat(target, dist)
			}
		}
		if difficulty != trainingBot && !target.friendly && target.foe().character && visible && dist > 3 && dist < 15 &&
			brain.defend == 0 && brain.hold == 0 && !b.jumping && d.hurtLeft > 0 {
			brain.defend = 3.4
			if !ranged || b.actor.class.id == "blacksmith" || b.actor.class.id == "swordman" {
				brain.approach, brain.block = 3, .8
				brain.change = 0
				// A mage closing alone with a wand can see the next draw
				// soon after this guard. Keep advancing between blocks.
				if difficulty == veteranBot && mage && !brain.coveringMage && target.class == "battlebow" &&
					target.motion != nil && target.motion.stance == "Bow" {
					brain.defend = brain.block + .35
				}
			} else if d.playerWait == 0 {
				brain.block, brain.wait = .56, .63
			}
		}
		// Equip a bow or casting staff on the approach. Waiting to see
		// the enemy before changing weapons costs a full opening volley.
		prepare := difficulty != trainingBot && (mage || b.actor.class.id == "battlebow") && dist > 8
		wantRange := !target.friendly && brain.approach == 0 && (prepare ||
			visible && dist <= fireRange && (dist > 5.5 || ranged && dist > 2.65))
		if mage && difficulty != trainingBot && wantRange {
			wantRange = a.canPrepareSpell(i, target, dist, visible)
		}
		if mage && a.mode == golemBattle {
			// The gold golem, bearer and master can be a portal apart.
			// Don't stop to swap gear on every distant change of target.
			if !visible && dist > 12 {
				wantRange = ranged
			} else if difficulty != trainingBot && !ranged && dist < 12 {
				// Keep the wand for ice if the fight is already close.
				wantRange = false
			}
		}
		if !transformed && wantRange != ranged && !b.jumping && brain.change <= 0 && d.playerWait <= 0 && brain.hold == 0 && !b.actor.changingWeapon() {
			b.switchWeapon()
			brain.change = 2.2
			ranged = b.actor.weaponSlot == 1
		}
		meleeDistance := target.foe().radius + .69
		inRange := visible && (dist <= meleeDistance || ranged && brain.approach == 0 && dist <= fireRange+1)
		if target.friendly {
			inRange = visible && dist < 2.5
		}
		// A shot may become possible at the apex while a ledge
		// still separates the fighter from its landing. Keep
		// steering in the air even when a target comes into range.
		r := &brain.runner
		crossing := b.jumping && r.cursor < len(r.path) && r.path[r.cursor].jump
		p.observe(target, visible && !target.friendly, dt)
		if !d.techniqueLocked() && !b.actor.changingWeapon() {
			p.aimAt(target)
			advance := false
			if !ranged && !target.friendly && !target.immortal && visible && abs32(target.pos.Y-b.pos.Y) < .75 {
				advance = p.advanceButtons(&pad, target, dist, difficulty, dt)
			} else {
				brain.advance = 0
			}
			if target.friendly && inRange && !b.jumping && d.playerWait <= 0 && brain.hold == 0 {
				pad.walk = b.escortSpace(target)
			} else if !crossing && !transformed && visible && ranged && brain.hold > 0 {
				pad.walk = p.aimWalk(target, dist, difficulty)
			} else if visible && !transformed && ranged && difficulty == veteranBot && b.actor.class.id == "battlebow" &&
				!b.jumping && !d.bowDrawn && d.playerWait > 0 && d.playerAttack == attacking && brain.block == 0 &&
				!target.friendly && target.foe().character && dist > 1.5 && dist < 13 && target.facingPoint(b.pos) {
				pad.walk = b.bowRetreat()
			} else if brain.block > 0 && b.actor.class.id != "blacksmith" && d.playerWait <= 0 && !b.jumping {
				// A stationary guard is deliberate. Feeding its position to
				// the route runner would trigger an escape jump on release.
				brain.closeIdle, brain.runner = 0, routeRunner{}
			} else if crossing || !advance && !inRange && brain.hold == 0 && !d.bowDrawn {
				direction := rl.Vector3Subtract(target.pos, b.pos)
				direction.Y = 0
				if !crossing && visible && dist < 3 && abs32(b.pos.Y-target.pos.Y) < .7 {
					direction = rl.Vector3Normalize(direction)
					speed = min(speed, max(0, dist-meleeDistance+.05)/dt)
					// The low dividers in Gravity are below the line of
					// sight. An enemy across one looks close enough to
					// approach directly, even when the feet cannot pass.
					blocked := brain.stalled(b, dt)
					if !b.jumping && b.level.accelerationAt(b.pos) < gravity {
						// Below the rim, pass a teammate on foot even
						// when the opponent is close enough to pursue directly.
						direction, _ = r.passBody(b, direction, speed, dt, blocked)
					} else {
						jump = blocked
					}
				} else {
					goal := p.approachPoint(a.route, target)
					direction, speed, jump = brain.runner.steer(a.route, b, goal, dt, speed)
					if target.cellSlot != 0 && !visible && !jump && len(r.path) == 0 {
						// A summon following a respawned opponent can be on
						// an impassable cliff. Rejoin the fight until it is
						// visible again or there is time to try a new route.
						if brain.stalled(b, dt) {
							brain.blockedCell, brain.retryCell = brain.focus, a.field.elapsed+5
						}
					} else {
						brain.closeIdle = 0
					}
				}
				if escape := b.avoidAirCollision(); escape != (rl.Vector3{}) {
					direction, speed = escape, b.classSpeed(runSpeed)
				}
				if !jump && !b.jumping {
					speed *= a.leaderPace(i, target, dist)
				}
				pad.walk = rl.Vector3RotateByAxisAngle(direction, up, -float32(b.yaw))
			}
			ready := !advance && inRange && !target.friendly && brain.wait == 0 && brain.block == 0 && brain.hold == 0 && !d.inStandingHit()
			if difficulty == veteranBot && !ranged && target.immortal && target.foe().character {
				ready = false
			}
			if b.jumping {
				// Exploit an existing jump. Do not change a route or start a
				// charged technique in midair to manufacture a shot.
				stars := b.shurikenEquipped() && d.shurikenUsed < shurikenCapacity
				ready = ready && difficulty == veteranBot && !transformed && d.playerWait <= 0 &&
					(stars || !ranged && b.verticalSpeed < 0 && abs32(target.pos.Y-b.pos.Y) < 1)
			}
			if mage && ranged {
				c := &b.level.cast
				// Starting a charge while the previous flames still travel
				// wastes the press, and leaves the caster idle for two seconds.
				ready = ready && c.flying == noSpell && c.flash == 0 && c.flames[0].flash == 0 && c.flames[1].flash == 0 && (c.fireWait <= 0 || c.bombWait <= 0)
			}
			if ready && (d.playerWait <= 0 || !ranged && isCombo(d.playerAttack) && d.playerWait < .32) {
				brain.turn++
				choice := (brain.turn + i*3) % 9
				brain.secondary, brain.chord = false, false
				brain.hold, brain.wait = .06, .29
				if b.jumping {
					brain.wait = .52
				} else if transformed {
					a.chooseChaosAttack(i, target, dist)
				} else if ranged {
					brain.attempts++
					switch b.actor.class.id {
					case "battlebow":
						brain.hold, brain.wait = bowDrawTime+.06, 1.15
						if difficulty == veteranBot && dist < 11 && target.foe().character {
							brain.hold = .38 + dist*.014
						}
					case "ninja":
						p.ninjaVolley(dist, difficulty)
					case "mage":
						// An early release splits into two harmless flames. Use a
						// bomb during the cooldown instead of pressing fire again.
						brain.secondary = b.level.cast.fireWait <= 0
						brain.hold, brain.wait = fireBallCharge+.06, fireBallCharge+.25
					default:
						brain.wait = .52
					}
				} else if p.linkFinisher(target, difficulty) {
					brain.secondary = true
				} else if difficulty == veteranBot && d.playerWait == 0 && brain.technique == 0 && !brain.coveringMage &&
					(p.enemiesInReach() > 1 || b.actor.class.id == "battlebow" && target.foe().character && target.facingPoint(b.pos) && !target.guardsFrom(b.pos)) {
					brain.block, brain.hold, brain.wait, brain.technique = .08, .06, .8, 5
				} else if difficulty == veteranBot && d.playerWait == 0 && brain.technique == 0 && target.foe().character &&
					target.canBeGripped() && (brain.coveringMage || mage && dist < .8 || !target.facingPoint(b.pos) || target.guardsFrom(b.pos)) && b.gripBox().touches(target.bodyBoxes()) {
					// Both attack buttons request a normal grab. The hit can
					// still be interrupted before its animation marker.
					brain.chord, brain.hold, brain.wait = true, .08, .75
					brain.delayTechnique(5)
				} else if choice == 4 && d.playerWait == 0 && target.foe().character {
					brain.block, brain.hold, brain.wait = .4, 0, .47
				} else if !mage && (choice == 7 || target.guardsFrom(b.pos)) && d.playerWait == 0 {
					brain.startCharge(b)
				}
				if difficulty == trainingBot {
					brain.wait += .63
				} else if difficulty == veteranBot {
					brain.wait = max(brain.hold+.06, brain.wait*.82)
				}
			}
		}
	} else {
		brain.focus, brain.advance, brain.track = 0, 0, botTrack{}
	}
	pad.guardHeld = brain.block > 0
	primary, secondary := brain.hold > 0 && (!brain.secondary || brain.chord), brain.hold > 0 && (brain.secondary || brain.chord)
	brain.buttons(&pad, primary, secondary)
	return pad, speed, jump
}

func (a *arenaBattle) botStep(i int, dt float32) {
	p := &a.players[i]
	b := p.body
	d, m := &b.level.duel, b.level.waves
	if i != 0 { // waveRun.update already advanced the host's effects.
		b.stepCombatFX(dt)
	}
	before := b.pos
	pad, speed, jump := a.botInput(i, dt)
	b.guarding = pad.guardHeld && !b.jumping && d.playerWait <= 0 && !b.actor.changingWeapon()
	speed = b.sightTravelSpeed(pad.walk, dt, speed)
	state := b.movePlayer(pad.walk, dt, speed, jump)
	if state == striding && floorDistance(b.pos, before) < .0001 {
		state = standing
	}
	primary, secondary := b.readCombat(dt, pad, false)
	m.resolveCombat(b, dt, &state, primary, secondary)
	state = b.combatPose(state)
	if d.recovering() {
		state = d.playerAttack
	}
	rate := float32(1)
	if meleeTimed(state) {
		rate = b.actor.class.meleeRate()
	}
	actor := b.activeActor()
	b.updatePlayerPose(actor, state, rl.Vector3Subtract(b.pos, before), dt, rate)
	b.sampleSwingTrail(actor, state, dt)
}

func (a *arenaBattle) drawPlayer(seat int, lights *sceneLights, camera rl.Camera3D, reliefRange float32, sight actorSight) {
	viewer := 0
	if sight.subject != nil {
		viewer = sight.subject.level.waves.seat
	}
	tint := a.ringColor(seat, viewer)
	a.players[seat].body.drawPartner(a.players[0].body, lights, camera, reliefRange, tint, sight)
}

func (a *arenaBattle) ringColor(seat, viewer int) rl.Color {
	if a.carrier == seat {
		return gold
	}
	if a.series.cpu {
		if a.mode == soloBattle {
			return ink
		}
		viewer = 0 // the two colours stay fixed when the spectator switches teams
	}
	if a.players[seat].team == a.players[viewer].team {
		return rl.SkyBlue
	}
	return rl.NewColor(242, 103, 71, 255)
}

func (b *scene) partnerRing(tint rl.Color) {
	if !b.jumping {
		rl.DrawCircle3D(rl.Vector3Add(b.playerDrawPos(), rl.Vector3{Y: .04}), .46, rl.Vector3{X: 1}, 90, tint)
	}
}

func (b *scene) drawPartner(host *scene, lights *sceneLights, camera rl.Camera3D, reliefRange float32, tint rl.Color, sight actorSight) {
	actor := b.activeActor()
	pos := b.playerDrawPos()
	if b.level.duel.playerHP == 0 && actor.motion.time >= actor.motion.play.LastFrameTime() {
		return
	}
	if reliefRange > 0 {
		lights.fitReliefWithin(camera.Position, pos, reliefRange)
	}
	b.lights = lights
	power := b.weaponFirePower()
	if b == sight.subject && b.jumping && b.shoulderCamera() {
		b.drawJumpFootprint()
	}
	if b == sight.subject || sight.volume.fighter(pos, actor) {
		b.drawFighter(host, actor, pos, b.poseFacing(), camera, sight.heroFade(b), power, b.chaosAuraFor(actor))
	}
	b.drawCombatFX(camera, power)
	b.drawSpell(camera)
	if b.level.duel.playerHP > 0 && b != sight.subject {
		b.partnerRing(tint)
	}
}

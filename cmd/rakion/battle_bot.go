package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type battleBrain struct {
	runner                                routeRunner
	change, wait, hold, block             float32
	secondary, lastPrimary, lastSecondary bool
	chord                                 bool
	turn                                  int
	attempts, lastDamage                  int
	approach, defend, technique           float32
	closeAt                               rl.Vector3
	closeIdle                             float32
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
	for i := range m.enemies {
		c := &m.enemies[i]
		if c.friendly || c.enemyHP <= 0 || a.mode == golemBattle && (i == a.masters[0] || i == a.masters[1]) {
			continue
		}
		other := i + 1
		if other == seat {
			other = 0
		}
		if a.isLeader(other) || a.carrier >= 0 && other == a.carrier {
			primary = c
		}
		d := rl.Vector3Distance(b.pos, c.pos)
		if !c.canTarget(b.level, b.pos) {
			d += 12
		}
		if c.immortal {
			d += 4
		}
		if d < rangeBest {
			rangeBest, near = d, c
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
	if gear == "Bow" && b.level.duel.bowHeld >= bowDrawTime*.65 {
		from = b.newBallisticFlight("Bow").pos
	}
	delta := rl.Vector3Subtract(target, from)
	distance := math.Hypot(float64(delta.X), float64(delta.Z))
	b.yaw = math.Atan2(float64(-delta.X), float64(-delta.Z))
	rise := float64(delta.Y)
	switch gear {
	case "Bow":
		seconds := distance / 75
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
	target := a.botGoal(i)
	speed := b.classSpeed(runSpeed)
	var pad padMotion
	var jump bool
	if b.level.inLava(b.pos) && !d.techniqueLocked() {
		if bank := a.route.nearest(b.pos); bank != nil {
			dir := rl.Vector3Subtract(bank.pos, b.pos)
			dir.Y = 0
			pad.walk = rl.Vector3RotateByAxisAngle(rl.Vector3Normalize(dir), up, -float32(b.yaw))
			brain.runner = routeRunner{}
			brain.hold = 0
			brain.buttons(&pad, false, false)
			d.cancelDraw()
			return pad, speed, !b.jumping
		}
	}
	if target != nil {
		dist := floorDistance(b.pos, target.pos)
		visible := target.canSeeWithin(b.level, b.pos, 30) && abs32(target.pos.Y-b.pos.Y) < max(1.65, dist*.65)
		a.tryBotChaos(i, target, dist, visible)
		transformed := b.activeActor() != b.actor
		fireRange := float32(0)
		switch b.actor.class.id {
		case "battlebow":
			fireRange = 26
		case "mage":
			fireRange = 13
		case "blacksmith":
			fireRange = 11
		case "swordman":
			fireRange = 12
		case "ninja":
			fireRange = 14
		}
		if brain.attempts >= 4 && brain.hold <= 0 {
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
		if difficulty == veteranBot && visible && !target.friendly && brain.hold == 0 && !b.jumping {
			// Answer a knockdown through the same recovery buttons as the player.
			if d.playerAttack == fallFront || d.playerAttack == fallBack {
				counter := dist < 2.4 && d.wakeChoice != riseAttack && !brain.lastPrimary && !brain.lastSecondary
				right := b.actor.class.id == "swordman" && b.actor.weaponSlot == 0
				brain.buttons(&pad, counter && !right, counter && right)
				if dist >= 2.4 {
					pad.walk.X = 1
				}
				return pad, 0, false
			}
			if !ranged && dist < 2.3 && d.playerWait <= 0 && brain.defend <= 0 && strings.Contains(target.clip, "Swing_") && target.facingPoint(b.pos) {
				brain.defend, brain.block = 1.8, .32
			}
		}
		if difficulty != trainingBot && !target.friendly && target.foe().character && visible && dist > 3 && dist < 15 &&
			brain.defend == 0 && brain.hold == 0 && !b.jumping && d.hurtLeft > 0 {
			brain.defend = 3.4
			if !ranged || b.actor.class.id == "blacksmith" || b.actor.class.id == "swordman" {
				brain.approach, brain.block = 3, .8
				brain.change = 0
			} else if d.playerWait == 0 {
				brain.block, brain.wait = .56, .63
			}
		}
		wantRange := !target.friendly && brain.approach == 0 && visible && dist <= fireRange && (dist > 5.5 || ranged && dist > 2.65)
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
		if !d.techniqueLocked() && !b.actor.changingWeapon() {
			p.aimAt(target)
			if !inRange && brain.hold == 0 && !d.bowDrawn {
				direction := rl.Vector3Subtract(target.pos, b.pos)
				direction.Y = 0
				if visible && dist < 3 && abs32(b.pos.Y-target.pos.Y) < .7 {
					direction = rl.Vector3Normalize(direction)
					speed = min(speed, max(0, dist-meleeDistance+.05)/dt)
					// The low dividers in Gravity are below the line of
					// sight. An enemy across one looks close enough to
					// approach directly, even when the feet cannot pass.
					if b.jumping || floorDistance(b.pos, brain.closeAt) > .18 {
						brain.closeIdle, brain.closeAt = 0, b.pos
					} else if brain.block == 0 {
						brain.closeIdle += dt
						if brain.closeIdle > .36 {
							jump, brain.closeIdle = true, 0
						}
					}
				} else {
					brain.closeIdle = 0
					direction, speed, jump = brain.runner.steer(a.route, b, target.pos, dt, speed)
				}
				pad.walk = rl.Vector3RotateByAxisAngle(direction, up, -float32(b.yaw))
			}
			if inRange && !target.friendly && !b.jumping && brain.wait == 0 && brain.block == 0 && brain.hold == 0 && !d.inStandingHit() && (d.playerWait <= 0 || !ranged && isCombo(d.playerAttack) && d.playerWait < .32) {
				brain.turn++
				choice := (brain.turn + i*3) % 9
				brain.secondary, brain.chord = false, false
				brain.hold, brain.wait = .06, .29
				if transformed {
					a.chooseChaosAttack(i, target, dist)
				} else if ranged {
					brain.attempts++
					switch b.actor.class.id {
					case "battlebow":
						brain.hold, brain.wait = bowDrawTime+.06, 1.15
					case "mage":
						// An early release splits into two harmless flames. Use a
						// bomb during the cooldown instead of pressing fire again.
						brain.secondary = b.level.cast.fireWait <= 0
						brain.hold, brain.wait = fireBallCharge+.06, fireBallCharge+.25
					default:
						brain.wait = .52
					}
				} else if difficulty == veteranBot && d.playerWait == 0 && brain.technique == 0 && p.enemiesInReach() > 1 {
					// Guard + attack spends the protected swing on a crowd.
					brain.block, brain.hold, brain.wait, brain.technique = .08, .06, .8, 5
				} else if difficulty == veteranBot && d.playerWait == 0 && brain.technique == 0 && target.foe().character &&
					target.canBeGripped() && (!target.facingPoint(b.pos) || target.guardsFrom(b.pos)) && b.gripBox().touches(target.bodyBoxes()) {
					// Both attack buttons request a normal grab. The hit can
					// still be interrupted before its animation marker.
					brain.chord, brain.hold, brain.wait, brain.technique = true, .08, .75, 5
				} else if choice == 4 && d.playerWait == 0 && target.foe().character {
					brain.block, brain.hold, brain.wait = .4, 0, .47
				} else if (choice == 7 || target.guardsFrom(b.pos)) && d.playerWait == 0 {
					brain.secondary = true
					brain.hold, brain.wait = .85, 1.2
				}
				if difficulty == trainingBot {
					brain.wait += .63
				} else if difficulty == veteranBot {
					brain.wait = max(brain.hold+.06, brain.wait*.82)
				}
			}
		}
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
	b.stepCombatFX(dt)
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

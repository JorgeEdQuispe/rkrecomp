package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const assistSeconds = 6

// Escorts keep a small pocket around the fighter they are following.
// Never push a teammate or step off a platform to make room for them.
func (b *scene) escortSpace(ally *stageCreature) rl.Vector3 {
	away := rl.Vector3Subtract(b.pos, ally.pos)
	away.Y = 0
	if rl.Vector3LengthSqr(away) >= 1.35*1.35 {
		return rl.Vector3{}
	}
	if away == (rl.Vector3{}) {
		away.X = 1
	}
	away = rl.Vector3Normalize(away)
	side := rl.Vector3{X: -away.Z, Z: away.X}
	for _, dir := range [...]rl.Vector3{away, rl.Vector3Normalize(rl.Vector3Add(away, side)),
		rl.Vector3Normalize(rl.Vector3Subtract(away, side)), side, rl.Vector3Negate(side)} {
		if b.botLane(dir, .55) {
			return rl.Vector3RotateByAxisAngle(dir, up, -float32(b.yaw))
		}
	}
	return rl.Vector3{}
}

// During a draw the normal sight controller keeps the weapon aimed and
// limits the walk speed. Back away from a rush or sidestep a facing foe.
// Stop before release so the last aim sample uses the firing position.
func (p *battlePlayer) aimWalk(target *stageCreature, dist float32, skill int) rl.Vector3 {
	b := p.body
	if skill == trainingBot || p.brain.hold <= .09 || b.jumping ||
		(!b.level.duel.bowDrawn && b.level.cast.charging == noSpell) ||
		!target.foe().character || target.friendly {
		return rl.Vector3{}
	}
	side := float32(1)
	if (p.brain.turn+b.level.waves.seat)%2 == 1 {
		side = -1
	}
	back := float32(0)
	if dist < 6 {
		back = 1
		side *= .45
	} else if skill != veteranBot || !target.facingPoint(b.pos) {
		return rl.Vector3{}
	}
	for range 2 {
		local := rl.Vector3Normalize(rl.Vector3{X: side, Z: back})
		dir := rl.Vector3RotateByAxisAngle(local, up, float32(b.yaw))
		if b.botLane(dir, .55) {
			return local
		}
		side = -side
	}
	return rl.Vector3{}
}

// Open a gap during the recovery of a bow shot. The usual sight
// controller blends out of the slow draw, and limits the first steps.
func (b *scene) bowRetreat() rl.Vector3 {
	for _, side := range [...]float32{0, .65, -.65} {
		local := rl.Vector3Normalize(rl.Vector3{X: side, Z: 1})
		if b.botLane(rl.Vector3RotateByAxisAngle(local, up, float32(b.yaw)), .85) {
			return local
		}
	}
	return rl.Vector3{}
}

func (p *battlePlayer) linkFinisher(target *stageCreature, skill int) bool {
	b := p.body
	d := &b.level.duel
	if skill == trainingBot || d.comboLeft <= 0 || d.comboQueued || d.playerWait < .1 ||
		!b.basicMeleeReady() || b.actor.class.rightFinisher(d.playerAttack) == standing {
		return false
	}
	// Save some chains for the longer follow-up instead of cutting every
	// combo short. The normal input handler validates the class and clip.
	return target.guardsFrom(b.pos) || target.enemyHP < 50 ||
		skill == veteranBot && (p.brain.turn%3 == 0 || d.playerAttack == comboThree)
}

// When two casters are exposed to the same attackers, keep a wand ready
// to intercept with ice or a grab. An ally already engaging the opponent
// gives the casters time to charge, as in an ordinary mixed formation.
func (a *arenaBattle) coverCaster(seat int, target *stageCreature) bool {
	p := &a.players[seat]
	nearby := false
	for i := range a.players {
		ally := &a.players[i]
		b := ally.body
		if i == seat || ally.team != p.team || b.level.duel.playerHP <= 0 || b.actor != b.activeActor() {
			continue
		}
		if b.actor.class.id == "mage" {
			if a.avatar(i).canSeeWithin(p.body.level, p.body.pos, 11) {
				nearby = true
			}
		} else if target.canSeeWithin(p.body.level, b.pos, 5) {
			return false
		}
	}
	return nearby
}

// This timer only controls when the bot will try another input. Animation,
// hit recovery and all actual cooldowns still belong to combat.
func (r *battleBrain) delayTechnique(seconds float32) {
	if r.coveringMage {
		seconds = 1.6
	}
	r.technique = seconds
}

// A full fireball takes two seconds. A quick volley can interrupt every
// attempt in an exposed duel. Cast into an ally's fight or an opponent's
// unguarded side, otherwise close with the wand and ice.
func (a *arenaBattle) canPrepareSpell(seat int, foe *stageCreature, dist float32, visible bool) bool {
	p := &a.players[seat]
	b := p.body
	equipped := b.actor.weaponSlot == 1
	if p.brain.coveringMage || dist < 4.5 || !equipped && dist < 8 {
		return false
	}
	if !foe.foe().character || foe.class == "mage" {
		return true
	}
	// An escort far down the lane may be gone by the time we arrive.
	// Up close there is no time to change weapons and charge a spell.
	// Once equipped, keep the staff through small range fluctuations.
	if !equipped && (dist < 12 || dist > 28) {
		return false
	}
	if visible && !foe.facingPoint(b.pos) && equipped {
		return true
	}
	for i := range a.players {
		p := &a.players[i]
		if i == seat || p.team != a.players[seat].team || p.body.level.duel.playerHP <= 0 {
			continue
		}
		if foe.canSeeWithin(b.level, p.body.pos, 6) {
			return true
		}
	}
	return false
}

// Watch the archer we are pursuing. When covering a second mage,
// watch the other shooters on that side of the fight as well. A guard
// facing the current target cannot stop a shot from behind.
func (p *battlePlayer) guardVolley(target *stageCreature) bool {
	if !p.brain.coveringMage && target.class != "battlebow" {
		return false
	}
	b := p.body
	front := rl.Vector3Normalize(rl.Vector3Subtract(target.pos, b.pos))
	m := b.level.waves
	for i := range m.enemies {
		c := &m.enemies[i]
		if c != target && !p.brain.coveringMage {
			continue
		}
		if c.friendly || c.enemyHP <= 0 || c.immortal || !c.foe().character {
			continue
		}
		if c.class == "battlebow" {
			if p.guardArrow(c, front) {
				return true
			}
			continue
		}
		stars := c.class == "ninja"
		if !stars && c.class != "swordman" {
			continue
		}
		ready := stars && c.clip == "ChangeTo_Weapon02" && c.time >= .25 ||
			c.clip == "Range_Draw" && c.time >= .14 || c.clip == "Range_Draw_R" && c.time >= .11 ||
			c.clip == "Range_Shoot" && c.time >= .08
		if !ready || !c.facingPoint(b.pos) || !c.canSeeWithin(b.level, b.pos, 16) {
			continue
		}
		if c != target {
			line := rl.Vector3Normalize(rl.Vector3Subtract(c.pos, b.pos))
			if rl.Vector3DotProduct(line, front) < .25 ||
				rl.Vector3DotProduct(line, cameraDirection(float64(c.facing)*rl.Deg2rad, 0)) < .9 {
				continue
			}
		}
		// A shuriken fan can be followed by four throws. A dagger
		// needs only a short guard. Leave time to advance after both.
		if stars {
			p.brain.block, p.brain.defend = 2.22, 2.82
		} else {
			p.brain.block, p.brain.defend = .32, .92
		}
		return true
	}
	return false
}

// A bow's draw pose follows the string tension, not elapsed clip time.
// Only commit to a late draw pointed within about 15 degrees of us.
// The guard covers the remaining draw, release and estimated flight.
func (p *battlePlayer) guardArrow(c *stageCreature, front rl.Vector3) bool {
	if c.motion == nil || c.motion.stance != "Bow" {
		return false
	}
	switch c.clip {
	case "Range_Draw":
		// At close range an archer can release a partial draw.
		// When screening several attackers, wait for a committed shot
		// so an early draw cannot hold the pair in place.
		threshold := float32(.8)
		if !p.brain.coveringMage && floorDistance(c.pos, p.body.pos) < 11 {
			threshold = .62
		}
		if c.motion.bowTension < threshold {
			return false
		}
	case "Range_Standby":
	case "Range_Shoot":
		if c.time >= .09 {
			return false
		}
	default:
		return false
	}
	b := p.body
	to := rl.Vector3Subtract(c.pos, b.pos)
	to.Y = 0
	d := rl.Vector3Length(to)
	if d < 3 || d > 30 {
		return false
	}
	line := rl.Vector3Normalize(to)
	if rl.Vector3DotProduct(line, front) < .25 ||
		rl.Vector3DotProduct(line, cameraDirection(float64(c.facing)*rl.Deg2rad, 0)) < .967 ||
		!c.canSeeWithin(b.level, b.pos, 30) {
		return false
	}
	wait := .1 + d/70
	if c.clip == "Range_Draw" {
		wait += (1 - c.motion.bowTension) * bowDrawTime
	}
	if c.clip != "Range_Shoot" {
		wait += .08
	}
	p.brain.block, p.brain.defend = wait, wait+.35
	return true
}

// Respond to a visible attack, including its windup. Do not drop guard
// at a fixed time in the middle of a rising sweep: the last contact frame
// depends on the attacker's rig and melee rate.
func (p *battlePlayer) guardThreat(target *stageCreature, dist float32) {
	r := &p.brain
	if dist > 3 && r.defend <= 0 && r.block <= 0 && p.body.actor.class.id == "mage" && p.guardVolley(target) {
		return
	}
	if !target.facingPoint(p.body.pos) {
		return
	}
	if r.coveringMage && target.class != "battlebow" && dist > 5 && dist < 14 && r.defend <= 0 && target.time > .21 &&
		(target.clip == "Range_Draw" || target.clip == "Range_Standby" || target.clip == "Range_Shoot") {
		r.defend, r.block = 1.2, .48
		return
	}
	if dist > 3 && dist < 15 && r.defend <= 0 && target.class == "ninja" && target.time >= .12 &&
		(target.clip == "ChangeTo_Weapon02" || target.clip == "Range_Draw_R" || target.clip == "Range_Shoot") {
		// Advance during the weapon change when shielding a second
		// caster. Guarding immediately leaves the end of the volley open.
		if r.coveringMage && target.clip == "ChangeTo_Weapon02" && target.time < .39 {
			return
		}
		// A quick shuriken fan can be followed by several more. Stay
		// behind the guard for the volley, then close on foot.
		r.defend, r.block, r.approach = 3, 1.78, 2.3
		return
	}
	rising := strings.HasSuffix(target.clip, "Swing_Rising")
	if dist >= 2.3 || r.defend > 0 && !(r.block > 0 && rising) {
		return
	}
	switch {
	case rising:
		r.defend, r.block = 1.35, .1
	case target.clip == "Stab" || target.clip == "Stab_R":
		r.defend, r.block = 1.8, .5
	case strings.Contains(target.clip, "Swing_") && !chargedSwing(target):
		r.defend, r.block = 1.8, .32
	}
}

// Answer a second knockdown with a lateral recovery instead of repeatedly
// attacking into a block and being grabbed. Use the fighter's actual clip
// travel to reject a roll into another body, over a ledge or into lava.
func (p *battlePlayer) recoverButtons(pad *padMotion, dist, elapsed float32) {
	b, r := p.body, &p.brain
	d := &b.level.duel
	counter := dist < 2.4 && elapsed >= r.nextCounter && d.wakeChoice != riseAttack && !r.lastPrimary && !r.lastSecondary
	right := b.actor.class.id == "swordman" && b.actor.weaponSlot == 0
	r.buttons(pad, counter && !right, counter && right)
	if counter {
		r.nextCounter = elapsed + 8
		return
	}
	m := b.actor.motion
	if d.wakeChoice == riseAttack || d.playerWait >= .15 || m == nil || m.play == nil {
		return
	}
	clip := m.recoveryClip(riseRight)
	distance := m.play.ClipTravel(clip, 0, m.play.ClipTime(clip))
	if distance <= 0 {
		return
	}
	order := [2]movementState{riseRight, riseLeft}
	if (r.turn+b.level.waves.seat)%2 == 1 {
		order[0], order[1] = order[1], order[0]
	}
	for _, move := range order {
		dir := rl.Vector3Negate(cameraDirection(float64(move.rollFacing(b.facing))*rl.Deg2rad, 0))
		if b.botLane(dir, distance+.25) {
			pad.walk.X = 1
			if move == riseLeft {
				pad.walk.X = -1
			}
			return
		}
	}
}

func chargedSwing(target *stageCreature) bool {
	return target.clip == "Swing_Invincible" || target.clip == "Swing_Shoot"
}

// Leave the line of a visible unblockable attack, or make space before
// a rush reaches the bow. A dodge uses the player's full roll and recovery.
func (p *battlePlayer) evadeRush(target *stageCreature, dist float32) bool {
	b, r := p.body, &p.brain
	d := &b.level.duel
	if dist >= 4.5 || !target.foe().character || target.friendly || !target.facingPoint(b.pos) ||
		b.actor.motion == nil || b.actor.motion.play == nil || b.actor.gear() == nil || b.jumping ||
		b.actor.changingWeapon() || b.guarding || r.hold > 0 ||
		d.playerWait > 0 || d.bowDrawn || r.block > 0 {
		return false
	}
	bow := b.actor.class.id == "battlebow" && b.actor.weaponSlot == 1 && dist >= 1.65 && r.approach == 0
	// Allow a short reaction time. Never read the other fighter's input.
	danger := chargedSwing(target) && target.time >= .1 && target.time < .75
	if !bow && !danger || r.defend > 0 && (!danger || r.defend > 1.8) {
		return false
	}
	p.aimAt(target)
	duration := b.actor.rollDuration("RollBack")
	if duration <= 0 || !b.botLane(cameraDirection(b.yaw, 0), rollSpeed*duration+.2) {
		return false
	}
	b.startRoll(true)
	if !d.rolling() {
		return false
	}
	r.advance, r.defend = 0, 4.5
	return true
}

func (b *scene) rainRetreat(yaw float64) bool {
	if b.actor.motion == nil || b.actor.motion.play == nil {
		return false
	}
	clip := strikeClip(fallingStars)
	anim := b.actor.motion.play
	distance := -anim.ClipTravel(clip, 0, anim.ClipTime(clip))
	return distance > 0 && b.botLane(cameraDirection(yaw, 0), distance+.25)
}

func (p *battlePlayer) ninjaVolley(dist float32, skill int) {
	b, r := p.body, &p.brain
	r.wait = .52
	// The rain angles down in a square and its animation steps back.
	// Use the straight fan at long range or beside an exposed edge.
	if skill != trainingBot && dist > 2.5 && dist < 6 && r.technique <= 0 &&
		b.rainRetreat(b.yaw) {
		r.secondary = true
		r.hold, r.wait, r.technique = rainCharge+.06, rainCharge+.35, 4
	} else if b.level.duel.shurikenUsed >= shurikenCapacity {
		r.hold = 0
		r.approach, r.change = 2.2, 0
	}
}

// The nearest available bot works on the gold golem while its teammates
// intercept. A rival in melee range can still force self-defence. A human
// approaching the golem keeps priority, including a local guest.
func (a *arenaBattle) contestGold(seat int, gold *stageCreature, threat float32) bool {
	p := &a.players[seat]
	if threat <= 2.25 || a.lineup[seat].difficulty == trainingBot || !gold.canSeeWithin(p.body.level, p.body.pos, 10) {
		return false
	}
	distance := rl.Vector3DistanceSqr(p.body.pos, gold.pos)
	backup := false
	for i := range a.players {
		q := &a.players[i]
		if i == seat || q.team != p.team || q.body.level.duel.playerHP <= 0 {
			continue
		}
		d := rl.Vector3DistanceSqr(q.body.pos, gold.pos)
		if d > 14*14 || !gold.canSeeWithin(p.body.level, q.body.pos, 14) {
			continue
		}
		if d < distance || d == distance && i < seat {
			return false
		}
		backup = true
	}
	return backup
}

// On a shared approach let an ally pass the leader. Test progress
// toward this opponent, so a teammate on a different route cannot hold
// the leader back indefinitely. Always take jumps at normal speed.
func (a *arenaBattle) leaderPace(seat int, target *stageCreature, dist float32) float32 {
	if !a.isLeader(seat) || a.lineup[seat].difficulty == trainingBot || target.friendly || dist < 5 {
		return 1
	}
	p := &a.players[seat]
	b := p.body
	norm := rl.Vector3Subtract(target.pos, b.pos)
	norm.Y = 0
	norm = rl.Vector3Normalize(norm)
	pace := float32(1)
	for i := range a.players {
		q := &a.players[i]
		if i == seat || q.team != p.team || q.body.level.duel.playerHP <= 0 {
			continue
		}
		delta := rl.Vector3Subtract(q.body.pos, b.pos)
		if abs32(delta.Y) > 2.5 || rl.Vector3LengthSqr(delta) > 11*11 {
			continue
		}
		lead := rl.Vector3DotProduct(delta, norm)
		if lead >= 4 {
			return 1
		}
		if lead > -6 {
			pace = .57
		}
	}
	return pace
}

// Keep physical distance separate from target priority. An ally calling
// for support should not turn a distant threat into a melee contact.
func (a *arenaBattle) botPriority(seat, index, other int, c *stageCreature) (float32, float32) {
	p := &a.players[seat]
	b := p.body
	dist := rl.Vector3Distance(b.pos, c.pos)
	skill := a.lineup[seat].difficulty
	reach := float32(26)
	if skill == trainingBot {
		reach = 8
	}
	if !c.canSeeWithin(b.level, b.pos, reach) {
		return dist + 12, dist + 12
	}
	if c.immortal {
		return dist + 4, dist + 5
	}
	if skill == trainingBot || dist > 17 {
		return dist, dist
	}
	score := dist
	if p.brain.focus == index+1 {
		score -= .65
		if p.brain.hold > 0 {
			score -= 1.2 // finish aiming unless a closer threat breaks through
		}
	}
	if dist < 1.65 {
		score -= 3
	}
	if other >= len(a.players) || !c.foe().character {
		return dist, score
	}
	if a.isLeader(other) || a.carrier == other {
		score -= 2.5
	}
	if c.enemyHP <= 50 {
		score -= 1.25
	}
	if a.mode == soloBattle {
		return dist, score
	}
	if a.mode == leaderBattle && !a.isLeader(seat) {
		leader := a.players[a.leader(p.team)].body
		if rl.Vector3DistanceSqr(b.pos, leader.pos) <= 12*12 && c.canSeeWithin(b.level, leader.pos, 4.5) {
			score -= 3
		}
	}
	// Prioritize an enemy who has just hurt a nearby teammate. Give
	// extra weight to the leader, the sword bearer or a wounded ally.
	help := float32(0)
	for j := range a.players {
		q := &a.players[j]
		if p.team != q.team || q.assistUntil[other] <= a.field.elapsed+assistSeconds-3 ||
			q.body.level.duel.playerHP <= 0 || rl.Vector3DistanceSqr(b.pos, q.body.pos) > 12*12 {
			continue
		}
		urgency := float32(1.25)
		if a.isLeader(j) || a.carrier == j || q.body.level.duel.playerHP*2 <= q.body.actor.class.maxHealth() {
			urgency = 3
		}
		help = max(help, urgency)
	}
	return dist, score - help
}

// Estimate velocity only from consecutive visible samples. A warp, an
// occlusion or a new target invalidates the previous aim.
type botTrack struct {
	last, velocity rl.Vector3
	seen, climbing bool
}

func (p *battlePlayer) observe(c *stageCreature, visible bool, dt float32) {
	w := p.body.level.waves
	slot := 0
	for i := range w.enemies {
		if c == &w.enemies[i] {
			slot = i + 1
			break
		}
	}
	t := &p.brain.track
	// Route planning follows the elevation of the current goal. Only
	// consecutive visible samples may contribute to projectile aim.
	t.climbing = slot > 0 && p.brain.focus == slot && dt > 0 && c.pos.Y > t.last.Y+dt && c.pos.Y < t.last.Y+12*dt
	if t.seen && visible && p.brain.focus == slot && dt > 0 {
		delta := rl.Vector3Subtract(c.pos, t.last)
		delta.Y = 0
		if rl.Vector3LengthSqr(delta) <= 14*14*dt*dt {
			t.velocity = rl.Vector3Lerp(t.velocity, rl.Vector3Scale(delta, 1/dt), min(1, dt*12))
		} else {
			t.velocity = rl.Vector3{}
		}
	} else {
		t.velocity = rl.Vector3{}
		p.brain.advance = 0
	}
	p.brain.focus, t.seen, t.last = slot, visible, c.pos
}

func (p *battlePlayer) shotLead(gear string, from, target rl.Vector3) rl.Vector3 {
	b, t := p.body, p.brain.track
	skill := b.level.waves.battle.lineup[b.level.waves.seat].difficulty
	if !t.seen || skill == trainingBot || rl.Vector3LengthSqr(t.velocity) < .2 {
		return target
	}
	var lead float32
	distance := floorDistance(from, target)
	switch gear {
	case "Axe":
		lead = distance / 18
	case "Bow":
		lead = float32(p.arrowTime(float64(distance)))
	case "Mace":
		lead = distance / fireBallSpeed
		if b.level.cast.charging == magicBomb {
			lead = distance / bombVelocity(rl.Vector3{X: 1}, fireBallCharge).X
		}
	default:
		return target
	}
	lead = min(.48, lead)
	if skill != veteranBot {
		lead *= .72
	}
	ahead := rl.Vector3Add(target, rl.Vector3Scale(t.velocity, lead))
	if routeBlocked(b.level, target, ahead) || routeBlocked(b.level, from, ahead) {
		return target
	}
	return ahead
}

// Estimate the release speed of a partial draw. Arrows lose speed in
// flight, so even at full draw the travel time exceeds distance / speed.
func (p *battlePlayer) arrowTime(distance float64) float64 {
	draw := float32(1)
	if d := &p.body.level.duel; d.bowDrawn {
		draw = min(1, (d.bowHeld+p.brain.hold)/bowDrawTime)
	}
	return -math.Log1p(-min(.95, .30*distance/float64(arrowSpeed(draw)))) / .30
}

// Use the normal two forward presses. The release between the presses
// matters even if the fighter was already running toward the opponent.
func (p *battlePlayer) advanceButtons(pad *padMotion, target *stageCreature, dist float32, skill int, dt float32) bool {
	b, r := p.body, &p.brain
	if skill == trainingBot || r.hold > 0 || r.block > 0 || r.wait > 0 || r.technique > 0 ||
		!b.basicMeleeReady() || b.actor.motion.play == nil || b.level.duel.playerWait > 0 || r.lastPrimary || r.lastSecondary {
		r.advance = 0
		return false
	}
	anim := b.actor.motion.play
	reach, move := float32(0), thrust
	if b.actor.class.id == "mage" {
		reach, move = 4.3, projection
		// Start planting ice before a runner reaches the line. A target
		// standing still or moving sideways must already be in reach.
		if skill == veteranBot && dist > reach && dist < 8 && r.track.seen {
			closing := rl.Vector3DotProduct(r.track.velocity, cameraDirection(b.yaw, 0))
			reach += max(0, min(3.3, closing*.53))
		}
	} else if skill == veteranBot {
		reach = 2.8
		if target.foe().character && !target.guardsFrom(b.pos) && r.turn%2 == 1 &&
			anim.ClipTime(strikeClip(thrustRight)) > 0 {
			move = thrustRight
		}
	}
	if reach == 0 || dist > reach || r.advance == 0 && dist <= 1.35 ||
		anim.ClipTime(strikeClip(move)) <= 0 {
		r.advance = 0
		return false
	}
	if move != projection && (r.advance == 0 || r.advance == 3) {
		clip := strikeClip(move)
		travel := anim.ClipTravel(clip, 0, anim.ClipTime(clip))
		if !b.botGround(rl.Vector3Negate(cameraDirection(b.yaw, 0)), travel+.25) {
			r.advance = 0
			return false
		}
	}
	if r.advance == 0 && b.padForwardHeld {
		r.advance = 1
	} else if r.advance < 2 {
		r.advance = 2
		pad.walk.Z = -1
	} else if r.advance == 2 {
		r.advance = 3
	} else {
		pad.walk.Z = -1
		r.advance, r.wait = 0, .55
		r.delayTechnique(3.5)
		r.hold = max(.06, dt)
		r.secondary, r.chord = move == thrustRight, false
		r.turn++
	}
	return true
}

// Meet a rising fighter at the rim of the low-gravity shaft. Dropping
// onto the same launch point can knock both bodies back to the bottom.
func (p *battlePlayer) approachPoint(a *arenaPath, target *stageCreature) rl.Vector3 {
	b := p.body
	goal := target.pos
	if a == nil || b.level.name != "Gravity" || b.pos.Y < -.02 || goal.Y >= -1 || !p.brain.track.climbing {
		return goal
	}
	top := goal
	top.Y = 0
	if n := a.nearest(top); n != nil && n.pos.Y >= -.02 {
		if p.brain.runner.goal.Y < -1 {
			p.brain.runner = routeRunner{}
		}
		return n.pos
	}
	return goal
}

// Give a rising or falling body the neighbouring column when two
// paths meet in the shaft. Keep player steering and collision sweeps.
func (b *scene) avoidAirCollision() rl.Vector3 {
	if !b.jumping || b.level.name != "Gravity" || b.pos.Y >= -1 {
		return rl.Vector3{}
	}
	w := b.level.waves
	for i := range w.enemies {
		c := &w.enemies[i]
		if c.enemyHP <= 0 || !c.foe().character {
			continue
		}
		diff := rl.Vector3Subtract(b.pos, c.pos)
		if abs32(diff.Y) < 1.25 || abs32(diff.Y) > 3.5 || diff.Y*b.verticalSpeed > 0 {
			continue
		}
		diff.Y = 0
		d := rl.Vector3LengthSqr(diff)
		if d > .9*.9 {
			continue
		}
		if d < .001 {
			diff.X = 1
			if w.seat%2 == 1 {
				diff.X = -1
			}
		}
		away := rl.Vector3Normalize(diff)
		side := rl.Vector3{X: -away.Z, Z: away.X}
		for _, dir := range [...]rl.Vector3{away, side, rl.Vector3Negate(side)} {
			if b.level.wallContact(b.pos, dir, .5, b.heroBody().radius, .05, 1.65).Hit {
				continue
			}
			if v, _, _ := b.sweepCreatures(rl.Vector3Scale(dir, .5)); v < 1 {
				continue
			}
			return dir
		}
	}
	return rl.Vector3{}
}

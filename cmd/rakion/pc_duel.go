package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Fixed-width fields are also the format of the local socket snapshots.
type duelFighter struct {
	Map        mapMode
	Pos        rl.Vector3
	Facing     float32 // camera and basis of the two movement axes
	BodyYaw    float32 // actual attack heading, independent of camera turns
	HP, Armor  int32
	Pose       int32
	HitPoint   rl.Vector3
	HitLeft    float32
	Class      uint8
	Blocked    bool
	Held       int32 // frontGrip/backGrip on the victim
	HeldTime   float32
	PoseTime   float32
	Clip       [64]byte
	Travel     rl.Vector3
	Sprint     float32
	Aiming     bool
	Charge     float32
	Chaos      float32
	BurnLeft   float32
	Portals    uint16
	Lights     [4]rl.Vector3
	LightCount uint8
	Weapon     duelWeapon
	Effects    duelEffects
}

type duelSnapshot struct {
	Chat           roomChatLog
	Fighters       [2]duelFighter
	Chains         [2]hitChain
	Epoch          uint64 // Changes when a seat changes hands or a rematch starts.
	Ready, Started bool
	Arena          uint8
	Next           [2]uint8
	Wins           [2]uint32
	Beads          [2]uint8 // half points, retained between rematches
	FullStart      bool
	Taken          uint64
}

type pcRound struct {
	starts       [2]duelFighter
	bodies       [2]scene
	roster       [2][len(classes)]*geometry
	forward      [2]bool
	heavy        [2]bool
	primary      [2]bool
	instant      [2]int
	chaosBlade   [2]*bladeWindow
	chords       [2]bool
	regularBeads [2]uint8
	regularWins  [2]uint32
	gateWait     [2]float32

	duration, impact float32 // fallback timing for a rig without animation tracks
	state            duelSnapshot
}

func newPCRound(s *scene) (*pcRound, error) {
	r := &pcRound{}
	var found bool
	r.starts, found = duelStartingPair(s)
	if !found {
		return nil, fmt.Errorf("no se encontró suelo libre para el segundo jugador en %s", s.level.name)
	}
	// Immutable collision data is shared, combat, movement and recovery clocks
	// belong to one player each. No actor is advanced by the other player.
	for i := range r.bodies {
		level := *s.level
		level.duelRoom = true
		r.bodies[i] = scene{level: &level, onFloor: true, mouseLook: true}
	}
	return r, nil
}

func (r *pcRound) reset() {
	r.state.Epoch++
	r.state.Started = false
	r.heavy, r.forward = [2]bool{}, [2]bool{}
	r.primary = [2]bool{}
	r.instant = [2]int{}
	r.chaosBlade, r.chords = [2]*bladeWindow{}, [2]bool{}
	r.state.Fighters = r.starts
	r.state.Chains = [2]hitChain{}
	r.state.Taken = 0
	r.gateWait = [2]float32{}
	if r.bodies[0].level == r.bodies[1].level {
		level := *r.bodies[0].level
		r.bodies[1].level = &level
	}
	for i := range r.bodies {
		b, f := &r.bodies[i], &r.state.Fighters[i]
		b.level.setChaosTime(0)
		if r.state.FullStart {
			r.state.Beads[i] = duelChaosCost
		}
		if a := r.roster[i][r.state.Next[i]]; a != nil {
			b.actor = a
		}
		*b = scene{level: b.level, actor: b.actor, pos: f.Pos, facing: f.Facing, yaw: float64(f.Facing) * rl.Deg2rad, onFloor: true, mouseLook: true}
		f.BodyYaw = f.Facing
		if m := b.actor.motion; m != nil {
			if b.actor.weaponSlot != 0 {
				b.actor.equip(0)
			}
			m.play.Select(m.idle)
			m.state, m.time, m.hasPoseYaw = standing, 0, false
			m.aiming, m.aimPace = false, 0
		}
		f.Class = uint8(b.classIndex())
		b.level.blessings = blessingRound{}
		b.level.combatFX = combatEffects{}
		b.level.cast = mageCast{}
		// Leave the same 0.1 mm clearance as wall contacts. At distant
		// spawns a rounded tangent must not turn into a standing overlap.
		body := r.bodies[1-i].heroBody()
		b.level.duel = encounter{active: true, stageFoe: &opponent{character: true, radius: body.radius + .0001, height: body.height}, enemyHP: 1}
		d := &b.level.duel
		d.startVitals(b.actor.class)
		f.HP, f.Armor = int32(d.playerHP), int32(d.playerArmor)
	}
}

func (r *pcRound) step(inputs [2]duelControls, dt float32) (impacts [2]bool) {
	ko := r.state.Fighters[0].HP == 0 || r.state.Fighters[1].HP == 0
	if !r.state.Started || ko {
		changed := false
		if inputs[0].FullStart {
			r.togglePractice()
			changed = true
		}
		for i, in := range inputs {
			if in.Change && r.roster[i][0] != nil {
				r.state.Next[i] = (r.state.Next[i] + 1) % uint8(len(classes))
				changed = true
			}
		}
		if !ko && changed || ko && (inputs[0].Rematch || inputs[1].Rematch) {
			r.reset()
			return impacts
		}
	}
	for i := range r.state.Fighters {
		r.state.Chains[i].advance(dt)
		f := &r.state.Fighters[i]
		if inputs[i].Radar {
			f.Map = radarMap
		} else if inputs[i].Map {
			f.Map = (f.Map + 1) % 3
		}
		f.HitLeft = max(0, f.HitLeft-dt)
	}
	if ko {
		return impacts
	}
	r.transformations(inputs, dt)
	r.grips(inputs, dt)
	var commands [2]duelAction
	var swings [2]duelSwing
	for i, in := range inputs {
		if in.Attack || in.Heavy || in.Grip || in.Jump || in.Roll || in.Side != 0 || in.Forward != 0 || in.Sticks[0] != 0 || in.Sticks[1] != 0 || in.Swap {
			r.state.Started = true
		}
		commands[i] = r.moveFighter(i, in, dt)
	}
	// Borrow both poses after movement and before either attack changes
	// its caster's bones. Otherwise an instantaneous second shot sees a
	// different target animation from the first, even with identical input.
	var fire [2]chaosImpact
	for i, cmd := range commands {
		b := &r.bodies[i]
		if cmd.active && (b.actor.weaponSlot == 1 || b.activeActor() != b.actor) || b.level.combatFX.fire.view.flying() {
			r.targetBody(i)
		}
		fire[i] = b.advanceChaosFire(dt)[&b.level.duel]
	}
	for i, cmd := range commands {
		if cmd.active {
			swings[i] = r.advance(i, cmd, dt)
		}
	}
	// Capture both contacts after movement and before either reaction. A strike
	// that lands in this tick cannot erase the other player's simultaneous KO.
	var ranged [2]int
	for i, sw := range swings {
		impacts[i] = sw.active && r.contact(i, sw)
		ranged[i] = r.advanceFlights(i, dt)
		if fire[i].damage > 0 {
			swings[i].transformed.damage += fire[i].damage
			swings[i].transformed.knock = true
		}
		if swings[i].transformed.damage > 0 {
			target := &r.bodies[1-i].level.duel
			if target.specialProtected() || target.recoveryProtected() {
				swings[i].transformed = chaosImpact{}
			} else {
				f := &r.state.Fighters[1-i]
				f.HitPoint, f.HitLeft, f.Blocked = rl.Vector3Add(f.Pos, up), contactFlashLife, false
			}
		}
	}
	for i, sw := range swings {
		r.windWall(i, sw)
	}
	for i, hit := range impacts {
		if hit {
			r.damage(i, swings[i])
		}
		if ch := swings[i].transformed; ch.damage > 0 {
			r.dealDamage(i, ch.damage, ch.direct, ch.knock)
			impacts[i] = true
		}
		if ranged[i] > 0 {
			r.dealDamage(i, ranged[i], 0, false)
			impacts[i] = true
		}
	}
	for i, sw := range swings {
		r.pushOpponent(i, sw.transformed.push, dt)
	}
	r.arenaEffects(dt)
	for i := range r.state.Fighters {
		f := &r.state.Fighters[i]
		b := &r.bodies[i]
		d := &b.level.duel
		f.BodyYaw = b.facing
		f.HP, f.Armor = int32(d.playerHP), int32(d.playerArmor)
		if m := b.activeActor().motion; m != nil {
			f.Clip = [64]byte{}
			if m.state == movementState(f.Pose) {
				copy(f.Clip[:], m.play.Name())
			}
			f.Travel, f.Sprint, f.Aiming = m.aimTravel, m.sprintBlend, m.aiming
		}
		f.Effects = b.duelEffects()
		f.LightCount = uint8(min(len(f.Lights), len(b.level.blessings.lights)))
		for j, light := range b.level.blessings.lights[:f.LightCount] {
			f.Lights[j] = light.pos
		}
		if f.HP == 0 {
			f.Held = 0
			f.Charge = 0
			f.Pose = int32(defeated)
			f.PoseTime = 0
		}
	}
	if r.state.Fighters[0].HP == 0 || r.state.Fighters[1].HP == 0 {
		r.endDuel()
	}
	return impacts
}

type duelSwing struct {
	active      bool
	move        movementState
	sample      combatSample
	transformed chaosImpact
}

type duelAction struct {
	active, forward bool
	light, heavy    attackButton
	pose            movementState
	grip            bool
}

func (r *pcRound) moveFighter(i int, in duelControls, dt float32) duelAction {
	b, f := &r.bodies[i], &r.state.Fighters[i]
	d := &b.level.duel
	d.pos = r.bodies[1-i].pos
	b.stepCombatFX(dt)
	keys, pad := in.moveAxes()
	stickPress := b.padForwardPress(pad.walk.Z)
	forward := in.ForwardPress || stickPress || in.Forward > 0 && !r.forward[i]
	r.forward[i] = in.Forward > 0
	heavy := attackButton{pressed: in.HeavyPress || in.Heavy && !r.heavy[i], held: in.Heavy, released: !in.Heavy && (r.heavy[i] || in.HeavyPress)}
	r.heavy[i] = in.Heavy
	primary := attackButton{pressed: in.Attack, held: in.Hold, released: !in.Hold && (r.primary[i] || in.Attack)}
	r.primary[i] = in.Hold
	if f.Held != 0 {
		d.discardPrimary, d.discardSecondary = primary.held, heavy.held
		return duelAction{}
	}
	if d.inStandingHit() {
		d.discardPrimary, d.discardSecondary = primary.held, heavy.held
		primary, heavy = attackButton{}, attackButton{}
	} else {
		primary = primary.afterStandingHit(&d.discardPrimary)
		heavy = heavy.afterStandingHit(&d.discardSecondary)
	}
	if in.Swap && b.actor.motion != nil {
		b.switchWeapon()
	}
	swapping := b.actor.changingWeapon()
	turn, tilt := in.cameraAxes(dt)
	if (b.actor.weaponSlot == 1 || f.Chaos > 0) && !swapping {
		f.Weapon.Pitch = max(-1.05, min(1.25, f.Weapon.Pitch+tilt))
	}
	b.pitch = float64(f.Weapon.Pitch)
	combo := d.playerWait > 0 && isCombo(d.playerAttack)
	if d.playerWait <= 0 || combo {
		f.Facing = float32(math.Remainder(float64(f.Facing+turn), 360))
	}
	b.yaw = float64(f.Facing) * rl.Deg2rad
	if !combo {
		b.facing = f.Facing
	}
	input, speed, padWalking := b.travelInput(keys, pad, in.Sprint)
	if input == pad.walk && in.Sprint {
		speed = b.classSpeed(runSpeed)
		padWalking = false
	}
	if d.recovering() {
		b.chooseRecovery(in.Attack, in.Heavy, input)
	}
	b.guarding = in.Guard && !swapping && !b.jumping && d.playerWait <= 0
	if in.Roll && !swapping {
		b.startRoll(input.Z > 0)
	}
	locked := swapping || d.techniqueLocked()
	if locked {
		input = rl.Vector3{}
		b.padSprinting = false
	} else {
		speed = b.sightTravelSpeed(input, dt, speed)
	}
	pose := b.movePlayer(input, dt, speed, in.Jump && !locked)
	// A cut has its own heading and partial stride. Keep the camera as
	// the basis for the next link instead of turning it with the blade.
	if !combo || b.jumping {
		b.facing = f.Facing
	}
	if pose == striding {
		if floorDistance(f.Pos, b.pos) < .001 {
			pose = standing
		} else if padWalking && b.actor.class.id != "ninja" {
			pose = walking
		}
	}
	if swapping {
		m := b.actor.motion
		m.advanceWeaponChange(b.actor.model, dt, b.pos, b.facing)
		f.Pose, f.Pos, f.PoseTime, f.Charge = int32(m.state), b.pos, float32(m.time), 0
		return duelAction{}
	}
	return duelAction{true, forward, primary, heavy, pose, in.Grip}
}

func (r *pcRound) advance(i int, cmd duelAction, dt float32) duelSwing {
	b, f := &r.bodies[i], &r.state.Fighters[i]
	d := &b.level.duel
	if f.Chaos > 0 {
		return r.advanceTransformed(i, cmd, dt)
	}
	primary, heavy, pose := cmd.light, cmd.heavy, cmd.pose
	move := d.playerAttack
	if b.actor.weaponSlot != 1 {
		d.pos = r.bodies[1-i].pos
	}
	active := b.advancePlayerSwing(d, dt)
	swing := duelSwing{active: active, move: move, sample: d.strike}
	if m := b.actor.motion; m != nil {
		if b.actor.weaponSlot == 1 {
			r.rangedInput(i, primary, heavy, dt, &pose)
		} else {
			b.queueRightFinisher(heavy)
			technique := false
			if primary.pressed && b.guarding && d.playerWait <= 0 && !b.jumping {
				d.resetChain()
				b.guarding = false
				d.request, d.chargeTime = guardSpecial, 0
				technique = true
			} else if b.advanceInput(dt, cmd.forward, primary.pressed, heavy.pressed) {
				technique = true
				d.chargeTime = 0
			} else if d.playerWait <= 0 {
				technique = b.techniqueInput(dt, false, heavy.pressed, heavy.held, heavy.released)
			}
			// The local duel uses the primary melee chain, including the mage's
			// staff. The air strike is a primary click for every class.
			attack := primary.pressed && !technique && !heavy.held && d.chargeTime == 0
			b.attackInput(d, nil, &pose, attack && b.jumping, attack && !b.jumping, false)
			if d.chargeTime >= chargeHoldDelay {
				pose = drawingStrike
			}
			f.Charge = min(1, d.chargeTime/(chargeHoldDelay+max(.01, m.play.ClipTime("Swing_Draw"))))
		}
		if d.recovering() {
			pose = d.playerAttack
		}
		b.collectBlessings()
		rate := float32(1)
		if meleeTimed(pose) {
			rate = b.actor.class.meleeRate()
		}
		// Use the same aim, landing, draw and strike clocks as solo play.
		travel := rl.Vector3Subtract(b.pos, f.Pos)
		b.updatePlayerPose(b.actor, pose, travel, dt, rate)
		pose = m.state
		f.PoseTime = float32(m.time)
	} else {
		if primary.pressed && d.playerWait <= 0 && !b.guarding {
			d.playerAttack, d.playerWait, d.impactAt = meleeStrike, r.duration, r.impact
		}
		if d.playerWait > 0 {
			pose = d.playerAttack
		}
	}
	f.Pose, f.Pos = int32(pose), b.pos
	return swing
}

// Only a live weapon window can contact a posed limb. Both participants are
// sampled at the end of this tick, including the last part of a lunge.
func (r *pcRound) contact(i int, sw duelSwing) bool {
	b, other := &r.bodies[i], &r.bodies[1-i]
	d := &other.level.duel
	q := sw.sample
	if sw.move == guardSpecial && b.actor.class.id == "mage" {
		return false
	}
	other.strikeBlessings(rl.Vector3Add(b.pos, up), q)
	if d.recoveryProtected() || d.specialProtected() || q.window != nil && d.lastBlade == q.window {
		return false
	}
	point := rl.Vector3Add(other.pos, up)
	if sw.move == frontGrip || sw.move == backGrip {
		victim := &r.state.Fighters[1-i]
		if victim.Held != int32(sw.move) {
			return false
		}
		victim.HitPoint, victim.HitLeft, victim.Blocked = point, contactFlashLife, false
		return true
	}
	if a := other.activeActor(); a.motion != nil {
		m := a.motion
		joint := m.play.PoseAt(m.play.Name(), m.time)
		placement := placedModel(a.model.Transform, other.playerDrawPos(), movementState(r.state.Fighters[1-i].Pose).rollFacing(other.facing))
		other.heroBoxes = posedBoxes(other.heroBoxes[:0], m.play, joint, placement)
		part, hit := q.firstPart(other.heroBoxes)
		if !hit {
			return false
		}
		point = part.center
	} else if !q.touches(other.playerBoxes()) {
		return false
	}
	from := encounter{pos: b.pos}
	if !from.canTarget(b.level, other.pos) {
		return false
	}
	d.lastBlade = q.window
	victim := &r.state.Fighters[1-i]
	victim.HitPoint, victim.HitLeft = point, contactFlashLife
	victim.Blocked = other.guarding && other.faces(b.pos) && sw.move != chargedStrike && sw.move != projection && sw.move != comboFourRight && !(sw.move == comboThreeRight && b.actor.class.id == "swordman")
	return !victim.Blocked
}

func (r *pcRound) damage(i int, sw duelSwing) {
	b, other := &r.bodies[i], &r.bodies[1-i]
	d := &other.level.duel
	c := b.actor.class
	strength := 35
	switch sw.move {
	case frontGrip:
		strength = 45
	case backGrip:
		strength = 60
	case chargedStrike, guardSpecial:
		strength = 65
	case projection:
		strength = 50
	}
	damage := c.hitDamage(strength, sw.move, d.stageFoe)
	w := sw.sample.window
	if w != nil && w.cuts > 1 {
		damage = damage*w.cut/w.cuts - damage*(w.cut-1)/w.cuts
	}
	final := sw.move == chargedStrike && c.id != "blacksmith" && w != nil && w.cut == 3 || b.actor.weaponSlot == 0 && c.basicKnockdown(sw.move)
	if sw.move == thrust || sw.move == thrustRight {
		final = (w == nil || w.next == nil) && !(sw.move == thrustRight && c.id == "swordman")
	}
	if sw.move == guardSpecial || sw.move == projection || sw.move == riseAttack && (c.id == "ninja" || c.id == "mage" && b.actor.weaponSlot == 0) {
		final = true
	}
	r.dealDamage(i, damage, 0, final)
}

func (r *pcRound) dealDamage(i, damage, direct int, final bool) {
	b, other := &r.bodies[i], &r.bodies[1-i]
	d := &other.level.duel
	d.receiveDamage(damage, direct)
	r.state.Chains[i].record(d.hurtHP + d.hurtArmor)
	if d.playerHP > 0 && r.state.Fighters[1-i].Held == 0 {
		if !final || !other.knockPlayerDown(other.faces(b.pos)) {
			other.startStandingHit()
		}
		if d.recovering() || d.inStandingHit() {
			r.state.Fighters[1-i].Pose = int32(d.playerAttack)
			r.state.Fighters[1-i].PoseTime = 0
			r.state.Fighters[1-i].Charge = 0
		}
	}
}

// Initiate holds before advancing either side. Two valid simultaneous
// attempts cancel one another instead of awarding priority to the first seat.
func (r *pcRound) grips(inputs [2]duelControls, dt float32) {
	var intent [2]bool
	for i, in := range inputs {
		b, f := &r.bodies[i], &r.state.Fighters[i]
		d := &b.level.duel
		if f.Held != 0 {
			f.HeldTime += dt
			if !d.heldStep(dt) || d.heldLeft == 0 {
				back := movementState(f.Held) == backGrip
				f.Held, f.HeldTime = 0, 0
				b.knockPlayerDown(!back)
			}
			return
		}
		chord := r.chords[i]
		intent[i] = (in.Grip && d.playerWait <= 0 || chord && d.chargeTime < chargeHoldDelay && d.canStartChord(dt)) && !b.jumping && b.normalPrimaryEquipped() && !b.guarding && !in.Guard && !d.bowDrawn
	}
	if intent[0] == intent[1] {
		return
	}
	i := 0
	if intent[1] {
		i = 1
	}
	b, other := &r.bodies[i], &r.bodies[1-i]
	d, op := &b.level.duel, &other.level.duel
	victim := encounter{pos: other.pos, facing: other.facing, model: other.actor.model, motion: other.actor.motion, enemyHP: op.playerHP, stageFoe: d.stageFoe}
	if m := other.actor.motion; m != nil {
		victim.bodyClip, victim.bodyTime = m.play.Name(), m.time
	}
	visible := other.activeActor() == other.actor && !other.jumping && !op.recovering() && !op.specialProtected() && victim.canTarget(b.level, b.pos)
	d.resetChain()
	d.playerWait, d.blade = 0, nil
	d.request, d.chargeTime = frontGrip, 0
	if !inputs[i].Grip && (!visible || !b.gripBox().touches(victim.bodyBoxes())) {
		d.request = guardSpecial
	}
	pose := standing
	b.startTechnique(d, &victim, visible, &pose)
	if !victim.gripped {
		return
	}
	r.state.Fighters[i].Facing = b.facing
	op.resetChain()
	op.cancelDraw()
	other.level.cast.charging = noSpell
	op.playerAttack, op.playerWait, op.chargeTime, op.blade = standing, 0, 0, nil
	op.heldLeft = victim.heldLeft
	other.guarding = false
	other.facing = victim.facing
	f := &r.state.Fighters[1-i]
	f.Held, f.HeldTime, f.Facing, f.Charge, f.Pose = int32(pose), 0, other.facing, 0, int32(struckStanding)
}

package main

import rl "github.com/gen2brain/raylib-go/raylib"

const duelChaosCost = 2 * chaosPointCost

func (r *pcRound) togglePractice() {
	r.state.FullStart = !r.state.FullStart
	if r.state.FullStart {
		r.regularBeads, r.regularWins = r.state.Beads, r.state.Wins
		r.state.Wins = [2]uint32{}
		r.state.Beads = [2]uint8{duelChaosCost, duelChaosCost}
	} else {
		r.state.Beads, r.state.Wins = r.regularBeads, r.regularWins
	}
}

// One point per defeat inflicted and half a point on being defeated.
// Only complete rematches keep the meter. A new pairing starts from zero.
func (r *pcRound) endDuel() {
	for i, f := range r.state.Fighters {
		if f.HP > 0 && r.state.Fighters[1-i].HP == 0 {
			r.state.Wins[i]++
			r.state.Beads[i] = min(duelChaosCost, r.state.Beads[i]+2)
		}
		if f.HP == 0 {
			r.state.Beads[i] = min(duelChaosCost, r.state.Beads[i]+1)
		}
	}
}

func (r *pcRound) transformations(inputs [2]duelControls, dt float32) {
	for i, in := range inputs {
		b, f := &r.bodies[i], &r.state.Fighters[i]
		d := &b.level.duel
		if f.Chaos > 0 {
			f.Chaos = max(0, f.Chaos-dt)
			if f.Chaos < .0002 {
				f.Chaos = 0
				d.resetChain()
				d.chaos = chaosCombat{}
				d.blade, d.playerWait, d.playerAttack, d.chargeTime = nil, 0, standing, 0
				d.protectedWait = [2]float32{}
				d.discardPrimary, d.discardSecondary = in.Hold, in.Heavy
				r.chaosBlade[i] = nil
				f.Charge = 0
			}
			b.level.setChaosTime(f.Chaos)
		} else if in.Chaos && r.state.Beads[i] >= duelChaosCost && b.actor.chaosForm != nil && f.Held == 0 &&
			!b.actor.changingWeapon() && !b.jumping && d.playerWait <= 0 && d.playerHP > 0 {
			r.state.Started = true
			r.state.Beads[i] -= duelChaosCost
			f.Chaos = chaosDuration
			b.level.setChaosTime(f.Chaos)
			a := b.activeActor()
			a.equip(a.weaponSlot)
			a.motion.hasPoseYaw = false
			d.cancelDraw()
			d.resetChain()
			d.protectedWait = [2]float32{}
			d.blade, d.request, d.chargeTime = nil, standing, 0
			d.chaos = chaosCombat{form: a}
			b.level.cast.charging = noSpell
			b.guarding = false
			f.Charge = 0
		}
		// A short press may have gone up before the network sample. Count
		// it once, but never combine separate devices or an old held key.
		primary := attackButton{pressed: in.Attack, held: in.Hold || in.Attack}
		heavy := attackButton{pressed: in.HeavyPress || in.Heavy && !r.heavy[i], held: in.Heavy || in.HeavyPress}
		r.chords[i] = d.chord.simultaneous(dt, primary, heavy) && !in.MixedButtons
		if f.Held != 0 || d.inStandingHit() || d.recovering() {
			r.chords[i] = false
			d.chord = chordTiming{}
		}
	}
}

// The replay and solo moves use the same code path. In a duel the target
// is a pose of the other seat and damage must wait for both contacts.
func (r *pcRound) advanceTransformed(i int, cmd duelAction, dt float32) duelSwing {
	b, f := &r.bodies[i], &r.state.Fighters[i]
	other := &r.bodies[1-i]
	d := &b.level.duel
	// The mirror also stores the attacking fighter's own recovery.
	// Keep its offensive weapon window separate from incoming contacts.
	last := d.lastBlade
	d.stationary = true
	d.lastBlade = r.chaosBlade[i]
	d.dropRemaining = 0
	if other.jumping {
		d.dropRemaining = 1
	}
	pressed, secondary := b.chaosInput(dt, cmd.light, cmd.heavy, r.chords[i] || cmd.grip)
	pose := cmd.pose
	_, hits := b.chaosStep(dt, &pose, pressed, secondary, d)
	d.stationary = false
	d.dropRemaining = 0
	r.chaosBlade[i], d.lastBlade = d.lastBlade, last
	f.Charge = min(1, d.chaos.charge/chaosChargeTime)
	b.collectBlessings()
	form := b.activeActor()
	rate := float32(1)
	if meleeTimed(pose) {
		rate = form.class.meleeRate()
	}
	b.updatePlayerPose(form, pose, rl.Vector3Subtract(b.pos, f.Pos), dt, rate)
	f.Pose, f.PoseTime, f.Pos = int32(form.motion.state), float32(form.motion.time), b.pos
	return duelSwing{transformed: hits[d]}
}

// Resolve a throw against the same map, walls and ledges as a solo hit.
// The mirror's root is refreshed after both fighters have advanced.
func (r *pcRound) pushOpponent(i int, distance, dt float32) {
	b, other := &r.bodies[i], &r.bodies[1-i]
	d := &b.level.duel
	if other.jumping || other.activeActor() != other.actor || other.level.duel.playerHP <= 0 {
		d.pushLeft = 0
		return
	}
	if distance > 0 {
		away := rl.Vector3Subtract(other.pos, b.pos)
		away.Y = 0
		if rl.Vector3LengthSqr(away) > .001 {
			d.pushLeft, d.pushDir = distance, rl.Vector3Normalize(away)
		}
	}
	if d.pushLeft <= 0 {
		return
	}
	d.pos = other.pos
	d.advancePush(b, dt)
	other.pos = d.pos
	other.stepOffset = other.level.stairOffset(other.pos)
	r.state.Fighters[1-i].Pos = other.pos
}

package main

import rl "github.com/gen2brain/raylib-go/raylib"

type duelRay struct {
	Start, End rl.Vector3
	Color      rl.Color
}

// A room transmits combat event clocks, not a frame-by-frame particle list.
// Effects follow the same simulation tick in each window, even after a hitch.
type duelEffects struct {
	Grip                            gripIce
	Fire                            firePair
	Ninja, Ground, Wall, Foot, Seed rl.Vector3
	BlastLeft, GroundLeft, WallLeft float32
	GroundMove                      int32
	Ice                             iceProjection
	Wait, Impact                    float32
	Traces                          [9]duelRay
	TraceCount                      uint8
	TraceLeft, RingLeft, Radius     float32
	Center                          rl.Vector3
	Tint                            rl.Color
	Heal                            int32
	HealLeft                        float32
}

func (s *scene) duelEffects() duelEffects {
	fx, d := &s.level.combatFX, &s.level.duel
	v := duelEffects{
		Grip:  fx.grip,
		Fire:  fx.fire.view,
		Ninja: fx.ninjaBlastPos, BlastLeft: fx.ninjaBlastLeft,
		Ground: fx.ground, GroundLeft: fx.groundLeft, GroundMove: int32(fx.groundMove),
		Wall: fx.tornadoPos, WallLeft: fx.tornadoLeft, Foot: fx.tornadoFoot, Seed: d.tornadoSeed,
		Ice: fx.ice, Wait: d.playerWait, Impact: d.impactAt,
		TraceLeft: fx.traceLeft, RingLeft: fx.ringLeft, Radius: fx.ringRadius, Center: fx.ringCenter, Tint: fx.ringTint,
	}
	v.TraceCount = uint8(min(len(v.Traces), len(fx.chaosTraces)))
	for i, ray := range fx.chaosTraces[:v.TraceCount] {
		v.Traces[i] = duelRay{ray.start, ray.end, ray.color}
	}
	for _, h := range fx.heals {
		if h.target == healingPlayer {
			v.Heal, v.HealLeft = int32(h.gain), h.left
		}
	}
	return v
}

func (s *scene) displayDuelEffects(f *duelFighter, dt float32) {
	fx, d := &s.level.combatFX, &s.level.duel
	v := &f.Effects
	fx.fire.view = v.Fire
	fx.grip = v.Grip
	fx.heals = fx.heals[:0]
	if v.HealLeft > 0 {
		fx.heals = append(fx.heals, healFlash{target: healingPlayer, gain: int(v.Heal), left: v.HealLeft})
	}
	fx.ninjaBlastPos, fx.ninjaBlastLeft = v.Ninja, v.BlastLeft
	fx.ground, fx.groundLeft, fx.groundMove = v.Ground, v.GroundLeft, movementState(v.GroundMove)
	fx.tornadoPos, fx.tornadoLeft, fx.tornadoFoot = v.Wall, v.WallLeft, v.Foot
	fx.ice = v.Ice
	fx.ice.Lines = min(fx.ice.Lines, iceLines)
	fx.traceLeft, fx.ringLeft, fx.ringRadius, fx.ringCenter, fx.ringTint = v.TraceLeft, v.RingLeft, v.Radius, v.Center, v.Tint
	fx.chaosTraces = fx.chaosTraces[:0]
	for _, ray := range v.Traces[:min(len(v.Traces), int(v.TraceCount))] {
		fx.chaosTraces = append(fx.chaosTraces, chaosTrace{ray.Start, ray.End, ray.Color})
	}
	d.tornadoSeed, d.playerAttack, d.playerWait, d.impactAt = v.Seed, movementState(f.Pose), v.Wait, v.Impact
	d.chargeTime = f.Charge * (chargeHoldDelay + s.actor.motion.play.ClipTime("Swing_Draw"))
	d.chaos.charge = 0
	if s.shurikenEquipped() {
		d.chargeTime = f.Charge * rainCharge
	}
	if f.Chaos > 0 {
		d.chargeTime, d.chaos.charge = 0, f.Charge*chaosChargeTime
	}
	s.level.cast = f.viewCast(s.level.cast.bombs[:0])
	s.sampleSwingTrail(s.activeActor(), movementState(f.Pose), dt)
}

// The mage's growing wind wall displaces its opponent once and then
// holds the perimeter. It causes no damage and cannot push through scenery.
func (r *pcRound) windWall(i int, swing duelSwing) {
	b, other := &r.bodies[i], &r.bodies[1-i]
	if b.actor.class == nil || b.actor.class.id != "mage" {
		return
	}
	fx := &b.level.combatFX
	forming := swing.active && swing.move == guardSpecial
	center, radius := fx.tornadoPos, float32(tornadoRadius)
	if forming {
		center, radius = swing.sample.origin, swing.sample.reach
	} else if fx.tornadoLeft <= 0 {
		return
	}
	d := &other.level.duel
	if abs32(other.pos.Y-center.Y) >= 2 || d.heldLeft > 0 || d.specialProtected() {
		return
	}
	dir := rl.Vector3Subtract(other.pos, center)
	dir.Y = 0
	distance := rl.Vector3Length(dir)
	push := radius + other.heroBody().radius - distance
	if push <= 0 || !(&encounter{pos: center}).canTarget(b.level, other.pos) {
		return
	}
	if distance > .001 {
		dir = rl.Vector3Scale(dir, 1/distance)
	} else {
		dir = rl.Vector3Negate(cameraDirection(b.yaw, 0))
	}
	if forming && d.lastBlade != swing.sample.window {
		d.lastBlade = swing.sample.window
		if other.knockPlayerDown(other.faces(center)) {
			r.state.Fighters[1-i].Pose = int32(d.playerAttack)
			r.state.Fighters[1-i].PoseTime = 0
		}
	}
	d.pos = b.pos
	for push > .0001 {
		step := min(.16, push)
		other.moveOnMap(dir, step)
		push -= step
	}
	other.stepOffset = other.level.stairOffset(other.pos)
	r.state.Fighters[1-i].Pos = other.pos
}

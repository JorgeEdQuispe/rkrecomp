package rkassets

import (
	"math"
	"slices"
	"strings"
)

// The v292 aim poses have their own stance (the archer stands side-on).
// Step from that stance, rather than grafting a forward-facing running
// pelvis onto it. A planted foot is stored in world X/Z until its next lift.
type aimGait struct {
	sampled, planted         bool
	heading, fromHeading     float64
	source                   []bindMatrix
	support, fromSupport     legSupport
	blendTime, blendDuration float32
	clip                     int
	feet                     [2][3]float32
	swing                    int // -1 while both feet are down
	next                     int
	stepPhase                float32
	lowStep                  bool
	start, end               [3]float32
	lastPos                  [3]float32
	mode                     GroundMotion
}

func (g *aimGait) reset() {
	*g = aimGait{source: g.source, support: g.support[:0], fromSupport: g.fromSupport[:0], swing: -1}
}

// Only the trailing thigh, calf and foot differ from the combat stance.
// Keep those joints through a blend, which can span a change of foot.
type supportJoint struct {
	id   int
	pose bindMatrix
}

type legSupport []supportJoint

func (s legSupport) index(id int) int {
	return slices.IndexFunc(s, func(j supportJoint) bool { return j.id == id })
}

func (s legSupport) pose(id int, fallback bindMatrix) bindMatrix {
	if i := s.index(id); i >= 0 {
		return s[i].pose
	}
	return fallback
}

func (s legSupport) local(bones []poseBone, joint supportJoint) bindMatrix {
	parent := bones[joint.id].parent
	if parent < 0 {
		return joint.pose
	}
	return s.pose(parent, bones[parent].global).inverseRigid().child(joint.pose)
}

const aimTransition = .24
const aimStepTime = .34 // seconds from lift-off to planting the next foot

func difference(a, b [3]float32) [3]float32 {
	return [3]float32{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func plusScaled(a, b [3]float32, scale float32) [3]float32 {
	for k := range a {
		a[k] += b[k] * scale
	}
	return a
}

func magnitude(a [3]float32) float32 { return float32(math.Sqrt(float64(dot(a, a)))) }

func smoothStep(t float32) float32 { return t * t * (3 - 2*t) }

// A rigid rotation interpolated along the short arc. Use the largest
// quaternion component for the conversion, including at a 180-degree turn.
func rotationQuat(m bindMatrix) [4]float32 {
	trace := m[0][0] + m[1][1] + m[2][2]
	var q [4]float32
	if trace > 0 {
		s := float32(math.Sqrt(float64(1+trace))) * 2
		return [4]float32{s / 4, (m[2][1] - m[1][2]) / s, (m[0][2] - m[2][0]) / s, (m[1][0] - m[0][1]) / s}
	}
	i := 0
	for j := 1; j < 3; j++ {
		if m[j][j] > m[i][i] {
			i = j
		}
	}
	j, k := (i+1)%3, (i+2)%3
	s := float32(math.Sqrt(float64(1+m[i][i]-m[j][j]-m[k][k]))) * 2
	q[0], q[i+1], q[j+1], q[k+1] = (m[k][j]-m[j][k])/s, s/4, (m[j][i]+m[i][j])/s, (m[k][i]+m[i][k])/s
	return q
}

func blendPose(a, b bindMatrix, t float32) bindMatrix {
	q, r := rotationQuat(a), rotationQuat(b)
	if q[0]*r[0]+q[1]*r[1]+q[2]*r[2]+q[3]*r[3] < 0 {
		for i := range r {
			r[i] = -r[i]
		}
	}
	for i := range q {
		q[i] += t * (r[i] - q[i])
	}
	b.rotate(q)
	for i := range b {
		b[i][3] = a[i][3] + t*(b[i][3]-a[i][3])
	}
	return b
}

func localPose(bones []poseBone, i int) bindMatrix {
	b := &bones[i]
	if b.parent < 0 {
		return b.global
	}
	return bones[b.parent].global.inverseRigid().child(b.global)
}

// Capture the actual displayed pose, including a partially completed blend.
// Blend in joint space so sleeves, shoulders and attachments stay connected.
func (g *aimGait) startBlend(bones []poseBone, duration float32) {
	if len(g.source) != len(bones) {
		g.source = make([]bindMatrix, len(bones))
	}
	for i := range bones {
		g.source[i] = localPose(bones, i)
	}
	g.fromSupport = g.fromSupport[:0]
	for _, j := range g.support {
		g.fromSupport = append(g.fromSupport, supportJoint{j.id, g.support.local(bones, j)})
	}
	g.fromHeading, g.blendTime, g.blendDuration = g.heading, duration, duration
}

// BlendFromCurrentPose preserves the last displayed pose across a clip change.
// SampleGroundMotion advances the blend while the new clip runs.
func (v *Playback) BlendFromCurrentPose(duration float32) {
	if v.gait.sampled {
		v.gait.startBlend(v.bones, duration)
	}
}

func (v *Playback) blendAim(dt float32, heading float64) {
	g := &v.gait
	g.blendTime = max(0, g.blendTime-dt)
	if g.blendTime == 0 {
		return
	}
	t := smoothStep(1 - g.blendTime/g.blendDuration)
	root := v.boneIDs["BODY_Root"]
	turn := actorPlacement([3]float32{}, g.fromHeading-heading)
	// Both endpoints can contain a recovery step. Carry the old support
	// through the same joint-space interpolation as the visible pose.
	for _, j := range g.fromSupport {
		if g.support.index(j.id) < 0 {
			g.support = append(g.support, supportJoint{j.id, v.bones[j.id].global})
		}
	}
	for i := len(g.support) - 1; i >= 0; i-- {
		j := &g.support[i]
		j.pose = blendPose(g.fromSupport.pose(j.id, g.source[j.id]), g.support.local(v.bones, *j), t)
	}
	// Convert children before overwriting their parents' destination pose.
	for i := len(v.bones) - 1; i >= 0; i-- {
		b := &v.bones[i]
		if b.parent < 0 && i != root { // event and weapon-switch tracks
			continue
		}
		from := g.source[i]
		if i == root {
			from = turn.child(from)
		}
		b.global = blendPose(from, localPose(v.bones, i), t)
	}
	for i := range v.bones {
		b := &v.bones[i]
		if b.parent >= 0 {
			b.global = v.bones[b.parent].global.child(b.global)
		}
		b.delta = b.global.child(b.inverse)
	}
	for i := range g.support {
		j := &g.support[i]
		if parent := v.bones[j.id].parent; parent >= 0 {
			j.pose = g.support.pose(parent, v.bones[parent].global).child(j.pose)
		}
	}
}

type GroundMotion int

const (
	GroundClip GroundMotion = iota
	GroundWalk
	GroundAim
	GroundThrow
)

func (v *Playback) SampleGroundMotion(seconds float64, dt float32, pos [3]float32, heading, pitch float64, mode GroundMotion, travel [3]float32, sprint float32) [2]bool {
	g := &v.gait
	plantedSteps := mode == GroundWalk || mode == GroundAim
	inStance := mode != GroundClip
	if dt > .2 || magnitude(difference(pos, g.lastPos)) > 2 {
		g.reset()
	}
	if g.sampled {
		turn := math.Cos(heading-g.heading) < .5
		ground := func(name string) bool {
			return strings.HasSuffix(name, "_Stand") || strings.HasSuffix(name, "_MoveForward")
		}
		switch {
		case mode != g.mode:
			duration := float32(aimTransition)
			// A charged release must reach its authored weapon pose by the
			// first live frame, even when leaving a walking charge stance.
			if g.mode == GroundAim && mode == GroundClip && v.Name() == "Swing_Shoot" {
				if at, ok := v.ClipFlagTime(v.Name(), "HIT_Flag", true); ok {
					duration = min(duration, at)
				}
			}
			g.startBlend(v.bones, duration)
			g.planted = false
		case !inStance && ground(v.clips[v.current].name) && (turn || g.clip != v.current && ground(v.clips[g.clip].name)):
			// Also turn smoothly if the player releases aim, waits at
			// idle, then strafes, or reverses A/D midway through a turn.
			g.startBlend(v.bones, aimTransition)
		case plantedSteps && g.clip != v.current:
			g.startBlend(v.bones, .10)
		}
	}
	yawStep := float64(0)
	if g.sampled {
		yawStep = math.Remainder(heading-g.heading, 2*math.Pi)
	} else {
		g.heading = heading
	}
	g.clip = v.current
	g.support = g.support[:0]
	g.sampled, g.mode, g.lastPos = true, mode, pos
	world := actorPlacement(pos, heading)
	a := &v.clips[v.current]
	poseSkeleton(v.bones, a, float32(math.Mod(seconds/float64(a.seconds), float64(a.frames))))
	if sprint > 0 {
		v.sprintPose(sprint)
	}
	var contacts [2]bool
	if plantedSteps {
		v.pitchTorso(pitch)
		if dt > 0 && (g.planted || dot(travel, travel) > 0 || math.Abs(yawStep) > .002) {
			contacts = v.stepAimFeet(world, travel, min(dt, .2), yawStep)
		}
	}
	if g.blendTime > 0 {
		v.blendAim(dt, heading)
	}
	g.heading = heading
	v.skin(dt, world)
	return contacts
}

// Shape the airborne part of each stride in the character's own running
// cycle. The toes determine lift-off and landing, so contact frames and
// footstep sounds still match even on rigs with different leg proportions.
func (v *Playback) sprintPose(weight float32) {
	v.pitchTorso(.24 * float64(weight))
	for side, prefix := range [...]string{"L_", "R_"} {
		leg := &v.aimLegs[side]
		toe, ok := v.boneIDs[prefix+"Toe"]
		if !ok || len(leg.segments[0]) == 0 && !leg.bind(v, prefix) {
			continue
		}
		hip := v.bones[leg.joints[0]].global
		knee := v.bones[leg.joints[1]].global
		ankle := v.bones[leg.joints[2]].global
		length := magnitude(between(hip, knee)) + magnitude(between(knee, ankle))
		if length < .001 {
			continue
		}
		clearance := v.bones[toe].global[1][3]
		swing := weight * smoothStep(max(0, min(1, (clearance-.02)/(.23*length))))
		if swing == 0 {
			continue
		}
		target := ankle.point([3]float32{})
		rear := (target[2] - hip[2][3]) / length // forward is -Z
		target[2] += swing * length * max(-.23, min(.23, .48*rear))
		target[1] += swing * length * (.12 + .14*max(0, min(1, rear)))
		leg.place(v.bones, target)
	}
}

func (v *Playback) stepAimFeet(world bindMatrix, travel [3]float32, dt float32, yawStep float64) [2]bool {
	g := &v.gait
	var home [2][3]float32
	var hips [2][3]float32
	var reaches [2]float32
	for side, prefix := range [2]string{"L_", "R_"} {
		leg := &v.aimLegs[side]
		if len(leg.segments[0]) == 0 && !leg.bind(v, prefix) {
			return [2]bool{}
		}
		hip, knee, ankle := v.bones[leg.joints[0]].global, v.bones[leg.joints[1]].global, v.bones[leg.joints[2]].global
		hips[side] = hip.point([3]float32{})
		reaches[side] = magnitude(between(hip, knee)) + magnitude(between(knee, ankle))
		at := ankle.point([3]float32{})
		home[side] = world.point(at)
		home[side][1] = 0
	}
	travel[1] = 0
	if !g.planted {
		g.planted, g.swing = true, -1
		previous := actorPlacement(difference(world.point([3]float32{}), travel), g.heading).child(world.inverseRigid())
		for i := range home {
			g.feet[i] = previous.point(home[i])
			g.feet[i][1] = 0
		}
		// Start with the leading foot when stepping sideways.
		g.next = 0
		if dot(difference(home[1], home[0]), travel) > 0 {
			g.next = 1
		}
	}
	lift, contacts := g.advanceStep(home, reaches, world, travel, dt, yawStep)
	if g.planted {
		v.balanceAimLegs(home, hips, reaches, lift, world, dt)
	}
	return contacts
}

func (g *aimGait) advanceStep(home [2][3]float32, reaches [2]float32, world bindMatrix, travel [3]float32, dt float32, yawStep float64) ([2]float32, [2]bool) {
	var contacts [2]bool
	var lift [2]float32
	if g.swing < 0 {
		moving := dot(travel, travel) > 1e-10 || math.Abs(yawStep) > .002
		side := g.next
		const settled = .003
		if !moving && magnitude(difference(g.feet[side], home[side])) < settled {
			side = 1 - side
		}
		if !moving && magnitude(difference(g.feet[side], home[side])) < settled {
			g.planted = false
			return lift, contacts
		}
		g.swing, g.stepPhase, g.start = side, 0, g.feet[side]
		g.end = home[side]
		// A foot well behind the hip needs a low recovery step. Keep
		// the support height used for aiming until the hips are balanced.
		g.lowStep = g.mode != GroundWalk && magnitude(difference(g.start, home[side])) > .30*reaches[side]
	}
	if side := g.swing; side >= 0 {
		// Take shorter pivot steps during a tight turn, even with no WASD
		// input. Keep phase continuous when the mouse reverses or stops.
		rate := float32(math.Abs(yawStep)) / dt
		period := min(float32(aimStepTime), max(.16, .65/max(.01, rate)))
		g.stepPhase += dt / period
		t := min(1, g.stepPhase)
		// Follow a new direction with the swinging foot only. Ease the
		// landing target around instead of jumping across on a reversal.
		lead := (1.45 - t) * period / dt
		anchor := world.point([3]float32{})
		predict := actorPlacement(anchor, max(-.45, min(.45, yawStep*float64(lead))))
		desired := plusScaled(predict.point(difference(home[side], anchor)), travel, lead)
		g.end = plusScaled(g.end, difference(desired, g.end), min(1, dt*10))
		at := plusScaled(g.start, difference(g.end, g.start), smoothStep(t))
		delta := difference(at, g.feet[side])
		// A fast reversal can put the new landing spot on the other side
		// of the body. Plant where the foot can reach this step; don't
		// make up the whole distance in a single frame.
		g.feet[side] = plusScaled(g.feet[side], delta, min(1, 5.5*dt/max(.001, magnitude(delta))))
		if !g.lowStep {
			lift[side] = g.footLift(.11 * reaches[side])
		}
		if t >= 1 {
			contacts[side] = true
			g.swing, g.next = -1, 1-side
		}
	}
	return lift, contacts
}

func (g *aimGait) footLift(limit float32) float32 {
	t := min(1, g.stepPhase)
	return min(limit, .28*magnitude(difference(g.end, g.start))) * 4 * t * (1 - t)
}

func (v *Playback) balanceAimLegs(home, hips [2][3]float32, reaches, lift [2]float32, world bindMatrix, dt float32) {
	g := &v.gait
	// Allow the knees to yield if a planted ankle would otherwise lie
	// outside reach. Move the whole body together, including the weapon.
	var targets [2][3]float32
	var drop float32
	// Keep the hips above the actual support area while the feet catch
	// up with recoil or a pivot, instead of leaving both legs trailing.
	inverse := world.inverseRigid()
	// A fixed world anchor can end up under the opposite hip on a tight
	// pivot. Give only the excess back as a bounded horizontal slide.
	// The clearance follows the authored stance, even on a side-on archer.
	for side, hip := range hips {
		at := g.feet[side]
		hipWorld := world.point(hip)
		hipWorld[1] = 0
		ankle := v.bones[v.aimLegs[side].joints[2]].global
		height := max(0, hip[1]-ankle[1][3]-.065*reaches[side])
		radius := float32(math.Sqrt(float64(max(0, reaches[side]*reaches[side]-height*height))))
		radius = max(radius, magnitude(difference(home[side], hipWorld))+.04*reaches[side])
		radial := difference(at, hipWorld)
		if span := magnitude(radial); span > radius {
			at = plusScaled(hipWorld, radial, radius/span)
		}
		across := difference(home[side], home[1-side])
		out := unit(across)
		// Keep at least a boot's breadth between the ankles. Do not
		// force a foot back to its rest position during a normal step.
		clearance := min(.55*reaches[side], .37*magnitude(across))
		if crossed := -dot(difference(at, home[side]), out) - clearance; crossed > 0 {
			at = plusScaled(at, out, crossed)
		}
		correction := difference(at, g.feet[side])
		g.feet[side] = plusScaled(g.feet[side], correction, min(1, dt*2.8*reaches[side]/max(.001, magnitude(correction))))
	}
	shift := inverse.direction(plusScaled(difference(g.feet[0], home[0]), difference(g.feet[1], home[1]), 1))
	shift = plusScaled([3]float32{}, shift, min(.45, .28/max(.001, magnitude(shift))))
	for side := range v.aimLegs {
		c := v.aimLegs[side].joints
		ankle := &v.bones[c[2]]
		target := inverse.point(g.feet[side])
		target[1] = ankle.global[1][3] + lift[side]
		targets[side] = target
	}
	// Wide stances (especially the smith's) can have one knee almost
	// straight before the other foot has landed. Shift weight toward that
	// ankle before asking either leg to bend lower or slide.
	for range 2 {
		for side, hip := range hips {
			d := plusScaled(difference(hip, targets[side]), shift, 1)
			y := max(0, d[1]-.12)
			radius := float32(math.Sqrt(float64(max(0, reaches[side]*reaches[side]-y*y))))
			d[1] = 0
			if span := magnitude(d); span > radius {
				shift = plusScaled(shift, d, radius/span-1)
			}
		}
	}
	for side, hip := range hips {
		d := plusScaled(difference(hip, targets[side]), shift, 1)
		reach := reaches[side]
		room := float32(math.Sqrt(float64(max(0, reach*reach-d[0]*d[0]-d[2]*d[2]))))
		drop = max(drop, d[1]-room)
	}
	if drop > 0 || shift != ([3]float32{}) {
		shift[1] = -min(drop, .16)
		root := v.boneIDs["BODY_Root"]
		for i := range v.bones {
			b := &v.bones[i]
			if b.parent >= 0 || i == root {
				for k := range shift {
					b.global[k][3] += shift[k]
				}
				b.delta = b.global.child(b.inverse)
			}
		}
	}
	// Bend just the trailing leg after the weight transfer. This clears
	// the floor without moving the pelvis, firing hand or planted foot.
	if side := g.swing; side >= 0 && g.lowStep {
		leg := &v.aimLegs[side]
		base := leg.solve(v.bones, targets[side])
		for i, id := range leg.joints {
			g.support = append(g.support, supportJoint{id, base[i].child(v.bones[id].global)})
		}
		targets[side][1] += g.footLift(.08 * reaches[side])
	}
	for side := range v.aimLegs {
		v.aimLegs[side].place(v.bones, targets[side])
	}
}

// Map a limb segment onto its solved direction without twisting its long
// axis. Children receive the same rigid correction as their parent link.
func linkRotation(from, to, origin, dest [3]float32) bindMatrix {
	a, b := unit(from), unit(to)
	axis := cross(a, b)
	var rot bindMatrix
	if dot(a, b) < -.99999 {
		axis = unit(cross(a, [3]float32{1, 0, 0}))
		if axis == ([3]float32{}) {
			axis = [3]float32{0, 1, 0}
		}
		rot.rotate([4]float32{0, axis[0], axis[1], axis[2]})
	} else {
		rot.rotate([4]float32{1 + dot(a, b), axis[0], axis[1], axis[2]})
	}
	offset := difference(dest, rot.direction(origin))
	for k := range rot {
		rot[k][3] = offset[k]
	}
	return rot
}

type aimLeg struct {
	joints   [3]int
	segments [3][]int // bones and attachments moved by each joint
}

func (leg *aimLeg) bind(v *Playback, prefix string) bool {
	for j, name := range [...]string{"Thigh", "Calf", "Foot"} {
		id, ok := v.boneIDs[prefix+name]
		if !ok {
			return false
		}
		leg.joints[j] = id
	}
	for i := range v.bones {
		for j := i; j >= 0; j = v.bones[j].parent {
			if segment := slices.Index(leg.joints[:], j); segment >= 0 {
				leg.segments[segment] = append(leg.segments[segment], i)
				break
			}
		}
	}
	return true
}

func (leg *aimLeg) solve(bones []poseBone, target [3]float32) [3]bindMatrix {
	hip, knee, ankle := bones[leg.joints[0]].global, bones[leg.joints[1]].global, bones[leg.joints[2]].global
	h := hip.point([3]float32{})
	thigh, shin := between(hip, knee), between(knee, ankle)
	a, b := magnitude(thigh), magnitude(shin)
	line := difference(target, h)
	d := min(a+b, max(float32(math.Abs(float64(a-b)))+.00001, magnitude(line)))
	if d < .0001 {
		identity := actorPlacement([3]float32{}, 0)
		return [3]bindMatrix{identity, identity, identity}
	}
	dir := unit(line)
	// Use the authored knee plane, including for mirrored and side-on rigs.
	oldDir := unit(between(hip, ankle))
	bend := plusScaled(thigh, oldDir, -dot(thigh, oldDir))
	bend = unit(plusScaled(bend, dir, -dot(bend, dir)))
	along := (a*a - b*b + d*d) / (2 * d)
	height := float32(math.Sqrt(float64(max(0, a*a-along*along))))
	newKnee := plusScaled(plusScaled(h, dir, along), bend, height)
	end := plusScaled(h, dir, d)
	foot := actorPlacement(difference(end, ankle.point([3]float32{})), 0)
	return [3]bindMatrix{
		linkRotation(thigh, difference(newKnee, h), h, h),
		linkRotation(shin, difference(end, newKnee), knee.point([3]float32{}), newKnee),
		foot,
	}
}

func (leg *aimLeg) place(bones []poseBone, target [3]float32) {
	corrections := leg.solve(bones, target)
	for segment, ids := range leg.segments {
		for _, i := range ids {
			b := &bones[i]
			b.global = corrections[segment].child(b.global)
			b.delta = b.global.child(b.inverse)
		}
	}
}

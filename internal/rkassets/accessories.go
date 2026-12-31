package rkassets

import (
	"fmt"
	"math"
	"strings"
)

// Only the numbered joints bend. PT_*Root, helmet and armor bones pin
// the mesh to the animated parent.
func isFlexJoint(name string) bool {
	if len(name) != 6 || !strings.EqualFold(name[:3], "PT_") {
		return false
	}
	for _, c := range name[3:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

type accessoryRig struct {
	bones  []poseBone
	motion jointMotion
}

func newAccessoryRig(part CostumePart) (*accessoryRig, []int, error) {
	r := &accessoryRig{}
	ids := make(map[string]int)
	for i, b := range part.flexSkeleton {
		bone := poseBone{parent: -1, local: b.matrix, inverse: b.matrix.inverseRigid()}
		if b.parent != "" {
			id, ok := ids[strings.ToLower(b.parent)]
			if !ok {
				return nil, nil, fmt.Errorf("padre de accesorio ausente: %s", b.parent)
			}
			bone.parent = id
			bone.local = r.bones[id].inverse.child(b.matrix)
		}
		r.bones = append(r.bones, bone)
		ids[strings.ToLower(b.name)] = i
	}
	// A wide panel should billow without rolling as far as a thin braid.
	strength := float32(1)
	if vertices := part.Mesh.Positions; len(vertices) > 0 {
		lo, hi := vertices[0], vertices[0]
		for _, v := range vertices[1:] {
			for k := range v {
				lo[k] = min(lo[k], v[k])
				hi[k] = max(hi[k], v[k])
			}
		}
		width := hi[0] - lo[0]
		length := max(.001, hi[1]-lo[1], hi[2]-lo[2])
		strength -= .30 * min(1, max(0, (width/length-.3)/.55))
	}
	r.motion = newJointMotion(part.flexSkeleton, r.bones, strength)
	var palette []int
	for _, name := range part.Mesh.BoneNames {
		id, ok := ids[strings.ToLower(name)]
		if !ok {
			return nil, nil, fmt.Errorf("hueso de accesorio ausente: %s", name)
		}
		palette = append(palette, id)
	}
	return r, palette, nil
}

func (r *accessoryRig) pose(anchor, world bindMatrix, dt float32) {
	for i := range r.bones {
		b := &r.bones[i]
		parent := anchor
		if b.parent >= 0 {
			parent = r.bones[b.parent].global
		}
		b.global = parent.child(b.local)
		b.delta = b.global.child(b.inverse)
	}
	r.motion.apply(r.bones, world, dt)
}

// A joint follows its own animated tip in world space. Angles are measured
// relative to the authored pose, not added repeatedly down the chain.
type flexJoint struct {
	bone, parent                       int
	tip, previous, angle, angularSpeed [3]float32
	lastVelocity                       [3]float32
	outward                            [3]float32
	spillSide                          float32
	phase                              float64
	frequency, maxAngle                float32
	correction                         bindMatrix
}

type jointMotion struct {
	joints   []flexJoint
	tracking bool
	time     float64
	lastStep float32
}

func newJointMotion(skeleton []bindBone, bones []poseBone, strength float32) jointMotion {
	var motion jointMotion
	indices := map[int]int{}
	var lengths []float32
	for i, b := range skeleton {
		if !isFlexJoint(b.name) {
			continue
		}
		j := flexJoint{bone: i, parent: -1}
		p := bones[i].parent
		if id, ok := indices[p]; ok {
			j.parent = id
		}
		// Aim along the authored link. For the terminal joint extend the
		// preceding link so vertices weighted to the last bone can trail too.
		var link [3]float32
		if p >= 0 {
			link = between(skeleton[p].matrix, b.matrix)
		}
		for child := i + 1; child < len(bones); child++ {
			if bones[child].parent == i && isFlexJoint(skeleton[child].name) {
				link = between(b.matrix, skeleton[child].matrix)
				break
			}
		}
		j.tip = bones[i].inverse.direction(link)
		reach := float32(math.Sqrt(float64(dot(link, link))))
		if j.parent >= 0 {
			reach += lengths[j.parent]
		}
		// Short tabs recover quickly. A long free end takes longer to
		// catch the turn and bends more than the section at the collar.
		j.frequency = 20 / (1 + 2.6*min(reach, .65))
		j.maxAngle = strength * min(1.40, .29+3.0*reach)
		// When a dangling strand is compressed in a fall, it spills out
		// away from the body. Use the rest chain, not the camera axes.
		if j.parent >= 0 {
			j.outward = motion.joints[j.parent].outward
			j.spillSide = motion.joints[j.parent].spillSide
		} else {
			j.outward = unit([3]float32{b.matrix[0][3], 0, b.matrix[2][3]})
			if j.outward == ([3]float32{}) {
				j.outward = [3]float32{0, 0, 1}
			}
			// Break the dead-center equilibrium of a hanging chain under
			// compression. Adjacent strips must spill to the same side.
			j.spillSide = 1
			if j.outward[0] < -.1 {
				j.spillSide = -1
			}
		}
		// The upstream end feels a change of airflow before the hem.
		j.phase = float64(b.name[3]-'0')*.91 - 4*float64(reach)
		indices[i] = len(motion.joints)
		lengths = append(lengths, reach)
		motion.joints = append(motion.joints, j)
	}
	return motion
}

func between(from, to bindMatrix) [3]float32 {
	return [3]float32{to[0][3] - from[0][3], to[1][3] - from[1][3], to[2][3] - from[2][3]}
}

func (m *jointMotion) apply(bones []poseBone, world bindMatrix, dt float32) {
	if len(m.joints) == 0 {
		return
	}
	if dt <= 0 || dt > .2 {
		m.tracking = false
		if dt <= 0 {
			// Seeking a pose also restarts the wind on flexible attachments.
			m.time = 0
		}
		return
	}
	inverseWorld := world.inverseRigid()
	steps := max(1, int(math.Ceil(float64(dt*120))))
	step := dt / float32(steps)
	for i := range m.joints {
		j := &m.joints[i]
		b := &bones[j.bone]
		authored := b.global
		pose := world.child(authored)
		tip := pose.point(j.tip)
		var travel [3]float32
		for k := range travel {
			travel[k] = tip[k] - j.previous[k]
		}
		j.previous = tip
		if !m.tracking || dot(travel, travel) > 9 {
			j.angle, j.angularSpeed = [3]float32{}, [3]float32{}
			j.lastVelocity = [3]float32{}
		} else {
			direction := unit(pose.direction(j.tip))
			// Frame displacements measure average velocity. Reconstruct its
			// slope around the midpoint so the apex isn't a frame-long hold
			// at low FPS. Limit extrapolation across a landing or clip cut.
			var velocity, acceleration [3]float32
			for k := range velocity {
				velocity[k] = travel[k] / dt
				acceleration[k] = min(32, max(-32, 2*(velocity[k]-j.lastVelocity[k])/(dt+m.lastStep)))
			}
			j.lastVelocity = velocity
			for n := range steps {
				at := (float32(n) + .5) * step
				sample := velocity
				for k := range sample {
					sample[k] += acceleration[k] * (at - .5*dt)
				}
				j.follow(j.bendTarget(world, direction, sample, m.time+float64(at)), step)
			}
		}
		axis := inverseWorld.direction(j.angle)
		angle := math.Sqrt(float64(dot(axis, axis)))
		var rotation bindMatrix
		factor := float32(.5)
		if angle > 1e-6 {
			factor = float32(math.Sin(angle*.5) / angle)
		}
		rotation.rotate([4]float32{float32(math.Cos(angle * .5)), axis[0] * factor, axis[1] * factor, axis[2] * factor})
		pivot := authored.point([3]float32{})
		origin := pivot
		if j.parent >= 0 {
			origin = m.joints[j.parent].correction.point(origin)
		}
		b.global = rotation.child(authored)
		for k := range origin {
			b.global[k][3] = origin[k]
		}
		j.correction = rotation
		rotatedPivot := rotation.direction(pivot)
		for k := range origin {
			j.correction[k][3] = origin[k] - rotatedPivot[k]
		}
		b.delta = b.global.child(b.inverse)
	}
	if m.tracking {
		m.time += float64(dt)
	}
	m.tracking = true
	m.lastStep = dt
}

// Transverse drag alone vanishes when a vertical ponytail falls straight
// down. Include the air spilling around the character and across the free
// end. This also breaks the symmetry of a cape viewed straight from behind.
func (j *flexJoint) bendTarget(world bindMatrix, direction, velocity [3]float32, seconds float64) [3]float32 {
	speed := float32(math.Sqrt(float64(dot(velocity, velocity))))
	compression := max(0, dot(velocity, direction))
	out := world.direction(j.outward)
	across := [3]float32{out[2], 0, -out[0]}
	phase := seconds*3.4 + j.phase
	eddy := float32(.68*math.Sin(phase) + .32*math.Sin(phase*1.69+.7))
	// Gentle air at rest, stronger wake under load. Diverging flow in
	// descent lifts the hem; at touchdown the spring retains its velocity.
	side := (.72+.63*speed)*eddy + .98*j.spillSide*compression
	spill := 1.15 * compression
	var flow [3]float32
	for k := range flow {
		flow[k] = -velocity[k] + out[k]*spill + across[k]*side
	}
	target := cross(direction, flow)
	// Limit the bend itself rather than dividing by axial speed: air
	// along a link should not suppress its sideways response.
	scale := j.maxAngle / float32(math.Sqrt(float64(5+dot(target, target))))
	for k := range target {
		target[k] *= scale
	}
	return target
}

// Exact solution of a damped angular spring with a constant target during
// the frame. It carries velocity through stops and settles without a loop.
func (j *flexJoint) follow(target [3]float32, dt float32) {
	decay, frequency := .8*j.frequency, .6*j.frequency
	s, c := math.Sincos(float64(frequency * dt))
	envelope := float32(math.Exp(float64(-decay * dt)))
	for k := range target {
		offset, speed := j.angle[k]-target[k], j.angularSpeed[k]
		j.angle[k] = target[k] + envelope*(offset*float32(c)+(speed+decay*offset)*float32(s)/frequency)
		j.angularSpeed[k] = envelope * (speed*float32(c) - (decay*speed+j.frequency*j.frequency*offset)*float32(s)/frequency)
	}
}

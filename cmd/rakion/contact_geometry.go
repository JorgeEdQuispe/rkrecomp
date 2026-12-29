package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A rigid box in world units. Body, weapon, ray and inspector queries all use
// this representation; no collision routine reads back the render mesh.
type contactBox struct {
	center rl.Vector3
	axis   [3]rl.Vector3
	half   [3]float32
}

func placedModel(model rl.Matrix, pos rl.Vector3, yaw float32) rl.Matrix {
	m := rl.MatrixMultiply(model, rl.MatrixRotateY(yaw*rl.Deg2rad))
	m.M12 += pos.X
	m.M13 += pos.Y
	m.M14 += pos.Z
	return m
}

func transformedBox(bounds rl.BoundingBox, m rl.Matrix) contactBox {
	size := rl.Vector3Scale(rl.Vector3Subtract(bounds.Max, bounds.Min), .5)
	b := contactBox{center: rl.Vector3Transform(rl.Vector3Lerp(bounds.Min, bounds.Max, .5), m),
		axis: [3]rl.Vector3{{X: m.M0, Y: m.M1, Z: m.M2}, {X: m.M4, Y: m.M5, Z: m.M6}, {X: m.M8, Y: m.M9, Z: m.M10}}, half: [3]float32{size.X, size.Y, size.Z}}
	for i, axis := range b.axis {
		length := rl.Vector3Length(axis)
		b.axis[i] = rl.Vector3Normalize(axis)
		b.half[i] = max(.012, b.half[i]*length)
	}
	return b
}

func alignedBox(center, half rl.Vector3) contactBox {
	return contactBox{center, [3]rl.Vector3{{X: 1}, {Y: 1}, {Z: 1}}, [3]float32{half.X, half.Y, half.Z}}
}

func (b contactBox) nearest(p rl.Vector3) rl.Vector3 {
	delta := rl.Vector3Subtract(p, b.center)
	q := b.center
	for i, axis := range b.axis {
		n := rl.Vector3DotProduct(delta, axis)
		q = rl.Vector3Add(q, rl.Vector3Scale(axis, max(-b.half[i], min(n, b.half[i]))))
	}
	return q
}

func (b contactBox) contains(p rl.Vector3) bool {
	d := rl.Vector3Subtract(p, b.center)
	for i, a := range b.axis {
		if abs32(rl.Vector3DotProduct(d, a)) > b.half[i] {
			return false
		}
	}
	return true
}

// Clip an incident ray against each pair of parallel faces. An origin
// inside returns zero; a parallel ray outside a slab is always a miss.
func (b contactBox) ray(from, dir rl.Vector3, limit float32) (float32, bool) {
	delta := rl.Vector3Subtract(from, b.center)
	lo, hi := float32(0), limit
	for i, axis := range b.axis {
		p, v := rl.Vector3DotProduct(delta, axis), rl.Vector3DotProduct(dir, axis)
		if abs32(v) < 1e-7 {
			if abs32(p) > b.half[i] {
				return 0, false
			}
			continue
		}
		a, c := (-b.half[i]-p)/v, (b.half[i]-p)/v
		lo, hi = max(lo, min(a, c)), min(hi, max(a, c))
		if lo > hi {
			return 0, false
		}
	}
	return lo, true
}

func (b contactBox) extent(axis rl.Vector3) float32 {
	var n float32
	for i, a := range b.axis {
		n += b.half[i] * abs32(rl.Vector3DotProduct(a, axis))
	}
	return n
}

// Separating axis theorem for two oriented boxes: six face normals and
// nine pairs of edges. Testing only the faces gives false corner hits.
func (b contactBox) overlaps(other contactBox) bool {
	delta := rl.Vector3Subtract(b.center, other.center)
	separate := func(axis rl.Vector3) bool {
		return abs32(rl.Vector3DotProduct(delta, axis)) > b.extent(axis)+other.extent(axis)+1e-6
	}
	for i, a := range b.axis {
		if separate(a) || separate(other.axis[i]) {
			return false
		}
		for _, c := range other.axis {
			if separate(rl.Vector3CrossProduct(a, c)) {
				return false
			}
		}
	}
	return true
}

func (b contactBox) draw(tint rl.Color) {
	// No line crosses the body: connect each corner to its three adjacent corners.
	var corners [8]rl.Vector3
	for i := range corners {
		p := b.center
		for j, axis := range b.axis {
			size := b.half[j]
			if i&(1<<j) == 0 {
				size = -size
			}
			p = rl.Vector3Add(p, rl.Vector3Scale(axis, size))
		}
		corners[i] = p
	}
	for i, p := range corners {
		for j := range 3 {
			if i&(1<<j) == 0 {
				rl.DrawLine3D(p, corners[i|1<<j], tint)
			}
		}
	}
}

type bodyPose struct {
	boxes []contactBox
	clip  string
	time  float64
	pos   rl.Vector3
	yaw   float32
	play  *rkassets.Playback
}

func posedBoxes(dst []contactBox, play *rkassets.Playback, joint func(string) ([3][4]float32, bool), placement rl.Matrix) []contactBox {
	for _, part := range play.BodyBoxes() {
		if b, ok := posedBox(part, joint, placement); ok {
			dst = append(dst, b)
		}
	}
	return dst
}

func (s *scene) playerBoxes() []contactBox {
	a := s.activeActor()
	if a != nil && a.motion != nil && a.motion.play != nil {
		p := a.motion.play
		s.heroBoxes = posedBoxes(s.heroBoxes[:0], p, p.ContactPose, placedModel(a.model.Transform, s.playerDrawPos(), s.poseFacing()))
		if len(s.heroBoxes) > 0 {
			return s.heroBoxes
		}
	}
	return []contactBox{alignedBox(rl.Vector3Add(s.pos, rl.Vector3{Y: .9}), rl.Vector3{X: .3, Y: .9, Z: .25})}
}

func posedBox(part rkassets.BoneBox, joint func(string) ([3][4]float32, bool), placement rl.Matrix) (contactBox, bool) {
	bone, ok := joint(part.Bone)
	if !ok {
		return contactBox{}, false
	}
	bounds := rl.BoundingBox{Min: rl.NewVector3(part.Min[0], part.Min[1], part.Min[2]), Max: rl.NewVector3(part.Max[0], part.Max[1], part.Max[2])}
	return transformedBox(bounds, rl.MatrixMultiply(affineMatrix(bone), placement)), true
}

func (e *encounter) bodyBoxes() []contactBox {
	if m := e.motion; m != nil && m.play != nil {
		clip, t := e.bodyClip, e.bodyTime
		if clip == "" {
			clip, t = m.play.Name(), m.time
		}
		b := &e.body
		if b.play != m.play || b.clip != clip || b.time != t || b.pos != e.pos || b.yaw != e.facing {
			b.play, b.clip, b.time, b.pos, b.yaw = m.play, clip, t, e.pos, e.facing
			joint := m.play.ContactPose
			if e.bodyClip != "" {
				joint = m.play.PoseAt(clip, t)
			}
			b.boxes = posedBoxes(b.boxes[:0], m.play, joint, placedModel(e.model.Transform, e.pos, e.facing))
		}
		if len(b.boxes) > 0 {
			return b.boxes
		}
	}
	foe := e.foe()
	return []contactBox{alignedBox(rl.Vector3Add(e.pos, rl.Vector3{Y: foe.height / 2}), rl.NewVector3(foe.radius, foe.height/2, foe.radius))}
}

func shotBodyDistance(e *encounter, from, dir rl.Vector3) (float32, bool) {
	best := float32(math.MaxFloat32)
	for _, b := range e.bodyBoxes() {
		if d, ok := b.ray(from, dir, best); ok {
			best = d
		}
	}
	return best, best < math.MaxFloat32
}

// A targeted spell needs a point inside flesh, including on a low Nak or
// a flying dragon. Free-aim projectiles never use this helper.
func (e *encounter) bodyAim() rl.Vector3 {
	best := float32(-1)
	point := e.pos
	for _, b := range e.bodyBoxes() {
		volume := b.half[0] * b.half[1] * b.half[2]
		if volume > best {
			point, best = b.center, volume
		}
	}
	return point
}

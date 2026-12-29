package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Gather bounds during the same dry run that measures the input timeline.
// A standing height misses handstands, grips and the smith's overhead swing.
type labPose struct {
	body, weapon rl.BoundingBox
	victims      [6]rl.BoundingBox
}

func extendLabBox(b *rl.BoundingBox, v rl.Vector3) {
	b.Min.X, b.Min.Y, b.Min.Z = min(b.Min.X, v.X), min(b.Min.Y, v.Y), min(b.Min.Z, v.Z)
	b.Max.X, b.Max.Y, b.Max.Z = max(b.Max.X, v.X), max(b.Max.Y, v.Y), max(b.Max.Z, v.Z)
}

func labBox(boxes []contactBox, at rl.Vector3) rl.BoundingBox {
	b := rl.BoundingBox{Min: at, Max: at}
	for _, box := range boxes {
		var span rl.Vector3
		for k, axis := range box.axis {
			span.X += abs32(axis.X) * box.half[k]
			span.Y += abs32(axis.Y) * box.half[k]
			span.Z += abs32(axis.Z) * box.half[k]
		}
		extendLabBox(&b, rl.Vector3Subtract(box.center, span))
		extendLabBox(&b, rl.Vector3Add(box.center, span))
	}
	return b
}

func (l *moveLab) poseBounds() labPose {
	s := l.world
	a := s.activeActor()
	pos := s.playerDrawPos()
	place := placedModel(a.model.Transform, pos, s.poseFacing())
	var p labPose
	p.body = rl.BoundingBox{Min: pos, Max: pos}
	for _, v := range a.motion.play.Positions {
		extendLabBox(&p.body, rl.Vector3Transform(rl.NewVector3(v[0], v[1], v[2]), place))
	}
	var boxes [8]contactBox
	p.weapon = labBox(a.weaponBoxes(boxes[:0], place, a.motion.play.BonePose), rl.Vector3Lerp(p.body.Min, p.body.Max, .5))
	if f := s.level.combatFX.weapon; f.flags != (weaponSignals{}) {
		extendLabBox(&p.weapon, f.tip)
	}
	l.frameEffects(&p.weapon)
	for i, v := range l.run.victims {
		p.victims[i] = labBox(v.bodyBoxes(), v.pos)
		extendLabBox(&p.victims[i], rl.Vector3Add(v.pos, rl.Vector3{Y: v.hudHeight()}))
	}
	return p
}

// Follow the visible extent of a skill rather than just the caster.
// Keep wide floor markings such as a 10 m prayer outside this close-up.
func (l *moveLab) frameEffects(bounds *rl.BoundingBox) {
	s := l.world
	f := &s.level.combatFX
	include := func(center rl.Vector3, r, h float32) {
		extendLabBox(bounds, rl.Vector3Add(center, rl.NewVector3(-r, 0, -r)))
		extendLabBox(bounds, rl.Vector3Add(center, rl.NewVector3(r, h, r)))
	}
	if g := f.grip; g.Height > 0 && s.level.duel.playerWait > 0 {
		size := g.size()
		include(g.Base, 1.72*size, 2.87*size)
	}
	if f.ringLeft > 0 {
		switch s.actor.class.id {
		case "battlebow":
			include(f.ringCenter, f.ringRadius, 4.12)
		case "blacksmith":
			include(f.ringCenter, f.ringRadius, 3.4)
		}
	}
	for _, b := range f.fire.view.Bolts {
		if b.Flying || b.Flash > 0 {
			include(rl.Vector3Subtract(b.Pos, rl.Vector3{Y: .23}), .23, .46)
		}
	}
	if f.groundLeft <= 0 {
		return
	}
	if f.groundMove == chargedStrike {
		include(f.ground, 3.5, 2.4)
		return
	}
	if f.groundMove == projection {
		for i := range int(f.ice.Lines) {
			for _, pt := range f.ice.Point[i] {
				include(pt, .87, 1.67)
			}
		}
	}
}

const labFOV = 43

type labFraming struct {
	poses          []labPose
	track          []labShot
	aspect, height float32
	direction      rl.Vector3
}

type labShot struct {
	left, right, bottom, top, depth float32
	center                          rl.Vector3
	distance                        float32
}

// Each point gives four linear constraints on camera distance. Account for
// perspective, including the tip when the player swings toward the camera.
func (b *labShot) include(bounds rl.BoundingBox, x, y, z rl.Vector3, left, right, above, below float32) {
	for _, vx := range [2]float32{bounds.Min.X, bounds.Max.X} {
		for _, vy := range [2]float32{bounds.Min.Y, bounds.Max.Y} {
			for _, vz := range [2]float32{bounds.Min.Z, bounds.Max.Z} {
				p := rl.NewVector3(vx, vy, vz)
				u, v, d := rl.Vector3DotProduct(p, x), rl.Vector3DotProduct(p, y), rl.Vector3DotProduct(p, z)
				b.left = min(b.left, u-left*d)
				b.right = max(b.right, u+right*d)
				b.bottom = min(b.bottom, v-below*d)
				b.top = max(b.top, v+above*d)
			}
		}
	}
}

func (f *labFraming) fit(direction rl.Vector3, aspect, height float32, victims int) {
	if f.direction == direction && f.aspect == aspect && f.height == height {
		return
	}
	f.direction, f.aspect, f.height = direction, aspect, height
	x := rl.Vector3Normalize(rl.Vector3CrossProduct(up, direction))
	y := rl.Vector3CrossProduct(direction, x)
	slope := float32(math.Tan(labFOV * math.Pi / 360))
	left, right := slope*aspect*.90, slope*aspect*.90
	above, below := slope*.91, slope*.91
	if height > 0 {
		above, below = slope*(1-2*128/height), slope*(1-2*179/height)
	}
	if victims > 1 && height > 640 {
		// In the group view a per-victim panel occupies the right edge.
		right = slope * aspect * (1 - 2*226/(height*aspect))
	}
	side, vertical := (left+right)*.5, (above+below)*.5
	f.track = f.track[:0]
	for _, p := range f.poses {
		mid := rl.Vector3Lerp(p.body.Min, p.body.Max, .5)
		b := labShot{left: 1e9, right: -1e9, bottom: 1e9, top: -1e9, depth: rl.Vector3DotProduct(mid, direction)}
		b.include(p.body, x, y, direction, left, right, above, below)
		b.include(p.weapon, x, y, direction, left, right, above, below)
		for _, target := range p.victims[:victims] {
			b.include(target, x, y, direction, left, right, above, below)
		}
		f.track = append(f.track, b)
	}
	// Plan a short lead and follow-through. With this symmetric window even a
	// single frame step or a backwards seek lands on exactly the same camera.
	const lead = 21
	for i := range f.track {
		b := &f.track[i]
		var u, v, z, weight float32
		for j := max(0, i-lead); j <= min(len(f.track)-1, i+lead); j++ {
			d := float32(j-i) / (lead + 1)
			w := (1 - d*d) * (1 - d*d)
			c := &f.track[j]
			u += w * (c.left + c.right) * .5
			v += w * (c.bottom + c.top) * .5
			z += w * c.depth
			weight += w
		}
		u, v, z = u/weight, v/weight, z/weight
		b.center = rl.NewVector3(u, v, z)
		b.distance = max(3.9, max(u-b.left, b.right-u)/side-z, max(v-b.bottom, b.top-v)/vertical-z)
	}
	// Move out ahead of rapid jumps and back in gradually. Limit the rate of
	// change without ever violating the tightest fit for the current frame.
	for i := 1; i < len(f.track); i++ {
		f.track[i].distance = max(f.track[i].distance, f.track[i-1].distance-.065)
	}
	for i := len(f.track) - 2; i >= 0; i-- {
		f.track[i].distance = max(f.track[i].distance, f.track[i+1].distance-.075)
	}
	for i := range f.track {
		b := &f.track[i]
		c := b.center
		c.X -= (right - left) * .5 * (c.Z + b.distance)
		c.Y -= (above - below) * .5 * (c.Z + b.distance)
		b.center = rl.Vector3Add(rl.Vector3Add(rl.Vector3Scale(x, c.X), rl.Vector3Scale(y, c.Y)), rl.Vector3Scale(direction, c.Z))
	}
}

func (l *moveLab) cameraFor(aspect, height float32) rl.Camera3D {
	tilt := .23
	if l.group {
		tilt = .58
	}
	dir := cameraDirection(math.Pi*.42+l.orbit, max(.06, min(1.48, tilt+l.tilt)))
	if l.clean {
		height = 0
	}
	l.framing.fit(dir, aspect, height, len(l.run.victims))
	return l.framing.camera(l.run.frame, l.zoom)
}

func (f *labFraming) camera(frame int, zoom float32) rl.Camera3D {
	b := f.track[frame]
	eye := rl.Vector3Add(b.center, rl.Vector3Scale(f.direction, b.distance*zoom))
	return rl.NewCamera3D(eye, b.center, up, labFOV, rl.CameraPerspective)
}

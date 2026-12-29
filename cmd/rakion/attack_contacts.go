package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const sampleTime = .25

type combatSample struct {
	boxes       []contactBox
	window      *bladeWindow // also identifies the swing for per-target damage
	origin, end rl.Vector3
	reach, left float32
	ray         bool
}

func (q combatSample) touches(body []contactBox) bool {
	_, ok := q.firstPart(body)
	return ok
}

func (q combatSample) firstPart(body []contactBox) (contactBox, bool) {
	for _, b := range body {
		if q.reach > 0 && rl.Vector3DistanceSqr(q.origin, b.nearest(q.origin)) <= q.reach*q.reach {
			return b, true
		}
		for _, a := range q.boxes {
			if a.overlaps(b) {
				return b, true
			}
		}
	}
	return contactBox{}, false
}

func (s *scene) frontBox(reach, width, height float32) combatSample {
	b := rl.BoundingBox{Min: rl.NewVector3(-width/2, 0, -reach), Max: rl.NewVector3(width/2, height, 0)}
	return combatSample{boxes: []contactBox{transformedBox(b, placedModel(rl.MatrixIdentity(), s.pos, s.facing))}}
}

func (s *scene) gripBox() combatSample { return s.frontBox(gripReach, .72, 1.65) }

func strikeClip(move movementState) string {
	switch move {
	case jumpStrike:
		return "Swing_Jumping"
	case chargedStrike:
		return "Swing_Shoot"
	case fallingStars:
		return "Range_Shoot_R"
	case thrustRight:
		return "Stab_R"
	case projection, thrust:
		return "Stab"
	case guardSpecial:
		return "Swing_Invincible"
	}
	return comboClip(move)
}

func (a *geometry) weaponBoxes(dst []contactBox, placement rl.Matrix, joint func(string) ([3][4]float32, bool)) []contactBox {
	slot := a.weaponSlot
	if a.class == nil || len(a.weaponBounds[slot]) == 0 {
		return dst
	}
	bone, ok := weaponHand(a.class.gear[slot].bone, joint)
	if !ok {
		return dst
	}
	m := rl.MatrixMultiply(affineMatrix(bone), placement)
	for _, bounds := range a.weaponBounds[slot] {
		dst = append(dst, transformedBox(bounds, m))
	}
	return dst
}

// Times are animation seconds, independent of attack-speed and render FPS.
type bladeWindow struct {
	move                        movementState
	open, close, duration, rate float32
	startFacing                 float32
	cameraYaw                   float64 // detect a camera turn after releasing the movement stick
	next                        *bladeWindow
	cut, cuts                   int // one-based index and count for a multi-cut release
}

// A correction stays inside the original cut's arc even if the stick makes
// several full turns. Limit the rate as well so a reversal never snaps.
func (w *bladeWindow) steer(current, goal, dt float32) float32 {
	const arc = 8 // degrees to either side of the starting heading
	offset := float32(math.Remainder(float64(current-w.startFacing), 360))
	want := float32(math.Remainder(float64(goal-w.startFacing), 360))
	want = max(-arc, min(arc, want))
	step := 45 * min(dt, .05)
	return w.startFacing + offset + max(-step, min(step, want-offset))
}

func (s *scene) openBlade(player *encounter, move movementState) {
	player.blade = nil
	a := s.activeActor()
	if a == nil || a.motion == nil || move != comboFourRight && len(a.weaponBounds[a.weaponSlot]) == 0 || s.groundSkill(move) && a == s.actor {
		return
	}
	clip := strikeClip(move)
	p := a.motion.play
	rate := s.combatClass().meleeRate()
	if a != s.actor || move == chargedStrike || move == thrust || move == thrustRight {
		windows := p.ClipFlagWindows(clip, "HIT_Flag")
		// One continuous active interval covers the whole flurry. Give
		// each pass a separate contact budget, independent of render FPS.
		if a != s.actor && len(windows) == 1 {
			passes := 1
			switch {
			case a.class.id == "swordman" && move == chargedStrike:
				passes = 4
			case a.class.id == "blacksmith" && move == guardSpecial:
				passes = 2
			}
			if passes > 1 {
				start, end := windows[0][0], windows[0][1]
				windows = make([][2]float32, passes)
				for i := range windows {
					windows[i] = [2]float32{start + (end-start)*float32(i)/float32(passes), start + (end-start)*float32(i+1)/float32(passes)}
				}
			}
		}
		link := &player.blade
		for i, span := range windows {
			w := &bladeWindow{move: move, open: span[0], close: span[1], duration: player.playerWait * rate, rate: rate, cut: i + 1, cuts: len(windows)}
			*link = w
			link = &w.next
		}
		return
	}
	start, ok := p.ClipFlagTime(clip, "HIT_Flag", true)
	if move == comboFourRight {
		start, ok = a.motion.comboImpactTime(move)
	}
	if !ok {
		return
	}
	end, ok := p.ClipFlagTime(clip, "HIT_Flag", false)
	if !ok || end <= start {
		end = start + .05
	}
	w := &bladeWindow{move: move, open: start, close: end, duration: player.playerWait * rate, rate: rate}
	if isCombo(move) && s.groundedSwing() {
		w.startFacing = s.facing
		w.cameraYaw = s.yaw
	}
	player.blade = w
}

// Project the striking hand onto the actual tread or slope, rather than
// centring the blast between the raised and lowered hands.
func (s *scene) ninjaBlast(w *bladeWindow) combatSample {
	pose := s.actor.motion.play.PoseAt(comboClip(w.move), float64(w.open))
	origin := s.pos
	if right, ok := pose("R_Hand"); ok {
		hand := s.actor.posePoint(right, s.playerDrawPos(), s.poseFacing())
		probe := rl.NewVector3(hand.X, max(s.pos.Y, hand.Y)+.2, hand.Z)
		if floor := s.level.hitWithin(probe, down, probe.Y-s.pos.Y+maxStepUp); floor.Hit {
			origin = floor.Point
		}
	}
	f := &s.level.combatFX
	f.ninjaBlastPos, f.ninjaBlastLeft = origin, ninjaBlastLife
	s.effects.playAt("npcs/npcsoulcannon/explosion", origin)
	return combatSample{origin: origin, reach: ninjaBlastRadius, window: w}
}

func (d *encounter) currentBlade(previous float32) *bladeWindow {
	w := d.blade
	if w == nil || w.move != d.playerAttack {
		return nil
	}
	from := w.duration - previous*w.rate
	for w.next != nil && from >= w.close {
		w = w.next
		d.blade = w
	}
	return w
}

func (s *scene) bladeStep(d *encounter, previous float32) (combatSample, bool) {
	w := d.currentBlade(previous)
	if w == nil {
		return combatSample{}, false
	}
	start := max(w.open, w.duration-previous*w.rate)
	end := min(w.close, w.duration-d.playerWait*w.rate)
	if start > end {
		return combatSample{}, false
	}
	q := s.weaponSweep(w.move, start, end)
	if len(q.boxes) > 0 && (s.activeActor() != s.actor || isCombo(w.move) && s.groundedSwing() || w.move == guardSpecial || w.cuts > 1 || w.move == thrust || w.move == thrustRight) {
		// A cut can pass above a Nak or between a Golem's legs even at
		// body contact. Allow close frontal targets during the live frames,
		// still testing their posed limbs, cover and the per-swing window.
		q.boxes = append(q.boxes, s.frontBox(1.30, .72, 1.8).boxes...)
	}
	q.window = w
	return q, len(q.boxes) > 0
}

func (s *scene) weaponSweep(move movementState, start, end float32) combatSample {
	a := s.activeActor()
	clip := strikeClip(move)
	placement := placedModel(a.model.Transform, s.playerDrawPos(), s.poseFacing())
	steps := min(8, max(0, int(math.Ceil(float64(end-start)*120))))
	q := combatSample{boxes: make([]contactBox, 0, (steps+1)*len(a.weaponBounds[a.weaponSlot]))}
	for i := 0; i <= steps; i++ {
		t := start + (end-start)*float32(i)/float32(max(1, steps))
		pose := a.motion.play.PoseAt(clip, float64(t))
		if move == thrust && a.class.id == "ninja" {
			for _, part := range a.motion.play.BodyBoxes() {
				if part.Bone == "L_Foot" || part.Bone == "R_Foot" {
					if box, ok := posedBox(part, pose, placement); ok {
						q.boxes = append(q.boxes, box)
					}
				}
			}
		} else {
			q.boxes = a.weaponBoxes(q.boxes, placement, pose)
		}
	}
	return q
}

func (s *scene) meleeSample(move movementState, reach float32) combatSample {
	if move == frontGrip || move == backGrip {
		return s.gripBox()
	}
	a := s.activeActor()
	if a != nil && a.motion != nil && a.motion.play != nil {
		p := a.motion.play
		clip := strikeClip(move)
		at, ok := p.ClipFlagTime(clip, "HIT_Flag", true)
		if !ok {
			at = p.ClipTime(clip) * .3
		}
		q := s.weaponSweep(move, at, at)
		if len(q.boxes) > 0 {
			return q
		}
	}
	return s.frontBox(reach, .85, 1.75)
}

func (s *scene) maulGroundAt(at float32) (ground rl.Vector3, clearance float32, ok bool) {
	a := s.actor
	if len(a.maul.vertices) == 0 {
		return ground, 0, false
	}
	hand, ok := weaponHand(a.class.gear[0].bone, a.motion.play.PoseAt("Swing_Shoot", float64(at)))
	if !ok {
		return ground, 0, false
	}
	placement := placedModel(a.model.Transform, s.playerDrawPos(), s.poseFacing())
	mat := rl.MatrixMultiply(affineMatrix(hand), placement)
	lowest := rl.Vector3{Y: math.MaxFloat32}
	for _, v := range a.maul.vertices {
		if p := rl.Vector3Transform(v, mat); p.Y < lowest.Y {
			lowest = p
		}
	}
	probe := rl.NewVector3(lowest.X, max(lowest.Y, s.pos.Y)+.2, lowest.Z)
	ground = rl.NewVector3(lowest.X, s.pos.Y, lowest.Z)
	if floor := s.level.hitWithin(probe, down, probe.Y-s.pos.Y+2); floor.Hit {
		ground = floor.Point
	}
	return ground, lowest.Y - ground.Y, true
}

func (s *scene) maulContactTime() (float32, bool) {
	windows := s.actor.motion.play.ClipFlagWindows("Swing_Shoot", "HIT_Flag")
	if len(windows) == 0 {
		return 0, false
	}
	span := windows[0]
	steps := max(1, int(math.Ceil(float64(span[1]-span[0])*60)))
	at, lowest := span[0], float32(math.MaxFloat32)
	for i := 0; i <= steps; i++ {
		t := span[0] + (span[1]-span[0])*float32(i)/float32(steps)
		if _, gap, ok := s.maulGroundAt(t); ok && gap < lowest {
			if gap <= 0 {
				return t, true
			}
			at, lowest = t, gap
		}
	}
	return at, lowest < math.MaxFloat32
}

func (s *scene) groundSample(move movementState, remaining float32) combatSample {
	if move == projection {
		s.plantIce(1, iceInterval)
		v := &s.level.combatFX.ice
		var boxes [iceSpikes]contactBox
		for j, p := range v.Point[0] {
			bounds := rl.BoundingBox{Min: rl.NewVector3(-1, -1.8, -.45), Max: rl.NewVector3(1, 1.8, .55)}
			boxes[j] = transformedBox(bounds, placedModel(rl.MatrixIdentity(), p, v.Yaw))
		}
		return combatSample{boxes: boxes[:]}
	}
	center := s.pos
	if m := s.actor.motion; m != nil {
		at := m.play.ClipTime("Swing_Shoot") - remaining*s.combatClass().meleeRate()
		if ground, _, ok := s.maulGroundAt(at); ok {
			center = ground
		}
	}
	return combatSample{origin: center, reach: 3.5}
}

func (s *scene) rememberContact(q combatSample) {
	if s.showHitboxes {
		q.left = sampleTime
		s.level.combatFX.contactSample = q
	}
}

func (d *encounter) enemyStrike(foe *opponent) combatSample {
	r := foe.impactRadius
	aim := rl.Vector3Add(d.aim, rl.Vector3{Y: .7})
	if d.throwingStone || creatureFamily(foe.name) == "golem" {
		return combatSample{origin: aim, reach: r}
	}
	var q combatSample
	if m := d.motion; m != nil && m.play != nil && creatureFamily(foe.name) == "panzer" {
		p := m.play
		at, ok := p.ClipFlagTime(foe.attack, "HIT_Flag", true)
		if !ok {
			at = min(foe.windup, p.ClipTime(foe.attack))
		}
		place := placedModel(d.model.Transform, d.pos, d.facing)
		end, held := p.ClipFlagTime(foe.attack, "HIT_Flag", false)
		if !held || end < at {
			end = at
		}
		for _, part := range p.WeaponBoxes() {
			for i := 0; i < 5; i++ {
				t := at + (end-at)*float32(i)/4
				if box, ok := posedBox(part, p.PoseAt(foe.attack, float64(t)), place); ok {
					q.boxes = append(q.boxes, box)
				}
			}
		}
		if len(q.boxes) > 0 {
			return q
		}
	}
	// The scripted cast locks a patch of ground. Rotate the landing zone
	// along its approach, leaving room to dodge to either side.
	bounds := rl.BoundingBox{Min: rl.NewVector3(-.55*r, -.55, -r), Max: rl.NewVector3(.55*r, .55, r)}
	q.boxes = []contactBox{transformedBox(bounds, placedModel(rl.MatrixIdentity(), aim, d.facing))}
	return q
}

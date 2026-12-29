package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Effective volume for the feet, including the clearance used by warp entry.
func warpTrigger(w rkassets.WorldTeleport) contactBox {
	center := worldPoint(w.Origin)
	center.Y += (w.Height - 1.8) / 2
	r := w.Width/2 + .32
	return alignedBox(center, rl.NewVector3(r, (w.Height+1.8)/2, r))
}

func (q combatSample) draw(tint rl.Color) {
	switch {
	case q.ray:
		rl.DrawLine3D(q.origin, q.end, tint)
		rl.DrawSphere(q.end, .028, tint)
	case len(q.boxes) != 0:
		for _, box := range q.boxes {
			box.draw(tint)
		}
	case q.reach > 0:
		rl.DrawSphereWires(q.origin, q.reach, 8, 24, tint)
	}
}

type debugTrace struct {
	from, to     rl.Vector3
	radius, left float32
}

type confirmedContact struct {
	part contactBox
	left float32
}

func (f *combatEffects) confirmPart(part contactBox) {
	f.confirmed = append(f.confirmed, confirmedContact{part, sampleTime})
}

func (s *scene) traceContact(from, to rl.Vector3, radius float32) {
	if s.showHitboxes {
		f := &s.level.combatFX
		f.debugTraces = append(f.debugTraces, debugTrace{from, to, radius, sampleTime})
	}
}

func (s *scene) drawHitboxes() {
	// Wireframes inside skinned surfaces should remain legible. Flush both
	// sides of the state change so ordinary scenery retains its depth test.
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	defer func() { rl.DrawRenderBatchActive(); rl.EnableDepthTest() }()
	for _, b := range s.playerBoxes() {
		b.draw(rl.Lime)
	}
	// Pickups and warp pads test the foot origin, even in an airborne pose.
	rl.DrawSphere(s.pos, .035, rl.Violet)
	if s.level.practiceFloor {
		rl.DrawCircle3D(rl.Vector3Add(s.pos, rl.Vector3Scale(up, .015)), s.heroBody().radius, rl.Vector3{X: 1}, 90, rl.DarkGreen)
	}
	a := s.activeActor()
	if a.motion != nil && a.motion.play != nil {
		for _, weapon := range a.weaponBoxes(nil, placedModel(a.model.Transform, s.playerDrawPos(), s.poseFacing()), a.motion.play.BonePose) {
			weapon.draw(rl.Gold)
		}
	}
	if a == s.actor && a.gear() != nil && a.gear().ranged && s.ballisticWeapon() == "" {
		from, dir := s.shotRay()
		_, dist := s.firstShotContact(from, dir, s.shotRange())
		rl.DrawLine3D(from, rl.Vector3Add(from, rl.Vector3Scale(dir, dist)), rl.Gold)
	}
	drawCreature := func(e *encounter, tint rl.Color) {
		if e.enemyHP <= 0 {
			return
		}
		if s.level.practiceFloor {
			rl.DrawCircle3D(rl.Vector3Add(e.pos, rl.Vector3Scale(up, .015)), e.movementBody().radius, rl.Vector3{X: 1}, 90, rl.DarkBlue)
		}
		for _, b := range e.bodyBoxes() {
			b.draw(tint)
		}
		if m := e.motion; m != nil && m.play != nil && len(m.play.WeaponBoxes()) > 0 {
			joint := m.play.BonePose
			if e.bodyClip != "" {
				joint = m.play.PoseAt(e.bodyClip, e.bodyTime)
			}
			for _, part := range m.play.WeaponBoxes() {
				if b, ok := posedBox(part, joint, placedModel(e.model.Transform, e.pos, e.facing)); ok {
					b.draw(rl.Gold)
				}
			}
		}
		if (e.attackWindup > 0 || e.dangerLeft > 0) && !e.blockedMissile() {
			e.danger.draw(rl.Red)
		}
	}
	drawPickups := func(p *pickupProgress) {
		for _, item := range p.placements {
			if !item.collected {
				item.triggerBox().draw(rl.Violet)
			}
		}
	}
	drawPickups(s.level.activeItems())
	if m := s.level.waves; m != nil {
		for i := range m.enemies {
			c := &m.enemies[i]
			tint := rl.SkyBlue
			if c.friendly {
				tint = rl.Green
			}
			drawCreature(&c.encounter, tint)
		}
		drawPickups(&m.heals.pickupProgress)
		drawPickups(&m.chargers.pickupProgress)
		for _, w := range s.level.teleports {
			m.portalTrigger(w).draw(rl.Violet)
		}
		if e, ok := s.locateMarker(); ok && !m.finished {
			rl.DrawSphereWires(worldPoint(e.Position), e.Radius, 8, 24, rl.Violet)
		}
	} else if d := &s.level.duel; d.active {
		drawCreature(d, rl.SkyBlue)
	}
	if m := s.level.tower; m != nil && m.phase == towerSearch {
		r := m.data.Rooms[m.room]
		rl.DrawSphereWires(worldPoint(r.Gate), r.Radius, 8, 24, rl.Violet)
	}
	f := &s.level.combatFX
	for _, t := range f.chaosTraces {
		rl.DrawLine3D(t.start, t.end, rl.Orange)
	}
	for _, t := range f.debugTraces {
		if t.radius > 0 {
			rl.DrawSphereWires(t.to, t.radius, 8, 24, rl.Orange)
		} else {
			rl.DrawLine3D(t.from, t.to, rl.Orange)
		}
	}
	if f.contactSample.left > 0 {
		f.contactSample.draw(rl.Orange)
	}
	for _, c := range f.confirmed {
		c.part.draw(rl.White)
	}
}

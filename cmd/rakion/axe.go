package main

import (
	"math"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Local flight parameters. Preview and combat sweep the same parabola in
// short segments; combat checks the current enemies, not the ones at release.
const flightTick float32 = 1. / 60
const flightGravity = 14

// PR_Axe lies flat in XZ, with the head towards +X. Turn it in the
// blade's own plane and stand that plane upright along the flight path.
func axeRotation(pivot rl.Vector3, age, pitch float32) rl.Matrix {
	center := rl.MatrixTranslate(-pivot.X, -pivot.Y, -pivot.Z)
	tumble := rl.MatrixMultiply(center, rl.MatrixRotateY(-5*math.Pi*age))
	upright := rl.MatrixMultiply(tumble, rl.MatrixRotateZ(-math.Pi/2))
	// A slight off-axis turn exposes the bevel to the throwing player.
	lean := rl.MatrixRotateY(.32 + .12*float32(math.Sin(float64(age)*9)))
	return rl.MatrixMultiply(rl.MatrixMultiply(upright, lean), rl.MatrixRotateX(pitch))
}

// In the embedded pose local +X (head) and +Z (one cutting edge) point
// into the surface equally. Find the first real vertex to touch it.
func axeBitePoint(model rl.Model) rl.Vector3 {
	var bite rl.Vector3
	best := float32(-math.MaxFloat32)
	for _, mesh := range model.GetMeshes() {
		vertices := unsafe.Slice(mesh.Vertices, int(mesh.VertexCount)*3)
		for i := 0; i < len(vertices); i += 3 {
			p := rl.NewVector3(vertices[i], vertices[i+1], vertices[i+2])
			if depth := p.X + p.Z; depth > best {
				best, bite = depth, p
			}
		}
	}
	return bite
}

type ballisticFlight struct {
	pos, velocity  rl.Vector3
	normal         rl.Vector3
	age, remainder float32
	weapon         string
	strength       int
	shooter        *playerClass
}

func (a ballisticFlight) trail() projectileTrail {
	return projectileTrail{weapon: a.weapon, pos: a.pos, velocity: a.velocity, age: a.age}
}

func (s *scene) ballisticWeapon() string {
	a := s.activeActor()
	if a != nil && a == s.actor && a.gear() != nil {
		name := a.gear().clipPrefix
		if name == "Axe" || name == "Bow" {
			return name
		}
	}
	return ""
}

func (s *scene) newBallisticFlight(weapon string) ballisticFlight {
	pos, dir := s.shotRay()
	if weapon == "Bow" {
		tension := s.level.duel.bowHeld / bowDrawTime
		v := rl.Vector3Scale(dir, arrowSpeed(tension))
		if g := s.actor; g.motion != nil && (g.arrow.MeshCount != 0 || g.integratedWeapon && len(g.weaponBounds[1]) > 0) {
			// Start at the bow, along the player's free aim. Do not
			// steer the arrow towards a creature under the crosshair.
			grip, _ := g.motion.play.BonePose("L_Weapon")
			local := rl.NewVector3(grip[0][3], grip[1][3], grip[2][3])
			heading := float32(s.yaw)
			if g.motion.hasPoseYaw {
				heading = g.motion.poseYaw * rl.Deg2rad
			}
			start := rl.Vector3Add(s.playerDrawPos(), rl.Vector3RotateByAxisAngle(local, up, heading))
			offset := rl.Vector3Subtract(start, pos)
			if !s.level.hitWithin(pos, rl.Vector3Normalize(offset), rl.Vector3Length(offset)).Hit {
				pos = start
			}
		}
		return ballisticFlight{weapon: weapon, pos: pos, velocity: v, strength: 30 + int(15*tension+.5), shooter: s.combatClass()}
	}
	v := rl.Vector3Scale(dir, 18)
	v.Y += 4
	return ballisticFlight{weapon: weapon, pos: pos, velocity: v, strength: 25, shooter: s.combatClass()}
}

func arrowSpeed(tension float32) float32 { return 9 + 66*tension*tension }

func (a *ballisticFlight) tick(s *scene) (*encounter, bool) {
	if a.weapon == "Bow" {
		a.velocity = rl.Vector3Scale(a.velocity, 1-.30*flightTick)
	}
	displacement := rl.Vector3Scale(a.velocity, flightTick)
	displacement.Y -= .5 * flightGravity * flightTick * flightTick
	a.velocity.Y -= flightGravity * flightTick
	a.age += flightTick
	dir := rl.Vector3Normalize(displacement)
	step := rl.Vector3Length(displacement)
	end := step
	wall := s.level.hitWithin(a.pos, dir, end)
	if wall.Hit {
		end = wall.Distance
	}
	var target *encounter
	s.hostiles(func(e *encounter) {
		if dist, hit := shotBodyDistance(e, a.pos, dir); hit && dist < end {
			target, end = e, dist
		}
	})
	a.pos = rl.Vector3Add(a.pos, rl.Vector3Scale(dir, end))
	if wall.Hit && target == nil {
		a.normal = wall.Normal
	}
	if end < step {
		// The collision can be partway through the tick. Reconstruct the
		// fading trail from that instant, not from beyond the collider.
		unused := flightTick * (1 - end/step)
		a.age -= unused
		a.velocity.Y += flightGravity * unused
	}
	return target, target != nil || wall.Hit || a.age >= 4
}

func (s *scene) stepBallistics(dt float32) map[*encounter]int {
	f := &s.level.combatFX
	flying := f.ballistics[:0]
	var hits map[*encounter]int
	for _, shot := range f.ballistics {
		shot.remainder += dt
		done := false
		for shot.remainder >= flightTick && !done {
			shot.remainder -= flightTick
			var target *encounter
			from := shot.pos
			target, done = shot.tick(s)
			s.traceContact(from, shot.pos, 0)
			if target != nil {
				if shot.weapon == "Bow" {
					// A grazing arrow may reach a limb behind the body's
					// centre. Guard the incoming direction even on the last
					// centimetres of a slow shot.
					if target.guardsFrom(rl.Vector3Subtract(target.pos, shot.velocity)) {
						s.contactAt(shot.pos, true)
						continue
					}
					if target.motion != nil && !target.knockedDown && target.heldLeft <= 0 {
						if struck := target.reactionName("Struck_Range"); struck != "" {
							target.reactionClip, target.reactionTime = struck, 0
						}
					}
				}
				if hits == nil {
					hits = make(map[*encounter]int)
				}
				hits[target] += shot.shooter.hitDamage(shot.strength, attacking, target.foe())
			}
		}
		if !done {
			flying = append(flying, shot)
		} else {
			trail := shot.trail()
			trail.after = shot.remainder
			f.finishProjectile(trail, shot.normal)
		}
	}
	f.ballistics = flying
	return hits
}

func (s *scene) applyBallisticDamage(e *encounter, damage int) {
	if damage > 0 {
		e.enemyHP = max(0, e.enemyHP-damage)
		s.contactFX(e.pos, false)
	}
}

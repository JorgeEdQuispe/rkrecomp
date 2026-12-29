package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const weaponRestTime float32 = 3

type spentWeapon struct {
	weapon           string
	pos, dir, normal rl.Vector3
	left, fallSpeed  float32
	spinAge          float32
}

func (f *combatEffects) finishProjectile(trail projectileTrail, normal rl.Vector3) {
	f.fadingTrails = append(f.fadingTrails, trail)
	dir := rl.Vector3Normalize(trail.velocity)
	if rl.Vector3DotProduct(normal, dir) > 0 {
		normal = rl.Vector3Negate(normal)
	}
	f.spent = append(f.spent, spentWeapon{weapon: trail.weapon, pos: trail.pos,
		dir: dir, normal: normal, left: weaponRestTime, spinAge: trail.age})
}

func (w *spentWeapon) step(level *geometry, dt float32) bool {
	w.left -= dt
	if w.normal == (rl.Vector3{}) {
		w.spinAge += dt
		// A ranged hit or the end of the aiming ray can be in midair.
		// Drop the spent model without hitting the creature a second time.
		fall := (w.fallSpeed + .5*flightGravity*dt) * dt
		w.fallSpeed += flightGravity * dt
		if hit := level.hitWithin(w.pos, down, fall); hit.Hit {
			w.pos, w.normal, w.left = hit.Point, hit.Normal, weaponRestTime
			if w.weapon == "Bow" || w.weapon == "Dagger" {
				w.dir = rl.Vector3Normalize(rl.Vector3Add(w.dir, rl.Vector3Scale(down, w.fallSpeed)))
			}
			if w.normal.Y < 0 {
				w.normal = rl.Vector3Negate(w.normal)
			}
		} else {
			w.pos.Y -= fall
		}
	}
	return w.left > 0
}

func (w spentWeapon) embeddedBlade(bite rl.Vector3) rl.Matrix {
	// Let an axe handle hang down a wall or lean back towards its
	// thrower on a floor. Use the incoming angle for a throwing star.
	tangent := down
	if w.weapon == "Shuriken" {
		tangent = w.dir
	} else if abs32(w.normal.Y) > .7 {
		tangent = rl.Vector3Negate(w.dir)
	}
	tangent = rl.Vector3Subtract(tangent, rl.Vector3Scale(w.normal, rl.Vector3DotProduct(tangent, w.normal)))
	if rl.Vector3LengthSqr(tangent) < .0001 {
		tangent = rl.Vector3Perpendicular(w.normal)
	}
	tangent = rl.Vector3Normalize(tangent)
	x := rl.Vector3Scale(rl.Vector3Add(w.normal, tangent), -1/math.Sqrt2)
	z := rl.Vector3Scale(rl.Vector3Subtract(tangent, w.normal), 1/math.Sqrt2)
	if w.weapon == "Shuriken" {
		// Cant one point into the surface so the exposed blades have
		// a visible profile even when viewed along the shot direction.
		x = rl.Vector3CrossProduct(w.normal, tangent)
		z = rl.Vector3Normalize(rl.Vector3Subtract(rl.Vector3Scale(tangent, .4), w.normal))
	}
	y := rl.Vector3CrossProduct(z, x)
	pose := affineMatrix([3][4]float32{{x.X, y.X, z.X, 0}, {x.Y, y.Y, z.Y, 0}, {x.Z, y.Z, z.Z, 0}})
	return rl.MatrixMultiply(rl.MatrixTranslate(-bite.X, -bite.Y, -bite.Z), pose)
}

func (w spentWeapon) draw(s *scene) {
	model := s.actor.projectile
	if model.MeshCount == 0 || s.actor.class.gear[1].clipPrefix != w.weapon {
		return
	}
	scale := float32(1)
	if w.weapon == "Shuriken" {
		scale = 1.5
	}
	pos := rl.Vector3Add(w.pos, rl.Vector3Scale(w.normal, .035))
	if (w.weapon == "Axe" || w.weapon == "Shuriken") && w.normal != (rl.Vector3{}) {
		model.Transform = w.embeddedBlade(s.actor.projectileBite)
		depth := float32(.035)
		if w.weapon == "Shuriken" {
			depth = s.actor.projectileBite.Z * scale * .22
		}
		pos = rl.Vector3Subtract(w.pos, rl.Vector3Scale(w.normal, depth))
	} else if w.weapon == "Axe" {
		model.Transform = rl.MatrixMultiply(axeRotation(s.actor.axePivot, w.spinAge, 0), rl.MatrixRotateY(facingDirection(w.dir)*rl.Deg2rad))
	} else if w.weapon == "Bow" || w.weapon == "Dagger" {
		// Keep the incoming tangent on floors, slopes and walls alike.
		// Sink only the point; a grazing shot must not be flattened.
		tip := s.actor.projectileBite
		pitch := float32(math.Asin(float64(max(-1, min(1, w.dir.Y)))))
		orientation := rl.MatrixMultiply(rl.MatrixRotateX(pitch), rl.MatrixRotateY(facingDirection(w.dir)*rl.Deg2rad))
		model.Transform = rl.MatrixMultiply(rl.MatrixTranslate(-tip.X, -tip.Y, -tip.Z), orientation)
		pos = w.pos
		if w.normal != (rl.Vector3{}) {
			pos = rl.Vector3Add(pos, rl.Vector3Scale(w.dir, -.10*tip.Z))
		}
	} else {
		model.Transform = rl.QuaternionToMatrix(rl.QuaternionFromVector3ToVector3(rl.NewVector3(0, 0, -1), w.dir))
	}
	opacity := min(1, w.left/.35)
	tint := rl.White
	if opacity < 1 {
		rl.DisableDepthMask()
		defer rl.EnableDepthMask()
		if s.lights != nil {
			s.lights.scalar(s.lights.projectileFade, 1-opacity)
			defer s.lights.scalar(s.lights.projectileFade, 0)
		} else {
			tint = rl.Fade(tint, opacity)
		}
	}
	drawBM(model, pos, up, 0, rl.NewVector3(scale, scale, scale), tint)
}

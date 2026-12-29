package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// These are visual switches. A pulse can occur well before or after the
// last HIT_Flag, including on a miss. It never creates a combat contact.
type weaponSignals struct{ flame, thunder, spark, chi bool }

func (a *actorMotion) weaponSignals() weaponSignals {
	if a == nil || a.play == nil {
		return weaponSignals{}
	}
	return weaponSignals{
		flame:   a.play.FlagActive("FLAME_Flag", a.time),
		thunder: a.play.FlagActive("THUNDER_Flag", a.time),
		spark:   a.play.FlagActive("SPARK_Flag", a.time),
		chi:     a.play.FlagActive("CHI_Flag", a.time),
	}
}

type ember struct {
	pos, velocity rl.Vector3
	age           float32
}

type weaponEffects struct {
	flags        weaponSignals
	grip, tip    rl.Vector3
	embers       [16]ember
	count, burst int
	wait, phase  float32
}

const emberLife = .22

func (fx *weaponEffects) advance(dt float32) {
	n := 0
	for _, e := range fx.embers[:fx.count] {
		e.age += dt
		if e.age >= emberLife {
			continue
		}
		e.pos = rl.Vector3Add(e.pos, rl.Vector3Scale(e.velocity, dt))
		e.pos.Y -= 4.9 * dt * dt
		e.velocity.Y -= 9.8 * dt
		fx.embers[n] = e
		n++
	}
	fx.count = n
	fx.wait -= dt
}

// Emit in simulation time. All cameras see the same falling sparks, including
// after a freeze or a seek in the movement viewer.
func (fx *weaponEffects) emit() {
	for j := 0; j < 4 && fx.count < len(fx.embers); j++ {
		i := fx.burst*4 + j
		sin, cos := math.Sincos(float64(i) * 2.4)
		v := rl.NewVector3(1.3*float32(sin), .6+.23*float32(i%7), 1.3*float32(cos))
		from := rl.Vector3Lerp(fx.grip, fx.tip, .54+.09*float32(i%6))
		fx.embers[fx.count] = ember{pos: from, velocity: v}
		fx.count++
	}
	fx.burst++
	fx.wait = .082
}

func (s *scene) sampleWeaponEffects(a *geometry, dt float32) {
	fx := &s.level.combatFX.weapon
	if fx.count > 0 {
		fx.advance(dt)
	}
	prev := fx.flags
	fx.flags = weaponSignals{}
	if a == nil || a.class == nil || a.motion == nil {
		return
	}
	flags := a.motion.weaponSignals()
	if flags == (weaponSignals{}) {
		return
	}
	slot := a.weaponSlot
	grip, ok := a.weaponPose(slot)
	if !ok || !a.weaponInHand(slot) {
		return
	}
	mat := rl.MatrixMultiply(affineMatrix(grip), placedModel(a.model.Transform, s.playerDrawPos(), s.poseFacing()))
	inner, outer := rl.Vector3Scale(a.weaponTip[slot], .12), a.weaponTip[slot]
	if a.integratedWeapon {
		// The transformed mage's hands are part of the body mesh.
		inner, outer = rl.Vector3{}, rl.Vector3{Y: .10}
	} else if a.weapons[slot].MeshCount == 0 || outer == (rl.Vector3{}) {
		return
	}
	fx.grip, fx.tip = rl.Vector3Transform(inner, mat), rl.Vector3Transform(outer, mat)
	fx.flags, fx.phase = flags, float32(a.motion.time)
	if flags.spark && (!prev.spark || fx.wait <= 0) {
		fx.emit()
	}
}

// Follow both ends of the weapon in 3D. A slice of the original thunder
// texture moves along the steel while its width faces the current camera.
func drawWeaponArc(camera rl.Camera3D, tex rl.Texture2D, grip, tip rl.Vector3, phase float32) {
	if tex.ID == 0 {
		return
	}
	line := rl.Vector3Subtract(tip, grip)
	side := rl.Vector3CrossProduct(line, rl.Vector3Subtract(camera.Position, grip))
	if rl.Vector3LengthSqr(side) < .00001 {
		return
	}
	side = rl.Vector3Normalize(side)
	length := min(1.9, rl.Vector3Length(line))
	width := (.14 + .11*length) * .5
	rl.SetTexture(tex.ID)
	rl.Begin(rl.Quads)
	rl.Color4ub(205, 230, 255, 206)
	for i := 0; i < 6; i++ {
		for _, corner := range [...]struct {
			di   int
			side float32
		}{{0, -1}, {1, -1}, {1, 1}, {0, 1}} {
			t := float32(i+corner.di) / 6
			amp := 4 * t * (1 - t)
			drift := float32(math.Sin(9*float64(t)+float64(phase)*27)) * .045 * amp
			offset := drift + width*corner.side*(.36+.64*amp)
			p := rl.Vector3Add(rl.Vector3Lerp(grip, tip, t), rl.Vector3Scale(side, offset))
			uv := .5 + .19*float32(math.Sin(float64(phase)*21)) + (t-.5)*.60
			rl.TexCoord2f(.5+.5*corner.side, uv)
			rl.Vertex3f(p.X, p.Y, p.Z)
		}
	}
	rl.End()
	rl.SetTexture(0)
}

func (s *scene) drawWeaponEffects(camera rl.Camera3D, charge float32) {
	fx := &s.level.combatFX.weapon
	if fx.flags == (weaponSignals{}) && fx.count == 0 {
		return
	}
	s.actor.loadSpellTextures()
	tex := &s.actor.spellTextures
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAdditive)
	if fx.flags.thunder {
		drawWeaponArc(camera, tex[thunderTexture], fx.grip, fx.tip, fx.phase)
	}
	if fx.flags.chi && tex[energyTexture].ID != 0 {
		size := .46 + .08*float32(math.Sin(float64(fx.phase)*16))
		rl.DrawBillboard(camera, tex[energyTexture], fx.tip, size, rl.Fade(rl.White, .79))
	}
	if fx.flags.flame && charge <= 0 {
		// A full charged attack already has a fire trail. Short flame
		// windows on other attacks need only a few tongues near the tip.
		for j := 0; j < 3; j++ {
			at := rl.Vector3Lerp(fx.grip, fx.tip, 1-float32(j)*.17)
			at.Y += .082
			drawFireFrame(camera, tex[chargeFireTexture], at, rl.NewVector2(.26, .36), int(fx.phase/.06)+7*j, rl.Fade(rl.White, .59))
		}
	}
	if tex[sparkTexture].ID != 0 {
		for _, e := range fx.embers[:fx.count] {
			life := 1 - e.age/emberLife
			rl.DrawBillboard(camera, tex[sparkTexture], e.pos, .055+.12*life, rl.Fade(rl.White, life))
		}
	}
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

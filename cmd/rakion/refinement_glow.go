package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Identify the fitted piece by the SMC, not its dye or a shared head texture.
// Weapons are separate models. Hair and the unarmoured face do not glow.
func garmentSlot(smc, texture string) int {
	_, path, ok := strings.Cut(smc, "/standard/")
	if ok {
		switch {
		case strings.HasPrefix(path, "02_helmet/"):
			return rkassets.Helmet
		case strings.HasPrefix(path, "03_shoulder/"):
			return rkassets.Shoulders
		case strings.HasPrefix(path, "04_forearm/"):
			return rkassets.Bracers
		case strings.HasPrefix(path, "01_body/") && !strings.HasSuffix(texture, "_head.tex") && !strings.HasSuffix(path, "/hair.smc"):
			return rkassets.BodyArmor
		}
	}
	return -1
}

// A narrow bright edge and a soft fringe on each animated mesh share
// occlusion, charge and camera fade as the blade. No second shadow caster.
func (l *sceneLights) drawRefinement(actor *geometry, pos rl.Vector3, facing float32, seconds float64, tiers [rkassets.ArmorSlots]int, aura chaosAuraMode) {
	if actor.motion == nil || aura == auraTransformed {
		return
	}
	phase := float32(math.Mod(seconds*2.15, 2*math.Pi))
	rl.DisableDepthMask()
	rl.SetShaderValue(l.shader, l.auraStrength, []float32{.86}, rl.ShaderUniformFloat)
	model := reliefDrawView(actor.model, true)
	ids, meshes, mats := meshMaterialIDs(model), model.GetMeshes(), model.GetMaterials()
	scale := rl.NewVector3(1, 1, 1)
	for _, layer := range [...]struct{ weight, width, offset float32 }{{.26, 1.12, .45}, {.83, .54, -.40}} {
		last := 0
		apply := func(level int) {
			if level == last {
				return
			}
			last = level
			rgb := [4]float32{1, .79, .16, 0}
			if level > 4 {
				rgb = [4]float32{.16, 1, .48, 0}
			}
			rl.SetShaderValue(l.shader, l.auraTint, rgb[:], rl.ShaderUniformVec4)
			rl.SetShaderValue(l.shader, l.aura, []float32{layer.weight * (.85 + .03*float32(level)), layer.width * (.023 + .002*float32(level)), phase, layer.offset}, rl.ShaderUniformVec4)
		}
		for i, id := range ids {
			slot := actor.motion.garmentSlots[id]
			if slot < 0 || tiers[slot] == 0 || rkassets.AlphaMode(mats[id].Params[0]).Blended() {
				continue
			}
			apply(tiers[slot])
			part := model
			part.Meshes, part.MeshMaterial, part.MeshCount = &meshes[i], &ids[i], 1
			drawBMGroup(part, mats[id], pos, up, facing, scale, rl.White)
		}
		for slot, weapon := range actor.weapons {
			level := tiers[rkassets.PrimarySkin+slot]
			if level == 0 || weapon.MeshCount == 0 {
				continue
			}
			pose, ok := actor.weaponPose(slot)
			if !ok {
				continue
			}
			apply(level)
			weapon.Transform = rl.MatrixMultiply(affineMatrix(pose), actor.model.Transform)
			drawBMPass(reliefDrawView(weapon, true), pos, up, facing, scale, rl.White, false)
		}
	}
	rl.EnableDepthMask()
	rl.SetShaderValue(l.shader, l.aura, []float32{0, 0, 0, 0}, rl.ShaderUniformVec4)
	if aura != auraOff {
		l.setActorAura(actor, pos, facing, aura)
	}
}

// A split-screen guest carries the tiers from their own profile. All
// fighters use the same shader, so charge and Chaos must give the host
// its light colour, emission strength and fire positions back afterwards.
func (s *scene) drawFighter(host *scene, actor *geometry, pos rl.Vector3, facing float32, camera rl.Camera3D, fade, power float32, aura chaosAuraMode) {
	if actor.hidesForStrike() || fade >= 1 {
		return
	}
	l := s.lights
	if l == nil {
		if fade < .5 {
			actor.drawActor(pos, facing)
		}
		return
	}
	if fade <= 1.0/32 {
		fade = 0 // Below the first sample of the Bayer pattern.
	}
	if fade > 0 {
		l.scalar(l.cameraFade, fade)
		defer l.scalar(l.cameraFade, 0)
	}
	refined := s.level != nil && actor == s.actor && s.level.gearTiers != [rkassets.ArmorSlots]int{}
	if s != host && (aura != auraOff || refined || power > 0) {
		defer func() {
			hero := host.activeActor()
			l.setActorAura(hero, host.playerDrawPos(), host.poseFacing(), host.chaosAuraFor(hero))
		}()
	}
	if refined {
		l.drawRefinement(actor, pos, facing, rl.GetTime(), s.level.gearTiers, aura)
	}
	if power > 0 {
		l.drawChargingWeapon(actor, pos, facing, rl.GetTime(), power)
	}
	if aura != auraOff {
		if s != host || power > 0 {
			l.setActorAura(actor, pos, facing, aura)
		}
		l.drawChaosActor(actor, pos, facing, rl.GetTime(), camera, aura)
	} else if fade > 0 && l.depthFunc != nil && l.fighterDepth.shader.ID != 0 && l.fighter.shader.ID != 0 {
		if fade <= 31.0/32 {
			actor.eachActorModel(func(m rl.Model) { l.drawMaskedFighter(m, pos, facing) })
		}
	} else if fade == 0 && l.fighter.shader.ID != 0 {
		l.drawSolidFighter(actor, pos, facing)
	} else {
		actor.drawActor(pos, facing)
	}
}

// The unmasked colour pass can reject occluded pixels early. Leave
// cutout hair, transparent trim, shadows, fading and Chaos on the full
// program. The same mesh can be a shadow caster on the very next view.
func (l *sceneLights) drawSolidFighter(actor *geometry, pos rl.Vector3, facing float32) {
	scale := rl.NewVector3(1, 1, 1)
	actor.eachActorModel(func(model rl.Model) {
		mats := model.GetMaterials()
		l.useSolidMaterials(mats)
		drawBM(model, pos, up, facing, scale, rl.White)
		l.restoreFighter(mats)
	})
}

func (l *sceneLights) useSolidMaterials(mats []rl.Material) {
	for i := range mats {
		m := &mats[i]
		if m.Shader.ID == l.shader.ID && m.Params[3] >= 0 && rkassets.AlphaMode(m.Params[0]) == rkassets.Opaque && m.GetMap(rl.MapAlbedo).Color.A >= 3 {
			l.fighter.assign(m)
		}
	}
}

func (l *sceneLights) restoreFighter(mats []rl.Material) {
	for i := range mats {
		if mats[i].Shader.ID == l.fighter.shader.ID {
			l.restoreSurface(&mats[i])
		}
	}
}

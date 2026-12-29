package main

import (
	"log"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type cellArt struct {
	model rl.Model
	tip   float32
}

// Model ownership belongs to the map so that a wave of identical creatures
// uses one mesh, including reinforcements and later summons.
var cellAssets = [cellMissiles]struct {
	path  string
	tint  rl.Color
	scale float32
}{
	cellPoison: {"", rl.NewColor(136, 239, 81, 255), .095},
	cellBolt:   {"npc/crossbow/weapon/arrow", rl.NewColor(231, 215, 159, 255), 1},
	cellArrow:  {"npc/longbow/weapon/pr_arrow", rl.NewColor(227, 186, 125, 255), 1},
	cellFire:   {"npc/blazer/weapon/fireball/fireball", rl.NewColor(255, 137, 46, 255), .37},
	cellStone:  {"npc/golem/weapon/stone/throwstone", rl.NewColor(195, 150, 103, 255), .52},
	cellBreath: {"npc/dragon/weapon/fireball/fireball", rl.NewColor(255, 90, 32, 255), .5},
	cellShell:  {"effects/soulcannon/shell/shell", rl.NewColor(251, 168, 107, 255), 1},
	cellIce:    {"npc/icewind/icewind/icewind_bullet/icebullet", rl.NewColor(122, 208, 255, 255), .42},
}

func (g *geometry) prepareCellArt(name string, shader rl.Shader) {
	k := creatureMissile(name)
	part := cellAssets[k].path
	if part == "" || g.enemyPack == "" || g.cellArt[k] != nil {
		return
	}
	art := &cellArt{}
	g.cellArt[k] = art
	m, _, err := importCostume(g.enemyPack, "modelssv/"+part+".smc")
	if err != nil {
		log.Printf("Proyectil de %s: %v", name, err)
		return
	}
	g.filter.filterModel(m, "")
	setModelShader(m, shader)
	art.model = m
	if k == cellBolt || k == cellArrow {
		art.tip = -rl.GetModelBoundingBox(m).Min.Z
	}
}

func (s *scene) drawCellAttacks(camera rl.Camera3D) {
	if m := s.level.waves; m != nil {
		if m.crowd != nil {
			for _, i := range m.crowd.full {
				s.drawCellStrike(camera, &m.enemies[i].encounter)
			}
			return
		}
		for i := range m.enemies {
			s.drawCellStrike(camera, &m.enemies[i].encounter)
		}
	} else if s.level.duel.active {
		s.drawCellStrike(camera, &s.level.duel)
	}
}

func (s *scene) drawCellStrike(camera rl.Camera3D, d *encounter) {
	c := d.cellStrike
	if c == nil || c.kind == cellMelee || d.enemyHP <= 0 || d.heldLeft > 0 || d.stunLeft > 0 || d.knockedDown || d.reactionClip != "" || d.dropRemaining > 0 {
		return
	}
	if rl.Vector3DistanceSqr(camera.Position, d.pos) > 50*50 {
		return
	}
	spec := cellAssets[c.kind]
	if c.landed || c.blocked {
		if d.dangerLeft > 0 {
			t := 1 - d.dangerLeft/sampleTime
			radius := float32(.8)
			if c.kind == cellStone || c.kind == cellBreath {
				radius = 1.5
			}
			if c.kind == cellBolt || c.kind == cellArrow {
				radius = .28
			}
			if s.lights != nil {
				rl.BeginBlendMode(rl.BlendAdditive)
				rl.DrawBillboard(camera, s.lights.glowTexture(), c.target, radius*(1+2*t), rl.Fade(spec.tint, 1-t))
				rl.EndBlendMode()
			}
		}
		return
	}
	if d.attackWindup <= 0 {
		return
	}
	if !c.launched {
		if c.kind == cellFire || c.kind == cellIce || c.kind == cellBreath {
			age := c.duration - d.attackWindup
			if s.lights != nil && age > 0 {
				t := age / c.release
				at := c.start
				if c.kind == cellFire {
					joint := d.motion.play.PoseAt(c.clip, float64(c.time(d.attackWindup)))
					if p, ok := joint("R_Weapon"); ok {
						at = rl.Vector3Transform(rl.NewVector3(p[0][3], p[1][3], p[2][3]), placedModel(d.model.Transform, d.pos, d.facing))
					}
				}
				rl.BeginBlendMode(rl.BlendAdditive)
				rl.DrawBillboard(camera, s.lights.glowTexture(), at, .2+t*.82, rl.Fade(spec.tint, t))
				rl.EndBlendMode()
			}
		}
		return
	}
	t := c.phase(d.attackWindup)
	if t < 0 {
		return
	}
	s.drawCellProjectile(camera, c, t, 0)
	if c.kind == cellBolt {
		// The second arrow leaves after the second trigger, converging
		// with the first as one volley on the original locked spot.
		delay := c.second
		if delay > 0 && t >= delay {
			s.drawCellProjectile(camera, c, (t-delay)/(1-delay), .145)
		}
	}
}

func (s *scene) drawCellProjectile(camera rl.Camera3D, c *cellStrike, t, lateral float32) {
	spec := cellAssets[c.kind]
	delta := rl.Vector3Subtract(c.target, c.start)
	delta.Y += 4 * c.arc * (1 - 2*t)
	if rl.Vector3LengthSqr(delta) < .0001 {
		return
	}
	dir := rl.Vector3Normalize(delta)
	shift := rl.Vector3Scale(rl.Vector3CrossProduct(dir, up), lateral*(1-t))
	pos := rl.Vector3Add(c.point(t), shift)
	if art := s.level.cellArt[c.kind]; art != nil && art.model.MeshCount > 0 {
		model := art.model
		pitch := float32(math.Asin(float64(max(-1, min(1, dir.Y)))))
		model.Transform = rl.MatrixRotateX(pitch)
		if c.kind == cellStone {
			model.Transform = rl.MatrixMultiply(rl.MatrixRotateZ(t*4), rl.MatrixRotateX(pitch-3*t))
		}
		center := rl.Vector3Subtract(pos, rl.Vector3Scale(dir, min(art.tip, rl.Vector3Distance(c.start, pos))))
		drawBM(model, center, up, facingDirection(dir), rl.NewVector3(spec.scale, spec.scale, spec.scale), rl.White)
	} else {
		rl.DrawSphereEx(pos, .095, 5, 8, spec.tint)
	}
	if c.kind == cellStone {
		return
	}
	flight := c.duration - c.release
	trail := projectileTrail{pos: pos, velocity: rl.Vector3Scale(delta, 1/flight), age: t * flight}
	trail.draw(camera, s.lights, spec.tint)
	if s.lights == nil || c.kind == cellArrow || c.kind == cellBolt {
		return
	}
	size := float32(.56)
	if c.kind == cellFire || c.kind == cellBreath || c.kind == cellIce {
		size = 1.15
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	tex := s.lights.glowTexture()
	rl.DrawBillboard(camera, tex, pos, size, rl.Fade(spec.tint, .88))
	rl.DrawBillboard(camera, tex, pos, .32*size, rl.Fade(rl.White, .82))
	for j := 1; j <= 7; j++ {
		lag := float32(j) / 8
		if lag > t && c.kind == cellBreath {
			break
		}
		at := c.point(max(0, t-.32*lag))
		if c.kind == cellBreath {
			at = c.point(t - lag)
		}
		rl.DrawBillboard(camera, tex, at, size*(1-lag)*.9, rl.Fade(spec.tint, (1-lag)*.53))
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

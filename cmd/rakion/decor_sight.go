package main

import rl "github.com/gen2brain/raylib-go/raylib"

const victoryClearRadius = 2.2 // metres around the hero inside a decorative pillar

// Some ornaments have no collision geometry at all. Retracting the camera
// behind such a prop can push it into the player's body or even inside the
// prop. Instead, clear a short line of sight to the torso in the prop pass.
type decorCutaway struct {
	lights   *sceneLights
	axis     rl.Vector3 // cone direction, or the hero center for a portrait
	length   float32
	portrait bool
}

func (g *geometry) decorHit(ray rl.Ray, limit float32) (hit rl.RayCollision) {
	if g.cameraBlockers != nil {
		order := 0
		g.cameraBlockers.trace(ray, &limit, &order, &hit)
	}
	return hit
}

func (s *scene) decorView(cam rl.Camera3D, feet rl.Vector3) decorCutaway {
	if !s.onFloor || s.actor == nil || s.showSector || s.noclip != nil || s.lights == nil || s.lights.decorSight < 0 || s.level.cameraBlockers == nil {
		return decorCutaway{}
	}
	torso := rl.Vector3Add(feet, up)
	away := rl.Vector3Subtract(torso, cam.Position)
	d := rl.Vector3Length(away)
	if d < .01 || d > 24 {
		return decorCutaway{}
	}
	forward := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	center := rl.Vector3Lerp(away, rl.Vector3Scale(forward, d), .32)
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
	for _, shift := range [...]float32{0, -.36, .36} {
		v := rl.Vector3Add(away, rl.Vector3Scale(right, shift))
		if s.level.decorHit(rl.NewRay(cam.Position, rl.Vector3Normalize(v)), d+.12).Hit {
			// A route may finish inside a decorative column. The usual
			// cone leaves a dark ring around the frozen character.
			if s.showingGuideVictory() {
				return decorCutaway{lights: s.lights, axis: torso, length: d, portrait: true}
			}
			return decorCutaway{lights: s.lights, axis: rl.Vector3Normalize(center), length: d}
		}
	}
	return decorCutaway{}
}

func (cut decorCutaway) draw(model rl.Model) {
	if cut.length > 0 {
		// Switch only the opaque decor to the dither-capable program
		// for this viewport. Never leave its state on another player.
		l := cut.lights
		mats := model.GetMaterials()
		var changed []int
		// The entire decor belongs to one level and therefore uses
		// either the outdoor or the closed-room program.
		var saved *lightingVariant
		for i := range mats {
			id := mats[i].Shader.ID
			if id == 0 {
				continue
			}
			switch {
			case id == l.solidBrush.shader.ID && l.terrain.shader.ID != 0:
				saved = &l.solidBrush
				l.terrain.assign(&mats[i])
			case id == l.roomBrush.shader.ID:
				saved = &l.roomBrush
				l.restoreSurface(&mats[i])
			default:
				continue
			}
			changed = append(changed, i)
		}
		defer func() {
			for _, i := range changed {
				saved.assign(&mats[i])
			}
		}()
		loc := cut.lights.decorSight
		span := cut.length
		if cut.portrait {
			span = -victoryClearRadius
		}
		cut.lights.uniform(loc, []float32{cut.axis.X, cut.axis.Y, cut.axis.Z, span}, rl.ShaderUniformVec4)
		defer cut.lights.uniform(loc, []float32{0, 0, 0, 0}, rl.ShaderUniformVec4)
	}
	drawBMPass(model, rl.Vector3{}, up, 0, rl.NewVector3(1, 1, 1), rl.White, false)
}

// Start the decor query at the exit of the cleared cone. A second prop
// behind the hero must still block a label. Actual walls are always tested
// from the eye. Match the mid-point of the shader feather.
func (g *geometry) cameraBlocked(origin, dir rl.Vector3, limit float32) bool {
	if h := g.hitWithin(origin, dir, limit); h.Hit {
		return true
	}
	if cut := g.cutaway; cut.length > 0 && !cut.portrait {
		along := rl.Vector3DotProduct(dir, cut.axis)
		across := rl.Vector3Length(rl.Vector3Subtract(dir, rl.Vector3Scale(cut.axis, along)))
		d := limit
		if along > 0 {
			d = min(d, (cut.length+.39)/along)
		}
		if slope := across - .96*.155*max(0, along); slope > 0 {
			d = min(d, .96*.38/slope)
		}
		if d >= limit {
			return false
		}
		origin = rl.Vector3Add(origin, rl.Vector3Scale(dir, d))
		limit -= d
	}
	return g.decorHit(rl.NewRay(origin, dir), limit).Hit
}

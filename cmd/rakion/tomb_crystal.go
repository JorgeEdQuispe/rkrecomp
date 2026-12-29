package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const crystalBob = .13

type tombCrystal struct {
	model                  rl.Model
	pivot, emitter         rl.Vector3
	glow                   float32
	bottom, top, radius    float32 // swept shell, relative to pivot
	lowerSlope, upperSlope float32 // radial growth per metre from each tip
}

func newTombCrystal(prop rkassets.CrystalProp, model rl.Model) tombCrystal {
	// The duel server has CPU mesh positions and no GL model. Use the
	// same vertical extent on both sides of the local connection.
	b := rl.BoundingBox{Min: rl.Vector3{Y: math.MaxFloat32}, Max: rl.Vector3{Y: -math.MaxFloat32}}
	for _, part := range prop.Parts {
		for _, p := range part.Mesh.Positions {
			b.Min.Y = min(b.Min.Y, p[1])
			b.Max.Y = max(b.Max.Y, p[1])
		}
	}
	g := tombCrystal{model: model, pivot: worldPoint(prop.Origin), bottom: b.Min.Y - crystalBob, top: b.Max.Y + crystalBob}
	// Enclose every azimuth of the irregular cut. Using the swept profile
	// means the animation can never turn a facet through a stationary player.
	for _, part := range prop.Parts {
		for _, p := range part.Mesh.Positions {
			r := float32(math.Hypot(float64(p[0]), float64(p[2])))
			g.radius = max(g.radius, r)
			g.lowerSlope = max(g.lowerSlope, r/max(.001, p[1]-b.Min.Y))
			g.upperSlope = max(g.upperSlope, r/max(.001, b.Max.Y-p[1]))
		}
	}
	return g
}

func (g *geometry) poseCrystals() {
	for i := range g.crystals {
		c := &g.crystals[i]
		t := g.scenerySeconds
		phase := float64(i) * 2.4
		at := c.pivot
		at.Y += crystalBob * float32(math.Sin(t*1.55+phase))
		angle := float32(math.Mod(t*.52+phase, 2*math.Pi))
		c.model.Transform = rl.MatrixMultiply(rl.MatrixRotateY(angle), rl.MatrixTranslate(at.X, at.Y, at.Z))
		c.emitter = at
		c.emitter.Y += c.bottom + .40*(c.top-c.bottom)
		c.glow = 1 + .08*float32(math.Sin(t*1.55+phase))
	}
}

func (g *geometry) drawCrystalHalos(camera rl.Camera3D, lights *sceneLights) {
	if len(g.crystals) == 0 || lights == nil {
		return
	}
	glow := lights.glowTexture()
	src := rl.NewRectangle(0, 0, float32(glow.Width), float32(glow.Height))
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	for _, c := range g.crystals {
		height := c.top - c.bottom - 2*crystalBob
		size := rl.NewVector2(6*c.radius, 1.9*height)
		rl.DrawBillboardRec(camera, glow, src, c.emitter, size, rl.Fade(rl.NewColor(64, 108, 255, 255), .53*c.glow))
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

func (c *tombCrystal) collisionFaces(faces []collisionFace) []collisionFace {
	const sides = 12
	// Circumscribe the orbit, leaving both tips tapered and the gap over
	// the plinth open. The ordinary world tree handles weapons and cameras.
	r := c.radius / float32(math.Cos(math.Pi/sides))
	lower, upper := c.bottom+c.radius/c.lowerSlope, c.top-c.radius/c.upperSlope
	ring := func(i int, y float32) rl.Vector3 {
		sin, cos := math.Sincos(float64(i%sides) * 2 * math.Pi / sides)
		return rl.Vector3Add(c.pivot, rl.NewVector3(r*float32(cos), y, r*float32(sin)))
	}
	bottom, top := c.pivot, c.pivot
	bottom.Y += c.bottom
	top.Y += c.top
	for i := range sides {
		a, b := ring(i, lower), ring(i+1, lower)
		d, e := ring(i, upper), ring(i+1, upper)
		faces = appendFace(faces, bottom, a, b)
		faces = appendFace(faces, a, d, e)
		faces = appendFace(faces, a, e, b)
		faces = appendFace(faces, d, top, e)
	}
	return faces
}

// Probe the full height of the body: two wall rays can straddle the lower
// point or dismiss its sloped underside as a walkable ramp during a jump.
func (c *tombCrystal) bodyContact(pos, dir rl.Vector3, step, radius, height float32) rl.RayCollision {
	foot := pos.Y - c.pivot.Y
	r := min(c.radius, (foot+height-c.bottom)*c.lowerSlope, (c.top-foot)*c.upperSlope)
	if r <= 0 || abs32(pos.X-c.pivot.X) > r+radius+step || abs32(pos.Z-c.pivot.Z) > r+radius+step {
		return rl.RayCollision{}
	}
	body := movementBody{pos, radius, height}
	section := movementBody{rl.NewVector3(c.pivot.X, pos.Y, c.pivot.Z), r, height}
	fraction, normal := body.sweep(section, rl.Vector3Scale(dir, step))
	return rl.RayCollision{Hit: fraction < 1, Distance: fraction * step, Normal: normal}
}

// The cap of the player's cylinder can touch a sloping facet before the
// central head/foot ray does, particularly when taking off beside a plinth.
func (c *tombCrystal) verticalTravel(body movementBody, dy float32) float32 {
	if abs32(c.pivot.X-body.foot.X) > c.radius+body.radius || abs32(c.pivot.Z-body.foot.Z) > c.radius+body.radius {
		return dy
	}
	r := max(0, floorDistance(c.pivot, body.foot)-body.radius)
	if r >= c.radius {
		return dy
	}
	if dy > 0 {
		gap := c.pivot.Y + c.bottom + r/c.lowerSlope - (body.foot.Y + body.height)
		if gap >= -.001 {
			return min(dy, max(0, gap))
		}
	} else {
		gap := c.pivot.Y + c.top - r/c.upperSlope - body.foot.Y
		if gap <= .001 {
			return max(dy, min(0, gap))
		}
	}
	return dy
}

func (l *sceneLights) setCrystalLights(level *geometry, eye rl.Vector3) {
	on := level != nil && len(level.crystals) != 0
	if !on && !l.crystalLightsOn {
		return
	}
	var data [8]float32
	var distances = [2]float32{math.MaxFloat32, math.MaxFloat32}
	if on {
		for i := range level.crystals {
			p := level.crystals[i].emitter
			d := rl.Vector3DistanceSqr(eye, p)
			slot := 1
			if d < distances[0] {
				slot = 0
				copy(data[4:], data[:4])
				distances[1] = distances[0]
			} else if d >= distances[1] {
				continue
			}
			distances[slot] = d
			j := slot * 4
			data[j], data[j+1], data[j+2], data[j+3] = p.X, p.Y, p.Z, 19*level.crystals[i].glow
		}
	}
	l.uniforms(l.crystalLightLoc, data[:], rl.ShaderUniformVec4, 2)
	l.crystalLightsOn = on
}

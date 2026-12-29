package main

import (
	"log"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func blessingPoint(angle float64, radius, height float32) rl.Vector3 {
	s, c := math.Sincos(angle)
	return rl.NewVector3(radius*float32(s), height, radius*float32(c))
}

func newBlessingModel() (rl.Model, error) {
	var mesh relicMesh
	jade := [...]relicFinish{{18, 153, 91, .62, .86}, {62, 218, 149, .75, .94}, {21, 178, 122, .68, .90}}
	mint := relicFinish{150, 249, 193, .86, .86}
	gold := relicFinish{209, 164, 87, .04, .95}
	bronze := relicFinish{128, 85, 50, 0, .85}
	glaze := relicFinish{34, 117, 90, .18, .76}
	// A long-cut emerald with a narrow, twisted belt between the two tips.
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		b := float64(i+1) * math.Pi / 3
		low, nextLow := blessingPoint(a+.25, .075, -.048), blessingPoint(b+.25, .075, -.048)
		high, nextHigh := blessingPoint(a, .086, .036), blessingPoint(b, .086, .036)
		mesh.triangle(rl.Vector3{Y: -.163}, nextLow, low, jade[i%3])
		mesh.triangle(low, nextLow, high, jade[(i+1)%3])
		mesh.triangle(nextLow, nextHigh, high, mint)
		mesh.triangle(high, nextHigh, rl.Vector3{Y: .195}, jade[(i+2)%3])
	}

	// Three curved leaves cradle the crystal. A folded golden spine and
	// darker enamel on the underside keep their silhouette clear in sunlight.
	type section struct{ radius, y, width, ridge float32 }
	profile := [...]section{{.049, -.172, .020, .010}, {.137, -.119, .049, .022}, {.171, -.042, .043, .019}, {.164, .048, .023, .010}}
	for i := range 3 {
		a := float64(i) * 2 * math.Pi / 3
		root := blessingPoint(a, .030, -.210)
		var prev [4]rl.Vector3
		for k, p := range profile {
			angle := a + float64(k)*.16
			center := blessingPoint(angle, p.radius, p.y)
			side := blessingPoint(angle+math.Pi/2, p.width, 0)
			row := [4]rl.Vector3{rl.Vector3Subtract(center, side), blessingPoint(angle, p.radius+p.ridge, p.y), rl.Vector3Add(center, side), blessingPoint(angle, p.radius-p.ridge, p.y)}
			finishes := [...]relicFinish{bronze, gold, glaze, glaze}
			for j, f := range finishes {
				next := (j + 1) % 4
				if k == 0 {
					mesh.triangle(root, row[next], row[j], f)
				} else {
					mesh.quad(prev[j], prev[next], row[next], row[j], f)
				}
			}
			prev = row
		}
		tip := blessingPoint(a+.68, .126, .133)
		for j := range prev {
			mesh.triangle(prev[j], prev[(j+1)%4], tip, gold)
		}
	}
	return mesh.upload()
}

// The model and its point light move together; collection uses the fixed
// placement even during the small float and the first flash of the cast.
func (b blessingLight) emitter() (rl.Vector3, float32) {
	phase := b.age*2.8 + b.phase
	center := b.pos
	center.Y += .033 * float32(math.Sin(phase))
	strength := float32(.70 + .15*math.Cos(phase) + .45*math.Exp(-5*b.age))
	return center, strength
}

func (s *scene) drawBlessings(camera rl.Camera3D) {
	g := s.level
	if len(g.blessings.lights) == 0 {
		return
	}
	if g.blessingModel == nil {
		model, err := newBlessingModel()
		if err == nil {
			setModelShader(model, s.shader)
		} else {
			log.Print(err)
		}
		g.blessingModel = &model
	}
	rl.DrawRenderBatchActive()
	for _, b := range g.blessings.lights {
		center, _ := b.emitter()
		scale := float32(1 - .48*math.Exp(-10*b.age))
		if g.blessingModel.MeshCount > 0 {
			drawBM(*g.blessingModel, center, up, float32(math.Mod(b.age*.8+b.phase, 2*math.Pi))/rl.Deg2rad, rl.NewVector3(scale, scale, scale), rl.White)
		} else {
			rl.DrawSphere(center, .09*scale, healMint)
		}
	}
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	for _, b := range g.blessings.lights {
		center, strength := b.emitter()
		if s.lights != nil {
			rl.DrawBillboard(camera, s.lights.glowTexture(), center, .62, rl.Fade(healGreen, .38*strength))
		}
		// Short, staggered wisps rise along the outside of the cup, then
		// taper away over its tip. Each has a finite tail, even at birth.
		for i := range 5 {
			head := math.Mod(b.age*.79+float64(i)/5, 1)
			tail := max(0, head-.19)
			var trail [9]ribbonPoint
			for j := range trail {
				t := float64(j) / float64(len(trail)-1)
				rise := tail + (head-tail)*t
				angle := b.phase + float64(i)*2.4 + b.age*.85 + rise*2.6
				radius := float32(.13 + .10*math.Sin(math.Pi*rise))
				trail[j] = ribbonPoint{
					center:    rl.Vector3Add(center, blessingPoint(angle, radius, float32(-.22+.56*rise))),
					edge:      blessingPoint(angle, .008, 0),
					intensity: float32(t * math.Sin(math.Pi*rise)),
				}
			}
			drawTrailRibbon(trail[:], 1, healGreen)
			p := trail[len(trail)-1]
			if s.lights != nil {
				rl.DrawBillboard(camera, s.lights.glowTexture(), p.center, .064, rl.Fade(healMint, p.intensity))
			}
		}
	}
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

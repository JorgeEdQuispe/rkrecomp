package main

import (
	"errors"
	"log"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type effectKind int

const (
	prayerColumn effectKind = iota
	prayerRune
	archerRay
	chaosShield
	chaosFireball
	changeSpin
	changeRays
	iceSpine
	hammerBurst
	hammerRing
	mageFreeze
	mageStab
	summonBase
	summonBeam
	summonAura
	departBeam
	healRays
	chaosHammerBurst
	effectKinds
)

var effectPaths = [effectKinds]string{
	chaosHammerBurst: "chaos/blacksmith/swing_3/swing_3smithboom",
	prayerColumn:     "chaos/mage/swing_invincible/rebirth001",
	prayerRune:       "chaos/mage/swing_invincible/rebirth002",
	archerRay:        "chaos/battlebow/swing_invincible/ray",
	chaosShield:      "chaos/mage/shield/shield",
	chaosFireball:    "chaos/mage/chaosmagefireball/magefireball",
	changeSpin:       "chaos/transformation/transformation/spin/spin",
	changeRays:       "chaos/transformation/transformation/ray/ray",
	iceSpine:         "spine/spine",
	hammerBurst:      "smithboom/smithboom00",
	hammerRing:       "smithboom/smithboom01",
	mageFreeze:       "magehold/curst",
	mageStab:         "magebackhold/backhold",
	summonBase:       "summonnpc/summon00",
	summonBeam:       "summonnpc/summon01",
	summonAura:       "summonnpc/summon02",
	departBeam:       "disappearnpc/disappear",
	healRays:         "hpcharge/hpcharge",
}

type effectArt struct {
	model     *rkassets.EffectModel
	skin      *rkassets.EffectSkin
	texture   rl.Texture2D
	positions []rl.Vector3
}

func (g *geometry) effect(kind effectKind) *effectArt {
	a := g.acquireArt()
	if a.effectModels[kind] == nil {
		f, pack, err := openPack(g.actorPack)
		if err != nil {
			log.Printf("Efecto %s: %v", effectPaths[kind], err)
			a.effectModels[kind] = new(effectArt)
			return nil
		}
		a.readEffect(pack, kind)
		f.Close()
	}
	e := a.effectModels[kind]
	if e.texture.ID == 0 {
		return nil
	}
	return e
}

func (e *effectArt) load(p *rkassets.XFS2, kind effectKind) error {
	var err error
	ref := "modelssv/effects/" + effectPaths[kind]
	var m *rkassets.EffectModel
	var s *rkassets.EffectSkin
	if kind == chaosHammerBurst {
		// The transformed strike supplies a surface only. Use the same
		// fan of vertical planes as the ordinary hammer impact.
		raw, e := p.ReadFile("modelssv/effects/" + effectPaths[hammerBurst] + ".mdl")
		if e != nil {
			return e
		}
		m, err = rkassets.ReadEffectModel(raw)
		if err == nil {
			s, err = p.ReadEffectSkin(ref + ".tex")
		}
	} else {
		m, s, err = p.ReadEffect(ref)
	}
	if err != nil {
		return err
	}
	size := s.Strip.Bounds().Size()
	img := rl.NewImage(s.Strip.Pix, int32(size.X), int32(size.Y), 1, rl.UncompressedR8g8b8a8)
	e.texture = rl.LoadTextureFromImage(img)
	runtime.KeepAlive(s.Strip)
	s.Strip = nil
	if e.texture.ID == 0 {
		return errors.New("no se pudo cargar la textura del efecto")
	}
	e.model, e.skin = m, s
	e.positions = make([]rl.Vector3, len(m.Frames[0]))
	rl.SetTextureFilter(e.texture, rl.FilterBilinear)
	rl.SetTextureWrap(e.texture, rl.WrapClamp)
	localTextures.bind(&e.texture, s.Texture, false)
	return nil
}

func (e *effectArt) close() {
	if e != nil && e.texture.ID != 0 {
		localTextures.unbind(&e.texture)
		rl.UnloadTexture(e.texture)
		e.texture = rl.Texture2D{}
	}
}

// Geometry and surface animation have separate frames, speeds and orders.
// Keep the bilinear taps inside the current cell of the vertical strip.
func (e *effectArt) draw(transform rl.Matrix, pose, age float32, tint rl.Color) {
	if e == nil || tint.A == 0 {
		return
	}
	a, b, t := e.model.Sample(pose)
	for i, p := range a {
		q := b[i]
		v := rl.NewVector3(p[0]+(q[0]-p[0])*t, p[1]+(q[1]-p[1])*t, p[2]+(q[2]-p[2])*t)
		e.positions[i] = rl.Vector3Transform(v, transform)
	}
	n := float32(e.skin.Frames)
	row := float32(e.skin.Frame(age))
	edge := n * .5 / float32(e.texture.Height)
	rl.SetTexture(e.texture.ID)
	rl.Begin(rl.Triangles)
	rl.Color4ub(tint.R, tint.G, tint.B, tint.A)
	for _, v := range e.model.Corners {
		p := e.positions[v.Index]
		rl.TexCoord2f(v.U, (row+max(edge, min(1-edge, v.V)))/n)
		rl.Vertex3f(p.X, p.Y, p.Z)
	}
	rl.End()
	rl.SetTexture(0)
}

func effectTransform(pos rl.Vector3, yaw, scale float32) rl.Matrix {
	return placedModel(rl.MatrixScale(scale, scale, scale), pos, yaw)
}

func drawLuminous(draw func()) {
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAdditive)
	draw()
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

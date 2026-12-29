package main

import (
	"errors"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const armFireRef = "modelssv/effects/chaos/blacksmith/fire_chi/fire_chi.tex"
const (
	thunderTexture = 4 + iota
	sparkTexture
	energyTexture
	chargeFireTexture
)

func loadArmFire(pack *rkassets.XFS2) (rl.Texture2D, error) {
	data, err := pack.ReadFile(armFireRef)
	if err != nil {
		return rl.Texture2D{}, err
	}
	strip, frames, err := rkassets.ReadRGBAFrameStrip(data)
	if err != nil {
		return rl.Texture2D{}, err
	}
	// Fire_Chi uses square frames, played in order at 60 ms per frame.
	size := strip.Bounds().Size()
	if size.Y/frames != size.X {
		return rl.Texture2D{}, errors.New("cuadros de Fire_Chi no cuadrados")
	}
	img := rl.NewImage(strip.Pix, int32(size.X), int32(size.Y), 1, rl.UncompressedR8g8b8a8)
	tex := rl.LoadTextureFromImage(img)
	runtime.KeepAlive(strip)
	if tex.ID == 0 {
		return tex, errors.New("no se pudo cargar Fire_Chi")
	}
	rl.SetTextureFilter(tex, rl.FilterBilinear)
	return tex, nil
}

func (g *geometry) armFireZones(pos rl.Vector3, facing float32) (zones [4]rl.Vector4) {
	world := func(name string) (rl.Vector3, bool) {
		bone, ok := g.motion.play.BonePose(name)
		return g.posePoint(bone, pos, facing), ok
	}
	for i, side := range [...]string{"L_", "R_"} {
		shoulder, okS := world(side + "UpperArm")
		elbow, okE := world(side + "Forearm")
		hand, okH := world(side + "Hand")
		if !okS || !okE || !okH {
			continue
		}
		upper := rl.Vector3Lerp(shoulder, elbow, .23)
		lower := rl.Vector3Lerp(elbow, hand, .42)
		zones[2*i] = rl.NewVector4(upper.X, upper.Y, upper.Z, rl.Vector3Distance(shoulder, elbow)*1.10)
		zones[2*i+1] = rl.NewVector4(lower.X, lower.Y, lower.Z, rl.Vector3Distance(elbow, hand)*.85)
	}
	return zones
}

func (g *geometry) drawArmFire(camera rl.Camera3D, zones [4]rl.Vector4, seconds float64) {
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	for i, z := range zones {
		if z.W <= 0 {
			continue
		}
		center := rl.NewVector3(z.X, z.Y+z.W*.72, z.Z)
		drawFireFrame(camera, g.armFire, center, rl.NewVector2(z.W*2.25, z.W*2.7), int(seconds/.06)+i*7, rl.White)
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

func drawFireFrame(camera rl.Camera3D, tex rl.Texture2D, center rl.Vector3, size rl.Vector2, frame int, tint rl.Color) {
	if tex.ID == 0 || tex.Width <= 0 || tex.Height < tex.Width {
		return
	}
	frame %= int(tex.Height / tex.Width)
	side := float32(tex.Width)
	source := rl.NewRectangle(0, float32(frame)*side, side, side)
	rl.DrawBillboardRec(camera, tex, source, center, size, tint)
}

package main

import (
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292TombCrystals(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original Tomb geometry")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(480, 320, "Tomb crystals")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	idx, _ := arenaIndex("Tomb")
	s := scene{arenaIndex: idx, shader: sh, lights: newSceneLights(sh), smoothModels: true}
	if s.lights == nil {
		t.Fatal("scene shader unavailable")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	if len(s.level.crystals) != 2 {
		t.Fatalf("expected two floating crystals, got %d", len(s.level.crystals))
	}
	for _, gem := range s.level.crystals {
		at := gem.pivot
		s.pos, s.jumping = rl.Vector3Add(at, rl.NewVector3(0, 1, 2)), true
		for range 40 {
			s.moveOnMap(rl.Vector3{Z: -1}, .08)
		}
		if d := floorDistance(s.pos, at); d < gem.radius || d > gem.radius+.5 {
			t.Fatalf("airborne approach missed the cut: distance %.2f at %v", d, at)
		}
		below := rl.Vector3Add(at, rl.Vector3{Y: -.2})
		if h := s.level.hitWithin(below, up, 1); !h.Hit || h.Distance > .2 {
			t.Fatal("missing underside above plinth", h)
		}
		// Jump off-axis: the head's edge is below the tip but the centre
		// ray would meet the rising facet later.
		start := rl.Vector3Add(at, rl.NewVector3(.28, gem.bottom-1.9, 0))
		s.pos, s.jumping, s.verticalSpeed = start, true, jumpSpeed
		s.travel(rl.Vector3{}, 1./30, travelSpeed, false)
		if s.pos.Y > start.Y+.101 || s.verticalSpeed > 0 {
			t.Fatal("jump entered the bottom point", s.pos)
		}
	}
	gem := &s.level.crystals[0]
	cam := rl.NewCamera3D(rl.Vector3Add(gem.pivot, rl.NewVector3(.7, 1.2, 7.5)), gem.emitter, up, 53, rl.CameraPerspective)
	target := rl.LoadRenderTexture(480, 320)
	defer rl.UnloadRenderTexture(target)
	render := func(lit bool) []color.RGBA {
		s.lighting(cam, nil, s.pos, 0, nil, auraOff)
		if !lit {
			s.lights.setCrystalLights(nil, cam.Position)
		}
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		rl.BeginMode3D(cam)
		s.level.drawScenery()
		s.level.drawDecorLayers(cam)
		s.level.drawCrystalHalos(cam, s.lights)
		rl.EndMode3D()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	base, lit := render(false), render(true)
	blue := 0
	for i, p := range lit {
		if b := int(p.B) - int(base[i].B); b > 7 && b > int(p.R)-int(base[i].R)+3 {
			blue++
		}
	}
	if blue < 500 {
		t.Fatalf("only %d pixels received blue light", blue)
	}
	old := gem.model.Transform
	s.level.scenerySeconds += 1
	s.level.poseCrystals()
	if old.M13 == gem.model.Transform.M13 || old.M0 == gem.model.Transform.M0 || slices.Equal(lit, render(true)) {
		t.Fatal("crystal did not rise and rotate")
	}
}

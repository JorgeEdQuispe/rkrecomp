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

func TestV292HealthVialSpill(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original arena")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(720, 480, "Health pickup lighting")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	s := scene{level: &geometry{}, shader: sh, lights: newSceneLights(sh), smoothModels: true}
	if s.lights == nil {
		t.Fatal("scene lighting unavailable")
	}
	defer s.lights.close()
	s.lights.setEnhancedMaterials(true, true)
	defer s.lights.setEnhancedMaterials(false, false)
	if err := importArena(filepath.Join(dir, "LevelsSV.xfs"), "Castle", s.level, true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	s.level.applyShader(sh)
	s.level.setTextureFilter(trilinear)
	items := &s.level.items
	if len(items.placements) == 0 {
		t.Fatal("missing arena pickup")
	}
	m := items.placements[0].transform
	pos := rl.NewVector3(m.M12, m.M13, m.M14)
	cam := rl.NewCamera3D(rl.Vector3Add(pos, rl.NewVector3(.57, .70, 1.24)), rl.Vector3Add(pos, rl.NewVector3(0, .34, 0)), up, 43, rl.CameraPerspective)
	target := rl.LoadRenderTexture(720, 480)
	defer rl.UnloadRenderTexture(target)
	render := func(drawItem bool) []color.RGBA {
		s.lighting(cam, nil, pos, 0, nil, auraOff)
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		rl.BeginMode3D(cam)
		s.level.drawScenery()
		if drawItem {
			items.drawVials(&items.pickupProgress, 0, nil)
		}
		rl.EndMode3D()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		rl.ImageFlipVertical(img)
		if path := os.Getenv("RAKION_VIAL_CAPTURE"); drawItem && path != "" {
			rl.ExportImage(*img, path)
		}
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	visible, floor := render(true), render(false)
	if slices.Equal(visible, floor) {
		t.Fatal("ampoule missing from colour pass")
	}
	items.collect(pos)
	collected := render(false)
	changed := 0
	for i, c := range floor {
		green := int(c.G) - int(collected[i].G)
		if green > 8 && green > int(c.R)-int(collected[i].R) {
			changed++
		}
	}
	if changed < 500 {
		t.Fatalf("picking up the vial darkened only %d scenery pixels", changed)
	}
	// Compare the healed character with the same pose after the pulse expires.
	{
		s.smc, s.filter = classes[1].body(), trilinear
		if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
			t.Fatal(err)
		}
		defer s.actor.unload()
		s.onFloor, s.pos = true, pos
		d := &s.level.duel
		d.startVitals(s.actor.class)
		d.active, d.challenge, d.supplies = true, true, items.fresh()
		d.playerHP -= 40
		s.level.collectItems(pos, nil)
		s.stepCombatFX(.35)
		s.pos.X += .65
		cam := rl.NewCamera3D(rl.Vector3Add(s.pos, rl.NewVector3(1.1, 1.42, 2.7)), rl.Vector3Add(s.pos, up), up, 48, rl.CameraPerspective)
		renderHero := func(path string) []color.RGBA {
			rl.BeginTextureMode(target)
			rl.ClearBackground(slate)
			s.drawWorld(cam, false, 0)
			s.drawCombatHUD(720, 480)
			rl.EndTextureMode()
			img := rl.LoadImageFromTexture(target.Texture)
			defer rl.UnloadImage(img)
			rl.ImageFlipVertical(img)
			if path != "" {
				rl.ExportImage(*img, path)
			}
			pixels := rl.LoadImageColors(img)
			defer rl.UnloadImageColors(pixels)
			return slices.Clone(pixels)
		}
		pulse := renderHero(os.Getenv("RAKION_HEAL_CAPTURE"))
		s.stepCombatFX(healFlashLife)
		rest := renderHero("")
		greenPixels := 0
		for i, c := range pulse[:720*360] { // exclude both the foot ring and HUD
			if c != rest[i] && int(c.G)-int(c.R) > 35 {
				greenPixels++
			}
		}
		if greenPixels < 100 {
			t.Fatalf("only %d green effect pixels around the healed hero", greenPixels)
		}
	}
}

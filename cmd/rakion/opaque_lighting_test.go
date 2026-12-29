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

// Compare two actual draws. Testing only the shaders in isolation would
// miss a stale light, texture unit or camera fade from the preceding seat.
func TestV292OpaqueLighting(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(576, 360, "Luz sobre escenario y jugadores")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	l := newSceneLights(sh)
	if l == nil {
		t.Fatal("missing surface program")
	}
	defer l.close()
	l.setEnhancedMaterials(true, true)
	defer l.setEnhancedMaterials(false, false)
	l.setArenaRelief(2)
	s := scene{shader: sh, lights: l, filter: trilinear, smoothModels: true, smc: classes[1].body()}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	if l.fighter.shader.ID == 0 || l.roomBrush.shader.ID == 0 {
		t.Fatal("missing optimized program")
	}
	target := rl.LoadRenderTexture(576, 360)
	defer rl.UnloadRenderTexture(target)
	g := s.level
	s.onFloor = true
	s.pos = g.hit(rl.NewVector3(-26.5, 5, 25), down).Point
	s.updatePlayerPose(s.actor, standing, rl.Vector3{}, .1, 1)
	if s.pos.Y < -2 {
		t.Fatalf("floor %v", s.pos)
	}
	models := [...]rl.Model{g.model, g.passable, g.decor}
	groups := 0
	for _, model := range models {
		for _, m := range model.GetMaterials() {
			if m.Shader.ID == l.roomBrush.shader.ID {
				groups++
			}
		}
	}
	if groups == 0 {
		t.Fatal("room pass not used")
	}
	render := func(cam rl.Camera3D, fast bool) []color.RGBA {
		if !fast {
			fighter := l.fighter
			l.fighter = lightingVariant{}
			defer func() { l.fighter = fighter }()
			for _, model := range models {
				setModelShader(model, sh)
			}
			defer l.prepareRoom(g)
		}
		shadow := s.actorShadow(s.actor, s.playerDrawPos(), s.poseFacing(), cam)
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(cam, shadow, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	for i, offset := range []rl.Vector3{{X: -5, Y: 2.4, Z: 5}, {X: 1, Y: 1.8, Z: -3}, {X: .15, Y: 1.4, Z: .3}, {X: -4, Y: 3, Z: 1}} {
		s.classicLight = i == 3
		if i == 1 {
			g.advanceSky(skyCycleSeconds / 2)
		}
		cam := rl.NewCamera3D(rl.Vector3Add(s.pos, offset), rl.Vector3Add(s.pos, up), up, 62, rl.CameraPerspective)
		fast, normal := render(cam, true), render(cam, false)
		above, peak, visible := 0, 0, 0
		for j, a := range fast {
			b := normal[j]
			if a != slate {
				visible++
			}
			diff := max(abs32(float32(a.R)-float32(b.R)), abs32(float32(a.G)-float32(b.G)), abs32(float32(a.B)-float32(b.B)))
			if diff > 1 {
				above++
			}
			peak = max(peak, int(diff))
		}
		t.Logf("view %d: %d visible, %d >1, maximum channel error %d", i, visible, above, peak)
		if visible < len(fast)/3 || above > len(fast)/1000 {
			t.Fatalf("image mismatch in view %d", i)
		}
		if !slices.Equal(fast, render(cam, true)) {
			t.Fatalf("lost material state in view %d", i)
		}
	}
}

// At close range every hole in the screen-door mask has to match the
// fallback draw, even with a weapon crossing a cutout or a raised plate.
func TestV292FighterDepth(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	l := newSceneLights(s.shader)
	if l == nil {
		t.Fatal("shader")
	}
	s.lights = l
	defer l.close()
	l.setEnhancedMaterials(true, true)
	defer l.setEnhancedMaterials(false, false)
	l.prepareTerrain(s.level)
	if l.depthFunc == nil || l.fighterDepth.shader.ID == 0 || l.fighter.shader.ID == 0 {
		t.Fatal("missing depth or armour shader")
	}
	target := rl.LoadRenderTexture(384, 240)
	defer rl.UnloadRenderTexture(target)
	s.smoothModels = true
	s.pos = rl.NewVector3(-26.5, 0, 25)
	cam := rl.NewCamera3D(rl.Vector3Add(s.pos, rl.NewVector3(.49, 1.28, 1.27)), rl.Vector3Add(s.pos, up), up, 62, rl.CameraPerspective)
	render := func(fade float32, fast bool) []color.RGBA {
		if !fast {
			fn := l.depthFunc
			l.depthFunc = nil
			defer func() { l.depthFunc = fn }()
		}
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		rl.BeginMode3D(cam)
		s.drawFighter(&s, s.actor, s.pos, 0, cam, fade, 0, auraOff)
		rl.EndMode3D()
		rl.EndTextureMode()
		im := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(im)
		pixels := rl.LoadImageColors(im)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	for i := range classes {
		if err := s.selectClass(i); err != nil {
			t.Fatal(err)
		}
		for slot := 0; slot < 2; slot++ {
			s.actor.equip(slot)
			s.classicLight = slot == 1
			s.updatePlayerPose(s.actor, standing, rl.Vector3{}, .1, 1)
			for _, fade := range []float32{.04, .36, .73, .96} {
				// Sample the time-varying wand light once for both paths.
				s.lighting(cam, s.actor, s.pos, 0, nil, auraOff)
				normal, fast := render(fade, false), render(fade, true)
				visible, changed, holes := 0, 0, 0
				for j, a := range normal {
					b := fast[j]
					if a != slate {
						visible++
					}
					if (a != slate) != (b != slate) {
						holes++
					}
					if max(abs32(float32(a.R)-float32(b.R)), abs32(float32(a.G)-float32(b.G)), abs32(float32(a.B)-float32(b.B))) > 1 {
						changed++
					}
				}
				if visible < 25 || holes > 2 || changed > len(fast)/1000 {
					t.Errorf("%s/%d fade %g, visible %d, holes %d, changed %d", classes[i].id, slot, fade, visible, holes, changed)
				}
			}
		}
	}
}

package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestArenaVectorTileWrap(t *testing.T) {
	// Two equal-luminance colours: the band can only be raised by the hue
	// contours. It crosses the tile seam and must stay level there.
	tile := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			c := color.NRGBA{64, 64, 64, 255}
			if x < 8 || x >= 24 {
				c = color.NRGBA{220, 25, 0, 255}
			}
			tile.SetNRGBA(x, y, c)
		}
	}
	m := arenaHeightMap(tile)
	middle, band := m.NRGBAAt(32, 32), m.NRGBAAt(0, 32)
	if band.R <= middle.R+16 || band.G != 128 || band.B != 128 || band != m.NRGBAAt(63, 32) {
		t.Fatalf("missing or discontinuous traced band: middle %v, edges %v/%v", middle, band, m.NRGBAAt(63, 32))
	}
}

func TestV292SceneryMaterialInventory(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original scenery archives")
	}
	total := 0
	for _, pack := range []struct{ file, prefix string }{
		{"TexturesSV.xfs", "texturessv/levels/"}, {"ModelsSV.xfs", "modelssv/objects/"},
	} {
		f, archive, err := openPack(filepath.Join(dir, pack.file))
		if err != nil {
			t.Fatal(err)
		}
		refs := archive.Files(pack.prefix, ".tex")
		f.Close()
		for _, ref := range refs {
			if arenaMaterials[ref] == 0 {
				t.Errorf("texture has no scenery material: %s", ref)
			}
		}
		total += len(refs)
	}
	if total != len(arenaMaterials) {
		t.Fatalf("expected assignments for exactly %d installed textures, got %d", total, len(arenaMaterials))
	}
}

func TestArenaReliefPreference(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pantalla.json"), []byte(`{"materiales_mejorados":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := loadDisplaySettings(dir)
	if p.ArenaRelief != defaultArenaRelief {
		t.Fatal("previous preferences did not pick up the new relief")
	}
	s := scene{lights: &sceneLights{}}
	for _, want := range []int{0, 1, 2} {
		if err := changeDisplaySetting(&p, &s, dir, terrainOption, 1); err != nil {
			t.Fatal(err)
		}
		if got := loadDisplaySettings(dir); got.ArenaRelief != want || !got.EnhancedMaterials || !got.PlateDisplacement {
			t.Fatalf("scenery control did not save independently: %+v", got)
		}
	}
}

func TestV292ArenaRelief(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original arena textures and geometry")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(480, 320, "Arena parallax comparison")
	defer rl.CloseWindow()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	s := scene{shader: shader, lights: newSceneLights(shader), smoothModels: true}
	if s.lights == nil {
		t.Fatal("scene shader did not compile")
	}
	defer s.lights.close()
	defer s.lights.setEnhancedMaterials(false, false)
	previous := localTextures
	localTextures = textureLibrary{root: t.TempDir(), filter: trilinear}
	defer func() { localTextures = previous }()
	target := rl.LoadRenderTexture(480, 320)
	defer rl.UnloadRenderTexture(target)

	for _, name := range []string{"Cage", "Castle", "Icefield", "Roca", "Lava"} {
		level := &geometry{}
		if name == "Roca" {
			// The shared rock prop in Castle and StageA. Isolate it so a change
			// on the ground behind a completely flat rock cannot pass the test.
			f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
			if err != nil {
				t.Fatal(err)
			}
			parts, err := pack.ReadCostume("modelssv/objects/stagea/stagea_rock/stagea_rock.smc")
			if err == nil {
				level.model, err = uploadArenaParts("", pack, parts, false)
			}
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		} else if err := importArena(filepath.Join(dir, "LevelsSV.xfs"), name, level, false); err != nil {
			t.Fatal(err)
		}
		level.applyShader(shader)
		level.setTextureFilter(trilinear)
		s.level = level
		var pos rl.Vector3
		if name != "Roca" {
			if len(level.starts) == 0 {
				t.Fatal(name, "missing spawn")
			}
			pos = worldPoint(level.starts[0])
		}
		if name == "Castle" {
			pos = rl.NewVector3(-9, 1.5, 6) // hero gallery courtyard
		}
		if floor := level.hit(rl.Vector3Add(pos, up), down); floor.Hit {
			pos = floor.Point
		}
		// Match a third-person view rather than putting the lens on the tile.
		eye := rl.Vector3Add(pos, rl.Vector3Scale(up, 2.4))
		bounds := rl.GetModelBoundingBox(level.model)
		forward := rl.Vector3Subtract(rl.Vector3Lerp(bounds.Min, bounds.Max, .5), pos)
		forward.Y = 0
		camera := rl.NewCamera3D(eye, rl.Vector3Add(pos, rl.Vector3Scale(rl.Vector3Normalize(forward), 6)), up, 65, rl.CameraPerspective)
		if name == "Castle" {
			// Include the courtyard wall, not just the tiles at the hero's feet.
			right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
			camera.Target = rl.Vector3Add(camera.Target, rl.Vector3Add(rl.Vector3Scale(right, -5), rl.Vector3Scale(up, 1.6)))
		}
		if name == "Roca" {
			center := rl.Vector3Lerp(bounds.Min, bounds.Max, .5)
			extent := rl.Vector3Distance(bounds.Min, bounds.Max)
			camera = rl.NewCamera3D(rl.Vector3Add(center, rl.Vector3Scale(rl.NewVector3(.88, .30, .84), extent)), center, up, 44, rl.CameraPerspective)
		}
		render := func(materials, plates bool) []color.RGBA {
			s.lights.setEnhancedMaterials(materials, plates)
			s.lighting(camera, nil, pos, 0, nil, auraOff)
			rl.BeginTextureMode(target)
			rl.ClearBackground(slate)
			rl.BeginMode3D(camera)
			if name == "Lava" {
				// Isolate the molten sheet: changes in the stone banks must
				// not pass this check if lava ignores the menu setting.
				drawBM(level.passable, rl.Vector3{}, up, 0, rl.NewVector3(1, 1, 1), rl.White)
			} else {
				level.drawScenery()
			}
			rl.EndMode3D()
			rl.EndTextureMode()
			img := rl.LoadImageFromTexture(target.Texture)
			defer rl.UnloadImage(img)
			pixels := rl.LoadImageColors(img)
			defer rl.UnloadImageColors(pixels)
			return slices.Clone(pixels)
		}
		s.lights.setArenaRelief(0)
		flat := render(true, false)
		if name == "Castle" || name == "Icefield" {
			// No hero in either frame: only the geometry between the sun and
			// the receiving surfaces can account for the darker pixels.
			shadow := level.sunShadow
			level.sunShadow = arenaSunShadow{}
			open := render(true, false)
			level.sunShadow = shadow
			shaded := 0
			for i, c := range flat {
				if int(open[i].G)-int(c.G) > 8 {
					shaded++
				}
			}
			if shaded < 750 {
				t.Errorf("%s: static scenery casts too little visible shadow (%d pixels)", name, shaded)
			}
		}
		s.lights.setArenaRelief(1)
		soft := render(true, false)
		s.lights.setArenaRelief(2)
		relief := render(true, false)
		changed, covered := 0, 0
		for i, c := range flat {
			if c != slate {
				covered++
			}
			// Marked is deliberately gentler now. A two-percent red-channel
			// change is still visible even on the dark rock prop.
			if abs32(float32(c.R)-float32(relief[i].R)) > 6 {
				changed++
			}
		}
		if changed < max(750, covered/20) || slices.Equal(flat, soft) || slices.Equal(relief, soft) || !slices.Equal(relief, render(true, true)) {
			t.Fatalf("%s: expected reversible world relief independent of plate geometry (%d pixels changed)", name, changed)
		}
		s.lights.setArenaRelief(0)
		if !slices.Equal(flat, render(true, false)) {
			t.Fatal(name, "could not turn off just the scenery relief")
		}
		if name == "Lava" {
			level.scenerySeconds += 2
			if slices.Equal(flat, render(true, false)) {
				t.Fatal("turning off relief stopped the lava flow")
			}
		}
		s.lights.setArenaRelief(defaultArenaRelief)
		s.classicLight = true
		if !slices.Equal(render(false, false), render(true, false)) {
			t.Fatalf("%s: classic lighting changed with parallax", name)
		}
		s.classicLight = false
		if name == "Cage" {
			checkArenaRepaint(t)
		}
		level.unload()
	}
	checkStageCLava(t, dir, &s, target)
}

func checkStageCLava(t *testing.T, dir string, s *scene, target rl.RenderTexture2D) {
	t.Helper()
	level := &geometry{}
	if err := importArena(filepath.Join(dir, "LevelsSV.xfs"), "StageC", level, false); err != nil {
		t.Fatal(err)
	}
	defer level.unload()
	s.level = level
	level.applyShader(s.shader)
	level.setTextureFilter(trilinear)
	if level.lavaRipple.ID == 0 || level.lavaLight.atlas.ID == 0 || level.lavaPool != nil {
		t.Fatal("StageC needs animated shade and reflected light, with scripted falls instead of arena burns")
	}
	s.lights.setArenaRelief(0)
	render := func(eye rl.Vector3, seconds float64) []color.RGBA {
		level.scenerySeconds = seconds
		cam := rl.NewCamera3D(eye, rl.Vector3Add(eye, rl.NewVector3(-.12, -.64, 1)), up, 64, rl.CameraPerspective)
		s.lighting(cam, nil, eye, 0, nil, auraOff)
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		rl.BeginMode3D(cam)
		level.drawScenery()
		// The WLD base used to be drawn here, hiding the entire effect.
		level.drawDecorLayers(cam)
		rl.EndMode3D()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	pool, island := rl.NewVector3(0, 24, 0), rl.NewVector3(70, 17, 20)
	for _, classic := range []bool{true, false} {
		s.classicLight = classic
		s.lights.setEnhancedMaterials(!classic, false)
		a, b := render(pool, 0), render(pool, 2)
		changed := 0
		for i, c := range a {
			if abs32(float32(c.R)-float32(b[i].R)) > 6 {
				changed++
			}
		}
		if changed < len(a)/8 || !slices.Equal(a, render(pool, 0)) {
			t.Fatalf("StageC lava did not animate or rewind correctly (classic=%v, %d pixels changed)", classic, changed)
		}
		if !slices.Equal(render(island, 0), render(island, 2)) {
			t.Fatalf("StageC lava spread to the rock using the same base texture (classic=%v)", classic)
		}
	}
}

func checkArenaRepaint(t *testing.T) {
	t.Helper()
	for slot, b := range localTextures.slots {
		if !b.relief.arena() {
			continue
		}
		height := &b.relief.mat.GetMap(rl.MapMetalness).Texture
		original, originalHeight := *slot, *height
		rel, err := texturePNG(b.ref)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(localTextures.root, customFolder, rel)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		for _, size := range []int{32, 64} {
			if err := writePNG(name, image.NewNRGBA(image.Rect(0, 0, size, size))); err != nil {
				t.Fatal(err)
			}
			localTextures.refresh(true)
			if slot.Width != int32(size) || height.Width != int32(2*size) || height.ID == originalHeight.ID {
				t.Fatal("reloaded arena PNG did not update both colour and traced height")
			}
		}
		localTextures.refresh(false)
		if slot.ID != original.ID || height.ID != originalHeight.ID {
			t.Fatal("disabling arena repaint did not restore original height and colour")
		}
		return
	}
	t.Fatal("missing arena height binding")
}

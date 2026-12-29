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

func TestV292IcefieldSkylight(t *testing.T) {
	checkV292Skylight(t, "Icefield")
}

func TestV292TombSkylight(t *testing.T) {
	checkV292Skylight(t, "Tomb")
}

func TestV292GravitySkylight(t *testing.T) {
	checkV292Skylight(t, "Gravity")
}

func TestV292MammothCavern(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original Mammoth geometry")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const width, height = 640, 420 // large enough to use the passage fog atlas
	rl.InitWindow(width, height, "Mammoth ice cavern")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	idx, _ := arenaIndex("Mammoth")
	s := scene{arenaIndex: idx, shader: sh, lights: newSceneLights(sh), smoothModels: true}
	if s.lights == nil {
		t.Fatal("scene shader unavailable")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	s.lights.setEnhancedMaterials(true, true)
	defer s.lights.setEnhancedMaterials(false, false)
	target := rl.LoadRenderTexture(width, height)
	defer rl.UnloadRenderTexture(target)
	render := func(eye, direction rl.Vector3, cached bool) []color.RGBA {
		cam := rl.NewCamera3D(eye, rl.Vector3Add(eye, direction), up, 64, rl.CameraPerspective)
		s.lighting(cam, nil, eye, 0, nil, auraOff)
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		rl.BeginMode3D(cam)
		if cached {
			s.preparePassage(cam)
		}
		s.level.drawScenery()
		s.level.drawDecorLayers(cam) // include the translucent sheet above the pool
		rl.EndMode3D()
		rl.EndTextureMode()
		s.lights.setPassageViewport(0, 0)
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		rl.ImageFlipVertical(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	// Looking up from the centre: compare the accelerated fog to a ray
	// integrated only as far as the rock. Exclude the icicles at the right.
	eye, look := rl.NewVector3(0, 1.6, 0), rl.NewVector3(0, 1, .3)
	roof, reference := render(eye, look, true), render(eye, look, false)
	if !rl.IsRenderTextureValid(s.lights.passage.target) {
		t.Fatal("fog atlas unavailable")
	}
	checkPassageViewport(t, &s)
	var rings int
	for y := 100; y < 360; y++ {
		for x := 25; x < 420; x++ {
			i := y*width + x
			if int(roof[i].R)-int(reference[i].R) > 2 {
				rings++
			}
		}
	}
	if rings > 100 {
		t.Errorf("fog behind the roof brightened %d interior pixels", rings)
	}
	// Compare identical views with and without the local emitters. The
	// upper seam lights the wall; the pendant must also light other meshes.
	look = rl.NewVector3(0, .15, -1)
	withSeams := render(eye, look, true)
	poolEye, poolLook := rl.NewVector3(12, 3, -7), rl.NewVector3(-1, .04, -.1)
	withPendant := render(poolEye, poolLook, true)
	spireEye, spireLook := rl.NewVector3(-21, 3, -1), rl.NewVector3(-.75, .03, -1)
	withSpire := render(spireEye, spireLook, true)
	field := s.level.torches.field
	s.level.torches.field = rl.Texture2D{}
	defer func() { s.level.torches.field = field }()
	withoutSeams := render(eye, look, true)
	withoutPendant := render(poolEye, poolLook, true)
	withoutSpire := render(spireEye, spireLook, true)
	// Even without incident light from the fissures, the pendant itself
	// emits from its root, middle and tip. The wall beside it stays shaded.
	pendant := render(rl.NewVector3(13, 1, -7), rl.NewVector3(-1, .23, -.08), true)
	for _, y := range []int{85, 190, 284} {
		var contrast int
		for x := 300; x < 330; x++ {
			contrast += int(pendant[y*width+x].B) - int(pendant[y*width+x+140].B)
		}
		if contrast/30 < 50 {
			t.Errorf("missing full-surface ice emission at row %d: blue contrast %d", y, contrast/30)
		}
	}
	blueGain := func(on, off []color.RGBA, x0, y0, w, h int) int {
		sum := 0
		for y := y0; y < y0+h; y++ {
			for x := x0; x < x0+w; x++ {
				i := y*width + x
				sum += int(on[i].B) - int(off[i].B)
			}
		}
		return sum / (w * h)
	}
	if wall := blueGain(withSeams, withoutSeams, 140, 135, 290, 20); wall < 35 {
		t.Errorf("missing cold light from the upper seam: wall gain %d", wall)
	}
	floor := blueGain(withPendant, withoutPendant, 280, 320, 100, 55)
	farWall := blueGain(withPendant, withoutPendant, 45, 225, 40, 15)
	if floor < 40 || floor-farWall < 32 {
		t.Errorf("pendant should illuminate the pool locally: floor gain %d, distant wall %d", floor, farWall)
	}
	// The freestanding crystal is a placed model. Its spill should reach
	// the ground beside the base even away from the overhead formation.
	if gain := blueGain(withSpire, withoutSpire, 319, 282, 30, 17); gain < 27 {
		t.Errorf("missing spill beside the placed crystal: blue gain %d", gain)
	}
	// With the local lights removed, the only possible stripes on the
	// west wall are from the grazing sky projection.
	wall := render(rl.NewVector3(-46, 4.80605, 36.5), rl.NewVector3(-1, .4, 0), true)
	var stripes int
	for y := 50; y < 200; y++ {
		for x := 300; x < 600; x++ {
			i := y*width + x
			if d := int(wall[i].B) - int(wall[i+3].B); d < -12 || d > 12 {
				stripes++
			}
		}
	}
	if stripes > 100 {
		t.Errorf("sky stripes on the cavern wall: %d sharp transitions", stripes)
	}
}

// FXAA off and 100% quality send the main scene directly to the window.
// A square shadow pass must not crop that scene or the following HUD.
func checkPassageViewport(t *testing.T, s *scene) {
	t.Helper()
	mask := rl.LoadRenderTexture(512, 512)
	defer rl.UnloadRenderTexture(mask)
	cam := rl.NewCamera3D(up, rl.Vector3{Y: 1, Z: -1}, up, 64, rl.CameraPerspective)
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
	rl.BeginTextureMode(mask)
	rl.ClearBackground(rl.White)
	rl.EndTextureMode()
	rl.BeginMode3D(cam)
	s.preparePassage(cam)
	rl.EndMode3D()
	s.lights.setPassageViewport(0, 0)
	rl.DrawRectangle(int32(rl.GetScreenWidth())-16, 0, 16, 16, rl.Lime)
	rl.DrawRenderBatchActive()
	frame := rl.LoadImageFromScreen()
	rl.EndDrawing()
	defer rl.UnloadImage(frame)
	if got := rl.GetImageColor(*frame, frame.Width-8, 8); got.G < 130 || got.R > 80 {
		t.Errorf("window cropped after shadow and fog passes, corner pixel %v", got)
	}
}

func checkV292Skylight(t *testing.T, name string) {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original arena geometry")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(900, 540, name+" skylight")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	idx, _ := arenaIndex(name)
	s := scene{arenaIndex: idx, shader: sh, lights: newSceneLights(sh), smc: classes[0].body(), smoothModels: true, filter: trilinear}
	if s.lights == nil {
		t.Fatal("scene shader unavailable")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	iceHall := s.level.hallSkylight
	if iceHall != (name == "Icefield") || s.level.sunShadow.grid.W <= 0 {
		t.Fatal("incorrect skylight setup")
	}
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	s.lights.setEnhancedMaterials(true, true)
	defer s.lights.setEnhancedMaterials(false, false)
	s.pos = rl.NewVector3(-12, 8, 0)
	s.onFloor = true
	cam := rl.NewCamera3D(rl.NewVector3(-18, 10.1, 1.5), rl.NewVector3(9, 13, -1), up, 67, rl.CameraPerspective)
	if name == "Tomb" {
		s.pos = rl.NewVector3(-2, 10, -83)
		cam.Position, cam.Target = rl.NewVector3(-1.5, 11.8, -77), rl.NewVector3(0, 16, -110)
	}
	if name == "Gravity" {
		s.pos = rl.NewVector3(-5, -32, 1)
		cam.Position, cam.Target = rl.NewVector3(-12, -29.5, 1), rl.NewVector3(15, -29.8, -.5)
	}
	target := rl.LoadRenderTexture(900, 540)
	defer rl.UnloadRenderTexture(target)
	grid := s.level.sunShadow.grid
	render := func(enabled bool) []color.RGBA {
		s.level.hallSkylight = enabled && iceHall
		s.level.sunShadow.grid = grid
		if !enabled {
			s.level.sunShadow.grid.W = 0
		}
		shadow := s.actorShadow(s.actor, s.pos, s.poseFacing(), cam)
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(cam, shadow, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		rl.ImageFlipVertical(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	before, after := render(false), render(true)
	var dark, bright int
	for i, c := range after {
		diff := int(c.G) - int(before[i].G)
		if diff < -8 {
			dark++
		}
		if diff > 8 {
			bright++
		}
	}
	if dark < 2500 || iceHall && bright < 1000 {
		t.Fatalf("missing sheltered stone or skylight: %d darker, %d brighter pixels", dark, bright)
	}
	green := func(frame []color.RGBA, x, y int) int {
		var sum int
		for dy := -2; dy < 2; dy++ {
			for dx := -8; dx <= 8; dx++ {
				sum += int(frame[(y+dy)*900+x+dx].G)
			}
		}
		return sum / (4 * 17)
	}
	if name == "Icefield" {
		// At noon the triangles on these two open slopes all face the
		// sun. Compare each former dark seam to the same material just
		// to either side, without relying on an absolute snow brightness.
		s.level.skySeconds = 0
		checkSlope := func(eye, look rl.Vector3, seams [][2]int) {
			cam = rl.NewCamera3D(eye, rl.Vector3Add(eye, look), up, 65, rl.CameraPerspective)
			frame := render(true)
			var contrast int
			for _, seam := range seams {
				x, y := seam[0], seam[1]
				nearby := (green(frame, x-16, y) + green(frame, x+16, y)) / 2
				contrast += nearby - green(frame, x, y)
			}
			if mean := contrast / len(seams); mean > 25 {
				t.Errorf("open slope at %v has dark triangle edges: mean contrast %d", eye, mean)
			}
		}
		checkSlope(rl.NewVector3(110, 7, -8), rl.NewVector3(1, .27, .3), [][2]int{{372, 395}, {178, 231}, {320, 305}, {152, 283}})
		checkSlope(rl.NewVector3(74, 6, -85), rl.NewVector3(-1, .27, -.35), [][2]int{{333, 434}, {104, 404}, {269, 430}, {161, 408}})
	}
	if name == "Tomb" {
		// Two stretches of the same floor, at the same depth. The patch
		// on the right receives noon sun through a hole in the pitched roof.
		if green(after, 600, 368)-green(after, 430, 368) < 55 {
			t.Fatal("no localized patch below the broken roof")
		}
		s.level.skySeconds = 40 * skyCycleSeconds / 360
		later := render(true)
		if green(after, 600, 368)-green(later, 600, 368) < 35 {
			t.Fatal("sunlight stayed on the same patch as the sun moved")
		}
		// In the closed passage, the former noon leak lit both joints.
		// Sample stone along the joint rather than one texel of mortar.
		s.level.skySeconds = 0
		cam = rl.NewCamera3D(rl.NewVector3(-21.333334, 3.65, .833334), rl.NewVector3(-20, 4.70, 1.7242393), up, 70, rl.CameraPerspective)
		checkJoint := func(intercept, slope float32) {
			frame := render(true)
			var sum, samples int
			for x := 190; x <= 610; x += 5 {
				sum += green(frame, x, int(intercept+slope*float32(x)))
				samples++
			}
			if mean := sum / samples; mean > 115 {
				t.Errorf("closed passage joint admits daylight: mean green %d", mean)
			}
		}
		checkJoint(33, .43)
		floor := s.level.hit(cam.Position, down)
		if !floor.Hit {
			t.Fatal("missing passage floor")
		}
		cam.Position.Y, cam.Target.Y = floor.Point.Y+1.45, floor.Point.Y+.08
		checkJoint(489, -.46)
	}
	if name == "Gravity" {
		s.level.skySeconds = skyCycleSeconds / 2
		night := render(true)
		if green(after, 431, 350)-green(after, 341, 350) < 30 || green(night, 431, 350)-green(night, 341, 350) < 10 {
			t.Fatal("the vertical light well is missing from the lower floor")
		}
		if abs32(float32(green(after, 696, 200)-green(night, 696, 200))) > 8 {
			t.Fatal("the solar clock changed the exposure of a covered pillar")
		}
	}
	s.classicLight = true
	if !slices.Equal(render(false), render(true)) {
		t.Fatal("skylight changed classic render")
	}
}

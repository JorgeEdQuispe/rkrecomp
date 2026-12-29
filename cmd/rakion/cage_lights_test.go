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

func TestPanelDepthKeepsNearestOccluder(t *testing.T) {
	atlas := image.NewNRGBA(image.Rect(0, 0, 2*panelTile, panelTile))
	for i := range atlas.Pix {
		atlas.Pix[i] = 255
	}
	for _, y := range []float32{-9, -4, -12} {
		paint := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		paint.SetNRGBA(0, 0, color.NRGBA{R: 42, G: byte(-y), B: 79, A: 255})
		writePanelTriangle(atlas, 1, rl.NewVector3(-2, y, -2), rl.NewVector3(2, y, -2), rl.NewVector3(0, y, 2), paint, [3][2]float32{})
	}
	if c := atlas.NRGBAAt(panelTile+panelTile/2, panelTile/2).R; c != 32 {
		t.Fatalf("receiver under platform saw depth %d instead of 4 m", c)
	}
	if atlas.NRGBAAt(panelTile/2, panelTile/2).R != 255 || atlas.NRGBAAt(panelTile+1, 1).R != 255 {
		t.Fatal("blocker affected another lamp or an unobstructed ray")
	}
	if hit := atlas.NRGBAAt(panelTile+panelTile/2, panelTile/2); hit.G != 42 || hit.B != 4 || hit.A != 79 {
		t.Fatalf("glass must reflect the nearest surface colour, got %v", hit)
	}
}

func TestV292CageCeilingLights(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original Cage and ceiling fixtures")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(900, 580, "Cage panel lighting")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	s := scene{arenaIndex: 0, shader: sh, lights: newSceneLights(sh), smoothModels: true, filter: trilinear, smc: classes[1].body()}
	if s.lights == nil {
		t.Fatal("scene shader did not compile")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	fixtures := s.level.ceiling
	if s.level.outdoors {
		t.Fatal("Cage must keep its indoor lighting throughout the outdoor sky cycle")
	}
	if len(fixtures.panels) != 8 || fixtures.depth.ID == 0 {
		t.Fatal("missing placed panel sources or occluders")
	}
	defer func() { s.level.ceiling = fixtures }()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	s.lights.setEnhancedMaterials(true, true)
	defer s.lights.setEnhancedMaterials(false, false)
	s.pos = s.level.hit(rl.NewVector3(-32, 5, 31), down).Point
	s.onFloor = true
	camera := rl.NewCamera3D(rl.NewVector3(-35, 3.7, 35), rl.NewVector3(-21, 4.1, 18), up, 66, rl.CameraPerspective)
	target := rl.LoadRenderTexture(900, 580)
	defer rl.UnloadRenderTexture(target)
	render := func(room ceilingLights) []color.RGBA {
		s.level.ceiling = room
		shadow := s.actorShadow(s.actor, s.playerDrawPos(), s.poseFacing(), camera)
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(camera, shadow, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	old := render(ceilingLights{})
	room := render(fixtures)
	var oldSum, roomSum int
	for i, p := range room {
		oldSum += int(old[i].G)
		roomSum += int(p.G)
	}
	ratio := float64(roomSum) / float64(oldSum)
	if ratio < .50 || ratio > .92 {
		t.Fatalf("unexpected room exposure relative to exterior: %.2f", ratio)
	}
	if !slices.Equal(old, render(ceilingLights{})) {
		t.Fatal("room light leaked into exterior")
	}
	s.level.ceiling = fixtures
	s.level.advanceSky(skyCycleSeconds / 2)
	var nightSum int
	for _, p := range render(fixtures) {
		nightSum += int(p.G)
	}
	if nightSum >= 3*roomSum/4 {
		t.Fatalf("skylit room stayed bright at midnight: noon %d, midnight %d", roomSum, nightSum)
	}
	s.classicLight = true
	if !slices.Equal(render(fixtures), render(ceilingLights{})) {
		t.Fatal("ceiling light altered classic mode")
	}
}

func TestV292EightArenasCeilingLights(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original EightArenas and ceiling fixtures")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(320, 240, "EightArenas ceiling panels")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	index, err := arenaIndex("EightArenas")
	if err != nil {
		t.Fatal(err)
	}
	s := scene{arenaIndex: index, shader: sh, lights: newSceneLights(sh)}
	if s.lights == nil {
		t.Fatal("scene shader did not compile")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	room := s.level.ceiling
	if len(room.panels) != 6 || room.depth.ID == 0 || s.level.sunShadow.depth.ID == 0 {
		t.Fatal("EightArenas needs both its six ceiling lights and its outdoor shadows")
	}
	p := room.panels[0]
	s.pos = rl.NewVector3(p.X, p.Y-5, p.Z)
	camera := rl.NewCamera3D(s.pos, rl.NewVector3(p.X+.5, p.Y, p.Z), up, 75, rl.CameraPerspective)
	target := rl.LoadRenderTexture(320, 240)
	defer rl.UnloadRenderTexture(target)
	defer func() { s.level.ceiling = room }()
	brightness := func(fixtures ceilingLights) int {
		s.level.ceiling = fixtures
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(camera, false, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		var sum int
		for _, pixel := range pixels {
			sum += int(pixel.G)
		}
		return sum
	}
	lit := brightness(room)
	if unlit := brightness(ceilingLights{}); lit <= unlit {
		t.Fatalf("ceiling view did not brighten: panels %d, baseline %d", lit, unlit)
	}
	s.level.skySeconds = skyCycleSeconds / 2
	if night := brightness(room); night >= 3*lit/4 {
		t.Fatalf("window glass stayed bright at midnight: noon %d, midnight %d", lit, night)
	}
	// Sight the moon through the middle of one pane, not through the bars
	// at the centre of the fixture. Dark blue paint cannot pass this check.
	camera.Target = rl.NewVector3(p.X+.55, p.Y, p.Z+.45)
	camera.Position = rl.Vector3Add(camera.Target, rl.Vector3Scale(skySun(s.level.skySeconds), 3))
	brightness(room)
	img := rl.LoadImageFromTexture(target.Texture)
	defer rl.UnloadImage(img)
	pixels := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(pixels)
	center := 120*320 + 160
	if int(pixels[center].G)-int(pixels[center+10].G) < 45 {
		t.Fatalf("moon not visible through pane: disc %v, adjacent sky %v", pixels[center], pixels[center+10])
	}
}

func TestV292SnakeWindows(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original Snake brushwork and beam placements")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(320, 240, "Snake windows")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	index, err := arenaIndex("Snake")
	if err != nil {
		t.Fatal(err)
	}
	s := scene{arenaIndex: index, shader: sh, lights: newSceneLights(sh)}
	if s.lights == nil {
		t.Fatal("missing scene shader")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	room := s.level.ceiling
	if len(room.panels) != 5 || room.glass.MeshCount == 0 || room.depth.ID == 0 {
		t.Fatal("missing slits or ceiling well")
	}
	target := rl.LoadRenderTexture(320, 240)
	defer rl.UnloadRenderTexture(target)
	meanBlue := func(camera rl.Camera3D, seconds float64, sample image.Rectangle) int {
		s.level.skySeconds = seconds
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(camera, false, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		sum := 0
		for y := sample.Min.Y; y < sample.Max.Y; y++ {
			for x := sample.Min.X; x < sample.Max.X; x++ {
				sum += int(pixels[y*320+x].B)
			}
		}
		return sum / (sample.Dx() * sample.Dy())
	}
	walls := 0
	for i, p := range room.panels {
		f := room.frames[i]
		pos := rl.NewVector3(p.X, p.Y, p.Z)
		from := rl.NewVector3(.06, -8, -.2)
		if f.Z != 0 {
			walls++
			from = rl.NewVector3(0, -.6, -3)
		}
		camera := rl.NewCamera3D(rl.Vector3Add(pos, from), pos, up, 60, rl.CameraPerspective)
		// Sample several panes so a glazing bar at the centre is harmless.
		pane := image.Rect(151, 96, 169, 144)
		if day, night := meanBlue(camera, 0, pane), meanBlue(camera, skyCycleSeconds/2, pane); day-night < 35 {
			t.Fatalf("window at %v: blue at noon %d, midnight %d", pos, day, night)
		}
	}
	if walls != 4 {
		t.Fatalf("expected four wall windows, got %d", walls)
	}
	// The red spawn room has an opaque roof. Its west wall must not pick up
	// bands of exterior light through its back face as the solar clock moves.
	s.lights.setEnhancedMaterials(true, true)
	defer s.lights.setEnhancedMaterials(false, false)
	camera := rl.NewCamera3D(rl.NewVector3(23, 7.1, 38), rl.NewVector3(16, 12, 36), up, 64, rl.CameraPerspective)
	wall := image.Rect(30, 93, 99, 107)
	night := meanBlue(camera, skyCycleSeconds/2, wall)
	for _, sec := range []float64{0, 310} {
		if daylight := meanBlue(camera, sec, wall); daylight > night+3 {
			t.Errorf("exterior light on covered Snake wall at %.0f s: blue %d, midnight %d", sec, daylight, night)
		}
	}
}

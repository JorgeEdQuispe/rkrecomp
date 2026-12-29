package main

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestCelestialEvents(t *testing.T) {
	for command, event := range map[string]apsis{"/tiempo perihelio": nearSun, "/tiempo superluna": nearMoon} {
		s := scene{level: &geometry{outdoors: true, skySpeed: 0}}
		if _, ok := s.consoleCommand(command); !ok {
			t.Fatal(command)
		}
		peak := s.level.skySeconds
		largest, glow := event.appearance(peak)
		smallest, dim := event.appearance(peak + event.period*skyCycleSeconds*.5)
		if math.Abs(float64(largest/smallest)-event.maxRatio) > 1e-5 || glow != 1 || dim != 0 || s.level.skySpeed != 0 {
			t.Fatal(command, largest, smallest, glow, dim)
		}
		s.level.skySeconds = peak - 13
		s.level.skySpeed = 10
		if s.level.advanceSky(.2) == "" || s.level.advanceSky(.2) != "" {
			t.Fatal("missing or repeated event notice", command)
		}
		s.level.skySeconds = peak + 1
		s.consoleCommand(command)
		if math.Abs(s.level.skySeconds-peak-event.period*skyCycleSeconds) > .00001 {
			t.Fatal("did not reach next event", command)
		}
	}
}

func TestV292IcefieldSkyCycle(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the original Icefield map")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(720, 432, "Icefield sky cycle")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	s := scene{level: &geometry{}, lights: newSceneLights(sh)}
	if s.lights == nil {
		t.Fatal("scene lighting shader unavailable")
	}
	defer s.lights.close()
	defer s.level.unload()
	if err := importArena(filepath.Join(dir, "LevelsSV.xfs"), "Icefield", s.level, false); err != nil {
		t.Fatal(err)
	}
	s.level.applyShader(sh)
	// Aim through the pillars rather than comparing two clear-sky frames.
	cam := rl.NewCamera3D(rl.NewVector3(-6, 5.4, 96), rl.NewVector3(-5.5, 10, 85), up, 68, rl.CameraPerspective)
	target := rl.LoadRenderTexture(720, 432)
	defer rl.UnloadRenderTexture(target)
	render := func(seconds float64) []color.RGBA {
		s.level.skySeconds = seconds
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(cam, false, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		rl.ImageFlipVertical(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	day := render(0)
	dusk := render(skyCycleSeconds * .25)
	night := render(skyCycleSeconds * .50)
	nextDay := render(skyCycleSeconds)
	var open, changed int
	for i, c := range day[:720*64] {
		if c == slate {
			open++
		}
		if int(c.B)-int(night[i].B) > 35 && dusk[i] != night[i] {
			changed++
		}
	}
	if open > 720*6 || changed < 720*32 {
		t.Fatalf("sky missing or static: %d clear, %d day/night changes", open, changed)
	}
	if slices.Equal(day[:720*64], nextDay[:720*64]) {
		t.Fatal("cloud field did not move between two solar noons")
	}
	overcast := render(2 * skyCycleSeconds)
	// Same camera and noon light direction. The upper sky should lose its
	// clear-day blue when the independent weather cycle closes over.
	var blueLost int
	for i, c := range day[:720*64] {
		if (int(c.B)-int(c.R))-(int(overcast[i].B)-int(overcast[i].R)) > 25 {
			blueLost++
		}
	}
	if blueLost < 720*16 {
		t.Fatalf("overcast noon still looks clear: %d pixels lost blue", blueLost)
	}
	// Sun and moon exchange roles at the horizon. The exposure must not
	// jump between consecutive frames at either crossing.
	for _, seconds := range []float64{skyCycleSeconds * .25, skyCycleSeconds * .75} {
		a, b := render(seconds-.02), render(seconds+.02)
		var delta int
		for i, c := range a {
			delta += int(abs32(float32(c.G) - float32(b[i].G)))
		}
		if delta > len(a) {
			t.Fatalf("exposure jumped at %.0fs", seconds)
		}
	}
	// From this clearing the next noon has thin cloud in front of the
	// sun. Its disc must be distinguishable from the surrounding halo.
	if msg, ok := s.consoleCommand("/tiempo dia"); !ok {
		t.Fatal(msg)
	}
	cam.Target = rl.Vector3Add(cam.Position, skySun(s.level.skySeconds))
	solar := render(s.level.skySeconds)
	center := 216*720 + 360
	if int(solar[center].R) < 225 || int(solar[center].R)-int(solar[center+14].R) < 20 {
		t.Fatal("midday sun lost in the cloud halo")
	}
	if msg, ok := s.consoleCommand("/tiempo superluna"); !ok {
		t.Fatal(msg)
	}
	// The moon rises behind a pillar at ground level. Measure the disc
	// above it so a foreground capital is not mistaken for the lunar limb.
	cam.Position.Y += 25
	cam.Target = rl.Vector3Subtract(cam.Position, skySun(s.level.skySeconds))
	moon := render(s.level.skySeconds)
	// At 68° vertical FOV the enlarged disc spans ~29 pixels on this
	// target. Check both limbs against the halo, not just the bright centre.
	for _, side := range []int{-1, 1} {
		if int(moon[center+side*11].G)-int(moon[center+side*19].G) < 55 {
			t.Fatal("full moon disc too small in the gameplay view")
		}
	}
}

func TestV292StageSkyLayers(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the StageC sky brushes and prop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(480, 270, "StageC sky")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	s := scene{level: &geometry{}, lights: newSceneLights(sh)}
	if s.lights == nil {
		t.Fatal("scene lighting shader unavailable")
	}
	defer s.lights.close()
	defer s.level.unload()
	if err := importArena(filepath.Join(dir, "LevelsSV.xfs"), "StageC", s.level, false); err != nil {
		t.Fatal(err)
	}
	s.level.applyShader(sh)
	// The original backdrop is a dome off the playable island. Its additive
	// brush and translucent prop must not appear in front of the moving sky.
	cam := rl.NewCamera3D(rl.NewVector3(6.6, 18.8, -40), rl.NewVector3(192, 44, -96), up, 18, rl.CameraPerspective)
	target := rl.LoadRenderTexture(480, 270)
	defer rl.UnloadRenderTexture(target)
	render := func() []color.RGBA {
		rl.BeginTextureMode(target)
		rl.ClearBackground(slate)
		s.drawWorld(cam, false, 0)
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	day := render()
	if !s.level.outdoors || s.lights.sky.noise.ID == 0 || len(s.level.decorLayers) == 0 {
		t.Fatal("missing outdoor sky or backdrop layers")
	}
	s.level.decorLayers = nil
	background := render()
	changed := 0
	for i, pixel := range day {
		if pixel != background[i] {
			changed++
		}
	}
	if changed != 0 {
		t.Fatalf("floating dome covers %d pixels of sky", changed)
	}
}

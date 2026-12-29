package main

import (
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A filtered, almost-clear texel must not write depth in front of a hero
// drawn later. Reversing the draw order must give the same framebuffer.
func TestIcefieldCobwebCoverage(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original cobweb mesh and texture")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(192, 192, "Icefield cobweb coverage")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	file, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	parts, err := pack.ReadCostume("modelssv/objects/icefield/cobweb01/cobweb01.smc")
	if err != nil {
		t.Fatal(err)
	}
	web, err := uploadArenaParts("", pack, parts, false)
	if err != nil {
		t.Fatal(err)
	}
	defer unloadTexturedModel(web)
	setModelShader(web, sh)
	bilinear.filterModel(web, "")
	hero, err := pack.ReadCostume(standardMage)
	if err != nil {
		t.Fatal(err)
	}
	actor, _, err := animateParts(pack, standardMage, hero)
	if err != nil {
		t.Fatal(err)
	}
	defer unloadTexturedModel(actor)
	setModelShader(actor, sh)
	rt := rl.LoadRenderTexture(192, 192)
	defer rl.UnloadRenderTexture(rt)
	cam := rl.NewCamera3D(rl.NewVector3(0, .8, 2.6), rl.NewVector3(0, .8, 0), up, 38, rl.CameraPerspective)
	render := func(angle float32, webFirst, withWeb bool) []color.RGBA {
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.DarkGreen)
		rl.BeginMode3D(cam)
		drawWeb := func() {
			drawBM(web, rl.NewVector3(0, .8, .7), rl.NewVector3(1, 0, 0), angle, rl.NewVector3(1, 1, 1), rl.White)
		}
		if withWeb && webFirst {
			drawWeb()
		}
		drawBM(actor, rl.Vector3{}, up, 180, rl.NewVector3(1, 1, 1), rl.White)
		if withWeb && !webFirst {
			drawWeb()
		}
		rl.EndMode3D()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(rt.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	bare := render(0, false, false)
	for _, angle := range []float32{90, -90} {
		before, after := render(angle, true, true), render(angle, false, true)
		if !slices.Equal(before, after) {
			t.Fatal("web blocked the actor through its transparent texels", angle)
		}
		covered, visible := 0, 0
		for i, pixel := range bare {
			if pixel == rl.DarkGreen {
				continue
			}
			if before[i] == pixel {
				visible++
			} else {
				covered++
			}
		}
		if covered < 10 || visible < 100 {
			t.Fatal("missing strands or hidden hero", angle, covered, visible)
		}
	}
}

func TestV292EquipmentSurfaceFlags(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original equipment models")
	}
	file, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, p := range []string{"modelssv/players/mage/chaos/body.bm", "modelssv/players/battlebow/standard/02_helmet/helmet_08/helmet.bm"} {
		data, err := pack.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		m, err := rkassets.ReadMesh16(data)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(m.Surfaces, func(s rkassets.Surface) bool {
			return s.Visibility.Alpha == rkassets.Opaque && s.Visibility.DoubleSided
		}) {
			t.Fatal("lost two-sided opaque surface", p)
		}
	}
}

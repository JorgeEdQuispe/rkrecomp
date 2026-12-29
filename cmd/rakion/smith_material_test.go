package main

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestSmithNarrowBevel(t *testing.T) {
	bounds := image.Rect(0, 0, 256, 128)
	paint := image.NewNRGBA(bounds)
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			c := byte(112)
			if y >= 30 && y <= 32 {
				c = 218
			}
			paint.SetNRGBA(x, y, color.NRGBA{c, c, c, 255})
		}
	}
	const ref = "modelssv/players/blacksmith/standard/03_shoulder/shoulder_06/blacksmith_shoulder.tex"
	normals := smithDetailMap(paint, smithSurfaces(ref, paint, rl.White, false))
	if normals.Bounds() != bounds || normals.NRGBAAt(32, 16).G != 128 ||
		normals.NRGBAAt(32, 29).G >= 80 || normals.NRGBAAt(32, 33).G <= 176 {
		t.Fatal("the narrow bevel must retain both slopes at native texture resolution")
	}
}

func TestSmithVectorShoulder(t *testing.T) {
	review := smithCatalog[smithShoulder06]
	mask := image.NewGray(image.Rectangle{Max: review.Size})
	for i := range mask.Pix {
		mask.Pix[i] = 255
	}
	paint := image.NewNRGBA(mask.Rect)
	surfaces := smithSurfaces(smithShoulder06, paint, rl.White, false)
	field := review.heightMap(smithShoulder06, paint, mask, true, surfaces)
	if field.Rect.Size() != image.Pt(256, 256) {
		t.Fatal("missing vector shoulder field")
	}
	// Even on flat paint, the two portions of the brass rim between the
	// old detector's short ridges must stand above the inset steel panel.
	panel := field.NRGBAAt(134, 128).R
	for _, p := range []image.Point{{80, 176}, {140, 176}, {199, 156}} {
		if field.NRGBAAt(p.X, p.Y).R <= panel+30 {
			t.Fatal("broken vector rim at", p)
		}
	}
	override := review.heightMap(smithShoulder06, paint, mask, false, surfaces)
	if override.Rect != paint.Rect || override.NRGBAAt(40, 88).R != override.NRGBAAt(67, 64).R {
		t.Fatal("replacement texture inherited the original shoulder tracing")
	}
}

func TestV292SmithMaterialInventory(t *testing.T) {
	for ref, a := range smithCatalog {
		if a.Models > 0 {
			layer := smithLayers[ref]
			if layer == nil || layer().pixels.Rect.Size() != a.Size.Mul(2) {
				t.Fatalf("missing reviewed vector layer: %s", ref)
			}
		}
	}
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the v292 models archive")
	}
	var catalog bytes.Buffer
	if err := reviewMaterials(dir, "blacksmith", "", &catalog); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(catalog.Bytes(), smithCatalogJSON) {
		t.Fatal("the shipped catalogue differs from the original smith meshes and detector")
	}
	// A used atlas without narrow crests still needs displacement across
	// its UV islands. Colour alone cannot verify this, so test the height map.
	f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, model := range []string{classes[4].body(), classes[4].weaponFile(0), classes[4].weaponFile(1), "modelssv/players/blacksmith/chaos/blacksmith.smc"} {
		parts, err := pack.ReadCostume(model)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			for _, s := range part.Mesh.Surfaces {
				if !physicalSurface(s.Visibility) {
					continue
				}
				ref := part.Textures[strings.ToLower(s.Texture)]
				a := smithCatalog[ref]
				if a.Models == 0 || smithFinish(ref, s.Visibility) == paintedFinish {
					t.Fatalf("missing physical surface: %s", ref)
				}
				img, err := pack.TextureImage(ref)
				if err != nil {
					t.Fatal(err)
				}
				mask := occupiedAtlas(parts, ref, nil, a.Size)
				field := baseRelief(img, mask)
				if bytes.Count(field.Pix, []byte{0}) == len(field.Pix) {
					t.Fatalf("empty full-surface field for %s", ref)
				}
			}
		}
	}
}

func TestV292SmithMaterialZones(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the original v292 atlases")
	}
	f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, tc := range []struct {
		set  string
		x, y float32
		want smithSubstance
	}{
		{"18", .48, .25, ironPlate}, {"18", .48, .63, woven}, {"18", .22, .90, plush},
		{"19", .52, .84, antler}, {"19", .79, .20, plush},
		{"10", .36, .84, leather}, {"12", .26, .15, bone},
		{"17", .51, .14, ice}, {"20", .51, .14, ice}, {"21", .51, .14, beryl}, {"21", .80, .48, frozenShell},
	} {
		ref := smithPrefix + "standard/02_helmet/helmet_" + tc.set + "/blacksmith_helmet.tex"
		paint, err := pack.TextureImage(ref)
		if err != nil {
			t.Fatal(err)
		}
		surfaces := smithSurfaces(ref, paint, rl.White, false)
		size := paint.Rect.Size()
		if got := surfaces.response(int(tc.x*float32(size.X)), int(tc.y*float32(size.Y)), size); got != smithResponses[tc.want] {
			t.Fatalf("%s at %.2f,%.2f: %+v, want %+v", ref, tc.x, tc.y, got, smithResponses[tc.want])
		}
	}
	ref := smithPrefix + "standard/05_item/weapon_primary/primary_05/blacksmith_maul.tex"
	paint, err := pack.TextureImage(ref)
	if err != nil {
		t.Fatal(err)
	}
	blue := smithSurfaces(ref, paint, rl.White, false)
	green := smithSurfaces(ref, paint, color.RGBA{255, 255, 50, 255}, false)
	found := false
	for i, id := range blue.ids.Pix {
		want := smithSubstance(id)
		if want == ice {
			want = beryl
			found = true
		}
		if smithSubstance(green.ids.Pix[i]) != want {
			t.Fatal("Beryl dye changed the wrong material")
		}
	}
	if !found {
		t.Fatal("missing crystalline island on the shared weapon")
	}
}

func TestSmithIceMaskOnRepaint(t *testing.T) {
	// Identical paint at a different resolution: only the material ID in
	// the source UV layout can distinguish a fracture from a shiny gem.
	ids := image.NewGray(image.Rect(0, 0, 4, 1))
	copy(ids.Pix, []byte{byte(ice), byte(beryl), byte(frozenShell), byte(woven)})
	paint := image.NewNRGBA(image.Rect(0, 0, 8, 2))
	for i := range paint.Pix {
		paint.Pix[i] = 255
	}
	detail := smithDetailMap(paint, smithSurfaceMap{ids})
	for x := 0; x < paint.Rect.Dx(); x++ {
		marker := detail.NRGBAAt(x, 1).A
		if (marker < 18) != (x < 2) || x >= 2 && marker < 158 {
			t.Fatalf("unexpected ice/cavity encoding at x=%d: %d", x, marker)
		}
	}
}

func TestV292SmithMaterialPreview(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the v292 blacksmith and maul")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(320, 320, "Smith material comparison")
	defer rl.CloseWindow()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	s := scene{smc: classes[4].body(), shader: shader, lights: newSceneLights(shader), smoothModels: true}
	if s.lights == nil {
		t.Fatal("material shader did not compile")
	}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer func() { s.actor.unload() }()
	maul := s.actor.weapons[0].GetMaterials()[0]
	if maul.Params[3] != lameFinish || maul.GetMap(rl.MapNormal).Texture.Mipmaps <= 1 || maul.GetMap(rl.MapMetalness).Texture.Mipmaps <= 1 {
		t.Fatal("maul is missing its filtered relief map")
	}
	target := rl.LoadRenderTexture(320, 320)
	defer rl.UnloadRenderTexture(target)
	cam := rl.NewCamera3D(rl.NewVector3(0, 1.25, 3.5), rl.NewVector3(0, 1, 0), up, 40, rl.CameraPerspective)
	s.facing = 155
	render := func(on, shadows bool) []color.RGBA {
		s.lights.setEnhancedMaterials(on, false)
		shadow := shadows && s.actorShadow(s.actor, s.playerDrawPos(), s.poseFacing(), cam)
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
	before := render(false, false)
	after := render(true, false)
	changed := 0
	for i, c := range before {
		if c != after[i] {
			changed++
		}
	}
	if changed < 300 || !slices.Equal(before, render(false, false)) {
		t.Fatalf("material comparison didn't visibly change and restore the same pose (%d pixels changed)", changed)
	}
	// No scenery: a shadow can only land on the posed character or maul.
	shaded := render(true, true)
	darker := 0
	for i, c := range after {
		if int(c.R)-int(shaded[i].R) >= 8 {
			darker++
		}
	}
	if darker < 20 || !slices.Equal(after, render(true, false)) {
		t.Fatalf("expected visible, reversible self-shadow on the smith (%d pixels darkened)", darker)
	}
	s.smc = strings.Replace(classes[4].body(), "/body_00/", "/body_08/", 1)
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	if s.actor.motion == nil || len(s.actor.motion.midpoints) == 0 {
		t.Fatal("fitted coraza lost its animated tessellation")
	}
	// Read projected depth, not colour: stronger highlights alone must
	// never pass as displaced geometry. Compare twice on the same pose.
	depth := func(raised bool) []color.RGBA {
		s.lights.setEnhancedMaterials(true, raised)
		if !s.actorShadow(s.actor, s.playerDrawPos(), -120, cam) {
			t.Fatal("missing smith shadow pass")
		}
		img := rl.LoadImageFromTexture(s.lights.mask.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	for _, time := range []float64{0, .38} {
		s.actor.motion.time = time
		s.actor.motion.sample(s.actor.model)
		flat, raised := depth(false), depth(true)
		different := 0
		for i := range flat {
			if flat[i] != raised[i] {
				different++
			}
		}
		if different < 15 || !slices.Equal(flat, depth(false)) {
			t.Fatalf("unexpected change to plate depth at %.2fs: %d texels", time, different)
		}
		// The plate lips may change the silhouette. Background appearing
		// inside a previously solid area, however, means a joint opened.
		width := int(s.lights.mask.Texture.Width)
		for i, c := range raised {
			if c != rl.White || flat[i] == rl.White || i < width+1 || i >= len(flat)-width-1 || i%width == 0 || i%width == width-1 {
				continue
			}
			inside := true
			for y := -1; y <= 1; y++ {
				for x := -1; x <= 1; x++ {
					if flat[i+y*width+x] == rl.White {
						inside = false
					}
				}
			}
			if inside {
				t.Fatalf("relief opened a hole at %d,%d in pose %.2fs", i%width, i/width, time)
			}
		}
	}
}

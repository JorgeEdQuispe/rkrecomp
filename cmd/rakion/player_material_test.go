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
	"rakion/internal/rkassets"
)

// Flat paint removes highlights as a source of height. Each pair straddles
// an actual worn boundary in native v292 UVs; both original and repainted
// surfaces must lift the garment and leave exposed skin at rest.
func TestGarmentContactDepth(t *testing.T) {
	for _, tc := range []struct {
		class, number string
		skin, garment image.Point
	}{
		{"ninja", "02", image.Pt(61, 136), image.Pt(61, 133)},       // narrow waist lace
		{"ninja", "09", image.Pt(15, 94), image.Pt(19, 91)},         // crossing neck straps
		{"ninja", "09", image.Pt(80, 320), image.Pt(80, 331)},       // stocking cuff
		{"battlebow", "19", image.Pt(20, 169), image.Pt(27, 168)},   // Rudolf hem
		{"ninja", "19", image.Pt(88, 85), image.Pt(185, 369)},       // painted underarm shadow
		{"ninja", "19", image.Pt(163, 388), image.Pt(185, 369)},     // shaded cutout
		{"battlebow", "08", image.Pt(156, 127), image.Pt(142, 107)}, // Divinity gilt beside the black inset
	} {
		ref := "modelssv/players/" + tc.class + "/standard/01_body/body_" + tc.number + "/" + tc.class + "_body.tex"
		contact := garmentContacts[ref]()
		size := contact.distance.Rect.Size()
		paint := image.NewNRGBA(contact.distance.Rect)
		for i := range paint.Pix {
			paint.Pix[i] = 255
		}
		surfaces := playerSurfaces(ref, paint, rl.White, false)
		review := playerCatalog[ref]
		mask := image.NewGray(image.Rectangle{Max: review.Size})
		for i := range mask.Pix {
			mask.Pix[i] = 255
		}
		for _, original := range []bool{true, false} {
			h := review.heightMap(ref, paint, mask, original, surfaces)
			if h.Rect.Size() != size || h.NRGBAAt(tc.skin.X, tc.skin.Y).R != 0 || h.NRGBAAt(tc.garment.X, tc.garment.Y).R < 12 {
				t.Fatalf("%s: expected native-resolution thickness on garment only", ref)
			}
		}
	}
}

// Verify depth, not lighting: a colour change alone would also pass if a
// new class had a normal map but no tessellated vertices or height sampler.
func TestV292PlayerDisplacement(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 player models")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(400, 400, "Player displacement")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	lights := newSceneLights(sh)
	if lights == nil {
		t.Fatal("missing material shader")
	}
	defer lights.close()
	defer lights.setEnhancedMaterials(false, false)
	cam := rl.NewCamera3D(rl.NewVector3(.4, 1.2, 2.6), rl.NewVector3(0, .95, 0), up, 40, rl.CameraPerspective)
	pack := filepath.Join(dir, "ModelsSV.xfs")
	s := scene{shader: sh, lights: lights, smoothModels: true, actor: &geometry{actorPack: pack}}
	if err := s.loadWardrobe(); err != nil {
		t.Fatal(err)
	}
	for _, class := range classes[:4] {
		sets := costumeSets(&class, s.wardrobe)
		if len(sets) != 19 {
			t.Fatalf("%s: expected 19 outfits, got %d", class.id, len(sets))
		}
		for _, set := range sets {
			checkPlayerRelief(t, &s, pack, set, cam)
		}
	}
}

func checkPlayerRelief(t *testing.T, s *scene, pack string, set costumeSet, cam rl.Camera3D) {
	t.Helper()
	g, err := loadGeometry(pack, set.body, false, "", set.pieces)
	if err != nil {
		t.Fatal(err)
	}
	defer g.unload()
	g.applyShader(s.shader)
	g.equip(0)
	if err := g.prepareChaos(s.shader); err != nil {
		t.Fatalf("%s: %v", set.body, err)
	}
	for _, actor := range []*geometry{g, g.chaosForm} {
		if actor.motion == nil || len(actor.motion.midpoints) == 0 || reliefLODs[actor.model.Meshes] == nil {
			t.Fatalf("missing animated relief for %s", set.body)
		}
		for _, m := range []rl.Model{actor.model, actor.weapons[0], actor.weapons[1]} {
			if m.MeshCount == 0 {
				if actor == g {
					t.Fatalf("%s: missing equipped weapon", set.body)
				}
				continue
			}
			for _, mat := range m.GetMaterials() {
				mode := rkassets.AlphaMode(mat.Params[0])
				physical := (mode == rkassets.Opaque || mode == rkassets.Cutout) && mat.GetMap(rl.MapAlbedo).Color.A == 255
				raised := mat.Params[3] >= lameFinish && mat.GetMap(rl.MapMetalness).Texture.Mipmaps > 1
				if physical != raised {
					t.Fatalf("%s: coverage %v, expected displacement %t, got %t", set.body, mode, physical, raised)
				}
			}
		}
		actor.motion.time = .23
		actor.motion.sample(actor.model)
		actor.sampleWeapon(0, rl.Vector3{}, 0)
		depth := func(raised bool) []color.RGBA {
			s.lights.setEnhancedMaterials(true, raised)
			if !s.actorShadow(actor, rl.Vector3{}, 155, cam) {
				t.Fatal("missing depth pass")
			}
			img := rl.LoadImageFromTexture(s.lights.mask.Texture)
			defer rl.UnloadImage(img)
			pixels := rl.LoadImageColors(img)
			defer rl.UnloadImageColors(pixels)
			return slices.Clone(pixels)
		}
		flat, raised := depth(false), depth(true)
		changed := 0
		for i := range flat {
			if flat[i] != raised[i] {
				changed++
			}
		}
		if changed < 15 || !slices.Equal(flat, depth(false)) {
			t.Fatalf("%s: displacement did not change and restore depth (%d texels)", set.body, changed)
		}
	}
}

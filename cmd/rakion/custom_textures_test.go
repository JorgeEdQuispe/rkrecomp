package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestTexturePNG(t *testing.T) {
	a, err := texturePNG(`ModelsSV\body_06\Smith.TEX`)
	if err != nil || filepath.ToSlash(a) != "modelssv/body_06/smith.png" {
		t.Fatal(a, err)
	}
	for _, ref := range []string{"/armor.tex", "modelssv/../armor.tex", `C:\armor.tex`, "modelssv/file.png"} {
		if _, err := texturePNG(ref); err == nil {
			t.Fatal("unsafe or non-texture path accepted", ref)
		}
	}
}

func TestV292ExportAllTextures(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 packs")
	}
	root := t.TempDir()
	options := optionsMenu{gameDir: dir}
	options.textureAction(startExport, &displaySettings{}, &scene{}, root)
	if options.exportDone == nil {
		t.Fatal(options.notice)
	}
	notice := <-options.exportDone
	t.Log(notice)
	var want textureExport
	for _, packName := range []string{"ModelsSV.xfs", "LevelsSV.xfs", "TexturesSV.xfs"} {
		f, pack, err := openPack(filepath.Join(dir, packName))
		if err != nil {
			t.Fatal(err)
		}
		refs := pack.Files("", ".tex")
		refs = append(refs, pack.Files("", ".tga")...)
		refs = append(refs, pack.Files("", ".bmp")...)
		defer f.Close()
		for _, ref := range refs {
			name, err := exportedTextureName(ref)
			if err != nil {
				t.Fatal(err)
			}
			if ref == "modelssv/npc/blazer/shield/projectile.tex" {
				if _, err := pack.TextureImage(ref); errors.Is(err, rkassets.ErrMissingTextureBase) {
					want.missing, want.firstBase = 1, "Lightning03.tex"
					if _, err := os.Stat(filepath.Join(root, exportedFolder, name)); !os.IsNotExist(err) {
						t.Fatal("unexpected export of an absent atlas", ref, err)
					}
					continue
				}
			}
			if st, err := os.Stat(filepath.Join(root, exportedFolder, name)); err != nil || st.Size() == 0 {
				t.Fatal(ref, err)
			}
			want.written++
		}
	}
	if notice != want.summary() {
		t.Fatalf("export summary %q, want %q", notice, want.summary())
	}
}

func TestV292TextureExportOutcomes(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 packs")
	}
	root := t.TempDir()
	const base = "modelssv/npc/blazer/shield/"
	valid, fx := base+"plasmagun.tex", base+"projectile.tex"
	result, err := exportTextures(dir, root, "", []string{valid, fx, base + "nonexistent.tex"})
	if err != nil || result.failed != 1 || result.written+result.missing != 2 {
		t.Fatal(result, err)
	}
	if result.missing != 0 && !strings.Contains(result.summary(), "Sin imagen base: 1   ·   Lightning03.tex") {
		t.Fatal(result.summary())
	}
	// A directory in place of the expected PNG is a destination error.
	blocked := t.TempDir()
	rel, err := exportedTextureName(valid)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(blocked, exportedFolder, rel), 0755); err != nil {
		t.Fatal(err)
	}
	result, err = exportTextures(dir, blocked, "", []string{valid})
	if err != nil || result != (textureExport{failed: 1}) {
		t.Fatal(result, err)
	}
}

func TestV292LocalTextureWorkflow(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.InitWindow(240, 180, "Local texture workflow")
	defer rl.CloseWindow()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	root := t.TempDir()
	prev := localTextures
	localTextures = textureLibrary{root: root, filter: trilinear}
	defer func() { localTextures = prev }()
	s := scene{smc: classes[4].body(), shader: shader, filter: trilinear}
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer func() { s.actor.unload() }()
	ref := "modelssv/players/blacksmith/standard/01_body/body_00/blacksmith_body.tex"
	var slot *rl.Texture2D
	for k, b := range localTextures.slots {
		if b.ref == ref {
			slot = k
			break
		}
	}
	if slot == nil {
		t.Fatal("body albedo not registered")
	}
	original := *slot
	binding := localTextures.slots[slot].relief
	if binding == nil {
		t.Fatal("body missing relief binding")
	}
	heightSlot := binding.mat.GetMap(rl.MapMetalness)
	originalHeight := heightSlot.Texture
	rel, err := texturePNG(ref)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(root, customFolder, rel)
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 512, 256))
	img.SetNRGBA(0, 0, color.NRGBA{R: 17, G: 42, B: 99, A: 192})
	if err := writePNG(name, img); err != nil {
		t.Fatal(err)
	}
	options := optionsMenu{}
	settings := loadDisplaySettings(root)
	options.textureAction(toggleCustom, &settings, &s, root)
	if !loadDisplaySettings(root).CustomTextures || slot.ID == original.ID || slot.Width != 512 {
		t.Fatal("replacement not applied and persisted")
	}
	gpu := rl.LoadImageFromTexture(*slot)
	c := rl.GetImageColor(*gpu, 0, 0)
	rl.UnloadImage(gpu)
	if c.R != 17 || c.A != 192 {
		t.Fatal("replacement colour/alpha lost", c)
	}
	if heightSlot.Texture.ID == originalHeight.ID {
		t.Fatal("colour changed without retracing height")
	}
	readHeight := func() []byte {
		gpu := rl.LoadImageFromTexture(heightSlot.Texture)
		defer rl.UnloadImage(gpu)
		colors := rl.LoadImageColors(gpu)
		defer rl.UnloadImageColors(colors)
		values := make([]byte, len(colors))
		for i, c := range colors {
			values[i] = c.R
		}
		return values
	}
	flatHeight := readHeight()
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			if (x/32)%2 == 0 {
				img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 130, B: 40, A: 255})
			}
		}
	}
	if err := writePNG(name, img); err != nil {
		t.Fatal(err)
	}
	options.textureAction(reloadCustom, &settings, &s, root)
	if bytes.Equal(flatHeight, readHeight()) {
		t.Fatal("edited PNG retained its previous relief")
	}
	// Export with replacements active. Reloads and repeat exports must
	// neither export the custom image nor overwrite the user's edits.
	result, err := exportTextures(dir, root, "", []string{ref})
	if err != nil || result.written != 1 {
		t.Fatal(result, err)
	}
	out := filepath.Join(root, exportedFolder, rel)
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != int(original.Width) {
		t.Fatal("export was not the local original", cfg, err)
	}
	if err := os.WriteFile(out, []byte("edit"), 0644); err != nil {
		t.Fatal(err)
	}
	result, err = exportTextures(dir, root, "", []string{ref})
	if err != nil || result.existing != 1 {
		t.Fatal(result, err)
	}
	if data, _ := os.ReadFile(out); string(data) != "edit" {
		t.Fatal("existing export overwritten")
	}
	options.textureAction(toggleCustom, &settings, &s, root)
	if slot.ID != original.ID || heightSlot.Texture.ID != originalHeight.ID || loadDisplaySettings(root).CustomTextures {
		t.Fatal("failed to restore original")
	}
	options.textureAction(toggleCustom, &settings, &s, root)
	if err := os.WriteFile(name, []byte("incomplete PNG"), 0644); err != nil {
		t.Fatal(err)
	}
	options.textureAction(reloadCustom, &settings, &s, root)
	if slot.ID != original.ID || heightSlot.Texture.ID != originalHeight.ID {
		t.Fatal("invalid PNG did not fall back to original")
	}
	s.level = &geometry{levelPack: filepath.Join(dir, "LevelsSV.xfs")}
	g := newGallery(&s, &settings)
	defer g.close()
	originalLogo := g.logo
	ref = "texturessv/ui/lobby/img_rakionlogo.tex"
	rel, err = texturePNG(ref)
	if err != nil {
		t.Fatal(err)
	}
	logoPath := filepath.Join(root, customFolder, rel)
	if err := os.MkdirAll(filepath.Dir(logoPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writePNG(logoPath, img); err != nil {
		t.Fatal(err)
	}
	options.textureAction(reloadCustom, &settings, &s, root)
	if originalLogo.ID == 0 || g.logo.ID == originalLogo.ID || g.logo.Width != 512 {
		t.Fatal("menu artwork was not reloaded")
	}
	options.textureAction(toggleCustom, &settings, &s, root)
	if g.logo.ID != originalLogo.ID {
		t.Fatal("menu artwork was not restored")
	}
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, img), f.Close())
}

package main

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestIcefieldTerrainSeams(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original Icefield resources")
	}
	lf, levels, err := openPack(filepath.Join(dir, "LevelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer lf.Close()
	tf, textures, err := openPack(filepath.Join(dir, "TexturesSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer tf.Close()
	data, err := levels.ReadFile("levelssv/icefield/icefield.wld")
	if err != nil {
		t.Fatal(err)
	}
	arena, err := rkassets.ReadArena(data, textures)
	if err != nil {
		t.Fatal(err)
	}
	// This continuous patch uses a single TEX across hundreds of WLD
	// polygons. At their shared vertices UVs may differ by whole tiles.
	shared, aligned := 0, 0
	for _, p := range arena.Parts {
		m := p.Mesh
		if m.Surfaces[0].Texture != "texturessv/levels/icefield/icefield_f1.tex" {
			continue
		}
		seen := map[[3]float32][2]float32{}
		for i, pos := range m.Positions {
			uv := m.UVMaps[0][i]
			if other, ok := seen[pos]; ok {
				errorUV := 0.0
				for j := range uv {
					errorUV = max(errorUV, math.Abs(math.Remainder(float64(uv[j]-other[j]), 1)))
				}
				if errorUV < .005 {
					aligned++
				}
				shared++
			}
			seen[pos] = uv
		}
	}
	if shared < 100 || float64(aligned)/float64(shared) < .98 {
		t.Fatalf("only %d/%d Icefield UVs meet across polygon boundaries", aligned, shared)
	}
}

// Draw one real single-sided wall from each playable WLD in isolation:
// a second wall behind it must not accidentally make the test pass.
func TestV292ExteriorWallCoverage(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 worlds")
	}
	open := func(name string) *rkassets.XFS2 {
		f, pack, err := openPack(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return pack
	}
	levels, textures, models := open("LevelsSV.xfs"), open("TexturesSV.xfs"), open("ModelsSV.xfs")
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(64, 64, "Exterior wall coverage")
	defer rl.CloseWindow()
	target := rl.LoadRenderTexture(64, 64)
	defer rl.UnloadRenderTexture(target)
	previous := localTextures
	localTextures = textureLibrary{root: t.TempDir()}
	defer func() { localTextures = previous }()
	worlds := slices.Clone(arenas[:])
	for letter := 'A'; letter <= 'I'; letter++ {
		worlds = append(worlds, "Stage"+string(letter))
	}
	for _, name := range worlds {
		key := strings.ToLower(name)
		data, err := levels.ReadFile("levelssv/" + key + "/" + key + ".wld")
		if err != nil {
			t.Fatal(err)
		}
		reader := rkassets.ReadArena
		if strings.HasPrefix(key, "stage") {
			reader = rkassets.ReadStageArena
		}
		arena, err := reader(data, textures, models)
		if err != nil {
			t.Fatal(name, err)
		}
		var wall rkassets.CostumePart
		var center, normal rl.Vector3
		var area float32
		for _, part := range arena.Parts {
			m := part.Mesh
			s := m.Surfaces[0]
			v := s.Visibility
			if v.DoubleSided || v.Alpha != rkassets.Opaque || v.Transparency != 0 || arenaMaterials[s.Texture] >= arenaSky {
				continue
			}
			for i, tri := range m.Triangles {
				a, b, c := worldPoint(m.Positions[tri[0]]), worldPoint(m.Positions[tri[1]]), worldPoint(m.Positions[tri[2]])
				n := rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a))
				size := rl.Vector3Length(n)
				if size <= area || abs32(n.Y) > .05*size {
					continue
				}
				// Luman: the near facade of the two portal rooms, as seen
				// from the bridge. Other worlds use their largest upright face.
				if name == "StageE" && (!strings.HasSuffix(s.Texture, "/e_roomwall05.tex") || max(abs32(a.Z-52), abs32(b.Z-52), abs32(c.Z-52)) > .01) {
					continue
				}
				area, normal = size, rl.Vector3Normalize(n)
				center = rl.Vector3Scale(rl.Vector3Add(rl.Vector3Add(a, b), c), 1./3)
				face := *m
				face.Triangles = m.Triangles[i : i+1]
				face.Surfaces = []rkassets.Surface{s}
				face.Surfaces[0].FirstTriangle, face.Surfaces[0].TriangleCount = 0, 1
				wall = part
				wall.Mesh = &face
			}
		}
		if wall.Mesh == nil {
			t.Fatal(name, "no exterior wall tested")
		}
		model, err := uploadArenaParts(key, textures, []rkassets.CostumePart{wall}, true, models)
		if err != nil {
			t.Fatal(name, err)
		}
		for _, side := range []float32{1, -1} {
			direction := rl.Vector3Scale(normal, side)
			camera := rl.NewCamera3D(rl.Vector3Add(center, direction), center, up, 40, rl.CameraPerspective)
			rl.BeginTextureMode(target)
			rl.ClearBackground(rl.Magenta)
			rl.BeginMode3D(camera)
			drawBM(model, rl.Vector3{}, up, 0, rl.NewVector3(1, 1, 1), rl.White)
			rl.DrawCube(rl.Vector3Subtract(center, direction), .5, .5, .5, rl.Magenta)
			rl.EndMode3D()
			rl.EndTextureMode()
			img := rl.LoadImageFromTexture(target.Texture)
			pixel := rl.GetImageColor(*img, 32, 32)
			rl.UnloadImage(img)
			if pixel == rl.Magenta {
				t.Errorf("%s: wall did not occlude from side %g", name, side)
			}
		}
		unloadTexturedModel(model)
	}
}

func TestV292BrushCoverage(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 worlds")
	}
	lf, levels, err := openPack(filepath.Join(dir, "LevelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer lf.Close()
	tf, textures, err := openPack(filepath.Join(dir, "TexturesSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer tf.Close()
	for _, tc := range []struct {
		world, texture   string
		alpha            rkassets.AlphaMode
		twoSided, portal bool
		transparency     uint8
	}{
		{"covolt", "covolt_leather.tex", rkassets.Cutout, true, false, 0},
		{"mammoth", "m_icicle.tex", rkassets.Cutout, true, false, 255 - 0xdc},
		{"mammoth", "m_icicle.tex", rkassets.Cutout, true, false, 255 - 0xf0},
		{"mammoth", "texture.tex", rkassets.Translucent, false, true, 155},
		{"gravity", "a6_badac1.tex", rkassets.Modulate, false, true, 0},
	} {
		data, err := levels.ReadFile("levelssv/" + tc.world + "/" + tc.world + ".wld")
		if err != nil {
			t.Fatal(err)
		}
		a, err := rkassets.ReadArena(data, textures)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for layer, parts := range [][]rkassets.CostumePart{a.Parts, a.PassableParts} {
			for _, p := range parts {
				for _, s := range p.Mesh.Surfaces {
					v := s.Visibility
					if strings.HasSuffix(s.Texture, "/"+tc.texture) && v.Alpha == tc.alpha && v.DoubleSided == tc.twoSided && v.Transparency == tc.transparency {
						if tc.portal && layer == 0 {
							t.Fatal(tc.world, "portal entered collision geometry")
						}
						found = true
					}
				}
			}
		}
		if !found {
			t.Fatalf("%s: missing %s coverage", tc.world, tc.texture)
		}
	}
}

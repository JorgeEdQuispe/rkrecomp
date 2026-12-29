package main

import (
	_ "embed"
	"strings"

	"rakion/internal/rkassets"
)

// Only the assignments ship; colour and height come from the local game.
//
//go:embed arena_materials.txt
var arenaMaterialList string

// Indices of the physical responses in arenaReliefShader. The last three
// profiles use the authored colour/coverage without a generated height field.
var arenaMaterialNames = [...]string{"", "stone", "rock", "wood", "metal", "ice", "snow", "soil", "cloth", "leather", "foliage", "sky", "emission", "overlay"}

const arenaIce = 5
const arenaSnow = 6

const (
	arenaSky = 11 + iota
	arenaEmission
	arenaOverlay
)

var arenaMaterials = func() map[string]int {
	byName := make(map[string]int)
	for i, name := range arenaMaterialNames {
		byName[name] = i
	}
	result := make(map[string]int)
	dir := ""
	for _, line := range strings.Split(arenaMaterialList, "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' && strings.HasSuffix(line, "]") {
			dir = line[1 : len(line)-1]
			continue
		}
		words := strings.Fields(line)
		profile := byName[words[0]]
		if dir == "" || len(words) < 2 || profile == 0 {
			panic("material de escenario inválido: " + line)
		}
		for _, name := range words[1:] {
			ref := dir + "/" + name + ".tex"
			if result[ref] != 0 {
				panic("material de escenario duplicado: " + ref)
			}
			result[ref] = profile
		}
	}
	return result
}()

// A prop atlas and an alpha-tested fence must not march into an adjacent
// UV island/hole. They still get the material's normals and light response.
const (
	arenaAtlasFlag      = 32
	arenaFullBrightFlag = 64
	arenaIceGlowFlag    = 128
)

// Slot 14 is used by the health vial.
const (
	arenaMolten      = 15
	arenaMoltenMetal = 16
	arenaEmberStone  = 17
	arenaCrystal     = 18
	arenaWindow      = 19
	arenaWindowBeam  = 20
	arenaLavaRipple  = 21
)

// StageC also uses c_field on the islands. Only the passable layer is
// flagged as translucent, with a fully opaque RGB texture and no tint alpha.
func stageCLava(world, ref string, v rkassets.SurfaceVisibility) bool {
	return world == "stagec" && ref == "texturessv/levels/stagec/c_field.tex" &&
		v.Alpha == rkassets.Translucent && v.Transparency == 0
}

func moltenFinish(finish int) bool {
	profile := -finish % arenaAtlasFlag
	return profile == arenaMolten || profile == arenaMoltenMetal
}

func arenaFinish(world, ref string, v rkassets.SurfaceVisibility) int {
	profile := arenaMaterials[ref]
	// StageC's sky includes additive brushes. Preserve their sky tag so the
	// outdoor shader can replace all layers of the original backdrop.
	if profile == 0 || profile == arenaOverlay || v.Alpha == rkassets.Modulate || v.Alpha == rkassets.Additive && profile != arenaSky {
		return 0
	}
	switch ref {
	case cageFixture:
		profile = arenaWindow
	case snakeSlit, snakeWell:
		profile = arenaWindowBeam
	case "modelssv/objects/tomb/a1_ob4_1/a1_ob4_4.tex":
		profile = arenaCrystal
	case "texturessv/levels/stagec/c_rock03.tex":
		// The mine lays this across its lava channels. StageC uses the
		// same painting on solid rock outcrops.
		if world == "stagef" {
			profile = arenaMolten
		}
	case "texturessv/levels/stagec/c_field.tex":
		if world == "underground" && v.Alpha == rkassets.Opaque {
			profile = arenaMolten
		}
	case "texturessv/levels/stagec/lava_01.tex", "texturessv/levels/lava/lava_lava.tex":
		profile = arenaMolten
	case "texturessv/levels/anothertomb/anothertomb_lava001.tex", "texturessv/levels/anothertomb/anothertomb_lava002.tex":
		profile = arenaMoltenMetal
	case "texturessv/levels/anothertomb/anothertomb_lava003.tex":
		profile = arenaEmberStone
	}
	if strings.HasPrefix(ref, "modelssv/") || v.Transparency != 0 || (v.Alpha != rkassets.Opaque && v.Alpha != rkassets.DefaultAlpha) {
		profile |= arenaAtlasFlag
	}
	if v.FullBright {
		profile |= arenaFullBrightFlag
	}
	return -profile
}

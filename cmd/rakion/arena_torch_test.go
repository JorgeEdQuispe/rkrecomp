package main

import (
	"os"
	"path/filepath"
	"testing"

	"rakion/internal/rkassets"
)

func TestV292WorldTorches(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original world placements")
	}
	open := func(name string) *rkassets.XFS2 {
		f, p, err := openPack(filepath.Join(dir, name+".xfs"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return p
	}
	levels, textures, models := open("LevelsSV"), open("TexturesSV"), open("ModelsSV")
	// Lava's holders have a centred flame; the small Fire.mdl in Icefield
	// has its pivot at the foot. Castle also contains unrelated warp sprites.
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"lava", 24}, {"lava2", 14}, {"castle", 22}, {"icefield", 4}, {"stagei", 42}, {"cage", 0},
	} {
		b, err := levels.ReadFile("levelssv/" + tc.name + "/" + tc.name + ".wld")
		if err != nil {
			t.Fatal(err)
		}
		a, err := rkassets.ReadArena(b, textures, models)
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Torches) != tc.count {
			t.Fatalf("%s: got %d torch placements, want %d", tc.name, len(a.Torches), tc.count)
		}
		if tc.name == "lava" && (a.Torches[0].Center != [3]float32{9.625, 7.1875, 29.5} || a.Torches[0].Height != 2.5) {
			t.Fatalf("first flame is no longer seated in the Lava holder: %+v", a.Torches[0])
		}
	}
}

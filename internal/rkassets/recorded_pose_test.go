package rkassets

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecordedPoseOwnership(t *testing.T) {
	var frame RecordedPose
	a, b := new(Playback), new(Playback)
	if frame.Restore(nil) || frame.Restore(a) {
		t.Fatal("accepted empty recording")
	}
	frame.Capture(a)
	if frame.Restore(b) || !frame.Restore(a) {
		t.Fatal("applied to another skeleton")
	}
	frame.Capture(nil)
	if frame.Restore(a) {
		t.Fatal("failed to clear")
	}
}

func TestV292RecordedPoses(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 player models")
	}
	f, err := os.Open(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := OpenXFS2(f, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"mage", "swordman", "ninja", "battlebow", "blacksmith"} {
		for _, path := range append(pack.BodyOutfits(class), "modelssv/players/"+class+"/chaos/"+class+".smc") {
			parts, err := pack.ReadCostume(path)
			if err != nil {
				t.Fatal(err)
			}
			a, err := pack.NewPlayback(path, parts)
			if err != nil {
				t.Fatal(err)
			}
			b, err := pack.NewPlayback(path, parts)
			if err != nil {
				t.Fatal(err)
			}
			var start, live RecordedPose
			a.Sample(.04)
			b.Sample(.04)
			start.Capture(a)
			for j := 0; j < 21; j++ {
				if j == 2 {
					a.Next(1)
					b.Next(1)
				}
				pt := [3]float32{float32(j) * .04, float32(j%4) * .08, -float32(j) * .11}
				for _, p := range []*Playback{a, b} {
					p.SampleActor(float64(j)/60, 1.0/60, pt, float64(j)*.05)
				}
				if j%5 == 3 {
					live.Capture(a)
					if !start.Restore(a) || !live.Restore(a) {
						t.Fatal("pose", path)
					}
				}
				if a.Name() != b.Name() || !slices.Equal(a.Positions, b.Positions) || !slices.Equal(a.Normals, b.Normals) {
					t.Fatal("review changed vertices or normals", path, j)
				}
			}
			if testing.AllocsPerRun(3, func() { live.Capture(a) }) != 0 {
				t.Fatal("capture allocates", path)
			}
		}
	}
}

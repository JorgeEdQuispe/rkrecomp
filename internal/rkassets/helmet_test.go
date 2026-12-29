package rkassets

import "testing"

func TestCapKeepsHairlineAndInterpolatesUV(t *testing.T) {
	src := &Mesh{
		Positions: [][3]float32{{0, -1, 0}, {2, -1, 0}, {0, 1, 0}},
		Triangles: [][3]int{{0, 1, 2}},
		UVMaps:    [][][2]float32{{{0, 0}, {1, 0}, {0, 1}}},
		Surfaces:  []Surface{{TriangleCount: 1, Texture: "hair"}},
	}
	dst := hairUnderCap(src, 0, 0)
	wantPos := [][3]float32{{0, 0, 0}, {0, -1, 0}, {2, -1, 0}, {1, 0, 0}}
	wantUV := [][2]float32{{0, .5}, {0, 0}, {1, 0}, {.5, .5}}
	if len(dst.Positions) != len(wantPos) || len(dst.Triangles) != 2 || dst.Surfaces[0].TriangleCount != 2 || dst.Surfaces[0].Texture != "hair" {
		t.Fatal(dst)
	}
	for i, v := range wantPos {
		if dst.Positions[i] != v || dst.UVMaps[0][i] != wantUV[i] {
			t.Fatal(i, dst.Positions[i], dst.UVMaps[0][i])
		}
	}
}

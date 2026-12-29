package main

import (
	"slices"
	"testing"

	"rakion/internal/rkassets"
)

// Two neighbouring surfaces share a texture. A second material between
// two uses of the first must not reorder corners used by animation.
func TestCostumeBatches(t *testing.T) {
	m := &rkassets.Mesh{
		Positions: [][3]float32{{1, 0, 0}, {2, 0, 0}, {3, 0, 0}},
		Normals:   [][3]float32{{0, 1, 0}, {0, 1, 0}, {0, 1, 0}},
		UVMaps:    [][][2]float32{{{0, 0}, {1, .6}, {1, 1}}, {{.7, .8}, {.8, .2}, {1, 1}}},
		Triangles: [][3]int{{0, 1, 2}, {2, 0, 1}, {0, 2, 1}, {1, 2, 0}},
	}
	for i, name := range []string{"A", "A", "B", "A"} {
		m.Surfaces = append(m.Surfaces, rkassets.Surface{FirstTriangle: i, TriangleCount: 1, Texture: name, UVMap: i % 2})
	}
	parts := []rkassets.CostumePart{{Mesh: m, Textures: map[string]string{"a": "cloth.tex", "b": "hair.tex"}}}
	runs, keys, err := costumeBatches(parts)
	if err != nil || len(keys) != 2 || len(runs) != 3 || runs[0].material != 0 || runs[1].material != 1 || runs[2].material != 0 {
		t.Fatal("materials", keys, runs, err)
	}
	var x []float32
	for _, run := range runs {
		for _, v := range run.points {
			x = append(x, v[0])
		}
	}
	if !slices.Equal(x, []float32{1, 2, 3, 3, 1, 2, 1, 3, 2, 2, 3, 1}) || runs[0].uv[4] != m.UVMaps[1][0] {
		t.Fatal("pose or UV order", runs)
	}
	m.Triangles[0][0] = 3
	if _, _, err := costumeBatches(parts); err == nil {
		t.Fatal("invalid vertex accepted")
	}
	m.Triangles[0][0] = 0
	m.Surfaces[0].UVMap = -1
	if _, _, err := costumeBatches(parts); err == nil {
		t.Fatal("missing UV set")
	}
}

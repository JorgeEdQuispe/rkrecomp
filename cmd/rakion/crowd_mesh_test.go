package main

import (
	"slices"
	"testing"

	"rakion/internal/rkassets"
)

func TestCrowdDetailRings(t *testing.T) {
	// Resolution can adapt but promotion is based on output pixels. A
	// previously distant instance must leave its card even on the first
	// frame of a zoom. Avoid oscillating when a cell is almost 1:1.
	for _, tc := range []struct {
		span       float32
		from, want uint8
	}{{1200, 4, 1}, {440, 4, 2}, {150, 4, 3}, {90, 3, 4}, {108, 3, 3}, {108, 4, 4}} {
		if got := crowdDistanceTier(tc.span, tc.from); got != tc.want {
			t.Fatalf("cell %.0f pixels from tier %d: got %d, want %d", tc.span, tc.from, got, tc.want)
		}
	}
	const side = 15
	var m rkassets.Mesh
	for y := range side {
		for x := range side {
			m.Positions = append(m.Positions, [3]float32{float32(x) * .04, float32(y) * .04, 0})
			m.Normals = append(m.Normals, [3]float32{0, 0, 1})
			if x > 0 && y > 0 {
				v := y*side + x
				m.Triangles = append(m.Triangles, [3]int{v - side - 1, v - side, v}, [3]int{v - side - 1, v, v - 1})
			}
		}
	}
	s := rkassets.Surface{TriangleCount: len(m.Triangles)}
	original := slices.Clone(m.Triangles)
	medium := crowdSimplify(&m, s, .085)
	low := crowdSimplify(&m, s, .19)
	if len(medium) >= len(original) || len(low) >= len(medium) || !slices.Equal(original, m.Triangles) {
		t.Fatalf("unexpected triangle budgets: original %d, medium %d, low %d", len(original), len(medium), len(low))
	}
	seen := make(map[int]bool)
	for _, tri := range low {
		for _, v := range tri {
			seen[v] = true
		}
	}
	for v := range m.Positions {
		if (v%side == 0 || v%side == side-1 || v/side == 0 || v/side == side-1) && !seen[v] {
			t.Fatalf("lost seam vertex %d", v)
		}
	}
}

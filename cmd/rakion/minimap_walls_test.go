package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestRadarScaleAndBearings(t *testing.T) {
	for _, span := range []float32{80, 256, -320, 1024} {
		z := radarZoom(span, -span*.8)
		if z < 2 || abs32(span)/z > 54.001 {
			t.Fatalf("map span %g with zoom %g loses local passages", span, z)
		}
	}
	for _, c := range []struct {
		point rl.Vector2
		full  bool
		want  rl.Vector2
	}{
		{rl.Vector2{}, false, rl.Vector2{}},
		{rl.NewVector2(0, 2), false, rl.NewVector2(0, 13)},
		{rl.NewVector2(-3, 4), true, rl.NewVector2(-3, 4)},
		{rl.NewVector2(-30, 40), false, rl.NewVector2(-30, 40)},
		{rl.NewVector2(-300, 400), false, rl.NewVector2(-36, 48)},
		{rl.NewVector2(-300, 400), true, rl.NewVector2(-48, 64)},
	} {
		if got := objectiveOffset(c.point, 70, c.full); rl.Vector2Distance(got, c.want) > .001 {
			t.Errorf("point %v, full %v: %v, want %v", c.point, c.full, got, c.want)
		}
	}
}

func TestOverheadLabels(t *testing.T) {
	var labels overheadLayout
	for i := 0; i < 3; i++ {
		x, y, ok := labels.place(300, 220, 68, 14, 800)
		if !ok || x != 300 || y != int32(220-i*29) {
			t.Fatalf("stack %d: %d,%d visible %v", i, x, y, ok)
		}
	}
	if _, _, ok := labels.place(310, 220, 80, 14, 800); ok {
		t.Fatal("a fourth plate would be too far from its target")
	}
	for _, edge := range []int32{2, 798} {
		x, y, ok := labels.place(edge, 220, 100, 14, 800)
		if !ok || x < 50 || x > 750 || y != 220 {
			t.Fatalf("plate clipped at %d: %d,%d visible %v", edge, x, y, ok)
		}
	}
}

func TestPartyMarkers(t *testing.T) {
	const w, h = 498, 420
	for x := int32(0); x < w; x += 5 {
		for y := int32(0); y < h; y += 6 {
			var l overheadLayout
			l.used[0] = labelBounds{w/2 - 12, h/2 - 12, w/2 + 12, h/2 + 12}
			l.n = 1
			for range 3 {
				if _, _, ok := l.partyMarker(x, y, w, h); !ok {
					t.Fatal("hidden teammate", x, y)
				}
				placed := l.used[l.n-1]
				if placed.left < 0 || placed.right > w || placed.top < 102 || placed.bottom > h-131 {
					t.Fatal("marker inside HUD", x, y, placed)
				}
				for _, prev := range l.used[:l.n-1] {
					if placed.overlaps(prev) {
						t.Fatal("overlap", x, y, prev, placed)
					}
				}
			}
		}
	}
}

func TestRadarDoorSection(t *testing.T) {
	d := levelDoor{
		path: rkassets.BrushMotion{Offset: [3]float32{0, 6.5, 0}, Seconds: 1},
		casters: [][3]rl.Vector3{
			{{X: -3, Y: -6.5}, {X: 3, Y: -6.5}, {X: 3, Y: -.5}},
			{{X: 3, Y: -.5}, {X: -3, Y: -.5}, {X: -3, Y: -6.5}},
		},
	}
	d.model.Transform = rl.MatrixIdentity()
	width := func(y float32) float32 {
		var total float32
		d.mapSection(y, func(a, b rl.Vector3) { total += rl.Vector3Distance(a, b) })
		return total
	}
	if width(1) != 0 {
		t.Fatal("lowered block appears above the floor")
	}
	d.open = true
	d.advance(.5)
	if abs32(width(1)-6) > .001 || width(3) != 0 {
		t.Fatal("map did not track the rising block")
	}
	d.advance(.5)
	if abs32(width(3)-6) > .001 || width(7) != 0 {
		t.Fatal("raised block appears on the wrong floor")
	}
	d.open = false
	d.advance(1)
	if width(1) != 0 {
		t.Fatal("lowering a block left a wall on the map")
	}
}

func TestClipMapLine(t *testing.T) {
	a, b := rl.NewVector2(-15, 6), rl.NewVector2(12, 6)
	for _, full := range []bool{true, false} {
		want := float32(8)
		if full {
			want = 10
		}
		start, end, ok := clipMapLine(a, b, 10, full)
		if !ok || abs32(start.X+want) > .001 || abs32(end.X-want) > .001 || start.Y != 6 || end.Y != 6 {
			t.Errorf("full=%v: got %v to %v, visible=%v", full, start, end, ok)
		}
		if _, _, ok := clipMapLine(a, a, 10, full); ok {
			t.Fatal("drew zero-length line")
		}
		if _, _, ok := clipMapLine(rl.NewVector2(11, 0), b, 10, full); ok {
			t.Fatal("drew outside map")
		}
	}
}

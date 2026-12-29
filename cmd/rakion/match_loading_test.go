package main

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestLoadingEntry(t *testing.T) {
	var m arenaMinimap
	if _, _, ok := m.projectEntry(rl.Vector3{}, 120); ok {
		t.Fatal("degenerate map")
	}
	for _, extent := range [][2]float32{{160, 90}, {90, -160}, {-160, 90}} {
		m.UpperLeft = [2]float32{17, -38}
		m.BottomRight = [2]float32{17 + extent[0], -38 + extent[1]}
		for _, radius := range []float32{108, 129, 180, 222} {
			for i := 0; i <= 16; i++ {
				for j := 0; j <= 16; j++ {
					x, z := float32(i)/16, float32(j)/16
					pos := rl.NewVector3(17+x*extent[0], 4, -38+z*extent[1])
					span, d, ok := m.projectEntry(pos, radius)
					if !ok || rl.Vector2Length(d) > radius-15.99 {
						t.Fatal("clipped marker", radius, pos, d)
					}
					uv := rl.Vector2Add(rl.Vector2{X: .5, Y: .5}, rl.Vector2Scale(d, span/(2*radius)))
					if rl.Vector2Distance(uv, rl.NewVector2(x, z)) > .00001 {
						t.Fatal("marker drift", pos, uv)
					}
				}
			}
		}
	}
}

func TestLoadBrief(t *testing.T) {
	for _, mode := range battleChoices {
		b := battleBrief("Cage", mode.key, 6, battleSeries{played: 2, total: 3})
		if b.category != mode.label || b.title != "Cage" || b.goal == "" || !strings.Contains(b.detail, "6 combatientes") || !strings.Contains(b.detail, "Ronda 3 de 3") {
			t.Fatal(b)
		}
	}
	if missionBrief(0, 1, stageBrief{}) != (loadBrief{}) {
		t.Fatal("invalid stage")
	}
	var l *matchLoad
	l.begin(loadBrief{title: "Cage"})
	l.mark(2, 1, 3)
	l.end()
	l = &matchLoad{}
	l.begin(loadBrief{title: "Cage"})
	l.mark(1, 1, 3)
	l.end()
	if l.level != nil || l.brief != (loadBrief{}) {
		t.Fatal("loading retained state")
	}
	r := stageGuide{tracks: make([][]routeFrame, 1)}
	if r.loadView(l, 0) != nil {
		t.Fatal("attempted to render a loading screen without the gallery")
	}
	l.g, l.level = &gallery{}, &geometry{}
	solo := r.loadView(l, 0)
	r.tracks = make([][]routeFrame, 3)
	party := r.loadView(l, guideArcher)
	if solo.g != l.g || solo.level != nil || solo.guide != classes[0].label || party.guide != "3 arqueras" || l.guide != "" {
		t.Fatal("guide loading state leaked into host")
	}
}

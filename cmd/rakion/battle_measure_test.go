package main

import (
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292MeasuredBattle(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	s.lights = newSceneLights(s.shader)
	defer s.lights.close()
	defer s.surface.close()
	uiFont = loadInterfaceFont()
	defer func() { rl.UnloadFont(uiFont); uiFont = rl.Font{} }()
	p := loadDisplaySettings(t.TempDir())
	p.Quality = 50
	p.FXAA = false
	if err := s.measureBattle(p, 3, 2); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	if m == nil || m.battle == nil || len(m.battle.players) != 10 || s.localCount() != 3 || m.elapsed < .5 || m.battle.saved {
		t.Fatal("expected two teams of five, three views, one simulation and no rewards")
	}
	for i := 0; i < 3; i++ {
		b := s.localView(i)
		if b.lastCamera.Fovy <= 0 || b.splitRound().width != 0 {
			t.Fatalf("J%d missing camera or viewport not restored", i+1)
		}
	}
	if files, err := os.ReadDir(s.progressDir); err != nil || len(files) > 0 {
		t.Fatal("benchmark wrote to the player profile", files, err)
	}
}

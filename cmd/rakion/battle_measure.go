package main

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Simulate a normal team match with automated local controls. Use the
// actual split cameras, HUDs, AI and collisions at a fixed simulation step.
// The caller deliberately leaves profiles and the progress path unset.
func (s *scene) measureBattle(p displaySettings, views, frames int) error {
	if views < 1 || views > 4 || frames < 1 {
		return fmt.Errorf("indica entre 1 y 4 cámaras y al menos un cuadro")
	}
	if err := s.prepareArenaLoad(p, frames); err != nil {
		return err
	}
	const players, warmup = 10, 30
	s.hudArt = new(battleArt)
	defer s.hudArt.close()
	s.hudArt.use(s.level.levelPack)
	s.controls, s.fieldOfView = classic, p.FieldOfView
	var line botLineup
	for i := 1; i < players; i++ {
		line[i] = botSlot{classNumber: i%len(classes) + 1, difficulty: veteranBot, cell: i%3 + 1}
		if i < views {
			line.toggleLocal(i, players)
		}
	}
	if err := s.startConfiguredBattle(s.arenaIndex, teamBattle, players, line); err != nil {
		return fmt.Errorf("se necesita una arena que admita un combate 5 contra 5: %w", err)
	}
	s.mouseLook = true
	s.surface.resolution = sceneResolution{}
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	fmt.Printf("Partida · %s · %dx%d · 5 contra 5 · %dP · %d cuadros de calentamiento\n", s.level.name, w, h, views, warmup)
	m := s.level.waves
	var start time.Time
	times := make([]float64, 0, min(frames, 3600))
	low, high, total := 100, 0, 0
	for i := 0; len(times) < frames && !m.finished; i++ {
		if rl.WindowShouldClose() || rl.IsKeyPressed(rl.KeyEscape) {
			return nil
		}
		if i == warmup {
			crowdSync()
			start = time.Now()
		}
		before := time.Now()
		s.surface.resolution.begin(p.TargetFPS, int(w), int(h))
		if err := s.measuredBattleFrame(p, i, w, h); err != nil {
			return err
		}
		q := s.surface.quality(p)
		s.surface.present()
		if i >= warmup {
			times = append(times, time.Since(before).Seconds()*1000)
			low, high, total = min(low, q), max(high, q), total+q
		}
	}
	if len(times) == 0 {
		return fmt.Errorf("la ronda terminó durante el calentamiento")
	}
	crowdSync()
	sum := time.Since(start).Seconds() * 1000
	reportArenaFrames(fmt.Sprintf("%dP · %d cuadros", views, len(times)), times, sum)
	fmt.Printf("     Escala 3D %d–%d%% · media %.1f%% · marcador %d–%d\n", low, high, float64(total)/float64(len(times)), m.battle.score[0], m.battle.score[1])
	return nil
}

func (s *scene) measuredBattleFrame(p displaySettings, i int, w, h int32) error {
	const dt = float32(1. / 60)
	m := s.level.waves
	a := m.battle
	var keys rl.Vector3
	var pad padMotion
	var jump bool
	if i > 2 && s.level.duel.playerHP > 0 {
		var speed float32
		pad, speed, jump = a.botInput(0, dt)
		keys = rl.Vector3Scale(pad.walk, speed/s.classSpeed(runSpeed))
		pad.walk = rl.Vector3{}
	}
	if i == 90 {
		if _, err := m.summon(s, 1); err != nil {
			return err
		}
	}
	panels := localPanels(w, h, 1+len(a.guests))
	for j, g := range a.guests {
		b := a.players[g.seat].body
		g.aspect = panels[j+1].Width / panels[j+1].Height
		g.pad, g.summon = padMotion{}, false
		if b.level.duel.playerHP <= 0 {
			continue
		}
		a.refreshView(g.seat)
		motion, speed, leap := a.botInput(g.seat, dt)
		motion.walk = rl.Vector3Scale(motion.walk, speed/b.classSpeed(runSpeed))
		motion.jumpPressed = leap
		g.pad, g.summon = motion, i == 85
	}
	s.stepPlayer(dt, keys, pad, nil, jump, false)
	s.followCamera(dt)
	camera := s.viewCamera()
	s.lastCamera = camera
	s.level.advanceSky(dt)
	rl.BeginDrawing()
	rl.ClearBackground(slate)
	shadow := s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
	if len(a.guests) > 0 {
		s.drawSplitWorld(p, slate, shadow, dt, radarMap, &s.surface, h)
		return nil
	}
	s.surface.draw(p, slate, func() { s.drawWorld(camera, shadow, dt) })
	scale := p.scale(float32(w), float32(h), 1200, 660)
	w, h = int32(float32(w)/scale), int32(float32(h)/scale)
	s.drawSight(camera, scale)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale})
	s.drawRivalHUD(camera, scale, w, h)
	s.drawCombatHUD(w, h)
	s.level.minimap.draw(s, w, h, radarMap)
	m.hud(s, w, h)
	rl.EndMode2D()
	return nil
}

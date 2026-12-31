package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (s *scene) projectView(point rl.Vector3, camera rl.Camera3D) rl.Vector2 {
	if split := s.splitRound(); split != nil && split.width > 0 && split.height > 0 {
		return rl.GetWorldToScreenEx(point, camera, split.width, split.height)
	}
	return rl.GetWorldToScreen(point, camera)
}

func splitViews(w, h int32) [2]rl.Rectangle {
	width, height := float32(w/2), float32(h)
	return [2]rl.Rectangle{rl.NewRectangle(0, 0, width, height), rl.NewRectangle(float32(w)-width, 0, width, height)}
}

func (a *arenaBattle) mapGoal(seat int) *stageCreature {
	if a.series.cpu {
		return nil
	}
	team := a.players[seat].team
	switch a.mode {
	case teamBattle:
		if team == 0 && a.order == orderAttack {
			if i := a.attackIndex(); i >= 0 {
				return &a.field.enemies[i]
			}
		}
	case leaderBattle:
		return a.avatar(a.leader(1 - team))
	case golemBattle:
		if a.openMasters || a.carrier == seat {
			return &a.field.enemies[a.masters[1-team]]
		}
		if a.carrier < 0 {
			return &a.field.enemies[a.gold]
		}
		return a.avatar(a.carrier)
	}
	return nil
}

func splitScale(display displaySettings, view rl.Rectangle) float32 {
	return min(display.scale(view.Width, view.Height, 540, 530), view.Width/498, view.Height/420)
}

// Render the same scene from each local camera. Use equal-sized viewports
// so the render target can be reused, including on an odd-width window.
func (s *scene) drawSplitWorld(display displaySettings, background rl.Color, shadow bool, dt float32, mode mapMode, surface *sceneSurface, height int32) {
	m := s.level.waves
	a := m.battle
	split := s.splitRound()
	width := int32(rl.GetScreenWidth())
	count := s.localCount()
	if a != nil {
		for _, g := range a.guests {
			guest := a.players[g.seat].body
			guest.level.items.pickupProgress = s.level.items.pickupProgress
			if guest.lastCamera.Fovy == 0 {
				a.followGuest(g, 0)
			}
		}
	}
	views := localPanels(width, height, count)
	for j, view := range views[:count] {
		if view.Width < 1 || view.Height < 1 {
			continue
		}
		if j != 0 {
			dt = 0
		}
		split.viewer = j
		b := s.localView(j)
		frame := b.splitRound()
		frame.width, frame.height = int32(view.Width), int32(view.Height)
		if b.lastCamera.Fovy <= 0 {
			b.followCamera(0)
			b.lastCamera = b.viewCamera()
		}
		camera := b.lastCamera
		if camera.Fovy <= 0 {
			camera = b.viewCamera()
		}
		surface.drawIn(display, background, view, func() { s.drawWorld(camera, shadow, dt) })
		if m.finished {
			continue
		}
		b.level.cutaway = s.level.cutaway
		scale := splitScale(display, view)
		if scale <= 0 {
			continue
		}
		w, h := int32(view.Width/scale), int32(view.Height/scale)
		rl.BeginScissorMode(int32(view.X), int32(view.Y), int32(view.Width), int32(view.Height))
		origin := rl.NewVector2(view.X, view.Y)
		rl.BeginMode2D(rl.Camera2D{Offset: origin, Zoom: 1})
		if b.level.duel.playerHP > 0 {
			b.drawSight(camera, scale)
		}
		rl.EndMode2D()
		rl.BeginMode2D(rl.Camera2D{Offset: origin, Zoom: scale})
		b.drawRivalHUD(camera, scale, w, h)
		if a != nil {
			a.drawSeatHUD(b.level.waves.seat, w, h)
		} else {
			m.party.hud(j, w, h)
		}
		if j == 0 && display.ShowFPS {
			fps := surface.fpsText()
			hudInscription(fps, w-17-textWidth(fps, 14), 42, 14, hudMetal)
		}
		b.level.hitChain.draw(w, h)
		if mode == radarMap && s.level.minimap.texture.ID != 0 {
			s.level.minimap.draw(b, w, h, mode)
		}
		rl.EndMode2D()
		rl.EndScissorMode()
	}
	for j := 0; j < count; j++ {
		frame := s.localView(j).splitRound()
		frame.viewer, frame.width, frame.height = 0, 0, 0
	}
	if count > 2 {
		if count == 3 {
			if a != nil {
				a.guestPanel(views[3])
			} else {
				m.party.drawTeamPanel(views[3], rl.IsKeyDown(rl.KeyG) && !m.finished)
			}
		}
		rl.DrawRectangle(0, height/2-1, width, 3, hudWell)
		rl.DrawRectangle(0, height/2, width, 1, rl.Fade(bronze, .83))
	}
	rl.DrawRectangle(width/2-1, 0, 3, height, hudWell)
	rl.DrawRectangle(width/2, 0, 1, height, rl.Fade(bronze, .83))
	if m.party != nil && count != 3 && rl.IsKeyDown(rl.KeyG) && !m.finished {
		m.party.drawRoster(width, height)
	}
	if a != nil && rl.IsKeyDown(rl.KeyG) && !m.finished {
		w, h := int32(550), int32(66+25*len(a.players))
		scale := min(float32(width)/float32(w+18), float32(height)/float32(h+18), float32(1.25))
		rl.BeginMode2D(rl.Camera2D{Offset: rl.NewVector2((float32(width)-float32(w)*scale)/2, (float32(height)-float32(h)*scale)/2), Zoom: scale})
		fieldPlate(0, 0, w, h)
		a.table(25, 19, 25)
		rl.EndMode2D()
	}
}

func (a *arenaBattle) drawSeatHUD(seat int, w, h int32) {
	p := &a.players[seat]
	b := p.body
	d, m := &b.level.duel, b.level.waves
	side, tint := "Azul", rl.NewColor(122, 206, 250, 255)
	if p.team != 0 {
		side, tint = "Rojo", rl.NewColor(255, 152, 123, 255)
	}
	if a.mode == soloBattle {
		side, tint = "Individual", gold
	} else if a.isLeader(seat) {
		side += "   ·   Líder"
	}
	number := a.number(seat)
	who := fmt.Sprintf("J%d", number)
	rl.DrawRectangleGradientV(0, 0, w, 128, rl.Fade(iron, .82), rl.Blank)
	clock := fmt.Sprintf("%d/%d    ·    %s", a.roundNumber(), a.rounds(), stageClock(max(0, a.field.data.Limit-int(a.field.elapsed))))
	title := who + "  /  " + b.actor.class.label + "  ·  " + side
	size := int32(19)
	for size > 13 && textWidth(title, size)+textWidth(clock, 16) > w-48 {
		size--
	}
	hudInscription(title, 16, 13, size, tint)
	hudInscription(clock, w-17-textWidth(clock, 16), 15, 16, gold)
	score := a.scoreText()
	if a.mode == soloBattle {
		score = fmt.Sprintf("Bajas   %d / %d    ·    Muertes   %d", p.kills, a.target, p.deaths)
	}
	scoreSize := int32(16)
	if seat == 0 && textWidth(score, scoreSize) > w-182 {
		scoreSize = 14
	}
	hudInscription(score, 16, 41, scoreSize, ink)
	instruction := battleLabel(a.mode) + "    /    " + arenas[a.arena]
	if a.mode == teamBattle {
		instruction = fmt.Sprintf("Meta   %d bajas", a.target)
	}
	if goal := a.mapGoal(seat); goal != nil {
		action := "Ataca a "
		if a.mode == golemBattle {
			if a.carrier != seat && !a.openMasters && a.carrier >= 0 && a.players[a.carrier].team == p.team {
				action = "Escolta a "
			}
			if a.carrier == seat {
				action = "Espada dorada   ·   "
			}
		}
		instruction = fmt.Sprintf("%s%s    ·    %.0f m", action, a.targetName(goal), rl.Vector3Distance(goal.pos, b.pos))
	}
	hudInscription(instruction, 16, 66, 15, gold)
	if a.order != orderFree && p.team == 0 {
		order := a.orderLabel()
		size := int32(14)
		for size > 11 && textWidth(order, size) > w-32 {
			size--
		}
		hudInscription(order, 16, 89, size, tint)
	}
	if d.playerHP <= 0 {
		msg := "Fuera de combate"
		if p.revive > 0 {
			msg = fmt.Sprintf("Reapareces en %d", max(1, int(math.Ceil(float64(p.revive-a.field.elapsed)))))
		}
		if b.cameraSubject() != b {
			if seat == 0 {
				msg = "T    Cambiar de aliado"
			} else {
				msg = "7    Cambiar de aliado"
			}
		}
		hudChip(msg, w/2-textWidth(msg, 16)/2-10, h/2+25, 16, gold)
	}
	message := ""
	if a.until > a.field.elapsed {
		message = a.notice
	}
	if g := m.guest(); g != nil && g.until > a.field.elapsed {
		message = g.message
	}
	if message != "" {
		hudInscription(message, 16, h-158, 14, gold)
	}
	b.splitVitals(w, h)
	if seat == 0 {
		for i, cell := range m.data.Cells {
			b.hudArt.drawCell(cell.Class, rl.NewRectangle(float32(228+31*i), float32(h-82), 27, 27), m.cp >= cell.SummonCP)
		}
		hudInscription("R   Chat     G   Marcador     Retroceso   Equipo", 16, h-45, 13, ink)
		hudInscription("Esc   Pausa y controles", 16, h-24, 13, hudMetal)
	} else {
		note := "Sin criatura"
		if cell, ok := a.lineup[seat].companion(a.cells, seat); ok {
			b.hudArt.drawCell(cell.Class, rl.NewRectangle(227, float32(h-82), 28, 28), m.cp >= cell.SummonCP)
			note = fmt.Sprintf("%s    ·    %d CP", cellLabel(cell.Class), cell.SummonCP)
			if c := m.activeCell(1); c != nil {
				note = fmt.Sprintf("%s   ·   %d HP", cellLabel(cell.Class), c.enemyHP)
			}
		}
		hudInscription(note, 16, h-45, 14, ink)
		hudInscription(guestHint(number-1, a.keyboard, a.devices), 16, h-24, 13, hudMetal)
	}
}

func (b *scene) splitVitals(w, h int32) {
	d, m := &b.level.duel, b.level.waves
	rl.DrawRectangleGradientV(0, h-148, w, 148, rl.Blank, rl.Fade(iron, .94))
	vital := func(y int32, name string, value, total int, tint rl.Color) {
		hudInscription(name, 16, y, 14, tint)
		hudMeter(73, y+5, 135, 8, value, total, hudWell, tint)
		hudInscription(fmt.Sprintf("%d/%d", max(0, value), total), 216, y, 14, ink)
	}
	vital(h-128, "Vida", d.playerHP, d.hero.maxHealth(), healMint)
	vital(h-105, "Armad.", d.playerArmor, d.hero.stats.armor, bronze)
	charge := fmt.Sprintf("Caos   %g / 5", float32(m.arenaBeads())/2)
	if active := b.level.chaosTime(); active > 0 {
		charge = fmt.Sprintf("Caos   %.0f s", math.Ceil(float64(active)))
	}
	color := hudMetal
	if m.chaosReady() || b.level.chaosTime() > 0 {
		color = gold
	}
	hudInscription(charge, 16, h-76, 15, color)
	hudInscription(fmt.Sprintf("%d CP", m.cp), 157, h-76, 15, gold)

}

// In a three-player round the free quadrant is a live scoreboard.
func (a *arenaBattle) guestPanel(view rl.Rectangle) {
	height := float32(104 + 23*len(a.players))
	scale := min(view.Width/550, view.Height/height)
	if scale <= 0 {
		return
	}
	rl.DrawRectangleRec(view, iron)
	rl.DrawRectangleGradientV(int32(view.X), int32(view.Y), int32(view.Width), int32(view.Height), rl.Fade(hudWell, .9), rl.Blank)
	origin := rl.NewVector2(view.X+(view.Width-500*scale)/2, view.Y+(view.Height-height*scale)/2)
	rl.BeginMode2D(rl.Camera2D{Offset: origin, Zoom: scale})
	uiText(battleLabel(a.mode)+"   /   "+arenas[a.arena], 0, 13, 18, gold)
	a.table(0, 46, 23)
	uiText(fmt.Sprintf("F5   Cambiar teclado de invitado    ·    J%d", a.keyboard+1), 0, int32(height)-28, 14, hudMetal)
	rl.EndMode2D()
}

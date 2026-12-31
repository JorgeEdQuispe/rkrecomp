package main

import (
	"fmt"
	"log"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A configured series can run unattended. Looking at the totals holds
// the report, and the final result always waits for a choice.
func (x *battleExhibition) report(a *arenaBattle, display displaySettings) int {
	x.recordRound(a)
	notice := x.notice
	wait := !a.finalRound() && notice == ""
	focused := rl.IsWindowFocused() && rl.GetScreenWidth() > 0 && rl.GetScreenHeight() > 0
	if wait {
		if focused && menuPress(rl.KeySpace, rl.GamepadButtonMiddleLeft) {
			x.holdResults = !x.holdResults
			x.intermission = 6
		}
		if focused && !x.holdResults {
			x.intermission = max(0, x.intermission-min(.1, rl.GetFrameTime()))
		}
		key := "Espacio"
		if prompts.row != 0 {
			key = "Select"
		}
		notice = fmt.Sprintf("Siguiente ronda en %d s    ·    %s   Pausar la serie", int(math.Ceil(float64(x.intermission))), key)
		if x.holdResults {
			notice = "Serie en pausa    ·    " + key + "   Reanudar"
			if a.recordingError {
				notice = "Error al guardar. Reintenta el recorrido o pulsa " + key + "."
			} else if a.recordingURL != "" && !a.csvCopied {
				notice = "Pega la ruta en el navegador    ·    " + key + "   Reanudar"
			}
		}
	}
	if a.recordingError && notice == "" {
		notice = "No se pudo guardar el recorrido. Vuelve a intentarlo."
	}
	totals := a.totalsView
	action := a.result(x.world, display, notice)
	if action == reportCPUTrack && x.recorded {
		x.holdResults, x.intermission = true, 6
		if a.recordingURL == "" {
			link, err := x.book.save(displayConfigDir())
			if err != nil {
				log.Printf("No se pudo guardar el recorrido: %v", err)
				a.recordingError = true
				return reportWait
			}
			a.recordingURL = link
		}
		rl.SetClipboardText(a.recordingURL)
		a.csvCopied, a.recordingError = false, false
		return reportWait
	}
	if action == reportCopyCPU && x.recorded {
		rl.SetClipboardText(x.roundCSV.String())
		a.csvCopied, x.holdResults, x.intermission, a.recordingError = true, true, 6, false
		return reportWait
	}
	if wait && focused && action == reportWait {
		if totals != a.totalsView {
			x.holdResults = true
		} else if !x.holdResults && x.intermission <= 0 {
			return reportRematch
		}
	}
	return action
}

func (x *battleExhibition) view(src *scene, display displaySettings) bool {
	s := x.world
	m := s.level.waves
	a := m.battle
	if m.finished {
		switch x.report(a, display) {
		case reportArena:
			x.toModes = true
			return true
		case reportModes, reportPause:
			return true
		case reportRematch:
			if err := s.restartRun(); err != nil {
				x.notice = err.Error()
				log.Print(err)
			} else {
				if a.finalRound() {
					x.holdResults = false
				}
				x.resetView()
			}
		}
		return false
	}
	focused := rl.IsWindowFocused()
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(display.scale(w, h, 1200, 660), w/1060, h/590)
	var dt float32
	if focused && scale > 0 {
		if a.trace == nil {
			a.trace = newCPUTrace(a)
		}
		dt = x.simulate(float64(rl.GetFrameTime()), src.effects)
		s.lastCamera = x.camera(min(.1, rl.GetFrameTime()))
	}
	camera := s.lastCamera
	s.listenField(camera)
	rl.BeginDrawing()
	rl.ClearBackground(slate)
	if scale <= 0 {
		src.surface.present()
		return false
	}
	width, height := int32(w/scale), int32(h/scale)
	s.level.advanceSky(dt)
	shadow := s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
	src.surface.draw(display, slate, func() { s.drawWorld(camera, shadow, dt) })
	mouse := rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
	active := focused && !m.finished
	click := active && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale})
	if !x.hidden {
		if !x.scores && !x.tactical {
			s.drawRivalHUD(camera, scale, width, height)
		}
		if x.tactical {
			pins := s.level.minimap.drawMap(s, width, height, tacticalMap, nil)
			seat := x.mapRosters(width, height, mouse)
			if click {
				if seat < 0 {
					seat = pins.pick(mouse)
				}
				x.follow(seat)
			}
		} else {
			x.hud(width, height)
			bottom := height - 126
			if x.paused {
				bottom = height - 174
			}
			if click && !x.scores && mouse.Y > 84 && mouse.Y < float32(bottom) {
				x.follow(a.pickFighter(rl.GetScreenToWorldRayEx(mouse, camera, width, height)))
			}
		}
		if x.scores {
			ph := int32(91 + len(a.players)*27)
			x0, y0 := width/2-278, (height-ph)/2
			fieldPlate(x0, y0, 556, ph)
			uiText("Marcador    /    "+battleLabel(a.mode), x0+27, y0+15, 18, gold)
			uiText("Clic   Seguir", x0+447, y0+19, 13, hudMetal)
			order := a.drawScores(x0+30, y0+49, 27, nil)
			for row, seat := range order {
				box := rl.NewRectangle(float32(x0+23), float32(y0+74)+27*float32(row), 511, 26)
				if a.players[seat].body.level.duel.playerHP > 0 && rl.CheckCollisionPointRec(mouse, box) {
					rl.DrawRectangleLinesEx(box, 1, gold)
					if click {
						x.follow(seat)
					}
				}
			}
		}
	}
	back := x.controls(mouse, width, height, active)
	rl.EndMode2D()
	src.surface.present()
	return back
}

func (x *battleExhibition) hud(w, h int32) {
	s := x.world
	m := s.level.waves
	a := m.battle
	p := &a.players[a.watching]
	d := &p.body.level.duel
	tint := a.ringColor(a.watching, 0)
	// Overall score stays on screen while the lower strip follows the
	// selected fighter, including the action actually playing on its rig.
	center := func(text string, at, y, size int32, col rl.Color) {
		uiText(text, at-textWidth(text, size)/2, y, size, col)
	}
	fieldPlate(18, 16, 271, 65)
	uiText(battleLabel(a.mode), 33, 26, 17, ink)
	uiText(fmt.Sprintf("%s    ·    Ronda %d/%d", s.mapName, a.roundNumber(), a.rounds()), 33, 53, 14, hudMetal)
	fieldPlate(w/2-204, 16, 408, 65)
	center(a.scoreText(), w/2, 24, 18, ink)
	subtitle := ""
	switch a.mode {
	case teamBattle:
		subtitle = fmt.Sprintf("Primero en lograr %d bajas", a.target)
	case soloBattle:
		subtitle = "Todos contra todos"
	case leaderBattle:
		subtitle = a.players[a.leader(0)].name + "    /    " + a.players[a.leader(1)].name
	case golemBattle:
		switch {
		case a.openMasters:
			subtitle = "Espada para todos"
		case a.carrier >= 0:
			subtitle = fmt.Sprintf("Espada   ·   %s    %d s", a.players[a.carrier].name, int(math.Ceil(float64(a.expires-m.elapsed))))
		default:
			subtitle = fmt.Sprintf("Gólem dorado    %d    /    %d", a.goldHP[0], a.goldHP[1])
		}
	}
	center(subtitle, w/2, 53, 14, gold)
	fieldPlate(w-249, 16, 231, 65)
	clock := stageClock(max(0, m.data.Limit-int(m.elapsed)))
	uiText("CPU vs CPU", w-233, 26, 16, gold)
	uiText(clock, w-34-textWidth(clock, 17), 26, 17, ink)
	status := "En vivo"
	if x.paused || !rl.IsWindowFocused() {
		status = "En pausa"
	}
	uiText(status, w-233, 53, 14, hudMetal)
	rate := fmt.Sprintf("%g×", exhibitionRates[x.rate])
	uiText(rate, w-34-textWidth(rate, 15), 51, 15, ink)
	if a.until > m.elapsed {
		label := fittedLabel(uiFont, a.notice, 430, 15)
		hudChip(label, w/2-textWidth(label, 15)/2-10, 89, 15, gold)
	}
	if !x.automatic && x.manualSeat != a.watching {
		waiting := &a.players[x.manualSeat]
		label := fmt.Sprintf("Puesto %02d   ·   %s", x.manualSeat+1, waiting.exhibitionAction())
		hudChip(label, w-38-textWidth(label, 14), 89, 14, a.ringColor(x.manualSeat, 0))
	}
	action := p.exhibitionAction()
	y := h - 126
	fieldPlate(w/2-372, y, 744, 65)
	rl.DrawRectangle(w/2-372, y+1, 4, 63, tint)
	uiText(p.name, w/2-354, y+9, 18, tint)
	uiText(a.lineup[a.watching].level(), w/2-354, y+37, 14, hudMetal)
	center(fmt.Sprintf("Vida  %d    ·    Armadura  %d", d.playerHP, d.playerArmor), w/2-75, y+10, 14, ink)
	const length = 231
	p.drawVitals(w/2-190, y+35, length, 6)
	center(fittedLabel(uiFont, action, 290, 16), w/2+205, y+8, 16, gold)
	numbers := fmt.Sprintf("Bajas %d   ·   Asist. %d   ·   Daño %d", p.kills, p.assists, p.damage)
	if a.mode == soloBattle {
		numbers = fmt.Sprintf("Bajas %d   ·   Daño %d", p.kills, p.damage)
	}
	center(numbers, w/2+205, y+37, 14, ink)
}

func (x *battleExhibition) controls(mouse rl.Vector2, w, h int32, active bool) bool {
	s := x.world
	a := s.level.waves.battle
	back := active && (menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || padPressed(rl.GamepadButtonMiddleRight))
	if active && menuPress(rl.KeyH, rl.GamepadButtonRightThumb) {
		x.hidden = !x.hidden
		x.scores, x.tactical = false, false
	}
	if back && (x.hidden || x.scores || x.tactical) {
		x.hidden, x.scores, x.tactical = false, false, false
		return false
	}
	if active {
		x.zoom = max(3, min(10, x.zoom-rl.GetMouseWheelMove()*.6))
		var drag rl.Vector2
		if rl.IsMouseButtonDown(rl.MouseButtonRight) {
			drag = rl.GetMouseDelta()
		}
		look := gamepadMotion().look
		if rl.IsKeyDown(rl.KeyA) {
			look.X--
		}
		if rl.IsKeyDown(rl.KeyD) {
			look.X++
		}
		dt := min(.05, rl.GetFrameTime())
		x.turn(float64(drag.X*.011+look.X*dt*2.7), float64(drag.Y*.009+look.Y*dt*1.7))
		if rl.IsMouseButtonPressed(rl.MouseButtonMiddle) {
			x.orbit, x.zoom = false, 6
		}
		for seat := range a.players {
			key := int32(rl.KeyOne + seat)
			if seat == 9 {
				key = rl.KeyZero
			}
			if rl.IsKeyPressed(key) {
				x.follow(seat)
			}
		}
	}
	at := w/2 - 510
	button := func(width int32, keys, pad string, selected bool, key, gamepad int32) bool {
		label := keys
		if prompts.row != 0 {
			label = pad
		}
		press := !x.hidden && campaignControl(mouse, at, h-49, width, 36, label, selected)
		at += width + 6
		return active && (press || menuPress(key, gamepad))
	}
	prev := button(58, "←", "L1", false, rl.KeyLeft, rl.GamepadButtonLeftTrigger1)
	next := button(58, "→", "R1", false, rl.KeyRight, rl.GamepadButtonRightTrigger1)
	if prev || next {
		step := 1
		if prev {
			step = -1
		}
		x.trackSeat(a.liveSeat(a.watching, step))
	}
	if button(126, "C   Auto", "X   Auto", x.automatic, rl.KeyC, rl.GamepadButtonRightFaceLeft) {
		if x.automatic {
			x.trackSeat(a.watching)
		} else {
			x.automatic = true
		}
		x.orbit, x.nextCut = false, 0
	}
	label := "Pausa"
	if x.paused {
		label = "Seguir"
	}
	if button(166, "Espacio   "+label, "A   "+label, x.paused, rl.KeySpace, rl.GamepadButtonRightFaceDown) {
		x.paused = !x.paused
		x.step = false
	}
	if x.paused {
		press := false
		if !x.hidden && !x.tactical && !x.scores {
			key, help := "F   Un cuadro", "B. derecho   Girar    ·    Rueda   Zoom    ·    Clic o 1–0   Seguir"
			if prompts.row != 0 {
				key, help = "L3   Un cuadro", "Stick derecho   Girar    ·    L1 / R1   Seguir"
			}
			fieldPlate(w/2-372, h-174, 744, 44)
			press = campaignControl(mouse, w/2-365, h-169, 137, 33, key, false)
			uiText(help, w/2-213, h-159, 14, hudMetal)
			stamp := fmt.Sprintf("%.3f s", a.field.elapsed)
			uiText(stamp, w/2+355-textWidth(stamp, 14), h-159, 14, ink)
		}
		if active && (press || menuPress(rl.KeyF, rl.GamepadButtonLeftThumb)) {
			x.step = true
		}
	}
	if button(57, "↓   −", "↓   −", false, rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		x.rate = max(0, x.rate-1)
	}
	if button(57, "↑   +", "↑   +", false, rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		x.rate = min(len(exhibitionRates)-1, x.rate+1)
	}
	if button(126, "Tab   Datos", "Y   Datos", x.scores, rl.KeyTab, rl.GamepadButtonRightFaceUp) {
		x.scores, x.tactical, x.hidden = !x.scores, false, false
	}
	if button(121, "M   Mapa", "Sel   Mapa", x.tactical, rl.KeyM, rl.GamepadButtonMiddleLeft) && s.level.minimap.texture.ID != 0 {
		x.tactical, x.scores, x.hidden = !x.tactical, false, false
	}
	if !x.hidden {
		label := "H   HUD"
		if prompts.row != 0 {
			label = "R3   HUD"
		}
		if campaignControl(mouse, at, h-49, 99, 36, label, false) && active {
			x.hidden = true
			x.scores, x.tactical = false, false
		}
	}
	at += 105
	return button(98, "Esc   Salir", "B   Salir", false, rl.KeyEscape, rl.GamepadButtonRightFaceRight) || back
}

func (p *battlePlayer) exhibitionAction() string {
	b := p.body
	if b.level.duel.playerHP <= 0 {
		// A decisive kill may schedule a respawn and end the round in
		// the same tick. The last recorded frame has no future respawns.
		field := b.level.waves.battle.field
		if seconds := p.revive - field.elapsed; !field.finished && seconds > 0 {
			return fmt.Sprintf("Reaparece en %d s", int(math.Ceil(float64(seconds))))
		}
		return "Fuera de combate"
	}
	if b.level.waves.heldInBattle() {
		return "En un agarre"
	}
	actor := b.activeActor()
	action := combatActionLabel(actor.motion.state, b.actor.class, actor != b.actor)
	if actor != b.actor {
		return "Caos   ·   " + action
	}
	return action
}

func (p *battlePlayer) drawVitals(x, y, length, height int32) {
	d := &p.body.level.duel
	for i, v := range [2]struct {
		value, limit int
		color        rl.Color
	}{
		{d.playerHP, d.hero.maxHealth(), healMint},
		{d.playerArmor, d.hero.stats.armor, rl.SkyBlue},
	} {
		line := y + int32(i)*(height+height/2+1)
		rl.DrawRectangle(x, line, length, height, slate)
		rl.DrawRectangle(x, line, length*int32(v.value)/int32(max(1, v.limit)), height, v.color)
	}
}

// Read the last decision, never re-run the AI from a draw call. A slot
// refers to the selected bot's own list of opponents and allies.
func (p *battlePlayer) exhibitionTarget() string {
	b := p.body
	if b.level.duel.playerHP <= 0 {
		return ""
	}
	if p.brain.bank != nil {
		return "→  Suelo firme"
	}
	if p.brain.seekingHeal {
		return "→  Curación"
	}
	c := p.exhibitionFocus()
	if c == nil {
		return ""
	}
	if c.cellSlot > 0 {
		return fmt.Sprintf("→  %s de %02d", cellLabel(c.class), c.cellOwner+1)
	}
	if c.friendly {
		return "Escolta a " + c.name
	}
	return "→  " + c.name
}

// A target is local to the observing fighter. The spectator's slot zero
// can refer to somebody else at the same index.
func (p *battlePlayer) exhibitionFocus() *stageCreature {
	g := p.body.level
	if g.duel.playerHP <= 0 || p.brain.bank != nil || p.brain.seekingHeal {
		return nil
	}
	index := p.brain.focus - 1
	if index < 0 || index >= len(g.waves.enemies) {
		return nil
	}
	c := &g.waves.enemies[index]
	if c.enemyHP <= 0 || c.name == "" {
		return nil
	}
	return c
}

func (a *arenaBattle) mapColumn(side int) (label string, first, count, stride int) {
	n := len(a.players)
	if a.mode == soloBattle {
		count = (n + 1) / 2
		first = side * count
		count = min(n-first, count)
		label = fmt.Sprintf("Puestos %02d a %02d", first+1, first+count)
		if count == 1 {
			label = fmt.Sprintf("Puesto %02d", first+1)
		}
		return label, first, count, 1
	}
	label = [2]string{"Equipo azul", "Equipo rojo"}[side]
	color := [2]string{"Azul", "Rojo"}[side]
	if a.mode == leaderBattle {
		label = fmt.Sprintf("%s · Líder %02d", color, a.leader(side)+1)
	} else if a.mode == golemBattle && a.carrier >= 0 && a.carrier%2 == side {
		label = fmt.Sprintf("%s · Espada %02d", color, a.carrier+1)
	}
	return label, side, n / 2, 2
}

// The map keeps seats in formation order. Its two lists can also be
// clicked when markers coincide or several bots share a platform.
func (x *battleExhibition) mapRosters(width, height int32, mouse rl.Vector2) int {
	a := x.world.level.waves.battle
	side := exhibitionMapSide(width, height)
	w := exhibitionRosterWidth(width, side)
	const row = 68
	pick := -1
	for col := range 2 {
		label, first, count, stride := a.mapColumn(col)
		left := (width-side)/2 - 27 - w
		if col == 1 {
			left = (width+side)/2 + 27
		}
		h := int32(43 + row*count)
		top := (height - h) / 2
		fieldPlate(left, top, w, h)
		uiText(label, left+14, top+12, 15, gold)
		const vitals = "Vida   ·   Arm."
		uiText(vitals, left+w-14-textWidth(vitals, 13), top+14, 13, hudMetal)
		for j := range count {
			seat := first + j*stride
			p := &a.players[seat]
			d := &p.body.level.duel
			y := top + 36 + int32(row*j)
			box := rl.NewRectangle(float32(left)+6, float32(y), float32(w)-12, row-2)
			if seat == a.watching {
				rl.DrawRectangleRec(box, rl.Fade(gold, .12))
			}
			if d.playerHP > 0 && rl.CheckCollisionPointRec(mouse, box) {
				pick = seat
				rl.DrawRectangleLinesEx(box, 1, gold)
			}
			tint := a.ringColor(seat, 0)
			if d.playerHP <= 0 {
				tint = hudMetal
			} else if a.isLeader(seat) || a.carrier == seat {
				rl.DrawRectangle(left+7, y+4, 3, 17, gold)
			}
			uiText(p.name, left+14, y+5, 15, tint)
			values := fmt.Sprintf("%d  ·  %d", d.playerHP, d.playerArmor)
			uiText(values, left+w-14-textWidth(values, 14), y+6, 14, ink)
			p.drawVitals(left+14, y+26, w-28, 4)
			// Always reserve the right edge for the target number, even
			// during long recoveries at the smallest supported resolution.
			space := w - 28
			if goal := p.exhibitionTarget(); goal != "" {
				tw := textWidth(goal, 13)
				uiText(goal, left+w-14-tw, y+43, 13, ink)
				space -= tw + 10
			}
			action := p.exhibitionAction()
			if textWidth(action, 13) > space && p.body.level.duel.playerAttack == riseAttack {
				action = "Contraataque"
			}
			uiText(fittedLabel(uiFont, action, float32(space)*.95, 13), left+14, y+43, 13, hudMetal)
		}
	}
	return pick
}

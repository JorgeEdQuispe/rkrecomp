package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (r *stageGuide) caption() string {
	if r.fail != "" {
		return r.fail
	}
	if r.seek > r.next {
		if r.lesson != nil && r.lesson.findNext {
			return "Buscando el siguiente ejercicio…"
		}
		if r.findWave {
			if r.world.level.tower != nil {
				return "Buscando la siguiente sala…"
			}
			return "Buscando la siguiente oleada…"
		}
		return fmt.Sprintf("Buscando %s…", reportTime(float32(r.seek)/routeHz))
	}
	if r.lesson != nil {
		if r.finished() {
			return "¡Tutorial completado!"
		}
		return r.lessonAction()
	}
	if r.finished() {
		rank := ""
		if m := r.world.level.waves; m != nil {
			rank = m.reward.Class
		} else {
			rank = r.world.level.tower.reward.Class
		}
		return "Victoria   ·   Rango " + rank
	}
	if len(r.tracks) > 1 {
		return fmt.Sprintf("Etapa %02d   ·   %d arqueras   ·   %d bajas", r.id, len(r.tracks), r.world.level.waves.kills)
	}
	return r.action(0)
}

func (r *stageGuide) action(seat int) string {
	if r.next == 0 {
		return "Equipar " + classes[r.hero].gear[1].label
	}
	track := r.tracks[seat]
	f := track[r.next-1]
	var parts []string
	var move string
	keys := [4]string{"W", "S", "A", "D"}
	if seat != 0 {
		keys = [4]string{"I", "K", "J", "L"}
	}
	if f.walk.Z < -.28 {
		move = keys[0]
	} else if f.walk.Z > .28 {
		move = keys[1]
	}
	if f.walk.X < -.28 {
		move += keys[2]
	} else if f.walk.X > .28 {
		move += keys[3]
	}
	if move != "" {
		parts = append(parts, move)
	}
	b := r.world.localView(seat)
	if b.guarding {
		parts = append(parts, "Guardia")
	}
	// Brief taps remain readable at normal speed.
	since := max(0, r.next-10)
	var recent uint16
	for _, past := range track[since:r.next] {
		if past.buttons&(swapButton|chaosButton) != 0 {
			recent = 0
		}
		recent |= past.buttons
	}
	if recent&swapButton != 0 {
		parts = append(parts, "Q   "+classes[r.hero].gear[b.actor.weaponSlot].label)
	}
	if attack := guideAttack(b); attack != "" {
		parts = append(parts, attack)
	}
	if recent&jumpButton != 0 && b.jumping {
		parts = append(parts, "Salto")
	}
	if recent&chaosButton != 0 {
		parts = append(parts, "Caos")
	}
	for i, b := range []uint16{nakButton, panzerButton, crossbowButton} {
		if recent&b != 0 {
			if seat == 0 {
				parts = append(parts, fmt.Sprintf("Ctrl+%d", i+1))
			} else {
				parts = append(parts, "Invocar")
			}
		}
	}
	if len(parts) == 0 {
		return "En posición"
	}
	return strings.Join(parts, "   ·   ")
}

func guideAttack(b *scene) string {
	// A tap can select a recovery, or arrive while a hit or weapon change
	// prevents an attack. Describe the result, including the actual charge.
	d := &b.level.duel
	if d.recovering() {
		if d.playerAttack == riseAttack || (d.playerAttack == fallFront || d.playerAttack == fallBack) && d.wakeChoice == riseAttack {
			return "Levante ofensivo"
		}
		return "Recuperarse"
	}
	if d.inStandingHit() || b.actor.changingWeapon() {
		return ""
	}
	id := b.actor.class.id
	if b.activeActor() != b.actor {
		if d.chaos.charge > 0 {
			return guideCharge("Cargar Caos", d.chaos.charge, chaosChargeTime)
		}
		if d.playerWait <= 0 {
			return ""
		}
		moves := chaosTechniques[id]
		switch d.playerAttack {
		case guardSpecial, phoenix, chaosPrayer:
			return moves[2]
		case chargedStrike, castingFireBall:
			return moves[1]
		case attacking, meleeStrike, comboTwo, comboThree, jumpStrike:
			return moves[0]
		}
		return ""
	}
	if id == "mage" {
		return guideMageAttack(b)
	}
	if d.bowDrawn {
		if id == "battlebow" {
			return guideCharge("Tensar arco", d.bowHeld, bowDrawTime)
		}
		return "Apuntar " + b.actor.class.gear[1].label
	}
	if d.chargeTime > 0 {
		if b.actor.weaponSlot == 1 && id == "ninja" {
			return guideCharge("Cargar lluvia", d.chargeTime, rainCharge)
		}
		return "Cargar golpe"
	}
	if d.playerWait <= 0 {
		return ""
	}
	switch d.playerAttack {
	case jumpStrike:
		return "Ataque en salto"
	case airThrow:
		return "Shurikens en el aire"
	case fallingStars:
		return "Lluvia de shurikens"
	case attacking, runningThrow:
		switch id {
		case "ninja":
			return "Abanico de shurikens"
		case "battlebow":
			return "Disparar flecha"
		}
		return "Lanzar " + b.actor.class.gear[1].label
	case guardSpecial:
		return guardMoves[id]
	case chargedStrike:
		return "Golpe cargado"
	}
	if isCombo(d.playerAttack) {
		return "Ataque cuerpo a cuerpo"
	}
	return ""
}

func guideCharge(label string, held, full float32) string {
	return fmt.Sprintf("%s   %d %%", label, min(100, int(100*(held+1e-6)/full)))
}

func guideMageAttack(b *scene) string {
	d, cast := &b.level.duel, &b.level.cast
	if b.actor.weaponSlot == 1 {
		if cast.charging != noSpell {
			name := "bomba"
			if cast.charging == fireBall {
				name = "bola de fuego"
			}
			return guideCharge("Cargar "+name, cast.held, fireBallCharge)
		}
		if d.playerWait > 0 {
			switch d.playerAttack {
			case castingFireBall:
				return "Lanzar bola de fuego"
			case attacking:
				return "Lanzar bomba"
			case jumpStrike:
				return "Golpe de maza en salto"
			}
		}
		return ""
	}
	if d.chargeTime > 0 {
		return "Cargar curación"
	}
	if d.playerWait <= 0 {
		return ""
	}
	switch d.playerAttack {
	case chargedStrike:
		return "Bendición curativa"
	case projection:
		return "W W + clic   Púas"
	case guardSpecial:
		return "Tornado"
	case meleeStrike, comboTwo, jumpStrike:
		return "Ataque con bastón"
	}
	return ""
}

func (r *stageGuide) view(src *scene, p displaySettings) bool {
	back := menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || rl.IsKeyPressed(rl.KeyF10)
	// Finish drawing on every transition so the same Esc, B or F10 press
	// cannot also dismiss the underlying guide or mission selector.
	dt := float32(0)
	if r.manual {
		s := r.world
		bag := int32(rl.KeyI)
		if s.splitRound() != nil {
			bag = rl.KeyBackspace
			back = s.hostPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || rl.IsKeyPressed(rl.KeyF10)
		}
		back = back || padPressed(rl.GamepadButtonMiddleRight)
		ended, _ := s.level.campaignResult()
		switch {
		case r.allyOpen:
			if back || s.hostPress(bag, rl.GamepadButtonMiddleLeft) {
				r.closeTeam()
			}
			back = false
		case back && r.mapView == tacticalMap:
			r.mapView, back = radarMap, false
		case back:
			rl.EnableCursor()
			r.jumpTo(src, r.next)
			r.paused, back = true, false
		case !rl.IsWindowFocused() || ended:
			r.settle = 2
		case s.level.minimap.texture.ID != 0 && s.toggleLocalMap(&r.mapView):
			r.settle = 2
		case r.mapView == tacticalMap:
			r.settle = 2
		case r.lesson == nil && s.level.waves != nil && s.level.duel.playerHP > 0 && s.hostPress(bag, rl.GamepadButtonMiddleLeft):
			r.allyOpen = true
			rl.EnableCursor()
		default:
			r.practiceInput()
			s.lastCamera = s.updateCamera(r.settle == 0)
			r.settle = max(0, r.settle-1)
			dt = min(rl.GetFrameTime(), .05)
		}
	} else if rl.IsWindowFocused() {
		switch {
		case back && r.mapView == tacticalMap:
			r.mapView, back = radarMap, false
		case !back && r.lesson == nil && r.world.level.minimap.texture.ID != 0 && r.world.toggleLocalMap(&r.mapView):
			// Keep the current frame when the map opens or closes.
		case !back && r.mapView != tacticalMap:
			dt = r.tick(src, rl.GetFrameTime())
		}
	}
	s := r.world
	if s.lastCamera.Fovy == 0 || !r.manual {
		s.lastCamera = r.playbackCamera(rl.GetFrameTime())
	}
	var afterFrame func()
	camera := s.lastCamera
	s.listenField(camera)
	s.level.advanceSky(dt)
	rl.BeginDrawing()
	rl.ClearBackground(slate)
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, 1200, 660), w/1070, h/565)
	if scale <= 0 {
		src.surface.present()
		return false
	}
	width, height := int32(w/scale), int32(h/scale)
	preview := r.seekMap()
	portrait := s.showingGuideVictory()
	dt = r.worldDelta(dt, preview)
	if preview {
		r.drawSeekMap(width, height, scale)
	} else {
		shadow := s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
		if s.splitRound() != nil {
			fieldHeight := int32(h)
			if !r.manual {
				fieldHeight = int32(float32(height-152) * scale)
			}
			s.drawSplitWorld(p, slate, shadow, dt, r.mapView, &src.surface, fieldHeight)
		} else {
			src.surface.draw(p, slate, func() { s.drawWorld(camera, shadow, dt) })
			if !portrait {
				s.drawSight(camera, scale)
			}
		}
	}
	rl.BeginMode2D(rl.Camera2D{Zoom: scale})
	if !preview && s.splitRound() == nil && !portrait {
		s.drawRivalHUD(camera, scale, width, height)
	}
	if r.manual {
		r.drawPractice(width, height)
		if r.allyOpen {
			r.drawTeam(rl.Vector2Scale(rl.GetMousePosition(), 1/scale), width, height)
		}
	} else if r.mapView == tacticalMap {
		r.drawTacticalMap(width, height)
	} else {
		if !preview && r.lesson == nil && s.splitRound() == nil && r.mapView == radarMap && s.level.minimap.texture.ID != 0 {
			s.level.minimap.draw(s, width, height-146, radarMap)
		}
		mouse := rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
		if !back {
			back, afterFrame = r.drawControls(src, mouse, width, height)
		}
	}
	rl.EndMode2D()
	src.surface.present()
	// Rebuilding a recording draws its own loading frames and releases
	// textures submitted by the scene we just displayed.
	if afterFrame != nil {
		afterFrame()
	}
	return back
}

func (r *stageGuide) drawSeekMap(w, h int32, scale float32) {
	s := r.world
	var g *gallery
	if s.loading != nil {
		g = s.loading.g
	}
	menuBackdrop(g)
	// Leave a margin between the top plates and the time bar, even
	// with a large UI scale. The legend needs space for all six symbols.
	const top, bottom, border, legend, gap = 89, 146, 12, 32, 16
	space := h - top - bottom - 2*border - legend
	side := min(int32(480), space-2*gap)
	width := max(side, 426)
	x, y := (w-side)/2, top+border+(space-side)/2
	rl.BeginMode2D(rl.Camera2D{Offset: rl.NewVector2(float32(x)*scale, float32(y)*scale), Zoom: scale})
	left := (side - width) / 2
	fieldPlate(left-border, -border, width+2*border, side+2*border+legend)
	rl.DrawRectangle(left, 0, width, side, hudWell)
	s.level.minimap.draw(s, side, side, teamMap)
	drawMapLegend(left, side+12, width, false)
	rl.EndMode2D()
}

func (r *stageGuide) drawTacticalMap(w, h int32) {
	s, view := r.world, r.world
	if split := s.splitRound(); split != nil {
		view = s.localView(split.mapSeat)
	}
	s.level.minimap.draw(view, w, h, tacticalMap)
}

func (r *stageGuide) drawPractice(w, h int32) {
	s := r.world
	if ended, won := s.level.campaignResult(); ended {
		if r.lesson != nil {
			won = s.level.waves.tutorial.won
		}
		fieldPlate(w/2-275, h/2-58, 550, 116)
		text := "Fin de la práctica"
		if won {
			text = "¡Práctica superada!"
		}
		uiText(text, (w-textWidth(text, 26))/2, h/2-38, 26, gold)
		uiText("Esc / B    Volver a la guía sin guardar recompensas", w/2-217, h/2+10, 16, ink)
		return
	}
	if s.splitRound() == nil {
		s.drawCombatHUD(w, h)
		if r.mapView == radarMap && s.level.minimap.texture.ID != 0 {
			s.level.minimap.draw(s, w, h, r.mapView)
		}
		if m := s.level.waves; m != nil {
			m.hud(s, w, h)
		} else if t := s.level.tower; t != nil {
			t.hud(s)
		}
		title := "PRÁCTICA    /    SIN RECOMPENSAS"
		left := (w - textWidth(title, 15)) / 2
		if r.lesson != nil {
			left = w - 21 - textWidth(title, 15)
		}
		hudInscription(title, left, 19, 15, gold)
	}
	if r.mapView == tacticalMap {
		r.drawTacticalMap(w, h)
	} else if r.hint != "" && rl.GetTime() < r.hintUntil {
		hudInscription(r.hint, (w-textWidth(r.hint, 15))/2, h-vitalOriginFromBottom-8, 15, ink)
	}
}

// Keep the entire objective in the guide header. The four-seat roster
// leaves larger gaps between values than this panel can accommodate.
func (p *stageParty) guideScore() string {
	return strings.Join(strings.Fields(p.score()), " ")
}

func (r *stageGuide) drawControls(src *scene, mouse rl.Vector2, w, h int32) (bool, func()) {
	s := r.world
	changeClass := false
	if s.splitRound() != nil && r.seekMap() {
		// The map replaces the per-seat panels while fast-forwarding.
		party := s.level.waves.party
		fieldPlate(16, 16, 430, 73)
		uiText(fmt.Sprintf("GUÍA   /   %02d   /   %d ARQUERAS", r.id, len(r.tracks)), 33, 25, 14, gold)
		uiText(campaignNames[r.id-1], 32, 48, 20, ink)
		fieldPlate(w-446, 16, 430, 73)
		uiText("EQUIPO", w-429, 25, 14, gold)
		uiText(fittedLabel(uiFont, party.guideScore(), 395, 17), w-429, 49, 17, ink)
	} else if s.splitRound() == nil {
		if r.lesson != nil {
			s.level.waves.tutorialHUD(s, w, h)
		} else {
			fieldPlate(16, 16, 430, 73)
			uiText(fmt.Sprintf("GUÍA   /   %02d   /   %s", r.id, strings.ToUpper(classes[r.hero].label)), 33, 25, 14, gold)
			uiText(fittedLabel(uiFont, campaignNames[r.id-1], 268, 20), 32, 48, 20, ink)
			label := "Clase    F3"
			if prompts.row != 0 {
				label = "Clase    L3"
			}
			changeClass = campaignControl(mouse, 310, 31, 120, 42, label, false) || menuPress(rl.KeyF3, rl.GamepadButtonLeftThumb)
		}
		d := &s.level.duel
		fieldPlate(w-285, 16, 269, 73)
		uiText(fmt.Sprintf("Vida   %d / %d", d.playerHP, d.hero.maxHealth()), w-268, 25, 15, ink)
		if r.lesson != nil {
			name := s.actor.class.label
			uiText(name, w-33-textWidth(name, 15), 25, 15, hudMetal)
		} else if m := s.level.waves; m != nil {
			uiText(fmt.Sprintf("%d CP", m.cp), w-114, 25, 15, hudMetal)
		}
		hudMeter(w-265, 52, 227, 5, d.playerHP, d.hero.maxHealth(), rl.DarkGreen, healGreen)
		hudMeter(w-265, 66, 227, 3, d.playerArmor, d.hero.stats.armor, bronze, hudAmber)
	}
	x, y := w/2-510, h-146
	fieldPlate(x, y, 1020, 134)
	x += 16
	caption := r.caption()
	uiText(fittedLabel(uiFont, caption, 404, 17), x, y+12, 17, gold)
	waveStep := 0
	marks := r.waveMarks
	helpX := x + 410
	if r.lesson != nil {
		marks = r.lesson.marks
	} else {
		name := "Oleada"
		if s.level.tower != nil {
			name = "Sala"
		}
		if n := r.waveNumber(); n > 0 {
			name += fmt.Sprintf(" %d", n)
		}
		if campaignControl(mouse, helpX, y+6, 37, 29, "↑", false) || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
			waveStep = -1
		}
		uiText(name, helpX+88-textWidth(name, 15)/2, y+12, 15, ink)
		if campaignControl(mouse, helpX+139, y+6, 37, 29, "↓", false) || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
			waveStep = 1
		}
		helpX += 192
	}
	help := "Sin recompensas"
	if r.paused && !r.finished() && r.seek <= r.next {
		help = "Punto / X   Avanzar un cuadro"
	} else if prompts.row != 0 {
		help = "L1 / R1   Saltar 10 s"
	} else if r.lesson != nil {
		help = "Clic en la barra para saltar   ·   Sin recompensas"
	}
	timing := fmt.Sprintf("%s  /  %s", reportTime(float32(r.next)/routeHz), reportTime(float32(r.length())/routeHz))
	timeX := x + 986 - textWidth(timing, 15)
	uiText(fittedLabel(uiFont, help, float32(timeX-helpX-12), 14), helpX, y+14, 14, hudMetal)
	uiText(timing, timeX, y+13, 15, ink)
	const length = 985
	track := rl.NewRectangle(float32(x), float32(y+37), length, 30)
	ratio := float32(r.next) / float32(r.length())
	fill := int32(length * ratio)
	rl.DrawRectangle(x, y+49, length, 6, iron)
	rl.DrawRectangle(x, y+49, fill, 6, bronze)
	for _, frame := range marks {
		if frame > 0 {
			rl.DrawRectangle(x+int32(length*frame/r.length()), y+46, 2, 12, ink)
		}
	}
	rl.DrawCircle(x+fill, y+52, 6, gold)
	at := -1
	if rl.CheckCollisionPointRec(mouse, track) {
		fraction := max(0, min(1, (mouse.X-track.X)/track.Width))
		frame := int(fraction*float32(r.length()) + .5)
		rl.DrawRectangle(int32(mouse.X)-1, y+41, 2, 22, ink)
		label := reportTime(float32(frame) / routeHz)
		tx := max(x, min(x+984-textWidth(label, 15), int32(mouse.X)-textWidth(label, 15)/2))
		rl.DrawRectangle(tx-6, y+6, textWidth(label, 15)+12, 32, hudWell)
		uiText(label, tx, y+12, 15, ink)
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			at = frame
		}
	}
	if menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) {
		at = max(0, r.next-10*routeHz)
	}
	if menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) {
		at = r.next + 10*routeHz
	}
	if rl.IsKeyPressed(rl.KeyEnd) {
		at = r.length()
	}
	if rl.IsKeyPressed(rl.KeyHome) {
		at = 0
	}
	y += 76
	if campaignControl(mouse, x, y, 135, 42, "Salir    Esc / B", false) {
		return true, nil
	}
	if campaignControl(mouse, x+146, y, 124, 42, "Inicio    R", false) || rl.IsKeyPressed(rl.KeyR) {
		at = 0
	}
	if campaignControl(mouse, x+293, y, 47, 42, "←", false) || menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		r.rate = max(0, r.rate-1)
	}
	if campaignControl(mouse, x+420, y, 47, 42, "→", false) || menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		r.rate = min(len(guideRates)-1, r.rate+1)
	}
	speed := fmt.Sprintf("%g×", guideRates[r.rate])
	uiText(speed, x+380-textWidth(speed, 17)/2, y+10, 17, gold)
	label := "Pausar"
	if r.paused {
		label = "Reproducir"
	}
	if r.finished() {
		label = "Repetir"
	}
	if prompts.row == 0 {
		label += "    Espacio"
	} else {
		label += "    Y"
	}
	if campaignControl(mouse, x+489, y, 208, 42, label, false) || menuPress(rl.KeySpace, rl.GamepadButtonRightFaceUp) {
		if r.finished() {
			at, r.paused = 0, false
		} else {
			// Space must also stop an in-flight seek at the visible frame.
			if r.seek > r.next {
				at = r.next
			}
			r.paused = !r.paused
		}
	}
	if !r.finished() && r.seek <= r.next {
		if campaignControl(mouse, x+710, y, 278, 42, "Practicar aquí    Intro / A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			r.takeControl(src)
			rl.DisableCursor()
		}
	} else if r.seek > r.next {
		if campaignControl(mouse, x+710, y, 278, 42, "Detener búsqueda   Intro / A", false) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			r.paused, at = true, r.next
		}
	} else {
		uiText("Elige un punto para practicar", x+721, y+11, 15, hudMetal)
	}
	if !r.manual && !r.finished() && menuPress(rl.KeyPeriod, rl.GamepadButtonRightFaceLeft) {
		r.paused, at = true, r.next+1
	}
	switch {
	case r.manual:
	case changeClass:
		return false, func() {
			if err := r.changeHero(src, cycleIndex(r.hero, 1, len(classes))); err != nil {
				r.fail = err.Error()
			}
		}
	case at >= 0:
		return false, func() { r.jumpTo(src, at) }
	case waveStep != 0:
		return false, func() { r.seekWave(src, waveStep) }
	case r.lesson != nil:
		if dir := lessonStep(mouse, w); dir != 0 {
			return false, func() { r.seekExercise(src, dir) }
		}
	}
	return false, nil
}

func (r *stageGuide) closeTeam() {
	r.allyOpen = false
	rl.DisableCursor()
	r.settle = 2
}

func (r *stageGuide) drawTeam(mouse rl.Vector2, w, h int32) {
	s := r.world
	m := s.level.waves
	x, y := w/2-252, h/2-159
	fieldPlate(x, y, 504, 318)
	uiText("Invocaciones", x+20, y+16, 23, gold)
	uiText(fmt.Sprintf("%d CP", m.cp), x+369, y+19, 18, ink)
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		r.allySlot = cycleIndex(r.allySlot, -1, len(m.data.Cells))
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		r.allySlot = cycleIndex(r.allySlot, 1, len(m.data.Cells))
	}
	for i, c := range m.data.Cells {
		row := y + 58 + int32(65*i)
		color, click := supplyRow(mouse, x+18, row, 468, 61, i == r.allySlot)
		desc := fmt.Sprintf("%d CP", c.SummonCP)
		live := m.activeCell(i + 1)
		if live != nil {
			desc = fmt.Sprintf("%d / %d HP", live.enemyHP, live.foe().hp)
			if m.distantAlly(live, s.pos) {
				desc = "Llamar gratis"
			}
		}
		s.hudArt.drawCell(c.Class, rl.NewRectangle(float32(x+28), float32(row+5), 51, 51), live != nil || m.cp >= c.SummonCP)
		uiText(strings.ToUpper(c.Class), x+90, row+18, 18, color)
		uiText(desc, x+462-textWidth(desc, 16), row+20, 16, hudMetal)
		if click {
			r.allySlot = i
			r.callAlly(i + 1)
			r.closeTeam()
			return
		}
	}
	if campaignControl(mouse, x+18, y+265, 155, 36, "Atrás   Esc / B", false) {
		r.closeTeam()
	}
	if campaignControl(mouse, x+267, y+265, 219, 36, "Invocar    Intro / A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		r.callAlly(r.allySlot + 1)
		r.closeTeam()
	}
}

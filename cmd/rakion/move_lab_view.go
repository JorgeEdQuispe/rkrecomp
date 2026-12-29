package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type labControls struct {
	action string
	frame  int
}

func (l *moveLab) view(src *scene, p displaySettings) bool {
	s := l.world
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, 1200, 660), w/1070, h/580)
	focus := rl.IsWindowFocused()
	dt := float32(0)
	back := focus && (menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || l.manual && padPressed(rl.GamepadButtonMiddleRight))
	cmd := labControls{frame: -1}
	if l.manual {
		switch {
		case back:
			cmd.action = "volver"
		case !focus:
			l.settle = 2
		case menuPress(rl.KeyR, rl.GamepadButtonMiddleLeft):
			cmd.action = "practicar"
		default:
			s.lastCamera = s.updateCamera(l.settle == 0)
			l.results.observe(l.run.victims)
			l.settle = max(0, l.settle-1)
			dt = min(rl.GetFrameTime(), .05)
		}
	} else {
		if back {
			cmd.action = "salir"
			if l.listOpen || l.report.open {
				cmd.action = "cerrar"
			} else if l.clean {
				cmd.action = "paneles"
			}
		}
		if focus && !back && !l.listOpen && !l.report.open && l.warning == "" {
			l.cameraInput()
			s.effects = src.effects
			if guideRates[l.rate] > 1 {
				s.effects = nil
			}
			dt = l.tick(rl.GetFrameTime())
		}
		if scale > 0 {
			s.lastCamera = l.cameraFor(w/h, h/scale)
		}
	}
	camera := s.lastCamera
	s.effects.listen(camera, s.activeActor(), s.playerDrawPos(), s.poseFacing())
	rl.BeginDrawing()
	rl.ClearBackground(slate)
	if scale > 0 {
		width, height := int32(w/scale), int32(h/scale)
		shadow := s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
		src.surface.draw(p, slate, func() { s.drawWorld(camera, shadow, dt) })
		if l.manual {
			s.drawSight(camera, scale)
		}
		rl.BeginMode2D(rl.Camera2D{Zoom: scale})
		if l.manual {
			s.drawRivalHUD(camera, scale, width, height)
			s.drawCombatHUD(width, height)
			if m := s.level.waves; m != nil {
				m.formation.drawScores(width, m.enemies)
			}
			title, keys := l.run.lesson(s.actor.class, prompts.row)
			fieldPlate(18, 16, 492, 76)
			uiText("PRÁCTICA    /    "+strings.ToUpper(title), 34, 27, 15, gold)
			moveText(keys, 34, 53, 17, 458, ink)
			v := l.results
			score := v.score()
			fieldPlate(width-373, 16, 355, 44)
			moveText(score, width-361, 27, 16, 330, ink)
		} else {
			mouse := rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
			var input labControls
			if l.report.open {
				input = l.reportPanel(mouse, width, height)
			} else if l.listOpen {
				input = l.moveList(mouse, width, height)
			} else {
				input = labControls{frame: -1}
				if !l.clean {
					if !l.markVictim(camera, scale, width, height) {
						s.drawDamageMarks(&s.level.combatFX.damage, camera, scale, width, height)
					}
					input = l.panel(mouse, width, height)
				} else if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
					input.action = "paneles"
				}
				l.shortcuts(&input)
			}
			if focus && !back {
				cmd = input
			}
			if l.warning != "" {
				hudChip(l.warning, 18, 122, 16, hudAmber)
			}
		}
		rl.EndMode2D()
	}
	src.surface.present()
	// Commit after rendering so a changed class never frees a mesh in use.
	if cmd.action == "salir" {
		return true
	}
	if err := l.apply(src, cmd); err != nil {
		l.warning = err.Error()
		l.paused = true
		rl.EnableCursor()
	}
	return false
}

func (l *moveLab) cameraInput() {
	dt := min(.05, rl.GetFrameTime())
	pad := gamepadMotion()
	turn := pad.look.X
	if rl.IsKeyDown(rl.KeyA) {
		turn--
	}
	if rl.IsKeyDown(rl.KeyD) {
		turn++
	}
	var mouse rl.Vector2
	if rl.IsMouseButtonDown(rl.MouseButtonRight) {
		mouse = rl.GetMouseDelta()
	}
	l.orbit -= float64(mouse.X*.011 + turn*dt*2.7)
	l.tilt = max(-.55, min(1.25, l.tilt+float64(mouse.Y*.009+pad.look.Y*dt*1.65)))
	l.zoom = max(.48, min(2.35, l.zoom-rl.GetMouseWheelMove()*.1))
	if rl.IsMouseButtonPressed(rl.MouseButtonMiddle) {
		l.orbit, l.tilt, l.zoom = 0, 0, 1
	}
}

func (l *moveLab) apply(src *scene, cmd labControls) error {
	if cmd.frame >= 0 {
		return l.seek(cmd.frame)
	}
	switch cmd.action {
	case "":
		return nil
	case "paneles":
		l.clean = !l.clean
		if l.clean {
			rl.HideCursor()
		} else {
			rl.ShowCursor()
		}
		return nil
	case "lista":
		l.clean = false
		rl.ShowCursor()
		l.listOpen, l.cursor = true, l.move
		return nil
	case "informe":
		l.clean = false
		rl.ShowCursor()
		l.report.present(l.run.frame)
		return nil
	case "evento":
		if at, ok := l.report.eventPosition(); ok {
			l.report.marker, l.report.open = true, false
			return l.seek(at)
		}
		return nil
	case "cerrar":
		l.listOpen, l.report.open = false, false
		return nil
	case "elegir":
		l.listOpen, l.move = false, l.cursor
	case "antes":
		l.jumpAt = max(0, l.run.jumpAt-1)
	case "después":
		l.jumpAt = min(57, l.run.jumpAt+1)
	case "ajustar":
		l.jumpAt = -1
	case "volver":
		rl.EnableCursor()
		return l.seek(l.returnTo)
	case "practicar":
		l.clean = false
		rl.ShowCursor()
		if err := l.practice(src); err != nil {
			return err
		}
		rl.DisableCursor()
		return nil
	case "pausa":
		if l.run.frame == l.duration {
			if err := l.seek(0); err != nil {
				return err
			}
			l.paused = false
		} else {
			l.paused = !l.paused
		}
		return nil
	case "inicio":
		if err := l.seek(0); err != nil {
			return err
		}
		l.paused = false
		return nil
	case "lento":
		l.rate = max(0, l.rate-1)
		return nil
	case "rápido":
		l.rate = min(3, l.rate+1)
		return nil
	case "cajas":
		l.world.showHitboxes = !l.world.showHitboxes
		return nil
	case "clase":
		if err := l.nextClass(); err != nil {
			return err
		}
	case "siguiente":
		l.move = cycleIndex(l.move, 1, len(l.moves))
	case "anterior":
		l.move = cycleIndex(l.move, -1, len(l.moves))
	case "arma":
		switch l.run.form {
		case "principal":
			l.selectForm("secundaria")
		case "secundaria":
			l.selectForm("caos")
		default:
			l.selectForm("principal")
		}
	case "blanco+":
		l.target = cycleIndex(l.target, 1, len(l.targets))
	case "blanco-":
		l.target = cycleIndex(l.target, -1, len(l.targets))
	case "grupo":
		l.group = !l.group
	}
	l.warning = ""
	return l.measure()
}

// Playback and camera shortcuts stay active with the panels hidden.
func (l *moveLab) shortcuts(out *labControls) {
	r := l.run
	switch {
	case rl.IsKeyPressed(rl.KeyI) || l.report.stickPressed():
		out.action = "informe"
	case rl.IsKeyPressed(rl.KeyH):
		out.action = "paneles"
	case menuPress(rl.KeyTab, rl.GamepadButtonMiddleRight):
		out.action = "lista"
	case menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft):
		out.action = "anterior"
	case menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight):
		out.action = "siguiente"
	case menuPress(rl.KeyF3, rl.GamepadButtonLeftThumb):
		out.action = "clase"
	case menuPress(rl.KeyQ, rl.GamepadButtonRightFaceLeft):
		out.action = "arma"
	case menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1):
		out.action = "blanco-"
	case menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1):
		out.action = "blanco+"
	case menuPress(rl.KeySix, rl.GamepadButtonMiddleLeft):
		out.action = "grupo"
	case menuPress(rl.KeyFive, rl.GamepadButtonRightThumb):
		out.action = "cajas"
	case rl.IsKeyPressed(rl.KeyR):
		out.action = "inicio"
	case menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown):
		out.action = "lento"
	case menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp):
		out.action = "rápido"
	case menuPress(rl.KeyComma, rl.GamepadButtonLeftTrigger2):
		out.frame = r.frame - 1
		if out.frame < 0 {
			out.frame = 0
		}
	case menuPress(rl.KeySpace, rl.GamepadButtonRightFaceUp):
		out.action = "pausa"
	case menuPress(rl.KeyPeriod, rl.GamepadButtonRightTrigger2):
		out.frame = r.frame + 1
	case menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown):
		out.action = "practicar"
	case rl.IsKeyPressed(rl.KeyEnd):
		out.frame = l.duration
	case rl.IsKeyPressed(rl.KeyHome):
		out.frame = 0
	}
}

func (l *moveLab) panel(mouse rl.Vector2, w, h int32) labControls {
	out := labControls{frame: -1}
	s, r := l.world, l.run
	c := s.actor.class
	title, keys := r.lesson(c, prompts.row)
	weapon := c.gear[0].label
	if r.form == "secundaria" {
		weapon = c.gear[1].label
	}
	if r.form == "caos" {
		weapon = "Caos"
	}
	classKey, gearKey, targetKey, groupKey, boxesKey := "F3", "Q", "Re / Av Pág", "6", "5"
	playKey, prevStep, nextStep := "Espacio", ",", "."
	hint := "Botón derecho   Girar   ·   Rueda   Zoom"
	if prompts.row != 0 {
		classKey, gearKey, targetKey, groupKey, boxesKey = "L3", "X", "L1 / R1", "Select", "R3"
		playKey, prevStep, nextStep = "Y", "L2", "R2"
		hint = "Stick derecho   Girar la cámara"
	}
	fieldPlate(16, 16, 444, 102)
	x := int32(32)
	listKey := "Tab"
	if prompts.row != 0 {
		listKey = "Start"
	}
	if campaignControl(mouse, x, 23, 140, 26, "Lista     "+listKey, false) {
		out.action = "lista"
	}
	moveText(fmt.Sprintf("%02d / %02d", l.move+1, len(l.moves)), x+153, 27, 14, 70, gold)
	moveText(title, x, 49, 23, 411, ink)
	moveText(keys, x, 82, 17, 412, hudMetal)
	if campaignControl(mouse, x+222, 23, 84, 26, "←", false) {
		out.action = "anterior"
	}
	if campaignControl(mouse, x+314, 23, 96, 26, "→", false) {
		out.action = "siguiente"
	}
	if r.cmd == "salto+I" {
		hint = "H   Ocultar paneles   ·   Rueda   Zoom"
		left := w/2 - 44
		fieldPlate(left, 16, 226, 102)
		timing := "ATAQUE EN EL SALTO"
		if prompts.row != 0 {
			timing = "TIEMPO   ·   STICK IZQ."
		}
		uiText(timing, left+113-textWidth(timing, 14)/2, 25, 14, gold)
		pad := gamepadMotion()
		adjust := pad.walk.X
		if pad.dpad {
			adjust = 0
		}
		if campaignControl(mouse, left+13, 48, 45, 30, "-", false) || rl.IsKeyPressed(rl.KeyMinus) || !l.stickHeld && adjust < -.65 {
			out.action = "antes"
		}
		uiText(fmt.Sprintf("%.2f s", float32(r.jumpAt)*demoStep), left+83, 53, 16, ink)
		if campaignControl(mouse, left+168, 48, 45, 30, "+", false) || rl.IsKeyPressed(rl.KeyEqual) || !l.stickHeld && adjust > .65 {
			out.action = "después"
		}
		l.stickHeld = abs32(adjust) > .65 || l.stickHeld && abs32(adjust) > .25
		if campaignControl(mouse, left+13, 84, 200, 26, "Restablecer", false) {
			out.action = "ajustar"
		}
	} else {
		x := w/2 - 62
		fieldPlate(x, 16, 250, 102)
		signals := s.level.combatFX.weapon.flags
		var active []string
		if signals.flame || s.weaponFirePower() > 0 {
			active = append(active, "Fuego")
		}
		if signals.spark {
			active = append(active, "Chispas")
		}
		if signals.thunder {
			active = append(active, "Rayo")
		}
		if signals.chi {
			active = append(active, "Energía")
		}
		label := strings.Join(active, " · ")
		if label == "" {
			label = "Sin señales activas"
			if s.level.combatFX.edges > 1 {
				label = "Estela"
			}
		}
		header := "EFECTOS DEL ARMA"
		if c.id == "mage" && r.form == "caos" && r.cmd == "I+D" {
			header = "CURA A ALIADOS"
			label = fmt.Sprintf("30 %%   ·   10 m   ·   %.2f s", s.level.prayerLeft())
		}
		uiText(header, x+14, 25, 13, hudMetal)
		moveText(label, x+14, 46, 15, 224, gold)
		if campaignControl(mouse, x+13, 75, 224, 32, "Ocultar paneles    H", false) {
			out.action = "paneles"
		}
	}
	fieldPlate(w-331, 16, 315, 102)
	v := l.results
	aim := l.targets[l.target].foe.name
	if l.group {
		aim += "   × 6"
	}
	x = w - 315
	moveText(aim, x, 27, 18, 156, gold)
	report := "Detalle    I"
	if prompts.row != 0 {
		report = "Detalle  LS ↓"
	}
	if campaignControl(mouse, x+165, 23, 121, 27, report, false) {
		out.action = "informe"
	}
	for i, label := range []string{"IMPACTOS", "DAÑO", "DERRIBOS"} {
		xx := x + int32(i)*98
		uiText(label, xx, 56, 13, hudMetal)
		uiText(fmt.Sprint([]int{v.hits, v.damage, v.falls}[i]), xx, 76, 23, ink)
	}
	if l.group && h > 640 {
		// The six cells keep their starting order after knockback.
		l.world.level.waves.formation.drawScoresAt(w-217, 128, l.world.level.waves.enemies)
	}
	const size int32 = 1024
	x, y := w/2-size/2, h-168
	fieldPlate(x, y, size, 154)
	x += 14
	bottom := y + 100
	var click = func(at, width int32, label string, primary bool) bool {
		return campaignControl(mouse, x+at, bottom, width, 39, label, primary)
	}
	// All controls can be operated with the mouse as well as hotkeys.
	row := func(at, width int32, label string) bool {
		return campaignControl(mouse, x+at, y+10, width, 33, label, false)
	}
	if row(0, 176, c.label+"    "+classKey) {
		out.action = "clase"
	}
	if row(184, 150, weapon+"    "+gearKey) {
		out.action = "arma"
	}
	if row(342, 47, "←") {
		out.action = "blanco-"
	}
	label := "Blanco     " + targetKey
	uiText(label, x+477-textWidth(label, 15)/2, y+16, 15, ink)
	if row(566, 47, "→") {
		out.action = "blanco+"
	}
	group := "Seis blancos"
	if l.group {
		group = "Un blanco"
	}
	if row(621, 196, group+"    "+groupKey) {
		out.action = "grupo"
	}
	hitboxes := "Colisiones"
	if s.showHitboxes {
		hitboxes = "Ocultar"
	}
	if row(825, 170, hitboxes+"    "+boxesKey) {
		out.action = "cajas"
	}
	// Short amber ticks show input events, tall marks show actual contacts.
	text := fmt.Sprintf("Cuadro %03d / %03d    ·    %.2f s", r.frame, l.duration, float32(r.frame)*demoStep)
	uiText(text, x, y+51, 15, ink)
	caption := v.reaction
	if caption == "" {
		caption = "Sin impacto"
		if r.frame < l.duration {
			caption = "En curso"
		}
	}
	if r.frame > 0 && r.frame <= r.hold {
		caption = "Cargando"
	}
	if r.frame == 0 {
		caption = "Inicio"
	}
	if l.group && v.targets > 0 {
		caption += fmt.Sprintf("   ·   Daño a %d / 6", v.targets)
	}
	if v.projectiles > 0 {
		caption = fmt.Sprintf("Aciertos   %d    ·    Blancos   %d", v.projectiles, v.targets)
	}
	if at, ok := l.report.eventPosition(); ok && l.report.marker && l.paused && at == r.frame {
		rec := &l.report.records[l.report.target]
		caption = rec.events[l.report.event].label()
		if l.group {
			caption = fmt.Sprintf("Puesto %d    ·    %s", l.report.target+1, caption)
		}
	}
	uiText(caption, x+244, y+50, 16, gold)
	uiText(hint, x+989-textWidth(hint, 14), y+52, 14, hudMetal)
	const track = 994
	pos := func(at int) int32 { return x + int32(at*track/max(1, l.duration)) }
	fill := pos(r.frame)
	line := y + 81
	rl.DrawRectangle(x, line, track, 5, iron)
	rl.DrawRectangle(x, line, fill-x, 5, bronze)
	for _, mark := range l.marks {
		xx := pos(mark.frame)
		if mark.button {
			rl.DrawRectangle(xx-1, line-4, 3, 12, hudAmber)
		}
		if mark.hit {
			rl.DrawRectangle(xx-1, line-7, 3, 19, healGreen)
		}
	}
	rl.DrawCircle(fill, line+2, 6, gold)
	if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(float32(x-3), float32(line-10), track+6, 24)) {
		ratio := max(0, min(1, (mouse.X-float32(x))/track))
		frame := int(ratio*float32(l.duration) + .5)
		rl.DrawRectangle(pos(frame), line-9, 2, 21, ink)
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			out.frame = frame
		}
	}
	if click(0, 118, "Salir   Esc / B", false) {
		out.action = "salir"
	}
	if click(126, 98, "Inicio   R", false) {
		out.action = "inicio"
	}
	if click(232, 48, "↓", false) {
		out.action = "lento"
	}
	rate := fmt.Sprintf("%g×", guideRates[l.rate])
	uiText(rate, x+319-textWidth(rate, 17)/2, bottom+9, 17, gold)
	if click(357, 48, "↑", false) {
		out.action = "rápido"
	}
	if click(415, 64, "-1   "+prevStep, false) {
		out.frame = r.frame - 1
		if out.frame < 0 {
			out.frame = 0
		}
	}
	text = "Pausa"
	if l.paused {
		text = "Seguir"
	}
	if r.frame == l.duration {
		text = "Repetir"
	}
	if click(487, 176, text+"    "+playKey, false) {
		out.action = "pausa"
	}
	if click(671, 64, "+1   "+nextStep, false) {
		out.frame = r.frame + 1
	}
	if click(747, 248, "Practicar     Intro / A", true) {
		out.action = "practicar"
	}

	return out
}

// This list uses the same authored commands as the viewer. Navigate in
// columns so the twenty Ninja techniques fit the smallest window.
func (l *moveLab) moveList(mouse rl.Vector2, w, h int32) labControls {
	out := labControls{frame: -1}
	c := l.world.actor.class
	x, y := w/2-477, h/2-266
	rl.DrawRectangle(0, 0, w, h, rl.Fade(iron, .63))
	fieldPlate(x, y, 954, 532)
	uiText("MOVIMIENTOS    /    "+strings.ToUpper(c.label), x+20, y+16, 17, gold)
	uiText("Esc / B    Volver", x+794, y+16, 16, hudMetal)
	const rows = 10
	wheel := rl.GetMouseWheelMove()
	if wheel > 0 || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		l.cursor = cycleIndex(l.cursor, -1, len(l.moves))
	}
	if wheel < 0 || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		l.cursor = cycleIndex(l.cursor, 1, len(l.moves))
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		if l.cursor < rows {
			l.cursor = min(l.cursor+rows, len(l.moves)-1)
		} else {
			l.cursor -= rows
		}
	}
	for i, m := range l.moves {
		xx, yy := x+18+int32(i/rows)*464, y+53+int32(i%rows)*40
		tint, click := supplyRow(mouse, xx, yy, 454, 38, l.cursor == i)
		if click {
			l.cursor = i
			out.action = "elegir"
		}
		r := moveRun{moveSequence: m, links: m.linkCount(c.id)}
		title, _ := r.lesson(c, prompts.row)
		weapon := c.gear[0].label
		if m.form == "secundaria" {
			weapon = c.gear[1].label
		}
		if m.form == "caos" {
			weapon = "Caos"
		}
		uiText(fmt.Sprintf("%02d", i+1), xx+10, yy+9, 15, gold)
		moveText(title, xx+45, yy+8, 17, 280, tint)
		uiText(weapon, xx+440-textWidth(weapon, 15), yy+9, 15, hudMetal)
	}
	if campaignControl(mouse, x+20, y+472, 146, 40, "Volver", false) || menuPress(rl.KeyTab, rl.GamepadButtonMiddleRight) {
		out.action = "cerrar"
	}
	uiText("Flechas   Elegir   ·   Clic   Ver la técnica", x+232, y+484, 15, hudMetal)
	if campaignControl(mouse, x+690, y+472, 242, 40, "Ver     Intro / A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		out.action = "elegir"
	}
	return out
}

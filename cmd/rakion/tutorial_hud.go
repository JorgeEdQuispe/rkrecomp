package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (m *waveRun) tutorialName(s *scene) string {
	if m.data.Tutorial == "stage" {
		return "Primera misión"
	}
	return "Tutorial de clase   /   " + s.actor.class.label
}

func (m *waveRun) tutorialGoal(s *scene) (rl.Vector3, bool) {
	key, e := m.currentExercise()
	if p, hint := m.trainingWaypoint(s, key); hint != "" {
		return p, true
	}
	if e.Action == "locate" {
		return worldPoint(e.Position), true
	}
	if e.Action == "entered" {
		if e.Target == "room4" && m.data.Tutorial != "stage" {
			if warp, ok := s.routePortal(); ok {
				return worldPoint(warp.Origin), true
			}
		}
		if m.hasGate {
			return m.lastGate, true
		}
	}
	if e.Action == "control check" || e.Action == "player npccheck" {
		return rl.Vector3{}, false
	}
	if m.target >= 0 && m.target < len(m.enemies) {
		if c := &m.enemies[m.target]; c.enemyHP > 0 && !c.friendly {
			return c.pos, true
		}
	}
	return rl.Vector3{}, false
}

func tutorialInput(key, pad string) string {
	if prompts.row != 0 {
		return pad
	}
	return key
}

func (m *waveRun) tutorialTask(s *scene) (string, string) {
	l := m.tutorial
	key, e := m.currentExercise()
	if m.data.Tutorial == "stage" {
		if _, hint := m.templeWaypoint(s, key); hint != "" {
			return "Camino al santuario", hint
		}
		if m.live() > 0 {
			return "Despeja la sala", fmt.Sprintf("Derrota a los Nak. Quedan %d en pie.", m.live())
		}
		if e.Action == "entered" {
			return "Avanza al santuario", "Cruza la puerta abierta que marca el radar."
		}
		if m.kills >= 12 {
			return "El santuario", "Has despejado las salas. Entra al santuario."
		}
		return "Tu primera misión", "Busca a los Nak en el radar y despeja cada sala."
	}
	if _, hint := m.trainingWaypoint(s, key); hint != "" {
		if m.belowTrainingBridge(s) {
			return "Regresa a la pasarela", hint
		}
		if key == "switch:tut_s620" {
			return "Posición de tiro", hint
		}
		return "Cruza el puente", hint
	}
	attack := tutorialInput("clic izquierdo", "R1")
	guard := tutorialInput("E", "L1")
	if s.controls == classic && prompts.row == 0 {
		guard = "Mayús"
	}
	change := tutorialInput("Q", "X")
	switch key {
	case "switch:tut_s130":
		return "Mira a tu alrededor", tutorialInput("Mueve el ratón", "Usa la palanca derecha") + " a ambos lados, arriba y abajo."
	case "switch:tut_s170":
		return "Ajusta la distancia", tutorialInput("Gira la rueda hacia delante y hacia atrás.", "Usa R1 para acercar y R2 para alejar la cámara.")
	case "switch:tut_s210":
		return "Desplázate a los lados", fmt.Sprintf("%s   ·   Izquierda %.1f m   /   Derecha %.1f m", tutorialInput("A y D", "Palanca izquierda"), l.progress["move left"], l.progress["move right"])
	case "switch:tut_s230":
		return "Avanza y retrocede", fmt.Sprintf("%s   ·   Avance %.1f m   /   Retroceso %.1f m", tutorialInput("W y S", "Palanca izquierda"), l.progress["move forward"], l.progress["move backward"])
	case "switch:tut_s250":
		return "Llega a la marca dorada", "Camina hasta el centro del círculo."
	case "switch:tut_s280":
		return "Salta", "Pulsa " + tutorialInput("Espacio", "A") + " con los pies en el suelo."
	case "switch:tut_s320", "switch:tut_s350", "switch:tut_s380":
		if s.actor.weaponSlot != 0 {
			return "Prepara tu arma principal", "Cambia de arma con " + change + "."
		}
		if key == "switch:tut_s320" {
			return "Golpe básico", "Acércate al Panzer y golpea con " + attack + "."
		}
		if key == "switch:tut_s350" {
			return "Encadena dos golpes", "Repite " + attack + " durante el primer golpe."
		}
		if e.Value == "stab" {
			return "Proyección de hielo", tutorialInput("Pulsa W dos veces y haz clic izquierdo.", "Empuja dos veces hacia delante y pulsa R1.")
		}
		return "Golpe cargado", "Mantén " + tutorialInput("clic derecho", "R2") + " dos segundos y suelta junto al Panzer."
	case "switch:tut_s420":
		return "Bloquea un golpe", "Mira al Panzer y mantén " + guard + " hasta detener su ataque."
	case "switch:tut_s437":
		return "Avanza con guardia", "Retrocede y luego avanza manteniendo " + guard + "."
	case "switch:tut_s460", "switch:tut_s606":
		return "Cambia de arma", "Pulsa " + change + " para equipar " + s.actor.class.gear[1].label + "."
	case "switch:tut_s490":
		if s.actor.weaponSlot != 1 {
			return "Equipa tu arma a distancia", "Pulsa " + change + " para cambiar de arma."
		}
		if s.shurikenEquipped() {
			return "Lanza shuriken", "Apunta al Panzer y pulsa " + attack + "."
		}
		if s.actor.class.id == "mage" {
			return "Lanza una bomba", "Mantén " + attack + " un instante y suelta cerca del Panzer."
		}
		return "Acierta a distancia", "Mantén " + attack + ", apunta al Panzer y suelta."
	case "switch:tut_s530":
		return "Vence al Panzer", "Ya puedes herirlo. Usa " + change + " para volver al cuerpo a cuerpo."
	case "switch:tut_s560":
		return "Cruza el puente", "Sigue la marca dorada hasta el edificio del fondo."
	case "switch:room4-enter":
		return "Entra al portal", "Busca el círculo verde en el interior del edificio."
	case "switch:tut_s620":
		if s.actor.weaponSlot != 1 {
			return "Equipa tu arma a distancia", "Pulsa " + change + " para cambiar de arma."
		}
		switch s.actor.class.id {
		case "mage":
			return "Bola de fuego", "Apunta, mantén " + tutorialInput("clic derecho", "R2") + " dos segundos y suelta."
		case "battlebow", "blacksmith":
			return "Al otro lado del foso", "Apunta un poco por encima del Panzer para compensar la caída."
		default:
			return "Al otro lado del foso", "Apunta a los Panzer y dispara con " + attack + "."
		}
	case "switch:room5-enter":
		return "Entra en la última sala", "Pasa por la puerta que acaba de abrirse."
	case "switch:cell1_use_check":
		return "Invoca a Taurus", tutorialInput("Pulsa 1", "Pulsa Select") + " para llamar a tu criatura de entrenamiento."
	case "switch:tut_s710", "switch:tut_s710_2":
		return "Derrota a los Nak", fmt.Sprintf("Quedan %d enemigos. Vigila tu espalda.", m.live())
	}
	if m.live() > 0 {
		return "Refuerzos", "Elimina a los enemigos a medida que aparezcan."
	}
	if l.summoned {
		return "Combate con Taurus", "Tu criatura atacará por su cuenta."
	}
	return "Prepárate", "Atiende la siguiente indicación."
}

func (m *waveRun) tutorialHUD(s *scene, width, height int32) {
	l := m.tutorial
	name := m.tutorialName(s)
	task, help := m.tutorialTask(s)
	if s.watchingGuide() && m.finished && l.won {
		task, help = "Todos los objetivos cumplidos", "Elige un punto de la barra para volver a practicar."
	}
	num := fmt.Sprintf("%d / %d", len(l.completed), l.total)
	timer := stageClock(max(0, m.data.Limit-int(m.elapsed)))
	const x = int32(20)
	y := int32(17)
	if s.showHitboxes || s.noclip != nil {
		y += 63
	}
	w := min(width-40, int32(474))
	h := int32(109)
	if len(l.controls) > 1 {
		h += 26
	}
	fieldPlate(x, y, w, h)
	uiText(name, x+15, y+11, 15, hudMetal)
	uiText(timer, x+w-16-textWidth(timer, 15), y+11, 15, ink)
	size := int32(22)
	for size > 15 && textWidth(task, size) > w-98 {
		size--
	}
	uiText(task, x+14, y+35, size, gold)
	uiText(num, x+w-15-textWidth(num, 15), y+40, 15, ink)
	size = 16
	for size > 11 && textWidth(help, size) > w-29 {
		size--
	}
	uiText(help, x+15, y+66, size, ink)
	if n := len(l.controls); n > 1 {
		left := x + 15
		for _, action := range []struct{ key, label string }{
			{"turn left", "Izquierda"}, {"turn right", "Derecha"}, {"turn up", "Arriba"}, {"turn down", "Abajo"},
			{"zoom in", "Acercar"}, {"zoom out", "Alejar"}, {"move left", "Izquierda"}, {"move right", "Derecha"},
			{"move forward", "Avanzar"}, {"move backward", "Retroceder"},
		} {
			if want := l.controls[action.key]; want > 0 {
				tint := hudMetal
				if l.progress[action.key]+.0001 >= want {
					tint = healMint
				}
				uiText(action.label, left, y+91, 13, tint)
				width := (w - 29) / int32(n)
				hudMeter(left, y+108, width-8, 3, int(100*l.progress[action.key]/want), 100, hudWell, tint)
				left += width
			}
		}
	}
	hudMeter(x+15, y+h-12, w-30, 4, len(l.completed), l.total, hudWell, gold)
	if p, ok := m.tutorialGoal(s); ok {
		d := rl.Vector3Subtract(p, s.pos)
		dist := rl.Vector3Length(d)
		dir := rl.Vector3RotateByAxisAngle(d, up, -float32(s.yaw))
		angle := float32(math.Atan2(float64(dir.X), float64(-dir.Z)))
		v := rl.NewVector2(float32(math.Sin(float64(angle))), -float32(math.Cos(float64(angle))))
		center := rl.NewVector2(float32(width)/2, float32(height)*.49)
		marker := rl.Vector2Add(center, rl.Vector2Scale(v, min(130, float32(height)*.19)))
		if dist > 2.5 {
			tip := rl.Vector2Add(marker, rl.Vector2Scale(v, 9))
			for _, sign := range []float32{-1, 1} {
				side := rl.Vector2Add(rl.Vector2Subtract(marker, rl.Vector2Scale(v, 3)), rl.NewVector2(sign*v.Y*7, -sign*v.X*7))
				rl.DrawLineEx(side, tip, 5, rl.Fade(slate, .8))
				rl.DrawLineEx(side, tip, 2.5, gold)
			}
			label := fmt.Sprintf("%.0f m", dist)
			hudInscription(label, int32(marker.X)-textWidth(label, 13)/2, int32(marker.Y)+12, 13, ink)
		}
	}
	if m.elapsed < l.resetUntil {
		hudChip("Has vuelto al último punto seguro", x+3, y+h+7, 14, gold)
	} else if l.lastPass > 0 && m.elapsed-l.lastPass < 1.2 {
		hudChip("Objetivo cumplido", x+3, y+h+7, 14, healMint)
	}
}

func (m *waveRun) tutorialResult(s *scene, p displaySettings, notice string) int {
	rl.BeginDrawing()
	defer rl.EndDrawing()
	const w, h = 588, 262
	mouse, ok := s.beginResult(p, w, h)
	if !ok {
		return reportWait
	}
	defer rl.EndMode2D()
	fieldPlate(0, 0, w, h)
	uiText(m.tutorialName(s), 27, 22, 17, hudMetal)
	timer := reportTime(m.elapsed)
	uiText(timer, w-27-textWidth(timer, 16), 23, 16, hudMetal)
	rl.DrawRectangle(27, 53, w-54, 1, rl.Fade(hudMetal, .4))
	title := "Tutorial superado"
	if !m.tutorial.won {
		title = "Tiempo agotado"
		if s.level.duel.playerHP == 0 {
			title = "Fuera de combate"
		}
	}
	uiText(title, 26, 68, 32, gold)
	info := fmt.Sprintf("Objetivos  %d / %d     ·     Bajas  %d", len(m.tutorial.completed), m.tutorial.total, m.kills)
	uiText(info, 28, 117, 17, ink)
	next := m.tutorial.won && m.data.Tutorial != "stage"
	note := "Vuelve a Modos para elegir otro entrenamiento."
	if next {
		note = "Aplica lo aprendido en tu primera misión en el templo."
	}
	if notice != "" {
		note = notice
	}
	uiText(note, 28, 153, 15, hudMetal)
	if !rl.IsWindowFocused() {
		return reportWait
	}
	if campaignControl(mouse, 26, 197, 145, 39, "Modos   N / B", false) || menuPress(rl.KeyN, rl.GamepadButtonRightFaceRight) {
		return reportModes
	}
	if campaignControl(mouse, 180, 197, 151, 39, "Repetir   R / X", false) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceLeft) {
		return reportRematch
	}
	label, action := "Volver   Intro / A", reportModes
	if next {
		label, action = "Primera misión   Intro / A", reportTemple
	} else if !m.tutorial.won {
		label, action = "Reintentar   Intro / A", reportRematch
	}
	if campaignControl(mouse, 340, 197, 221, 39, label, true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		return action
	}
	if menuPress(rl.KeyEscape, rl.GamepadButtonMiddleRight) {
		return reportPause
	}
	return reportWait
}

// Place the ring on the actual floor rather than at the height of the
// authored marker. A vertical, pulsing diamond stays visible from afar.
func (m *waveRun) drawTutorialBeacon(s *scene) {
	key, e := m.currentExercise()
	p, hint := m.trainingWaypoint(s, key)
	radius := float32(.83)
	tint := gold
	if hint == "" {
		if e.Action == "locate" {
			p, radius = worldPoint(e.Position), e.Radius
		} else if e.Action == "entered" && m.data.Tutorial != "stage" {
			if warp, ok := s.routePortal(); ok {
				p = worldPoint(warp.Origin)
				tint = healMint
			} else {
				return
			}
		} else {
			return
		}
	}
	if m.belowTrainingBridge(s) || m.data.Tutorial == "stage" && s.pos.Y < -8 {
		tint = healMint
	}
	floor := s.level.hitWithin(rl.Vector3Add(p, up), down, 4)
	if floor.Hit {
		p = floor.Point
	}
	p.Y += .07
	if rl.Vector3DistanceSqr(s.pos, p) > 72*72 {
		return
	}
	phase := float64(m.elapsed)
	for i := range 24 {
		theta := phase*.4 + float64(i)*math.Pi/12
		point := func(a float64) rl.Vector3 {
			return rl.Vector3Add(p, rl.NewVector3(radius*float32(math.Cos(a)), 0, radius*float32(math.Sin(a))))
		}
		width := float32(.026)
		if i%6 == 0 {
			width *= 2
		}
		rl.DrawCylinderEx(point(theta), point(theta+.20), width, width, 4, tint)
	}
	p.Y += 1.20 + .16*float32(math.Sin(phase*3))
	rl.DrawCylinderEx(p, rl.Vector3Add(p, rl.Vector3{Y: .19}), .17, 0, 4, rl.Fade(tint, .91))
	rl.DrawCylinderEx(p, rl.Vector3Add(p, rl.Vector3{Y: -.34}), .17, 0, 4, tint)
}

package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// This is a summary of the measured take. Seeking does not append duplicate
// events and a different command or target gets a fresh report.
type moveReport struct {
	origin              rl.Vector3
	records             []victimRecord
	open, marker, stick bool
	target, event       int
}

// The formation is placed before the attacker steps back for a ranged
// demonstration. Label the rows from the actual starting position. The
// descending fan starts in the middle even though it is a ranged move.
func (v *moveReport) formationOffset() float32 {
	if len(v.records) != 6 {
		return 0
	}
	middle := rl.Vector3Lerp(v.records[3].start, v.records[4].start, .5)
	return floorDistance(v.origin, middle)
}

func (v *moveReport) positionName(i int) string {
	if len(v.records) == 1 {
		return "Frente"
	}
	names := [6]string{"Frente izq.", "Frente", "Frente der.", "Izquierda", "Derecha", "Espalda"}
	if v.formationOffset() > .01 {
		names = [6]string{"Fondo izq.", "Fondo", "Fondo der.", "Centro izq.", "Centro der.", "Más cerca"}
	}
	return fmt.Sprintf("%d    %s", i+1, names[i])
}

func reportMeters(m float32) string {
	return strings.Replace(fmt.Sprintf("%.2f m", m), ".", ",", 1)
}

func (v *moveReport) selectTarget(at, position int) {
	v.target = at
	v.event = 0
	for i, e := range v.records[at].events {
		if e.frame >= position {
			break
		}
		v.event = i
	}
}

func (v *moveReport) present(position int) {
	at := v.target
	if !v.marker && len(v.records) > 1 {
		at = 1 // first row, directly ahead
		for i, r := range v.records {
			if len(v.records[at].events) == 0 && len(r.events) > 0 {
				at = i
			}
		}
	}
	v.selectTarget(at, position)
	v.open = true
}

func (v *moveReport) eventPosition() (int, bool) {
	if v.target < 0 || v.target >= len(v.records) {
		return 0, false
	}
	events := v.records[v.target].events
	if v.event < 0 || v.event >= len(events) {
		return 0, false
	}
	return events[v.event].frame + 1, true
}

func (v *moveReport) stickPressed() bool {
	pad := gamepadMotion()
	down := !pad.dpad && pad.walk.Z > .68
	pressed := down && !v.stick
	v.stick = down || v.stick && !pad.dpad && pad.walk.Z > .28
	return pressed
}

func (l *moveLab) reportPanel(mouse rl.Vector2, w, h int32) labControls {
	out := labControls{frame: -1}
	v := &l.report
	x, y := w/2-478, h/2-252
	rl.DrawRectangle(0, 0, w, h, rl.Fade(iron, .64))
	fieldPlate(x, y, 956, 504)
	title, _ := l.run.lesson(l.world.actor.class, prompts.row)
	uiText("INFORME   /   "+strings.ToUpper(l.world.actor.class.label), x+22, y+16, 16, gold)
	moveText(title, x+22, y+44, 23, 515, ink)
	name := l.targets[l.target].foe.name
	if l.group {
		name += "   × 6"
	}
	moveText(name, x+567, y+17, 18, 355, gold)
	uiText(fmt.Sprintf("Secuencia completa    ·    %d cuadros a 60 Hz", l.duration), x+567, y+46, 15, hudMetal)
	rl.DrawLine(x+22, y+83, x+934, y+83, bronze)
	rl.DrawLine(x+494, y+100, x+494, y+400, rl.Fade(bronze, .52))
	wheel := rl.GetMouseWheelMove()
	if wheel > 0 || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		v.selectTarget(cycleIndex(v.target, -1, len(v.records)), l.run.frame)
	}
	if wheel < 0 || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		v.selectTarget(cycleIndex(v.target, 1, len(v.records)), l.run.frame)
	}
	columns := [...]int32{204, 274, 354, 435}
	uiText("PUESTO", x+33, y+102, 13, hudMetal)
	for i, label := range [...]string{"DAÑO", "CAÍDAS", "INICIO", "DESPL."} {
		uiText(label, x+columns[i]-textWidth(label, 13)/2, y+102, 13, hudMetal)
	}
	for i, r := range v.records {
		top := y + 128 + int32(i)*41
		tint, click := supplyRow(mouse, x+21, top, 457, 39, i == v.target)
		if click {
			v.selectTarget(i, l.run.frame)
		}
		moveText(v.positionName(i), x+33, top+9, 16, 138, tint)
		values := [...]string{fmt.Sprint(r.total), fmt.Sprint(r.downCount), reportMeters(floorDistance(v.origin, r.start)), reportMeters(r.distance)}
		for j, num := range values {
			uiText(num, x+columns[j]-textWidth(num, 16)/2, top+9, 16, tint)
		}
	}
	r := &v.records[v.target]
	if !l.group {
		uiText("El daño suma la vida perdida en cada contacto.", x+33, y+210, 16, hudMetal)
		uiText("El blanco recupera la vida tras cada cuadro.", x+33, y+241, 16, hudMetal)
		uiText("Inicio mide la distancia al héroe antes del ataque.", x+33, y+272, 16, hudMetal)
		uiText("Despl. indica cuánto se movió el blanco.", x+33, y+303, 16, hudMetal)
	}
	for i, label := range []string{"CUADRO", "TIEMPO", "EFECTO", "DAÑO"} {
		uiText(label, x+[]int32{526, 617, 707, 870}[i], y+102, 13, hudMetal)
	}
	if len(r.events) > 0 {
		if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
			v.event = cycleIndex(v.event, -1, len(r.events))
		}
		if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
			v.event = cycleIndex(v.event, 1, len(r.events))
		}
		const page = 6
		first := max(0, min(len(r.events)-page, v.event-3))
		for i, e := range r.events[first:min(len(r.events), first+page)] {
			top := y + 128 + int32(i)*41
			tint, click := supplyRow(mouse, x+514, top, 420, 39, first+i == v.event)
			if click {
				v.event, out.action = first+i, "evento"
			}
			uiText(fmt.Sprintf("%03d", e.frame+1), x+538, top+9, 16, tint)
			uiText(fmt.Sprintf("%.2f s", float32(e.frame+1)*demoStep), x+612, top+9, 16, tint)
			effect := e.label()
			if e.effect == "libre" {
				tint = healGreen
			}
			uiText(effect, x+707, top+9, 16, tint)
			if e.damage > 0 {
				uiText(fmt.Sprint(e.damage), x+875, top+9, 16, tint)
			}
		}
		uiText(fmt.Sprintf("Suceso   %d / %d", v.event+1, len(r.events)), x+526, y+383, 15, hudMetal)
		if campaignControl(mouse, x+693, y+444, 240, 40, "Ver cuadro    Intro / A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			out.action = "evento"
		}
	} else {
		text := "Este blanco quedó fuera del ataque."
		switch {
		case l.run.cmd == "carga" && l.run.form == "principal" && l.world.actor.class.id == "mage":
			text = "La Bendición cura al recogerla."
		case l.run.cmd == "I+D" && l.world.actor.class.id == "mage":
			text = "La Plegaria cura a los aliados."
		case l.run.cmd == "avance+D" && l.world.actor.class.id == "ninja":
			text = "Prevención protege a la ninja."
		}
		uiText("Sin daño ni inmovilización", x+526, y+175, 18, gold)
		uiText(text, x+526, y+213, 16, hudMetal)
	}
	if l.group {
		note := "Empiezas en el centro del grupo."
		if offset := v.formationOffset(); offset > .01 {
			note = fmt.Sprintf("Empiezas a %.0f m del centro, frente al grupo.", offset)
		}
		moveText(note, x+30, y+379, 15, 450, gold)
		moveText("Separación inicial y desplazamiento final de cada blanco.", x+30, y+400, 14, 450, hudMetal)
	} else {
		uiText("Ambas distancias se miden en horizontal.", x+30, y+383, 15, hudMetal)
	}
	rl.DrawLine(x+22, y+424, x+934, y+424, bronze)
	uiText("↑ ↓   Puesto      ·      ← →   Suceso", x+281, y+454, 16, ink)
	if campaignControl(mouse, x+22, y+444, 174, 40, "Volver    Esc / B", false) || rl.IsKeyPressed(rl.KeyI) || v.stickPressed() {
		out.action = "cerrar"
	}
	return out
}

func (e victimEvent) label() string {
	if e.projectiles > 1 {
		label := "Golpe"
		if e.effect == "suelo" {
			label = "Suelo"
		}
		return fmt.Sprintf("%s ×%d", label, e.projectiles)
	}
	switch e.effect {
	case "suelo":
		return "En el suelo"
	case "libre":
		return "Libre"
	case "retenido":
		return "Retención"
	case "agarre":
		return "Agarre"
	case "aturdido":
		return "Aturdimiento"
	}
	return "Golpe"
}

func (l *moveLab) markVictim(camera rl.Camera3D, scale float32, w, h int32) bool {
	v := &l.report
	if !v.marker || !l.paused {
		return false
	}
	at, ok := v.eventPosition()
	if !ok || at != l.run.frame {
		return false
	}
	e := v.records[v.target].events[v.event]
	point := l.run.victims[v.target].bodyAim()
	center, visible := l.world.hudProjection(point, camera, scale, w, h)
	if !visible {
		return false
	}
	label := e.label()
	if l.group {
		label = fmt.Sprintf("%d   ·   %s", v.target+1, label)
	}
	if e.damage > 0 {
		label += fmt.Sprintf("   −%d", e.damage)
	}
	color := gold
	if e.effect == "libre" {
		color = healGreen
	}
	wid := textWidth(label, 16) + 25
	tx := max(20, min(w-wid-20, int32(center.X)-wid/2))
	ty := max(128, min(h-218, int32(center.Y)-105))
	rl.DrawLine(tx+wid/2, ty+30, int32(center.X), int32(center.Y), color)
	rl.DrawCircleLines(int32(center.X), int32(center.Y), 5, color)
	fieldPlate(tx, ty, wid, 31)
	uiText(label, tx+12, ty+5, 16, color)
	return true
}

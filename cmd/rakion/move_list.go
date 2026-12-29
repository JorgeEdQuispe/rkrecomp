package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// In input order. Knockdown descriptions below use the combat rules so a
// change to a finisher is also reflected on the character's move sheet.
var basicMoveNames = map[string][]string{
	"mage":       {"Golpe horizontal de bastón", "Segundo golpe horizontal"},
	"swordman":   {"Corte horizontal", "Segundo corte horizontal", "Tercer corte con avance"},
	"ninja":      {"Corte horizontal", "Segundo corte horizontal", "Corte vertical", "Corte con salto hacia atrás"},
	"battlebow":  {"Corte horizontal de puñal", "Segundo corte horizontal"},
	"blacksmith": {"Giro horizontal de martillo", "Segundo giro horizontal"},
}

func padPressed(button int32) bool {
	for id := int32(0); id < 4; id++ {
		if rl.IsGamepadAvailable(id) && rl.IsGamepadButtonPressed(id, button) {
			return true
		}
	}
	return false
}

func pauseButton(mouse rl.Vector2, rect rl.Rectangle, label string, size int32, selected bool) bool {
	hover := rl.CheckCollisionPointRec(mouse, rect)
	tint := ink
	if hover || selected {
		tint = gold
	}
	rl.DrawRectangleRounded(rect, .35, 12, rl.Fade(iron, .8))
	rl.DrawRectangleRoundedLines(rect, .35, 12, tint)
	for size > 12 && textWidth(label, size) > int32(rect.Width)-18 {
		size--
	}
	uiText(label, int32(rect.X)+10, int32(rect.Y)+(int32(rect.Height)-size)/2-1, size, tint)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func moveText(text string, x, y, size, width int32, tint rl.Color) {
	for size > 12 && textWidth(text, size) > width {
		size--
	}
	uiText(text, x, y, size, tint)
}

func (s *scene) drawMoveList(index, page *int, x, y int32, mouse rl.Vector2) {
	pages := [...]string{"Arma principal", "Técnicas", "Arma secundaria", "Forma Caos"}
	wheel := rl.GetMouseWheelMove()
	if wheel > 0 || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		*page = (*page + len(pages) - 1) % len(pages)
	}
	if wheel < 0 || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		*page = (*page + 1) % len(pages)
	}
	if rl.IsKeyPressed(rl.KeyLeft) || padPressed(rl.GamepadButtonLeftFaceLeft) {
		*index = (*index + len(classes) - 1) % len(classes)
	}
	if rl.IsKeyPressed(rl.KeyRight) || padPressed(rl.GamepadButtonLeftFaceRight) {
		*index = (*index + 1) % len(classes)
	}
	title, guest := "PAUSA    /    MOVIMIENTOS", false
	if split := s.splitRound(); split != nil {
		key := [4]string{"Tab", "LB", "L1", "L1"}[prompts.row]
		label := "Invitados"
		if split.guestHelp {
			label = "J1"
		}
		other := rl.NewRectangle(float32(x+476), float32(y+429), 158, 36)
		if pauseButton(mouse, other, key+"   ·   "+label, 16, false) || menuPress(rl.KeyTab, rl.GamepadButtonLeftTrigger1) {
			split.guestHelp = !split.guestHelp
			*index = s.moveListClass()
		}
		guest = split.guestHelp
		title = "J1    /    MOVIMIENTOS"
		if guest {
			title = "INVITADOS    /    MOVIMIENTOS"
		}
	}
	b := combatBindings(prompts.row, guest)
	uiText(title, x, y, 14, gold)
	hint := b.hint()
	uiText(hint, x+634-textWidth(hint, 13), y+1, 13, hudMetal)
	for i, label := range pages {
		rect := rl.NewRectangle(float32(x)+float32(i)*160, float32(y+28), 154, 34)
		if pauseButton(mouse, rect, label, 16, *page == i) {
			*page = i
		}
	}
	for i, c := range classes {
		rect := rl.NewRectangle(float32(x)+float32(i)*128, float32(y+72), 122, 34)
		if pauseButton(mouse, rect, c.label, 17, i == *index) {
			*index = i
		}
	}
	c := &classes[*index]
	fieldPlate(x-6, y+114, 648, 305)
	if *page == 0 {
		b.drawPrimaryMoves(c, x, y)
	} else {
		b.drawOtherMoves(c, *page, x, y, s.controls)
	}
	back := pauseButton(mouse, rl.NewRectangle(float32(x), float32(y+429), 140, 36), "Volver   ·   Esc", 17, false)
	uiText(fmt.Sprintf("%d / %d      ← →  Clase       ↑ ↓  Sección", *index+1, len(classes)), x+165, y+437, 16, hudMetal)
	if back || rl.IsKeyPressed(rl.KeyM) || padPressed(rl.GamepadButtonRightFaceRight) {
		*index = -1
	}
}

func (b moveBindings) drawPrimaryMoves(c *playerClass, x, y int32) {
	uiText(c.label+"   /   "+c.gear[0].label+"   ·   Forma normal", x+8, y+121, 20, ink)
	uiText(b.attacks("Pulsa R1 una vez por golpe. Al saltar se interrumpe el combo."), x+8, y+150, 14, hudMetal)
	row := func(top int32, command, move string, down bool) {
		moveText(b.attacks(command), x+8, top, 14, 175, gold)
		w := int32(432)
		if down {
			w -= 90
			uiText("Derriba", x+557, top, 14, hudAmber)
		}
		moveText(move, x+190, top, 14, w, ink)
	}
	names := basicMoveNames[c.id]
	spacing := int32(20)
	if c.id == "ninja" {
		spacing = 19
	}
	for i, name := range names {
		top := y + 171 + spacing*int32(i)
		last := i == len(names)-1
		row(top, strings.Repeat("R1, ", i)+"R1", name, last && c.basicKnockdown(c.lastBasicSwing()))
	}
	next := y + 171 + spacing*int32(len(names))
	row(next, b.jump+" + R1", "Ataque aéreo", c.basicKnockdown(jumpStrike))
	if c.id == "swordman" || c.id == "blacksmith" {
		next += 20
		row(next, "R1, R2 breve", "Remate vertical", c.basicKnockdown(comboTwoRight))
	}
	switch c.id {
	case "swordman":
		row(next+20, "R1, R1, R2 breve", "Remate que aturde e ignora la guardia", false)
	case "ninja":
		row(next+spacing, "R1, R1, R2 breve", "Lanza la hoja y la atrapa de frente", false)
		row(next+2*spacing, "R1, R1, R1, R2", "Explosión en el suelo que ignora la guardia", true)
	}

	charge := "El tercero de los tres cortes derriba al conectar."
	switch c.id {
	case "blacksmith":
		charge = "Una onda desde el martillo al tocar el suelo."
	case "mage":
		charge = "Bendición curativa, cuatro usos por ronda."
	}
	rl.DrawRectangle(x+8, y+306, 620, 1, rl.Fade(hudMetal, .32))
	uiText("Golpe cargado", x+8, y+315, 16, gold)
	moveText(charge, x+163, y+315, 16, 461, ink)
	uiText(b.attacks("Mantén R2 y suelta al ver «Golpe listo». Soltar antes cancela la carga."), x+8, y+342, 14, ink)
	uiText("Puedes caminar mientras cargas. El sonido del arma avisa del inicio.", x+8, y+365, 14, hudMetal)
	aim := "Apunta con el ratón."
	if b.device != 0 {
		aim = "Apunta con el stick derecho."
	} else if b.guest {
		aim = "Gira con U/O e inclina con 8/9."
	}
	if c.id == "mage" {
		aim += " Un aliado herido puede recoger la luz."
	} else if c.id != "blacksmith" {
		aim += " Puedes corregir el corte hasta 8° por lado."
	}
	moveText(aim, x+8, y+388, 14, 616, hudMetal)
}

func (b moveBindings) drawOtherMoves(c *playerClass, page int, x, y int32, profile controls) {
	top := y + 162
	spacing := int32(33)
	size := int32(16)
	if page == 1 {
		spacing = 20
		top = y + 151
		size = 14
	}
	i := 0
	row := func(command, move string) {
		if i%2 != 0 {
			rl.DrawRectangle(x, top-1, 635, spacing, rl.Fade(ink, .034))
		}
		moveText(b.attacks(command), x+8, top, size, 179, gold)
		moveText(b.attacks(move), x+198, top, size, 430, ink)
		top += spacing
		i++
	}
	title := "Movilidad y técnicas"
	switch page {
	case 1:
		if b.device != 0 {
			row(b.walk, "Moverte. La cruceta sirve para caminar.")
			row(b.run+" en marcha", "Alternar la carrera.")
		} else if profile == classic {
			row(b.walk, "Moverte y correr en modo clásico.")
		} else {
			row(b.walk, "Moverte en modo moderno.")
			row(b.run+" + "+b.walk, "Correr.")
		}
		row(b.jump, "Saltar.")
		row(b.roll+" + dirección", "Rodar hacia delante. Con "+b.back+", retroceder.")
		row("En el suelo", "Levantarte o mantener una dirección para rodar.")
		if c.id == "swordman" {
			row("Levante ofensivo", "Con espada usa R2. Con daga, R1.")
		} else {
			row("R1 en el suelo", "Atacar al levantarte con cualquiera de las dos armas.")
		}
		guard := "Guardia frontal."
		if b.device == 0 && !b.guest && profile == classic {
			guard += " También sirve Mayús."
		}
		row("Mantener "+b.guard, guard)
		row(b.guard+" + R1", guardMoves[c.id]+" (arma principal)")
		if c.id == "blacksmith" {
			row("Guardia + dirección", "Caminar manteniendo la guardia.")
		}
		if b.grip != "" {
			row(b.grip+" con arma principal", "Agarrar de frente o por la espalda a menos de 1,5 m.")
		}
		if b.device != 0 || profile == classic {
			row("R1 + R2", "Agarre a menos de 1,5 m. Sin blanco válido, especial.")
		}
		advance := b.forward + " × 2 + "
		switch c.id {
		case "mage":
			row(advance+"R1", "Proyección de una fila de púas con el bastón.")
		case "battlebow":
			row(advance+"R1", "Estocada con puñal.")
		case "ninja":
			row(advance+"R1 / R2", "Patada aérea / Prevención.")
		case "swordman":
			row(advance+"R1 / R2", "Estocada que derriba / corte que aturde.")
		case "blacksmith":
			row(advance+"R1 / R2", "Tres contactos con el martillo / un golpe.")
		}
	case 2:
		title = c.gear[1].label + "   ·   Forma normal"
		row(b.swap, "Alternar entre el arma principal y la secundaria.")
		switch c.id {
		case "mage":
			row("Mantener y soltar R1", "Lanzar una bomba mágica que rebota.")
			row("Mantener y soltar R2", "Lanzar la bola de fuego.")
		case "ninja":
			row("Pulsar R1", "Tres shurikens en abanico. Hasta cinco lanzamientos.")
			row("Mantener y soltar R2", "Salto atrás y nueve shurikens hacia el suelo.")
			row("En carrera / salto + R1", "Lanzar en movimiento o desde el aire.")
		case "swordman", "battlebow", "blacksmith":
			shot := "Lanzar la daga."
			if c.id == "battlebow" {
				shot = "Disparar la flecha."
			} else if c.id == "blacksmith" {
				shot = "Lanzar el hacha."
			}
			row("Mantener R1", "Apuntar con la cámara mientras te mueves.")
			row("Soltar R1", shot)
		}
		if c.id != "mage" {
			row("Toque de R2", "Golpe cuerpo a cuerpo con el arma secundaria.")
		}
		if c.id != "ninja" {
			row(b.jump+" + R1", "Golpe aéreo.")
		}
	case 3:
		title = "Forma Caos"
		row(b.chaos, "Transformarte con el medidor de Caos lleno.")
		row("Mantener R2", "Soltar tras 0,7 s al ver «Golpe listo».")
		if c.id == "ninja" || c.id == "swordman" || c.id == "blacksmith" {
			row(b.jump+" + R1", "Golpe aéreo en forma Caos.")
		}
		switch c.id {
		case "mage":
			row("R1", "Tres líneas de hielo que dañan la vida.")
			row("Cargar R2", "Suelta con la mira roja para guiar dos bolas.")
			prayer := "R1 + R2"
			if b.grip != "" {
				prayer += " o " + b.grip
			}
			row(prayer, "Cura un 30 % a los aliados a 10 m durante 3 s.")
		case "battlebow":
			row("Mantener R1", "Dispara dos flechas por segundo.")
			row("Cargar R2", "Disparar cinco flechas en abanico.")
			row("R1 + R2", "Giro que aturde a los rivales cercanos.")
		case "swordman":
			row("R1, R1, R1", "Tres golpes de espada. El último derriba.")
			row("Cargar R2", "Avance con cortes consecutivos.")
			row("R1 + R2", "Tres estocadas. La última derriba.")
		case "ninja":
			row("R1, R1, R1", "Tres cortes con avance. El tercero derriba en área.")
			row("Cargar R2", "Dos salvas de nueve shurikens.")
			row("R1 + R2", "Fénix avanza girando y golpea varias veces.")
		case "blacksmith":
			row("R1, R1, R1", "El tercer golpe derriba a los rivales en el suelo.")
			row("Cargar R2", "Avanzar, derribar y empujar con el martillo.")
			row("R1 + R2", "Girar con el martillo mientras avanzas.")
		}
	}
	uiText(c.label+"   /   "+title, x+8, y+121, 20, ink)
}

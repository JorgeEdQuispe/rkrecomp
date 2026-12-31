package main

import (
	"fmt"
	"strings"
)

// The audit stores the original animation and input identifiers. Describe
// them to the player in the same vocabulary as the pause menu.
var guardMoves = map[string]string{
	"swordman": "Corte del cielo", "ninja": "Poder de explosión", "battlebow": "Giro aéreo de puñal",
	"blacksmith": "Giro de martillo", "mage": "Tornado que expulsa sin daño",
}

var chaosTechniques = map[string][3]string{
	"swordman":   {"Tres golpes de espada", "Cortes con avance", "Tres estocadas"},
	"ninja":      {"Tres cortes en área", "Doble salva de shurikens", "Giro del Fénix"},
	"battlebow":  {"Disparo rápido", "Abanico de cinco flechas", "Giro aturdidor"},
	"blacksmith": {"Combo de martillo", "Empuje de martillo", "Doble giro de martillo"},
	"mage":       {"Abanico de púas", "Fuego convergente", "Plegaria para aliados"},
}

// Bow draws, thrown weapons and spells share poses. Use the class and
// form at the time of the pose, including when reviewing an older frame.
func combatActionLabel(state movementState, hero *playerClass, chaos bool) string {
	if hero == nil {
		return motionLabel(state)
	}
	id := hero.id
	if chaos {
		moves := chaosTechniques[id]
		switch state {
		case drawingStrike, drawingFireBall:
			return "Cargar técnica"
		case attacking, meleeStrike, comboTwo, comboThree:
			return moves[0]
		case chargedStrike, castingFireBall:
			return moves[1]
		case guardSpecial, chaosPrayer, phoenix:
			return moves[2]
		}
		return motionLabel(state)
	}
	switch state {
	case drawingBow:
		switch id {
		case "mage":
			return "Cargar bomba"
		case "swordman", "blacksmith":
			return "Apuntar " + hero.gear[1].label
		}
	case drawingFireBall:
		if id == "ninja" {
			return "Cargar lluvia"
		}
	case attacking, runningThrow:
		switch id {
		case "mage":
			return "Lanzar bomba"
		case "ninja":
			return "Abanico de shurikens"
		case "battlebow":
			return "Disparar flecha"
		case "swordman", "blacksmith":
			return "Lanzar " + hero.gear[1].label
		}
	case airThrow:
		return "Shurikens en el aire"
	case fallingStars:
		return "Lluvia de shurikens"
	case drawingStrike:
		if id == "mage" {
			return "Cargar curación"
		}
	case chargedStrike:
		if id == "mage" {
			return "Bendición curativa"
		}
	case projection:
		return "Púas de hielo"
	case guardSpecial:
		if id == "mage" {
			return "Tornado"
		}
		return guardMoves[id]
	}
	return motionLabel(state)
}

func (r *moveRun) lesson(c *playerClass, device int) (title, keys string) {
	a, b, grip, guard, jump, forward := "Clic izq.", "Clic der.", "X", "E", "Espacio", "W"
	if device != 0 {
		a, b, guard, forward = "R1", "R2", "L1", "Adelante"
		jump = "Salto"
		if device == 1 {
			a, b, guard, jump = "RB", "RT", "LB", "A"
		}
		grip = a + " + " + b
	}
	if r.hold > 0 {
		button := b
		if r.cmd == "I" {
			button = a
		}
		keys = fmt.Sprintf("Mantén %s %.2f s y suelta", button, float32(r.hold)*demoStep)
	}
	id := c.id
	switch r.cmd {
	case "salto+I":
		title = "Ataque aéreo"
		if r.form == "secundaria" && id == "ninja" {
			title = "Shurikens en el aire"
		}
		if r.form == "secundaria" && id == "mage" {
			title = "Maza en salto · Rival a tu derecha"
		}
		return title, fmt.Sprintf("%s  →  %.2f s  →  %s", jump, float32(r.jumpAt)*demoStep, a)
	case "levante":
		if id == "swordman" && r.form == "principal" {
			a = b
		}
		return "Levante ofensivo", "En el suelo  →  " + a
	case "llave-frontal":
		return "Agarre frontal", grip + " al acercarte de frente"
	case "llave-posterior":
		return "Agarre por la espalda", grip + " detrás del rival"
	case "guardia+I":
		return guardMoves[id], guard + " + " + a
	case "avance+I":
		name := map[string]string{"swordman": "Estocada con derribo", "blacksmith": "Triple impacto", "ninja": "Patada aérea", "mage": "Proyección de púas", "battlebow": "Estocada con puñal"}
		return name[id], forward + " × 2  +  " + a
	case "avance+D":
		name := map[string]string{"swordman": "Corte aturdidor", "blacksmith": "Golpe de martillo", "ninja": "Prevención"}
		return name[id], forward + " × 2  +  " + b
	case "combo":
		keys = strings.Repeat(a+"  →  ", r.links-1) + a
		if r.form == "caos" {
			return chaosTechniques[id][0], keys
		}
		return fmt.Sprintf("Combo de %d golpes", r.links), keys
	case "Swing_2_R", "Swing_3_R", "Swing_4_R":
		title = "Remate vertical"
		if r.cmd == "Swing_3_R" {
			title = "Remate aturdidor"
			if id == "ninja" {
				title = "Lanzamiento de hoja"
			}
		} else if r.cmd == "Swing_4_R" {
			title = "Explosión en el suelo"
		}
		return title, strings.Repeat(a+"  →  ", r.links-1) + b
	case "I+D":
		return chaosTechniques[id][2], a + " + " + b
	case "carga":
		if r.form == "secundaria" {
			return "Lluvia de shurikens", keys
		}
		title = "Golpe cargado"
		if id == "mage" {
			title = "Bendición curativa"
		}
		return title, keys
	case "I":
		if id == "ninja" {
			return "Abanico de shurikens", a
		}
		name := map[string]string{"swordman": "Lanzamiento de daga", "blacksmith": "Lanzamiento de hacha", "mage": "Bomba mágica", "battlebow": "Tiro con arco"}
		return name[id], keys
	case "D":
		if r.form == "caos" {
			return chaosTechniques[id][1], keys
		}
		if id == "mage" {
			return "Bola de fuego", keys
		}
		return "Golpe con " + c.gear[1].label, "Toque de " + b
	}
	return "", ""
}

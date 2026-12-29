package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A student can freeze on the first release frame. Keep short taps visible
// long enough to read and time uninterrupted holds on the simulation clock.
func (r *stageGuide) lessonAction() string {
	if r.next == 0 {
		return "Preparado"
	}
	track := r.tracks[0][:r.next]
	f := track[len(track)-1]
	var parts []string
	var recent uint16
	for _, row := range track[max(0, len(track)-8):] {
		recent |= row.buttons
	}
	if f.walk.Z < -.1 {
		parts = append(parts, tutorialInput("W", "Avanzar"))
	} else if f.walk.Z > .1 {
		parts = append(parts, tutorialInput("S", "Retroceder"))
	}
	if f.walk.X < -.1 {
		parts = append(parts, tutorialInput("A", "Izquierda"))
	} else if f.walk.X > .1 {
		parts = append(parts, tutorialInput("D", "Derecha"))
	}
	if recent&lessonForward != 0 {
		parts = append(parts, tutorialInput("W × 2", "Adelante × 2"))
	}
	if f.buttons&lessonGuard != 0 {
		parts = append(parts, "Guardia")
	}
	if recent&lessonJump != 0 {
		parts = append(parts, "Salto")
	}
	if recent&lessonSwap != 0 {
		parts = append(parts, "Cambiar arma")
	}
	if recent&lessonSummon != 0 {
		parts = append(parts, "Invocar a Taurus")
	}
	if f.buttons&lessonZoomOut != 0 || recent&lessonZoomOut != 0 && f.buttons&lessonZoomIn == 0 {
		parts = append(parts, "Alejar cámara")
	} else if recent&lessonZoomIn != 0 {
		parts = append(parts, "Acercar cámara")
	}
	for _, input := range []struct {
		mask uint16
		name string
	}{{lessonPrimary, tutorialInput("clic izquierdo", "R1")}, {lessonSecondary, tutorialInput("clic derecho", "R2")}} {
		if recent&input.mask == 0 {
			continue
		}
		i := len(track) - 1
		for i >= 0 && track[i].buttons&input.mask == 0 {
			i--
		}
		end := i
		for i >= 0 && track[i].buttons&input.mask != 0 {
			i--
		}
		n := end - i
		switch {
		case n <= 2:
			parts = append(parts, "Pulsa "+input.name)
		case end < len(track)-1:
			parts = append(parts, "Suelta "+input.name)
		default:
			parts = append(parts, fmt.Sprintf("Mantén %s  %.2f s", input.name, float32(n)/routeHz))
		}
	}
	if len(parts) == 0 {
		if len(track) > 1 {
			prev := track[len(track)-2]
			if f.yaw != prev.yaw || f.pitch != prev.pitch {
				return "Orientar la cámara"
			}
		}
		return "En posición"
	}
	return strings.Join(parts, "   ·   ")
}

func lessonStep(mouse rl.Vector2, w int32) int {
	x := w - 285
	if campaignControl(mouse, x, 95, 132, 35, "↑   Anterior", false) || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		return -1
	}
	if campaignControl(mouse, x+137, 95, 132, 35, "↓   Siguiente", false) || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		return 1
	}
	return 0
}

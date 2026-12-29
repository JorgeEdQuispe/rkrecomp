package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (r *padTrial) draw(s *scene, w, h int32) {
	const height = 118
	width := min(w-32, int32(680))
	x, y := (w-width)/2, int32(47)
	fieldPlate(x, y, width, height)
	source, tint, group := "MANDO", gold, 0
	if r.demo {
		source, tint, group = "SIMULACIÓN", rl.NewColor(138, 211, 255, 255), 1
	} else if r.slot >= 0 {
		source = fmt.Sprintf("MANDO %d", r.slot+1)
	}
	task := min(8, r.parts()+1)
	uiText(fmt.Sprintf("%s   /   %s      ·      %d de 8", source, s.actor.class.label, task), x+16, y+11, 15, tint)
	cue := "Ocho pruebas superadas. Cambia de clase."
	switch {
	case !s.mouseLook:
		cue = "Haz clic en la sala para continuar."
	case !r.demo && r.slot < 0:
		cue = "Conecta un mando o pulsa 8 para ver la simulación."
	case r.step < len(padTasks):
		cue = padTasks[r.step].cue
	}
	uiText(fittedLabel(uiFont, cue, float32(width-169), 18), x+16, y+37, 18, ink)
	bar := (width - 190) / 8
	for i := range 8 {
		x0 := x + 16 + int32(i)*(bar+3)
		rl.DrawRectangle(x0, y+67, bar, 4, rl.Fade(hudMetal, .42))
		if i < r.parts() {
			rl.DrawRectangle(x0, y+67, bar, 4, healMint)
		} else if i == r.parts() && r.step < len(padTasks) {
			ratio := r.held / max(.001, padTasks[r.step].seconds)
			rl.DrawRectangle(x0, y+67, int32(float32(bar)*min(1, ratio)), 4, tint)
		}
	}
	input := min(1, rl.Vector2Length(r.raw.left))
	strength := min(1, rl.Vector3Length(r.input.walk))
	stats := fmt.Sprintf("Stick %.0f %%    ·    Movimiento %.0f %%    ·    %.2f m/s", 100*input, 100*strength, r.speed)
	if !r.demo && r.slot < 0 {
		stats = "La simulación no cuenta como prueba con mando."
	}
	uiText(fittedLabel(uiFont, stats, float32(width-170), 15), x+16, y+84, 15, hudMetal)
	for i, stick := range []rl.Vector2{r.raw.left, r.raw.right} {
		cx, cy := x+width-107+int32(i)*66, y+48
		rl.DrawCircle(cx, cy, 25, rl.Fade(rl.Black, .65))
		zone := activeInput.WalkZone
		label := "Izq."
		if i == 1 {
			zone = activeInput.LookZone
			label = "Der."
		}
		rl.DrawCircle(cx, cy, float32(zone)*.25, rl.Fade(hudMetal, .32))
		rl.DrawCircleLines(cx, cy, 25, bronze)
		p := rl.Vector2ClampValue(stick, 0, 1)
		rl.DrawCircleV(rl.NewVector2(float32(cx)+p.X*23, float32(cy)+p.Y*23), 4, tint)
		uiText(label, cx-textWidth(label, 13)/2, cy+34, 13, ink)
	}
	y = h - 100
	fieldPlate(x, y, width, 82)
	for i, c := range classes {
		step := width / int32(len(classes))
		value := fmt.Sprintf("%s  %d/8", c.label, r.scores[group][i])
		color := hudMetal
		if c.id == s.actor.class.id {
			color = tint
		}
		if r.scores[group][i] == 8 {
			color = healMint
		}
		uiText(value, x+int32(i)*step+(step-textWidth(value, 14))/2, y+14, 14, color)
	}
	rl.DrawRectangle(x+12, y+40, width-24, 1, rl.Fade(bronze, .48))
	action := "Simular"
	if r.demo {
		action = "Usar mando"
	}
	keys := "8 / X   " + action + "      F3 / L2   Clase      R / R3   Reiniciar      7 / Y   Salir"
	uiText(keys, (w-textWidth(keys, 15))/2, y+52, 15, ink)
}

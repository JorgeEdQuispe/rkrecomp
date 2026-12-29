package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (o *optionsMenu) drawInput(g *gallery, dir string) bool {
	p := g.settings
	t := &p.Input
	previous := *t
	slot, _ := connectedPad(t.Slot)
	if c := o.calibration; c != nil {
		if !rl.IsWindowFocused() || !rl.IsGamepadAvailable(c.slot) {
			o.calibration, o.notice = nil, "Calibración cancelada. Se conservaron los ajustes."
		} else {
			slot = c.slot
			done, msg := c.observe(rl.GetFrameTime(), slot, rl.GetGamepadName(slot), readSticks(slot), t)
			if done {
				o.calibration, o.notice = nil, msg
			}
		}
	}
	labels := [...]string{"Mando en solitario", "Zona muerta al moverte", "Zona muerta de cámara", "Velocidad de cámara", "Invertir Y del stick", "Sensibilidad del ratón", "Invertir Y del ratón"}
	hints := [...]string{
		"Elige qué mando controla al héroe cuando juegas solo.",
		"Ignora el movimiento involuntario del stick izquierdo.",
		"Evita que el stick derecho gire la vista en reposo.",
		"Velocidad de giro con el stick derecho.",
		"Invierte la dirección vertical de la cámara al usar el mando.",
		"Ajusta cuánto gira la cámara al mover el ratón.",
		"Invierte la dirección vertical de la cámara al usar el ratón.",
	}
	percent := func(i int) string { return fmt.Sprintf("%d %%", i) }
	on := func(b bool) string {
		if b {
			return "Sí"
		}
		return "No"
	}
	selected := "Automático"
	if t.Slot > 0 {
		selected = fmt.Sprintf("Mando %d", t.Slot)
		if int(slot)+1 != t.Slot {
			selected += " · Ausente"
			hints[0] = "Se usará otro mando hasta que vuelvas a conectar el elegido."
		}
	}
	values := [...]string{selected, percent(t.WalkZone), percent(t.LookZone), percent(t.StickSpeed), on(t.InvertStick), percent(t.MouseSpeed), on(t.InvertMouse)}
	step := 0
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		o.row = cycleIndex(o.row, -1, len(labels))
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		o.row = cycleIndex(o.row, 1, len(labels))
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		step = -1
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		step = 1
	}
	for i, label := range labels {
		top := float32(140 + 34*i)
		tint := ink
		if i == o.row {
			rl.DrawRectangleGradientH(0, int32(top)-2, 502, 32, rl.Fade(bronze, .24), rl.Blank)
			tint = gold
			rl.DrawPoly(rl.NewVector2(6, top+14), 4, 4, 0, bronze)
		}
		lettering(g.body, label, 19, top+4, 16, .3, tint)
		centered(g.body, values[i], 385, top+5, 15, .2, ink)
		if g.button(rl.NewRectangle(271, top, 36, 27), "<", false) {
			o.row, step = i, -1
		}
		if g.button(rl.NewRectangle(463, top, 36, 27), ">", false) {
			o.row, step = i, 1
		}
	}
	if step != 0 {
		o.calibration, o.notice = nil, ""
		t.adjust(o.row, step)
	}
	if g.button(rl.NewRectangle(0, 391, 238, 36), "Calibrar    C / X", false) || menuPress(rl.KeyC, rl.GamepadButtonRightFaceLeft) {
		if o.calibration != nil {
			o.calibration, o.notice = nil, "Calibración cancelada."
		} else if slot < 0 {
			o.notice = "Conecta un mando para medir el reposo de los sticks."
		} else {
			o.notice = ""
			o.calibration = &stickCalibration{slot: slot, name: rl.GetGamepadName(slot)}
		}
	}
	if g.button(rl.NewRectangle(250, 391, 249, 36), "Restablecer    R / Y", false) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceUp) {
		*t = standardInput
		o.calibration, o.notice = nil, "Se restauraron los ajustes de entrada originales."
	}
	if *t != previous {
		if err := p.save(dir); err != nil {
			o.notice = "No se pudo guardar. Se mantienen los valores anteriores."
			*t = previous
		} else {
			activeInput = *t
		}
	}
	hint := hints[o.row]
	if o.notice != "" {
		hint = o.notice
	}
	if o.calibration != nil {
		hint = "Suelta ambos sticks durante dos segundos. C para cancelar."
	}
	lettering(g.body, fittedLabel(g.body, hint, 510, 14), 0, 438, 14, 0, ink)
	o.drawStickMonitor(g, slot)
	back := g.button(rl.NewRectangle(0, 463, 172, 38), "Volver", true, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	if back {
		o.calibration, o.previewStick, o.notice = nil, 0, ""
	}
	return back
}

const (
	stickCenterX = 678
	stickCenterY = 246
	stickRadius  = 55
)

func stickCenter(i int) rl.Vector2 {
	return rl.NewVector2(float32(stickCenterX-72+144*i), stickCenterY)
}

// Capture only a drag that started on a stick. Keep it on that side even
// when the mouse leaves the circle, just as a real stick hits its stop.
// The preview operates on a copy and never feeds gameplay or calibration.
func (o *optionsMenu) previewSticks(raw stickPair, mouse rl.Vector2, pressed, held bool) stickPair {
	if !held || o.calibration != nil {
		o.previewStick = 0
		return raw
	}
	if pressed {
		o.previewStick = 0
	}
	for i, v := range []*rl.Vector2{&raw.left, &raw.right} {
		delta := rl.Vector2Subtract(mouse, stickCenter(i))
		if pressed && rl.Vector2LengthSqr(delta) <= 64*64 {
			o.previewStick = i + 1
		}
		if o.previewStick == i+1 {
			*v = stickInput(delta.X/stickRadius, delta.Y/stickRadius, 0)
			break
		}
	}
	return raw
}

func (o *optionsMenu) drawStickMonitor(g *gallery, slot int32) {
	const cx, cy = stickCenterX, stickCenterY
	t := g.settings.Input
	fieldPlate(522, 86, 312, 411)
	name := "Sin mando conectado"
	var raw stickPair
	if slot >= 0 {
		name = fmt.Sprintf("%d   ·   %s", slot+1, rl.GetGamepadName(slot))
		raw = readSticks(slot)
	}
	centered(g.body, "RESPUESTA DE LOS STICKS", cx, 102, 14, 1.1, gold)
	centered(g.body, fittedLabel(g.body, name, 286, 15), cx, 132, 15, 0, ink)
	raw = o.previewSticks(raw, g.mouse, rl.IsMouseButtonPressed(rl.MouseButtonLeft), rl.IsWindowFocused() && rl.IsMouseButtonDown(rl.MouseButtonLeft))
	output := t.adjusted(raw)
	for i, label := range []string{"Movimiento", "Cámara"} {
		center := stickCenter(i)
		x := int32(center.X)
		input, result, zone := raw.left, output.left, t.WalkZone
		if i == 1 {
			input, result, zone = raw.right, output.right, t.LookZone
		}
		centered(g.body, label, float32(x), 159, 14, .3, hudMetal)
		rl.DrawCircle(x, cy, stickRadius, rl.Fade(iron, .8))
		rl.DrawCircleLines(x, cy, stickRadius, bronze)
		rl.DrawLine(x-stickRadius, cy, x+stickRadius, cy, rl.Fade(hudMetal, .28))
		rl.DrawLine(x, cy-stickRadius, x, cy+stickRadius, rl.Fade(hudMetal, .28))
		deadZone := float32(zone) * stickRadius / 100
		rl.DrawCircle(x, cy, deadZone, rl.Fade(bronze, .38))
		rl.DrawCircleLines(x, cy, deadZone, bronze)
		power := rl.Vector2Length(result)
		if power > 1 {
			result = rl.Vector2Normalize(result)
		}
		if rl.Vector2Length(input) > 1 {
			input = rl.Vector2Normalize(input)
		}
		dot := rl.Vector2Add(center, rl.Vector2Scale(result, stickRadius))
		rl.DrawLineEx(center, dot, 2.4, healGreen)
		rl.DrawCircleV(dot, 5, healGreen)
		rl.DrawCircleLines(x+int32(input.X*stickRadius), cy+int32(input.Y*stickRadius), 7, ink)
		centered(g.body, fmt.Sprintf("%.0f %%", 100*rl.Vector2Length(input)), center.X-34, 311, 15, .2, ink)
		centered(g.body, "→", center.X, 311, 15, .2, bronze)
		centered(g.body, fmt.Sprintf("%.0f %%", 100*power), center.X+34, 311, 15, .2, healGreen)
	}
	rl.DrawCircleLines(554, 358, 5, ink)
	lettering(g.body, "Señal", 570, 348, 14, .3, ink)
	rl.DrawCircle(681, 358, 5, healGreen)
	lettering(g.body, "Respuesta", 695, 348, 14, .3, ink)
	rl.DrawRectangle(542, 382, 272, 1, rl.Fade(bronze, .6))
	if c := o.calibration; c != nil {
		centered(g.body, "Midiendo el reposo…", cx, 404, 16, 0, gold)
		hudMeter(547, 450, 262, 7, int(100*c.elapsed), 200, bronze, gold)
		return
	}
	line, sub := "Arrastra en un círculo", "para probar la sensibilidad."
	if o.previewStick != 0 {
		line, sub = "Prueba con el ratón", "Suelta el botón para finalizar."
	} else if slot >= 0 {
		line, sub = "Mueve ambos sticks", "para comprobar su respuesta."
	}
	centered(g.body, line, cx, 406, 16, .2, gold)
	centered(g.body, sub, cx, 435, 15, .1, ink)
}

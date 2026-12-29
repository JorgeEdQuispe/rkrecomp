package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (o *optionsMenu) drawSound(g *gallery, s *scene, dir string) bool {
	p := g.settings
	prev := p.Sound
	sliders := p.Sound.sliders()
	labels := [...]string{"Volumen general", "Efectos", "Voces de héroes", "Música local", "Separación estéreo"}
	hints := [...]string{
		"Controla el volumen de todas las fuentes.",
		"Pasos, impactos, armas, criaturas y magia.",
		"Voces de ataque, salto, daño y derrota.",
		"El tema de título se reproduce solo cuando lo activas.",
		"Al 0 % los efectos y las voces se oyen en el centro.",
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		o.row = cycleIndex(o.row, 1, len(labels))
		o.notice = ""
	}
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		o.row = cycleIndex(o.row, -1, len(labels))
		o.notice = ""
	}
	step := 0
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		step = -5
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		step = 5
	}
	for i, label := range labels {
		y := float32(139 + i*39)
		v := sliders[i]
		tint := ink
		if o.row == i {
			rl.DrawRectangleGradientH(0, int32(y)-2, 502, 34, rl.Fade(bronze, .24), rl.Blank)
			rl.DrawPoly(rl.NewVector2(6, y+14), 4, 4, 0, bronze)
			tint = gold
		}
		lettering(g.body, label, 19, y+4, 16, .2, tint)
		if g.button(rl.NewRectangle(213, y, 31, 28), "<", false) {
			o.row, step = i, -5
		}
		if g.button(rl.NewRectangle(468, y, 31, 28), ">", false) {
			o.row, step = i, 5
		}
		const x, width = 258, 130
		bar := rl.NewRectangle(x-4, y, width+8, 28)
		if rl.CheckCollisionPointRec(g.mouse, bar) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			o.row = i
			*v = min(100, max(0, 5*int((g.mouse.X-x)*20/width+.5)))
		}
		point := float32(x) + float32(*v)*width/100
		rl.DrawLineEx(rl.NewVector2(x, y+14), rl.NewVector2(x+width, y+14), 3, rl.Fade(hudMetal, .38))
		rl.DrawLineEx(rl.NewVector2(x, y+14), rl.NewVector2(point, y+14), 3, bronze)
		rl.DrawPoly(rl.NewVector2(point, y+14), 4, 5, 0, tint)
		rightText(g.body, fmt.Sprintf("%d %%", *v), 456, y+5, 15, .2, tint)
	}
	if step != 0 {
		v := sliders[o.row]
		*v = min(100, max(0, *v+step))
	}
	if g.button(rl.NewRectangle(252, 389, 247, 36), "Restablecer    R / Y", false) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceUp) {
		p.Sound = standardSound
	}
	if prev != p.Sound {
		o.notice = ""
		if err := p.save(dir); err != nil {
			p.Sound = prev
			o.notice = "No se pudo guardar. Se conservan los valores anteriores."
		} else {
			s.effects.silence()
		}
	}
	music := "Reproducir"
	if o.music != nil && o.music.playing {
		music = "Detener"
	}
	if g.button(rl.NewRectangle(252, 342, 247, 36), music+" tema    M / L3", false) || menuPress(rl.KeyM, rl.GamepadButtonLeftThumb) {
		o.notice = ""
		if err := o.music.toggle(p.Sound); err != nil {
			o.notice = err.Error()
		}
	}
	sound := "Silenciar"
	if s.effects != nil && s.effects.muted {
		sound = "Activar"
	}
	if g.button(rl.NewRectangle(0, 389, 238, 36), sound+" efectos    V / R3", false) || menuPress(rl.KeyV, rl.GamepadButtonRightThumb) {
		o.notice = s.effects.toggleMute()
	}
	if g.button(rl.NewRectangle(0, 342, 238, 36), "Probar sonido    C / X", false) || menuPress(rl.KeyC, rl.GamepadButtonRightFaceLeft) {
		o.notice = s.previewSound(o.row)
	}
	hint := hints[o.row]
	if o.notice != "" {
		hint = o.notice
	}
	lettering(g.body, hint, 0, 441, 13, .25, ink)
	return g.button(rl.NewRectangle(0, 463, 172, 38), "Volver", true, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
}

func (s *scene) previewSound(row int) string {
	b := s.effects
	if b == nil {
		return "No se encontró el archivo de efectos."
	}
	if b.muted {
		return "Activa los efectos para escuchar la prueba."
	}
	b.silence()
	cue := guardRaiseCue
	point := rl.Vector3{Z: -1}
	status := "Guardia en el centro."
	if row == 2 {
		class := &classes[0]
		if s.actor != nil && s.actor.class != nil {
			class = s.actor.class
		}
		cue = "players/" + class.id + "/jump_voice"
		status = "Salto de " + class.label + "."
	} else if row == 4 {
		b.testLeft = !b.testLeft
		point.X, status = 2, "Paso a la derecha."
		if b.testLeft {
			point.X, status = -2, "Paso a la izquierda."
		}
		cue = "action/walkl"
	}
	if b.mix().gain(cue) == 0 {
		return "Sube el volumen general y el del canal para escuchar la prueba."
	}
	b.playAt(cue, point)
	b.listen(rl.NewCamera3D(rl.Vector3{}, rl.Vector3{Z: -1}, up, 60, rl.CameraPerspective), nil, rl.Vector3{}, 0)
	if b.muted || len(b.sounds[cue]) == 0 {
		return "No se pudo reproducir el efecto."
	}
	return status
}

package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (f *reviewFrame) label() string {
	return combatActionLabel(f.rig.body.state, f.duel.hero, f.chaos > 0)
}

func motionLabel(state movementState) string {
	if state >= firstGuardStep {
		return "Paso en guardia"
	}
	labels := [firstGuardStep]string{
		standing: "En pie", striding: "Carrera", airborne: "Salto", landing: "Aterrizaje",
		attacking: "Ataque", meleeStrike: "Golpe", defeated: "Fuera de combate",
		defending: "Guardia", jumpStrike: "Ataque aéreo", drawingBow: "Tensar el arco", drawingFireBall: "Carga de fuego", castingFireBall: "Bola de fuego",
		frontGrip: "Agarre frontal", backGrip: "Agarre por detrás", missedGrip: "Intento de agarre",
		drawingStrike: "Carga", chargedStrike: "Ataque cargado", guardSpecial: "Especial en guardia",
		comboTwo: "Segundo golpe", comboThree: "Tercer golpe", comboFour: "Cuarto golpe",
		comboTwoRight: "Segundo remate", comboThreeRight: "Tercer remate", comboFourRight: "Cuarto remate",
		projection: "Proyección", thrust: "Estocada", thrustRight: "Avance especial", fallingStars: "Lluvia de estrellas", phoenix: "Fénix", airThrow: "Lanzamiento aéreo", runningThrow: "Lanzamiento en carrera",
		rollFront: "Rodar adelante", rollBack: "Rodar atrás", chaosPrayer: "Oración", changingWeapon: "Cambio de arma",
		walking: "Caminata", struckStanding: "Impacto recibido", fallFront: "Caída de frente", fallBack: "Caída de espaldas",
		riseInPlace: "Incorporación", riseForward: "Levante adelante", riseBackward: "Levante atrás", riseLeft: "Levante a la izquierda", riseRight: "Levante a la derecha", riseAttack: "Contraataque al levantarse",
	}
	if state < 0 || labels[state] == "" {
		return "Movimiento"
	}
	return labels[state]
}

func (input practiceInput) text() string {
	if input.demo {
		return "Demostración automática"
	}
	names := make([]string, 0, 5)
	add := func(ok bool, name string) {
		if ok {
			names = append(names, name)
		}
	}
	add(input.walk.Z < -.08, "Adelante")
	add(input.walk.Z > .08, "Atrás")
	add(input.walk.X < -.08, "Izquierda")
	add(input.walk.X > .08, "Derecha")
	add(input.sprint, "Correr")
	add(input.jump, "Saltar")
	add(input.roll, "Rodar")
	add(input.guard, "Guardia")
	add(input.grip, "Agarre")
	add(input.swap, "Arma")
	attack := func(k attackButton, label string) {
		switch {
		case k.pressed:
			names = append(names, label)
		case k.released:
			names = append(names, "Soltar "+strings.ToLower(label))
		case k.held:
			names = append(names, label+" mantenido")
		}
	}
	attack(input.left, "Principal")
	attack(input.right, "Secundario")
	if len(names) == 0 {
		return "Sin pulsaciones"
	}
	return strings.Join(names, "   +   ")
}

func (r *practiceReplay) scrub(fraction float64) {
	start := r.at(0).time
	t := start + min(1, max(0, fraction))*(r.at(r.n-1).time-start)
	i := sort.Search(r.n, func(j int) bool { return r.at(j).time >= t })
	if i > 0 && (i == r.n || t-r.at(i-1).time < r.at(i).time-t) {
		i--
	}
	r.goTo(i)
}

func (r *practiceReplay) controls() {
	switch {
	case menuPress(rl.KeySpace, rl.GamepadButtonRightFaceDown):
		r.toggle()
	case menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || menuPress(rl.KeyComma, rl.GamepadButtonLeftTrigger2):
		r.goTo(r.cursor - 1)
	case menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) || menuPress(rl.KeyPeriod, rl.GamepadButtonRightTrigger2):
		r.goTo(r.cursor + 1)
	case menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp):
		r.rate = min(len(reviewRates)-1, r.rate+1)
	case menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown):
		r.rate = max(0, r.rate-1)
	case menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1):
		r.nextContact(-1)
	case menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1):
		r.nextContact(1)
	case menuPress(rl.KeyC, rl.GamepadButtonRightFaceLeft):
		r.original = !r.original
	case menuPress(rl.KeyI, rl.GamepadButtonMiddleLeft):
		r.details = !r.details
	case menuPress(rl.KeyFive, rl.GamepadButtonRightThumb):
		r.boxes = !r.boxes
	case menuPress(rl.KeyH, rl.GamepadButtonRightFaceUp):
		r.clean = !r.clean
	case rl.IsKeyPressed(rl.KeyHome):
		r.goTo(0)
	case rl.IsKeyPressed(rl.KeyEnd):
		r.goTo(r.n - 1)
	}
	var mouse rl.Vector2
	if rl.IsMouseButtonDown(rl.MouseButtonRight) {
		mouse = rl.GetMouseDelta()
	}
	pad := gamepadMotion()
	turn := pad.look.X
	if rl.IsKeyDown(rl.KeyA) {
		turn--
	}
	if rl.IsKeyDown(rl.KeyD) {
		turn++
	}
	wheel := rl.GetMouseWheelMove()
	if turn != 0 || pad.look.Y != 0 || mouse != (rl.Vector2{}) || wheel != 0 {
		r.original = false
		dt := min(.05, rl.GetFrameTime())
		r.orbit -= float64(mouse.X*.011 + turn*dt*2.7)
		r.tilt = max(-.27, min(1.23, r.tilt+float64(mouse.Y*.009+pad.look.Y*dt*1.7)))
		r.zoom = max(.42, min(3, r.zoom-wheel*.1))
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonMiddle) {
		r.original = true
		r.orbit, r.tilt, r.zoom = 0, 0, 1
	}
}

func (r *practiceReplay) camera() rl.Camera3D {
	f := r.at(r.cursor)
	if r.original {
		return f.camera
	}
	center := rl.Vector3Add(f.pos, rl.Vector3{Y: .93})
	if f.count == 1 && floorDistance(f.pos, f.targets[0].pos) < 5 {
		target := rl.Vector3Add(f.targets[0].pos, rl.Vector3{Y: .88})
		center = rl.Vector3Lerp(center, target, .34)
	}
	dir := cameraDirection(r.orbit+math.Pi*.4, r.tilt+.22)
	eye := rl.Vector3Add(center, rl.Vector3Scale(dir, 5.15*r.zoom))
	eye.Y = max(.12, eye.Y)
	return rl.NewCamera3D(eye, center, up, 48, rl.CameraPerspective)
}

func (r *practiceReplay) view(src *scene, p displaySettings) bool {
	focus := rl.IsWindowFocused()
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, 1200, 660), w/1000, h/578)
	// Always finish a frame, even on exit. The next input poll belongs to
	// live practice and must not see the closing button as another press.
	back := focus && (menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || rl.IsKeyPressed(rl.KeyNine))
	if focus && scale > 0 && !back {
		r.controls()
		r.tick(rl.GetFrameTime())
	}
	rl.BeginDrawing()
	defer src.surface.present()
	rl.ClearBackground(slate)
	if scale <= 0 {
		return back
	}
	var s scene
	var level geometry
	var group waveRun
	var foes [6]stageCreature
	r.place(src, &s, &level, &group, &foes)
	cam := r.camera()
	s.lastCamera = cam
	shadow := s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), cam)
	src.surface.draw(p, rl.NewColor(104, 104, 104, 255), func() { s.drawWorld(cam, shadow, 0) })
	close := false
	if !r.clean {
		width, height := int32(w/scale), int32(h/scale)
		if r.original {
			s.drawSight(cam, scale)
		}
		rl.BeginMode2D(rl.Camera2D{Zoom: scale})
		mouse := rl.NewVector2(-1, -1)
		if focus {
			mouse = rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
		}
		close = r.panel(&s, mouse, width, height)
		rl.EndMode2D()
	}
	return close || back
}

func (r *practiceReplay) panel(s *scene, mouse rl.Vector2, width, height int32) bool {
	f := r.at(r.cursor)
	w := min(width-32, int32(1210))
	x, y := (width-w)/2, height-154
	right := x + w
	fieldPlate(x, 14, 402, 74)
	class := s.actor.class.label
	if f.chaos > 0 {
		class += "   ·   Caos"
	}
	uiText("REPETICIÓN    /    "+strings.ToUpper(class), x+16, 24, 14, gold)
	moveText(f.label(), x+16, 47, 21, 266, ink)
	rightText(uiFont, fmt.Sprintf("%.1f m/s", f.speed), float32(x+385), 50, 17, .1, hudMetal)
	fieldPlate(right-344, 14, 344, 74)
	uiText(fmt.Sprintf("CUADRO    %d / %d", r.cursor+1, r.n), right-328, 24, 14, gold)
	rightText(uiFont, fmt.Sprintf("%.3f s", f.rig.body.time), float32(right-18), 24, 14, .1, hudMetal)
	moveText(f.rig.rig.motion.play.Name(), right-328, 47, 18, 304, ink)
	detail := "Detalle   I"
	if prompts.row != 0 {
		detail = "Detalle   Select"
	}
	if campaignControl(mouse, right-520, 20, 162, 36, detail, r.details) {
		r.details = !r.details
	}
	if r.details {
		r.drawDetail(s, right)
	}
	fieldPlate(x, y, w, 140)
	uiText("ENTRADA", x+16, y+11, 13, gold)
	moveText(r.inputText(), x+105, y+8, 16, w-463, ink)
	dmg, hits := 0, 0
	for i := 0; i <= r.cursor; i++ {
		g := r.at(i)
		dmg += g.damage
		hits += g.hits
	}
	result := fmt.Sprintf("%d impactos    ·    %d de daño", hits, dmg)
	if f.damage > 0 {
		result = fmt.Sprintf("+%d   /   %s", f.damage, result)
	}
	rightText(uiFont, result, float32(right-16), float32(y+9), 16, .1, healMint)
	first, end := r.at(0).time, r.at(r.n-1).time
	elapsed, total := f.time-first, end-first
	left, span := x+17, w-207
	ty := y + 48
	rl.DrawRectangle(left, ty-2, span, 5, hudMetal)
	toX := func(t float64) int32 { return left + int32(float64(span)*(t-first)/max(.000001, total)+.5) }
	cursor := toX(f.time)
	rl.DrawRectangle(left, ty-2, cursor-left, 5, gold)
	for i := 0; i < r.n; i++ {
		mark := r.at(i)
		if mark.keys.event() {
			rl.DrawRectangle(toX(mark.time)-1, ty-10, 3, 7, ink)
		}
		if mark.hits > 0 {
			rl.DrawCircle(toX(mark.time), ty+6, 4, healMint)
		}
	}
	rl.DrawRectangle(cursor-1, ty-12, 3, 26, rl.White)
	rightText(uiFont, fmt.Sprintf("%.2f / %.2f s", elapsed, total), float32(right-16), float32(ty-10), 16, .1, ink)
	if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(float32(left-4), float32(ty-13), float32(span+8), 26)) && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		r.scrub(float64(mouse.X-float32(left)) / float64(span))
	}
	bx := x + 14
	button := func(label string, bw int32, on bool) bool {
		ok := campaignControl(mouse, bx, y+70, bw, 34, label, on)
		bx += bw + 7
		return ok
	}
	play := "Reproducir"
	if r.playing {
		play = "Pausa"
	} else if r.cursor == r.n-1 {
		play = "Repetir"
	}
	if button(play, 118, true) {
		r.toggle()
	}
	if button("<", 42, false) {
		r.goTo(r.cursor - 1)
	}
	if button(">", 42, false) {
		r.goTo(r.cursor + 1)
	}
	if button(fmt.Sprintf("%.2g×", reviewRates[r.rate]), 79, false) {
		r.rate = (r.rate + 1) % len(reviewRates)
	}
	if button("Impacto ant.", 128, false) {
		r.nextContact(-1)
	}
	if button("Siguiente", 113, false) {
		r.nextContact(1)
	}
	if button("Colisiones", 118, r.boxes) {
		r.boxes = !r.boxes
	}
	if button("Cámara", 106, !r.original) {
		r.original = !r.original
	}
	if campaignControl(mouse, right-126, y+70, 112, 34, "Volver", false) {
		return true
	}
	help := "Espacio   Pausa     ·     ← →   Cuadro     ·     ↑ ↓   Velocidad     ·     Re Pág / Av Pág   Impacto     ·     Clic derecho   Girar     ·     H   Ocultar"
	if prompts.row > 0 {
		help = "A   Pausa    ·    Cruceta   Cuadro / velocidad    ·    L1 / R1   Impacto    ·    Stick derecho   Girar    ·    R3   Colisiones    ·    Y   Ocultar    ·    B   Volver"
	}
	moveText(help, x+17, y+114, 14, w-32, hudMetal)
	return false
}

// Inputs are often buffered several frames before contact. Show the last
// recorded press separately so it cannot be mistaken for a new strike.
func (r *practiceReplay) inputText() string {
	f := r.at(r.cursor)
	if f.keys != (practiceInput{}) {
		return f.keys.text()
	}
	for i := r.cursor - 1; i >= 0; i-- {
		prev := r.at(i)
		elapsed := f.time - prev.time
		if elapsed > 2 || prev.keys.demo {
			break
		}
		if prev.keys.event() {
			return fmt.Sprintf("Hace %.2f s    ·    %s", elapsed, prev.keys.text())
		}
	}
	return f.keys.text()
}

func (r *practiceReplay) drawDetail(s *scene, right int32) {
	f := r.at(r.cursor)
	x, y := right-344, int32(98)
	h := int32(142 + f.count*25)
	if f.count == 0 {
		h = 124
	}
	fieldPlate(x, y, 344, h)
	distance, height := floorDistance(f.pos, f.measures.mark), f.pos.Y-f.measures.mark.Y
	uiText("DESDE LA MARCA", x+14, y+11, 13, gold)
	uiText(fmt.Sprintf("Suelo   %.2f m      ·      Altura   %+.2f m", distance, height), x+14, y+32, 15, ink)
	uiText("Posición", x+14, y+57, 14, hudMetal)
	rightText(uiFont, fmt.Sprintf("X %.2f    Y %.2f    Z %.2f", f.pos.X, f.pos.Y, f.pos.Z), float32(right-14), float32(y+57), 14, .1, ink)
	if f.count == 0 {
		state := "En el suelo"
		if f.jumping {
			state = "En el aire"
		}
		uiText(state, x+14, y+89, 15, healMint)
		rightText(uiFont, fmt.Sprintf("Giro   %.0f°", f.facing), float32(right-14), float32(y+89), 15, .1, hudMetal)
		return
	}
	rl.DrawLine(x+14, y+85, right-14, y+85, bronze)
	name := f.duel.foe().name
	if s.level.waves != nil {
		name = s.level.waves.formation.target.foe.name
	}
	moveText(name, x+14, y+95, 15, 135, gold)
	uiText("Dist.", x+160, y+96, 13, hudMetal)
	uiText("Daño", x+220, y+96, 13, hudMetal)
	uiText("Total", x+284, y+96, 13, hudMetal)
	var total [6]int
	for i := 0; i <= r.cursor; i++ {
		prev := r.at(i)
		for j := 0; j < prev.count; j++ {
			total[j] += prev.targets[j].damage
		}
	}
	for i := 0; i < f.count; i++ {
		v := f.targets[i]
		yy := y + 120 + 25*int32(i)
		tint := ink
		if v.damage > 0 {
			tint = healMint
			rl.DrawRectangle(x+7, yy-2, 330, 23, rl.Fade(healMint, .09))
		}
		uiText(fmt.Sprintf("%d    %s", i+1, v.effect), x+14, yy, 14, tint)
		for j, val := range []string{fmt.Sprintf("%.2f m", floorDistance(f.pos, v.pos)), fmt.Sprint(v.damage), fmt.Sprint(total[i])} {
			rightText(uiFont, val, float32(x+200+int32(j)*58), float32(yy), 14, .1, tint)
		}
	}
}

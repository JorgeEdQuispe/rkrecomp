package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// This exercise runs in the empty practice court. A simulated run uses the
// same physical step as live input but never sets a connected-pad result.
const (
	padRest = iota
	padSlow
	padFull
	padRun
	padNormal
	padRunAgain
	padStop
	padRestart
	padJump
	padJumpMove
	padBlock
	padRelax
	padStrike
	padLeft
	padRight
)

var padTasks = [...]struct {
	part    int
	cue     string
	seconds float32
}{
	{1, "Suelta el stick izquierdo y quédate quieto.", .8},
	{2, "Inclina un poco el stick para caminar.", .55},
	{2, "Lleva el stick al máximo.", .45},
	{3, "Sin soltar el stick, pulsa L3 para correr.", .35},
	{3, "Pulsa L3 otra vez sin dejar de avanzar.", .35},
	{4, "Activa de nuevo la carrera con L3.", .35},
	{4, "Suelta el stick hasta detenerte.", .35},
	{4, "Inclínalo un poco para volver a caminar.", .45},
	{5, "Detente y salta con A / ×.", 0},
	{5, "Al aterrizar, salta otra vez en movimiento.", 0},
	{6, "Mantén L1 / LB para cubrirte.", .65},
	{6, "Suelta la guardia.", .3},
	{7, "Pulsa R1 / RB para atacar.", 0},
	{8, "Gira la cámara mientras vas a la izquierda.", .35},
	{8, "Sigue girando y cambia a la derecha.", .35},
}

type padTrial struct {
	demo                          bool
	previousSlot                  int
	previousBoxes, previousHidden bool
	slot                          int32
	device                        string
	class                         *playerClass
	layout                        controls
	tuning                        inputTuning
	step                          int
	elapsed, held, speed          float32
	raw                           stickPair
	input                         padMotion
	sprint, pressed               bool
	scores                        [2][len(classes)]int
}

func (s *scene) checkingPad() *padTrial {
	if s.level != nil && s.level.practiceFloor && !s.level.duel.active && s.level.waves == nil && !s.lab && s.actor != nil && s.actor.class != nil {
		return s.level.measures.trial
	}
	return nil
}

func (s *scene) startPadTrial() {
	s.level.measures.trial = &padTrial{slot: -1, previousSlot: s.actor.weaponSlot, previousBoxes: s.showHitboxes, previousHidden: s.level.measures.hidden}
	s.showHitboxes, s.level.measures.hidden = false, false
	s.resetPadTrial()
}
func (s *scene) resetPadTrial() {
	r := s.checkingPad()
	if r == nil {
		return
	}
	r.class, r.layout, r.tuning = s.actor.class, s.controls, activeInput
	r.step, r.elapsed, r.held, r.speed = 0, 0, 0, 0
	r.sprint, r.pressed = false, false
	s.spawn()
	s.pos, s.pitch, s.yaw, s.facing = rl.Vector3{}, restingPitch, 0, 180
	s.guarding, s.padSprinting, s.padForwardHeld = false, false, false
	s.level.duel.resetChain()
	s.level.duel.cancelDraw()
	d := &s.level.duel
	d.playerWait, d.playerAttack, d.request = 0, standing, standing
	d.chord, d.discardPrimary, d.discardSecondary = chordTiming{}, false, false
	d.blade, d.lastBlade = nil, nil
	s.level.duel.chargeTime, s.level.cast.charging = 0, noSpell
	s.actor.equip(0)
}

func (r *padTrial) resetDevice(slot int32, name string) {
	if r.slot != slot || r.device != name {
		r.slot, r.device = slot, name
		r.step, r.elapsed, r.held, r.speed = 0, 0, 0, 0
		r.pressed, r.sprint = false, false
		r.scores[0] = [len(classes)]int{}
	}
}
func (r *padTrial) parts() int {
	if r.step >= len(padTasks) {
		return 8
	}
	return padTasks[r.step].part - 1
}

func (r *padTrial) example(s *scene) (stickPair, padMotion) {
	var pad padMotion
	var raw stickPair
	move := float32(0)
	switch r.step {
	case padSlow, padRestart:
		move = .42
	case padFull, padRun, padNormal, padRunAgain:
		move = 1
		if r.step != padFull {
			pad.sprintPressed = r.elapsed == 0
		}
	case padJump, padJumpMove:
		if !s.jumping && r.elapsed >= .45 {
			if r.step == padJumpMove {
				move = 1
			}
			pad.jumpPressed = true
		}
	case padBlock:
		pad.guardHeld = !s.jumping
	case padStrike:
		pad.primary = attackButton{pressed: r.elapsed == 0, held: r.elapsed < .14, released: r.elapsed >= .14}
	case padLeft, padRight:
		raw.left.X = -.88
		if r.step == padRight {
			raw.left.X = .88
		}
		raw.right.X = .65
	}
	if move > 0 {
		dead := float32(r.tuning.WalkZone) / 100
		raw.left.Y = -(dead + move*(1-dead))
	}
	v := r.tuning.adjusted(raw)
	pad.walk = rl.NewVector3(v.left.X, 0, v.left.Y)
	pad.look = v.right
	return raw, pad
}

func (r *padTrial) matches(s *scene, wasAirborne, wasSprinting, rotated bool) bool {
	p := r.input
	if p.dpad {
		return false
	}
	strength := rl.Vector3Length(p.walk)
	still := strength == 0 && r.speed < .02 && !s.jumping && !s.padSprinting
	top := float32(travelSpeed)
	if s.controls == classic {
		top = runSpeed
	}
	top = s.classSpeed(top)
	switch r.step {
	case padRest, padStop:
		return still
	case padSlow, padRestart:
		return !s.padSprinting && !s.jumping && !s.guarding && strength > .1 && strength <= .6 && r.speed > .1 && r.speed <= s.classSpeed(1.55)
	case padFull:
		return !s.padSprinting && strength > .94 && r.speed > top*.84 && !s.jumping
	case padRun, padRunAgain:
		if p.sprintPressed && !wasSprinting && s.padSprinting {
			r.sprint = true
		}
		return r.sprint && s.padSprinting && r.speed > top*1.05 && !s.jumping
	case padNormal:
		if p.sprintPressed && wasSprinting && !s.padSprinting && strength > .6 {
			r.sprint = false
			r.pressed = true
		}
		return r.pressed && !s.padSprinting && strength > .6 && r.speed > .5 && r.speed <= top*1.02 && !s.jumping
	case padJump, padJumpMove:
		return p.jumpPressed && !wasAirborne && s.jumping && s.verticalSpeed > 0 && (r.step == padJump && strength == 0 && r.speed < .05 || r.step == padJumpMove && strength > .1 && r.speed > .1)
	case padBlock:
		return p.guardHeld && s.guarding && !s.jumping
	case padRelax:
		return !p.guardHeld && !s.guarding && !s.jumping
	case padStrike:
		if p.primary.pressed {
			r.pressed = true
		}
		return r.pressed && s.level.duel.playerWait > 0 && isCombo(s.level.duel.playerAttack)
	case padLeft, padRight:
		// The sensitivity multiplier changes degrees per second, not the
		// stick deflection needed to register a deliberate turn.
		return rotated && abs32(p.look.X) > .08*float32(r.tuning.StickSpeed)/100 && !s.jumping && r.speed > .25 && (r.step == padLeft && p.walk.X < -.35 || r.step == padRight && p.walk.X > .35)
	}
	return false
}

func (s *scene) measurePad(dt float32, raw stickPair, pad padMotion) {
	r := s.checkingPad()
	if r == nil || dt <= 0 {
		return
	}
	dt = min(.05, dt)
	before, yaw, wasAirborne, wasSprinting := s.pos, s.yaw, s.jumping, s.padSprinting
	s.turnView(rl.Vector2{}, pad.look, dt)
	r.raw, r.input = raw, pad
	s.stepPlayer(dt, rl.Vector3{}, pad, nil, pad.jumpPressed, false)
	r.speed = floorDistance(s.pos, before) / dt
	if !r.demo && r.slot < 0 || r.step >= len(padTasks) {
		return
	}
	r.elapsed += dt
	if !r.matches(s, wasAirborne, wasSprinting, math.Abs(s.yaw-yaw) > .00001) {
		r.held = 0
		return
	}
	r.held += dt
	if r.held+.00001 < padTasks[r.step].seconds {
		return
	}
	r.step++
	r.elapsed, r.held, r.pressed = 0, 0, false
	group := 0
	if r.demo {
		group = 1
	}
	i := s.classIndex()
	if i >= 0 {
		r.scores[group][i] = max(r.scores[group][i], r.parts())
	}
}

func (s *scene) turnView(mouse, look rl.Vector2, dt float32) {
	s.yaw -= float64(mouse.X)*.008 + float64(look.X*dt)*2.6
	lo := -.12
	if s.shoulderCamera() {
		lo = -1.1
	}
	s.pitch = max(lo, min(1.45, s.pitch+float64(mouse.Y)*.007+float64(look.Y*dt)*1.8))
}

func (s *scene) endPadTrial() {
	r := s.checkingPad()
	if r == nil {
		return
	}
	s.resetPadTrial()
	s.actor.equip(r.previousSlot)
	s.showHitboxes, s.level.measures.hidden = r.previousBoxes, r.previousHidden
	s.level.measures.trial = nil
	s.padSprinting, s.guarding, s.padForwardHeld = false, false, false
	s.jumpTaps = 0
}

// Returning a controller to neutral is part of the exercise. Keep its slot
// through idle frames even if another pad has a larger stick offset.
func (r *padTrial) deviceInput(restart int32) (int32, padMotion) {
	id := r.slot
	if restart >= 0 {
		id = restart
	}
	if id >= 0 && rl.IsGamepadAvailable(id) {
		return id, readGamepadMotion(id)
	}
	return connectedPad(activeInput.Slot)
}

func (s *scene) updatePadTrial(r *padTrial, dt float32) {
	if padPressed(rl.GamepadButtonRightFaceUp) {
		s.endPadTrial()
		return
	}
	if menuPress(rl.KeyEight, rl.GamepadButtonRightFaceLeft) {
		r.demo = !r.demo
		s.resetPadTrial()
	}
	restart := int32(-1)
	for id := int32(0); id < 4; id++ {
		if rl.IsGamepadAvailable(id) && rl.IsGamepadButtonPressed(id, rl.GamepadButtonRightThumb) {
			restart = id
			break
		}
	}
	if restart >= 0 || rl.IsKeyPressed(rl.KeyR) || r.class != s.actor.class || r.layout != s.controls || r.tuning != activeInput {
		if r.layout != s.controls || r.tuning != activeInput {
			r.scores = [2][len(classes)]int{}
			r.resetDevice(-1, "")
		}
		s.resetPadTrial()
	}
	if !s.mouseLook {
		return
	}
	if r.demo {
		raw, pad := r.example(s)
		s.measurePad(dt, raw, pad)
		return
	}
	slot, pad := r.deviceInput(restart)
	var name string
	var raw stickPair
	if slot >= 0 {
		name = rl.GetGamepadName(slot)
		raw = readSticks(slot)
	}
	if r.slot != slot || r.device != name {
		r.resetDevice(slot, name)
		s.resetPadTrial()
	}
	// L2 selects the next class here. Suppress the roll bound to it in play.
	pad.leftTriggerPressed = false
	s.measurePad(dt, raw, pad)
}

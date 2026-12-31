package main

import (
	"log"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Each participant has an independent controller and camera. The host
// advances the shared field once, regardless of the number of views.
type splitArena struct {
	seat, watching, viewer int
	width, height          int32
	aspect                 float32
	guestHelp              bool
	mapSeat                int
	guide                  arenaGuide
	keys                   duelControls
	pad                    padMotion
	attacks                desktopAttacks
	summon, shoulder, next bool
	zoom                   float32
	message                string
	until                  float32
}

func (s *scene) splitRound() *splitArena {
	if s.level == nil || s.level.waves == nil {
		return nil
	}
	m := s.level.waves
	if m.party != nil {
		return &m.party.seats[max(1, m.seat)].controls
	}
	if m.seat > 0 {
		return m.guest()
	}
	if m.battle == nil || len(m.battle.guests) == 0 {
		return nil
	}
	return m.battle.guests[0]
}

func (m *waveRun) guest() *splitArena {
	if m != nil && m.party != nil && m.seat > 0 {
		return &m.party.seats[m.seat].controls
	}
	if m != nil && m.seat > 0 && m.battle != nil {
		for _, g := range m.battle.guests {
			if g.seat == m.seat {
				return g
			}
		}
	}
	return nil
}

func (a *arenaBattle) number(seat int) int {
	if a.series.cpu {
		return 0
	}
	if seat == 0 {
		return 1
	}
	for i, g := range a.guests {
		if g.seat == seat {
			return i + 2
		}
	}
	return 0
}

// Field shortcuts must follow the same assignment as movement. An unused
// pad may navigate a menu, but cannot change the player's weapon or cast
// Chaos. Automatic selection still works when a preferred pad is unplugged.
func (s *scene) hostPadPressed(button int32) bool {
	if s.splitRound() != nil {
		id := s.localPads()[0]
		return id >= 0 && rl.IsGamepadButtonPressed(id, button)
	}
	if id := int32(activeInput.Slot) - 1; id >= 0 && id < 4 && rl.IsGamepadAvailable(id) {
		return rl.IsGamepadButtonPressed(id, button)
	}
	return padPressed(button)
}

func (s *scene) hostPress(key, button int32) bool {
	return rl.IsKeyPressed(key) || rl.IsWindowFocused() && s.hostPadPressed(button)
}

func (p *splitArena) read(id int32, keyboard bool, aspect float32) {
	p.aspect = aspect
	p.pad = padMotion{}
	p.keys = duelControls{}
	p.summon, p.shoulder, p.next, p.zoom = false, false, false, 0
	p.attacks = desktopAttacks{}
	if keyboard {
		p.keys = secondDuelControls()
		p.summon = p.keys.Change
		p.shoulder = rl.IsKeyPressed(rl.KeySemicolon)
		p.next = rl.IsKeyPressed(rl.KeySeven)
		p.zoom = 0
		if rl.IsKeyPressed(rl.KeyPageUp) {
			p.zoom++
		}
		if rl.IsKeyPressed(rl.KeyPageDown) {
			p.zoom--
		}
		keyButton := func(key int32) attackButton {
			return attackButton{pressed: rl.IsKeyPressed(key), held: rl.IsKeyDown(key), released: rl.IsKeyReleased(key)}
		}
		p.attacks = desktopAttacks{left: keyButton(rl.KeyEnter), right: keyButton(rl.KeyH), grip: p.keys.Grip, forward: p.keys.ForwardPress, guard: p.keys.Guard}
	}
	if id >= 0 {
		p.pad = readGamepadMotion(id)
		pressed := func(button int32) bool { return rl.IsGamepadButtonPressed(id, button) }
		p.summon = p.summon || pressed(rl.GamepadButtonRightFaceLeft)
		p.shoulder = p.shoulder || pressed(rl.GamepadButtonRightFaceRight)
		p.attacks.grip = p.attacks.grip || pressed(rl.GamepadButtonRightThumb)
		p.keys.Swap = p.keys.Swap || pressed(rl.GamepadButtonLeftTrigger2)
		p.keys.Chaos = p.keys.Chaos || pressed(rl.GamepadButtonRightFaceUp)
		p.keys.Roll = p.keys.Roll || p.pad.sprintPressed
		p.pad.leftTriggerPressed, p.pad.sprintPressed = false, pressed(rl.GamepadButtonMiddleLeft)
	}
}

func (a *arenaBattle) guestStep(g *splitArena, dt float32) {
	b := a.players[g.seat].body
	b.controls = a.players[0].body.controls
	g.drive(b, dt)
}
func (g *splitArena) drive(b *scene, dt float32) {
	m := b.level.waves
	m.chooseTarget(b.pos, g.next)
	if g.keys.Swap {
		b.switchWeapon()
	}
	g.rotate(b, dt)
	if g.summon {
		g.message = m.guestSummon(b)
		g.until = m.elapsed + 2.4
	}
	keys, _ := g.keys.moveAxes()
	g.attacks.recovery = keys
	pad := g.pad
	pad.guardHeld = pad.guardHeld || g.keys.Guard
	pad.leftTriggerPressed = g.keys.Roll
	b.stepPlayer(dt, keys, pad, nil, pad.jumpPressed || g.keys.Jump, g.keys.Chaos)
}

func (g *splitArena) rotate(b *scene, dt float32) {
	if g.shoulder {
		b.leftShoulder = !b.leftShoulder
	}
	b.scrollCamera(g.zoom)
	turn, tilt := g.keys.cameraAxes(dt)
	b.yaw = math.Remainder(b.yaw+float64(turn)*rl.Deg2rad-float64(g.pad.look.X*dt)*2.6, 2*math.Pi)
	b.pitch = max(-1.1, min(1.45, b.pitch+float64(tilt)+float64(g.pad.look.Y*dt)*1.8))
}

func (m *waveRun) guestSummon(b *scene) string {
	if m.finished || b.level.duel.playerHP <= 0 || m.heldInBattle() {
		return "Espera a volver al combate para invocar"
	}
	cell := m.data.Cells[0]
	if a := m.battle; a != nil {
		var ok bool
		cell, ok = a.lineup[m.seat].companion(a.cells, m.seat)
		if !ok {
			return "Sin criatura asignada"
		}
	} else if p := m.party; p != nil {
		cell = p.seats[m.seat].cell
	}
	if m.activeCell(1) != nil {
		message, _ := m.summon(b, 1)
		return message
	}
	if m.cp < cell.SummonCP {
		return "Faltan CP"
	}
	if b.jumping {
		return "Aterriza para invocar"
	}
	message, err := m.deployCell(b, 1, cell)
	if err != nil {
		log.Print(err)
		return "No se pudo invocar"
	}
	return message
}

func (a *arenaBattle) followGuest(g *splitArena, dt float32) {
	b := a.players[g.seat].body
	b.fieldOfView = a.players[0].body.fieldOfView
	if b.level.duel.playerHP <= 0 && a.mode == golemBattle {
		g.rotate(b, dt)
		start := 0
		if g.next || g.keys.Chaos {
			start++
		}
		for j := start; j < len(a.players)+start; j++ {
			i := (g.watching + j) % len(a.players)
			if i == g.seat || a.players[i].team != a.players[g.seat].team || a.players[i].body.level.duel.playerHP <= 0 {
				continue
			}
			if i != g.watching {
				b.cameraFollowing = false
				b.yaw, b.pitch = a.players[i].body.yaw, restingPitch
				g.watching = i
				g.guide = arenaGuide{}
			}
			break
		}
	}
	a.refreshView(g.seat)
	b.followCamera(dt)
	b.lastCamera = b.viewCamera()
}

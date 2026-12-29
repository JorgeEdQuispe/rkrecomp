package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func readDuelControls() duelControls {
	if !rl.IsWindowFocused() {
		return duelControls{}
	}
	dir := movementInput()
	in := duelControls{Sprint: rl.IsKeyDown(rl.KeyLeftControl), Grip: rl.IsKeyPressed(rl.KeyX), Side: int8(dir.X), Forward: -int8(dir.Z),
		Map:    rl.IsKeyPressed(rl.KeyF2),
		Attack: rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsKeyPressed(rl.KeySpace),
		Hold:   rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsKeyDown(rl.KeySpace), Swap: rl.IsKeyPressed(rl.KeyE),
		ForwardPress: rl.IsKeyPressed(rl.KeyW),
		HeavyPress:   rl.IsMouseButtonPressed(rl.MouseButtonRight) || rl.IsKeyPressed(rl.KeyF),
		Jump:         rl.IsKeyPressed(rl.KeyQ), Guard: rl.IsKeyDown(rl.KeyLeftShift),
		Roll: rl.IsKeyPressed(rl.KeyB), Heavy: rl.IsMouseButtonDown(rl.MouseButtonRight) || rl.IsKeyDown(rl.KeyF), Change: rl.IsKeyPressed(rl.KeyF3),
		Rematch: rl.IsKeyPressed(rl.KeyR), Chaos: rl.IsKeyPressed(rl.KeyC), FullStart: rl.IsKeyPressed(rl.KeyF4)}
	if rl.IsKeyDown(rl.KeyLeft) {
		in.Turn++
	}
	if rl.IsKeyDown(rl.KeyRight) {
		in.Turn--
	}
	if rl.IsKeyDown(rl.KeyUp) {
		in.Tilt--
	}
	if rl.IsKeyDown(rl.KeyDown) {
		in.Tilt++
	}
	return in
}

// The preferred controller, when present, goes to the focused player.
// The next distinct pad feeds the delayed J2 input in the first window.
func duelPadID(connected [4]bool, preferred, slot int) int32 {
	if preferred > 0 && preferred <= len(connected) && connected[preferred-1] {
		if slot == 0 {
			return int32(preferred - 1)
		}
		connected[preferred-1] = false
		slot--
	}
	for i, available := range connected {
		if available {
			if slot == 0 {
				return int32(i)
			}
			slot--
		}
	}
	return -1
}

func duelPad(in duelControls, slot int, playing bool) duelControls {
	var connected [4]bool
	for i := range connected {
		connected[i] = rl.IsGamepadAvailable(int32(i))
	}
	if id := duelPadID(connected, activeInput.Slot, slot); id >= 0 {
		if rl.IsGamepadButtonPressed(id, rl.GamepadButtonRightFaceLeft) {
			if playing {
				in.Map = true
			} else {
				in.Change = true
			}
		}
		in.Rematch = in.Rematch || rl.IsGamepadButtonPressed(id, rl.GamepadButtonRightFaceUp)
		in.Chaos = in.Chaos || rl.IsGamepadButtonPressed(id, rl.GamepadButtonRightFaceUp)
		in.FullStart = in.FullStart || rl.IsGamepadButtonPressed(id, rl.GamepadButtonMiddleRight)
		in.Grip = in.Grip || rl.IsGamepadButtonPressed(id, rl.GamepadButtonRightThumb)
		in.Swap = in.Swap || rl.IsGamepadButtonPressed(id, rl.GamepadButtonLeftTrigger2)
		return in.applyPad(readGamepadMotion(id))
	}
	return in
}

func (in duelControls) applyPad(pad padMotion) duelControls {
	one, two := in.Hold || in.Attack, in.Heavy || in.HeavyPress
	p, q := pad.primary.pressed || pad.primary.held, pad.secondary.pressed || pad.secondary.held
	in.MixedButtons = (one && q || two && p) && !(one && two || p && q)
	in.Sticks = [4]int8{duelAxis(pad.walk.X), duelAxis(pad.walk.Z), duelAxis(pad.look.X), duelAxis(pad.look.Y)}
	in.Slow = pad.dpad
	in.Attack = in.Attack || pad.primary.pressed
	in.Hold = in.Hold || pad.primary.held
	in.Guard = in.Guard || pad.guardHeld
	in.Heavy = in.Heavy || pad.secondary.held
	in.HeavyPress = in.HeavyPress || pad.secondary.pressed
	in.Roll = in.Roll || pad.sprintPressed
	in.Jump = in.Jump || pad.jumpPressed

	return in
}

func duelAxis(value float32) int8 {
	return int8(math.Round(float64(max(-1, min(1, value))) * 127))
}

func (in duelControls) moveAxes() (rl.Vector3, padMotion) {
	key := rl.NewVector3(float32(in.Side), 0, -float32(in.Forward))
	if rl.Vector3LengthSqr(key) > 1 {
		key = rl.Vector3Normalize(key)
	}
	return key, padMotion{walk: rl.NewVector3(float32(in.Sticks[0])/127, 0, float32(in.Sticks[1])/127), dpad: in.Slow}
}
func (in duelControls) cameraAxes(dt float32) (turn, tilt float32) {
	turn = (float32(max(-1, min(1, in.Turn)))*140-float32(in.Sticks[2])/127*2.6*rl.Rad2deg)*dt - float32(in.MouseX)*.008*rl.Rad2deg
	tilt = (float32(max(-1, min(1, in.Tilt)))*.72+float32(in.Sticks[3])/127*1.8)*dt + float32(in.MouseY)*.007
	return
}

// With J1 focused, a second person can play at the same keyboard.
func secondDuelControls() duelControls {
	var in duelControls
	for _, axis := range []struct {
		minus, plus int32
		value       *int8
	}{
		{rl.KeyJ, rl.KeyL, &in.Side},
		{rl.KeyK, rl.KeyI, &in.Forward},
		{rl.KeyO, rl.KeyU, &in.Turn},
		{rl.KeyEight, rl.KeyNine, &in.Tilt},
	} {
		if rl.IsKeyDown(axis.minus) {
			*axis.value--
		}
		if rl.IsKeyDown(axis.plus) {
			*axis.value++
		}
	}
	in.Attack = rl.IsKeyPressed(rl.KeyEnter)
	in.Hold = rl.IsKeyDown(rl.KeyEnter)
	in.Swap = rl.IsKeyPressed(rl.KeyPeriod)
	in.Guard = rl.IsKeyDown(rl.KeyRightShift)
	in.Sprint = rl.IsKeyDown(rl.KeyRightControl)
	in.Jump = rl.IsKeyPressed(rl.KeyN)
	in.Heavy = rl.IsKeyDown(rl.KeyH)
	in.HeavyPress = rl.IsKeyPressed(rl.KeyH)
	in.ForwardPress = rl.IsKeyPressed(rl.KeyI)
	in.Roll = rl.IsKeyPressed(rl.KeyM)
	in.Change = rl.IsKeyPressed(rl.KeyP)
	in.Grip = rl.IsKeyPressed(rl.KeyY)
	in.Chaos = rl.IsKeyPressed(rl.KeyComma)
	in.Map = rl.IsKeyPressed(rl.KeyF8)
	return in
}

func (s *scene) duelActorView(pack *rkassets.XFS2, current **geometry, class uint8) error {
	if int(class) >= len(classes) {
		return fmt.Errorf("clase de duelo desconocida")
	}
	c := &classes[class]
	if *current != nil && (*current).class == c {
		return nil
	}
	g := &geometry{name: filepath.Base(s.actor.actorPack)}
	g, err := checkGeometry(g, g.readActor(pack, s.actor.actorPack, c.body()))
	if err != nil {
		return err
	}
	if g.class != c || g.motion == nil {
		g.unload()
		return fmt.Errorf("faltan animaciones de %s", c.label)
	}
	g.shareArt(s.actor)
	g.applyShader(s.shader)
	g.setTextureFilter(s.filter)
	g.equip(0)
	(*current).unload()
	*current = g
	return nil
}

func (s *scene) runPCDuel(settings displaySettings, gpu string) error {
	if !s.onFloor || s.level == nil || s.actor == nil || s.actor.motion == nil {
		return fmt.Errorf("el duelo necesita la instalación v292; indica su carpeta con -game")
	}
	var views duelViews
	defer views.close(s)
	if err := views.prepare(s, drawDuelLoad); err != nil {
		return err
	}
	if rl.WindowShouldClose() {
		return nil
	}
	s.fieldOfView, s.classicLight, s.smoothModels = settings.FieldOfView, settings.ClassicLight, settings.SmoothModels
	s.lights.setEnhancedMaterials(settings.EnhancedMaterials && !settings.ClassicLight, settings.PlateDisplacement)
	s.lights.setArenaRelief(settings.ArenaRelief)
	s.lights.setShadowSize(settings.ShadowSize)

	conn, welcome, err := joinDuel(duelAddress)
	if err != nil {
		return err
	}
	me, rttMS := int(welcome.Seat), int(welcome.RTT)
	oneWay := time.Duration(rttMS) * time.Millisecond / 2
	viewDelay := time.Duration(0)
	if me == 1 {
		viewDelay = oneWay
	}
	client := newDuelGuestLink(conn, viewDelay)
	defer client.close()
	if int(welcome.Arena) != s.arenaIndex {
		if err := s.selectArena(int(welcome.Arena)); err != nil {
			return err
		}
	}
	s.level.duelRoom = true
	arena := s.level.name
	s.effects = openEffects(filepath.Dir(s.actor.actorPack))
	if s.effects != nil {
		s.effects.settings = &settings.Sound
	}
	defer func() {
		s.effects.close()
		if rl.IsAudioDeviceReady() {
			rl.CloseAudioDevice()
		}
	}()
	var mouseRemainder rl.Vector2
	captured := false
	releaseMouse := func() {
		if captured {
			rl.EnableCursor()
			captured = false
			mouseRemainder = rl.Vector2{}
		}
	}
	defer releaseMouse()
	var damage damageFeed
	// Share read-only scenery with the remote effects and maintain a
	// distinct set of draw buffers. Neither copy owns the shared meshes.
	rivalLevel := *s.level
	rivalLevel.blessings = blessingRound{}
	rivalLevel.duel = encounter{}
	var state duelSnapshot
	var chat fieldChat
	var seen uint64
	var delayedInput duelInputDelay
	hadOpponent := false
	var reopened chan error
	var reopenError string
	w, h := monitorSize()
	width, height := min(960, max(760, w/2-12)), min(660, max(520, h-90))
	rl.SetWindowSize(width, height)
	origin := rl.GetMonitorPosition(rl.GetCurrentMonitor())
	rl.SetWindowPosition(int(origin.X)+me*max(0, w-width-8)+4, int(origin.Y)+max(36, (h-height)/2))
	rl.SetWindowTitle(fmt.Sprintf("Rakion | Duelo en %s | J%d", arena, me+1))
	s.mouseLook = true // Use the over-the-shoulder view without capturing the desktop pointer.

	var firstFrame, lastFrame time.Time
	var intervals int
	var longest time.Duration
	defer func() {
		if intervals > 0 {
			log.Printf("Duelo J%d | RTT simulado %d ms | %d intervalos, %.1f FPS medios, peor cuadro %.1f ms",
				me+1, rttMS, intervals, float64(intervals)/lastFrame.Sub(firstFrame).Seconds(), float64(longest)/float64(time.Millisecond))
		}
	}()
	wasFocused := false
	for !rl.WindowShouldClose() {
		// Both duel windows run at 60 Hz, even with the other seat focused.
		s.surface.resolution.begin(min(60, settings.TargetFPS), rl.GetScreenWidth(), rl.GetScreenHeight())
		updatePromptDevice(settings.PromptStyle)
		focused := rl.IsWindowFocused()
		if wasFocused && !focused {
			s.effects.silence()
		}
		wasFocused = focused
		chatFrame, msg := false, ""
		if state.Ready {
			chatFrame, msg = chat.input(rl.KeyT, rl.GamepadButtonMiddleLeft, padPressed)
		}
		var input duelControls
		alive := state.Ready && state.Fighters[0].HP > 0 && state.Fighters[1].HP > 0
		playing := alive && state.Started
		if !chatFrame && rl.IsWindowFocused() && menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
			if alive && state.Fighters[me].Map == tacticalMap && s.level.minimap.texture.ID != 0 {
				input.Radar = true
			} else {
				break
			}
		}
		if !rl.IsWindowFocused() || !state.Ready || chatFrame {
			releaseMouse()
		} else if rl.IsKeyPressed(rl.KeyTab) {
			if captured {
				releaseMouse()
			} else {
				rl.DisableCursor()
				captured = true
			}
		} else if captured {
			delta := rl.Vector2Add(activeInput.mouse(rl.GetMouseDelta()), mouseRemainder)
			input.MouseX = int16(max(-32767, min(32767, delta.X)))
			input.MouseY = int16(max(-32767, min(32767, delta.Y)))
			mouseRemainder = rl.NewVector2(delta.X-float32(int(delta.X)), delta.Y-float32(int(delta.Y)))
		}
		if !chatFrame {
			if s.effects != nil && rl.IsWindowFocused() && rl.IsKeyPressed(rl.KeyV) {
				s.effects.toggleMute()
			}
			input = readDuelControls().withEdges(input)
			if rl.IsWindowFocused() {
				input = duelPad(input, 0, playing)
			}
		}
		now := time.Now()
		dt := min(.1, rl.GetFrameTime())
		previous := state
		packet := duelPacket{Epoch: state.Epoch}
		copy(packet.Chat[:], msg)
		if state.Ready {
			if me == 1 {
				packet.Own = delayedInput.advance(now, oneWay, input)
			} else {
				packet.Own = input
				var second duelControls
				if !chatFrame && rl.IsWindowFocused() {
					second = duelPad(secondDuelControls(), 1, playing)
				}
				packet.Shared = delayedInput.advance(now, oneWay, second)
			}
		}
		state, err = client.frame(now, packet)
		if err != nil {
			return fmt.Errorf("se cerró la conexión con el servidor local: %w", err)
		}
		if !state.Ready || state.Chat.Count < seen {
			chat = fieldChat{}
			seen = 0
		}
		state.Chat.receive(&chat, &seen, rl.GetTime())
		if state.Epoch != previous.Epoch {
			delayedInput = duelInputDelay{}
			s.cameraFollowing = false
		}
		if previous.Ready && !state.Ready {
			log.Printf("Duelo J%d | salió J%d; la sala sigue abierta", me+1, 2-me)
			lastFrame = time.Time{}
			intervals = 0
		}
		if !state.Ready {
			select {
			case err := <-reopened:
				reopened = nil
				if err != nil {
					reopenError = err.Error()
				}
			default:
			}
			if hadOpponent && reopened == nil && rl.IsWindowFocused() && rl.IsKeyPressed(rl.KeyF6) {
				reopened = make(chan error, 1)
				reopenError = ""
				if err := startDuelPlayer(context.Background(), filepath.Dir(s.actor.actorPack), gpu, reopened); err != nil {
					reopenError = err.Error()
					reopened = nil
				}
			}
			rl.BeginDrawing()
			rl.ClearBackground(slate)
			title := fmt.Sprintf("%s   |   J%d espera a J%d", arena, me+1, 2-me)
			if hadOpponent {
				title = fmt.Sprintf("J%d salió del duelo. La sala sigue abierta.", 2-me)
			}
			uiText(title, 24, 24, 22, gold)
			uiText("Abre Rakion y elige Duelo en PC para ocupar el puesto libre.", 24, 64, 18, ink)
			hint := ""
			if hadOpponent {
				hint = "F6: volver a abrir la ventana del rival"
			}
			if reopened != nil {
				hint = "Abriendo la ventana del rival..."
			}
			if reopenError != "" {
				hint = "No se pudo abrir el duelo: " + reopenError
			}
			uiText(hint, 24, 98, 16, dim)
			backPrompt.draw(24, 135, 26, ink)
			uiText("Salir de la sala", 58, 139, 16, ink)
			rl.EndDrawing()
			continue
		}
		if !hadOpponent {
			drawDuelProgress(fmt.Sprintf("J%d    ·    Dos jugadores conectados    ·    Cargando %s", me+1, arena), len(classes))
			if rl.WindowShouldClose() {
				return nil
			}
			hadOpponent = true
		}
		reopenError = ""
		f, rival := state.Fighters[me], state.Fighters[1-me]
		s.level.items.showDuelItems(state.Taken)
		if previous.Epoch != state.Epoch || f.Portals != previous.Fighters[me].Portals {
			s.cameraFollowing = false
		}
		if f.Weapon.Slot > 1 || rival.Weapon.Slot > 1 || state.Arena != welcome.Arena || int(state.Next[0]) >= len(classes) || int(state.Next[1]) >= len(classes) {
			return fmt.Errorf("datos de sala incorrectos")
		}
		if int(f.Class) >= len(classes) || int(rival.Class) >= len(classes) {
			return fmt.Errorf("clase de duelo desconocida")
		}
		s.actor = views[0][f.Class]
		remote := views[1][rival.Class]
		for j, a := range []*geometry{s.actor, remote} {
			k := (me + j) % 2
			view := s.level
			if j == 1 {
				view = &rivalLevel
			}
			v := state.Fighters[k]
			view.setChaosTime(v.Chaos)
			view.duelChaosReady = state.Ready && v.HP > 0 && state.Beads[k] >= duelChaosCost && v.Chaos <= 0
			if view.duelChaosReady || v.Chaos > 0 {
				if err := a.prepareChaos(s.shader); err != nil {
					return err
				}
			}
		}
		other := scene{actor: remote, level: &rivalLevel, lights: s.lights, facing: rival.BodyYaw, onFloor: true}
		ownActor, otherActor := s.activeActor(), other.activeActor()
		if state.Epoch != previous.Epoch {
			s.actor.equip(0)
			remote.equip(0)
			s.level.combatFX, rivalLevel.combatFX = combatEffects{}, combatEffects{}
		}
		if state.Ready && (!previous.Ready || previous.Fighters[0].HP != state.Fighters[0].HP || previous.Fighters[1].HP != state.Fighters[1].HP) {
			log.Printf("Duelo J%d | Vida J1: %d, J2: %d", me+1, state.Fighters[0].HP, state.Fighters[1].HP)
		}
		s.pos, s.facing, s.yaw = f.Pos, f.BodyYaw, float64(f.Facing)*rl.Deg2rad
		s.stepOffset = s.level.stairOffset(s.pos)
		s.jumping = movementState(f.Pose) == airborne || movementState(f.Pose) == jumpStrike || movementState(f.Pose) == airThrow
		s.pitch = restingPitch
		if f.Weapon.Slot != 0 || f.Chaos > 0 {
			s.pitch = float64(f.Weapon.Pitch)
		}

		d := &s.level.duel
		d.bowDrawn, d.bowHeld, d.shurikenUsed, d.shurikenRefill = f.Weapon.Drawn, f.Weapon.Held, int(f.Weapon.Used), f.Weapon.Refill

		ownActor.motion.poseYaw, ownActor.motion.hasPoseYaw = movementState(f.Pose).rollFacing(f.BodyYaw), true
		s.level.blessings.lights = s.level.blessings.lights[:0]
		for _, fighter := range state.Fighters {
			for j := 0; j < min(int(fighter.LightCount), len(fighter.Lights)); j++ {
				s.level.blessings.lights = append(s.level.blessings.lights, blessingLight{pos: fighter.Lights[j], age: rl.GetTime(), phase: float64(j) * 2.4})
			}
		}
		s.followCamera(dt)
		camera := s.viewCamera()
		rivalPos := rival.Pos
		rivalPos.Y += s.level.stairOffset(rivalPos)
		poseDuelActor(ownActor, f, rival, s.playerDrawPos(), dt)
		poseDuelActor(otherActor, rival, f, rivalPos, dt)
		s.displayDuelEffects(&f, dt)
		other.pos = rivalPos
		other.displayDuelEffects(&rival, dt)
		if focused && s.effects != nil {
			if previous.Epoch == state.Epoch && previous.Ready {
				for i, now := range state.Fighters {
					s.effects.duelSounds(previous.Fighters[i], now)
					if i == me {
						s.duelFootfalls(ownActor, s.playerDrawPos(), previous.Fighters[i], now)
					} else {
						s.duelFootfalls(otherActor, rivalPos, previous.Fighters[i], now)
					}
				}
			}
			s.effects.listen(camera, ownActor, s.playerDrawPos(), s.poseFacing())
		}
		rl.BeginDrawing()
		rl.ClearBackground(slate)
		shadow := s.actorShadow(ownActor, s.playerDrawPos(), s.poseFacing(), camera)
		s.surface.draw(settings, slate, func() {
			s.drawWorld(camera, shadow, dt)
			if state.Ready {
				rl.BeginMode3D(camera)
				power := other.weaponFirePower()
				if power > 0 && other.lights != nil {
					other.lights.drawChargingWeapon(otherActor, rivalPos, otherActor.motion.poseYaw, rl.GetTime(), power)
				}
				if !otherActor.hidesForStrike() {
					fade := s.actorView(camera).heroFade(&other)
					if fade > 0 && s.lights != nil {
						s.lights.scalar(s.lights.cameraFade, fade)
					}
					if aura := other.chaosAuraFor(otherActor); aura != auraOff && s.lights != nil {
						s.lights.setActorAura(otherActor, rivalPos, otherActor.motion.poseYaw, aura)
						s.lights.drawChaosActor(otherActor, rivalPos, otherActor.motion.poseYaw, rl.GetTime(), camera, aura)
					} else {
						otherActor.drawActor(rivalPos, otherActor.motion.poseYaw)
					}
					if fade > 0 && s.lights != nil {
						s.lights.scalar(s.lights.cameraFade, 0)
					}
				}
				other.drawCombatFX(camera, power)
				s.drawDuelMissiles(camera, f)
				other.drawDuelMissiles(camera, rival)
				other.drawSpell(camera)
				var hits [2]contactFlash
				flashes := hits[:0]
				for _, fighter := range state.Fighters {
					if fighter.HitLeft > 0 {
						part := alignedBox(fighter.HitPoint, rl.NewVector3(.32, .25, .32))
						flashes = append(flashes, contactFlash{point: part.center, part: part, left: fighter.HitLeft, blocked: fighter.Blocked})
					}
				}
				s.drawContactFlashes(camera, s.actor.class.auraColor(), flashes)
				rl.EndMode3D()
			}
		})
		w, hudH := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
		damage.advance(dt)
		if !previous.Ready || previous.Epoch != state.Epoch {
			damage = damageFeed{}
		} else {
			for i, v := range state.Fighters {
				old := previous.Fighters[i]
				loss := int(old.HP - v.HP + old.Armor - v.Armor)
				damage.record(v.HitPoint, loss)
			}
		}
		s.drawOverhead(rl.Vector3Add(rivalPos, rl.Vector3{Y: otherActor.motion.standingHeight}), fmt.Sprintf("J%d", 2-me), int(rival.HP), remote.class.maxHealth(), false, true, camera, 1, w, hudH, nil)
		s.drawDamageMarks(&damage, camera, 1, w, hudH)
		if f.HP > 0 && rival.HP > 0 && (s.usingSight() || s.usingChaosSight()) {
			// Reuse the solo prediction with a borrowed target. Keep the
			// opponent out of the arena's lifetime and rendering code.
			prev := *d
			d.active, d.enemyHP, d.playerHP = true, int(rival.HP), int(f.HP)
			d.motion, d.pos, d.facing = otherActor.motion, rivalPos, otherActor.motion.poseYaw
			d.model.Transform = otherActor.model.Transform
			s.drawSight(camera, 1)
			*d = prev
		}
		drawDuelScore(state, me, rttMS, s.surface.fpsText())
		h := int32(rl.GetScreenHeight())
		if !chat.open {
			drawActionPlate(12, h-92, roomChatPrompt, "Chat de sala")
			if prompts.row == 0 {
				hint := "Ctrl  Correr    ·    Tab  Usar ratón"
				if captured {
					hint = "Tab  Soltar ratón"
				}
				tw := textWidth(hint, 14)
				fieldPlate(w-32-tw, h-92, tw+20, 26)
				uiText(hint, w-22-tw, h-87, 14, ink)
			}
		}
		chat.draw(12, h-97, "SALA DE "+strings.ToUpper(arena))
		if mm := &s.level.minimap; mm.texture.ID != 0 && f.HP > 0 && rival.HP > 0 && !chat.open {
			shortcut := "F2"
			if me == 1 {
				shortcut = "F2 / F8"
			}
			if state.Started && prompts.row != 0 {
				shortcut = "X"
			}
			if f.Map != hiddenMap {
				mm.drawMap(s, w, h, f.Map, &duelRadar{rival: rival.Pos, key: shortcut})
			} else {
				hudInscription(shortcut+"   Radar", 16, 117, 13, ink)
			}
		}
		s.surface.present()
		if state.Ready {
			end := time.Now()
			if lastFrame.IsZero() {
				firstFrame = end
			} else {
				longest = max(longest, end.Sub(lastFrame))
				intervals++
			}
			lastFrame = end
		}
	}
	return nil
}

func drawDuelScore(state duelSnapshot, me, rttMS int, line string) {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	state.Chains[me].draw(w, h)
	fieldPlate(0, 0, w, 109)
	title := fmt.Sprintf("%s    /    J%d", arenas[state.Arena], me+1)
	if state.FullStart {
		title += "    ·    Práctica"
	}
	uiText(title, 16, 8, 16, gold)
	score := fmt.Sprintf("%d   ·   %d", state.Wins[0], state.Wins[1])
	centered(uiFont, score, float32(w)/2, 5, 20, 1, ink)

	if rttMS > 0 {
		line = fmt.Sprintf("J2   %d ms RTT   /   %s", rttMS, line)
	}
	uiText(line, w-16-textWidth(line, 13), 10, 13, dim)
	for i, f := range state.Fighters {
		x, span := int32(16)+int32(i)*w/2, w/2-32
		c := &classes[f.Class]
		name := fmt.Sprintf("J%d   %s", i+1, c.label)
		status := fmt.Sprintf("Vida %d    Armadura %d", f.HP, f.Armor)
		statusColor := ink
		if effect := f.Effects; effect.HealLeft > 0 && effect.Heal > 0 {
			status = fmt.Sprintf("+%d    %s", effect.Heal, status)
			statusColor = healMint
		}
		space := span - textWidth(status, 14) - 8
		if textWidth(name, 16) > space {
			name = fmt.Sprintf("J%d", i+1)
		}
		if f.Weapon.Slot == 1 && f.Chaos == 0 {
			withWeapon := name + " · " + c.gear[1].label
			if textWidth(withWeapon, 16) <= space {
				name = withWeapon
			}
		}
		tint := rl.NewColor(242, 114, 85, 255)
		if i == me {
			tint = gold
		}
		uiText(name, x, 36, 16, tint)
		uiText(status, x+span-textWidth(status, 14), 38, 14, statusColor)
		rl.DrawRectangle(x, 61, span, 7, slate)
		rl.DrawRectangle(x, 61, span*f.HP/int32(c.maxHealth()), 7, tint)
		rl.DrawRectangle(x, 71, span, 4, slate)
		rl.DrawRectangle(x, 71, span*f.Armor/int32(c.stats.armor), 4, rl.NewColor(135, 188, 206, 255))
		if f.Charge > 0 {
			rl.DrawRectangle(x, 78, int32(float32(span)*f.Charge), 3, gold)
		}
		duelMeter(state, i, me, x, span, tint)
	}
	ko := state.Fighters[me].HP == 0 || state.Fighters[1-me].HP == 0
	if ko {
		result := "Victoria"
		if state.Fighters[me].HP == 0 {
			result = "Derrota"
			if state.Fighters[1-me].HP == 0 {
				result = "Empate"
			}
		}
		y := h/2 - 63
		fieldPlate(w/2-248, y, 496, 126)
		centered(uiFont, result, float32(w)/2, float32(y+12), 30, 1, gold)
		next := fmt.Sprintf("J1   %s     /     J2   %s", classes[state.Next[0]].label, classes[state.Next[1]].label)
		centered(uiFont, next, float32(w)/2, float32(y+59), 16, .25, ink)
		centered(uiFont, "R / Y   Revancha     ·     F3 / P   Cambiar clase", float32(w)/2, float32(y+93), 15, .3, dim)
	} else {
		hint := ""
		switch f := state.Fighters[me]; {
		case f.BurnLeft > .1:
			hint = "¡Lava!   Salta a una plataforma"
		case !state.Started:
			hint = "F3   Cambiar clase     ·     P   Clase de J2 desde J1"
			if me == 0 {
				hint = "F3 / P    Clases     ·     F4    Practicar con Caos"
			}
			if state.FullStart && me == 0 {
				hint = "F3 / P    Clases     ·     F4    Volver al duelo normal"
			}
			if me == 1 {
				hint = "F3   Cambiar clase     ·     Activa J1 para jugar con dos mandos"
			}
			if prompts.row != 0 {
				hint = "X / cuadrado   Cambiar clase antes del combate"
				if me == 0 {
					hint = "X / cuadrado   Clase     ·     Start   Cambiar regla de Caos"
				}
			}
		case f.Blocked && f.HitLeft > 0:
			hint = "Bloqueo"
		case f.Charge >= 1:
			hint = "Carga lista   ·   Suelta para usar"
		case f.Charge > 0:
			hint = fmt.Sprintf("Carga   %d %%", int(f.Charge*100))
		case movementState(f.Pose) == fallFront || movementState(f.Pose) == fallBack:
			hint = "Elige una dirección para levantarte"
		}
		if hint != "" {
			width := textWidth(hint, 15)
			fieldPlate((w-width)/2-13, 116, width+26, 32)
			uiText(hint, (w-width)/2, 123, 15, gold)
		}
	}
	fieldPlate(0, h-63, w, 63)
	f := state.Fighters[me]
	own := "WASD  Mover    ← →  Girar    Espacio  Golpe    Q  Salto    Mayús  Guardia    F  Carga    B  Rodar    X  Llave    E  Arma"
	if prompts.row != 0 {
		own = "Sticks  Mover y girar    R1  Golpe    A / X  Salto    L1  Guardia    R2  Carga    L3  Rodar    R3  Llave    L2  Arma"
	}
	if f.Chaos > 0 {
		own = "WASD   Mover    Flechas   Apuntar    Espacio   Ataque    F   Cargar y soltar    X   Especial"
		if prompts.row != 0 {
			own = "Sticks   Mover y apuntar    R1   Ataque    R2   Cargar y soltar    R3   Especial"
		}
	} else if f.Weapon.Slot == 1 {
		action := "Mantén y suelta"
		switch classes[f.Class].id {
		case "mage":
			action = "Bomba   ·   F  Llamas"
		case "ninja":
			action = "Tres estrellas   ·   F  Lluvia"
		case "battlebow":
			action = "Tensar y soltar"
		}
		own = "WASD  Mover    Flechas  Apuntar    Espacio  " + action + "    E  Arma    Mayús  Guardia"
		if prompts.row != 0 {
			own = "Sticks  Mover y apuntar    R1  " + strings.ReplaceAll(action, "F  ", "R2  ") + "    L2  Arma    L1  Guardia"
		}
	}
	second := "J2 en J1    IJKL  ·  U/O  ·  Intro  ·  N  ·  Mayús der.  ·  H  ·  M  ·  Y  ·  Punto    /    8 y 9  Apuntar"
	if state.Fighters[1].Chaos > 0 {
		second = "J2 en J1    IJKL   Mover    U/O y 8/9   Apuntar    Intro   Ataque    H   Cargar    Y   Especial"
	}
	if me == 1 {
		second = "Activa la ventana de J1 para jugar en un teclado o con dos mandos."
	}
	if prompts.row != 0 && me == 0 {
		second = "Mando 2 para J2    ·    X / cuadrado  Cambiar de clase antes del combate"
	}
	for i, label := range []string{own, second} {
		limit, tint := w-24, ink
		if i == 1 {
			limit, tint = w-112, dim
		}
		size := int32(14)
		for size > 11 && textWidth(label, size) > limit {
			size--
		}
		uiText(label, 12, h-54+25*int32(i), size, tint)
	}
	backPrompt.draw(float32(w-90), float32(h-32), 23, ink)
	uiText("Salir", w-59, h-29, 14, ink)
}

// A held actor follows the attacker's class-specific victim track. Keep
// the timing authoritative even when a window skips a rendered frame.
func poseDuelActor(g *geometry, f, other duelFighter, pos rl.Vector3, dt float32) {
	m := g.motion
	pose := movementState(f.Pose)
	yaw := pose.rollFacing(f.BodyYaw)
	m.poseYaw, m.hasPoseYaw = yaw, true
	slot := int(f.Weapon.Slot)
	if f.Chaos <= 0 && slot != g.weaponSlot {
		if pose == changingWeapon {
			g.beginWeaponChange(slot)
		} else {
			g.equip(slot)
		}
	}
	m.aiming, m.aimTravel, m.sprintBlend = f.Aiming, f.Travel, f.Sprint
	m.bowTension = f.Weapon.Held / bowDrawTime
	m.aimPitch = 0
	if m.aiming && m.stance != "Shuriken" {
		m.aimPitch = float64(f.Weapon.Pitch)
	}
	if f.Held != 0 {
		name := gripReaction(m, movementState(f.Held), classes[other.Class].id)
		m.aiming, m.aimPitch = false, 0
		if m.play.Name() == name || m.play.Select(name) {
			m.state, m.time = struckStanding, min(float64(f.HeldTime), m.play.LastFrameTime())
			m.sampleActor(g.model, dt, pos, yaw)
			g.sampleWeapon(dt, pos, yaw)
			return
		}
	}
	name := strings.TrimRight(string(f.Clip[:]), "\x00")
	if pose != defeated && name != "" && (m.play.Name() == name || m.play.Select(name)) {
		m.state, m.time = pose, float64(f.PoseTime)
		m.sampleActor(g.model, dt, pos, yaw)
	} else {
		m.update(g.model, dt, 1, pose, pos, yaw)
	}
	g.sampleWeapon(dt, pos, yaw)
}

// Only the focused window plays the event, once per snapshot transition.
func (b *effectBank) duelSounds(old, f duelFighter) {
	point := rl.Vector3Add(f.Pos, up)
	c := &classes[f.Class]
	if old.Armor > 0 && f.Armor == 0 && old.HP > f.HP {
		b.playAt("action/armorbroken", point)
	}
	if f.HP > 0 && old.HP > f.HP && old.HitLeft <= 0 {
		loss := int(old.HP - f.HP + old.Armor - f.Armor)
		b.emitClass(c.id, woundCue(loss), f.Chaos > 0, soundSource{pos: point})
	}
	if f.Effects.HealLeft > old.Effects.HealLeft {
		b.playAt("effects/itemget", point)
	}
	if f.HitLeft > old.HitLeft {
		cue := "action/hit02"
		if f.Blocked {
			cue = "action/hit_guard01"
		}
		b.playAt(cue, f.HitPoint)
	}
	move := movementState(f.Pose)
	if f.Effects.GroundLeft > old.Effects.GroundLeft && movementState(f.Effects.GroundMove) == projection {
		b.playAt("action/spinejut", f.Effects.Ground)
	}
	if f.Chaos > 0 && (f.Effects.TraceLeft > old.Effects.TraceLeft || f.Effects.Fire.visible() && !old.Effects.Fire.visible()) {
		cue := shotSounds[c.id]
		if c.id == "battlebow" && f.Effects.TraceCount > 1 {
			cue = "shootarrow_multi_chaos"
		}
		b.emitClass(c.id, cue, true, soundSource{pos: point})
		return
	}
	if f.Pose == old.Pose {
		return
	}
	cue := ""
	switch {
	case move == changingWeapon:
		cue = fmt.Sprintf("changeto_weapon%02d", f.Weapon.Slot+1)
	case move == drawingBow && c.id == "battlebow":
		cue = "range_draw"
	case move == chaosPrayer:
		b.playAt("effects/healing", point)
	case move == attacking && c.id == "mage":
		cue = "bombshoot"
	case f.Chaos > 0 && (move == attacking || move == castingFireBall):
		// The projectile event above fires at release, after wind-up.
		return
	case move == attacking || move == runningThrow || move == airThrow || move == fallingStars || move == castingFireBall:
		cue = shotSounds[c.id]
	case isCombo(move):
		cue = strings.TrimSuffix(strings.ToLower(comboClip(move)), "_r")
	case move == defending || move >= firstGuardStep:
		if movementState(old.Pose) != defending && movementState(old.Pose) < firstGuardStep {
			b.playAt(guardRaiseCue, point)
		}
	case move == rollFront || move == riseForward || move == riseRight || move == riseLeft:
		b.playAt("action/rollfront", point)
	case move == rollBack || move == riseBackward:
		b.playAt("action/rollback", point)
	case move == airborne:
		cue = "jump_voice"
	case move == jumpStrike:
		cue = "swing_jumping"
	case move == chargedStrike:
		cue = "swing_shoot"
	case move == guardSpecial || move == phoenix:
		cue = "swing_invincible"
	case move == thrust || move == thrustRight:
		cue = strings.ToLower(strikeClip(move))
	case move == projection:
		cue = "stab"
	case move == riseAttack:
		cue = "swing_rising"
	case move == defeated:
		cue = "death_voice"
	}
	if cue != "" {
		b.emitClass(c.id, cue, f.Chaos > 0, soundSource{pos: point})
	}
}

func (f *duelFighter) viewCast(bombs []bombFlight) mageCast {
	if classes[f.Class].id != "mage" {
		return mageCast{}
	}
	w := &f.Weapon
	v := w.Spell
	c := mageCast{charging: v.Charging, flying: v.Flying, last: v.Last, held: v.Held, age: v.Age, flash: v.Flash, fireWait: v.FireWait, fireTravel: v.Travel, fireStart: v.Origin, pos: v.Pos, velocity: v.Velocity, bombs: bombs}
	for i, flame := range v.Flames {
		c.flames[i] = fireFlame{pos: flame.Pos, active: flame.Active, flash: flame.Flash}
	}
	for _, p := range w.Shots[:min(int(w.Count), len(w.Shots))] {
		c.bombs = append(c.bombs, bombFlight{pos: p.Pos, velocity: p.Velocity, age: p.Age, held: p.Held, flash: p.Flash})
	}
	return c
}

func (s *scene) drawDuelMissiles(camera rl.Camera3D, f duelFighter) {
	g := s.actor
	if g.class.id == "mage" {
		return
	}
	w := &f.Weapon
	weapon := g.class.gear[1].clipPrefix
	for _, p := range w.Shots[:min(int(w.Count), len(w.Shots))] {
		if !p.Ended {
			s.drawFlyingWeapon(g.projectile, weapon, p.Pos, p.Velocity, p.Age)
		}
		trail := projectileTrail{weapon: weapon, pos: p.Pos, velocity: p.Velocity, age: p.Age, after: p.After}
		trail.draw(camera, s.lights, g.class.auraColor())
	}
}

func duelMeter(state duelSnapshot, i, me int, x, span int32, tint rl.Color) {
	f := state.Fighters[i]
	if f.Chaos > 0 {
		text := fmt.Sprintf("Caos    %.1f s", f.Chaos)
		uiText(text, x, 84, 14, gold)
		left := textWidth(text, 14) + 12
		rl.DrawRectangle(x+left, 90, span-left, 5, slate)
		rl.DrawRectangle(x+left, 90, int32(float32(span-left)*f.Chaos/chaosDuration), 5, gold)
		return
	}
	n := int(state.Beads[i])
	status := fmt.Sprintf("Caos   %g / %d", float32(n)/2, chaosPointCost)
	if n >= duelChaosCost {
		tint = gold
		key := "C"
		if me == 0 && i == 1 {
			key = "Coma"
		}
		if prompts.row != 0 {
			key = "Y / triángulo"
		}
		status = "Caos listo"
		if i == me || me == 0 {
			status += "   ·   " + key
		}
	}
	uiText(status, x, 84, 14, tint)
	for j := range chaosPointCost {
		left := x + span - 105 + int32(j)*21
		rl.DrawRectangle(left, 89, 17, 7, slate)
		rl.DrawRectangle(left, 89, int32(min(2, max(0, n-2*j))*17/2), 7, tint)
	}
}

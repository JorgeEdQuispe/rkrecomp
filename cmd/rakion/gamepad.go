package main

import (
	"log"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func logConnectedGamepads() {
	rl.PollInputEvents()
	for id := int32(0); id < 4; id++ {
		if rl.IsGamepadAvailable(id) {
			log.Printf("Mando %d: %s", id, rl.GetGamepadName(id))
		}
	}
}

// Rescale after the dead zone: near centre gives a slow step, and the
// diagonal reaches the same maximum speed as a cardinal direction.
func stickInput(x, y, deadZone float32) rl.Vector2 {
	v := rl.NewVector2(x, y)
	length := rl.Vector2Length(v)
	if length <= deadZone {
		return rl.Vector2{}
	}
	return rl.Vector2Scale(v, (min(1, length)-deadZone)/((1-deadZone)*length))
}

type padMotion struct {
	walk                  rl.Vector3
	look                  rl.Vector2
	dpad, sprintPressed   bool
	jumpPressed, jumpHeld bool
	guardHeld             bool
	leftTriggerPressed    bool
	primary, secondary    attackButton
}

// L2 with a direction rolls. In free arenas the neutral press is the
// existing duel shortcut. Training and missions never start an arena duel.
func (p padMotion) roll(g *geometry) bool {
	return p.leftTriggerPressed && (p.walk != (rl.Vector3{}) || g.inStage() || g.practiceFloor)
}

// movePlayer applies the stick magnitude once, including during aim and guard.
// Return its speed multiplier, with a continuous pace across the walk/jog boundary.
func (p padMotion) pace(classicLayout, sprinting bool) (speed float32, walking bool) {
	const walkSpeed, walkLimit = 1.5, .60
	top := float32(travelSpeed)
	if classicLayout {
		top = runSpeed
	}
	if p.dpad {
		return walkSpeed, true
	}
	if sprinting {
		return top * (runSpeed / travelSpeed), false
	}
	strength := min(1, rl.Vector3Length(p.walk))
	if strength <= walkLimit {
		return walkSpeed / walkLimit, true
	}
	t := (strength - walkLimit) / (1 - walkLimit)
	return (walkSpeed + t*(top-walkSpeed)) / strength, false
}

func (s *scene) travelInput(keys rl.Vector3, pad padMotion, shift bool) (rl.Vector3, float32, bool) {
	if keys != (rl.Vector3{}) || pad.walk == (rl.Vector3{}) {
		s.padSprinting = false
		speed := float32(travelSpeed)
		if s.controls == classic || shift {
			speed = runSpeed
		}
		return keys, s.classSpeed(speed), false
	}
	if pad.dpad {
		s.padSprinting = false
	} else if pad.sprintPressed {
		s.padSprinting = !s.padSprinting
	}
	speed, walking := pad.pace(s.controls == classic, s.padSprinting)
	return pad.walk, s.classSpeed(speed), walking
}

// A noisy stick near the activation point is one press. Rearm the double
// tap only after returning through the neutral band.
func (s *scene) padForwardPress(z float32) bool {
	wasHeld := s.padForwardHeld
	s.padForwardHeld = z < -.65 || wasHeld && z < -.25
	return s.padForwardHeld && !wasHeld
}

func connectedPad(preferred int) (int32, padMotion) {
	var available [4]bool
	var pads [4]padMotion
	for i := range available {
		id := int32(i)
		available[i] = rl.IsGamepadAvailable(id)
		if available[i] {
			pads[i] = readGamepadMotion(id)
		}
	}
	return selectPad(preferred, available, pads)
}
func gamepadMotion() padMotion {
	_, pad := connectedPad(activeInput.Slot)
	return pad
}

func readGamepadMotion(id int32) padMotion {
	sticks := activeInput.adjusted(readSticks(id))
	left, right := sticks.left, sticks.right
	var hat rl.Vector2
	if rl.IsGamepadButtonDown(id, rl.GamepadButtonLeftFaceLeft) {
		hat.X--
	}
	if rl.IsGamepadButtonDown(id, rl.GamepadButtonLeftFaceRight) {
		hat.X++
	}
	if rl.IsGamepadButtonDown(id, rl.GamepadButtonLeftFaceUp) {
		hat.Y--
	}
	if rl.IsGamepadButtonDown(id, rl.GamepadButtonLeftFaceDown) {
		hat.Y++
	}
	if hat != (rl.Vector2{}) {
		left = rl.Vector2Normalize(hat)
	}
	jump := rl.IsGamepadButtonPressed(id, rl.GamepadButtonRightFaceDown)
	jumpHeld := rl.IsGamepadButtonDown(id, rl.GamepadButtonRightFaceDown)
	guard := rl.IsGamepadButtonDown(id, rl.GamepadButtonLeftTrigger1)
	attack := gamepadAttackButton(id, rl.GamepadButtonRightTrigger1)
	alternate := gamepadAttackButton(id, rl.GamepadButtonRightTrigger2)
	return padMotion{
		walk: rl.NewVector3(left.X, 0, left.Y), look: right,
		dpad: hat != (rl.Vector2{}), sprintPressed: rl.IsGamepadButtonPressed(id, rl.GamepadButtonLeftThumb),
		jumpPressed: jump, jumpHeld: jumpHeld, guardHeld: guard,
		leftTriggerPressed: rl.IsGamepadButtonPressed(id, rl.GamepadButtonLeftTrigger2),
		primary:            attack, secondary: alternate,
	}
}

func gamepadAttackButton(id, button int32) attackButton {
	return attackButton{
		pressed:  rl.IsGamepadButtonPressed(id, button),
		held:     rl.IsGamepadButtonDown(id, button),
		released: rl.IsGamepadButtonReleased(id, button),
	}
}

// Optional SDL_GameControllerDB overrides, for hardware outside raylib's built-in mappings.
func loadGamepadMappings(dir string) {
	if dir == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(dir, "gamecontrollerdb.txt"))
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		log.Printf("Perfiles de mando: %v", err)
		return
	}
	if len(data) > 0 {
		rl.SetGamepadMappings(string(data))
	}
}

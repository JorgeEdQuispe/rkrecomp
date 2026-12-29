package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Percentages in the preferences file keep the old defaults readable and
// allow deliberate zero dead zones. Slot 0 follows the active controller.
type inputTuning struct {
	Slot        int  `json:"mando"`
	WalkZone    int  `json:"zona_movimiento"`
	LookZone    int  `json:"zona_camara"`
	StickSpeed  int  `json:"velocidad_stick"`
	MouseSpeed  int  `json:"velocidad_raton"`
	InvertStick bool `json:"invertir_stick_y"`
	InvertMouse bool `json:"invertir_raton_y"`
}

var standardInput = inputTuning{WalkZone: 22, LookZone: 16, StickSpeed: 100, MouseSpeed: 100}
var activeInput = standardInput

func (t inputTuning) checked() inputTuning {
	if t.Slot < 0 || t.Slot > 4 {
		t.Slot = 0
	}
	if t.WalkZone < 0 || t.WalkZone > 50 {
		t.WalkZone = standardInput.WalkZone
	}
	if t.LookZone < 0 || t.LookZone > 50 {
		t.LookZone = standardInput.LookZone
	}
	if t.StickSpeed < 25 || t.StickSpeed > 250 {
		t.StickSpeed = standardInput.StickSpeed
	}
	if t.MouseSpeed < 25 || t.MouseSpeed > 250 {
		t.MouseSpeed = standardInput.MouseSpeed
	}
	return t
}

type stickPair struct{ left, right rl.Vector2 }

func readSticks(id int32) stickPair {
	return stickPair{
		rl.NewVector2(rl.GetGamepadAxisMovement(id, rl.GamepadAxisLeftX), rl.GetGamepadAxisMovement(id, rl.GamepadAxisLeftY)),
		rl.NewVector2(rl.GetGamepadAxisMovement(id, rl.GamepadAxisRightX), rl.GetGamepadAxisMovement(id, rl.GamepadAxisRightY)),
	}
}

func (t inputTuning) adjusted(raw stickPair) stickPair {
	left, right := raw.left, raw.right
	left = stickInput(left.X, left.Y, float32(t.WalkZone)/100)
	right = stickInput(right.X, right.Y, float32(t.LookZone)/100)
	right = rl.Vector2Scale(right, float32(t.StickSpeed)/100)
	if t.InvertStick {
		right.Y = -right.Y
	}
	return stickPair{left, right}
}

func (t inputTuning) mouse(m rl.Vector2) rl.Vector2 {
	if t.InvertMouse {
		m.Y = -m.Y
	}
	return rl.Vector2Scale(m, float32(t.MouseSpeed)/100)
}

func (t *inputTuning) adjust(row, step int) {
	switch row {
	case 0:
		t.Slot = cycleIndex(t.Slot, step, 5)
	case 1:
		t.WalkZone = max(0, min(50, t.WalkZone+step))
	case 2:
		t.LookZone = max(0, min(50, t.LookZone+step))
	case 3:
		t.StickSpeed = max(25, min(250, t.StickSpeed+step*5))
	case 4:
		t.InvertStick = !t.InvertStick
	case 5:
		t.MouseSpeed = max(25, min(250, t.MouseSpeed+step*5))
	case 6:
		t.InvertMouse = !t.InvertMouse
	}
}

// A second controller must still be able to interrupt slight drift on
// the first. Keep all actions from a single pad in any given frame.
func (p padMotion) priority() int {
	switch {
	case p.primary.pressed || p.secondary.pressed || p.primary.released || p.secondary.released || p.jumpPressed || p.sprintPressed || p.leftTriggerPressed:
		return 4
	case p.primary.held || p.secondary.held || p.guardHeld || p.jumpHeld || p.dpad:
		return 3
	case rl.Vector3LengthSqr(p.walk) > .1 || rl.Vector2LengthSqr(p.look) > .1:
		return 2
	case p.walk != (rl.Vector3{}) || p.look != (rl.Vector2{}):
		return 1
	}
	return 0
}

func selectPad(preferred int, available [4]bool, pads [4]padMotion) (int32, padMotion) {
	best, score := -1, -1
	for i, ok := range available {
		if !ok {
			continue
		}
		if i+1 == preferred {
			return int32(i), pads[i]
		}
		if v := pads[i].priority(); v > score {
			best, score = i, v
		}
	}
	if best < 0 {
		return -1, padMotion{}
	}
	return int32(best), pads[best]
}

// Measure idle noise for two seconds. Discard the entire sample if the pad
// is moved too far, unplugged or replaced. Never save a partial calibration.
type stickCalibration struct {
	slot    int32
	name    string
	elapsed float32
	peak    [2]float32
	count   int
}

func (c *stickCalibration) observe(dt float32, slot int32, name string, raw stickPair, t *inputTuning) (bool, string) {
	if c.slot != slot || c.name != name || slot < 0 {
		return true, "Mando desconectado. Se conservaron los ajustes."
	}
	for i, v := range []rl.Vector2{raw.left, raw.right} {
		radius := rl.Vector2Length(v)
		if !(radius <= .4) {
			return true, "Exceso de movimiento. Suelta los sticks e inténtalo de nuevo."
		}
		c.peak[i] = max(c.peak[i], radius)
	}
	c.elapsed += max(0, min(dt, .1))
	c.count++
	if c.elapsed < 2 || c.count < 20 {
		return false, ""
	}
	zone := func(v float32) int { return max(8, min(50, int(math.Ceil(float64(v*100)))+4)) }
	t.WalkZone, t.LookZone = zone(c.peak[0]), zone(c.peak[1])
	return true, fmt.Sprintf("Calibración terminada. Movimiento %d %% y cámara %d %%.", t.WalkZone, t.LookZone)
}

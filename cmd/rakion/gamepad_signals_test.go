package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// raylib's automation event IDs are defined in rcore.c but not exported by
// the Go binding. Play them only in this process, between hardware polls.
// We can exercise the gamepad readers, not the USB/Bluetooth driver.
const (
	eventPadConnected = 9 + iota
	eventPadDisconnected
	eventPadButtonUp
	eventPadButtonDown
	eventPadAxis
)

func sendPad(kind uint32, slot, code, value int32) {
	rl.PlayAutomationEvent(rl.AutomationEvent{Type: kind, Params: [4]int32{slot, code, value}})
}

func sendPadButton(slot, button int32, active bool) {
	k := uint32(eventPadButtonUp)
	if active {
		k = eventPadButtonDown
	}
	sendPad(k, slot, button, 0)
}

func playPadFrame(slot int32, raw stickPair, input padMotion) {
	for i, x := range [...]float32{raw.left.X, raw.left.Y, raw.right.X, raw.right.Y} {
		sendPad(eventPadAxis, slot, int32(i), int32(x*32768))
	}
	sendPadButton(slot, rl.GamepadButtonLeftThumb, input.sprintPressed)
	sendPadButton(slot, rl.GamepadButtonRightFaceDown, input.jumpPressed)
	sendPadButton(slot, rl.GamepadButtonLeftTrigger1, input.guardHeld)
	sendPadButton(slot, rl.GamepadButtonRightTrigger1, input.primary.pressed)
}

func initSignalScene(t *testing.T, s *scene) {
	t.Helper()
	initCageScene(t, s)
	old := activeInput
	activeInput = standardInput
	rl.SetTraceLogLevel(rl.LogWarning)
	disconnect := func() {
		for slot := int32(0); slot < 4; slot++ {
			playPadFrame(slot, stickPair{}, padMotion{})
			sendPad(eventPadDisconnected, slot, 0, 0)
		}
	}
	disconnect()
	t.Cleanup(func() {
		disconnect()
		activeInput = old
		rl.SetTraceLogLevel(rl.LogInfo)
	})
}

func TestV292PadSignals(t *testing.T) {
	var s scene
	initSignalScene(t, &s)
	g := gallery{mode: modeOptions{lesson: practiceFree, targets: practiceTargets()}}
	if err := g.enterLesson(&s); err != nil {
		t.Fatal(err)
	}
	s.mouseLook = true
	total := 0
	for slot := int32(0); slot < 4; slot++ {
		sendPad(eventPadConnected, slot, 0, 0)
		if !rl.IsGamepadAvailable(slot) {
			t.Fatal("absent", slot)
		}
		for _, layout := range []controls{modern, classic} {
			s.controls = layout
			for i := range classes {
				if err := s.selectClass(i); err != nil {
					t.Fatal(err)
				}
				for _, fps := range []int{30, 60, 120} {
					for _, tune := range []inputTuning{standardInput, {WalkZone: 50, LookZone: 50, StickSpeed: 25, MouseSpeed: 100}} {
						activeInput = tune
						testPadActions(t, &s, slot, i, fps)
						total += 8
					}
				}
			}
		}
		sendPad(eventPadDisconnected, slot, 0, 0)
		t.Logf("slot %d, cumulative checks %d", slot, total)
	}
	if total != 1920 {
		t.Fatal(total)
	}
}

// Only the raw axes and button taps go to raylib. The trial has to read the
// resulting movement using its normal device path, with demo mode off.
func testPadActions(t *testing.T, s *scene, slot int32, index, fps int) {
	t.Helper()
	s.actor.equip(1)
	s.startPadTrial()
	r := s.checkingPad()
	for tick := 0; tick < fps*13 && r.step < len(padTasks); tick++ {
		raw, pad := r.example(s)
		playPadFrame(slot, raw, pad)
		s.updatePadTrial(r, 1/float32(fps))
		if r.slot != slot || r.demo {
			t.Fatalf("wrong pad %d/%d or demo %t", r.slot, slot, r.demo)
		}
	}
	if r.step < len(padTasks) || r.scores[0][index] != 8 || r.scores[1][index] != 0 {
		t.Fatalf("%d %s %s %dHz %+v, stalled at step %d at %.2fs %+v / %+v", slot, classes[index].id, s.controls, fps, activeInput, r.step, r.elapsed, r.raw, r.input)
	}

	s.endPadTrial()
	if s.actor.weaponSlot != 1 {
		t.Fatal("lost weapon")
	}
	playPadFrame(slot, stickPair{}, padMotion{})
}

func TestV292SoloPadShortcuts(t *testing.T) {
	var s scene
	initSignalScene(t, &s)
	for id := int32(0); id < 4; id++ {
		sendPad(eventPadConnected, id, 0, 0)
	}
	// Check field shortcuts independently of desktop window focus. The
	// physical keyboard and shared menus remain available on every slot.
	for id := int32(0); id < 4; id++ {
		for _, button := range []int32{rl.GamepadButtonRightFaceLeft, rl.GamepadButtonRightFaceUp,
			rl.GamepadButtonRightFaceRight, rl.GamepadButtonMiddleLeft, rl.GamepadButtonRightThumb} {
			sendPadButton(id, button, true)
			for slot := 0; slot <= 4; slot++ {
				activeInput.Slot = slot
				want := slot == 0 || int(id)+1 == slot
				if s.hostPadPressed(button) != want || !padPressed(button) {
					t.Fatalf("selection %d, pad %d, button %d: wrong owner", slot, id+1, button)
				}
			}
			sendPadButton(id, button, false)
		}
	}
	activeInput.Slot = 4
	sendPadButton(0, rl.GamepadButtonRightFaceLeft, true)
	sendPadButton(0, rl.GamepadButtonRightFaceDown, true)
	for _, available := range []bool{true, false, true} {
		if available {
			sendPad(eventPadConnected, 3, 0, 0)
		} else {
			sendPad(eventPadDisconnected, 3, 0, 0)
		}
		if s.hostPadPressed(rl.GamepadButtonRightFaceLeft) == available || gamepadMotion().jumpPressed == available {
			t.Fatalf("motion and shortcuts should fall back together, preferred pad available=%t", available)
		}
	}
	sendPadButton(0, rl.GamepadButtonRightFaceLeft, false)
}

// Prefer port 4 for J1. J1 blocks, J2 jumps, J3 moves and turns, J4 strikes.
// Arena seats are in a different order from the controller and stage slots.
func TestV292SplitSignals(t *testing.T) {
	var s scene
	initSignalScene(t, &s)
	activeInput.Slot = 4
	for id := int32(0); id < 4; id++ {
		sendPad(eventPadConnected, id, 0, 0)
	}
	for _, party := range []bool{false, true} {
		if party {
			if err := s.enterParty(19, partyLineup{count: 4, classes: [4]int{0, 1, 2, 3}}); err != nil {
				t.Fatal(err)
			}
		} else {
			var lineup botLineup
			for i, seat := range []int{3, 1, 2} {
				lineup[seat] = botSlot{classNumber: i + 2, cell: 1}
				lineup.toggleLocal(seat, 6)
			}
			if err := s.startConfiguredBattle(0, teamBattle, 6, lineup); err != nil {
				t.Fatal(err)
			}
		}
		s.mouseLook = true
		if s.localCount() != 4 || s.localPads() != [4]int32{3, 0, 1, 2} {
			t.Fatal("devices", s.localPads())
		}
		for slot := int32(0); slot < 4; slot++ {
			sendPadButton(slot, rl.GamepadButtonRightFaceLeft, true)
			if s.hostPadPressed(rl.GamepadButtonRightFaceLeft) != (slot == 3) {
				t.Fatal("guest summon triggered host weapon swap", party, slot)
			}
			sendPadButton(slot, rl.GamepadButtonRightFaceLeft, false)
		}
		neutral := func() {
			for id := int32(0); id < 4; id++ {
				playPadFrame(id, stickPair{}, padMotion{})
			}
		}
		neutral()
		advance := func() {
			pad := s.localInputs()
			s.stepPlayer(1.0/60, rl.Vector3{}, pad, nil, pad.jumpPressed, false)
			s.followCamera(1.0 / 60)
		}
		for range 16 {
			advance()
		}
		var pos [4]rl.Vector3
		var yaw [4]float64
		for i := range 4 {
			pos[i], yaw[i] = s.localView(i).pos, s.localView(i).yaw
		}
		sendPadButton(3, rl.GamepadButtonLeftTrigger1, true)
		sendPadButton(0, rl.GamepadButtonRightFaceDown, true)
		sendPad(eventPadAxis, 1, rl.GamepadAxisLeftY, -32768)
		sendPad(eventPadAxis, 1, rl.GamepadAxisRightX, 23000)
		sendPadButton(2, rl.GamepadButtonRightTrigger1, true)
		advance()
		sendPadButton(0, rl.GamepadButtonRightFaceDown, false)
		sendPadButton(2, rl.GamepadButtonRightTrigger1, false)
		for range 9 {
			advance()
		}
		for i := range 4 {
			b := s.localView(i)
			moved := floorDistance(b.pos, pos[i])
			turn := b.yaw - yaw[i]
			combo := isCombo(b.level.duel.playerAttack)
			if b.guarding != (i == 0) || b.jumping != (i == 1) || combo != (i == 3) ||
				(turn != 0) != (i == 2) || (moved > .5) != (i == 2) {
				t.Errorf("party=%t J%d, moved %.3f turned %.3f guard=%t jump=%t combo=%t", party, i+1, moved, turn, b.guarding, b.jumping, combo)
			}
		}
		neutral()
	}

	sendPad(eventPadDisconnected, 3, 0, 0)
	if ids := s.localPads(); ids != [4]int32{-1, 0, 1, 2} {
		t.Fatalf("lost seat after J1 disconnect: %v", ids)
	}
	sendPad(eventPadConnected, 3, 0, 0)
	if ids := s.localPads(); ids != [4]int32{3, 0, 1, 2} {
		t.Fatalf("lost preferred controller after reconnect: %v", ids)
	}
}

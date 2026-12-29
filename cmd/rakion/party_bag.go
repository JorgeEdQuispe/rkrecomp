package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A keyboard request belongs to the current IJKL seat. A controller
// request stays with that pad until the panel closes, even if a different
// player presses their jump/attack button while the field pauses.
type bagRequest struct {
	seat int
	pad  int32 // -1 for shared keyboard and mouse
}

func (s *scene) requestedBag() bagRequest {
	none := bagRequest{seat: -1, pad: -1}
	if !s.level.inStage() || s.guide != nil {
		return none
	}
	key := int32(rl.KeyI)
	if s.splitRound() != nil {
		key = rl.KeyBackspace
	}
	if m := s.level.waves; m != nil && m.party != nil {
		p := m.party
		if rl.IsKeyPressed(key) {
			return bagRequest{0, -1}
		}
		if rl.IsKeyPressed(rl.KeyZero) {
			return bagRequest{p.keyboard, -1}
		}
		if rl.IsWindowFocused() {
			ids := s.localPads()
			for i := range p.seats {
				id := ids[i]
				if id >= 0 && rl.IsGamepadButtonPressed(id, rl.GamepadButtonMiddleLeft) && (i == 0 || rl.IsGamepadButtonDown(id, rl.GamepadButtonLeftTrigger1)) {
					return bagRequest{i, id}
				}
			}
		}
	} else if s.hostPress(key, rl.GamepadButtonMiddleLeft) {
		return bagRequest{0, -1}
	}
	return none
}

func (s *scene) anonymousSeat() bool {
	if s.level == nil || s.level.waves == nil {
		return false
	}
	m := s.level.waves
	return m.party != nil && m.seat > 0 && (m.party.lineup.profiles[m.seat] == 0 || s.progressDir == "")
}

func (m *supplyMenu) openBag(host *scene, req bagRequest) error {
	b := host.localView(req.seat)
	err := m.open(b, false)
	if w := b.level.waves; w != nil && w.party != nil {
		m.local, m.opening, m.owner = true, true, req
		label := host.players.seatName(w.party.lineup.profiles[req.seat])
		if req.seat == 0 {
			label = "Principal"
			if host.players != nil {
				label = host.players.seatName(host.players.active + 1)
			}
		}
		m.player = fmt.Sprintf("J%d    ·    %s", req.seat+1, label)
	}
	return err
}

func (m *supplyMenu) padOnly() bool { return m.local && m.owner.pad >= 0 }

func (m *supplyMenu) press(key, button int32) bool {
	if !m.local {
		return menuPress(key, button)
	}
	if m.opening {
		return false
	}
	if !m.padOnly() {
		return rl.IsKeyPressed(key)
	}
	// Even a disconnected pad must not trap the other players in a menu.
	if key == rl.KeyEscape && rl.IsKeyPressed(key) {
		return true
	}
	return rl.IsWindowFocused() && rl.IsGamepadAvailable(m.owner.pad) && rl.IsGamepadButtonPressed(m.owner.pad, button)
}

func (m *supplyMenu) cell(w *waveRun, i int) rkassets.StageSpawn {
	if m.owner.seat > 0 {
		return w.party.seats[m.owner.seat].cell
	}
	return w.data.Cells[i]
}

func (m *supplyMenu) drink(host *scene) string {
	b := host.localView(m.owner.seat)
	return b.usePotion(rkassets.Potions()[m.item])
}

func (m *supplyMenu) summon(host *scene) (string, error) {
	if m.owner.seat == 0 {
		return host.level.waves.summon(host, m.action+1)
	}
	b := host.localView(m.owner.seat)
	return b.level.waves.guestSummon(b), nil
}

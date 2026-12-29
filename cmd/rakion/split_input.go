package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (s *scene) toggleLocalMap(mode *mapMode) bool {
	split := s.splitRound()
	index := 0
	if split != nil {
		for j, key := range [...]int32{rl.KeyF8, rl.KeyF7, rl.KeyF6} {
			if j+1 < s.localCount() && rl.IsKeyPressed(key) {
				index = j + 1
			}
		}
	}
	if index == 0 && !s.hostPress(rl.KeyTab, rl.GamepadButtonRightThumb) {
		return false
	}
	if split == nil || *mode != tacticalMap || index == split.mapSeat {
		*mode = (*mode + 1) % 3
	}
	if split != nil {
		split.mapSeat = index
	}
	return true
}

// Give pads to players without keyboard controls first. When enough are
// connected, J1 gets the preferred device and J2 still accepts IJKL.
func localPadIDs(connected [4]bool, preferred, count int) [4]int32 {
	ids := [4]int32{-1, -1, -1, -1}
	available := 0
	for _, ok := range connected {
		if ok {
			available++
		}
	}
	first := min(2, max(0, count-available))
	for i := first; i < count && i < len(ids); i++ {
		ids[i] = duelPadID(connected, preferred, i-first)
	}
	return ids
}

func (s *scene) localPads() [4]int32 {
	var connected [4]bool
	for i := range connected {
		connected[i] = rl.IsGamepadAvailable(int32(i))
	}
	return localPadIDs(connected, activeInput.Slot, s.localCount())
}

func keyboardSeat(old, count int, devices [4]int32, next bool) int {
	if !next && devices[old] < 0 {
		return old
	}
	for step := 1; step < count; step++ {
		i := 1 + (old+step-1)%(count-1)
		if devices[i] < 0 {
			return i
		}
	}
	return old
}

func (b *scene) releaseKeyboard() {
	b.level.duel.cancelDraw()
	b.level.duel.chargeTime = 0
	b.level.duel.chord = chordTiming{}
	b.level.cast.charging = noSpell
}

func (p *stageParty) selectKeyboard(next bool) {
	old := p.keyboard
	p.keyboard = keyboardSeat(old, len(p.seats), p.devices, next)
	if old != p.keyboard {
		p.seats[old].body.releaseKeyboard()
	}
}

func (a *arenaBattle) selectKeyboard(next bool) {
	old := a.keyboard
	a.keyboard = keyboardSeat(old, 1+len(a.guests), a.devices, next)
	if old != a.keyboard {
		a.players[a.guests[old-1].seat].body.releaseKeyboard()
	}
}

func (s *scene) localInputs() padMotion {
	ids := s.localPads()
	var pad padMotion
	if ids[0] >= 0 && s.mouseLook {
		pad = readGamepadMotion(ids[0])
	}
	w, h := rl.GetScreenWidth()/2, rl.GetScreenHeight()
	n := s.localCount()
	if n > 2 {
		h /= 2
	}
	aspect := float32(w) / float32(max(1, h))
	m := s.level.waves
	next := rl.IsKeyPressed(rl.KeyF5)
	if p := m.party; p != nil {
		p.devices = ids
		p.selectKeyboard(next)
		for i := 1; i < n; i++ {
			p.seats[i].controls.read(ids[i], p.keyboard == i, aspect)
		}
	} else {
		a := m.battle
		a.devices = ids
		a.selectKeyboard(next)
		for j, g := range a.guests {
			g.read(ids[j+1], a.keyboard == j+1, aspect)
		}
	}
	return pad
}

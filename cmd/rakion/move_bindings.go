package main

import (
	"fmt"
	"strings"
)

// The move list describes combat in this window. A shared keyboard and a
// guest controller both have different bindings from the host's.
type moveBindings struct {
	primary, secondary, guard, grip, swap, chaos string
	jump, roll, run, walk, forward, back         string
	device                                       int
	guest                                        bool
}

func combatBindings(device int, guest bool) moveBindings {
	if device == 0 {
		if guest {
			return moveBindings{primary: "Intro", secondary: "H", guard: "Mayús der.", grip: "Y", swap: "Punto", chaos: "Coma",
				jump: "N", roll: "M", run: "Ctrl der.", walk: "IJKL", forward: "I", back: "K", guest: true}
		}
		return moveBindings{primary: "Izq.", secondary: "Der.", guard: "E", grip: "X", swap: "Q", chaos: "C",
			jump: "Espacio", roll: "B", run: "Mayús", walk: "WASD", forward: "W", back: "S"}
	}
	f := faceLabels(device)
	b := moveBindings{device: device, guest: guest, primary: "R1", secondary: "R2", guard: "L1", swap: f[2], chaos: f[3],
		jump: f[0], roll: "L2", run: "L3", walk: "Stick izquierdo", forward: "Avance", back: "el stick atrás"}
	if device == 1 {
		b.primary, b.secondary, b.guard, b.roll = "RB", "RT", "LB", "LT"
	}
	if guest {
		b.swap, b.grip, b.roll, b.run = b.roll, "R3", "L3", "Select"
	}
	return b
}

func (b moveBindings) attacks(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "R1", b.primary), "R2", b.secondary)
}

func (b moveBindings) hint() string {
	if b.device == 0 && !b.guest {
		return "Ratón    ·    Izq.  Atacar     Der.  Cargar"
	}
	return fmt.Sprintf("%s   Atacar     ·     %s   Cargar", b.primary, b.secondary)
}

// IJKL can be reassigned with F5. Pick that seat's class on entry and
// when changing sides. The other class tabs remain freely selectable.
func (s *scene) moveListClass() int {
	b := s
	if split := s.splitRound(); split != nil && split.guestHelp {
		m := s.level.waves
		if m.party != nil {
			b = s.localView(m.party.keyboard)
		} else {
			b = s.localView(m.battle.keyboard)
		}
	}
	if b == nil || b.actor == nil {
		return 0
	}
	return max(0, b.classIndex())
}

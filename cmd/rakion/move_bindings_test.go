package main

import "testing"

func TestMoveBindings(t *testing.T) {
	for _, q := range []struct {
		device                                           int
		guest                                            bool
		combo, swap, grip, run, roll, guard, jump, chaos string
	}{
		{0, false, "Izq. + Der.", "Q", "X", "Mayús", "B", "E", "Espacio", "C"},
		{0, true, "Intro + H", "Punto", "Y", "Ctrl der.", "M", "Mayús der.", "N", "Coma"},
		{1, false, "RB + RT", "X", "", "L3", "LT", "LB", "A", "Y"},
		{1, true, "RB + RT", "LT", "R3", "Select", "L3", "LB", "A", "Y"},
		{2, false, "R1 + R2", "Cuadrado", "", "L3", "L2", "L1", "Equis", "Triángulo"},
		{2, true, "R1 + R2", "L2", "R3", "Select", "L3", "L1", "Equis", "Triángulo"},
		{3, false, "R1 + R2", "Izquierdo", "", "L3", "L2", "L1", "Inferior", "Superior"},
		{3, true, "R1 + R2", "L2", "R3", "Select", "L3", "L1", "Inferior", "Superior"},
	} {
		b := combatBindings(q.device, q.guest)
		if b.attacks("R1 + R2") != q.combo || b.swap != q.swap || b.grip != q.grip || b.run != q.run || b.roll != q.roll || b.guard != q.guard || b.jump != q.jump || b.chaos != q.chaos {
			t.Errorf("device %d, guest %v: %+v", q.device, q.guest, b)
		}
	}
}

func TestMoveListKeyboardSeat(t *testing.T) {
	s := scene{actor: &geometry{class: &classes[2]}}
	if s.moveListClass() != 2 {
		t.Fatal("wrong solo class")
	}
	g1 := &scene{actor: &geometry{class: &classes[4]}}
	g2 := &scene{actor: &geometry{class: &classes[1]}}
	a := &arenaBattle{
		guests: []*splitArena{{seat: 3}, {seat: 1}}, keyboard: 1,
		players: []battlePlayer{{body: &s}, {body: g2}, {}, {body: g1}},
	}
	m := &waveRun{battle: a}
	s.level = &geometry{waves: m}
	if s.moveListClass() != 2 {
		t.Fatal("wrong host class")
	}
	s.splitRound().guestHelp = true
	if s.moveListClass() != 4 {
		t.Fatal("wrong arena guest")
	}
	a.keyboard = 2
	if s.moveListClass() != 1 {
		t.Fatal("ignored reassignment")
	}
	m.battle = nil
	m.party = &stageParty{seats: []stageSeat{{body: &s}, {body: g2}, {body: g1}}, keyboard: 2}
	s.splitRound().guestHelp = true
	if s.moveListClass() != 4 {
		t.Fatal("wrong campaign guest")
	}
	s.splitRound().guestHelp = false
	if s.moveListClass() != 2 {
		t.Fatal("wrong campaign host")
	}
}

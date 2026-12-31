package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestLocalArenaLineup(t *testing.T) {
	var l botLineup
	l[1] = botSlot{classNumber: 3, difficulty: trainingBot, cell: 2}
	before := l
	for j, seat := range []int{5, 1, 2} {
		l.toggleLocal(seat, 10)
		l[seat].profile = j + 2
	}
	if !slices.Equal(l.guests(10), []int{5, 1, 2}) || !slices.Equal(l.guests(4), []int{1, 2}) || !slices.Equal(l.usedProfiles(10, 1), []int{2, 4}) {
		t.Fatal("incorrect screen order", l)
	}
	for seat, want := range []int{1, 3, 4, 0, 0, 2, 0, 0, 0, 0} {
		if got := l.seatNumber(seat, 10); got != want {
			t.Fatal("screen", seat, got, want)
		}
	}
	full := l
	for _, seat := range []int{0, 3, 8, 10, -1} {
		l.toggleLocal(seat, 10)
		if l != full {
			t.Fatal("accepted a fifth or invalid seat", seat)
		}
	}
	l.toggleLocal(1, 10)
	if l[1] != before[1] || l.seatNumber(2, 10) != 3 || l[2].profile != 4 {
		t.Fatal("return to bot", l)
	}
	l.toggleLocal(3, 4)
	if !slices.Equal(l.guests(10), []int{2, 3}) || l[5] != before[5] {
		t.Fatal("out of range profile restored", l)
	}
	l.toggleGuest(1)
	if !slices.Equal(l.guests(10), []int{1}) || len(l.usedProfiles(10, 0)) != 0 {
		t.Fatal("exclusive assignment", l)
	}
}

func TestLocalArenaDevices(t *testing.T) {
	for count := 2; count <= 4; count++ {
		for mask := 0; mask < 16; mask++ {
			var present [4]bool
			n := 0
			for i := range present {
				present[i] = mask&(1<<i) != 0
				if present[i] {
					n++
				}
			}
			for pref := 0; pref <= 4; pref++ {
				ids := localPadIDs(present, pref, count)
				for old := 1; old < count; old++ {
					first := keyboardSeat(old, count, ids, false)
					if first < 1 || first >= count || ids[old] < 0 && old != first || n < count-1 && ids[first] >= 0 {
						t.Fatal("lost keyboard", count, ids, old, first)
					}
					seen := map[int]bool{}
					cur := first
					for range max(1, count-1-n) {
						if seen[cur] || cur == 0 || cur >= count || n < count-1 && ids[cur] >= 0 {
							t.Fatal("bad keyboard cycle", ids, first, cur)
						}
						seen[cur] = true
						cur = keyboardSeat(cur, count, ids, true)
					}
					if first != cur {
						t.Fatal("F5 cycle did not close", ids, first, cur)
					}
				}
			}
		}
	}
}

func TestV292FourSeatArena(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	s.controls = modern
	p, err := readLocalPlayers(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.players = &p
	if err := s.loadPlayerSlots(p.directory(p.active)); err != nil {
		t.Fatal(err)
	}
	const dt = float32(1.0 / 60)
	var lineup botLineup
	seats := [4]int{0, 3, 1, 2}
	for i, seat := range seats {
		if i == 0 {
			continue
		}
		lineup[seat] = botSlot{classNumber: i + 1, cell: 1}
		lineup.toggleLocal(seat, 6)
		lineup[seat].profile = i + 1
	}
	for _, number := range []int{1, 2, 7} {
		before := s.level
		bad := lineup
		bad[2].profile = number
		if err := s.startConfiguredBattle(0, teamBattle, 6, bad); err == nil || s.level != before {
			t.Fatal("invalid profile changed level", number, err)
		}
	}
	bad := lineup
	bad[4].guest = true
	if err := s.startConfiguredBattle(0, teamBattle, 6, bad); err == nil {
		t.Fatal("accepted fifth player")
	}
	if err := s.startBattleRound(0, teamBattle, 6, lineup, battleSeries{total: 2}); err != nil {
		t.Fatal(err)
	}
	s.mouseLook = true
	m := s.level.waves
	a := m.battle
	if s.localCount() != 4 || len(a.guests) != 3 {
		t.Fatal("guests", len(a.guests))
	}
	var origins [4]rl.Vector3
	var yaws [4]float64
	for i, seat := range seats {
		b := s.localView(i)
		if b != a.players[seat].body || b.level.waves.localNumber() != i+1 || b.progressDir != p.directory(i) {
			t.Fatal("crossed profile", seat, b.progressDir)
		}
		if i > 0 {
			g := a.guests[i-1]
			if b.splitRound() != g || b.level.waves.guest() != g || g.seat != seat || b.actor.class != &classes[i] {
				t.Fatal("guest controls", i)
			}
			g.aspect = 760.0 / 520
		}
		origins[i], yaws[i] = b.pos, b.yaw
	}
	step := func(n int) {
		for range n {
			s.stepPlayer(dt, rl.Vector3{}, padMotion{}, nil, false, false)
			s.followCamera(dt)
		}
	}
	step(20)
	for i := range seats {
		b := s.localView(i)
		if b.pos != origins[i] || b.yaw != yaws[i] || b.level.waves.elapsed != m.elapsed || b.level.waves.cp != 800 {
			t.Fatal("unrequested movement", i, b.pos, b.yaw)
		}
	}
	b2, b3, b4 := s.localView(1), s.localView(2), s.localView(3)
	b2.level.duel.chargeTime = 1
	a.selectKeyboard(true)
	if a.keyboard != 2 || b2.level.duel.chargeTime != 0 {
		t.Fatal("keyboard transfer left a charged attack")
	}
	a.guests[0].keys = duelControls{Jump: true}
	a.guests[1].keys = duelControls{Turn: 1, Forward: 1}
	a.guests[2].summon = true
	step(1)
	a.guests[0].keys = duelControls{}
	a.guests[2].summon = false
	step(15)
	if !b2.jumping || b3.jumping || b4.jumping || s.jumping || b3.yaw == yaws[2] || floorDistance(origins[2], b3.pos) < .2 || b4.yaw != yaws[3] || b4.pos != origins[3] || s.pos != origins[0] {
		t.Fatal("mixed movement", b2.jumping, b3.pos, b3.yaw, b4.pos, s.pos)
	}
	if c := b4.level.waves.activeCell(1); c == nil || c.cellOwner != seats[3] || b4.level.waves.cp != 800-a.cells[0].SummonCP || m.cp != 800 || b2.level.waves.cp != 800 || b3.level.waves.cp != 800 {
		t.Fatal("wrong payer for J4 summon", a.guests[2].message)
	}
	for i, seat := range seats {
		a.players[seat].damage = 100 + i
		a.players[seat].kills = i
		a.players[seat].assists = 3 - i
	}
	a.finish(0, "test")
	blocked := filepath.Join(b3.progressDir, "arena")
	if err := os.MkdirAll(b3.progressDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocked, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.saveRound(&s); err == nil || a.saved || a.receipts != (localReceipts{true, true, false, true}) {
		t.Fatal("partial round", err, a.receipts)
	}
	if err := os.Rename(blocked, blocked+".bak"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := a.saveRound(&s); err != nil || !a.saved {
			t.Fatal(err)
		}
	}
	if err := s.restartRun(); err != nil {
		t.Fatal(err)
	}
	next := s.level.waves.battle
	if next == a || next.roundNumber() != 2 || s.localCount() != 4 || next.lineup != lineup {
		t.Fatal("lost seats next round")
	}
	for i, seat := range seats {
		b := s.localView(i)
		h, err := readBattleHistory(b.progressDir, withRounds)
		if err != nil || b.progressDir != p.directory(i) || h.total.rounds != 1 || len(h.recent) != 1 {
			t.Fatal("history", i, h.total, err)
		}
		r := h.recent[0]
		if r.Kills != i || r.Assists == nil || *r.Assists != 3-i || r.Damage != 100+i || r.Round != 1 || r.Total != 2 || (r.Result == "victoria") != (seat%2 == 0) || r.Class != b.actor.class.id {
			t.Fatal("wrong receipt", seat, r)
		}
	}
}

func TestLocalArenaRings(t *testing.T) {
	a := testBattle(golemBattle)
	for viewer, p := range a.players {
		for seat, q := range a.players {
			if (a.ringColor(seat, viewer) == rl.SkyBlue) != (q.team == p.team) {
				t.Fatal("wrong ally color", seat, viewer)
			}
			a.carrier = seat
			if a.ringColor(seat, viewer) != gold {
				t.Fatal("carrier", seat, viewer)
			}
			a.carrier = -1
		}
	}
}

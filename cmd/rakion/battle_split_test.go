package main

import (
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestBattleSecondSeat(t *testing.T) {
	var slots botLineup
	slots[2] = botSlot{lead: true, classNumber: 2, difficulty: trainingBot, cell: 4}
	before := slots
	slots.toggleGuest(2)
	if slots.guestSeat(2) != 0 || slots.guestSeat(6) != 2 || !slots[2].guest {
		t.Fatal("seat exceeds capacity or missing")
	}
	slots.toggleGuest(3)
	if slots[2] != before[2] || slots.guestSeat(4) != 3 {
		t.Fatal("moving guest damaged previous slot")
	}
	slots.toggleGuest(3)
	if slots != before {
		t.Fatal("return to AI")
	}
	a := testBattle(teamBattle)
	a.players = a.players[:4]
	a.lineup.toggleGuest(2)
	if a.canOrder() || a.issueOrder("/juntos") != "" {
		t.Fatal("local partner is not a bot")
	}
	a.lineup.toggleGuest(1)
	if !a.canOrder() {
		t.Fatal("AI partner ignored")
	}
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
			ids := localPadIDs(present, pref, 2)
			j1, j2 := ids[0], ids[1]
			if (n > 0) != (j2 >= 0) || (n > 1) != (j1 >= 0) || j1 >= 0 && (j1 == j2 || !present[j1]) || j2 >= 0 && !present[j2] {
				t.Fatal("pads", mask, pref, j1, j2)
			}
			if pref > 0 && present[pref-1] && n >= 2 && int(j1) != pref-1 {
				t.Fatal("preferred device not used", mask, pref)
			}
		}
	}
	for _, w := range []int32{640, 761, 1024, 1920, 3841} {
		r := splitViews(w, 521)
		if r[0].Width != r[1].Width || r[0].X != 0 || r[1].X < r[0].Width || r[1].X+r[1].Width != float32(w) {
			t.Fatal(w, r)
		}
	}
}

func TestBattleGuestGoal(t *testing.T) {
	a := testBattle(golemBattle)
	for seat := range a.players {
		if a.mapGoal(seat) != &a.field.enemies[a.gold] {
			t.Fatal("missing golden golem")
		}
		for carrier := range a.players {
			a.carrier = carrier
			want := a.avatar(carrier)
			if seat == carrier {
				want = &a.field.enemies[a.masters[1-a.players[seat].team]]
			}
			if a.mapGoal(seat) != want {
				t.Fatal("wrong goal", seat, carrier)
			}
		}
		a.carrier = -1
	}
	a.openMasters = true
	for seat, p := range a.players {
		if a.mapGoal(seat) != &a.field.enemies[a.masters[1-p.team]] {
			t.Fatal("final push", seat)
		}
	}
	a = testBattle(leaderBattle)
	a.lineup.toggleLeader(2)
	a.lineup.toggleLeader(5)
	for seat, p := range a.players {
		if a.mapGoal(seat) != a.avatar(a.leader(1-p.team)) {
			t.Fatal("leader", seat)
		}
	}
}

func TestV292BattleSplit(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	s.controls = modern
	const dt = float32(1.0 / 60)
	for _, seat := range []int{1, 2} {
		lineup := botLineup{}
		lineup[seat] = botSlot{guest: true, classNumber: 3, difficulty: veteranBot, cell: 1}
		if err := s.startConfiguredBattle(0, teamBattle, 4, lineup); err != nil {
			t.Fatal(err)
		}
		s.mouseLook = true
		m := s.level.waves
		a, g := m.battle, s.splitRound()
		if g == nil || g.seat != seat || m.guest() != nil {
			t.Fatal("seat selection", seat)
		}
		b := a.players[seat].body
		guest := b.level.waves
		if guest.guest() != g || b.cameraSubject() != b || a.players[0].body != &s {
			t.Fatal("camera or guest changed owners")
		}
		origin, here := b.pos, s.pos
		g.aspect = 380.0 / 520
		step := func(n int) {
			for range n {
				s.stepPlayer(dt, rl.Vector3{}, padMotion{}, nil, false, false)
				s.followCamera(dt)
			}
		}
		step(144)
		if b.pos != origin || b.jumping || b.guarding || guest.activeCell(1) != nil || guest.cp != 800 || m.cp != 800 || math.Abs(float64(m.elapsed-2.4)) > .0001 || m.elapsed != guest.elapsed {
			t.Fatalf("guest controlled by AI or world ticked twice: %v %v, cp %d/%d, time %f/%f", origin, b.pos, m.cp, guest.cp, m.elapsed, guest.elapsed)
		}
		for _, view := range []*scene{&s, b} {
			cam := view.viewCamera()
			at := rl.GetWorldToScreenEx(rl.Vector3Add(view.pos, up), cam, 380, 520)
			if at.X < 28 || at.X > 352 || cam.Fovy < 1 {
				t.Fatalf("cropped seat %d at %v", seat, at)
			}
		}
		for device := 0; device < 4; device++ {
			for _, isGuest := range []bool{false, true} {
				g.guestHelp = isGuest
				title, rows := s.pauseControls(device)
				if len(rows) > 10 || isGuest && !strings.Contains(title, "J2") {
					t.Fatal("wrong controls", title, rows)
				}
			}
		}
		oldYaw, oldZoom := s.yaw, s.shoulderZoomSteps
		bYaw := b.yaw
		g.summon, g.shoulder, g.zoom = true, true, 1
		step(1)
		g.summon, g.shoulder, g.zoom = false, false, 0
		c := guest.activeCell(1)
		if c == nil || c.friendly != (seat%2 == 0) || c.cellOwner != seat || guest.cp != 800-a.cells[0].SummonCP || m.cp != 800 || m.activeCell(1) != nil {
			t.Fatalf("guest summon charged wrong player %q %d %d", g.message, guest.cp, m.cp)
		}
		if b.leftShoulder == s.leftShoulder || s.shoulderZoomSteps != oldZoom || b.shoulderZoomSteps != 1 {
			t.Fatal("linked cameras")
		}
		g.keys = duelControls{Turn: 1, Forward: 1}
		step(24)
		if floorDistance(origin, b.pos) < .4 || b.yaw == bYaw || s.yaw != oldYaw || s.pos != here {
			t.Fatalf("movement leaked or missing %v -> %v %v -> %v", origin, b.pos, here, s.pos)
		}
		g.keys = duelControls{Jump: true}
		step(1)
		if !b.jumping || s.jumping {
			t.Fatal("guest jump")
		}
		if err := s.restartRun(); err != nil || s.splitRound() == nil || s.splitRound().seat != seat || s.splitRound() == g || s.level.waves.elapsed != 0 {
			t.Fatal("restart", err)
		}
	}
}

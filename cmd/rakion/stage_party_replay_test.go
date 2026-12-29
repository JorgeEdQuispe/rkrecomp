package main

import (
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var partyRoutes = []struct {
	id, players int
	rank        string
	kills       int
	hp          [4]int
}{
	{6, 3, "A", 61, [4]int{124, 121, 123}},
	{7, 2, "S", 45, [4]int{117, 113}},
	{8, 2, "C", 35, [4]int{98, 114}},
	{10, 3, "S", 75, [4]int{128, 124, 130}},
	{13, 2, "B", 64, [4]int{0, 33}},
	{14, 3, "S", 26, [4]int{74, 116, 102}},
	{16, 3, "S", 20, [4]int{130, 130, 46}},
	{17, 3, "S", 54, [4]int{116, 122, 118}},
	{19, 4, "S", 40, [4]int{130, 130, 130, 130}},
	{20, 4, "S", 59, [4]int{118, 130, 130, 124}},
	{21, 2, "S", 36, [4]int{106, 6}},
	{22, 4, "S", 48, [4]int{130, 124, 130, 130}},
	{24, 2, "A", 62, [4]int{92, 106}},
	{25, 2, "A", 64, [4]int{18, 90}},
	{26, 2, "S", 40, [4]int{90, 98}},
	{27, 2, "S", 67, [4]int{110, 78}},
	{28, 2, "S", 69, [4]int{19, 20}},
	{29, 3, "S", 215, [4]int{44, 37, 88}},
	{30, 2, "B", 64, [4]int{26, 26}},
	{33, 3, "S", 100, [4]int{129, 130, 130}},
	{34, 3, "A", 70, [4]int{0, 0, 7}},
	{35, 4, "S", 33, [4]int{108, 73, 119, 86}},
	{37, 3, "A", 102, [4]int{106, 74, 88}},
	{38, 2, "A", 54, [4]int{50, 0}},
	{39, 2, "S", 7, [4]int{118, 100}},
	{40, 4, "S", 37, [4]int{122, 124, 130, 124}},
	{41, 2, "A", 81, [4]int{94, 104}},
	{43, 2, "S", 34, [4]int{116, 116}},
	{44, 2, "A", 87, [4]int{112, 98}},
	{45, 2, "S", 58, [4]int{124, 130}},
	{46, 2, "S", 36, [4]int{26, 82}},
	{47, 2, "S", 104, [4]int{78, 96}},
	{48, 3, "A", 108, [4]int{74, 36, 108}},
}

func TestStagePartyRecordings(t *testing.T) {
	for _, r := range partyRoutes {
		tracks, err := readGuideTracks(r.id, r.players, guideArcher)
		if err != nil {
			t.Error(r.id, err)
			continue
		}
		if len(tracks) != r.players || len(tracks[0]) == 0 {
			t.Fatal("bad tracks", r.id)
		}
		for j, v := range tracks {
			if len(v) != len(tracks[0]) {
				t.Fatal("truncated seat", r.id, j)
			}
		}
	}
	press := routeFrame{buttons: heldPrimary | pressPrimary}
	release := routeFrame{buttons: releasePrimary}
	seat := []routeFrame{press, release}
	if _, err := decodeControls(testTracks(seat, seat), 2, false); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		testTracks(seat), testTracks(seat, []routeFrame{press, {}}),
		testTracks(seat, []routeFrame{{buttons: panzerButton}, {}}), testTracks(seat, seat[:1]),
	} {
		if _, err := decodeControls(bad, 2, false); err == nil {
			t.Error("bad guest accepted", bad)
		}
	}
}

// Each guide must win with level-one gear, even on a profile with no rewards.
// The campaign may continue when the original player falls in a group.
func TestV292StagePartyReplays(t *testing.T) {
	var src scene
	initCageScene(t, &src)
	uiFont = loadInterfaceFont()
	defer func() { rl.UnloadFont(uiFont); uiFont = rl.Font{} }()
	bk := src.readCampaignBook()
	count := 0
	for _, b := range bk.briefs {
		if b.players > 1 {
			count++
		}
	}
	if count != len(partyRoutes) {
		t.Fatal(count, "missions")
	}
	for _, route := range partyRoutes {
		if bk.briefs[route.id-1].players != route.players {
			t.Fatal("players", route.id)
		}
		r, err := newStageGuide(&src, route.id, route.players, src.guideHero(route.players))
		if err != nil {
			t.Error(route.id, err)
			continue
		}
		if route.id == 19 {
			r.jumpTo(&src, 260)
			for r.next < r.seek && r.fail == "" {
				r.tick(&src, 0)
			}
			if r.fail != "" {
				t.Fatal(r.fail)
			}
			var pos [4]rl.Vector3
			for i := range pos {
				pos[i] = r.world.localView(i).pos
			}
			r.takeControl(&src)
			if !r.manual {
				t.Fatal("takeover")
			}
			for i := range pos {
				if r.world.localView(i).level.duel.bowDrawn {
					t.Fatal("held after takeover", i)
				}
			}
			for range 10 {
				r.world.stepPlayer(.05, rl.NewVector3(1, 0, 0), padMotion{}, nil, false, false)
			}
			r.jumpTo(&src, 260)
			for r.next < r.seek && r.fail == "" {
				r.tick(&src, 0)
			}
			for i, at := range pos {
				if r.world.localView(i).pos != at {
					t.Fatal("seek mismatch", i)
				}
			}
		}
		r.world.progressDir = src.progressDir
		for !r.finished() {
			if err := r.advance(); err != nil {
				t.Error(route.id, err)
				break
			}
			// The final golem's percentage must remain visible even while
			// all three are at full health and require three digits.
			if r.next%routeHz == 0 {
				score := r.world.level.waves.party.guideScore()
				if textWidth(score, 17) > 395 {
					t.Fatalf("stage %d: search panel truncates %q", route.id, score)
				}
			}
		}
		m := r.world.level.waves
		if route.id == 29 {
			checkStageDefense(t, m)
		}
		var hp [4]int
		for j, seat := range m.party.seats {
			hp[j] = seat.body.level.duel.playerHP
		}
		if hp != route.hp || m.kills != route.kills || m.reward.Class != route.rank || r.next != r.length() {
			t.Errorf("stage %02d, frame %d/%d, got %s %d %v, want %s %d %v", route.id, r.next, r.length(), m.reward.Class, m.kills, hp, route.rank, route.kills, route.hp)
		} else {
			t.Logf("stage %02d  %d players  %s  %d kills  %.2f s  %v", route.id, route.players, m.reward.Class, m.kills, m.elapsed, hp)
		}
		r.close()
		if entries, err := os.ReadDir(src.progressDir); err != nil || len(entries) > 0 {
			t.Fatal("guide saved rewards", entries, err)
		}
	}
}

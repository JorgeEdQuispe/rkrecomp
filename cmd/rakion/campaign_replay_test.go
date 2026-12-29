package main

import (
	"fmt"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type soloRoute struct {
	id    int
	rank  string
	kills int
}

var campaignRoutes = []soloRoute{
	{1, "S", 100},
	{2, "S", 19},
	{3, "A", 28},
	{4, "S", 4},
	{5, "B", 25},
	{6, "B", 61},
	{7, "S", 45},
	{8, "B", 35},
	{9, "S", 34},
	{10, "B", 75},
	{11, "B", 5},
	{12, "S", 36},
	{13, "A", 64},
	{14, "B", 26},
	{15, "S", 38},
	{16, "C", 20},
	{17, "A", 54},
	{18, "S", 9},
	{19, "S", 40},
	{20, "B", 59},
	{21, "A", 36},
	{22, "S", 48},
	{23, "S", 85},
	{24, "S", 61},
	{25, "C", 72},
	{26, "S", 40},
	{27, "A", 67},
	{28, "B", 68},
	{29, "D", 215},
	{30, "B", 64},
	{31, "S", 8},
	{32, "A", 23},
	{33, "S", 100},
	{34, "D", 70},
	{35, "B", 33},
	{36, "D", 81},
	{37, "B", 102},
	{38, "B", 54},
	{39, "S", 5},
	{40, "S", 33},
	{41, "D", 82},
	{42, "S", 85},
	{43, "S", 18},
	{44, "C", 87},
	{45, "S", 53},
	{46, "S", 13},
	{47, "S", 104},
	{48, "S", 110},
}

func readSoloRoute(id, hero int) ([]routeFrame, error) {
	tracks, err := readGuideTracks(id, 1, hero)
	if err != nil {
		return nil, err
	}
	return tracks[0], nil
}

func TestCampaignRecordings(t *testing.T) {
	for hero, routes := range soloCampaigns {
		if len(routes) != len(campaignNames) {
			t.Errorf("%s: %d routes for %d missions", classes[hero].id, len(routes), len(campaignNames))
			continue
		}
		for i, route := range routes {
			if route.id != i+1 {
				t.Fatalf("%s: missing route for stage %d", classes[hero].id, i+1)
			}
			if _, err := readSoloRoute(route.id, hero); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Start with an empty profile. Neither the test nor the recordings can
// grant inventory, change a position or complete a mission switch.
func TestV292CampaignReplays(t *testing.T) { replayCampaign(t, guideArcher) }

func replayCampaign(t *testing.T, hero int) {
	routes := soloCampaigns[hero]
	if len(routes) != len(campaignNames) {
		t.Fatalf("missing recordings for %s", classes[hero].id)
	}
	var s scene
	initCageScene(t, &s)
	s.smc = classes[hero].body()
	gold, exp, cellExp := 0, 0, 0
	for _, route := range routes {
		// The first hand pose and the initial switch to the second weapon
		// affect the release point. Reload the hero for every route.
		if err := s.load(s.actor.actorPack, false); err != nil {
			t.Fatal(err)
		}
		if err := s.enterStage(route.id); err != nil {
			t.Fatal(err)
		}
		s.controls, s.mouseLook = classic, true
		if s.actor.weaponSlot != 1 {
			s.switchWeapon()
		}
		if s.classIndex() != hero || s.actor.weaponSlot != 1 {
			t.Fatalf("stage %d: incorrect starting equipment or class", route.id)
		}
		replaySoloRoute(t, &s, route.id)
		var rank rkassets.StageRank
		var elapsed float32
		var kills int
		if m := s.level.waves; m != nil {
			kills, elapsed, rank = m.kills, m.elapsed, m.reward
			if route.id == 25 && m.live() != 0 {
				t.Errorf("stage %d: %d foes left", route.id, m.live())
			}
			if route.id == 29 {
				checkStageDefense(t, m)
			}
		} else {
			m := s.level.tower
			kills, elapsed, rank = m.room, m.elapsed, m.reward
		}
		history, err := readProgress(s.stageDirectory(fmt.Sprintf("%03d", route.id)))
		ended, saved := s.level.campaignResult()
		won := ended && saved && rank.Class == route.rank && kills == route.kills && s.level.duel.playerHP > 0
		want := stageProgress{Clears: 1, Gold: rank.Gold, Exp: rank.Exp, Best: elapsed, BestRank: rank.Class}
		if !won || err != nil || history != want {
			t.Errorf("stage %d: %.2f s, %d kills, reward=%+v, history=%+v, err=%v", route.id, elapsed, kills, rank, history, err)
		}
		report := s.stageReport()
		if report == nil || report.reward != rank || !report.saved || report.id != route.id || report.kills != kills || report.seconds != elapsed || !s.shoulderCamera() {
			t.Fatalf("stage %d: result or final camera lost, report %+v", route.id, report)
		}
		checkGuideVictory(t, &s, route.id)
		next := route.id + 1
		if next > len(campaignNames) {
			next = reportStages
		}
		if action, _ := report.primary(); action != next || report.complete != (next == reportStages) {
			t.Errorf("stage %d: action %d, complete %v, want %d", route.id, action, report.complete, next)
		}
		gold += rank.Gold
		exp += rank.Exp
		cellExp += min(100, rank.Exp/3)
		bag, err := readInventory(s.progressDir)
		if err != nil || bag.gold != gold || bag.trades != 0 {
			t.Errorf("stage %d: inventory=%+v err=%v, want %d gold with no trades", route.id, bag, err, gold)
		}
		t.Logf("Etapa %02d con %s, rango %s, %.2f s, %d bajas, %d HP, %d oro, %d EXP", route.id, classes[hero].label, rank.Class, elapsed, kills, s.level.duel.playerHP, rank.Gold, rank.Exp)
	}
	book := s.readCampaignBook()
	if book.incomplete || book.next != 0 || book.cleared != len(campaignNames) || book.earnedGold != gold || book.earnedExp != exp {
		t.Fatalf("progress %d stages, %d gold, %d exp, want %d, %d, %d", book.cleared, book.earnedGold, book.earnedExp, len(routes), gold, exp)
	}
	if len(book.cellExp) != 3 {
		t.Fatalf("unexpected team credits %v", book.cellExp)
	}
	for _, name := range rkassets.DefaultCellTeam() {
		if book.cellExp[name] != cellExp {
			t.Fatalf("%s has %d cell experience, want %d", name, book.cellExp[name], cellExp)
		}
	}
	t.Logf("Campaña desde cero, %d victorias, %d oro, %d EXP y %d EXP por criatura", book.cleared, gold, exp, cellExp)
}

// Victory in the timed defense depends on the surviving allies. Verify
// each named golem as well as the number of defeated attackers.
func checkStageDefense(t *testing.T, m *waveRun) {
	t.Helper()
	if len(m.data.Protected) != 3 || m.elapsed < 420 || m.live() != 0 {
		t.Fatalf("stage 29: protected=%v time=%.2f remaining=%d", m.data.Protected, m.elapsed, m.live())
	}
	var hp [3]int
	total, left := 0, 0
	for j := range hp {
		name := fmt.Sprintf("our_golem%d", j+1)
		i := slices.IndexFunc(m.enemies, func(c stageCreature) bool { return c.name == name })
		if !slices.Contains(m.data.Protected, name) || i < 0 {
			t.Fatalf("stage 29: missing protected golem %s", name)
		}
		c := &m.enemies[i]
		hp[j] = c.enemyHP
		if !c.friendly || c.class != "irongolem" || hp[j] <= 0 || hp[j] > c.foe().hp {
			t.Fatalf("stage 29: %s (%s) friendly=%t hp=%d", name, c.class, c.friendly, hp[j])
		}
		total += c.foe().hp
		left += hp[j]
	}
	t.Logf("Gólems protegidos %v, %d/%d HP (%d %%)", hp, left, total, 100*left/total)
}

func replaySoloRoute(t *testing.T, s *scene, id int) {
	t.Helper()
	frames, err := readSoloRoute(id, s.classIndex())
	if err != nil {
		t.Fatal(err)
	}
	var guidance routeCoverage
	for frame, input := range frames {
		if ended, _ := s.level.campaignResult(); ended {
			t.Fatalf("stage %d ended before frame %d", id, frame)
		}
		if err := input.play(s); err != nil {
			t.Fatalf("stage %d frame %d: %v", id, frame, err)
		}
		if frame%20 == 0 {
			guidance.sample(t, s, frame)
		}
	}
	if (id == 36 || id == 41) && (!guidance.firstMaze || !guidance.secondMaze || !guidance.exit) {
		t.Errorf("stage %d: missing maze guidance: %+v", id, guidance)
	}
	if s.level.waves.linkedRooms() && !guidance.portal {
		t.Errorf("stage %d: missing portal route", id)
	}
}

type routeCoverage struct {
	firstMaze, secondMaze, exit, portal bool
}

func (c *routeCoverage) sample(t *testing.T, s *scene, frame int) {
	m := s.level.waves
	if m == nil || m.finished {
		return
	}
	if m.linkedRooms() {
		if warp, ok := s.routePortal(); ok {
			if !slices.Contains(s.level.teleports, warp) {
				t.Fatalf("stage %d frame %d: inactive portal %+v", m.data.ID, frame, warp)
			}
			c.portal = true
		}
	}
	r := s.springRoute()
	if r == nil || len(r.path) == 0 {
		return
	}
	if r.target >= 0 {
		if r.target >= len(m.enemies) || m.enemies[r.target].enemyHP <= 0 || m.enemies[r.target].friendly || m.enemies[r.target].room != r.room {
			t.Fatalf("stage %d frame %d: unreachable target %+v", m.data.ID, frame, r)
		}
		if len(r.path) > 1 {
			c.firstMaze = c.firstMaze || r.room == "room2"
			c.secondMaze = c.secondMaze || r.room == "room3"
		}
	} else {
		goal, open := s.springExit()
		if open == "" || floorDistance(goal, r.path[len(r.path)-1]) > .01 {
			t.Fatalf("stage %d frame %d: invalid exit %+v", m.data.ID, frame, r)
		}
		c.exit = true
	}
	from := s.pos
	from.Y = r.path[0].Y
	for _, p := range r.path {
		dir := rl.Vector3Subtract(p, from)
		d := rl.Vector3Length(dir)
		if d > .01 && s.level.hitWithin(rl.Vector3Add(from, up), rl.Vector3Scale(dir, 1/d), d).Hit {
			t.Fatalf("stage %d frame %d: route crosses wall %v to %v", m.data.ID, frame, from, p)
		}
		from = p
	}
}

// The other scripted routes record which rival the player intended to shoot, not mouse
// deltas. Reconstruct that camera direction and let normal collision decide
// what the shot actually hits (including cover or an intervening creature).
func updateCampaignRoute(m *waveRun, s *scene, dt float32, state *movementState, click, secondary, cycle bool) {
	if click || secondary {
		intent := *m
		intent.chooseTarget(s.pos, cycle)
		if intent.target >= 0 {
			// The recording names a target, not a mouse angle. Point at its
			// animated body instead of the old sphere one metre above its feet.
			aimRouteCamera(s, rl.Vector3Subtract(intent.enemies[intent.target].bodyAim(), up))
		}
	}
	m.update(s, dt, state, click, secondary, cycle)
}

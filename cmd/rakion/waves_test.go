package main

import (
	"fmt"
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Exercise all subsequent v292 event graphs through the normal stage loader.
// Combat and travel are simulated here: this checks script reachability,
// independent timers, sector names, resource loading and reward persistence.
// It is deliberately separate from the physical walk/jump/combat routes.
func checkCampaignScripts(t *testing.T, s *scene) {
	t.Helper()
	for id := 12; id <= 48; id++ {
		if err := s.enterStage(id); err != nil {
			t.Fatalf("stage %03d: %v", id, err)
		}
		m := s.level.waves
		if s.level.minimap.texture.ID == 0 || len(m.skins) == 0 || m.finished || m.kills != 0 {
			t.Fatalf("incomplete stage %03d", id)
		}
		state := standing
		for frame := 0; !m.finished && frame <= 4*m.data.Limit+1; frame++ {
			for _, pending := range m.pending {
				if pending.triggered || m.occupied[pending.key] {
					continue
				}
				e := m.data.Events[pending.key]
				if e.Action == "control check" {
					m.activateChaos()
				}
				if e.Action == "locate" {
					s.pos = worldPoint(e.Position)
					break
				}
				if e.Action == "entered" {
					pos, ok := testSectorPoint(s.level, e.Subjects[0])
					if !ok {
						t.Fatalf("stage %03d: no point inside %s", id, e.Target)
					}
					s.pos = pos
					break
				}
			}
			if id == 18 && m.kills == 0 && m.live() > 0 && m.ready(m.data.Events["switch:room1_check"], s, 0) {
				t.Fatal("top of the tower opened with live mages on the staircase")
			}
			for i := range m.enemies {
				c := &m.enemies[i]
				if c.enemyHP == 0 || c.friendly || c.immortal {
					continue
				}
				c.enemyHP = 0
				m.kills++
				m.chaosPoints += c.chaos
			}
			m.update(s, .25, &state, false, false, false)
		}
		p, err := readProgress(s.stageDirectory(fmt.Sprintf("%03d", id)))
		if !m.finished || m.reward.Class == "" || m.saveError != nil || err != nil || p.Clears != 1 || p.Gold != m.reward.Gold || p.Exp != m.reward.Exp {
			t.Fatalf("stage %03d: history=%+v reward=%+v pending=%+v errors=%v/%v", id, p, m.reward, m.pending, err, m.saveError)
		}
		if id == 19 || id == 29 {
			wantHP := 1180
			if id == 29 {
				wantHP = 1362
			}
			for _, name := range m.data.Protected {
				found := false
				for _, c := range m.enemies {
					if c.name == name {
						found = c.friendly && c.foe().hp == wantHP
						if id == 29 && c.tint != (rl.Color{R: 136, G: 112, B: 100, A: 255}) {
							t.Fatal("incorrect IronGolem tint", c.tint)
						}
					}
				}
				if !found {
					t.Fatalf("stage %03d: missing protected %s with %d HP", id, name, wantHP)
				}
			}
		}
		t.Logf("Stage %03d: script -> %s, +%d gold/+%d EXP", id, m.reward.Class, p.Gold, p.Exp)
	}
}

func TestCampaignConditions(t *testing.T) {
	s := &scene{level: &geometry{}, actor: &geometry{}, progressDir: t.TempDir()}
	s.level.duel.playerHP = 90
	foe := &opponent{hp: 100}
	m := &waveRun{
		data: &rkassets.WaveStage{ID: 29, Mode: "guard", Protected: []string{"first", "last"},
			Ranks: []rkassets.StageRank{{Class: "S", Value: 80, Gold: 20, Exp: 40}}},
		enemies: []stageCreature{{name: "first", encounter: encounter{stageFoe: foe, enemyHP: 100}}},
	}
	m.finish(s, false)
	if m.reward.Class != "" {
		t.Fatal("guard victory without all protected characters")
	}
	m.finished = false
	m.enemies = append(m.enemies, stageCreature{name: "last", encounter: encounter{stageFoe: foe}})
	m.finish(s, false)
	if m.reward.Class != "" {
		t.Fatal("guard victory with a dead ally")
	}
	m.finished = false
	m.enemies[1].enemyHP = 60
	m.finish(s, false)
	m.finish(s, true)
	p, err := readProgress(s.stageDirectory("029"))
	if m.reward.Class != "S" || err != nil || p.Clears != 1 || p.Exp != 40 {
		t.Fatal(m.reward, p, err)
	}

	run := &waveRun{elapsed: 3, chaosPoints: 4, enemies: []stageCreature{{name: "guard", hitMove: "swing_1", hitTime: 2}}}
	control := rkassets.StageEvent{Action: "control check", Target: "chaos = 1"}
	run.activateChaos()
	if run.ready(control, s, 0) {
		t.Fatal("premature Chaos transformation")
	}
	run.chaosPoints = 10
	run.activateChaos()
	run.activateChaos()
	if !run.ready(control, s, 0) || run.chaosPoints != 5 {
		t.Fatal("wrong Chaos point consumption")
	}
	run.elapsed = run.chaosUntil
	if run.ready(control, s, 0) {
		t.Fatal("transformation did not expire")
	}
	hit := rkassets.StageEvent{Action: "damage check", Subjects: []string{"guard"}, Value: "swing_10 | range_shoot"}
	if run.ready(hit, s, 0) {
		t.Fatal("partial attack name matched")
	}
	hit.Value = "range_shoot | swing_1"
	if !run.ready(hit, s, 1) || run.ready(hit, s, 2) {
		t.Fatal("reused or missed hit")
	}
}

func TestFullChaosMeterAura(t *testing.T) {
	hero := &geometry{class: &classes[0]}
	hero.chaosForm = &geometry{class: hero.class}
	run := &waveRun{}
	s := scene{actor: hero, level: &geometry{waves: run}}
	check := func(want chaosAuraMode) {
		t.Helper()
		if got := s.chaosAuraFor(s.activeActor()); got != want {
			t.Fatalf("points %d, Chaos time %v: aura %v, want %v", run.chaosPoints, s.level.chaosTime(), got, want)
		}
	}
	run.chaosPoints = chaosPointCost - 1
	check(auraOff)
	run.chaosPoints++
	check(auraReady)
	run.chaosPoints *= 2
	run.activateChaos()
	check(auraTransformed)
	run.elapsed = run.chaosUntil
	check(auraReady)
	run.activateChaos()
	run.elapsed = run.chaosUntil
	check(auraOff)
	run.chaosPoints, run.finished = chaosPointCost, true
	check(auraOff)
}

func checkMineLift(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(21); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	state := standing
	m.update(s, .05, &state, false, false, false)
	// Isolate the physical lift from the gatekeeper battle. Stand on the
	// first pad and fire the original unlock trigger, then use normal gravity.
	s.pos = rl.NewVector3(19.75, 0, -8.68)
	m.update(s, .05, &state, false, false, false)
	if !m.liftDisabled || s.jumping {
		t.Fatal("lift active before gatekeeper")
	}
	m.arm("trigger:room1_mson1")
	m.arm("trigger:door12_open")
	for range 80 {
		s.jumpStep(.05, false)
		if s.pos.Y >= 27.5 {
			s.walkAtSpeed(rl.NewVector3(-1, 0, 0), .05, 6.5)
		}
		m.update(s, .05, &state, false, false, false)
		if s.pos.Y >= 28 && s.level.inRoom("room2", s.pos) {
			return
		}
	}
	t.Fatal("first gravity lift did not reach the second floor", s.pos)
}

func checkMineExit(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(35); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	shafts := s.level.rooms["magic square"]
	if len(shafts) != 6 {
		t.Fatal("unexpected number of Caloff lifts", len(shafts))
	}
	for _, shaft := range shafts {
		top := rl.NewVector3((shaft.Min[0]+shaft.Max[0])*.5, shaft.Max[1], (shaft.Min[2]+shaft.Max[2])*.5)
		m.liftDisabled = true
		s.pos = rl.NewVector3(top.X, shaft.Min[1], top.Z)
		s.jumping = false
		if s.jumpLaunchSpeed() != jumpSpeed {
			t.Fatal("jump would bypass locked gatekeeper", s.pos)
		}
		h := s.level.hit(rl.Vector3Add(top, up), down)
		if !h.Hit || h.Point.Y > top.Y-5 || h.Point.Y < top.Y-8 {
			t.Errorf("missing closed lift door under %v: %v", top, h.Point)
			continue
		}
		s.pos = h.Point
		m.liftDisabled = false
		if s.mineExitRise() != 0 {
			t.Fatal("extra jump during powered ascent", s.pos)
		}
		m.liftDisabled = true
		dir := rl.Vector3Normalize(rl.NewVector3(-top.X, 0, -top.Z))
		for i := range 50 {
			s.jumpStep(.05, i == 0)
			if s.pos.Y >= top.Y {
				s.walkAtSpeed(dir, .05, 6.5)
			}
			if !s.jumping {
				break
			}
		}
		if s.jumping || s.pos.Y < top.Y-.6 || s.jumpLaunchSpeed() != jumpSpeed {
			t.Errorf("failed to leave lift at %v, landed at %v", top, s.pos)
		}
	}
}

func checkShaftSpawn(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(25); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	m.spawn(s.level, m.data.Events["trigger:room5_t3"].Spawns)
	for _, c := range m.enemies {
		if c.name == "room5_npc9" {
			h := s.level.hitWithin(rl.Vector3Add(c.pos, up), down, 1.2)
			if c.dropRemaining > 0 || abs32(c.pos.Y-112) > .6 || !h.Hit || h.Normal.Y < .55 {
				t.Fatalf("Panzer would fall into the fifth-floor shaft: %v, drop %.2f", c.pos, c.dropRemaining)
			}
			return
		}
	}
	t.Fatal("fifth-floor Panzer did not spawn")
}

func checkClosingMineDoor(t *testing.T, s *scene) {
	t.Helper()
	for _, powered := range []bool{false, true} {
		checkMineLanding(t, s, powered)
	}
}

func checkMineLanding(t *testing.T, s *scene, powered bool) {
	t.Helper()
	if err := s.enterStage(35); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	state := standing
	m.arm("trigger:door67_open")
	for range 60 {
		m.update(s, .05, &state, false, false, false)
	}
	if powered {
		m.arm("trigger:room6_mson1")
	}
	m.arm("trigger:door67_close")
	m.arm("trigger:room7_t1")
	for range 80 {
		m.update(s, .05, &state, false, false, false)
	}
	for _, c := range m.enemies {
		if c.name == "room7_npc1" {
			wantY := float32(161.625)
			if powered {
				wantY = 168
			}
			hit := s.level.hitWithin(rl.Vector3Add(c.pos, up), down, 1.1)
			if c.dropRemaining != 0 || c.dropDrift != (rl.Vector3{}) || abs32(c.pos.Y-wantY) > .6 || !hit.Hit || hit.Normal.Y < .55 {
				t.Fatalf("Blazer landing with lift powered=%v: at %v, fall remaining=%.2f, hit=%v", powered, c.pos, c.dropRemaining, hit)
			}
			return
		}
	}
	t.Fatal("shaft Blazer did not spawn")
}

func TestDistantGuardWithSummon(t *testing.T) {
	m := waveRun{data: &rkassets.WaveStage{ID: 30}}
	s := scene{level: &geometry{rooms: map[string][]rkassets.RoomBounds{
		"room4": {{Min: [3]float32{90, 0, 0}, Max: [3]float32{110, 10, 10}}},
	}}}
	m.enemies = []stageCreature{
		{room: "room4", encounter: encounter{pos: rl.NewVector3(100, 0, 5), enemyHP: 100, enemyWait: 1}},
		{friendly: true, cellSlot: 1, encounter: encounter{enemyHP: 25}},
	}
	m.stepFaction(&s, 0, .05, false)
	if m.enemies[0].enemyWait != 1 {
		t.Fatal("summoning in another room activated the guard")
	}
	s.pos = rl.NewVector3(101, 0, 5)
	m.stepFaction(&s, 0, .05, true)
	if m.enemies[0].enemyWait >= 1 {
		t.Fatal("guard did not engage the player entering its room")
	}
}

func TestFactionContactFlash(t *testing.T) {
	s := scene{pos: rl.Vector3{Z: 10}, level: &geometry{}}
	for _, friendly := range []bool{true, false} {
		for _, immortal := range []bool{true, false} {
			m := waveRun{enemies: []stageCreature{
				{friendly: friendly, encounter: encounter{enemyHP: 100, attackWindup: .01}},
				{friendly: !friendly, immortal: immortal, encounter: encounter{pos: rl.Vector3{X: 1}, enemyHP: 100}},
			}}
			part := m.enemies[1].bodyBoxes()[0]
			m.enemies[0].danger = combatSample{boxes: []contactBox{part}}
			s.level.combatFX.contacts = nil
			m.stepFaction(&s, 0, .02, true)
			flashes := s.level.combatFX.contacts
			if immortal {
				if len(flashes) != 0 || m.enemies[1].enemyHP != 100 {
					t.Fatal("damage or flash on invulnerable unit")
				}
			} else if len(flashes) != 1 || flashes[0].part != part || flashes[0].point != part.center || m.enemies[1].enemyHP != 100-m.enemies[0].foe().damage {
				t.Fatal("missing faction hit on the damaged unit", friendly, flashes)
			}
		}
	}
}

// Cross the original bridge and the return portal, then hold out for a
// timed rank. Unlike checkCampaignScripts this never supplies kills or time.
func checkLumanSurvival(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(48); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	state := standing
	usedReturn, visitedInterior := false, false
	for frame := 0; !m.finished && frame <= 20*m.data.Limit+2; frame++ {
		// A summon can finish the previous guard during the crossing.
		// Use the actual room, independent of the order of the kills.
		visitedInterior = visitedInterior || s.level.inRoom("room5", s.pos)
		goal := s.pos
		move, cycle, jump := false, false, false
		interior := false
		if m.target >= 0 {
			enemy := &m.enemies[m.target]
			goal = enemy.pos
			visible := enemy.canTarget(s.level, s.pos)
			move = !visible || rl.Vector3Distance(s.pos, goal) > 6
			cycle = !visible && frame%6 == 0
			interior = enemy.room == "room5"
			if dodge, ok := sidestep(s, m, 1.8, 8); ok {
				goal, move = dodge, true
			}
		}
		if m.armed["switch:room4_s1"] && s.pos.Z < 45 {
			goal, move = rl.NewVector3(85, 14.5, -1), true
		}
		lowGuard := m.target >= 0 && !interior && m.enemies[m.target].pos.Y < 5 && m.enemies[m.target].enemyHP > 0
		// Below the bridge the SkyBlazers can end up on the other side
		// of the western support. Approach the opening before turning in.
		if lowGuard && s.pos.Y < 5 && s.pos.X < -6 && s.pos.Z > 70 && goal.Z < 66 {
			goal, move = rl.NewVector3(-5.5, .5, 71.5), true
		}
		if s.pos.Z > 50 && (s.pos.Y < 5 && !lowGuard || m.armed["switch:room5_s1"] || s.pos.X < 26 && len(s.level.teleports) > 2 && interior) {
			goal, move = rl.NewVector3(50, 8, 68), true
			if warp, ok := s.routePortal(); ok && s.level.inRoom("room5", worldPoint(warp.Destination)) {
				goal = worldPoint(warp.Origin)
			}
			if s.pos.Y < 5 {
				goal = rl.NewVector3(13, .78, 67)
				if s.pos.X < 11 {
					goal.Z = 74
				}
			}
			if s.pos.Y >= 6 && !s.jumping {
				floor := s.level.hit(rl.NewVector3(s.pos.X+.85, s.pos.Y+.4, s.pos.Z), down)
				jump = !floor.Hit || floor.Point.Y < s.pos.Y-2
			}
		}
		// Once inside, fight whichever marked group is
		// reachable from this side of the return portal.
		if visitedInterior && m.target >= 0 {
			closest := float32(math.MaxFloat32)
			for i, c := range m.enemies {
				d := rl.Vector3Distance(s.pos, c.pos)
				if !c.friendly && c.enemyHP > 0 && d < closest && c.canTarget(s.level, s.pos) {
					closest, cycle = d, i != m.target
				}
			}
			if closest < math.MaxFloat32 {
				goal, move = sidestep(s, m, 1.8, 8)
			}
		}
		// The marked guard can survive below the bridge when Chaos hits a
		// different group first. Descend to its floor before using the pad.
		if visitedInterior && s.pos.Z > 50 && s.pos.X < 33 {
			for i, c := range m.enemies {
				if c.room == "room4" && !c.friendly && c.enemyHP > 0 && c.pos.Y < 5 {
					cycle = i != m.target
					goal, move, jump = c.pos, rl.Vector3Distance(s.pos, c.pos) >= 4, false
					if s.pos.Y >= 6 {
						goal = rl.NewVector3(c.pos.X, 0, 80)
						if c.pos.Z < 68 {
							goal.Z = 56
						}
					}
					break
				}
			}
		}
		if frame%30 == 0 && m.target >= 0 {
			m.activateChaos()
			m.summon(s, 1)
		}
		dir := rl.Vector3Subtract(goal, s.pos)
		dir.Y = 0
		s.jumpStep(.05, jump)
		if move && rl.Vector3Length(dir) > .15 {
			s.walkAtSpeed(rl.Vector3Normalize(dir), .05, 6.5)
		}
		from := s.pos
		// Free firing now spends the shot even into a wall. Aim the
		// survival route's wand at the newly selected visible opponent.
		aim := *m
		aim.chooseTarget(s.pos, cycle && !(s.level.duel.playerAttack == jumpStrike && s.level.duel.playerWait > .7))
		fire := frame%4 == 0 && aim.target >= 0 && (s.jumping || m.enemies[aim.target].canTarget(s.level, s.pos))
		// Use the charged pair at wand range; the primary Chaos projection
		// is a close-range fan. Allow a full charge between releases.
		transformed := s.activeActor() != s.actor
		firePair := transformed && frame%22 == 0 && aim.target >= 0 && m.enemies[aim.target].canTarget(s.level, s.pos)
		updateCampaignRoute(m, s, .05, &state, fire && !transformed, firePair, cycle)
		usedReturn = usedReturn || from.Z > 50 && from.X < 30 && s.pos.X > 40
	}
	if !usedReturn || m.reward.Class == "" || m.kills < 70 || m.saveError != nil {
		t.Fatalf("Luman IV: return=%t reward=%+v kills=%d hp=%d", usedReturn, m.reward, m.kills, s.level.duel.playerHP)
	}
	t.Logf("Luman IV: %d bajas, %d HP, rango %s", m.kills, s.level.duel.playerHP, m.reward.Class)
}

// Walk from the lobby through both side rooms, return with the mages' points
// and transform at the gate. The only travel shortcuts are the map's warps.
func checkZadroChaos(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(15); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	state := standing
	last := s.pos
	stuck, transformed := false, false
	for frame := 0; !m.finished && frame < 20*m.data.Limit+40; frame++ {
		goal := s.pos
		move, cycle := false, false
		if m.target >= 0 && m.enemies[m.target].enemyHP > 0 {
			c := &m.enemies[m.target]
			goal = c.pos
			visible := c.canTarget(s.level, s.pos)
			move = !visible || rl.Vector3Distance(s.pos, goal) > 6
			cycle = frame%8 == 0 && !visible
		} else if warp, ok := s.routePortal(); ok {
			goal, move = worldPoint(warp.Origin), true
		} else {
			for _, p := range m.pending {
				e := m.data.Events[p.key]
				if p.triggered || e.Action != "entered" {
					continue
				}
				for _, r := range s.level.rooms[e.Subjects[0]] {
					if r.Max[1]-r.Min[1] > 2 {
						goal, move = rl.Vector3Lerp(worldPoint(r.Min), worldPoint(r.Max), .5), true
						break
					}
				}
				break
			}
		}
		if dodge, ok := sidestep(s, m, 1.7, 8); ok && !s.jumping {
			goal, move = dodge, true
		}
		if m.armed["switch:room1_check"] {
			m.activateChaos()
			transformed = s.activeActor() != s.actor
		}
		if frame%20 == 0 {
			stuck = move && rl.Vector3Distance(s.pos, last) < .6
			last = s.pos
		}
		s.jumpStep(.05, stuck && move && frame%20 == 0)
		dir := rl.Vector3Subtract(goal, s.pos)
		dir.Y = 0
		if move && rl.Vector3Length(dir) > .1 {
			s.walkAtSpeed(rl.Vector3Normalize(dir), .05, 6.5)
		}
		updateCampaignRoute(m, s, .05, &state, frame%4 == 0, false, cycle)
	}
	if !transformed || m.reward.Class == "" || m.saveError != nil {
		t.Fatalf("Zadro II: chaos=%v pos=%v kills=%d reward=%+v pending=%+v", transformed, s.pos, m.kills, m.reward, m.pending)
	}
	t.Logf("Zadro II: Chaos, %d bajas, %.2f s, rango %s", m.kills, m.elapsed, m.reward.Class)
}

func testSectorPoint(g *geometry, name string) (rl.Vector3, bool) {
	for _, r := range g.rooms[name] {
		for _, f := range [][3]float32{{.5, .5, .5}, {.25, .5, .5}, {.75, .5, .5}, {.5, .5, .25}, {.5, .5, .75}, {.25, .2, .25}, {.75, .2, .75}} {
			var v [3]float32
			for i := range v {
				v[i] = r.Min[i] + f[i]*(r.Max[i]-r.Min[i])
			}
			if r.Contains(v) {
				v[1] -= .8
				return worldPoint(v), true
			}
		}
	}
	return rl.Vector3{}, false
}

// A recurring gate can rearm itself while an independent terminal event is
// still waiting. A single update must neither spin forever nor drop the timer.
func TestRearmedRoomVisit(t *testing.T) {
	s := &scene{level: &geometry{rooms: map[string][]rkassets.RoomBounds{
		"maze": {
			{Min: [3]float32{-2, -1, -2}, Max: [3]float32{0, 3, 2}},
			{Min: [3]float32{0, -1, -2}, Max: [3]float32{2, 3, 2}},
		},
	}}}
	m := waveRun{data: &rkassets.WaveStage{Events: map[string]rkassets.StageEvent{
		"switch:visit":   {Action: "entered", Subjects: []string{"maze"}, Delay: 1, Next: []string{"trigger:reward"}},
		"trigger:reward": {Action: "spawn item", Next: []string{"switch:visit"}, Chargers: []rkassets.StageCharger{{ID: 1, CP: 100}}},
	}}}
	m.arm("switch:visit")
	for i, x := range []float32{-1, 1, 0, -1, 1, 4, -1, 1, 1} {
		s.pos.X = x
		m.elapsed = float32(i)
		m.events(s)
		want := 1
		if i == 0 {
			want = 0
		} else if i >= 7 {
			want = 2
		}
		if n := len(m.chargers.placements); n != want {
			t.Fatalf("time %d, x=%v: %d entries, want %d", i, x, n, want)
		}
	}
}

func TestRepeatingWaveEvents(t *testing.T) {
	s := &scene{level: &geometry{}}
	m := waveRun{data: &rkassets.WaveStage{Events: map[string]rkassets.StageEvent{
		"trigger:start": {Action: "pass", Next: []string{"trigger:pulse", "trigger:stop"}},
		"trigger:pulse": {Action: "spawn item", Next: []string{"trigger:pulse"}, Chargers: []rkassets.StageCharger{{ID: 1, HP: 25}, {ID: 2, CP: 200}}},
		"trigger:stop":  {Action: "lose", Delay: 2},
	}}}
	m.arm("trigger:start")
	m.events(s)
	if len(m.pending) != 2 {
		t.Fatal("pulse did not rearm independently", m.pending)
	}
	if n, hp := m.heals.collect(s.pos); n != 1 || hp != 25 {
		t.Fatal(n, hp)
	}
	if n, cp := m.chargers.collect(s.pos); n != 1 || cp != 200 {
		t.Fatal(n, cp)
	}
	if n, _ := m.heals.collect(s.pos); n != 0 {
		t.Fatal("collected same charge twice")
	}
	m.elapsed = 1
	m.events(s)
	if n, hp := m.heals.collect(s.pos); n != 1 || hp != 25 {
		t.Fatal("missing next charge", n, hp)
	}
	m.elapsed = 2
	m.events(s)
	if !m.finished || m.reward.Class != "" {
		t.Fatal("lost termination event")
	}
}

func checkSoundOfWar(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(9); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	state := standing
	if m.data.Limit != 400 || s.level.minimap.texture.ID == 0 {
		t.Fatal("missing Sound of War timer or minimap")
	}
	// Walk across the four supply markers, then through both doors and
	// down onto the battlefield before pursuing the remaining enemies.
	route := [][2]float32{{99, 11}, {91, 11}, {91, -11.5}, {99, -11.5}, {92, 0}, {80, 0}, {62, 0}, {35, 0}, {16, 0}}
	step := 0
	for frame := 0; !m.finished && frame <= 20*m.data.Limit+1; frame++ {
		goal := s.pos
		move, cycle := false, false
		if step < len(route) {
			waypoint := route[step]
			goal = rl.NewVector3(waypoint[0], s.pos.Y, waypoint[1])
			move = true
			if rl.Vector3Distance(s.pos, goal) < .45 && (step >= 4 || m.chargers.collected > step) {
				step++
			}
		} else if m.target >= 0 {
			c := &m.enemies[m.target]
			goal = c.pos
			visible := c.canTarget(s.level, s.pos)
			move = !visible || rl.Vector3Distance(goal, s.pos) > 6
			cycle = frame%20 == 0 && !visible
			if dodge, ok := sidestep(s, m, 2, 7); ok {
				goal, move = dodge, true
			}
		}
		dir := rl.Vector3Subtract(goal, s.pos)
		dir.Y = 0
		s.jumpStep(.05, move && frame%30 == 0)
		if move && rl.Vector3Length(dir) > .15 {
			s.walkAtSpeed(rl.Vector3Normalize(dir), .05, 6.5)
		}
		updateCampaignRoute(m, s, .05, &state, frame%4 == 0, false, cycle)
	}
	allies, bosses := 0, 0
	for _, c := range m.enemies {
		if c.friendly && c.class == "bloodnak" {
			allies++
		}
		if !c.friendly && c.class == "taurus" && c.enemyHP == 0 {
			bosses++
		}
	}
	history, err := readProgress(s.stageDirectory("009"))
	if m.kills != 34 || m.chargers.collected != 4 || m.cp < 800 || allies != 18 || bosses != 5 || m.reward.Class != "S" || m.saveError != nil || err != nil || history.Clears != 1 || history.Gold != 160 || history.Exp != 160 {
		t.Fatalf("Sound of War: pos=%v kills=%d cp=%d allies=%d bosses=%d reward=%+v history=%+v errors=%v/%v", s.pos, m.kills, m.cp, allies, bosses, m.reward, history, m.saveError, err)
	}
	t.Logf("Sound of War: %d bajas en %.2f s, rango %s, %d CP", m.kills, m.elapsed, m.reward.Class, m.cp)
	if err := s.enterStage(9); err != nil {
		t.Fatal(err)
	}
	m = s.level.waves
	if m.cp != 0 || len(m.chargers.placements) != 0 || len(m.enemies) != 0 || m.finished {
		t.Fatal("restart carried battlefield state")
	}
	// Test all three inventory slots against the original cells table.
	// The earlier route earns CP through the actual chargers and kills.
	m.cp = 1650
	for i, cost := range []int{400, 600, 650} {
		before := m.cp
		if _, err := m.summon(s, i+1); err != nil {
			t.Fatal(err)
		}
		if len(m.enemies) != i+1 || m.cp != before-cost || m.target != -1 || m.wave != 0 {
			t.Fatal("summoning changed the scripted wave or charged the wrong CP", i, m.cp, m.wave)
		}
		c := &m.enemies[i]
		if !c.friendly || c.cellSlot != i+1 || c.enemyHP != m.data.Cells[i].Energy || m.skins[c.class].model.MeshCount == 0 {
			t.Fatal("missing allied cell or original appearance", c.class)
		}
		if _, err := m.summon(s, i+1); err != nil || len(m.enemies) != i+1 || m.cp != before-cost {
			t.Fatal("duplicate cell in an occupied slot", err)
		}
	}
	m.enemies[0].enemyHP = 0
	if _, err := m.summon(s, 1); err != nil || len(m.enemies) != 3 || m.cp != 0 {
		t.Fatal("summoned without CP", err)
	}
	m.update(s, float32(m.data.Limit), &state, false, false, false)
	after, err := readProgress(s.stageDirectory("009"))
	if !m.finished || m.reward.Class != "" || err != nil || after != history {
		t.Fatal("timeout changed stage record", after, err)
	}
}

func checkHolySpring(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(8); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	if m.data.Limit != 340 || s.level.minimap.texture.ID == 0 {
		t.Fatal("missing Holy Spring timer or minimap")
	}
	// Walk the two mazes at their lower floor elevations, through both
	// shafts and down the final ramp. No position resets or event shortcuts.
	route := [][2]float32{
		{0, 134}, {0, 124}, {0, 112}, {0, 104},
		{0, 94}, {0, 76}, {-12, 76}, {-12, 58}, {-24, 58}, {-24, 40}, {-12, 40}, {-12, 28}, {-6, 28}, {-6, 16}, {0, 16}, {0, 4}, {-18, 4}, {-18, 10}, {-24, 10}, {-24, 28}, {-36, 28}, {-36, 4}, {-48, 4}, {-48, 0},
		{-48, -6}, {-48, -12}, {-36, -12}, {-36, -6}, {-6, -6}, {-6, -12}, {0, -12}, {0, -30}, {-12, -30}, {-12, -18}, {-30, -18}, {-30, -24}, {-48, -24}, {-48, -48}, {-42, -48}, {-42, -60}, {-24, -60}, {-24, -72}, {-6, -72}, {-6, -90},
		{0, -90}, {0, -91}, {14, -91}, {55, -91}, {66, -91},
	}
	step := 0
	state := standing
	for frame := 0; !m.finished && frame < 20*m.data.Limit+2; frame++ {
		w := route[step]
		waypoint := rl.NewVector3(w[0], s.pos.Y, w[1])
		goal := waypoint
		move, cycle, jump := true, false, false
		if m.target >= 0 && m.enemies[m.target].enemyHP > 0 {
			c := &m.enemies[m.target]
			visible := c.canTarget(s.level, s.pos)
			goal = c.pos
			move = !visible || rl.Vector3Distance(s.pos, goal) > 6
			cycle = frame%10 == 0 && !visible
			if s.pos.Z > 116 && m.live() > 3 {
				angle := float64(frame) * .034
				goal = rl.NewVector3(8*float32(math.Cos(angle)), 20, 141+9*float32(math.Sin(angle)))
				cycle, move = frame%4 == 0 && !visible, true
			}
			if dodge, ok := sidestep(s, m, 1.7, 7); ok {
				goal, move = dodge, true
			}
			if c.class == "dragon" && !visible {
				goal, move = waypoint, true
				if rl.Vector3Distance(goal, s.pos) < .5 && step+1 < len(route) {
					step++
				}
			}
		} else if m.kills < 24 {
			move = false
		} else if (w != [2]float32{0, 104} || s.pos.Y < 1) && rl.Vector3Distance(s.pos, waypoint) < .6 && step+1 < len(route) {
			step++
		}
		if m.kills >= 24 && s.pos.Z > 102 && s.pos.Z < 140 {
			for _, d := range s.level.doors {
				if d.id == "stair01" {
					move = move && d.fraction == 1
					jump = d.fraction == 1 && !s.jumping && s.pos.Y >= 20
					break
				}
			}
		}
		if route[step] == [2]float32{0, -90} && s.pos.X > -5 && !s.jumping {
			jump = true
		}
		dir := rl.Vector3Subtract(goal, s.pos)
		dir.Y = 0
		s.jumpStep(.05, jump)
		if move && rl.Vector3Length(dir) > .18 {
			s.walkAtSpeed(rl.Vector3Normalize(dir), .05, 6.5)
		}
		updateCampaignRoute(m, s, .05, &state, frame%4 == 0, false, cycle)
	}
	history, err := readProgress(s.stageDirectory("008"))
	if m.kills != 35 || m.reward.Class == "" || !s.level.inRoom("room5", s.pos) || m.saveError != nil || err != nil || history.Clears != 1 || history.Gold != m.reward.Gold || history.Exp != m.reward.Exp {
		t.Fatalf("Holy Spring: pos=%v kills=%d reward=%+v history=%+v errors=%v/%v", s.pos, m.kills, m.reward, history, m.saveError, err)
	}
	t.Logf("Holy Spring: %d bajas en %.2f s, rango %s, %d HP", m.kills, m.elapsed, m.reward.Class, s.level.duel.playerHP)
}

func sidestep(s *scene, m *waveRun, aimRadius, reach float32) (rl.Vector3, bool) {
	for _, e := range m.enemies {
		if !e.friendly && e.enemyHP > 0 && e.attackWindup > 0 && rl.Vector3Distance(s.pos, e.aim) < aimRadius && rl.Vector3Distance(s.pos, e.pos) < reach {
			v := rl.Vector3Subtract(s.pos, e.pos)
			return rl.Vector3Add(s.pos, rl.NewVector3(-v.Z, 0, v.X)), true
		}
	}
	return rl.Vector3{}, false
}

func checkForbiddenArea(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterWaveStage(5); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	state := standing
	usedPortal := false
	for frame := 0; !m.finished && frame < 20*m.data.Limit+2; frame++ {
		goal := s.pos
		move, cycle, jump := false, false, false
		if m.target >= 0 && m.enemies[m.target].enemyHP > 0 {
			c := &m.enemies[m.target]
			if c.friendly {
				t.Fatal("ally selected as enemy")
			}
			goal = c.pos
			visible := c.canTarget(s.level, s.pos)
			move = !visible || rl.Vector3Distance(c.pos, s.pos) > 6
			cycle = frame%20 == 0 && !visible
		} else if m.hasGate {
			move = true
			goal = m.lastGate
			switch {
			case goal.X > 30:
				if s.pos.X >= 34 {
					goal = rl.NewVector3(60, 16, 19)
				}
			case goal.X > 20:
				if s.pos.X <= 28 {
					goal = rl.NewVector3(-6, 16, 74)
				}
			default:
				goal = rl.NewVector3(14, 1, 34)
				// The last kill can leave the mage against a different
				// section of the platform rail. Jump onto the return path.
				jump = s.pos.Y > 6 && frame%24 == 0
			}
			jump = jump || m.live() == 0 && rl.Vector3Distance(s.pos, m.lastGate) < 5
		}
		if s.pos.Y < 3 && len(s.level.teleports) > 0 {
			goal = worldPoint(s.level.teleports[len(s.level.teleports)-1].Origin)
			move = true
		}
		// Sidestep aimed attacks. No direct edits to health or position.
		if dodge, ok := sidestep(s, m, 2, 6); ok {
			goal, move = dodge, true
		}
		dir := rl.Vector3Subtract(goal, s.pos)
		dir.Y = 0
		s.jumpStep(.05, jump)
		if move && rl.Vector3Length(dir) > .2 {
			s.walkAtSpeed(rl.Vector3Normalize(dir), .05, 6.5)
		}
		below := s.pos.Y < 4
		updateCampaignRoute(m, s, .05, &state, frame%4 == 0, false, cycle)
		usedPortal = usedPortal || below && s.pos.Y > 15
	}
	history, err := readProgress(s.stageDirectory("005"))
	if !usedPortal || m.kills != 25 || m.reward.Class != "S" || m.saveError != nil || err != nil || history.Clears != 1 || history.Gold != 140 || history.Exp != 96 {
		t.Fatalf("stage 005: pos=%v warp=%v kills=%d rank=%v history=%+v errors=%v/%v", s.pos, usedPortal, m.kills, m.reward, history, m.saveError, err)
	}
	t.Logf("The Forbidden Area: %d bajas en %.2f s, rango %s", m.kills, m.elapsed, m.reward.Class)
}

func checkZadro(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterWaveStage(1); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	if m.data.Limit != 600 || m.data.Goal != 100 || len(m.skins) != 3 {
		t.Fatal("unexpected stage 1 setup")
	}
	const dt = float32(.05)
	state := standing
	// Walk through the timed doors; circle the room while attacking.
	entered := false
	hadGroup := false
	var angle float64
	for frame := 0; frame < 12010 && !m.finished; frame++ {
		goal := rl.NewVector3(0, 0, -62)
		if entered {
			goal.X = 8 * float32(math.Sin(angle))
			goal.Z += 8 * float32(math.Cos(angle))
			angle += float64(dt) * .75
		}
		direction := rl.Vector3Subtract(goal, s.pos)
		direction.Y = 0
		s.jumpStep(dt, false)
		if rl.Vector3Length(direction) > .2 {
			s.walkAtSpeed(rl.Vector3Normalize(direction), dt, 6.5)
		}
		if s.pos.Z < -54 {
			entered = true
		}
		updateCampaignRoute(m, s, dt, &state, frame%4 == 0, false, false)
		if m.live() > 1 && !hadGroup {
			a := m.target
			m.chooseTarget(s.pos, true)
			if a == m.target {
				t.Fatal("could not cycle targets")
			}
			hadGroup = true
		}
	}
	if !hadGroup || m.reward.Class != "S" || m.saveError != nil {
		t.Fatalf("stage 1: pos=%v room=%+v kills=%d hp=%d time=%.1f rank=%s pending=%v", s.pos, s.level.rooms["room2"], m.kills, s.level.duel.playerHP, m.elapsed, m.reward.Class, m.pending)
	}
	t.Logf("Zadro: %d bajas en %.2f s, %d HP", m.kills, m.elapsed, s.level.duel.playerHP)
	m.update(s, 1, &state, true, false, false)
	if err := s.enterWaveStage(1); err != nil {
		t.Fatal(err)
	}
	m = s.level.waves
	for _, tc := range []struct {
		kills, hp int
		rank      string
	}{{39, 100, ""}, {40, 100, "D"}, {50, 100, "C"}, {60, 100, "B"}, {70, 100, "A"}, {99, 0, ""}} {
		// Use a fresh run with the actual score table to cover the timer
		// boundaries independently of the full combat route above.
		run := waveRun{data: m.data, kills: tc.kills}
		s.level.duel.playerHP = tc.hp
		run.update(s, 600, &state, false, false, false)
		run.update(s, 1, &state, false, false, false)
		if !run.finished || run.reward.Class != tc.rank || run.saveError != nil {
			t.Fatalf("kills %d, hp %d: reward %+v", tc.kills, tc.hp, run.reward)
		}
	}
	p, err := readProgress(s.stageDirectory("001"))
	if err != nil || p.Clears != 5 || p.Gold != 276 || p.Exp != 88 {
		t.Fatal("incorrect stage receipts", p, err)
	}
	if err := s.nextArena(); err != nil || s.level.name != "Cage" {
		t.Fatal("return from stage 1", err)
	}
}

// Exercise the playable route rather than calling the win trigger directly.
// The temple route includes the bridge, both elevations of the ravine and
// the WLD return pad. The maze routes include the scripted floor markers.
func checkTimeAttack(t *testing.T, s *scene, id int) {
	t.Helper()
	if err := s.enterWaveStage(id); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	route := [][2]float32{{202, -32}, {195, -11}, {187, -4}, {176, -4}, {94, -4}, {83, -4}, {74, 4}, {68, 10}, {68, 22}, {68, 102}, {68, 110}, {65, 120}, {55, 127}, {48, 128}, {36, 128}, {-50, 128}}
	kills := 19
	secretTemple := id == 6 || id == 10
	if secretTemple {
		route = append(route, [2]float32{-76, 128}, [2]float32{-88, 128}, [2]float32{-100, 126}, [2]float32{-107, 119})
		kills = 61
	}
	if id == 10 {
		kills = 75
		if m.data.Limit != 540 || m.data.Ranks[0].Value != 210 || s.level.minimap.texture.ID == 0 {
			t.Fatal("incorrect Temple III timer, S rank or minimap")
		}
	}
	maze := id == 3 || id == 7
	if maze {
		route = [][2]float32{{-173, -173}, {-128, -173}, {-128, -128}, {-83, -128}, {-38, -128}, {-38, -173}}
		kills = 28
	}
	if id == 7 {
		route = append(route[:4], [2]float32{-83, -173}, [2]float32{-83, -128}, [2]float32{-83, -83})
		kills = 45
	}
	step := 0
	state := standing
	for frame := 0; !m.finished && frame < 20*m.data.Limit+2; frame++ {
		waypoint := route[step]
		goal := rl.NewVector3(waypoint[0], 0, waypoint[1])
		move, cycle, jump := true, false, false
		switch {
		case m.target >= 0 && m.enemies[m.target].enemyHP > 0:
			c := &m.enemies[m.target]
			goal = c.pos
			move = !c.canTarget(s.level, s.pos) || rl.Vector3Distance(goal, s.pos) > 6
			if !maze && s.pos.Y > -10 && goal.Y < -15 {
				for _, other := range m.enemies {
					if other.enemyHP > 0 && other.pos.Y > -5 {
						cycle = true
						break
					}
				}
				if !cycle {
					goal = rl.NewVector3(146, 0, 3)
					move = true
					jump = s.pos.Z > -2 && s.pos.Y > -3
				}
			}
		case !maze && s.pos.Y < -10:
			for _, w := range s.level.teleports {
				if w.Origin[1] < -10 {
					goal = worldPoint(w.Origin)
					break
				}
			}
		default:
			if rl.Vector3Distance(rl.NewVector3(s.pos.X, 0, s.pos.Z), goal) < 1 && step+1 < len(route) {
				step++
			}
		}
		if e, ok := s.locateMarker(); ok {
			goal = worldPoint(e.Position)
			move = true
		}
		if secretTemple {
			// Dodge in the open, but stay on the bridge until the
			// remaining opponents are on the floor of the ravine.
			if !s.jumping && (s.pos.Y < -15 || m.wave != 2) {
				if dodge, ok := sidestep(s, m, 3, 8); ok {
					goal, move = dodge, true
				}
			}
			if id == 10 && m.wave == 2 && s.pos.Y > -3 {
				// Strafe along the bridge when the Blazers aim at it.
				if dodge, ok := sidestep(s, m, 2, 8); ok {
					goal = rl.NewVector3(s.pos.X+float32(math.Copysign(4, float64(dodge.X-s.pos.X))), s.pos.Y, -4)
					move = true
				}
			}
			if m.wave == 3 && m.live() > 0 && s.pos.Z > 45 {
				angle := float64(frame) * .035
				goal = rl.NewVector3(68+8*float32(math.Cos(angle)), 0, 64+8*float32(math.Sin(angle)))
				move = true
				cycle = frame%4 == 0 && m.target >= 0 && !m.enemies[m.target].canTarget(s.level, s.pos)
			}
			// Rejoin the center aisle after strafing around the last pack.
			if m.live() == 0 && step == 9 && s.pos.Z > 45 && s.pos.Z < 80 && abs32(s.pos.X-68) > .5 {
				goal = rl.NewVector3(68, 0, s.pos.Z)
			}
			if step == len(route)-1 && s.pos.Z < 20 && m.live() == 0 {
				move = false
			}
		}
		if id == 7 && step == 5 && s.pos.Z < -158 && m.target >= 0 && m.live() > 0 {
			// Use the central platforms to get a clear shot at each side.
			if _, locating := s.locateMarker(); !locating {
				target := &m.enemies[m.target]
				goal = target.pos
				if abs32(s.pos.Z-goal.Z) > 3 {
					goal.X = -83
				}
				move = !target.canTarget(s.level, s.pos)
				if move && frame%4 == 0 && s.pos.Y >= 0 {
					for _, other := range m.enemies {
						if other.enemyHP > 0 && other.canTarget(s.level, s.pos) {
							cycle = true
							break
						}
					}
				}
			}
		}
		if id == 7 && s.pos.Y < -3 {
			if pad, ok := s.routePortal(); ok {
				goal, move = worldPoint(pad.Origin), true
			}
		}
		if id == 7 && s.pos.Z > -99 {
			if dodge, ok := sidestep(s, m, 2, 7); ok {
				goal, move = dodge, true
			}
		}
		dir := rl.Vector3Subtract(goal, s.pos)
		dir.Y = 0
		if id == 7 && s.pos.Z < -158 && s.pos.X > -98 && s.pos.X < -68 && s.pos.Y > -.2 && rl.Vector3Length(dir) > .4 {
			// Jump at each lip. Brake in the air when the next step
			// would overshoot the small middle landing.
			ahead := rl.Vector3Add(s.pos, rl.Vector3Scale(rl.Vector3Normalize(dir), .5))
			floor := s.level.hit(rl.Vector3Add(ahead, up), down)
			if floor.Hit && floor.Point.Y < -3 {
				jump = !s.jumping
				if s.jumping && s.verticalSpeed < 0 && s.level.hit(rl.Vector3Add(s.pos, up), down).Point.Y > -1 {
					move = false
				}
			}
		}
		s.jumpStep(.05, jump)
		if move && rl.Vector3Length(dir) > .15 {
			s.walkAtSpeed(rl.Vector3Normalize(dir), .05, 6.5)
		}
		updateCampaignRoute(m, s, .05, &state, frame%4 == 0, false, cycle)
	}
	if m.reward.Class == "" || m.kills != kills || m.saveError != nil {
		t.Fatalf("%s: reward=%v kills=%d hp=%d pos=%v time=%.2f", m.data.Name, m.reward, m.kills, s.level.duel.playerHP, s.pos, m.elapsed)
	}
	t.Logf("%s: %s, %.2f s, %d bajas, %d HP", m.data.Name, m.reward.Class, m.elapsed, m.kills, s.level.duel.playerHP)
	m.update(s, 1, &state, false, false, false)
	if err := s.enterWaveStage(id); err != nil {
		t.Fatal(err)
	}
	retry := s.level.waves
	retry.update(s, float32(retry.data.Limit), &state, false, false, false)
	if !retry.finished || retry.reward.Class != "" {
		t.Fatal("timeout should lose timed stage")
	}
	p, err := readProgress(s.stageDirectory(fmt.Sprintf("%03d", id)))
	if err != nil || p.Clears != 1 || p.Gold != m.reward.Gold || p.Exp != m.reward.Exp {
		t.Fatal("incorrect stage history", p, err)
	}
	if err := s.nextArena(); err != nil || s.level.name != "Cage" {
		t.Fatal("return from timed stage", err)
	}
}

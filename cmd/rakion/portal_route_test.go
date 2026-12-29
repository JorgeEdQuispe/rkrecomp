package main

import (
	"fmt"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestLinkedPortalRoute(t *testing.T) {
	m := &waveRun{data: &rkassets.WaveStage{ID: 47, Events: map[string]rkassets.StageEvent{
		"switch:goal": {Action: "locate", Target: "room4_m01"},
		"switch:room": {Action: "entered", Subjects: []string{"room2"}},
	}}}
	g := &geometry{waves: m, rooms: map[string][]rkassets.RoomBounds{}}
	for i := 1; i <= 4; i++ {
		x := float32(i * 20)
		g.rooms[fmt.Sprintf("room%d", i)] = []rkassets.RoomBounds{{
			Min: [3]float32{x - 6, 0, -6}, Max: [3]float32{x + 6, 8, 6},
		}}
	}
	port := func(x, to float32) rkassets.WorldTeleport {
		return rkassets.WorldTeleport{Origin: [3]float32{x, 1, 0}, Destination: [3]float32{to, 1, 0}}
	}
	s := &scene{level: g, pos: rl.NewVector3(20, 0, -6.18)}
	m.arm("switch:goal")
	// The player can walk beyond the authored trigger. Let the minimap
	// guide them there without firing the room's actual entry switch.
	if g.portalRoom(s.pos) != "room1" || g.inRoom("room1", s.pos) || g.portalRoom(rl.NewVector3(20, 0, -7)) != "" {
		t.Fatal("portal navigation changed the trigger or missed the floor edge")
	}
	check := func(x float32) {
		t.Helper()
		w, ok := s.routePortal()
		if ok != (x != 0) || w.Origin[0] != x {
			t.Fatalf("from %v: got %+v, %t, want portal at x=%g", s.pos, w, ok, x)
		}
	}
	// The nearest link leads to a dead end. A reverse link to this room
	// and a same-room recovery pad must not be treated as shortcuts.
	g.teleports = []rkassets.WorldTeleport{port(20, 40), port(21, 20), port(80, 20), port(63, 80), port(26.25, 60)}
	check(26.25)
	g.teleports = append(g.teleports, port(25, 80), port(17, 80))
	check(17)
	m.enemies = []stageCreature{{room: "room1", encounter: encounter{enemyHP: 1}}}
	check(0)
	m.enemies[0].friendly = true
	check(17)
	m.arm("switch:room")
	check(20)
	s.pos.X = 40
	check(0)
	s.pos.X = 60
	check(63)
	s.pos.X = 80
	check(0)
}

func TestBridgeRecoveryRoute(t *testing.T) {
	m := &waveRun{data: &rkassets.WaveStage{ID: 48, Events: map[string]rkassets.StageEvent{
		"switch:cross": {Action: "entered", Target: "room5", Subjects: []string{"room5"}},
	}}}
	m.arm("switch:cross")
	recovery := rkassets.WorldTeleport{Origin: [3]float32{13, .78, 67}, Destination: [3]float32{-20, 8, 68}}
	exit := rkassets.WorldTeleport{Origin: [3]float32{22.8, 9, 69.5}, Destination: [3]float32{50, 9.25, 67.6}}
	g := &geometry{
		waves: m,
		rooms: map[string][]rkassets.RoomBounds{
			"room4": {{Min: [3]float32{-25, 0, 50}, Max: [3]float32{26, 16, 85}}},
			"room5": {{Min: [3]float32{30, 8, 50}, Max: [3]float32{76, 16, 85}}},
		},
		teleports: []rkassets.WorldTeleport{exit, recovery},
	}
	s := &scene{level: g, pos: rl.NewVector3(23, .5, 70)}
	if w, ok := s.routePortal(); !ok || w != recovery {
		t.Fatalf("below the bridge: got %+v, want %+v", w, recovery)
	}
	s.pos.Y = 8
	if w, ok := s.routePortal(); !ok || w != exit {
		t.Fatalf("on the bridge: got %+v, want %+v", w, exit)
	}
	// The far hall may already have spawned behind the sealed door.
	// Keep this player's combat target, but point out the reachable guard.
	m.enemies = []stageCreature{
		{room: "room5", encounter: encounter{enemyHP: 25, pos: rl.NewVector3(60, 8, 66)}},
		{room: "room4", encounter: encounter{enemyHP: 25, pos: rl.NewVector3(19, .5, 67)}},
	}
	m.target = 0
	s.pos.X = -20
	if q := s.lumanRoute(); q.guard != &m.enemies[1] || q.text == "" || m.target != 0 {
		t.Fatal("remote target hid lower guard", q)
	}
	if _, ok := s.routePortal(); ok {
		t.Fatal("sent player back without clearing the floor")
	}
	guest := &scene{level: g, pos: rl.NewVector3(54, 8, 64)}
	if q := guest.lumanRoute(); q.text != "" {
		t.Fatal("guest already in the hall received another player's hint")
	}
	m.enemies[1].enemyHP = 0
	if w, ok := s.routePortal(); !ok || w != exit {
		t.Fatal("return pad missing at far side of the bridge")
	}
	s.pos.Y = .5
	if w, ok := s.routePortal(); !ok || w != recovery {
		t.Fatal("lower floor should first return to bridge")
	}
	m.finished = true
	if _, ok := s.routePortal(); ok {
		t.Fatal("showed a portal after results")
	}
}

func TestZadroBalconyIsNotASideRoom(t *testing.T) {
	m := &waveRun{data: &rkassets.WaveStage{ID: 44, Events: map[string]rkassets.StageEvent{
		"switch:side": {Action: "locate", Target: "sroom1_start"},
	}}}
	m.arm("switch:side")
	balcony := rkassets.WorldTeleport{Origin: [3]float32{12.75, 1.5, -13.25}, Destination: [3]float32{8, 16, -20.5}}
	side := rkassets.WorldTeleport{Origin: [3]float32{21.75, 1, -5}, Destination: [3]float32{64, 0, -10}}
	s := &scene{level: &geometry{
		waves: m,
		rooms: map[string][]rkassets.RoomBounds{
			"room1":  {{Min: [3]float32{-23, 0, -24}, Max: [3]float32{23, 20, 24}}},
			"sroom1": {{Min: [3]float32{48, 0, -56}, Max: [3]float32{80, 12, -5}}},
		},
		teleports: []rkassets.WorldTeleport{balcony, side},
	}}
	m.enemies = []stageCreature{{room: "room1", encounter: encounter{enemyHP: 10}}}
	if w, ok := s.routePortal(); ok {
		t.Fatalf("sent the player to %+v during the opening fight", w)
	}
	m.enemies[0].enemyHP = 0
	if w, ok := s.routePortal(); !ok || w != side {
		t.Fatalf("hall cleared, got %+v, want %+v", w, side)
	}
}

func TestThoraRoomEightJump(t *testing.T) {
	w := rkassets.WorldTeleport{
		Origin: [3]float32{-46.13, 4.25, -165}, Width: 2, Height: 3,
		Destination: [3]float32{-128, .21, -82.5},
	}
	m := &waveRun{data: &rkassets.WaveStage{ID: 27, Map: "levelssv/stageb/stageb.wld"}}
	trigger := m.portalTrigger(w)
	p := worldPoint(w.Origin)
	for _, outside := range []rl.Vector3{
		{X: p.X, Z: p.Z}, {X: p.X, Y: 2.3, Z: p.Z},
		{X: p.X + 1.33, Y: 2.4, Z: p.Z}, {X: p.X, Y: p.Y + w.Height + .01, Z: p.Z},
	} {
		if trigger.contains(outside) {
			t.Errorf("entered Thora without touching the pad at %v", outside)
		}
	}
	for _, fps := range []int{20, 30, 60, 120, 240} {
		var entered bool
		for frame := 0; frame < fps; frame++ {
			sec := float32(frame) / float32(fps)
			p.Y = jumpSpeed*sec - .5*gravity*sec*sec
			if trigger.contains(p) && abs32(p.Y-trigger.center.Y) < trigger.half[1] {
				entered = true
				break
			}
		}
		if !entered {
			t.Errorf("unreachable pad at %d FPS", fps)
		}
	}
	w.Origin[1] = 4
	if m.portalTrigger(w) != warpTrigger(w) {
		t.Fatal("changed the ordinary portals")
	}
}

func TestStageFallUsesLastEntry(t *testing.T) {
	m := &waveRun{
		data: &rkassets.WaveStage{Map: "levelssv/stagee/stagee.wld", Start: [3]float32{-9.13, 14.51, -2.88}},
		cp:   140, kills: 33, elapsed: 80,
	}
	s := &scene{level: &geometry{waves: m, duel: encounter{playerHP: 57}}, pos: rl.NewVector3(-12, -31, -24)}
	s.cameraFollowing, s.jumping, s.verticalSpeed = true, true, -22
	if !m.recoverStageFall(s) || s.pos != worldPoint(m.data.Start) || s.jumping || s.verticalSpeed != 0 || s.cameraFollowing {
		t.Fatal("did not recover from below the entrance hall")
	}
	m.lastPortal = &rkassets.WorldTeleport{Destination: [3]float32{-20, 8, 68}, Heading: 90}
	s.pos = rl.NewVector3(8, .5, 68)
	if m.recoverStageFall(s) {
		t.Fatal("replaced a legitimate drop from the bridge")
	}
	m.data.Map = "levelssv/stageb/stageb.wld"
	s.level.rooms = map[string][]rkassets.RoomBounds{
		"room3": {{Min: [3]float32{-98, -8, -204}, Max: [3]float32{-68, 20, -158}}},
	}
	s.pos = rl.NewVector3(-84, -8, -198)
	if m.recoverStageFall(s) {
		t.Fatal("skipped the lower portal in Thora")
	}
	m.lastPortal = &rkassets.WorldTeleport{Destination: [3]float32{-37.88, .25, -173}, Heading: 180}
	s.pos = rl.NewVector3(-164, -9.3, -181)
	if !m.recoverStageFall(s) || s.pos != worldPoint(m.lastPortal.Destination) || s.facing != 180 || !s.jumping {
		t.Fatal("did not use the last portal exit")
	}
	if s.level.duel.playerHP != 57 || m.kills != 33 || m.cp != 140 || m.elapsed != 80 || m.finished {
		t.Fatal("recovered health, resources or stage progress")
	}
	m.data.Map = "levelssv/stageg/stageg.wld"
	s.pos.Y = -76
	if m.recoverStageFall(s) {
		t.Fatal("interrupted a plunge in Holy Spring")
	}
}

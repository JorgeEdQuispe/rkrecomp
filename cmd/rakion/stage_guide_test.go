package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Build the wire representation independently of the Python editing tool.
func testTracks(tracks ...[]routeFrame) []byte {
	n := len(tracks[0])
	out := binary.LittleEndian.AppendUint32([]byte{'R', 'K', 1, byte(len(tracks))}, uint32(n))
	for _, track := range tracks {
		var frames bytes.Buffer
		for _, f := range track {
			for _, value := range []any{f.walk.X, f.walk.Z, f.buttons, f.yaw, f.pitch} {
				if err := binary.Write(&frames, binary.LittleEndian, value); err != nil {
					panic(err)
				}
			}
		}
		for col := range 26 {
			for i := col; i < frames.Len(); i += 26 {
				out = append(out, frames.Bytes()[i])
			}
		}
	}
	return out
}

func TestGuideFrameValidation(t *testing.T) {
	good := []routeFrame{
		{walk: rl.Vector3{X: 1}, buttons: heldPrimary | pressPrimary, yaw: math.Pi, pitch: 1.45},
		{walk: rl.Vector3{Z: -1}, buttons: heldPrimary, yaw: -6.00000000000001, pitch: -1.1},
		{buttons: releasePrimary},
	}
	encoded := testTracks(good)
	tracks, err := decodeControls(encoded, 1, false)
	if err != nil || len(tracks) != 1 || !slices.Equal(good, tracks[0]) {
		t.Fatal(tracks, err)
	}
	badMagic, badVersion := bytes.Clone(encoded), bytes.Clone(encoded)
	badMagic[0], badVersion[2] = 'X', 2
	for _, bad := range [][]byte{nil, encoded[:7], encoded[:len(encoded)-1], append(bytes.Clone(encoded), 0),
		badMagic, badVersion, testTracks(nil), testTracks(good, good),
		[]byte("RK\x01\x01\xff\xff\xff\xff")} {
		if _, err := decodeControls(bad, 1, false); err == nil {
			t.Error("accepted malformed recording", bad)
		}
	}
	for _, bad := range [][]routeFrame{
		{{walk: rl.Vector3{X: 1, Z: 1}}}, {{walk: rl.Vector3{X: float32(math.NaN())}}},
		{{yaw: math.NaN()}}, {{yaw: math.Inf(-1)}}, {{pitch: -2}}, {{pitch: math.NaN()}},
		{{buttons: heldSecondary}}, {{buttons: heldPrimary}}, {{buttons: jumpButton}, {buttons: jumpButton}}, {good[0], {}},
	} {
		if _, err := decodeControls(testTracks(bad), 1, false); err == nil {
			t.Error("accepted invalid controls", bad)
		}
	}
}

func TestV292StageGuide(t *testing.T) {
	var src scene
	initCageScene(t, &src)
	if err := src.enterStage(2); err != nil {
		t.Fatal(err)
	}
	base, hero, start := src.level, src.actor, src.pos
	src.level.duel.playerHP = 77
	// The guide must ignore the host's selected class, gear and team.
	src.cellTeam = rkassets.CellTeam{"golem", "taurus", "blazer"}
	for _, id := range []int{4, 46} {
		r, err := newStageGuide(&src, id, 1, guideArcher)
		if err != nil {
			t.Fatal(err)
		}
		s := r.world
		if s == &src || s.progressDir != "" || s.actor.class.id != "battlebow" || s.actor.weaponSlot != 1 || s.level == src.level || s.level.duel.playerHP != 130 {
			t.Fatal("shared guide state")
		}
		r.paused = true
		if r.tick(&src, .2) != 0 || r.next != 0 {
			t.Fatal("pause advanced the guide")
		}
		r.jumpTo(&src, 180)
		seek := func() {
			t.Helper()
			for r.next < r.seek && r.fail == "" {
				r.tick(&src, 0)
			}
			if r.fail != "" {
				t.Fatal(r.fail)
			}
		}
		seek()
		was := s.pos
		r.takeControl(&src)
		if !r.manual || s.watchingGuide() || s.controls != src.controls {
			t.Fatal("takeover")
		}
		for range 15 {
			s.stepPlayer(.05, rl.NewVector3(1, 0, 0), padMotion{}, nil, false, false)
		}
		r.jumpTo(&src, 180)
		seek()
		if r.next != 180 || r.world.pos != was || r.world == s || !r.world.watchingGuide() {
			t.Fatal("failed to resume", was, r.world.pos)
		}
		r.jumpTo(&src, 100)
		seek()
		if r.next != 100 {
			t.Fatal("rewind")
		}
		// Even an accidentally supplied save path cannot grant rewards.
		r.world.progressDir = src.progressDir
		r.jumpTo(&src, r.length())
		seek()
		if !r.finished() || r.world.level.duel.playerHP <= 0 {
			t.Fatal("guide did not win", id)
		}
		r.close()
		if src.actor != hero || src.level != base || src.level.duel.playerHP != 77 || src.pos != start || src.level.waves.elapsed != 0 {
			t.Fatal("guide changed host")
		}
		if entries, err := os.ReadDir(src.progressDir); err != nil || len(entries) != 0 {
			t.Fatal("guide credited progress", entries, err)
		}
	}
}

func TestSoloGuideButtons(t *testing.T) {
	const second = heldSecondary | pressSecondary
	if !validRouteButtons(second, 0, 0, false) ||
		!validRouteButtons(heldSecondary, second, 0, false) ||
		!validRouteButtons(releaseSecondary, heldSecondary, 0, false) ||
		!validRouteButtons(swapButton, 0, 0, false) {
		t.Fatal("lost a secondary attack or weapon change")
	}
	for _, bad := range []struct {
		now, prev uint16
		seat      int
	}{
		{second, second, 0}, {heldSecondary, 0, 0}, {releaseSecondary, 0, 0}, {0, second, 0},
		{swapButton, swapButton, 0}, {swapButton | chaosButton, 0, 0},
		{second, 0, 1}, {swapButton, 0, 1}, {2 * swapButton, 0, 0},
	} {
		if validRouteButtons(bad.now, bad.prev, bad.seat, false) {
			t.Fatalf("accepted %+v", bad)
		}
	}
	for _, h := range []int{-1, len(classes)} {
		if _, err := readSoloRoute(1, h); err == nil {
			t.Fatalf("accepted class %d", h)
		}
	}
	if _, err := readGuideTracks(1, 2, 0); err == nil {
		t.Fatal("changed party actors without a matching recording")
	}
}

func TestGuideAttackFollowsPlayer(t *testing.T) {
	s := scene{actor: &geometry{class: &classes[0], weaponSlot: 1}, level: &geometry{}}
	d := &s.level.duel
	check := func(want string) {
		t.Helper()
		if got := guideAttack(&s); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	// The same mouse button can charge a spell, fail on cooldown, or
	// select a rising attack during a fall.
	check("")
	s.level.cast = mageCast{charging: magicBomb, held: fireBallCharge / 2}
	check("Cargar bomba   50 %")
	s.level.cast = mageCast{}
	d.playerAttack, d.playerWait = attacking, .4
	check("Lanzar bomba")
	d.playerAttack = castingFireBall
	check("Lanzar bola de fuego")
	d.playerAttack = struckStanding
	check("")
	d.playerAttack = fallBack
	check("Recuperarse")
	d.wakeChoice = riseAttack
	check("Levante ofensivo")
	d.playerAttack = riseAttack
	check("Levante ofensivo")
	s.actor.weaponSlot = 0
	d.playerAttack = projection
	check("W W + clic   Púas")
	d.playerAttack = chargedStrike
	check("Bendición curativa")
	d.playerWait = 0
	check("")
	d.chargeTime = .5
	check("Cargar curación")

	d.chargeTime = 0
	s.actor.class, s.actor.weaponSlot = &classes[guideArcher], 1
	d.bowDrawn, d.bowHeld = true, bowDrawTime/2
	check("Tensar arco   50 %")
	d.bowDrawn, d.playerWait, d.playerAttack = false, .95, attacking
	check("Disparar flecha")
	d.playerWait = 0
	check("")
	s.actor.class = &classes[1]
	d.bowDrawn = true
	check("Apuntar " + classes[1].gear[1].label)
	d.bowDrawn, d.playerWait = false, .7
	check("Lanzar " + classes[1].gear[1].label)
	s.actor.class = &classes[4]
	check("Lanzar " + classes[4].gear[1].label)
	d.playerAttack = jumpStrike
	check("Ataque en salto")
	s.actor.class = &classes[2]
	d.playerAttack = runningThrow
	check("Abanico de shurikens")
	d.playerAttack, d.playerWait, d.chargeTime = standing, 0, rainCharge+.15
	check("Cargar lluvia   100 %")
	d.playerAttack, d.playerWait, d.chargeTime = fallingStars, .4, 0
	check("Lluvia de shurikens")
	s.actor.chaosForm = &geometry{class: s.actor.class}
	s.level.waves = &waveRun{chaosUntil: 2}
	d.playerAttack = phoenix
	check(chaosTechniques["ninja"][2])
	d.chaos.charge = chaosChargeTime / 2
	check("Cargar Caos   50 %")
}

func TestV292SoloGuideClasses(t *testing.T) {
	var src scene
	initCageScene(t, &src)
	src.leftShoulder = true
	level, actor, player, location := src.level, src.actor, src.level.duel.playerHP, src.pos
	if src.guideHero(1) != 0 || src.guideHero(2) != guideArcher {
		t.Fatal("incorrect guide for selected mode")
	}
	r, err := newStageGuide(&src, 12, 1, src.guideHero(1))
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	r.paused, r.rate = true, 1
	seek := func(at int) {
		t.Helper()
		r.jumpTo(&src, at)
		for r.next < r.seek && r.fail == "" {
			r.tick(&src, 0)
		}
		if r.fail != "" || r.next != at {
			t.Fatalf("class %d: wanted %d, got %d: %s", r.hero, at, r.next, r.fail)
		}
	}
	// Interrupt an actual Fire Ball charge, then restore that exact state
	// by replaying the same inputs with a new actor.
	charging := 0
	for i, f := range r.tracks[0] {
		if f.buttons&heldSecondary != 0 && f.buttons&pressSecondary == 0 {
			charging = i + 1
			break
		}
	}
	if charging == 0 {
		t.Fatal("missing mage charge")
	}
	seek(charging)
	if r.world.level.cast.charging != fireBall || !strings.Contains(r.caption(), "bola de fuego") {
		t.Fatalf("unexpected spell: %q", r.caption())
	}
	before := r.world
	r.takeControl(&src)
	if !r.manual || before.level.cast.charging != noSpell || before.level.cast.held != 0 || before.level.duel.chargeTime != 0 || before.level.duel.bowDrawn {
		t.Fatal("left a charge active on takeover")
	}
	if r.changeHero(&src, 2) == nil || r.world != before {
		t.Fatal("class switch during free practice")
	}
	seek(charging)
	if r.world == before || r.world.level.cast.charging != fireBall {
		t.Fatal("lost charge when restoring the guide")
	}
	r.paused = true
	for hero := range classes {
		if err := r.changeHero(&src, hero); err != nil {
			t.Fatal(err)
		}
		s := r.world
		if s.classIndex() != hero || s.actor.weaponSlot != 1 || s.guide != r || !r.paused || r.rate != 1 || r.next != 0 || r.seek != 0 || r.manual || s.progressDir != "" || len(r.waveMarks) != 0 || r.findWave {
			t.Fatalf("class %d: shared or stale playback state", hero)
		}
		if !strings.Contains(r.caption(), classes[hero].gear[1].label) {
			t.Fatal(r.caption())
		}
		if !s.leftShoulder || s.framing.side >= 0 || s.level.waves.elapsed != 0 {
			t.Fatalf("class %d: changed shoulder or advanced before play", hero)
		}
		checkGuideStart(t, r)
		if err := r.changeHero(&src, len(classes)); err == nil || r.world != s || r.hero != hero {
			t.Fatal("invalid hero replaced the current guide")
		}
		seek(100)
		pos := s.pos
		seek(20)
		seek(100)
		if r.world == s || r.world.pos != pos || r.world.classIndex() != hero {
			t.Fatal("rewind changed class or movement")
		}
		seek(r.length())
		if !strings.Contains(r.caption(), "Victoria") {
			t.Fatal(r.caption())
		}
	}
	if src.actor != actor || src.level != level || src.pos != location || src.level.duel.playerHP != player {
		t.Fatal("guide changed the host")
	}
	if entries, err := os.ReadDir(src.progressDir); err != nil || len(entries) > 0 {
		t.Fatal("guide modified the profile", err)
	}
}

func checkGuideStart(t *testing.T, r *stageGuide) {
	t.Helper()
	for seat := range r.tracks {
		b := r.world.localView(seat)
		if r.next != 0 || !b.cameraFollowing || b.lastCamera.Fovy <= 0 || b.lastCamera != b.viewCamera() ||
			rl.Vector3Distance(b.target, b.pos) > 3 {
			t.Fatalf("stage %d, seat %d: frame zero at %v, camera pivot %v", r.id, seat, b.pos, b.target)
		}
	}
}

func TestGuideSeekPreview(t *testing.T) {
	s := &scene{level: &geometry{}}
	r := stageGuide{world: s, seek: 10 * routeHz}
	s.level.minimap.texture.ID = 1
	if r.seekMap() {
		t.Fatal("map flashed on a short skip")
	}
	r.seek = 30 * routeHz
	if !r.seekMap() || r.worldDelta(3, true) != 0 {
		t.Fatal("long jumps should simulate without drawing the world")
	}
	r.next = r.seek - 1
	if !r.seekMap() || r.worldDelta(2, true) != 0 {
		t.Fatal("preview disappeared early")
	}
	r.seek = r.next
	if r.seekMap() || r.worldDelta(.5, false) != 5.5 || r.worldDelta(0, false) != 0 {
		t.Fatal("scenery should catch up exactly once when a search stops")
	}
	r.seek += 30 * routeHz
	r.mapView = tacticalMap
	if r.seekMap() {
		t.Fatal("search preview obscured the tactical map")
	}
	r.mapView = radarMap
	s.level.minimap.texture.ID = 0
	if r.seekMap() {
		t.Fatal("missing map should retain the world view")
	}
}

func TestV292GuideWaveNavigation(t *testing.T) {
	var src scene
	initCageScene(t, &src)
	for _, stage := range []struct{ id, players int }{{4, 1}, {6, 3}, {12, 1}} {
		r, err := newStageGuide(&src, stage.id, stage.players, guideArcher)
		if err != nil {
			t.Fatal(err)
		}
		visit := func(step int) {
			t.Helper()
			r.seekWave(&src, step)
			for r.next < r.seek && r.fail == "" {
				r.tick(&src, 0)
			}
			if !r.paused || r.findWave || r.fail != "" || r.seek != r.next {
				t.Fatalf("stage %d: incomplete seek at %d/%d: %s", stage.id, r.next, r.seek, r.fail)
			}
		}
		start := r.waveNumber()
		visit(1)
		frame, pos, wave := r.next, r.world.pos, r.waveNumber()
		if r.finished() || frame == 0 || wave <= start || len(r.waveMarks) != 1 {
			t.Fatalf("stage %d: missing first mark, wave %d, frame %d, marks %v", stage.id, wave, frame, r.waveMarks)
		}
		visit(-1)
		if r.next != 0 || r.waveNumber() != start {
			t.Fatal("previous command skipped the beginning")
		}
		checkGuideStart(t, r)
		visit(1)
		if r.next != frame || r.world.pos != pos || r.waveNumber() != wave || len(r.waveMarks) != 1 {
			t.Fatal("changed the mark on replay")
		}
		r.seekWave(&src, 1)
		r.jumpTo(&src, frame)
		if r.findWave || r.next != frame || r.seek != frame {
			t.Fatal("pending wave search survived cancellation")
		}
		visit(1)
		if r.next <= frame {
			t.Fatal("failed to advance beyond a known mark")
		}
		visit(-1)
		if r.next != frame {
			t.Fatal("lost the previous wave")
		}
		r.close()
	}
}

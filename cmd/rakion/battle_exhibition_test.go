package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestExhibitionLineup(t *testing.T) {
	o := modeOptions{seats: 10}
	o.rounds[0] = 3
	line := &o.lineups[0]
	line.toggleLocal(3, 10)
	line[3].profile = 2
	line[3].cell = 4
	line[5].classNumber = 4
	original := *line
	o.editExhibition(0)
	e := o.editor
	if !e.cpu || e.seat != 0 || e.rounds != 3 || e.draft[3].profile != 0 || e.draft[3].guest || e.draft[3].cell != 4 || e.draft[5].classNumber != 4 {
		t.Fatal("lost formation or retained a local profile", e)
	}
	if e.draft.exhibitionHero(2) != 2 {
		t.Fatal("automatic first class")
	}
	e.draft[0] = botSlot{difficulty: veteranBot, classNumber: 5}
	e.setTeamLevels(10)
	if e.draft.exhibitionHero(2) != 4 {
		t.Fatal("explicit first class")
	}
	for _, p := range e.draft {
		if p.difficulty != veteranBot {
			t.Fatal("did not apply level to all seats")
		}
	}
	e.seat = 9
	o.exhibitions[0] = *e
	o.seats = 2
	o.editExhibition(0)
	if o.editor.seat != 1 || o.editor.draft[0].classNumber != 5 || *line != original {
		t.Fatal("resizing the exhibition changed the human lineup")
	}
	o.editor.draft[0].classNumber = 1
	o.editExhibition(0)
	if o.editor.draft[0].classNumber != 5 {
		t.Fatal("discarded edit leaked")
	}
}

func TestExhibitionTeams(t *testing.T) {
	o := modeOptions{seats: 7}
	o.editExhibition(1)
	if o.seats != 7 || battleChoices[o.editor.mode].key != soloBattle {
		t.Fatal("rounded up an individual battle")
	}
	o.editExhibition(0)
	if o.seats != 8 {
		t.Fatal("uneven teams on quick entry")
	}
	e := o.editor
	e.seat = 3
	e.draft[3] = botSlot{classNumber: 5, cell: -1, difficulty: veteranBot}
	e.draft[1].cell = 1
	e.setSideLevel(o.seats)
	line := e.draft
	const hero = 3
	e.mirrorRoster(0, hero, o.seats)
	for i := range o.seats {
		if i%2 == 1 && e.draft[i].difficulty != veteranBot || i%2 == 0 && e.draft[i].difficulty != regularBot {
			t.Fatal("wrong level", i, e.draft[i])
		}
		src := i | 1
		if e.draft[i].classNumber != line.class(0, teamBattle, o.seats, hero, src)+1 || e.draft[i].cell != line[src].companionNumber(src) {
			t.Fatal("red roster changed during copy", i, e.draft)
		}
	}
	e.draft[3] = botSlot{difficulty: trainingBot}
	e.mirrorRoster(0, hero, o.seats)
	if e.draft[2].cell != -1 || e.draft[3].cell != -1 {
		t.Fatal("mirrored an automatic apprentice with an active summon")
	}
	if e.draft[8] != (botSlot{}) || e.draft[9] != (botSlot{}) {
		t.Fatal("changed hidden seats")
	}
}

func TestExhibitionRepeatBot(t *testing.T) {
	for _, seat := range []int{0, 1, 4, 7} {
		e := lineupEditor{seat: seat, mode: 2, cpu: true, rounds: 3}
		e.draft[2].lead, e.draft[7].lead = true, true
		e.draft[3].classNumber = 4
		e.draft[2].cell, e.draft[5].cell = 5, 1
		e.draft[seat].difficulty = veteranBot
		if seat == 1 {
			e.draft[seat].difficulty = trainingBot
		}
		if seat == 7 {
			e.draft[seat].cell = -1
		}
		const arena, hero, count = 0, 1, 8
		before := e.draft
		kind := before.class(arena, leaderBattle, count, hero, seat)
		e.repeatBot(arena, hero, count)
		ref := e.draft.exhibitionHero(hero)
		for i, slot := range e.draft {
			if slot.lead != before[i].lead || i >= count && slot != before[i] {
				t.Fatal("leader or inactive seat changed", seat, i, slot)
			}
			if i >= count {
				continue
			}
			if i%2 == seat%2 {
				if slot.classNumber != kind+1 || slot.cell != before[seat].companionNumber(seat) || slot.difficulty != before[seat].difficulty {
					t.Fatal("partial copy", seat, i, slot)
				}
			} else if e.draft.class(arena, leaderBattle, count, ref, i) != before.class(arena, leaderBattle, count, hero, i) || slot.cell != before[i].cell || slot.difficulty != before[i].difficulty {
				t.Fatal("changed opposing fighter", seat, i, slot)
			}
		}
	}
}

func TestArenaAssists(t *testing.T) {
	for _, mode := range []string{teamBattle, soloBattle, leaderBattle, golemBattle} {
		a := testBattle(mode)
		a.series.cpu = true
		a.players[1].assistUntil = [10]float32{9, 8, 9, 9, 4, 9}
		a.onKill(0, 1)
		if a.players[1].assistUntil != [10]float32{} {
			t.Fatal("stale assists on death")
		}
		for i := range a.players {
			want := 0
			if i == 2 && mode != soloBattle {
				want = 1
			}
			if a.players[i].assists != want || a.standings().scores[i].assists != want {
				t.Fatalf("%s: seat %d assists", mode, i)
			}
		}
		a.onKill(0, 1)
		a.players[3].assistUntil[2] = 10
		a.onKill(lavaSource, 3)
		if a.players[2].assists > 1 {
			t.Fatal("counted a second life or the environment")
		}
		a.finish(0, "test")
		a.players[0].kills = 30
		if a.standings().scores[0].pay != (arenaPay{}) || a.canOrder() || a.number(0) != 0 {
			t.Fatal("exhibition gave human credit")
		}
	}
}

func TestArenaBotPriority(t *testing.T) {
	a := testBattle(teamBattle)
	b := a.players[0].body
	b.level.collisionMeshes = []collisionMesh{}
	near, far := &a.field.enemies[0], &a.field.enemies[2]
	for _, c := range []*stageCreature{near, far} {
		c.enemyHP = 150
		c.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
	}
	near.pos.Z = -4
	far.pos.Z = -6
	if a.botGoal(0) != near {
		t.Fatal("expected nearer opponent")
	}
	ally := &a.players[2]
	ally.body.level.duel.playerHP = 30
	ally.assistUntil[3] = a.field.elapsed + assistSeconds
	if a.botGoal(0) != far {
		t.Fatal("did not protect the wounded teammate")
	}
	far.immortal = true
	if a.botGoal(0) != near {
		t.Fatal("ignored an unprotected opponent")
	}
	far.immortal = false
	a.field.elapsed += 3.1
	if a.botGoal(0) != near {
		t.Fatal("pursued an expired threat")
	}
	ally.assistUntil[3] = a.field.elapsed + assistSeconds
	a.lineup[0].difficulty = trainingBot
	if a.botGoal(0) != near {
		t.Fatal("training bot expected to follow distance")
	}
}

func TestArenaBotTracking(t *testing.T) {
	a := testBattle(teamBattle)
	p := &a.players[0]
	p.body.level.collisionMeshes = []collisionMesh{}
	c := &a.field.enemies[0]
	c.pos.Z = -12
	const dt = float32(1. / 60)
	for range 12 {
		c.pos.X += dt * 6
		p.observe(c, true, dt)
	}
	prev := c.pos
	for _, skill := range []int{trainingBot, regularBot, veteranBot} {
		a.lineup[0].difficulty = skill
		got := p.shotLead("Axe", rl.Vector3{}, c.pos)
		if (skill == trainingBot && got != c.pos) || (skill != trainingBot && got.X <= prev.X) || got.X > c.pos.X+3 {
			t.Fatal(skill, got)
		}
		if p.shotLead("Dagger", rl.Vector3{}, c.pos) != c.pos {
			t.Fatal("led a ray")
		}
		prev = got
	}
	c.pos.X += 30
	p.observe(c, true, dt)
	if p.brain.track.velocity != (rl.Vector3{}) {
		t.Fatal("extrapolated a teleport")
	}
	p.observe(c, false, dt)
	c.pos.X += dt * 6
	p.observe(c, true, dt)
	if p.brain.track.velocity != (rl.Vector3{}) {
		t.Fatal("tracked through cover")
	}
	c.pos.X += dt * 6
	p.observe(c, true, dt)
	p.observe(&a.field.enemies[2], true, dt)
	if p.brain.track.velocity != (rl.Vector3{}) {
		t.Fatal("carried movement to another target")
	}
}

func TestExhibitionFollowRespawn(t *testing.T) {
	for _, mode := range []string{teamBattle, soloBattle, leaderBattle, golemBattle} {
		a := testBattle(mode)
		x := battleExhibition{world: a.players[0].body, automatic: true}
		x.follow(3)
		p := &a.players[3]
		p.body.level.duel.playerHP = 0
		x.direct()
		if a.watching == 3 || x.automatic || mode != soloBattle && a.players[a.watching].team != p.team {
			t.Fatal(mode, "temporary subject", a.watching)
		}
		x.turn(.1, .1)
		p.body.level.duel.playerHP = 55
		x.direct()
		if a.watching != 3 || !x.orbit || x.world.cameraSubject() != p.body {
			t.Fatal(mode, "lost the selected fighter on return")
		}
		p.body.level.duel.playerHP = 0
		x.direct()
		x.follow(0)
		p.body.level.duel.playerHP = 55
		x.direct()
		if a.watching != 0 {
			t.Fatal(mode, "return overrode a later choice")
		}
	}
}

func TestExhibitionPointer(t *testing.T) {
	a := testBattle(teamBattle)
	x := battleExhibition{world: a.players[0].body, automatic: true, scores: true, orbit: true}
	g := x.world.level
	g.collisionMeshes = []collisionMesh{}
	ray := rl.NewRay(rl.NewVector3(0, 1, 5), rl.NewVector3(0, 0, -1))
	a.players[3].body.pos = rl.Vector3{Z: 2}
	x.follow(a.pickFighter(ray))
	if a.watching != 3 || x.automatic || x.scores || x.orbit {
		t.Fatal("did not follow the nearer fighter")
	}
	a.players[3].body.level.duel.playerHP = 0
	if a.pickFighter(ray) != 0 {
		t.Fatal("selected a defeated fighter")
	}
	x.tactical = true
	x.follow(3)
	x.follow(-1)
	if !x.tactical || a.watching != 3 {
		t.Fatal("invalid pick changed camera")
	}
	g.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-3, 0, 1), rl.NewVector3(3, 0, 1), rl.NewVector3(0, 4, 1)))
	if a.pickFighter(ray) != -1 {
		t.Fatal("selected a fighter through a wall")
	}
	var pins battleMapPins
	pins[9].point, pins[9].shown, pins[9].label = rl.NewVector2(100, 100), true, rl.NewRectangle(110, 33, 22, 19)
	pins[7].point, pins[7].shown = rl.NewVector2(107, 100), true
	if pins.pick(rl.NewVector2(121, 46)) != 9 || pins.pick(rl.NewVector2(106, 98)) != 7 || pins.pick(rl.Vector2{}) != -1 {
		t.Fatal("map label, nearest dot or empty area")
	}
}

func TestV292BotTechniques(t *testing.T) {
	r := setupDuelRound(t)
	const dt = 1.0 / 60
	for _, actor := range r.roster[0] {
		a := testBattle(teamBattle)
		p, target := &a.players[0], a.avatar(1)
		b := p.body
		b.actor, b.mouseLook = actor, true
		g := b.level
		g.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-20, 0, -15), rl.NewVector3(0, 0, 15), rl.NewVector3(20, 0, -15)))
		g.collisionMeshes = []collisionMesh{}
		target.stageFoe = &opponent{character: true}
		target.pos.Z, target.facing = -2, 180
		for turn := range 2 {
			g.duel = encounter{}
			g.duel.startVitals(actor.class)
			b.padForwardHeld = turn == 1
			p.brain = battleBrain{turn: turn}
			if p.advanceButtons(&padMotion{}, target, 2, trainingBot, dt) {
				t.Fatal(actor.class.id, "apprentice attempted a double tap")
			}
			want := thrust
			if actor.class.id == "mage" {
				want = projection
			} else if turn == 1 && actor.class.id != "battlebow" {
				want = thrustRight
			}
			for frame := 0; frame < 4 && g.duel.request == standing; frame++ {
				var pad padMotion
				if !p.advanceButtons(&pad, target, 2, veteranBot, dt) {
					t.Fatal(actor.class.id, turn, "advance interrupted", frame)
				}
				input := &p.brain
				input.buttons(&pad, input.hold > 0 && !input.secondary, input.hold > 0 && input.secondary)
				b.readCombat(dt, pad, false)
			}
			if g.duel.request != want || p.brain.advance != 0 {
				t.Fatal(actor.class.id, "expected", want, "got", g.duel.request)
			}
		}
		if actor.class.id == "mage" {
			continue
		}
		p.brain = battleBrain{}
		b.pos.Z = -14
		if p.advanceButtons(&padMotion{}, target, 2, veteranBot, dt) {
			t.Fatal(actor.class.id, "lunged into empty space")
		}
	}
}

func TestV292CPUReversedFixture(t *testing.T) {
	var host scene
	initCageScene(t, &host)
	f := cpuFixture{mode: battleModeIndex(leaderBattle), seats: 2, rounds: 2}
	f.line[0] = botSlot{classNumber: 1, difficulty: veteranBot, cell: 1}
	f.line[1] = botSlot{classNumber: 3, difficulty: veteranBot}
	var x *battleExhibition
	defer func() { x.close() }()
	start := func() *arenaBattle {
		t.Helper()
		var err error
		x, err = f.start(&host, x)
		if err != nil {
			t.Fatal(err)
		}
		return x.world.level.waves.battle
	}
	play := func() string {
		t.Helper()
		var result strings.Builder
		if err := x.simulateSeries(&result, 1, nil); err != nil {
			t.Fatal(err)
		}
		return result.String()
	}
	first := start()
	terrain := x.world.level
	startPos := x.world.pos
	play()
	f.rounds, f.reverse = 1, true
	a := start()
	if x.world.level != terrain || a == first || !a.reversedStart() || x.world.pos == startPos ||
		a.roundNumber() != 1 || !a.finalRound() || a.field.elapsed != 0 || a.series.scores != ([10]battleStanding{}) {
		t.Fatal("expected an independent series with the same terrain and swapped bases")
	}
	for _, p := range a.players {
		w := p.body.level.waves
		if w.cp != min(800, p.body.actor.class.stats.cellCapacity) || w.arenaBeads() != 0 || p.damage != 0 {
			t.Fatal("carried resources or damage into the reversed fixture")
		}
	}
	swapped := play()
	x.close()
	x = nil
	start()
	if play() != swapped {
		t.Fatal("reusing actors changed the reversed fixture")
	}
	previous := x
	f.line[1].classNumber = 4
	changed := start()
	if previous.world != nil || x == previous || changed.players[1].body.classIndex() != 3 {
		t.Fatal("reused an incompatible fighter")
	}
}

func TestV292ExhibitionIsolation(t *testing.T) {
	var host scene
	initCageScene(t, &host)
	level, actor, pos := host.level, host.actor, host.pos
	o := modeOptions{seats: 10}
	o.editExhibition(0)
	o.editor.rounds, o.editor.reverse = 2, true
	o.editor.draft[0] = botSlot{difficulty: veteranBot, classNumber: 5, cell: 1}
	o.editor.draft[3] = botSlot{guest: true, profile: 2}
	o.editor.setTeamLevels(10)
	x, err := o.startExhibition(&host)
	if err != nil {
		t.Fatal(err)
	}
	defer x.close()
	s := x.world
	m := s.level.waves
	a := m.battle
	if !a.series.cpu || !a.reversedStart() || s.progressDir != "" || s.classIndex() != 4 || s.actor == actor || s.level == level || len(a.guests) > 0 || a.canOrder() {
		t.Fatal("exhibition has a human seat")
	}
	x.paused = true
	x.selectSeat(1)
	before := s.pos
	pivot := a.players[1].body
	facing := pivot.yaw
	cam := x.camera(.1)
	x.turn(.9, 2)
	if next := x.camera(.1); next.Position == cam.Position || pivot.yaw != facing || x.automatic || !x.orbit || x.eye.pitch > 1.3 {
		t.Fatal("failed to orbit independently of the fighter")
	}
	if x.simulate(1, nil) != 0 || m.elapsed != 0 || s.cameraSubject() != a.players[1].body || s.pos != before {
		t.Fatal("camera moved the host")
	}
	x.step, x.rate = true, 4
	if x.simulate(.2, nil) != 1./exhibitionHz || x.simulate(.2, nil) != 0 || !x.paused || m.elapsed != 1./exhibitionHz {
		t.Fatal("one paused frame did not equal a single combat step", m.elapsed)
	}
	x.rate = 2
	x.paused = false
	for range 238 {
		x.simulate(1./120, nil)
	}
	if math.Abs(float64(m.elapsed)-2) > .001 || s.pos == before || a.players[0].cellCasts != 1 {
		t.Fatal("first CPU missing", m.elapsed, s.pos, a.players[0].cellCasts)
	}
	type sample struct {
		pos                          rl.Vector3
		health, armor, damage, casts int
	}
	checkMeshes := func() {
		t.Helper()
		for i, p := range s.level.waves.battle.players {
			actor := p.body.actor
			for _, g := range [...]*geometry{actor, actor.chaosForm} {
				if g != nil && g.motion != nil && g.motion.play != nil && g.motion.play.MeshPending() {
					t.Fatal("stale pose on visible frame", i)
				}
			}
		}
	}
	snapshot := func() []sample {
		checkMeshes()
		var values []sample
		for _, p := range s.level.waves.battle.players {
			d := p.body.level.duel
			values = append(values, sample{p.body.pos, d.playerHP, d.playerArmor, p.damage, p.cellCasts})
		}
		return values
	}
	for range 720 {
		x.simulate(1./60, nil)
		x.camera(1. / 60)
	}
	expected := snapshot()
	terrain := s.level
	actors := make([]*geometry, len(a.players))
	for i, p := range a.players {
		actors[i] = p.body.actor
	}
	if err := actors[1].prepareChaos(s.shader); err != nil {
		t.Fatal(err)
	}
	form := actors[1].chaosForm
	form.motion.sprintBlend = .5
	terrain.hitChain.record(12)
	terrain.items.collected, terrain.blessings.casts = 1, 4
	// Ending a round mid-stride must not move the first bot's contact
	// pose (and therefore an opponent's aim) on the next run.
	s.actor.motion.sprintBlend = .5
	s.padForwardHeld, s.padSprinting = true, true
	s.moveDirection = rl.Vector3{Z: -1}
	if err := s.restartRun(); err != nil {
		t.Fatal(err)
	}
	x.resetView()
	next := s.level.waves
	if s.level != terrain || next == m || next.battle == a || next.elapsed != 0 ||
		terrain.hitChain.Hits != 0 || terrain.items.collected != 0 || terrain.blessings.casts != 0 {
		t.Fatal("restart must keep the map and reset the encounter")
	}
	for i, p := range next.battle.players {
		if p.body.actor != actors[i] || p.damage != 0 || p.cellCasts != 0 {
			t.Fatal("unexpected rig or score after restart", i)
		}
	}
	if actors[1].chaosForm != form || form.motion.sprintBlend != 0 {
		t.Fatal("cached Chaos costume retained its sprint")
	}
	if x.automatic || next.battle.watching != 1 {
		t.Fatal("manual camera lost the selected seat between rounds")
	}
	if s.actor.motion.sprintBlend != 0 || s.padForwardHeld || s.padSprinting || s.moveDirection != (rl.Vector3{}) {
		t.Fatal("exhibition inherited the last stride or directional input")
	}
	x.automatic = true
	x.rate = 4
	next.battle.trace = newCPUTrace(next.battle)
	for range 70 {
		x.simulate(.05, nil)
		x.camera(.05)
	}
	if !slices.Equal(expected, snapshot()) {
		t.Fatal("the camera or speed changed combat", expected, snapshot())
	}
	for round := 1; round <= 2; round++ {
		a = s.level.waves.battle
		for i := 0; i < 2*a.field.data.Limit && !a.field.finished; i++ {
			x.simulate(.2, nil)
		}
		if !a.field.finished || !a.series.cpu || a.roundNumber() != round || a.reversedStart() != (round == 1) || a.reason == "Tiempo agotado" {
			t.Fatal("incomplete CPU round", round)
		}
		checkMeshes() // including a round that ended in the middle of a batch
		x.recordRound(a)
		x.recordRound(a)
		if a.trace != nil || x.book.failed || len(x.book.Games) != round || len(x.book.Maps) != 1 {
			t.Fatal("missing or duplicate viewer recording")
		}
		csv := x.roundCSV.String()
		if strings.Count(csv, "\n") != 1+round*len(a.players) || strings.Count(csv, "Partida;") != 1 ||
			!strings.Contains(csv, ";Invertida;") || strings.Contains(csv, ";Normal;") != (round == 2) {
			t.Fatal("wrong round export", csv)
		}
		if err := a.saveRound(&host); err != nil {
			t.Fatal(err)
		}
		s.progressDir = host.progressDir
		err = a.saveRound(s)
		s.progressDir = ""
		if err != nil || a.saved || a.receipts != (localReceipts{}) {
			t.Fatal("recorded an exhibition", err)
		}
		totals := a.standings()
		if err := s.restartRun(); err != nil {
			t.Fatal(err)
		}
		x.resetView()
		actual := s.level.waves.battle.series
		if round == 1 {
			battle := s.level.waves.battle
			battle.trace = newCPUTrace(battle)
		}
		if x.recorded || (x.roundCSV.Len() == 0) != (round == 2) || len(x.book.Games) != 2-round {
			t.Fatal("wrong rollover of exported rounds")
		}
		if round == 1 && actual != totals || round == 2 && actual != (battleSeries{cpu: true, total: 2, reverse: true}) {
			t.Fatal("series rollover", actual)
		}
	}
	x.close()
	if host.level != level || host.actor != actor || host.pos != pos {
		t.Fatal("changed the host")
	}
	if files, err := os.ReadDir(host.progressDir); err != nil || len(files) > 0 {
		t.Fatal("profile files changed", files, err)
	}
}

// All maps with every supported mode, the same 60 Hz combat loop as the
// spectator and no pilot input, forced positions or synthetic damage.
func TestV292CPUExhibitions(t *testing.T) {
	if testing.Short() {
		t.Skip("full CPU matches")
	}
	var host scene
	dir := initCageScene(t, &host)
	f, pack, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	maps, err := pack.ReadBattles()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for index, name := range arenas {
		for mode, choice := range battleChoices {
			if !slices.Contains(maps[strings.ToLower(name)].Modes, choice.key) {
				continue
			}
			// Keep every GPU operation on the thread that owns the graphics context.
			checkCPUExhibition(t, &host, index, mode)
			count++
		}
	}
	if count != 41 {
		t.Fatalf("completed %d of 41 CPU matches", count)
	}
}

func checkCPUExhibition(t *testing.T, host *scene, index, mode int) {
	name, choice := arenas[index], battleChoices[mode]
	o := modeOptions{arena: index, seats: 10}
	o.editExhibition(mode)
	o.editor.draft[0] = botSlot{classNumber: index%len(classes) + 1, difficulty: veteranBot}
	o.editor.setTeamLevels(o.seats)
	x, err := o.startExhibition(host)
	if err != nil {
		t.Fatal(name, choice.key, err)
	}
	defer x.close()
	x.rate = 4
	m := x.world.level.waves
	a := m.battle
	for frame := 0; frame < 3*m.data.Limit && !m.finished; frame++ {
		x.simulate(.1, nil)
		cam := x.camera(.1)
		if math.IsNaN(float64(rl.Vector3LengthSqr(cam.Position))) || rl.Vector3Distance(cam.Position, cam.Target) < .1 {
			t.Fatal(name, choice.key, "invalid camera", cam)
		}
		for seat, p := range a.players {
			if math.IsNaN(float64(rl.Vector3LengthSqr(p.body.pos))) || p.body.pos.Y < x.world.level.bounds.Min.Y-10 {
				t.Fatal(name, choice.key, "off map", seat, p.body.pos)
			}
		}
	}
	solo := choice.key == soloBattle
	if !m.finished || a.winner < 0 || a.reason == "" || a.reason == "Tiempo agotado" || a.winner >= len(a.players) || !solo && a.winner > 1 {
		t.Fatal(name, choice.key, "unresolved exhibition", a.reason, a.winner, a.score)
	}
	damage, assists, kills, casts := 0, 0, 0, 0
	for _, p := range a.players {
		damage += p.damage
		assists += p.assists
		kills += p.kills
		casts += p.cellCasts
	}
	score := a.score
	if solo {
		score[0] = a.players[a.winner].kills
		for i, p := range a.players {
			if i != a.winner {
				score[1] = max(score[1], p.kills)
			}
		}
	}
	if damage <= 0 || casts == 0 || solo && (assists != 0 || score[0] != a.target || score[0] <= score[1]) ||
		choice.key == teamBattle && a.score[a.winner] != a.target {
		t.Fatal(name, choice.key, "invalid CPU totals", damage, assists, kills, casts)
	}
	t.Logf("CPU %s %s %.2fs %d %d-%d %d %d %d %d %s", name, choice.key, m.elapsed, a.winner, score[0], score[1], kills, assists, damage, casts, a.reason)
}

// Several weapons share one animation state. Name the technique being
// used by this class both in the live HUD and on a recorded frame.
func TestExhibitionActionLabels(t *testing.T) {
	for _, tc := range []struct {
		class int
		state movementState
		chaos bool
		want  string
	}{
		{2, drawingFireBall, false, "Cargar lluvia"},
		{2, fallingStars, false, "Lluvia de shurikens"},
		{0, drawingFireBall, false, "Carga de fuego"},
		{0, drawingBow, false, "Cargar bomba"},
		{0, drawingStrike, false, "Cargar curación"},
		{0, projection, false, "Púas de hielo"},
		{1, drawingBow, false, "Apuntar daga"},
		{3, drawingBow, false, "Tensar el arco"},
		{4, drawingBow, false, "Apuntar hacha"},
		{3, castingFireBall, true, "Abanico de cinco flechas"},
		{0, castingFireBall, true, "Fuego convergente"},
		{2, chargedStrike, true, "Doble salva de shurikens"},
		{4, comboThree, true, "Combo de martillo"},
		{1, jumpStrike, true, "Ataque aéreo"},
		{1, riseAttack, false, "Contraataque al levantarse"},
	} {
		a := testBattle(teamBattle)
		p := &a.players[0]
		b := p.body
		b.actor.class = &classes[tc.class]
		b.level.duel.startVitals(b.actor.class)
		want := tc.want
		if tc.chaos {
			b.level.setChaosTime(3)
			b.actor.chaosForm = &geometry{class: b.actor.class}
			want = "Caos   ·   " + want
		}
		b.activeActor().motion = &actorMotion{state: tc.state}
		if got := p.exhibitionAction(); got != want {
			t.Errorf("%s, visor: got %q, want %q", b.actor.class.label, got, want)
		}
		f := reviewFrame{duel: b.level.duel, chaos: b.level.chaosTime()}
		f.rig.body.state = tc.state
		if got := f.label(); got != tc.want {
			t.Errorf("%s, repetición: got %q, want %q", b.actor.class.label, got, tc.want)
		}
	}
	a := testBattle(teamBattle)
	a.avatar(1).hold = &battleHold{attacker: 0}
	if got := a.players[1].exhibitionAction(); got != "En un agarre" {
		t.Errorf("presa del rival: got %q", got)
	}
}

// Ten fighters can pass through the same projected point on different
// floors. All number plates must stay clickable even in a corner.
func TestExhibitionMapPins(t *testing.T) {
	for _, side := range []float32{350, 419, 540} {
		area := rl.NewRectangle(45, 81, side, side)
		for _, offsetX := range []float32{6, side / 2, side - 6} {
			for _, offsetY := range []float32{6, side / 2, side - 6} {
				for _, step := range []float32{0, .4, 4, 9, 11, 13, 19, 22, 25, 30, 50} {
					var pins battleMapPins
					for i := range pins {
						x := max(float32(6), min(side-6, offsetX+float32(i%5-2)*step))
						y := max(float32(6), min(side-6, offsetY+float32(i%3-1)*step))
						pins[i].point = rl.NewVector2(area.X+x, area.Y+y)
						pins[i].shown = true
					}
					pins.arrange(area)
					for seat, p := range pins {
						b := p.label
						if b.Width == 0 || b.X < area.X || b.Y < area.Y || b.X+b.Width > area.X+area.Width || b.Y+b.Height > area.Y+area.Height {
							t.Fatal("plate outside map", seat, p, area)
						}
						if pins.pick(rl.NewVector2(b.X+b.Width/2, b.Y+b.Height/2)) != seat {
							t.Fatal("incorrect number", seat, p)
						}
						for i, other := range pins {
							if rl.CheckCollisionPointRec(other.point, b) || i != seat && rl.CheckCollisionRecs(other.label, b) {
								t.Fatal("covered pin", i, seat, b, other)
							}
						}
					}
				}
			}
		}
	}
}

func TestExhibitionMapRosters(t *testing.T) {
	for _, mode := range []string{teamBattle, leaderBattle, golemBattle, soloBattle} {
		for count := 2; count <= 10; count++ {
			if mode != soloBattle && count%2 != 0 {
				continue
			}
			a := arenaBattle{mode: mode, players: make([]battlePlayer, count)}
			var shown [10]bool
			for side := range 2 {
				label, start, n, stride := a.mapColumn(side)
				if label == "" || n < 1 || n > 5 {
					t.Fatal(mode, count, label, n)
				}
				for i := range n {
					seat := start + i*stride
					if seat >= count || shown[seat] || mode != soloBattle && seat%2 != side {
						t.Fatal("invalid map row", mode, count, seat)
					}
					shown[seat] = true
				}
			}
			if slices.Contains(shown[:count], false) {
				t.Fatal("incomplete team list", mode, count)
			}
		}
	}
	a := testBattle(teamBattle)
	p := &a.players[0]
	c := a.avatar(1)
	c.name, c.enemyHP = "Ninja 02", 55
	p.brain.focus = 1
	if p.exhibitionTarget() != "→  Ninja 02" {
		t.Fatal(p.exhibitionTarget())
	}
	c.friendly = true
	if p.exhibitionTarget() != "Escolta a Ninja 02" {
		t.Fatal("friendly target")
	}
	c.friendly, c.cellOwner, c.cellSlot, c.name, c.class = false, 9, 1, "bot_9_cell_1", "nak"
	if goal := p.exhibitionTarget(); goal != "→  Nak de 10" {
		t.Fatal("summon name", goal)
	}
	p.brain.seekingHeal = true
	if p.exhibitionTarget() != "→  Curación" {
		t.Fatal("reported a stale combat target while seeking a heal")
	}
	p.brain.seekingHeal = false
	c.enemyHP = 0
	if p.exhibitionTarget() != "" {
		t.Fatal("target already defeated")
	}
	p.body.level.duel.playerHP = 0
	p.revive = a.field.elapsed + 1.3
	if p.exhibitionAction() != "Reaparece en 2 s" {
		t.Fatal("revival clock")
	}
	a.finish(1, "Meta de bajas alcanzada")
	if got := p.exhibitionAction(); got != "Fuera de combate" {
		t.Fatal("respawn countdown after the last kill", got)
	}
}

// Use the same font and scale as the spectator HUD. A leader or
// sword bearer must stay identifiable next to three-digit vitals.
func TestV292ExhibitionMapLayout(t *testing.T) {
	var host scene
	initCageScene(t, &host)
	old := uiFont
	uiFont = loadInterfaceFont()
	defer func() { rl.UnloadFont(uiFont); uiFont = old }()
	if uiFont.Texture.ID == 0 {
		t.Fatal("missing interface font")
	}
	// A local guest can win a 21-round solo series with a long class name.
	for _, cpu := range []bool{false, true} {
		a := testBattle(soloBattle)
		a.players[3].name = "J4   Espadachín"
		a.series = battleSeries{total: 21, played: 20, cpu: cpu, elapsed: 12000}
		a.series.scores[3].wins = 20
		a.field.elapsed = 600
		a.finish(3, "Tiempo agotado")
		total := a.standings()
		for _, view := range []bool{true, false} {
			a.totalsView = view
			text := a.resultText(total)
			title, score := text.headingSizes(620 - 74)
			if textWidth(text.title, title)+textWidth(text.score, score) > 620-74 ||
				textWidth(text.detail, 17) > 400 || textWidth(text.footer, 15) > 620-56 {
				t.Errorf("overlapping results for CPU=%t, totals=%t: %+v", cpu, view, text)
			}
		}
	}
	for _, name := range []string{"Espadachín 10", "J4   Espadachín"} {
		for _, role := range []string{"Líder", "Espada", "Caos 25 s", "Líder · Caos 25 s", "Espada · Caos 25 s"} {
			size := scoreLabelSize(name, role)
			if textWidth(name, size)+8+textWidth(role, size) > scoreRoleEdge {
				t.Errorf("scoreboard clips %q or %q at size %d", name, role, size)
			}
		}
	}
	for _, suffix := range []string{"Reaparece en 3 s", "Fuera de combate"} {
		label := "Puesto 10   ·   " + suffix
		if textWidth(label, 14)+38 > 1060/2-430/2-15 {
			t.Fatal("respawn notice overlaps a kill", label)
		}
	}
	for _, mode := range []string{teamBattle, leaderBattle, golemBattle, soloBattle} {
		a := arenaBattle{mode: mode, carrier: -1, players: make([]battlePlayer, 10)}
		a.lineup[8].lead, a.lineup[9].lead = true, true
		for side := range 2 {
			if mode == golemBattle {
				a.carrier = 8 + side
			}
			label, _, _, _ := a.mapColumn(side)
			if mode == leaderBattle && !strings.Contains(label, "Líder") ||
				mode == golemBattle && !strings.Contains(label, "Espada") {
				t.Errorf("role missing from %q", label)
			}
			for _, size := range [][2]int32{{760, 520}, {800, 600}, {1280, 720}, {1920, 1080}} {
				w, h := float32(size[0]), float32(size[1])
				scale := min(displaySettings{Interface: 120}.scale(w, h, 1200, 660), w/1060, h/590)
				width, height := int32(w/scale), int32(h/scale)
				edge := exhibitionMapSide(width, height)
				space := exhibitionRosterWidth(width, edge) - 28
				if textWidth(label, 15)+10+textWidth("Vida   ·   Arm.", 13) > space ||
					textWidth("Espadachín 10", 15)+10+textWidth("180  ·  180", 14) > space {
					t.Errorf("%v: columns collide in %q (%d px)", size, label, space)
				}
			}
		}
	}
}

func TestScoreboardRoles(t *testing.T) {
	a := testBattle(golemBattle)
	a.carrier = 0
	a.field.chaosUntil = a.field.elapsed + .1
	for _, tc := range []struct{ mode, active, report string }{
		{golemBattle, "Espada · Caos 1 s", "Espada"},
		{leaderBattle, "Líder · Caos 1 s", "Líder"},
		{teamBattle, "Caos 1 s", ""},
		{soloBattle, "Caos 1 s", ""},
	} {
		a.mode = tc.mode
		if got := a.scoreRole(0, true); got != tc.active {
			t.Errorf("%s live %q, want %q", a.mode, got, tc.active)
		}
		if got := a.scoreRole(0, false); got != tc.report {
			t.Errorf("%s ended %q, want %q", a.mode, got, tc.report)
		}
	}
	a.field.elapsed = a.field.chaosUntil
	if a.scoreRole(0, true) != "" {
		t.Fatal("expired Chaos on scoreboard")
	}
}

func TestArenaVeteranGuard(t *testing.T) {
	p := &testBattle(teamBattle).players[0]
	r := &p.brain
	foe := stageCreature{class: "ninja", clip: "ChangeTo_Weapon02"}
	foe.pos.Z = 10
	p.guardThreat(&foe, 10)
	if r.block != 0 {
		t.Fatal("anticipated weapon switch before the visible windup")
	}
	foe.time, foe.facing = .18, 180
	p.guardThreat(&foe, 10)
	if r.block != 0 {
		t.Fatal("guarded against a shooter facing away")
	}
	foe.facing = 0
	p.guardThreat(&foe, 10)
	if r.block < 1 || r.approach <= r.block || r.defend <= r.approach {
		t.Fatal("no guard and approach after a volley")
	}
	r.block = 0
	p.guardThreat(&foe, 10)
	if r.block != 0 {
		t.Fatal("ignored guard cooldown")
	}
	foe.pos.Z, foe.clip = .9, "Swing_Rising"
	r.defend = 0
	for range 36 {
		p.guardThreat(&foe, .9)
		r.block -= 1. / 60
		if r.block <= 0 {
			t.Fatal("released guard before the end of a rising attack")
		}
	}
	foe.clip = "Swing_Shoot"
	r.block, r.defend = 0, 0
	p.guardThreat(&foe, .9)
	if r.block != 0 {
		t.Fatal("tried to guard a charged attack")
	}
}

func TestV292BotRecoveryLane(t *testing.T) {
	r := setupDuelRound(t)
	for role, actor := range r.roster[0] {
		a := testBattle(teamBattle)
		p := &a.players[0]
		p.body.actor = actor
		actor.equip(0)
		g := p.body.level
		g.collisionMeshes = []collisionMesh{}
		g.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-16, 0, -16), rl.NewVector3(0, 0, 16), rl.NewVector3(16, 0, -16)))
		g.duel.playerAttack, g.duel.playerWait = fallFront, .1
		var pad padMotion
		p.recoverButtons(&pad, 1, 5)
		if pad.secondary.pressed != (classes[role].id == "swordman") || pad.primary.pressed == pad.secondary.pressed {
			t.Fatal("wrong recovery input", role, pad)
		}
		pad = padMotion{}
		p.recoverButtons(&pad, 1, 7)
		if pad.walk.X == 0 || pad.primary.pressed || pad.secondary.pressed {
			t.Fatal("did not roll after a second knockdown", role, pad)
		}
		blocked := &g.waves.enemies[0]
		blocked.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
		blocked.pos.X = pad.walk.X * 2
		blocked.enemyHP = 10
		pad = padMotion{}
		p.recoverButtons(&pad, 1, 7)
		if pad.walk.X*blocked.pos.X >= 0 {
			t.Fatal("rolled into another fighter", role, pad)
		}
		g.staticCollision = nil
		pad = padMotion{}
		p.recoverButtons(&pad, 1, 7)
		if pad.walk != (rl.Vector3{}) {
			t.Fatal("rolled over an edge", role, pad)
		}
	}
}

func TestExhibitionFraming(t *testing.T) {
	// In Tomb a wall compressed the camera arm to 1.45 units. The
	// smoothed aim kept the body at mid-height but beyond the left edge.
	view := rl.NewCamera3D(rl.NewVector3(-23.816, 1.643, -6.854), rl.NewVector3(-22.479, 1.090, -7.003), up, 56, rl.CameraPerspective)
	body := rl.NewVector3(-22.671, 1, -8.283)
	if inFightFrame(view, body) {
		t.Fatal("missed a lateral exit in Tomb")
	}
	view.Target = body
	if !inFightFrame(view, body) {
		t.Fatal("recentered fighter was rejected")
	}
	view = rl.NewCamera3D(rl.NewVector3(0, 1, 4), up, up, 60, rl.CameraPerspective)
	for _, point := range []rl.Vector3{{X: 3, Y: 1}, {X: -3, Y: 1}, {Y: 2.5}, {Y: -.5}, {Y: 1, Z: 5}} {
		if inFightFrame(view, point) {
			t.Fatal("outside safe frame", point)
		}
	}
	if !inFightFrame(view, rl.NewVector3(1, 2, 0)) {
		t.Fatal("normal offset rejected")
	}
}

func TestExhibitionFrameFight(t *testing.T) {
	a := testBattle(soloBattle)
	p := &a.players[0]
	p.brain.focus, p.brain.track.seen = 1, true
	c := a.avatar(1)
	c.name, c.enemyHP, c.pos = "Ninja 02", 100, rl.Vector3{Z: -2}
	pivot, yaw := a.frameFight()
	if pivot.Z >= 0 || pivot.Z <= c.pos.Z || math.Abs(math.Sin(yaw)) < .7 {
		t.Fatal("expected a side view of both fighters", pivot, yaw)
	}
	p.body.yaw = math.Pi
	if next, turn := a.frameFight(); next != pivot || turn != yaw {
		t.Fatal("turning away changed the line of the fight", next, turn)
	}
	p.brain.track.seen = false
	if next, turn := a.frameFight(); next.Z != 0 || turn != p.body.yaw {
		t.Fatal("tracked an unseen fighter", next, turn)
	}
}

// This ledge once caused two reversals every time the pivot moved
// from the fighter toward the golden golem, even with both at rest.
func TestV292ExhibitionCornerPan(t *testing.T) {
	g := loadRouteMap(t, "EightArenas")
	a := testBattle(soloBattle)
	p := &a.players[0]
	b := p.body
	g.waves, b.level = a.field, g
	g.duel.startVitals(b.actor.class)
	b.pos, b.yaw = rl.NewVector3(6.173823, -15.5, 1.7020388), 1.3335669
	p.brain.focus, p.brain.track.seen = 1, true
	c := a.avatar(1)
	c.name, c.enemyHP, c.pos = "Gólem dorado", 100, rl.NewVector3(0, -15.5, .25)
	body := rl.Vector3Add(b.pos, up)
	x := battleExhibition{world: b, zoom: 6, eye: scene{level: g, onFloor: true, target: body, yaw: -.086, pitch: .55, cameraDistance: 6, cameraFollowing: true}}
	prev := cameraDirection(x.eye.yaw, x.eye.pitch)
	for frame := range 180 {
		view := x.camera(1. / 60)
		dir := rl.Vector3Normalize(rl.Vector3Subtract(view.Position, view.Target))
		if rl.Vector3DotProduct(dir, prev) < .95 || rl.Vector3Distance(view.Position, body) < 1.7 ||
			!inFightFrame(view, body) || fightOccluded(g, view.Position, body) {
			t.Fatal("lost the shot at frame", frame, prev, dir, view.Position)
		}
		prev = dir
	}
}

// Follow the drop from the east ledge in Castle. A camera looking
// straight back at the wall used to jump to the opposite side midair.
func TestV292ExhibitionLedge(t *testing.T) {
	g := loadRouteMap(t, "Castle")
	a := testBattle(soloBattle)
	p := &a.players[0]
	b := p.body
	g.waves, b.level = a.field, g
	g.duel.startVitals(b.actor.class)
	b.pos, b.yaw = rl.NewVector3(33.995, 1.6, 1.6814), 1.77
	p.brain.focus, p.brain.track.seen = 1, true
	c := a.avatar(1)
	c.name, c.enemyHP, c.pos = "Ninja 02", 100, rl.NewVector3(6.676, 0, 4.6272)
	for _, zoom := range []float32{3, 6, 10} {
		for _, fov := range cameraFOVs {
			b.pos.Y = 1.6
			x := battleExhibition{world: b, zoom: zoom, rate: 2, eye: scene{level: g, onFloor: true,
				target: rl.Vector3Add(b.pos, up), yaw: b.yaw, pitch: .39, fieldOfView: fov, cameraDistance: zoom, cameraFollowing: true}}
			prev := cameraDirection(x.eye.yaw, x.eye.pitch)
			for tick := range 36 {
				b.onFloor = tick >= 24
				b.pos.Y = max(0, 1.6-float32(tick*tick)/360)
				b.verticalSpeed = -float32(tick) / 3
				if b.onFloor {
					b.verticalSpeed = 0
				}
				view := x.camera(1. / 60)
				body := rl.Vector3Add(b.pos, up)
				dir := rl.Vector3Normalize(rl.Vector3Subtract(view.Position, view.Target))
				if rl.Vector3DotProduct(dir, prev) < .7 || rl.Vector3Distance(view.Position, body) < 1.7 ||
					!inFightFrame(view, body) || fightOccluded(g, view.Position, body) {
					t.Fatal("lost the shot", zoom, fov, tick, prev, dir, view.Position)
				}
				prev = dir
			}
		}
	}
}

func TestV292ExhibitionBalcony(t *testing.T) {
	g := loadRouteMap(t, "EightArenas")
	body := rl.NewVector3(-28.37, 4.400556, -5.89)
	head := rl.Vector3Add(body, rl.Vector3{Y: .48})
	x := battleExhibition{zoom: 6, centered: .45, eye: scene{level: g, onFloor: true, target: body, yaw: -2.525, pitch: .39}}
	eye := &x.eye
	eye.placeCamera(nil, x.zoom, 0, false)
	from := eye.viewCamera().Position
	if routeBlocked(g, from, body) || !routeBlocked(g, from, head) {
		t.Fatal("expected only the head behind the balcony", from)
	}
	eye.yaw, eye.pitch = x.openAngle(eye.yaw)
	eye.cameraFollowing = false
	eye.placeCamera(nil, x.zoom, 0, false)
	from = eye.viewCamera().Position
	if eye.cameraDistance < 1.7 || routeBlocked(g, from, body) || routeBlocked(g, from, head) {
		t.Fatal("failed to frame the fighter under the balcony", from)
	}
}

// When the director cuts to a corner in Altar the midpoint has room,
// but recentering on the fighter puts the camera on the far side of a wall.
func TestV292ExhibitionWallCut(t *testing.T) {
	g := loadRouteMap(t, "Altar")
	a := testBattle(soloBattle)
	p := &a.players[0]
	b := p.body
	g.waves = a.field
	b.level = g
	g.duel.startVitals(b.actor.class)
	b.pos = rl.NewVector3(3.0038593, -2, -42.17396)
	b.yaw = -1.29232833883730
	p.brain.focus, p.brain.track.seen = 1, true
	c := a.avatar(1)
	c.enemyHP, c.pos = 100, rl.NewVector3(4.998829, -2, -42.937588)
	x := battleExhibition{world: b, eye: scene{level: g, onFloor: true}, zoom: 6, rate: 4}
	view := x.camera(1. / 60)
	torso := rl.Vector3Add(b.pos, up)
	head := rl.Vector3Add(torso, rl.Vector3{Y: .48})
	if x.eye.cameraDistance < 1.7 || routeBlocked(g, view.Position, torso) || routeBlocked(g, view.Position, head) || !inFightFrame(view, torso) {
		t.Fatal("camera cut through a wall", view.Position, view.Target)
	}
}

// At 4x the fighter can move close to the barrier between two views.
// A steep diagonal looks into the floor here. A shallower pan fits.
func TestV292ExhibitionBarrier(t *testing.T) {
	g := loadRouteMap(t, "EightArenas")
	const yaw, pitch = 3.7508, .271
	body := rl.NewVector3(-28.145351, 4.788905, -3.5801)
	for _, zoom := range []float32{3, 6, 10} {
		x := battleExhibition{zoom: zoom, centered: .45, eye: scene{
			level: g, target: body, yaw: yaw, pitch: pitch, onFloor: true,
		}}
		if x.angleRoom(yaw, pitch) >= 1.75 {
			t.Fatal("expected a blocked camera", zoom)
		}
		x.eye.yaw, x.eye.pitch = x.recoverAngle(yaw, pitch, 4.05, false)
		x.eye.placeCamera(nil, zoom, 1./60, false)
		view := x.eye.viewCamera()
		direction := rl.Vector3Normalize(rl.Vector3Subtract(view.Position, view.Target))
		if rl.Vector3DotProduct(direction, cameraDirection(yaw, pitch)) < .95 ||
			x.eye.cameraDistance < 1.7 || fightOccluded(g, view.Position, body) || !inFightFrame(view, body) {
			t.Errorf("camera crossed the barrier or reversed at zoom %v: %v", zoom, view)
		}
	}
}

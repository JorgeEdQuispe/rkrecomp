package main

import (
	"math"
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func testParty(n int) *stageParty {
	data := &rkassets.WaveStage{Limit: 90, Starts: make([]rkassets.BattlePoint, n)}
	p := &stageParty{seats: make([]stageSeat, n), keyboard: 1, devices: [4]int32{-1, -1, -1, -1}}
	for i := range p.seats {
		m := &waveRun{data: data, party: p, seat: i, target: -1}
		b := &scene{level: &geometry{waves: m}}
		b.level.duel.startVitals(&classes[i])
		p.seats[i] = stageSeat{body: b, controls: splitArena{seat: i, watching: i}}
	}
	p.field = p.seats[0].body.level.waves
	return p
}

func TestStagePartyDevices(t *testing.T) {
	for n := 2; n <= 4; n++ {
		p := testParty(n)
		if p.field.party != p || p.alive() != n || p.health() != 100 {
			t.Fatal(n)
		}
		for mask := 0; mask < 16; mask++ {
			var present [4]bool
			pads := 0
			for i := range present {
				present[i] = mask&(1<<i) != 0
				if present[i] {
					pads++
				}
			}
			for pref := 0; pref <= 4; pref++ {
				ids := localPadIDs(present, pref, n)
				var used [4]bool
				first := min(2, max(0, n-pads))
				for i, id := range ids {
					if i < first || i >= n || i-first >= pads {
						if id != -1 {
							t.Fatal(n, mask, pref, i, ids)
						}
						continue
					}
					if id < 0 || id >= 4 || !present[id] || used[id] {
						t.Fatal(n, mask, pref, i, ids)
					}
					if i == first && pref > 0 && present[pref-1] && int(id) != pref-1 {
						t.Fatal("preferred", ids, pref)
					}
					used[id] = true
				}
			}
		}
		for _, w := range []int32{640, 761, 1920, 3841} {
			h := int32(521)
			panels := localPanels(w, h, n)
			count := 2
			if n > 2 {
				count = 4
			}
			for i, v := range panels[:count] {
				if v.Width != float32(w/2) || v.Height != float32(h/int32(count/2)) || v.X < 0 || v.Y < 0 || v.X+v.Width > float32(w) || v.Y+v.Height > float32(h) {
					t.Fatal(w, n, i, v)
				}
				for _, prev := range panels[:i] {
					if rl.CheckCollisionRecs(prev, v) {
						t.Fatal("overlap", prev, v)
					}
				}
			}
		}
		for i := 1; i < n; i++ {
			if p.keyboard != i {
				t.Fatal("keyboard", p.keyboard, i)
			}
			p.selectKeyboard(true)
		}
		if p.keyboard != 1 {
			t.Fatal("keyboard wrap", p.keyboard)
		}
	}
	p := testParty(4)
	p.seats[1].body.level.duel.bowDrawn = true
	p.devices[2] = 3
	p.selectKeyboard(true)
	if p.keyboard != 3 || p.seats[1].body.level.duel.bowDrawn {
		t.Fatal("stale draw after keyboard transfer")
	}
	p.devices[3] = 1
	p.selectKeyboard(false)
	if p.keyboard != 1 {
		t.Fatal("newly connected controller", p.keyboard)
	}
}

func TestStagePartySharedField(t *testing.T) {
	p := testParty(4)
	m := p.field
	bad := partyLineup{count: 5}
	if bad.check(m.data) == nil {
		t.Fatal("too many seats")
	}
	bad.count = 2
	bad.classes[1] = len(classes)
	if bad.check(m.data) == nil {
		t.Fatal("invalid class")
	}
	bad.classes[1], bad.cells[1] = 0, 3
	if bad.check(m.data) == nil {
		t.Fatal("invalid cell")
	}
	host, guest := p.seats[0].body, p.seats[1].body
	w := guest.level.waves
	m.enemies = []stageCreature{{cellSlot: 1, encounter: encounter{enemyHP: 1}, cellOwner: 0}, {cellSlot: 1, encounter: encounter{enemyHP: 1}, cellOwner: 1}}
	p.syncViews()
	if m.activeCell(1) != &m.enemies[0] || w.activeCell(1) != &m.enemies[1] || p.seats[2].body.level.waves.activeCell(1) != nil {
		t.Fatal("shared summon slot")
	}
	first, second := &bladeWindow{cut: 1}, &bladeWindow{cut: 2}
	m.enemies[0].lastBlade = first
	p.swapContacts(1)
	if w.enemies[0].lastBlade != nil {
		t.Fatal("attack leaked")
	}
	w.enemies[0].lastBlade = second
	p.swapContacts(1)
	if m.enemies[0].lastBlade != first {
		t.Fatal("lost first hit")
	}
	m.enemies = append(m.enemies, stageCreature{})
	p.syncViews()
	p.swapContacts(1)
	if w.enemies[0].lastBlade != second || len(p.seats[1].contacts) != 3 {
		t.Fatal("lost second hit")
	}
	p.swapContacts(1)
	m.chargers.placements = []pickup{{id: 1, amount: 150, transform: rl.MatrixIdentity()}}
	m.heals.placements = []pickup{{id: 2, amount: 25, transform: rl.MatrixIdentity()}}
	guest.level.duel.playerHP = 20
	host.level.duel.playerHP = 40
	w.stageSupplies(guest, m)
	m.stageSupplies(host, m)
	if w.cp != 150 || m.cp != 0 || guest.level.duel.playerHP != 45 || host.level.duel.playerHP != 40 {
		t.Fatal("double collection", m.cp, w.cp, guest.level.duel.playerHP, host.level.duel.playerHP)
	}
	m.enemies = nil
	p.syncViews()
	host.level.blessings.lights = []blessingLight{{pos: rl.Vector3{Y: .55}, heal: 11}}
	guest.collectBlessings()
	host.collectBlessings()
	if guest.level.duel.playerHP != 56 || host.level.duel.playerHP != 40 || len(host.level.blessings.lights) != 0 {
		t.Fatal("blessing shared twice")
	}
	far, fallen := p.seats[2].body, p.seats[3].body
	far.pos.X = 10.05
	far.level.duel.playerHP = 12
	fallen.level.duel.playerHP = 0
	guest.pos.X = 10
	host.castPrayer()
	if guest.level.duel.playerHP != 56+(guest.level.duel.hero.maxHealth()*30+50)/100 || far.level.duel.playerHP != 12 || fallen.level.duel.playerHP != 0 {
		t.Fatal("prayer radius or revived fallen player")
	}
	host.level.duel.playerHP = 0
	p.watch(0, false)
	if p.subject(0) != guest || p.alive() != 2 {
		t.Fatal("spectator")
	}
	p.watch(0, true)
	if p.subject(0) != far {
		t.Fatal("cycle")
	}
	p.watch(0, true)
	if p.subject(0) != guest {
		t.Fatal("skipping KO")
	}
	m.chaosPoints, w.chaosPoints = chaosPointCost, chaosPointCost
	if m.chaosReady() || !w.chaosReady() {
		t.Fatal("chaos enabled on a fallen seat")
	}
}

func TestStagePartyNewWave(t *testing.T) {
	p := testParty(2)
	m := p.field
	m.data.ID = 7
	m.enemies = make([]stageCreature, 12)
	seat := &p.seats[1]
	w := seat.body.level.waves
	seat.contacts = make([]*bladeWindow, 12)
	seat.contacts[11] = &bladeWindow{cut: 2}
	p.targets = make([]int, 12)
	p.targets[11] = 1
	w.target = 11
	m.spawn(p.seats[0].body.level, nil)
	m.enemies = append(m.enemies, stageCreature{encounter: encounter{enemyHP: 10}})
	p.syncViews()
	if w.target != -1 || len(seat.contacts) != 0 || p.targets[11] != 0 {
		t.Fatal("previous wave still selected")
	}
	w.chooseTarget(seat.body.pos, false)
	if w.target != 0 {
		t.Fatal("missing new target", w.target)
	}
}
func TestV292StagePartySpawns(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	bk := s.readCampaignBook()
	n, players := 0, 0
	s.controls = modern
	for i, f := range bk.briefs {
		if f.players < 2 {
			continue
		}
		l := partyLineup{count: f.players}
		for j := 1; j < l.count; j++ {
			l.classes[j] = (j + i) % len(classes)
			l.cells[j] = j - 1
		}
		if err := s.enterParty(i+1, l); err != nil {
			t.Fatal(i+1, err)
		}
		s.mouseLook = true
		m := s.level.waves
		p := m.party
		for j, seat := range p.seats {
			b := seat.body
			if b.pos != worldPoint(m.data.Starts[j].Position) {
				t.Fatal("start", i, j, b.pos, m.data.Starts[j])
			}
			hit := b.level.hit(rl.Vector3Add(b.pos, up), down)
			if !hit.Hit || hit.Distance > 2 || hit.Distance < .1 {
				t.Fatal("floor", i+1, j, b.pos, hit.Distance)
			}
			players++
			if j > 0 {
				b.level.waves.cp = 2000
			}
		}
		for tick := 0; tick < 240; tick++ {
			for j := 1; j < len(p.seats); j++ {
				g := &p.seats[j].controls
				g.keys = duelControls{Jump: tick == 5, Swap: tick == 68, Turn: int8((tick/14)%3) - 1}
				if tick < 24 {
					g.keys.Forward = 1
				}
				g.attacks.left = attackButton{pressed: tick%24 == 0, held: tick%24 < 14, released: tick%24 == 14}
				g.summon = tick == 49
			}
			s.stepPlayer(.05, rl.Vector3{}, padMotion{}, nil, false, false)
			for j, seat := range p.seats {
				b := seat.body
				if b.level.waves.elapsed != m.elapsed || math.IsNaN(float64(rl.Vector3LengthSqr(b.pos))) || b.pos.Y < b.level.bounds.Min.Y-6 {
					t.Fatalf("actor %d stage %d: %v time %.2f/%.2f", j, i+1, b.pos, b.level.waves.elapsed, m.elapsed)
				}
			}
			if m.finished {
				break
			}
		}
		t.Log("Stage", i+1, "joined", l.count, "alive", p.alive(), "foes", m.live(), "kills", m.kills)
		n++
	}
	if n != 33 || players != 86 {
		t.Fatal(n, players)
	}
	if files, err := os.ReadDir(s.progressDir); err != nil || len(files) != 0 {
		t.Fatalf("unexpected receipt %v", files)
	}
}

func TestV292StagePartyGate(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	for _, n := range []int{1, 2} {
		if err := s.enterParty(7, partyLineup{count: n}); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		var door *levelDoor
		for i := range s.level.doors {
			if s.level.doors[i].id == "door1" {
				door = &s.level.doors[i]
				break
			}
		}
		if door == nil {
			t.Fatal("door1 missing")
		}
		door.open = true
		m.pending, m.armed = nil, nil
		m.arm("switch:way1-enter")
		s.pos = rl.NewVector3(-157.82, 0, -173)
		if !s.level.inRoom("way1", s.pos) {
			t.Fatal("test must start just inside the trigger")
		}
		m.events(&s)
		for range 70 {
			m.elapsed += .05
			m.events(&s)
			s.advanceDoors(.05)
		}
		if !door.open || !m.armed["trigger:door1_close"] || !m.armed["switch:way1-exit"] {
			t.Fatal("front of door fired its close", n, m.pending)
		}
		s.pos.X = -155.9
		m.events(&s)
		if n == 2 {
			if !door.open {
				t.Fatal("teammate still in first room")
			}
			b := m.party.seats[1].body
			b.pos = rl.NewVector3(-156.7, 0, -173)
			m.events(&s)
			if !door.open {
				t.Fatal("door hit a crossing hero")
			}
			s.pos.X = -157.82
			b.pos.X = -155.9
			m.events(&s)
			if !door.open {
				t.Fatal("first player stepped back")
			}
			s.pos.X = -155.9
			m.events(&s)
		}
		if door.open || m.armed["trigger:door1_close"] {
			t.Fatal("failed to close after crossing", n, m.pending)
		}
	}
}

func TestV292StagePartyObjectives(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	slots := partyLineup{count: 2, classes: [4]int{0, 3}, cells: [4]int{0, 1}}
	if err := s.enterParty(45, slots); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	b := m.party.seats[1].body
	together := m.data.Events["switch:room1_enter"]
	rally := m.data.Events["switch:room1_enter2"]
	solo := m.data.Events["switch:sroom1_ss2"]
	pair := m.data.Events["switch:sroom1_ss3"]
	check := func(all, one bool) {
		t.Helper()
		if m.ready(solo, &s, 0) || !m.ready(pair, &s, 0) || m.ready(together, &s, 0) != all || m.ready(rally, &s, 0) != one {
			t.Fatal("incorrect Zadro branch", all, one, s.pos, b.pos)
		}
	}
	check(false, false)
	s.pos = rl.NewVector3(0, 0, 4)
	check(false, true)
	b.pos = s.pos
	check(true, false)
	b.spawn()
	if b.pos != worldPoint(m.data.Starts[1].Position) {
		t.Fatal("guest recovery moved to host start")
	}
	s.level.duel.playerHP = 0
	b.pos = rl.NewVector3(0, 0, -4)
	check(true, false)
	m.elapsed = 77
	m.finish(&s, true)
	m.finish(&s, true)
	h, err := readProgress(s.stageDirectory("045"))
	if err != nil || m.saveError != nil || h.Clears != 1 || h.Gold != m.reward.Gold || m.reward.Class == "" {
		t.Fatal("surviving guest", h, err, m.saveError)
	}
	if err := s.repeatStage(45); err != nil {
		t.Fatal(err)
	}
	m = s.level.waves
	if m.party == nil || m.party.lineup != slots || m.party.alive() != 2 {
		t.Fatal("lost lineup")
	}
	for _, seat := range m.party.seats {
		seat.body.level.duel.playerHP = 0
	}
	s.stepPlayer(.05, rl.Vector3{}, padMotion{}, nil, false, false)
	again, err := readProgress(s.stageDirectory("045"))
	if err != nil || again != h || !m.finished || m.reward.Class != "" {
		t.Fatal("team wipe changed record", again, err)
	}
}

func TestV292StagePartySummons(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	if err := s.enterParty(7, partyLineup{count: 2, cells: [4]int{0, 1}}); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	b := m.party.seats[1].body
	w := b.level.waves
	m.cp = m.data.Cells[0].SummonCP
	w.cp = m.party.seats[1].cell.SummonCP
	if msg, err := m.summon(&s, 1); err != nil || m.activeCell(1) == nil || w.activeCell(1) != nil {
		t.Fatal("host summon", msg, err)
	}
	if msg := w.guestSummon(b); w.activeCell(1) == nil || m.cp != 0 || w.cp != 0 || w.activeCell(1).class != m.data.Cells[1].Class {
		t.Fatal("guest summon", msg, m.cp, w.cp)
	}
	hostPet, guestPet := m.activeCell(1), w.activeCell(1)
	for _, pet := range []*stageCreature{hostPet, guestPet} {
		if body := pet.movementBody(); body.overlaps(s.heroBody()) || body.overlaps(b.heroBody()) || hostPet.movementBody().overlaps(guestPet.movementBody()) {
			t.Fatal("occupied summon", s.pos, b.pos, hostPet.pos, guestPet.pos)
		}
	}
	if len(m.cellLights) != 2 || len(w.cellLights) != 0 || w.sharedField() != m || m.cellLights[0].center != hostPet.pos || m.cellLights[1].center != guestPet.pos {
		t.Fatal("summons on the wrong field", m.cellLights, w.cellLights)
	}
	guestAt := guestPet.pos
	hostAt := hostPet.pos
	guestPet.attackWindup, guestPet.dangerLeft, guestPet.attackTarget = .3, 1, "previous_room"
	s.level.teleports = []rkassets.WorldTeleport{{Origin: m.data.Starts[1].Position, Destination: [3]float32{-128, .01, -173}, Width: 2, Height: 3}}
	m.party.syncViews()
	w.checkPortal(b)
	if b.pos.X != -128 || w.lastPortal == nil || m.lastPortal != nil || hostPet.pos != hostAt || floorDistance(b.pos, guestPet.pos) > 5 {
		t.Fatal("portal ownership", s.pos, b.pos, hostAt, hostPet.pos, guestPet.pos)
	}
	if guestPet.movementBody().overlaps(b.heroBody()) || guestPet.clip != "Recall" || guestPet.attackWindup != 0 || guestPet.dangerLeft != 0 || guestPet.attackTarget != "" {
		t.Fatal("guest portal did not start a fresh arrival", b.pos, guestPet.pos, guestPet.clip)
	}
	v := m.cellLights
	if len(v) != 4 || !v[2].departing || v[2].center != guestAt || v[3].departing || v[3].center != guestPet.pos {
		t.Fatalf("wrong portal effects: %+v", v)
	}
	m.elapsed += departLife + .01
	m.expireCellLights()
	if len(m.cellLights) != 3 {
		t.Fatal("incorrect departure lifetime")
	}
	m.elapsed += 1
	m.expireCellLights()
	if len(m.cellLights) != 0 {
		t.Fatal("stale arrival")
	}
}

func TestV292StagePartyLift(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	if err := s.enterParty(21, partyLineup{count: 2}); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	b := m.party.seats[1].body
	m.pending, m.armed = nil, nil
	m.arm("trigger:door12_open")
	m.arm("trigger:room1_mson1")
	m.arm("switch:room2-enter")
	s.pos = rl.NewVector3(0, 28, 0)
	b.pos = rl.NewVector3(1, 0, -1)
	for range 80 {
		m.elapsed += .05
		m.events(&s)
		s.advanceDoors(.05)
		m.party.syncViews()
	}
	if !m.liftDisabled || !m.armed["trigger:door12_close"] {
		t.Fatal("missing power cut or gate did not wait", m.pending)
	}
	s.pos = rl.NewVector3(-19.75, 28, 8.31)
	m.stageSupplies(&s, m)
	if s.jumping {
		t.Fatal("second floor unlocked without guardian")
	}
	if _, ok := s.activeLift(); ok {
		t.Fatal("misleading second floor marker")
	}
	pad, ok := b.activeLift()
	if !ok || floorDistance(pad, rl.NewVector3(19.75, 0, -8.68)) > .1 {
		t.Fatal("missing catch-up lift", pad)
	}
	b.pos = pad
	for range 80 {
		b.level.waves.stageSupplies(b, m)
		b.jumpStep(.05, false)
		if b.pos.Y >= 27.5 {
			b.walkAtSpeed(rl.NewVector3(-1, 0, 0), .05, 6.5)
		}
		m.elapsed += .05
		m.events(&s)
		s.advanceDoors(.05)
		m.party.syncViews()
		if !m.armed["trigger:door12_close"] && b.pos.Y >= 27.5 && b.level.inRoom("room2", b.pos) {
			b.pos, b.jumping = pad, false
			if _, ok := b.activeLift(); ok {
				t.Fatal("catch-up lift remained active after closure")
			}
			for range 30 {
				s.advanceDoors(.05)
			}
			b.pos = rl.NewVector3(-19.75, 49.5, 8.31)
			if b.mineExitRise() != 6.5 || b.groupInstruction() != "Salta y avanza hasta el borde del pozo" {
				t.Fatal("missing jump out of the recess", b.pos, b.groupInstruction())
			}
			for i := range 60 {
				b.jumpStep(.05, i == 0)
				if b.pos.Y >= 56 {
					b.walkAtSpeed(rl.NewVector3(1, 0, 0), .05, 6.5)
				}
				if !b.jumping {
					break
				}
			}
			if b.jumping || b.pos.Y < 55.4 || b.mineExitRise() > 0 {
				t.Fatal("failed to land on third floor", b.pos)
			}
			return
		}
	}
	t.Fatalf("J2 trapped after J1 reached next floor, pos %v, pending %v", b.pos, m.pending)
}

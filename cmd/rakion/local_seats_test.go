package main

import (
	"os"
	"path/filepath"
	"testing"

	"rakion/internal/rkassets"
)

func TestSeatProfiles(t *testing.T) {
	p, err := readLocalPlayers(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for host := range p.names {
		p.active = host
		s := scene{players: &p, actor: &geometry{class: &classes[1]}}
		e := newPartyEditor(&s, 4)
		e.draft.count = 4
		for j := 1; j < 4; j++ {
			e.selected = j
			if err := e.cycleProfile(&s); err != nil {
				t.Fatal(err)
			}
			id := e.draft.profiles[j]
			if id == 0 || !p.available(id, e.draft.profiles[1:j]) || p.nextSeat(id, -1, e.draft.profiles[1:j]) != 0 {
				t.Fatal(host, e.draft.profiles)
			}
		}
		for range localPlayerCount {
			before := e.draft.profiles[3]
			if err := e.cycleProfile(&s); err != nil {
				t.Fatal(err)
			}
			if e.draft.profiles[3] == before {
				t.Fatal("stuck on", before)
			}
		}
		if p.available(-1, nil) || p.available(7, nil) || p.available(host+1, nil) {
			t.Fatal("invalid seat")
		}
	}
	var l botLineup
	l.toggleGuest(4)
	l[4].profile = 3
	l.toggleGuest(1)
	if l[4].profile != 0 || l[1].profile != 0 || !l[1].guest {
		t.Fatal("moved old save to new player")
	}
}

func TestPartyReceiptsOnce(t *testing.T) {
	for failed := 0; failed < 3; failed++ {
		p := testParty(4)
		s := p.seats[0].body
		p.lineup = partyLineup{count: 4, profiles: [4]int{0, 2, 4, 0}}
		m := p.field
		m.data.ID = 19
		m.finished = true
		m.reward = rkassets.StageRank{Class: "A", Gold: 57, Exp: 81}
		m.elapsed = 36
		for i, k := range rkassets.DefaultCellTeam() {
			m.data.Cells[i].Class = k
		}
		for i := range p.seats {
			b := p.seats[i].body
			p.seats[i].kills = 7 + i
			b.actor = &geometry{class: &classes[i]}
			b.cellTeam = rkassets.CellTeam{"panzer", "dragon", "taurus"}
			b.progressDir = t.TempDir()
		}
		blocked := p.seats[failed].body.stageDirectory("019")
		if err := os.WriteFile(blocked, nil, 0600); err != nil {
			t.Fatal(err)
		}
		s.guide = &stageGuide{}
		m.saveVictory(s)
		if p.receipts != (localReceipts{}) || m.saveError != nil {
			t.Fatal("guide credited profiles")
		}
		s.guide = nil
		m.saveVictory(s)
		if m.saveError == nil || p.receipts[failed] || p.receipts[3] {
			t.Fatal("should fail one", p.receipts)
		}
		if err := os.Rename(blocked, blocked+".bak"); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			m.saveVictory(s)
		}
		if m.saveError != nil || p.receipts != (localReceipts{true, true, true, false}) {
			t.Fatal(m.saveError, p.receipts)
		}
		for i, seat := range p.seats {
			b := seat.body
			team := b.cellTeam
			if i == 0 {
				team = rkassets.DefaultCellTeam()
			}
			stats, err := readReceipts(b.stageDirectory("019"), func(c stageClear) {
				if c.Class != classes[i].id || c.Kills != seat.kills || c.Cells == nil || *c.Cells != team || c.Gold != 57 || c.Exp != 81 || c.Seconds != 36 {
					t.Fatal("wrong credit", i, c)
				}
			})
			if err != nil || i == 3 && stats.Clears != 0 || i < 3 && stats.Clears != 1 {
				t.Fatal(i, stats, err)
			}
		}
	}
}

func TestArenaSplitReceiptsOnce(t *testing.T) {
	for _, seat := range []int{1, 2, 5} {
		a := testBattle(teamBattle)
		s, b := a.players[0].body, a.players[seat].body
		a.guests = []*splitArena{{seat: seat}}
		a.lineup[seat] = botSlot{guest: true, profile: 3}
		s.progressDir, b.progressDir = t.TempDir(), t.TempDir()
		b.actor.class = &classes[2]
		for i, k := range rkassets.DefaultCellTeam() {
			a.field.data.Cells[i].Class = k
		}
		b.cellTeam = rkassets.CellTeam{"panzer", "dragon", "taurus"}
		a.players[seat].kills = 4
		a.players[seat].damage = 407
		a.series = battleSeries{total: 3, played: 1}
		a.series.scores[seat].pay = arenaPay{Gold: 300, Exp: 300}
		a.finish(0, "test")
		blocked := filepath.Join(b.progressDir, "arena")
		if err := os.WriteFile(blocked, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := a.saveRound(s); err == nil || a.saved || a.receipts != (localReceipts{true}) {
			t.Fatal(err, a.receipts)
		}
		if err := os.Rename(blocked, blocked+".bak"); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			if err := a.saveRound(s); err != nil || !a.saved {
				t.Fatal(err)
			}
		}
		for i, body := range []*scene{s, b} {
			h, err := readBattleHistory(body.progressDir, withRounds)
			if err != nil || h.total.rounds != 1 || len(h.recent) != 1 {
				t.Fatal(i, err, h.total)
			}
			if i == 1 {
				r := h.recent[0]
				if r.Kills != 4 || r.Damage != 407 || r.Team != b.cellTeam || r.Class != classes[2].id || r.Exp != a.standings().scores[seat].pay.Exp-300 || r.Round != 2 || (r.Result == "victoria") != (seat%2 == 0) {
					t.Fatal(seat, r)
				}
			}
		}
	}
}

func TestV292AssignedProfiles(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	p, err := readLocalPlayers(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p.active = 1
	s.players = &p
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(s.loadPlayerSlots(p.directory(p.active)))
	must(s.selectClass(1))
	base := s.actor.style
	a := testArmory(t, &s)
	must(saveClear(s.stageDirectory("001"), stageClear{Class: "swordman", Rank: "A", Gold: 15000, Exp: a.profile.growth.Thresholds[45], Seconds: 40}))
	a = testArmory(t, &s)
	must(a.buy(&s, 1001))
	must(a.equip(&s, 0, 1001))
	must(a.applyLook(&s))
	profile := a.profile
	profile.points[0] = 6
	must(s.saveProfile(profile))
	must(s.equipCellLevel(0, "taurus", 1))
	hero, look := s.campaignHero(), s.actor.style
	must(p.selectPlayer(&s, 0))
	if s.actor.style != base || look == base || hero.stats == classes[1].stats {
		t.Fatal("expected different loadouts")
	}
	l := partyLineup{count: 4, profiles: [4]int{0, 2, 3, 4}, classes: [4]int{1, 1, 2, 3}}
	before := s.level
	bad := l
	bad.profiles[3] = bad.profiles[1]
	if err := s.enterParty(19, bad); err == nil || s.level != before {
		t.Fatal("duplicate identity", err)
	}
	must(s.enterParty(19, l))
	m := s.level.waves
	seats := m.party.seats
	guest := seats[1].body
	if guest.actor.style != look || guest.level.duel.hero.stats != hero.stats || guest.progressDir != p.directory(1) || guest.cellTeam[0] != "taurus" || seats[1].cell.Class != "taurus" || s.level.duel.hero.stats != classes[1].stats || s.actor.style != base {
		t.Fatal("wrong combat profile", guest.cellTeam, guest.level.duel.hero.stats, hero.stats, seats[1].cell)
	}
	for i, seat := range seats {
		if seat.body.progressDir != p.directory(i) {
			t.Fatal(i, seat.body.progressDir)
		}
	}
	m.reward = rkassets.StageRank{Class: "S", Gold: 80, Exp: 90}
	m.finished = true
	m.elapsed = 110
	m.saveVictory(&s)
	if m.saveError != nil || m.party.receipts.labels() != "J1 · J2 · J3 · J4" {
		t.Fatal(m.saveError, m.party.receipts)
	}
	must(s.repeatStage(19))
	if s.level.waves.party.seats[1].body.actor.style != look {
		t.Fatal("lost profile on retry")
	}
	var lineup botLineup
	lineup[3] = botSlot{guest: true, profile: 2, classNumber: 2}
	must(s.startBattleRound(0, leaderBattle, 6, lineup, battleSeries{total: 2}))
	match := s.level.waves.battle
	guest = match.players[3].body
	if guest.actor.style != look || guest.level.duel.hero.stats != classes[1].stats || guest.progressDir != p.directory(1) {
		t.Fatal("arena outfit or base stats")
	}
	match.finish(1, "test")
	must(match.saveRound(&s))
	must(s.restartRun())
	second := s.level.waves.battle
	if second.players[3].body.progressDir != p.directory(1) || second.roundNumber() != 2 {
		t.Fatal("lost guest on next round")
	}
}

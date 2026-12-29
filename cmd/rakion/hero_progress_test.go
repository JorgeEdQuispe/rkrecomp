package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rakion/internal/rkassets"
)

func TestCampaignProfileReceipts(t *testing.T) {
	s := scene{progressDir: t.TempDir()}
	apply := func(id string, hero int, exp int) {
		t.Helper()
		if err := saveClear(s.stageDirectory(id), stageClear{Class: classes[hero].id, Rank: "A", Exp: exp, Gold: 20, Seconds: 67, Kills: 17}); err != nil {
			t.Fatal(err)
		}
	}
	apply("001", 0, 32)
	apply("001", 1, 52)
	apply("001", 0, 80)
	apply("004", 0, 14)
	check := s.readCampaignHistory(totalsOnly)
	if check.credits[0] != (heroCredit{126, 51, 3, 2}) || check.credits[1] != (heroCredit{52, 17, 1, 1}) || check.earnedExp != 178 || check.earnedGold != 80 {
		t.Fatal(check.credits)
	}
	if err := os.WriteFile(filepath.Join(s.stageDirectory("004"), "clear-z.json"), []byte(`{"rank":"S","exp":-500}`), 0600); err != nil {
		t.Fatal(err)
	}
	b := s.readCampaignHistory(totalsOnly)
	if !b.incomplete || b.credits[0].exp != 112 || b.credits[0].stages != 1 {
		t.Fatal("partial stage was counted", b.credits)
	}
}

func TestHeroStatPoints(t *testing.T) {
	g := &rkassets.PlayerGrowth{}
	for i := range g.Thresholds {
		g.Thresholds[i] = (i + 1) * 10
	}
	for i := range g.Stats {
		g.Stats[i].Limit = 180
	}
	p := heroProfile{growth: g, credit: heroCredit{exp: 20}}
	if p.level() != 3 || p.available() != 6 || !p.assign(2, 5) || !p.assign(2, 5) || p.points[2] != 6 || p.assign(1, 1) {
		t.Fatal(p)
	}
	if !p.assign(2, -9) || p.available() != 6 || p.assign(-1, 1) || p.assign(len(p.points), 1) {
		t.Fatal(p)
	}
	p.credit.exp = 2000
	if !p.assign(8, 200) || p.assign(8, 1) || p.points[8] != 180 || p.available() != 114 || p.level() != 99 {
		t.Fatal(p)
	}
	if _, v := p.expBar(); v != 1 {
		t.Fatal(v)
	}
	p.points[9] = 115
	if p.valid() {
		t.Fatal("allocation exceeds earned points")
	}
	p.points[9] = -1
	if p.valid() {
		t.Fatal("negative allocation")
	}
}

func TestV292HeroProfile(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	original := classes
	for i, c := range classes {
		if err := saveClear(s.stageDirectory("001"), stageClear{Class: c.id, Rank: "S", Exp: 13840, Seconds: 152, Kills: 100, Gold: 110}); err != nil {
			t.Fatal(err)
		}
		b := s.readCampaignHistory(totalsOnly)
		p, err := s.profile(i, &b)
		if err != nil || p.level() != 19 || p.available() != 54 || p.trained() != &classes[i] {
			t.Fatal(c.id, err)
		}
		p.points = statPoints{5, 5, 5, 5, 5, 5, 5, 5, 5, 5}
		if err := s.saveProfile(p); err != nil {
			t.Fatal(err)
		}
		loaded, err := s.profile(i, &b)
		if err != nil || loaded.points != p.points || loaded.available() != 4 {
			t.Fatal(loaded, err)
		}
		stats := loaded.trained().stats
		if stats.health != c.stats.health+10 || stats.armor != c.stats.armor+10 || stats.basic != c.stats.basic+5 || stats.special != c.stats.special+5 || stats.cellDestruction != c.stats.cellDestruction+5 || stats.grip != c.stats.grip+5 || stats.ranged != c.stats.ranged+5 || stats.moveSpeed <= c.stats.moveSpeed || stats.attackSpeed <= c.stats.attackSpeed || stats.cellCapacity <= c.stats.cellCapacity {
			t.Fatal(c.id, stats)
		}
	}
	if classes != original {
		t.Fatal("changed shared base stats")
	}
	for _, id := range []int{1, 4} {
		if err := s.enterStage(id); err != nil {
			t.Fatal(err)
		}
		c := s.combatClass()
		if s.classIndex() != 0 || c == s.actor.class || s.level.duel.playerHP != 135 || s.level.duel.playerArmor != 135 || c.stats.cellCapacity != 4700 || math.Abs(float64(s.classSpeed(ninjaMoveStat))-6.61) > .0001 {
			t.Fatal(id, c.stats, s.level.duel.playerHP, s.level.duel.playerArmor)
		}
		d := &s.level.duel
		s.swing(d)
		baseTime := s.actor.motion.play.ClipTime(comboClip(meleeStrike))
		if d.playerWait >= baseTime || d.playerWait <= 0 || math.Abs(float64(d.playerWait*c.meleeRate()-baseTime)) > .00001 {
			t.Fatal("attack speed", d.playerWait, baseTime)
		}
		if c.hitDamage(100, meleeStrike, &opponent{character: true}) != 65 || c.hitDamage(100, meleeStrike, &opponent{}) != 79 {
			t.Fatal("damage bonuses")
		}
	}
	if err := s.enterTutorial(false); err != nil {
		t.Fatal(err)
	}
	if s.combatClass() != &classes[0] || s.level.duel.playerHP != 125 {
		t.Fatal("campaign stats leaked into tutorial")
	}
	if err := s.startConfiguredBattle(0, leaderBattle, 4, botLineup{}); err != nil {
		t.Fatal(err)
	}
	if s.combatClass() != &classes[0] || s.level.duel.playerArmor != 125 {
		t.Fatal("campaign stats leaked into arena")
	}
	b := s.readCampaignHistory(totalsOnly)
	if b.earnedExp != len(classes)*13840 || b.earnedGold != len(classes)*110 {
		t.Fatal("build changed earned rewards")
	}
	p, err := s.profile(0, &b)
	if err != nil {
		t.Fatal(err)
	}
	p.points = statPoints{}
	if err := s.saveProfile(p); err != nil || s.campaignHero() != &classes[0] {
		t.Fatal("refund", err)
	}
	for _, raw := range []string{"garbage", "[1]", "[0,0,0,0,0,0,-1,0,0,0]", "[55,0,0,0,0,0,0,0,0,0]"} {
		if err := savePreference(s.progressDir, buildName(0), raw); err != nil {
			t.Fatal(err)
		}
		if _, err := s.profile(0, &b); err == nil || s.campaignHero() != &classes[0] {
			t.Fatal("invalid build accepted", raw)
		}
	}
}

func TestV292HeroLevelReport(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	for i := 1; i <= 2; i++ {
		if err := s.enterStage(1); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		m.kills = 100
		m.finish(&s, false)
		r := s.stageReport()
		if !r.saved || r.reward.Exp != 32 || r.levelLabel == "" || strings.Contains(r.levelUp, "+3") != (i == 2) {
			t.Fatal("level report", i, r.levelLabel, r.levelUp, r.reward)
		}
	}
	b := s.readCampaignHistory(totalsOnly)
	if b.credits[0].exp != 64 || b.credits[0].wins != 2 {
		t.Fatal(b.credits)
	}
}

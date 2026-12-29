package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

// Reuse the CPU rigs of the local room: each fighter has a private
// playback, full weapon bounds, collision geometry and its own Chaos form.
func battleWithRigs(r *pcRound) *arenaBattle {
	a := testBattle(teamBattle)
	a.target = 20
	for i := range a.players {
		p := &a.players[i]
		k := max(0, i-1)
		level := *r.bodies[0].level
		level.duelRoom = false
		level.waves = p.body.level.waves
		level.waves.elapsed = a.field.elapsed
		p.body.level = &level
		p.body.actor = r.roster[i%2][k]
		p.body.mouseLook = true
		p.foe = opponent{character: true, radius: .32, height: 1.8, hp: 250}
		p.reset(p.base)
		p.body.pos = r.starts[0].Pos
		a.syncPlayer(i)
	}
	return a
}
func TestV292BattleHealing(t *testing.T) {
	r := setupDuelRound(t)
	for _, caster := range []int{0, 2, 3} {
		a := battleWithRigs(r)
		primary, ally, far, foe := a.players[caster].body, a.players[(caster+2)%6].body, a.players[(caster+4)%6].body, a.players[(caster+1)%6].body
		for _, b := range []*scene{primary, ally, far, foe} {
			b.level.duel.playerHP = 1
		}
		far.pos.X += 10.01
		ally.pos.X += 10
		for i := range a.players {
			a.syncPlayer(i)
		}
		a.refreshView(caster)
		primary.chaosStrike(chaosPrayer, nil, true)
		d := &ally.level.duel
		heal := (d.hero.maxHealth()*30 + 50) / 100
		a.refreshView(0)
		a.refreshView(caster)
		if d.playerHP != 1+heal || d.playerArmor != d.hero.stats.armor || a.avatar((caster+2)%6).enemyHP != d.playerHP+d.playerArmor || len(ally.level.combatFX.heals) != 1 {
			t.Fatalf("caster %d: lost or misdirected heal %d (%d)", caster, d.playerHP, heal)
		}
		for _, b := range []*scene{primary, far, foe} {
			if b.level.duel.playerHP != 1 {
				t.Fatal("healed caster, distant ally or opponent")
			}
		}
		d.playerHP = 0
		primary.chaosStrike(chaosPrayer, nil, true)
		if d.playerHP != 0 {
			t.Fatal("unexpected revival")
		}
		d.playerHP = d.hero.maxHealth() - 1
		primary.chaosStrike(chaosPrayer, nil, true)
		if d.playerHP != d.hero.maxHealth() {
			t.Fatal("overheal")
		}
		// A normal blessing may outlive the mage. Opponents cannot take it.
		primary.level.duel.playerHP = 0
		light := blessingLight{pos: rl.Vector3Add(foe.pos, rl.Vector3{Y: .55}), heal: 24}
		primary.level.blessings.lights = []blessingLight{light}
		primary.collectBlessings()
		if len(primary.level.blessings.lights) != 1 || foe.level.duel.playerHP != 1 {
			t.Fatal("enemy picked up blessing")
		}
		d.playerHP = 1
		ally.pos = foe.pos
		primary.collectBlessings()
		primary.collectBlessings()
		if d.playerHP != 25 || len(primary.level.blessings.lights) != 0 {
			t.Fatal("wrong beneficiary or repeated heal", caster, d.playerHP)
		}
		primary.level.blessings.lights = []blessingLight{light}
		strike := combatSample{origin: light.pos, reach: 1}
		a.strikeBlessings((caster+2)%6, strike)
		if len(primary.level.blessings.lights) != 1 {
			t.Fatal("friendly strike broke light")
		}
		a.strikeBlessings((caster+1)%6, strike)
		if len(primary.level.blessings.lights) != 0 {
			t.Fatal("unobstructed enemy strike did not break light")
		}
	}
}

func TestV292BattleBotChaos(t *testing.T) {
	r := setupDuelRound(t)
	for id, c := range classes {
		a := battleWithRigs(r)
		seat := id + 1
		victim := 0
		if seat%2 == 0 {
			victim = 1
		}
		p, q := &a.players[seat], &a.players[victim]
		b := p.body
		w := b.level.waves
		q.body.pos = r.starts[1].Pos
		for i := range a.players {
			if i != seat && i != victim {
				a.players[i].body.level.duel.playerHP = 0
			}
			a.syncPlayer(i)
		}
		a.refreshView(seat)
		target := a.botGoal(seat)
		if target == nil || target.pos != q.body.pos {
			t.Fatal("missing target", seat)
		}
		for n := range chaosPointCost {
			a.tryBotChaos(seat, target, 1.45, true)
			if b.activeActor() != b.actor {
				t.Fatal("transformed before earning beads", c.id, n)
			}
			a.onKill(seat, victim)
		}
		if w.chaosPoints != chaosPointCost || q.body.level.waves.arenaBeads() != chaosPointCost || w.kills != chaosPointCost || w.cp != chaosPointCost*q.body.actor.class.maxHealth()/2 {
			t.Fatal("reward went to wrong fighter")
		}
		a.tryBotChaos(seat, target, 1.45, false)
		a.tryBotChaos(seat, target, 31, true)
		if b.activeActor() != b.actor {
			t.Fatal("wasted transform out of range")
		}
		for frame := range 150 {
			a.refreshView(seat)
			a.botStep(seat, 1./60)
			a.syncPlayer(seat)
			if frame == 0 && (w.chaosPoints != 0 || b.activeActor() == b.actor || a.avatar(seat).canBeGripped() || a.avatar(seat).motion != b.activeActor().motion) {
				t.Fatalf("%s: transformation not visible or immune", c.id)
			}
			a.field.elapsed += 1. / 60
			if p.damage > 0 {
				break
			}
		}
		if p.damage == 0 {
			t.Errorf("%s did not land a hit after transforming", c.id)
		}
		t.Log(c.id, p.damage)
		a.field.elapsed += chaosDuration
		a.refreshView(seat)
		a.syncPlayer(seat)
		if b.activeActor() != b.actor || a.avatar(seat).motion != b.actor.motion {
			t.Fatal("stuck in Chaos", c.id)
		}
	}
}

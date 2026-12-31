package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestArenaBotSupport(t *testing.T) {
	a := testBattle(teamBattle)
	leader, patient := a.players[0].body, a.players[2].body
	patient.pos = rl.Vector3{}
	g := patient.level
	g.collisionMeshes = []collisionMesh{}
	g.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-8, 0, -8), rl.NewVector3(0, 0, 8), rl.NewVector3(8, 0, -8)))
	g.duel.playerHP = 20
	item := pickup{transform: rl.MatrixTranslate(2, 0, 0)}
	leader.level.items.placements = []pickup{item}
	if v := a.seekHeal(2, 12); v.X < .99 || a.seekHeal(2, 2) != (rl.Vector3{}) {
		t.Fatal("did not seek a safe vial, or fled a close fight", v)
	}
	a.order = orderFollow
	if a.seekHeal(2, 12) != (rl.Vector3{}) {
		t.Fatal("abandoned a direct order to fetch a vial")
	}
	a.order = orderFree
	leader.level.items.collect(rl.NewVector3(2, 0, 0))
	if a.seekHeal(2, 12) != (rl.Vector3{}) {
		t.Fatal("pursued a collected vial")
	}
	light := blessingLight{pos: rl.NewVector3(0, .55, -2), heal: 25}
	a.players[1].body.level.blessings.lights = []blessingLight{light}
	if a.seekHeal(2, 12) != (rl.Vector3{}) {
		t.Fatal("pursued hostile blessing")
	}
	leader.level.blessings.lights = []blessingLight{light}
	if v := a.seekHeal(2, 12); v.Z > -.99 {
		t.Fatal("ignored nearby friendly blessing", v)
	}
	leader.level.blessings.lights[0].pos.Y += 3
	if a.seekHeal(2, 12) != (rl.Vector3{}) {
		t.Fatal("sought healing through a floor")
	}
	leader.level.blessings.lights[0].pos = rl.NewVector3(5.5, .55, 0)
	if a.seekHeal(2, 12) != (rl.Vector3{}) {
		t.Fatal("ran off a ledge to pick up healing")
	}
	leader.level.blessings.lights[0] = light
	a.carrier = 2
	if a.seekHeal(2, 12) != (rl.Vector3{}) {
		t.Fatal("abandoned the sword objective")
	}
}

func TestArenaBotObjectives(t *testing.T) {
	a := testBattle(leaderBattle)
	a.lineup.toggleLeader(2)
	leader := a.players[2].body
	leader.pos = rl.Vector3{}
	target := &a.field.enemies[0]
	target.pos.Z = -15
	a.players[0].body.pos.Z = 2
	if a.leaderPace(2, target, 15) >= 1 || a.leaderPace(0, target, 15) != 1 || a.leaderPace(2, target, 4) != 1 {
		t.Fatal("leader did not let a nearby teammate take point, or slowed a close fight")
	}
	a.players[0].body.pos.Z = -6
	if a.leaderPace(2, target, 15) != 1 {
		t.Fatal("leader fell behind the escort")
	}
	a = testBattle(golemBattle)
	for i := range a.players {
		a.players[i].body.level.collisionMeshes = []collisionMesh{}
	}
	gold := &a.field.enemies[a.gold]
	gold.pos = rl.Vector3{X: 5}
	if !a.contestGold(2, gold, 4) || a.contestGold(4, gold, 4) || a.contestGold(2, gold, 1.5) {
		t.Fatal("wrong gold priority")
	}
	a.players[0].body.pos.X = 5.5
	if a.contestGold(2, gold, 4) {
		t.Fatal("ignored the human at the objective")
	}
	a.players[0].body.level.duel.playerHP = 0
	a.players[4].body.level.duel.playerHP = 0
	if a.contestGold(2, gold, 4) {
		t.Fatal("relied on defeated teammates")
	}
}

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

func TestV292BotBlessing(t *testing.T) {
	a := battleWithRigs(setupDuelRound(t))
	p := &a.players[0]
	b := p.body
	a.series.cpu = true
	ally := a.players[2].body
	ally.level.duel.playerHP -= 30
	if a.prepareBlessing(0) {
		t.Fatal("cast a support light while surrounded")
	}
	for i := 1; i < len(a.players); i += 2 {
		a.players[i].body.pos.X += 60
		a.syncPlayer(i)
	}
	if !a.prepareBlessing(0) || !p.brain.secondary || p.brain.hold <= chargeHoldDelay || b.level.blessings.casts != 0 {
		t.Fatal("failed to start a real charge for an injured teammate")
	}
	const dt = 1. / 60
	for frame := 0; frame < 300; frame++ {
		var pad padMotion
		r := &p.brain
		r.buttons(&pad, false, r.hold > 0)
		b.readCombat(dt, pad, false)
		if r.hold <= 0 {
			break
		}
		r.hold = max(0, r.hold-dt)
	}
	if b.level.duel.request != chargedStrike {
		t.Fatal("incomplete healing charge")
	}
	p.brain = battleBrain{}
	b.level.blessings.casts = 4
	if a.prepareBlessing(0) {
		t.Fatal("exceeded blessing limit")
	}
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

func TestArenaBowRetreat(t *testing.T) {
	a := testBattle(teamBattle)
	b := a.players[0].body
	b.actor.class = &classes[3]
	b.level.collisionMeshes = []collisionMesh{}
	b.level.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-8, 0, -8), rl.NewVector3(0, 0, 8), rl.NewVector3(8, 0, -8)))
	if v := b.bowRetreat(); v.Z != 1 || v.X != 0 {
		t.Fatal("expected a direct step away from a rush", v)
	}
	block := a.avatar(1)
	block.enemyHP, block.pos.Z = 50, 1.4
	block.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
	if v := b.bowRetreat(); v.X == 0 || v.Z <= 0 {
		t.Fatal("did not angle away from a body", v)
	}
	b.level.staticCollision = nil
	if v := b.bowRetreat(); v != (rl.Vector3{}) {
		t.Fatal("backed off a ledge", v)
	}
}

func TestArenaMageVolley(t *testing.T) {
	a := testBattle(teamBattle)
	p := &a.players[0]
	p.body.actor.class = &classes[0]
	g := p.body.level
	g.collisionMeshes = []collisionMesh{}
	target := a.avatar(1)
	target.pos.Z, target.facing = 9, 180
	foe := a.avatar(3)
	foe.stageFoe = &opponent{character: true}
	foe.enemyHP = 200
	foe.class, foe.clip, foe.time = "ninja", "ChangeTo_Weapon02", .34
	foe.pos = rl.NewVector3(2, 0, 10)
	r := &p.brain
	advance := func(reason string) {
		t.Helper()
		p.guardThreat(target, 9)
		if r.block != 0 {
			t.Fatal("unexpected guard", reason)
		}
	}
	advance("no caster to cover")
	r.coveringMage = true
	foe.friendly = true
	advance("friendly fire")
	foe.friendly = false
	foe.time = .2
	advance("too soon")
	foe.time, foe.facing = .34, 180
	advance("aiming away")
	foe.facing, foe.pos.Z = 180, -10
	advance("behind the guard")
	foe.facing, foe.pos.Z = 0, 10
	g.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-4, 0, 5), rl.NewVector3(4, 0, 5), rl.NewVector3(0, 5, 5)))
	advance("behind a wall")
	g.staticCollision = nil
	p.guardThreat(target, 9)
	if r.block < 2 || r.defend <= r.block {
		t.Fatal("vulnerable to the rest of the volley")
	}
	r.block = 0
	advance("cooldown")
	r.defend = 0
	foe.class = "swordman"
	advance("changing to a dagger")
	foe.clip = "Range_Draw"
	p.guardThreat(target, 9)
	if r.block <= 0 || r.block > .4 || r.defend <= r.block {
		t.Fatal("expected a short guard for a dagger")
	}
}

func TestArenaMageQuickShot(t *testing.T) {
	a := testBattle(teamBattle)
	p := &a.players[0]
	p.body.level.collisionMeshes = []collisionMesh{}
	c := a.avatar(1)
	c.stageFoe, c.enemyHP = &opponent{character: true}, 200
	c.class, c.clip, c.pos.Z = "battlebow", "Range_Draw", 8
	c.motion = &actorMotion{stance: "Bow", bowTension: .66}
	advance := func(target *stageCreature, reason string) {
		t.Helper()
		p.guardThreat(target, target.pos.Z)
		if p.brain.block > 0 {
			t.Fatal("unexpected guard", reason)
		}
	}
	advance(c, "not a mage")
	p.body.actor.class = &classes[0]
	other := a.avatar(3)
	other.pos.Z, other.class = 7, "battlebow"
	advance(other, "not following this archer")
	c.friendly = true
	advance(c, "friendly archer")
	c.friendly, c.immortal = false, true
	advance(c, "protected archer")
	c.immortal, c.enemyHP = false, 0
	advance(c, "defeated archer")
	c.enemyHP, c.pos.Z = 200, 12
	advance(c, "outside quick shot range")
	c.pos.Z, c.motion.bowTension = 8, .55
	advance(c, "string barely drawn")
	c.motion.bowTension = .66
	p.guardThreat(c, 8)
	if p.brain.block <= 0 || p.brain.defend <= p.brain.block {
		t.Fatal("left an isolated mage exposed to a short draw")
	}
}

func TestArenaMageSecondArrow(t *testing.T) {
	for _, test := range []struct {
		difficulty int
		stance     string
		ally       bool
		react      bool
	}{
		{veteranBot, "Bow", false, true},
		{veteranBot, "Bow", true, false},
		{veteranBot, "Dagger", false, false},
		{regularBot, "Bow", false, false},
	} {
		a := testBattle(teamBattle)
		a.lineup[0].difficulty = test.difficulty
		p := &a.players[0]
		p.body.actor.class, p.body.actor.integratedWeapon = &classes[0], true
		p.body.level.collisionMeshes = []collisionMesh{}
		a.route = buildArenaPath(p.body.level)
		if test.ally {
			a.players[2].body.actor.class = &classes[0]
			a.avatar(2).pos = a.players[2].body.pos
		}
		c := a.avatar(1)
		c.stageFoe, c.enemyHP = &opponent{character: true}, 200
		c.class, c.pos.Z = "battlebow", 9
		c.motion = &actorMotion{stance: test.stance}
		d := &p.body.level.duel
		d.hurtLeft = .2
		pad, _, _ := a.botInput(0, 1./60)
		if !pad.guardHeld || p.brain.coveringMage != test.ally || p.brain.defend <= p.brain.block {
			t.Fatalf("%+v: no initial guard or recovery window", test)
		}
		// The first guard is over. The bot must still advance for a
		// moment, then it can react to the next visible draw.
		d.hurtLeft = 0
		c.clip, c.motion.stance, c.motion.bowTension = "Range_Draw", "Bow", .9
		for frame := 1; frame <= 75; frame++ {
			pad, _, _ = a.botInput(0, 1./60)
			if frame == 55 && (pad.guardHeld || pad.walk == (rl.Vector3{})) {
				t.Fatalf("%+v: failed to advance between shots", test)
			}
		}
		if pad.guardHeld != test.react || p.brain.approach <= 0 {
			t.Fatalf("%+v: guard=%t, approach=%g after second draw", test, pad.guardHeld, p.brain.approach)
		}
	}
}

func TestArenaBowCover(t *testing.T) {
	a := testBattle(teamBattle)
	p := &a.players[0]
	p.body.actor.class = &classes[0]
	g := p.body.level
	g.collisionMeshes = []collisionMesh{}
	c := a.avatar(1)
	c.stageFoe, c.enemyHP = &opponent{character: true}, 200
	c.class, c.clip, c.pos.Z = "battlebow", "Range_Draw", 10
	c.motion = &actorMotion{stance: "Bow", bowTension: .79}
	c.time = .34
	r := &p.brain
	r.coveringMage = true
	advance := func(reason string) {
		t.Helper()
		p.guardThreat(c, c.pos.Z)
		if r.block != 0 {
			t.Fatal("unexpected guard", reason)
		}
	}
	advance("partial draw, even late in the clip")
	c.pos.Z, c.motion.bowTension, c.time = 20, .85, .08
	c.facing = 35
	advance("arrow aimed at another fighter")
	c.facing = 0
	c.motion.stance = "Sword"
	advance("wrong weapon")
	c.motion.stance = "Bow"
	g.staticCollision = buildCollisionTree(appendFace(nil, rl.NewVector3(-4, 0, 5), rl.NewVector3(4, 0, 5), rl.NewVector3(0, 5, 5)))
	advance("wall")
	g.staticCollision = nil
	c.pos.Z = 31
	advance("too far")
	c.pos.Z = 2
	advance("melee")
	c.pos.Z = 20
	p.guardThreat(c, 20)
	draw := r.block
	if draw < .5 || draw > .65 || r.defend <= draw {
		t.Fatal("guard should cover the last part of the draw and the flight", draw, r.defend)
	}
	r.block = 0
	advance("cooldown")
	r.defend = 0
	c.clip = "Range_Standby"
	p.guardThreat(c, 20)
	ready := r.block
	if ready <= 0 || ready >= draw {
		t.Fatal("full draw should need a shorter guard", ready)
	}
	r.block, r.defend = 0, 0
	c.clip, c.time = "Range_Shoot", .15
	advance("arrow already gone")
	c.time = .04
	target := a.avatar(3)
	target.pos.Z = -10
	p.guardThreat(target, 10)
	if r.block > 0 {
		t.Fatal("guarded a shot from behind")
	}
	target.pos.Z = 10
	p.guardThreat(target, 10)
	if r.block <= .3 || r.block >= ready {
		t.Fatal("missed a fresh shot while focusing another opponent", r.block)
	}
}

func TestArenaCasterPair(t *testing.T) {
	a := testBattle(teamBattle)
	p, ally := &a.players[0], a.players[2].body
	p.body.actor.class, ally.actor.class = &classes[0], &classes[0]
	p.body.level.collisionMeshes = []collisionMesh{}
	c := a.avatar(1)
	c.pos.Z, c.class, c.clip = 10, "blacksmith", "Range_Draw"
	a.avatar(2).pos = ally.pos
	if !a.coverCaster(0, c) {
		t.Fatal("left a nearby mage exposed")
	}
	r := &p.brain
	r.coveringMage = true
	p.guardThreat(c, 10)
	if r.block != 0 {
		t.Fatal("guarded before the draw")
	}
	c.time = .24
	p.guardThreat(c, 10)
	if r.block <= 0 || r.block >= r.defend {
		t.Fatal("missing guard against an exposed draw")
	}
	r.block, r.defend = 0, 0
	c.class, c.clip = "ninja", "ChangeTo_Weapon02"
	p.guardThreat(c, 10)
	if r.block > 0 {
		t.Fatal("stopped too early to cover the volley")
	}
	c.time = .42
	p.guardThreat(c, 10)
	if r.block < 1 || r.approach <= r.block {
		t.Fatal("forgot to guard and approach")
	}
	r.delayTechnique(5)
	if r.technique <= 0 || r.technique >= 5 {
		t.Fatal("did not plan an intercept")
	}
	escort := a.players[4].body
	escort.pos = c.pos
	if a.coverCaster(0, c) {
		t.Fatal("ignored the ally in melee")
	}
	escort.level.duel.playerHP = 0
	if !a.coverCaster(0, c) {
		t.Fatal("relied on a defeated escort")
	}
	a.avatar(2).pos.Z = 20
	if a.coverCaster(0, c) {
		t.Fatal("intercepted for a distant ally")
	}
	a.avatar(2).pos = ally.pos
	ally.level.duel.playerHP = 0
	if a.coverCaster(0, c) {
		t.Fatal("intercepted for a defeated caster")
	}
	r.coveringMage = false
	r.delayTechnique(5)
	if r.technique != 5 {
		t.Fatal("kept the intercept interval without a caster")
	}
}

func TestArenaSpellCover(t *testing.T) {
	a := testBattle(teamBattle)
	b := a.players[0].body
	b.actor.class = &classes[0]
	b.level.collisionMeshes = []collisionMesh{}
	c := a.avatar(1)
	c.pos.Z, c.facing, c.enemyHP = -12, 180, 130
	c.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
	for _, name := range []string{"blacksmith", "swordman", "battlebow", "ninja"} {
		c.class = name
		if a.canPrepareSpell(0, c, 12, true) {
			t.Fatal("exposed to interruption", name)
		}
		ally := a.players[2].body
		ally.pos.Z = -12
		if !a.canPrepareSpell(0, c, 12, true) {
			t.Fatal("ignored a nearby escort", name)
		}
		for _, dist := range []float32{9, 48} {
			c.pos.Z, ally.pos.Z = -dist, -dist
			if a.canPrepareSpell(0, c, dist, dist < 30) {
				t.Fatal("changed weapon too early or too late", name, dist)
			}
		}
		c.pos.Z, ally.pos.Z = -12, 0
	}
	b.actor.weaponSlot = 1
	c.facing = 0
	if !a.canPrepareSpell(0, c, 12, true) || a.canPrepareSpell(0, c, 12, false) {
		t.Fatal("did not require a visible unguarded side")
	}
}

// The rally point is a teammate on the right. The shot was drawn at a
// rival ahead. Exercise the real release edge and the next escort step.
func TestV292BattleEscortRelease(t *testing.T) {
	a := battleWithRigs(setupDuelRound(t))
	p := &a.players[4]
	b := p.body
	if b.actor.class.id != "battlebow" {
		t.Fatal("expected archer", b.actor.class.id)
	}
	b.actor.weaponSlot = 1
	for i := range a.players {
		other := a.players[i].body
		if i == 0 {
			other.pos.X += 1
		}
		if i == 1 {
			other.pos.Z -= 12
		}
		if i == 3 || i == 5 {
			other.pos.X += 60
		}
		a.syncPlayer(i)
	}
	a.refreshView(4)
	a.issueOrder("/juntos")
	view := b.level.waves.enemies
	d := &b.level.duel
	const dt = 1. / 60
	for _, alive := range []bool{true, false} {
		if !alive {
			view[0].enemyHP = 0
		}
		p.brain = battleBrain{focus: 1, wait: .4, lastPrimary: true}
		d.bowDrawn, d.bowHeld = true, .4
		if target := a.botGoal(4); target != &view[3] {
			t.Fatalf("expected escort before release, got %p vs %p", target, &view[3])
		}
		pad, _, _ := a.botInput(4, dt)
		if !pad.primary.released {
			t.Fatal("stuck draw")
		}
		if alive && p.brain.focus != 1 {
			t.Fatal("shot aimed at escort point", p.brain.focus)
		}
		if !alive && d.bowDrawn {
			t.Fatal("still aiming at a dead fighter")
		}
		fired, _ := b.readCombat(dt, pad, false)
		if fired != alive {
			t.Fatalf("release %t with surviving target %t", fired, alive)
		}
		a.botInput(4, dt)
		if p.brain.focus != 4 {
			t.Fatal("did not resume escort", p.brain.focus)
		}
	}
}

func TestArenaEscortCharge(t *testing.T) {
	a := testBattle(teamBattle)
	p := &a.players[0]
	g := p.body.level
	g.collisionMeshes = []collisionMesh{}
	p.body.pos = rl.Vector3{}
	rival, ally := &g.waves.enemies[0], &g.waves.enemies[1]
	ally.friendly, ally.enemyHP = true, 100
	rival.pos, rival.enemyHP = rl.Vector3{Z: -11}, 100
	p.brain.focus = 1
	p.body.actor.class = &classes[0]
	g.duel.chargeTime = .7
	if p.escortTarget(ally) != ally || g.duel.chargeTime != .7 {
		t.Fatal("interrupted a healing charge")
	}
	g.duel.chargeTime = 0
	g.cast.charging = fireBall
	if p.escortTarget(ally) != rival || g.cast.charging != fireBall {
		t.Fatal("lost a visible hostile during a cast")
	}
	g.staticCollision = motionLane(-5).staticCollision
	p.brain.hold = .5
	if p.escortTarget(ally) != ally || g.cast.charging != noSpell || p.brain.hold != 0 {
		t.Fatal("released a spell through a wall")
	}
	g.staticCollision = nil
	p.body.actor.class = &classes[3]
	g.duel.bowDrawn = true
	rival.immortal = true
	other, farther := &g.waves.enemies[2], &g.waves.enemies[3]
	other.enemyHP, other.pos = 100, rl.Vector3{Z: -15}
	farther.enemyHP, farther.pos = 100, rl.Vector3{Z: -20}
	if p.escortTarget(ally) != other || !g.duel.bowDrawn {
		t.Fatal("did not redirect the drawn arrow to the nearest visible rival")
	}
	g.duel.cancelDraw()
	p.body.actor.class = &classes[2]
	for _, focus := range []int{0, 2, 1, len(g.waves.enemies) + 1} {
		p.brain.focus, p.brain.hold = focus, .4
		g.duel.chargeTime = .3
		if p.escortTarget(ally) != ally || p.brain.hold != 0 || g.duel.chargeTime != 0 {
			t.Fatal("invalid focus retained a charge", focus)
		}
	}
}

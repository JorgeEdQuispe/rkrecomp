package main

import (
	"container/heap"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestArenaEarlyTakeoff(t *testing.T) {
	path := []routeLink{
		{to: &routeNode{pos: rl.NewVector3(0, -32, 0)}},
		{to: &routeNode{pos: rl.NewVector3(1.25, -32, 0)}},
		{to: &routeNode{pos: rl.NewVector3(2.5, -32, 0)}},
		{to: &routeNode{pos: rl.NewVector3(3.75, 0, 0)}, jump: true},
	}
	b := scene{level: &geometry{}, jumping: true, verticalSpeed: 10, pos: rl.NewVector3(0, -30, 0)}
	r := routeRunner{path: path}
	dir, speed, jump := r.steer(nil, &b, rl.Vector3{X: 10}, 1./60, 8)
	if jump || dir.X < .99 || speed == 0 || r.cursor != 3 {
		t.Fatal("aimed at the bottom while rising", r.cursor, dir, speed, jump)
	}
	r.cursor = 0
	b.verticalSpeed = -1
	r.steer(nil, &b, rl.Vector3{X: 10}, 1./60, 8)
	if r.cursor != 0 {
		t.Fatal("skipped a landing during descent")
	}
}

func loadRouteMap(t *testing.T, name string) *geometry {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("set RAKION_TEST_V292")
	}
	g, err := loadBattleGeometry(dir, slices.Index(arenas[:], name))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestArenaBotShaft(t *testing.T) {
	a := testBattle(teamBattle)
	b := a.players[0].body
	b.level.collisionMeshes = []collisionMesh{}
	b.level.name = "Gravity"
	b.pos.Y, b.jumping, b.verticalSpeed = -6, true, -3
	c := a.avatar(1)
	c.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
	c.enemyHP, c.pos.Y = 20, -8.3
	if v := b.avoidAirCollision(); v.Y != 0 || abs32(rl.Vector3Length(v)-1) > .001 {
		t.Fatal("did not move to the next column", v)
	}
	b.verticalSpeed = 3
	if b.avoidAirCollision() != (rl.Vector3{}) {
		t.Fatal("dodged a body below while rising")
	}
	b.verticalSpeed = -3
	b.level.name = "Cage"
	if b.avoidAirCollision() != (rl.Vector3{}) {
		t.Fatal("steered off a normal jump")
	}
}

func TestV292GravityRim(t *testing.T) {
	g := loadRouteMap(t, "Gravity")
	a := buildArenaPath(g)
	p := battlePlayer{body: &scene{level: g, pos: rl.NewVector3(-3, 0, 1.61)}}
	c := stageCreature{}
	c.pos = rl.NewVector3(-.87, -19, 1.61)
	if p.approachPoint(a, &c) != c.pos {
		t.Fatal("ignored a stationary target below")
	}
	p.brain.track.climbing = true
	if dest := p.approachPoint(a, &c); dest.Y < -.02 || floorDistance(dest, c.pos) > 4 {
		t.Fatal("did not meet a rising fighter at the rim", dest)
	}
	for i := range classes {
		b := scene{level: g, pos: rl.NewVector3(-2.12, .199, 1.61), onFloor: true, actor: &geometry{class: &classes[i]}}
		r := routeRunner{}
		goal := rl.NewVector3(24.13, 0, 10.36)
		const dt = float32(1. / 30)
		for range 180 {
			dir, speed, jump := r.steer(a, &b, goal, dt, b.classSpeed(runSpeed))
			b.travel(dir, dt, speed, jump)
			if b.pos.Y < -.65 {
				t.Fatal(classes[i].label, "walked into shaft", b.pos)
			}
			if b.pos.X > 3 {
				break
			}
		}
		if b.pos.X <= 3 {
			t.Fatal(classes[i].label, "did not cross rim", b.pos)
		}
	}
}

// A shove can drop a runner through the shaft while its opponent stays
// on the same balcony. The old walking markers then lie above a roof.
func TestV292GravityMissedBalcony(t *testing.T) {
	g := loadRouteMap(t, "Gravity")
	a := buildArenaPath(g)
	goal := rl.NewVector3(-13.307456, 0, -9.432905)
	start := rl.NewVector3(-14.62, -32, -9.64)
	path := a.route(nil, rl.NewVector3(-18.37, 0, -9.64), goal)
	if len(path) < 2 || path[len(path)-2].jump || floorDistance(path[len(path)-2].to.pos, start) > .02 {
		t.Fatal("missing the walkway directly above the lower gallery")
	}
	for i := range classes {
		for _, hz := range []int{20, 30, 60, 120} {
			b := scene{level: g, pos: start, onFloor: true, actor: &geometry{class: &classes[i]}}
			r := routeRunner{path: slices.Clone(path), cursor: len(path) - 2, goal: goal}
			dt := 1 / float32(hz)
			for range 8 * hz {
				dir, speed, jump := r.steer(a, &b, goal, dt, b.classSpeed(runSpeed))
				b.travel(dir, dt, speed, jump)
				if !b.jumping && rl.Vector3Distance(b.pos, goal) < 1.7 {
					break
				}
			}
			if b.jumping || rl.Vector3Distance(b.pos, goal) >= 1.7 {
				t.Errorf("%s at %d Hz stuck beneath balcony at %v", classes[i].label, hz, b.pos)
			}
		}
	}
}

// Both side galleries end one metre above the floor. Jumping on
// the way down can add a ten-second detour under the low ceiling.
func TestV292GravityGallery(t *testing.T) {
	g := loadRouteMap(t, "Gravity")
	a := buildArenaPath(g)
	for _, ledge := range []struct {
		upper, lower, z float32
		count           int
	}{
		{22.88, 20.38, -4.64, 8},
		{-22.12, -20.87, -3.39, 6},
	} {
		for i := range ledge.count {
			z := ledge.z + routeSpacing*float32(i)
			start, end := rl.NewVector3(ledge.upper, -31, z), rl.NewVector3(ledge.lower, -32, z)
			for _, hz := range []int{20, 30, 60, 120, 240} {
				for role := range classes {
					checkGravityGallery(t, a, start, end, role, hz, 3)
					checkGravityGallery(t, a, end, start, role, hz, 10)
				}
			}
		}
	}
}

func checkGravityGallery(t *testing.T, a *arenaPath, start, end rl.Vector3, role, hz, seconds int) {
	t.Helper()
	b := scene{level: a.level, pos: start, onFloor: true, actor: &geometry{class: &classes[role]}}
	var r routeRunner
	dt := 1 / float32(hz)
	for range seconds * hz {
		dir, speed, jump := r.steer(a, &b, end, dt, b.classSpeed(runSpeed))
		if jump && end.Y < start.Y {
			t.Fatal(classes[role].label, hz, "jumped to descend", start, end)
		}
		b.travel(dir, dt, speed, jump)
		if !b.jumping && rl.Vector3Distance(b.pos, end) < .33 {
			return
		}
	}
	t.Fatal(classes[role].label, hz, "missed gallery", start, end, b.pos)
}

// A teammate between the bot and a nearby opponent must not trigger a
// jump into the roof. The same applies on the approach to a distant foe.
func TestV292GravityPassAlly(t *testing.T) {
	g := loadRouteMap(t, "Gravity")
	for _, hz := range []int{20, 30, 60, 120, 240} {
		for _, dist := range []float32{2.35, 5} {
			a := testBattle(teamBattle)
			g.waves = a.field
			a.route = buildArenaPath(g)
			p := &a.players[0]
			p.brain.wait, p.brain.technique, p.brain.change = 10, 10, 10
			b := p.body
			b.level, b.mouseLook = g, true
			b.actor.integratedWeapon = true
			b.pos = rl.NewVector3(-13.37, -32, -9.64)
			g.duel = encounter{}
			g.duel.startVitals(b.actor.class)
			foe, ally := &a.field.enemies[0], &a.field.enemies[1]
			foe.pos = rl.Vector3Add(b.pos, rl.Vector3{X: dist})
			ally.pos = rl.Vector3Add(b.pos, rl.Vector3{X: .85})
			ally.friendly = true
			for _, c := range []*stageCreature{ally, foe} {
				c.enemyHP = 150
				c.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
			}
			dt := 1 / float32(hz)
			for range 3 * hz {
				pad, speed, jump := a.botInput(0, dt)
				b.movePlayer(pad.walk, dt, speed, jump)
				if jump || b.jumping || b.heroBody().overlaps(ally.movementBody()) {
					t.Fatalf("jump or overlap while passing ally at %d Hz, range %.2f, pos %v", hz, dist, b.pos)
				}
				if floorDistance(b.pos, foe.pos) < 1.1 {
					break
				}
			}
			if floorDistance(b.pos, foe.pos) >= 1.1 {
				t.Errorf("%d Hz, blocked behind ally at %v, foe at %v", hz, b.pos, foe.pos)
			}
		}
	}
}

func TestV292GolemPassage(t *testing.T) {
	g := loadRouteMap(t, "EightArenas")
	a := testBattle(golemBattle)
	g.waves = a.field
	a.players[0].body.level = g
	for i, site := range [...]rl.Vector3{worldPoint(g.sites.Gold.Position), worldPoint(g.sites.BlueMaster.Position), worldPoint(g.sites.RedMaster.Position)} {
		c := &a.field.enemies[a.gold+i]
		c.stationary, c.pos = true, site
		c.stageFoe.radius, c.stageFoe.height = 1.1, 4.5
	}
	a.route = buildArenaPath(g)
	r := &a.players[1].brain.runner
	start := rl.NewVector3(-.69, -15.5, 2.16)
	end := a.field.enemies[a.masters[1]].pos
	r.path = a.route.route(nil, start, end)
	if len(a.route.sentries) != 3 || len(r.path) == 0 {
		t.Fatal("missing initial obstacles or route")
	}
	a.hitCreature(0, a.gold, 220)
	if len(a.route.sentries) != 2 || len(r.path) != 0 {
		t.Fatal("stale waypoints after taking the sword")
	}
	path := a.route.route(nil, start, end)
	if len(path) < 2 || rl.Vector3Distance(path[len(path)-1].to.pos, end) > 2 {
		t.Fatal("could not cross the central chamber")
	}
	a.restoreGold()
	if len(a.route.sentries) != 3 {
		t.Fatal("returned golem is missing from the route")
	}
}

func TestV292MammothDrop(t *testing.T) {
	g := loadRouteMap(t, "Mammoth")
	a := buildArenaPath(g)
	// The descent from the west rim looks open at chest height but
	// the shallow lip stops the feet of a walking fighter.
	start := rl.NewVector3(-18.37, 1.131, 9.11)
	goal := rl.NewVector3(-4.65, -6.05, -3.37)
	for i := range classes {
		for _, hz := range []int{20, 30, 60, 120} {
			b := scene{level: g, pos: start, onFloor: true, actor: &geometry{class: &classes[i]}}
			r := routeRunner{}
			dt := 1 / float32(hz)
			for range 6 * hz {
				dir, speed, jump := r.steer(a, &b, goal, dt, b.classSpeed(runSpeed))
				b.travel(dir, dt, speed, jump)
				if rl.Vector3Distance(b.pos, goal) < 1.7 {
					break
				}
			}
			if rl.Vector3Distance(b.pos, goal) >= 1.7 {
				t.Errorf("%s at %d Hz stuck above the Mammoth basin at %v", classes[i].label, hz, b.pos)
			}
		}
	}
}

func TestV292CovoltBridge(t *testing.T) {
	g := loadRouteMap(t, "Covolt")
	a := buildArenaPath(g)
	start := rl.NewVector3(-2.12, -10.826667, -25.89)
	var deck, ramp bool
	for _, n := range a.column(routeCell(start)) {
		switch y := n.pos.Y; {
		case abs32(y+8) < .02:
			t.Error("path runs through the underside of the bridge", n.pos)
		case abs32(y) < .02:
			deck = true
		case y < -9.79 && y > -12:
			ramp = true
		}
	}
	if !deck || !ramp {
		t.Error("missing deck or lower passage", deck, ramp)
	}
	for i := range classes {
		for _, hz := range []int{20, 30, 60, 120} {
			b := scene{level: g, pos: start, onFloor: true, actor: &geometry{class: &classes[i]}}
			for k := range hz {
				b.travel(rl.Vector3{X: 1}, 1/float32(hz), b.classSpeed(runSpeed), k == hz/2)
				if b.pos.Y > -9.79 {
					t.Fatal(classes[i].label, hz, "entered the bridge", b.pos)
				}
			}
			if b.pos.X <= start.X+.25 {
				t.Fatal(classes[i].label, hz, "could not climb the clear part of the ramp", b.pos)
			}
			// The same character must be able to back out again.
			for range hz / 4 {
				b.travel(rl.Vector3{X: -1}, 1/float32(hz), b.classSpeed(runSpeed), false)
			}
			if b.pos.X >= start.X {
				t.Fatal(classes[i].label, hz, "stuck under the bridge", b.pos)
			}
		}
	}
}

func TestV292CovoltEscape(t *testing.T) {
	g := loadRouteMap(t, "Covolt")
	a := buildArenaPath(g)
	for i := range classes {
		for _, side := range []float32{-1, 1} {
			b := scene{level: g, pos: rl.NewVector3(-24.5, -21.42, 4.71*side), onFloor: true, actor: &geometry{class: &classes[i]}}
			r := routeRunner{}
			const dt = float32(1. / 60)
			escaped := false
			for range 12 * 60 {
				dir, speed, jump := r.steer(a, &b, worldPoint(g.sites.Red[0].Position), dt, b.classSpeed(runSpeed))
				b.travel(dir, dt, speed, jump)
				if b.enterArenaPortal() {
					escaped = true
					break
				}
			}
			if !escaped || b.pos.Y < 0 {
				t.Fatal(classes[i].label, "stranded below Covolt", b.pos)
			}
		}
	}
}

// Reaching an A* destination is not proof a normal character can walk
// there. Exercise the actual jumps, fall, wall slide and entry volumes.
func TestV292BattleRoutes(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("set RAKION_TEST_V292")
	}
	for i, name := range arenas {
		t.Run(name, func(t *testing.T) {
			g, err := loadBattleGeometry(dir, i)
			if err != nil {
				t.Fatal(err)
			}
			a := buildArenaPath(g)
			walk := func(label string, from, to rl.Vector3) {
				for c := range classes {
					b := scene{level: g, pos: from, onFloor: true, cameraFollowing: true, actor: &geometry{class: &classes[c]}}
					b.pos = g.hit(rl.Vector3Add(from, up), down).Point
					r := routeRunner{}
					const dt = float32(1. / 30)
					for range 30 * 72 {
						if !b.jumping && rl.Vector3Distance(b.pos, to) < 1.4 {
							break
						}
						dir, speed, jump := r.steer(a, &b, to, dt, b.classSpeed(runSpeed))
						b.travel(dir, dt, speed, jump)
						if b.enterArenaPortal() {
							r = routeRunner{}
						}
					}
					if b.jumping || rl.Vector3Distance(b.pos, to) >= 1.4 {
						t.Errorf("%s %s reached %v instead of %v", classes[c].label, label, b.pos, to)
					}
				}
			}
			blue, red := worldPoint(g.sites.Blue[0].Position), worldPoint(g.sites.Red[0].Position)
			walk("cross", blue, red)
			if g.sites.Gold != nil {
				gold := worldPoint(g.sites.Gold.Position)
				walk("blue", blue, gold)
				walk("red", red, gold)
				walk("master-red", gold, worldPoint(g.sites.RedMaster.Position))
				walk("master-blue", gold, worldPoint(g.sites.BlueMaster.Position))
			}
		})
	}
}

// Compare waypoints, including ties and stale higher-cost entries, with
// the reference priority queue used to tune the arena routes.
type referenceRoutes []openRoute

func (q referenceRoutes) Len() int           { return len(q) }
func (q referenceRoutes) Less(i, j int) bool { return q[i].value < q[j].value }
func (q referenceRoutes) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *referenceRoutes) Push(v any)        { *q = append(*q, v.(openRoute)) }
func (q *referenceRoutes) Pop() any {
	n := len(*q) - 1
	v := (*q)[n]
	*q = (*q)[:n]
	return v
}

func TestRouteQueue(t *testing.T) {
	rng := rand.New(rand.NewPCG(123, 456))
	var nodes [64]routeNode
	var got routeHeap
	var want referenceRoutes
	pop := func() {
		t.Helper()
		if got.pop() != heap.Pop(&want).(openRoute).node || len(got) != len(want) {
			t.Fatal("changed waypoint", len(want))
		}
	}
	for range 20000 {
		if len(want) == 0 || rng.IntN(5) < 3 {
			v := openRoute{&nodes[rng.IntN(len(nodes))], float32(rng.IntN(32))}
			heap.Push(&want, v)
			got.push(v)
		} else {
			pop()
		}
	}
	for len(want) > 0 {
		pop()
	}
	if count := testing.AllocsPerRun(100, func() {
		for i := range nodes {
			got.push(openRoute{&nodes[i], float32(len(nodes) - i)})
		}
		for len(got) > 0 {
			got.pop()
		}
	}); count != 0 {
		t.Fatal("allocations after warm-up", count)
	}
}

// These approaches include a wall above jump height, a narrow gap and a
// stretch wider than one jump. Exercise the same controls as a live bot.
func TestV292LavaEscape(t *testing.T) {
	for _, tc := range []struct {
		name   string
		starts []rl.Vector3
	}{
		{"Lava", []rl.Vector3{{X: -7.84, Y: -.5, Z: -27.21}, {X: 20.23, Y: -.5, Z: 5.4}}},
		{"Lava2", []rl.Vector3{{X: 25.08, Z: 9.51}, {X: 13.63, Z: 5.19}, {X: -5.54, Z: -27.07}, {X: 30.82, Z: 15.93}}},
	} {
		g := loadRouteMap(t, tc.name)
		a := testBattle(teamBattle)
		g.waves = a.field
		a.route = buildArenaPath(g)
		p := &a.players[0]
		for _, start := range tc.starts {
			if !g.inLava(start) {
				t.Fatal("missing pool", tc.name, start)
			}
			for i := range classes {
				for _, hz := range []int{20, 30, 60, 120} {
					p.brain = battleBrain{hold: 1, block: 1, focus: 1}
					b := &scene{level: g, pos: start, yaw: .74, actor: &geometry{class: &classes[i]}, onFloor: true}
					p.body = b
					g.duel = encounter{}
					g.duel.startVitals(&classes[i])
					g.duel.bowDrawn = true
					dt := 1 / float32(hz)
					for step := range hz * 5 {
						pad, speed, jump := a.botInput(0, dt)
						if step == 0 && (!jump || g.duel.bowDrawn || pad.guardHeld) {
							t.Fatal("did not leave guard or aim to jump", tc.name, start)
						}
						b.movePlayer(pad.walk, dt, speed, jump)
						if !b.jumping && !g.inLava(b.pos) {
							break
						}
					}
					if b.jumping || g.inLava(b.pos) {
						t.Fatal(tc.name, classes[i].label, hz, "failed to reach a bank from", start, b.pos)
					}
				}
			}
		}
	}
}

// The archer sees an opponent over the lip as she rises. Stopping to
// aim here drops her back onto the departure ledge on every attempt.
func TestV292LavaLedge(t *testing.T) {
	g := loadRouteMap(t, "Lava2")
	for _, hz := range []int{20, 30, 60, 120} {
		a := testBattle(soloBattle)
		g.waves = a.field
		a.route = buildArenaPath(g)
		p := &a.players[0]
		b := p.body
		b.level = g
		b.actor = &geometry{class: &classes[3], weaponSlot: 1, integratedWeapon: true}
		b.mouseLook, b.jumping, b.verticalSpeed = true, true, 7.47
		b.pos = rl.NewVector3(27.67, 2.01, -33.17)
		g.duel = encounter{}
		g.duel.startVitals(b.actor.class)
		target := &a.field.enemies[0].encounter
		target.pos, target.enemyHP = rl.NewVector3(12.5, 3.5, -27.14), 150
		if !target.canSeeWithin(g, b.pos, 26) {
			t.Fatal("no ranged opportunity on takeoff")
		}
		landing := rl.NewVector3(26.63, 2.5, -32.14)
		p.brain.runner = routeRunner{goal: target.pos, path: []routeLink{{to: &routeNode{pos: landing}, jump: true}}}
		dt := 1 / float32(hz)
		for i := 0; i < hz && b.jumping; i++ {
			pad, speed, jump := a.botInput(0, dt)
			b.movePlayer(pad.walk, dt, speed, jump)
		}
		if b.jumping || rl.Vector3Distance(b.pos, landing) > .2 {
			t.Fatal(hz, "lost the landing after sighting an opponent", b.pos)
		}
	}
}

// A summon following a respawned swordsman can get above the ice wall.
// Trying to walk straight to its feet used to pin the archer here.
func TestV292BotBlockedCell(t *testing.T) {
	g := loadRouteMap(t, "Icefield")
	r := setupDuelRound(t)
	for _, hz := range []int{30, 60, 120} {
		a := testBattle(teamBattle)
		p := &a.players[0]
		b := p.body
		b.actor, b.mouseLook = r.roster[0][3], true
		b.actor.equip(1)
		field := *g
		field.waves = a.field
		b.level = &field
		field.duel.startVitals(b.actor.class)
		a.route = buildArenaPath(b.level)
		b.pos = rl.NewVector3(25.42, 0, 16.41)
		a.field.enemies = append(a.field.enemies, stageCreature{cellSlot: 1, cellOwner: 1})
		owner, cell := &a.field.enemies[0], &a.field.enemies[len(a.field.enemies)-1]
		owner.enemyHP, owner.pos = 150, rl.NewVector3(65, 5, -39)
		owner.stageFoe = &opponent{character: true, radius: .32, height: 1.8}
		cell.enemyHP, cell.pos = 80, rl.NewVector3(51.9, 10.3, 11.9)
		cell.stageFoe = &opponent{radius: .32, height: .8}
		if a.botGoal(0) != cell || cell.canSeeWithin(b.level, b.pos, 30) || a.route.nearest(cell.pos) != nil {
			t.Fatal("expected hidden summon on impassable slope")
		}
		dt := 1 / float32(hz)
		for step := 0; step < hz*2 && a.botGoal(0) == cell; step++ {
			a.field.elapsed += dt
			a.botInput(0, dt)
		}
		if a.botGoal(0) != owner {
			t.Fatalf("%d Hz: kept chasing a hidden summon with no path", hz)
		}
		old := cell.pos
		cell.pos = rl.Vector3Add(b.pos, rl.Vector3{X: -1, Z: 1})
		if !cell.canSeeWithin(b.level, b.pos, 3) || a.botGoal(0) != cell {
			t.Fatal("ignored an immediate threat")
		}
		cell.pos = old
		a.field.elapsed += 8
		if a.botGoal(0) != cell {
			t.Fatal("did not reconsider the summon")
		}
	}
}

// A Nak standing on a waypoint on the approach to Draco's portal can
// make a fighter circle the same patch of floor with every sidestep.
func TestV292BotPassSummon(t *testing.T) {
	g := loadRouteMap(t, "Draco")
	nak := stageCreature{friendly: true, cellSlot: 1}
	nak.enemyHP, nak.pos = 80, rl.NewVector3(-163.37, .01, -106.91)
	nak.stageFoe = &opponent{height: .6, radius: .35}
	g.waves = &waveRun{enemies: []stageCreature{nak}}
	a := buildArenaPath(g)
	goal := rl.NewVector3(-163.37, .01, -99.64)
	for hero := range classes {
		for _, hz := range []int{24, 30, 40, 45, 50, 60, 75, 90, 100, 120, 144, 165, 240} {
			dt := 1 / float32(hz)
			b := scene{level: g, pos: rl.NewVector3(-163.37, .01, -113.39), onFloor: true, actor: &geometry{class: &classes[hero]}}
			var r routeRunner
			for range 6 * hz {
				dir, speed, jump := r.steer(a, &b, goal, dt, b.classSpeed(runSpeed))
				b.travel(dir, dt, speed, jump)
				if b.heroBody().overlaps(nak.movementBody()) {
					t.Fatal(classes[hero].label, hz, "walked through companion", b.pos)
				}
				if floorDistance(b.pos, goal) < .4 {
					break
				}
			}
			if floorDistance(b.pos, goal) >= .4 {
				t.Error(classes[hero].label, hz, "failed to get past companion", b.pos)
			}
		}
	}
}

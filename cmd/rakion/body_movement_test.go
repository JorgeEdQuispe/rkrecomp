package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestMovementBodySweep(t *testing.T) {
	nak := movementBody{rl.Vector3{}, 1, 1.2}
	for _, tc := range []struct {
		name        string
		foot, delta rl.Vector3
		want        float32
	}{
		{"fast crossing", rl.Vector3{X: -3}, rl.Vector3{X: 6}, .28},
		{"tangent", rl.Vector3{X: -1.32}, rl.Vector3{Z: 1}, 1},
		{"other floor", rl.Vector3{X: -3, Y: 2}, rl.Vector3{X: 6}, 1},
		{"fall onto body", rl.Vector3{Y: 2.2}, rl.Vector3{Y: -2}, .5},
		{"leave scripted overlap", rl.Vector3{X: .3}, rl.Vector3{X: 1}, 1},
	} {
		body := movementBody{tc.foot, .32, 1.8}
		got, _ := body.sweep(nak, tc.delta)
		if abs32(got-tc.want) > .0001 {
			t.Errorf("%s: travel %f, want %f", tc.name, got, tc.want)
		}
	}
}

// A Panzer parked at the junction of two walls leaves no outward or
// tangential slide. Even steering into the corner must not suspend a
// fighter on its head, nor allow a shortcut through either wall.
func TestV292GravityCornerLanding(t *testing.T) {
	g := loadRouteMap(t, "Gravity")
	a := testBattle(teamBattle)
	g.waves = a.field
	c := &a.field.enemies[0]
	c.pos, c.enemyHP = rl.NewVector3(-28.5032, 5.9604645e-08, 9.979903), 100
	c.stageFoe = &opponent{name: "Panzer", height: 1.6843991, radius: .28}
	top := c.pos.Y + c.stageFoe.height
	for _, hz := range []int{20, 30, 60, 120, 240} {
		for _, dir := range []rl.Vector3{{}, {X: -.904, Z: .427}, {X: .7, Z: .714}} {
			b := scene{level: g, pos: rl.NewVector3(-28.208897, top+.01, 10.283906), jumping: true, verticalSpeed: -1}
			for range 2 * hz {
				before := rl.Vector3Add(b.pos, up)
				b.travel(dir, 1/float32(hz), 8.91, false)
				inside := b.pos.Y < top-.001 && floorDistance(b.pos, c.pos) < b.heroBody().radius+c.stageFoe.radius-.001
				if inside || routeBlocked(g, before, rl.Vector3Add(b.pos, up)) {
					t.Fatalf("%d Hz, direction %v: passed through wall or Panzer at %v", hz, dir, b.pos)
				}
				if !b.jumping {
					break
				}
			}
			if b.jumping || abs32(b.pos.Y) > .01 || b.cornerSlide != (rl.Vector3{}) {
				t.Errorf("%d Hz, direction %v: still on the Panzer at %v", hz, dir, b.pos)
			}
		}
	}
}

// Two knockdowns during the same fight by the slanted wall in Cage.
// The bow can slide out diagonally. The mage must cross the other body.
func TestV292CageBodyLanding(t *testing.T) {
	g := loadRouteMap(t, "Cage")
	g.waves = testBattle(teamBattle).field
	base, smith := &g.waves.enemies[0], &g.waves.enemies[1]
	smith.enemyHP, base.enemyHP = 60, 40
	smith.stageFoe = &opponent{name: "Blacksmith", height: 1.79965, radius: .32}
	for _, test := range []struct {
		name                  string
		foot, support, nearby rl.Vector3
		height                float32
	}{
		{"bow", rl.NewVector3(29.114906, -2.9920151, 7.390798),
			rl.NewVector3(29.618855, -4, 7.045311), rl.NewVector3(29.10333, -2.6984553, 6.6129985), 1.0079849},
		{"mage", rl.NewVector3(29.66256, -2.2155242, 7.058792),
			rl.NewVector3(29.22066, -4, 7.2436285), rl.NewVector3(29.13, -2.7092469, 6.61), 1.7844758},
	} {
		base.pos, smith.pos = test.support, test.nearby
		base.stageFoe = &opponent{height: test.height, radius: .32}
		for _, hz := range []int{20, 30, 45, 60, 85, 120, 165, 240} {
			for _, input := range []rl.Vector3{{}, {X: 1}, {Z: -1}, {X: .8660254, Z: -.5}} {
				b := scene{level: g, pos: test.foot, jumping: true}
				for tick := 0; b.jumping && tick < 2*hz; tick++ {
					before := b.pos
					b.travel(input, 1/float32(hz), travelSpeed, false)
					for _, c := range []*stageCreature{base, smith} {
						if b.pos.Y < c.pos.Y+c.stageFoe.height-.001 && floorDistance(b.pos, c.pos) < .639 {
							t.Fatalf("%s at %d Hz: overlapping body at %v", test.name, hz, b.pos)
						}
					}
					if routeBlocked(g, rl.Vector3Add(before, up), rl.Vector3Add(b.pos, up)) {
						t.Fatalf("%s at %d Hz: crossed wall at %v", test.name, hz, b.pos)
					}
				}
				floor := g.hitWithin(rl.Vector3Add(b.pos, rl.Vector3{Y: .05}), down, .052)
				if b.jumping || b.timeOnBody != 0 || !floor.Hit {
					t.Errorf("%s at %d Hz, input %v: did not reach terrain at %v", test.name, hz, input, b.pos)
				}
			}
		}
		// A campaign wave can use the same geometry and creatures.
		// It must not start the extra battle slide (stage 27 replay).
		battle := g.waves.battle
		g.waves.battle = nil
		b := scene{level: g, pos: test.foot, jumping: true}
		b.travel(rl.Vector3{}, 1./60, travelSpeed, false)
		g.waves.battle = battle
		if b.timeOnBody != 0 {
			t.Errorf("%s: arena slide armed in a campaign wave", test.name)
		}
	}
}

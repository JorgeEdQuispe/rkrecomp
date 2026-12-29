package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestSpringRouteChangesWithDoor(t *testing.T) {
	base := rl.NewVector3(-48, -26, -96)
	point := func(x, z float32) rl.Vector3 {
		return rl.Vector3Add(base, rl.Vector3{X: x, Z: z})
	}
	// The nearest guard is behind a wall. A gate farther up the
	// corridor is the only connection to the other side.
	start, far, near := point(0, 0), point(0, 18), point(6, 0)
	opening := float32(100)
	clear := func(a, b rl.Vector3) bool {
		plane := base.X + 3
		if (a.X < plane) == (b.X < plane) {
			return true
		}
		z := a.Z + (b.Z-a.Z)*(plane-a.X)/(b.X-a.X)
		return z >= base.Z+opening
	}
	run := func(includeFar bool) springGuide {
		var q springSearch
		q.build(start, base, clear)
		q.consider(near, 1, clear)
		if includeFar {
			q.consider(far, 2, clear)
		}
		g := springGuide{target: -1}
		q.trace(&g)
		at := start
		for _, p := range g.path {
			if p.Y != base.Y || !clear(at, p) {
				t.Fatalf("unreachable route from %v to %v", at, p)
			}
			at = p
		}
		return g
	}
	if g := run(true); g.target != 2 || len(g.path) != 1 || g.path[0] != far {
		t.Fatalf("closed gate: %+v", g)
	}
	if g := run(false); len(g.path) != 0 {
		t.Fatal("no path through a sealed wall")
	}
	opening = 10
	if g := run(false); g.target != 1 || len(g.path) < 3 || g.path[len(g.path)-1] != near {
		t.Fatalf("detour: %+v", g)
	}
	opening = 0
	if g := run(true); g.target != 1 || len(g.path) != 1 || g.path[0] != near {
		t.Fatalf("open gate: %+v", g)
	}
}

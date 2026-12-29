package main

import (
	"container/heap"
	"math/rand/v2"
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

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

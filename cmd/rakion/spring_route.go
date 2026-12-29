package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Each floor in the two Holy Spring mazes has nine by sixteen squares.
// The layout changes during play. Recheck the actual walls and moving blocks,
// including the player's current corridor, before marking a route.
const (
	springColumns = 9
	springSquares = springColumns * 16
)

type springGuide struct {
	room    string
	refresh float32
	from    rl.Vector3
	path    []rl.Vector3
	target  int
}

func (s *scene) springRoute() *springGuide {
	m := s.level.waves
	if m == nil || m.finished || !m.holySpring() {
		return nil
	}
	var room string
	var base rl.Vector3
	switch {
	case abs32(s.pos.Y) < 3 && s.level.inRoom("room2", s.pos):
		room, base = "room2", rl.NewVector3(-48, 0, 4)
	case abs32(s.pos.Y+26) < 3 && s.level.inRoom("room3", s.pos):
		room, base = "room3", rl.NewVector3(-48, -26, -96)
	default:
		return nil
	}
	if m.guide == nil {
		m.guide = &springGuide{target: -1}
	}
	r := m.guide
	if r.room == room && m.elapsed < r.refresh && floorDistance(s.pos, r.from) < 3 && (r.target < 0 || r.target < len(m.enemies) && m.enemies[r.target].enemyHP > 0) {
		return r
	}
	r.room, r.from, r.refresh = room, s.pos, m.elapsed+.25
	r.path = r.path[:0]
	r.target = -1
	exit, open := s.springExit()
	if open == "" && m.data.Mode != "butchery" && m.data.ID != 36 && m.data.ID != 41 {
		return nil
	}
	start := s.pos
	start.Y = base.Y
	// Use a horizontal slice of this floor. Monsters can move, so they
	// never disconnect two corridors. Closed doors do.
	clear := func(a, b rl.Vector3) bool {
		dir := rl.Vector3Subtract(b, a)
		d := rl.Vector3Length(dir)
		return d < .01 || !s.level.hitWithin(rl.Vector3Add(a, up), rl.Vector3Scale(dir, 1/d), d).Hit
	}
	var search springSearch
	search.build(start, base, clear)
	if open != "" {
		exit.Y = base.Y
		search.consider(exit, -1, clear)
	} else if m.data.Mode == "butchery" {
		// Every living enemy of the current wave in Holy Spring V
		// counts, including the last stragglers behind moving walls.
		for i := range m.enemies {
			c := &m.enemies[i]
			if c.room == room && c.enemyHP > 0 && !c.friendly {
				pos := c.pos
				pos.Y = base.Y
				search.consider(pos, i, clear)
			}
		}
	} else {
		// An unopened branch can have live guardians behind its wall.
		// Only a reachable enemy named by an active switch is a goal.
		for _, p := range m.pending {
			e := m.data.Events[p.key]
			if p.triggered || e.Action != "death" {
				continue
			}
			for i := range m.enemies {
				c := &m.enemies[i]
				if c.room != room || c.enemyHP <= 0 || c.friendly || !slices.Contains(e.Subjects, c.name) {
					continue
				}
				pos := c.pos
				pos.Y = base.Y
				search.consider(pos, i, clear)
			}
		}
	}
	search.trace(r)
	return r
}

type springSearch struct {
	start       rl.Vector3
	pos         [springSquares]rl.Vector3
	parent      [springSquares]int
	cost        [springSquares]float32
	goal        rl.Vector3
	target, via int
	best        float32
}

func (q *springSearch) build(start, base rl.Vector3, clear func(rl.Vector3, rl.Vector3) bool) {
	q.start, q.best = start, math.MaxFloat32
	var queue [springSquares]int
	n := 0
	for i := range q.pos {
		p := rl.NewVector3(base.X+6*float32(i%springColumns), base.Y, base.Z+6*float32(i/springColumns))
		q.pos[i] = p
		q.parent[i] = -2
		if d := floorDistance(start, p); d < 6.3 && clear(start, p) {
			q.parent[i], q.cost[i] = -1, d
			queue[n] = i
			n++
		}
	}
	for head := 0; head < n; head++ {
		i := queue[head]
		for _, j := range [...]int{i - 1, i + 1, i - springColumns, i + springColumns} {
			if j < 0 || j >= len(q.pos) || q.parent[j] != -2 || abs32(q.pos[i].X-q.pos[j].X) > 6 || !clear(q.pos[i], q.pos[j]) {
				continue
			}
			q.parent[j], q.cost[j] = i, q.cost[i]+6
			queue[n] = j
			n++
		}
	}
}

func (q *springSearch) consider(pos rl.Vector3, target int, clear func(rl.Vector3, rl.Vector3) bool) {
	d := floorDistance(q.start, pos)
	if d >= q.best {
		return
	}
	if clear(q.start, pos) {
		q.goal, q.target, q.via, q.best = pos, target, -1, d
		return
	}
	for i, p := range q.pos {
		if q.parent[i] == -2 || q.cost[i] >= q.best {
			continue
		}
		d := floorDistance(p, pos)
		cost := q.cost[i] + d
		if d < 6.3 && cost < q.best && clear(p, pos) {
			q.goal, q.target, q.via, q.best = pos, target, i, cost
		}
	}
}

func (q *springSearch) trace(r *springGuide) {
	if q.best == math.MaxFloat32 {
		return
	}
	r.target = q.target
	r.path = append(r.path, q.goal)
	for i := q.via; i >= 0; i = q.parent[i] {
		if floorDistance(q.start, q.pos[i]) > .4 && floorDistance(q.goal, q.pos[i]) > .4 {
			r.path = append(r.path, q.pos[i])
		}
	}
	slices.Reverse(r.path)
}

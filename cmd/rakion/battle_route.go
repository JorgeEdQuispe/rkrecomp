package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Build the search graph from the playable mesh. A column can have floors
// on both sides of a bridge. Each keeps its own exits and path cost.
const routeSpacing = 1.25

type routeColumn struct{ x, z int }
type arenaPath struct {
	level    *geometry
	floors   map[routeColumn][]*routeNode
	portals  []routeLink
	sentries []movementBody
	open     routeHeap
	search   int
}

type routeNode struct {
	assessed, blocked     bool
	margin                float32
	pos                   rl.Vector3
	links                 []routeLink
	ready                 bool
	search, closed, avoid int
	cost                  float32
	via                   routeLink
	parent                *routeNode
}

type routeLink struct {
	to     *routeNode
	cost   float32
	jump   bool
	portal int // one-based index into the world's warp triggers
}

type openRoute struct {
	node  *routeNode
	value float32
}
type routeHeap []openRoute

// A long run across Icefield can queue thousands of waypoints per bot.
// Keep entries by value in reusable storage. Match the original binary
// heap's ties (left child first, equal priorities never displace a parent)
// so nearby ledges and equally short jumps keep the same approach.
func (q *routeHeap) push(v openRoute) {
	i := len(*q)
	h := append(*q, v)
	for i > 0 {
		parent := (i - 1) / 2
		if !(v.value < h[parent].value) {
			break
		}
		h[i] = h[parent]
		i = parent
	}
	h[i] = v
	*q = h
}

func (q *routeHeap) pop() *routeNode {
	h := *q
	n := len(h) - 1
	first, last := h[0].node, h[n]
	i := 0
	for i < n/2 {
		child := 2*i + 1
		if child+1 < n && h[child+1].value < h[child].value {
			child++
		}
		if !(h[child].value < last.value) {
			break
		}
		h[i] = h[child]
		i = child
	}
	h[i] = last
	*q = h[:n]
	return first
}

func buildArenaPath(g *geometry) *arenaPath {
	if g.collisionMeshes == nil {
		g.indexCollisions()
	}
	if g.probeCells == nil {
		g.probeCells = newCollisionCells(g.staticCollision)
	}
	a := &arenaPath{level: g, floors: make(map[routeColumn][]*routeNode)}
	// A waypoint inside a statue cannot be reached. The gold spawn only
	// blocks the corridor while the neutral golem is actually present.
	if m := g.waves; m != nil && m.battle != nil && m.battle.mode == golemBattle {
		for i := range m.enemies {
			if c := &m.enemies[i]; c.stationary && c.enemyHP > 0 {
				a.sentries = append(a.sentries, c.movementBody())
			}
		}
	}
	for i, w := range g.teleports {
		if dest := a.nearest(worldPoint(w.Destination)); dest != nil {
			a.portals = append(a.portals, routeLink{to: dest, cost: 2, portal: i + 1})
		}
	}
	return a
}

// In narrow arenas the gold golem can split the graph in two. Rebuild
// lazily sampled columns on a change of state and discard stale detours.
func (a *arenaBattle) refreshGolemRoutes() {
	if a.route == nil {
		return // the initial formation is still being loaded
	}
	a.route = buildArenaPath(a.route.level)
	a.guide = arenaGuide{}
	for _, guest := range a.guests {
		guest.guide = arenaGuide{}
	}
	for i := range a.players {
		a.players[i].brain.runner = routeRunner{}
	}
}

// Offset the grid from the even metre seams used by most brushes.
func routeCell(pos rl.Vector3) routeColumn {
	return routeColumn{int(math.Round(float64((pos.X - .38) / routeSpacing))), int(math.Round(float64((pos.Z - .36) / routeSpacing)))}
}

func (c routeColumn) point(y float32) rl.Vector3 {
	return rl.NewVector3(float32(c.x)*routeSpacing+.38, y, float32(c.z)*routeSpacing+.36)
}

func (a *arenaPath) column(c routeColumn) []*routeNode {
	if nodes, ok := a.floors[c]; ok {
		return nodes
	}
	g := a.level
	at := c.point(g.bounds.Max.Y + 2)
	var nodes []*routeNode
	ceiling := at.Y
	for range 32 {
		h := g.hitWithin(at, down, at.Y-g.bounds.Min.Y+1)
		if !h.Hit {
			break
		}
		y := h.Point.Y
		if ceiling-y > 1.78 && abs32(h.Normal.Y) >= .55 && !g.bridgeUnderside(h) {
			nodes = append(nodes, &routeNode{pos: h.Point})
		}
		ceiling = y
		at.Y = y - .04
	}
	a.floors[c] = nodes
	return nodes
}

// A clear ray at the centre is not enough for a player-sized body. Penalize
// the edge of a drop as well, without removing narrow paths like Snake's
// landing platforms.
func (a *arenaPath) clear(n *routeNode) bool {
	if n.assessed {
		return !n.blocked
	}
	n.assessed = true
	p, g := n.pos, a.level
	for _, body := range a.sentries {
		if p.Y+1.8 <= body.foot.Y || p.Y >= body.foot.Y+body.height {
			continue
		}
		clearance := floorDistance(p, body.foot) - body.radius
		if clearance < .36 {
			n.blocked = true
			return false
		}
		n.margin = max(n.margin, (.78-clearance)*4)
	}
	if g.inLava(p) || g.cliffSurfaces != nil && g.cliffGround(p, .1).Hit {
		n.blocked = true
		return false
	}
	for _, dir := range [...]rl.Vector3{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
		for _, y := range []float32{.55, 1.55} {
			h := g.hitWithin(rl.Vector3Add(p, rl.Vector3{Y: y}), dir, .87)
			if h.Hit && abs32(h.Normal.Y) < .55 {
				if h.Distance < .40 {
					n.blocked = true
					return false
				}
				n.margin = max(n.margin, (.87-h.Distance)*6)
			}
		}
		foot := rl.Vector3Add(rl.Vector3Add(p, rl.Vector3{Y: .59}), rl.Vector3Scale(dir, .43))
		if g.cliffSurfaces != nil {
			pad := rl.Vector3Scale(dir, .38)
			if h := g.cliffGround(rl.Vector3Add(p, pad), .45); h.Hit && h.Point.Y > p.Y-.5 {
				n.margin = max(n.margin, float32(5))
			}
		}
		if !g.hitWithin(foot, down, 1.42).Hit {
			n.margin = max(n.margin, float32(2.5))
		}
	}
	return true
}

func (a *arenaPath) nearest(pos rl.Vector3) *routeNode {
	c := routeCell(pos)
	var best *routeNode
	dist := float32(32)
	for r := 0; r <= 3; r++ {
		for x := -r; x <= r; x++ {
			for z := -r; z <= r; z++ {
				if x > -r && x < r && z > -r && z < r {
					continue
				}
				for _, n := range a.column(routeColumn{c.x + x, c.z + z}) {
					d := rl.Vector3DistanceSqr(pos, n.pos)
					if d < dist && (a.search == 0 || n.avoid != a.search) && a.clear(n) {
						from, to := rl.Vector3Add(pos, up), rl.Vector3Add(n.pos, up)
						if !routeBlocked(a.level, from, to) {
							best, dist = n, d
						}
					}
				}
			}
		}
		if dist < float32(r+1)*float32(r+1)*routeSpacing*routeSpacing*.7 {
			break
		}
	}
	return best
}

func routeBlocked(g *geometry, from, to rl.Vector3) bool {
	delta := rl.Vector3Subtract(to, from)
	dist := rl.Vector3Length(delta)
	return dist > .02 && g.hitWithin(from, rl.Vector3Scale(delta, 1/dist), dist-.01).Hit
}

var routeDirections = [...]routeColumn{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

func (a *arenaPath) links(n *routeNode) []routeLink {
	if n.ready {
		return n.links
	}
	n.ready = true
	for _, link := range a.portals {
		w := a.level.teleports[link.portal-1]
		if warpTrigger(w).contains(n.pos) {
			n.links = append(n.links, link)
			return n.links
		}
	}
	cell := routeCell(n.pos)
	for _, v := range routeDirections {
		for step := 1; step <= 5; step++ {
			if step > 3 && v.x*v.z != 0 {
				break
			}
			connected := false
			for _, other := range a.column(routeColumn{cell.x + step*v.x, cell.z + step*v.z}) {
				if link := a.crossing(n.pos, other, step); link.to != nil && a.clear(other) {
					link.cost += other.margin
					n.links = append(n.links, link)
					connected = n.pos.Y-other.pos.Y < 1.85
					break
				}
			}
			if connected {
				break
			}
		}
	}
	return n.links
}

func routeBlockedCliff(g *geometry, p, dir rl.Vector3) bool {
	length, order := rl.Vector3Length(dir), 0
	var h rl.RayCollision
	p.Y += .015
	g.cliffSurfaces.trace(rl.NewRay(p, rl.Vector3Normalize(dir)), &length, &order, &h)
	return h.Hit && g.cliffGround(h.Point, .06).Hit
}

func (a *arenaPath) cliffBetween(p, q rl.Vector3) bool {
	if a.level.cliffSurfaces == nil {
		return false
	}
	// Icefield's ridge has a very thin exposed seam where it meets a
	// flat bridge. The uphill side blocks even a jump. Probe the foot
	// line, then check the ramp samples for broader faces.
	dir := rl.Vector3Subtract(q, p)
	dir.Y = 0
	if routeBlockedCliff(a.level, p, dir) {
		return true
	}
	for _, t := range []float32{.05, .2, .5, .8, .95} {
		if h := a.level.cliffGround(rl.Vector3Lerp(p, q, t), .4); h.Hit && h.Point.Y > p.Y {
			return true
		}
	}
	return false
}

func (a *arenaPath) crossing(p rl.Vector3, n *routeNode, step int) routeLink {
	q := n.pos
	g := a.level
	for _, body := range a.sentries {
		start := movementBody{p, .32, 1.8}
		if t, _ := start.sweep(body, rl.Vector3Subtract(q, p)); t < 1 {
			return routeLink{}
		}
	}
	rise := q.Y - p.Y
	limit := float32(2.12)
	if g.name == "Gravity" {
		limit = 2.58
	}
	if rise > limit && rise <= 34 && step == 1 && g.accelerationAt(p) < gravity {
		// Rise in the open column before steering sideways onto the ledge.
		peak := p
		peak.Y = q.Y + 2
		top := rl.Vector3Add(q, rl.Vector3{Y: 2})
		if !routeBlocked(g, rl.Vector3Add(p, up), peak) && !routeBlocked(g, peak, top) && !g.hitWithin(top, down, 1.95).Hit {
			return routeLink{to: n, cost: rise + 5, jump: true}
		}
	}
	if rise > limit || rise < -42 || a.cliffBetween(p, q) {
		return routeLink{}
	}
	dist := floorDistance(p, q)
	cost := dist + abs32(rise)*.55
	// A diagonal can cut the corner of a shaft even when its midpoint
	// rests on the rim. Check the approach and exit before walking across.
	if step == 1 && abs32(rise) <= maxWalkGradient*dist {
		from, to := p, q
		from.Y += .62
		to.Y += .62
		supported := func(t float32) bool {
			h := g.hitWithin(rl.Vector3Lerp(from, to, t), down, 1.22)
			return h.Hit && !g.inLava(h.Point) && abs32(h.Normal.Y) >= .55 && (abs32(rise) <= .505 || abs32(h.Distance-.62) < .42)
		}
		if !routeBlocked(g, from, to) && supported(.5) && (dist < routeSpacing+.01 || supported(.25) && supported(.75)) {
			return routeLink{to: n, cost: cost}
		}
	}
	// A drop needs a clear lip and a clear shaft to the lower floor.
	// In low gravity one cell can end on the lip itself. Try the next
	// cell on the lower floor before committing to a long jump.
	if rise < -.55 && (step == 1 || rise < -4 && step <= 3 || step == 2 && g.accelerationAt(p) < gravity) {
		from, to := p, q
		from.Y += .78
		to.Y = from.Y
		if !routeBlocked(g, from, to) && !g.hitWithin(to, down, .72-rise).Hit {
			return routeLink{to: n, cost: cost + 2}
		}
	}
	if rise < -1.8 || rise > 1.6 && dist > 3.1 || rise > 1 && dist > 5.35 {
		return routeLink{}
	}
	from, to := p, q
	from.Y += limit + .25
	to.Y = from.Y
	if g.hitWithin(rl.Vector3Add(p, up), up, limit+.75).Hit || routeBlocked(g, from, to) {
		return routeLink{}
	}
	from.Y += 1.28
	to.Y = from.Y
	if routeBlocked(g, from, to) || g.hitWithin(to, down, to.Y-q.Y-.08).Hit {
		return routeLink{}
	}
	return routeLink{to: n, cost: cost + 5, jump: true}
}

func (a *arenaPath) estimate(p, q rl.Vector3) float32 {
	best := rl.Vector3Distance(p, q)
	for _, link := range a.portals {
		at := worldPoint(a.level.teleports[link.portal-1].Origin)
		best = min(best, rl.Vector3Distance(p, at)+rl.Vector3Distance(link.to.pos, q))
	}
	return best
}

// A* uses the same directed portals as the player. Reuse the search
// workspace across opponents. Each actor retains its own waypoint slice.
func (a *arenaPath) route(path []routeLink, from, to rl.Vector3) []routeLink {
	path = path[:0]
	a.search++
	start, goal := a.nearest(from), a.nearest(to)
	if start == nil || goal == nil {
		return path
	}
	start.search, start.cost, start.parent = a.search, 0, nil
	a.open = append(a.open[:0], openRoute{start, 0})
	best, closest := start, rl.Vector3DistanceSqr(start.pos, to)
	for len(a.open) > 0 {
		cur := a.open.pop()
		if cur.closed == a.search {
			continue
		}
		cur.closed = a.search
		if cur == goal {
			best = goal
			break
		}
		if d := rl.Vector3DistanceSqr(cur.pos, to); d < closest {
			best, closest = cur, d
		}
		for _, link := range a.links(cur) {
			next := link.to
			cost := cur.cost + link.cost
			if next.avoid == a.search || next.closed == a.search || next.search == a.search && next.cost <= cost {
				continue
			}
			next.search, next.cost, next.parent, next.via = a.search, cost, cur, link
			a.open.push(openRoute{next, cost + 1.18*a.estimate(next.pos, goal.pos)})
		}
	}
	for n := best; n != start; n = n.parent {
		path = append(path, n.via)
	}
	path = append(path, routeLink{to: start})
	slices.Reverse(path)
	return path
}

// Each runner follows its own route with ordinary travel, jump and sweep
// physics. Resolving a portal invalidates the approach on the old floor.
type routeRunner struct {
	path                 []routeLink
	goal, last           rl.Vector3
	idle, refresh, stuck float32
	obstructed           [5]*routeNode
	since                rl.Vector3
	cursor, sidesteps    int
	sidestep             rl.Vector3
	sideLeft             float32
	downhill             rl.Vector3
}

// A route knows the terrain, not the moving bodies sharing a doorway. Only
// pass another fighter on a strip of walkable ground. In particular, a
// ledge with a clear view across the gap is not a free lane.
func (s *scene) botLane(dir rl.Vector3, distance float32) bool {
	if t, _, _ := s.sweepCreatures(rl.Vector3Scale(dir, distance)); t < 1 {
		return false
	}
	return s.botGround(dir, distance)
}

// A moving target can step aside during a lunge. Check the full travel
// against the map even when a fighter currently blocks the path.
func (s *scene) botGround(dir rl.Vector3, distance float32) bool {
	g := s.level
	if g.wallContact(s.pos, dir, distance, s.heroBody().radius, maxStepUp+.01, 1.55).Hit {
		return false
	}
	steps := max(2, int(math.Ceil(float64(distance)/.4)))
	for i := 1; i <= steps; i++ {
		q := rl.Vector3Add(s.pos, rl.Vector3Scale(dir, distance*float32(i)/float32(steps)))
		q.Y += maxStepUp
		h := g.hitWithin(q, down, 2*maxStepUp)
		if !h.Hit || abs32(h.Normal.Y) < .55 || g.inLava(h.Point) ||
			g.cliffSurfaces != nil && g.cliffGround(h.Point, .1).Hit {
			return false
		}
	}
	return true
}

func (r *routeRunner) passBody(b *scene, dir rl.Vector3, speed, dt float32, blocked bool) (rl.Vector3, bool) {
	if r.sideLeft > 0 {
		r.sideLeft -= dt
		if b.botLane(r.sidestep, min(.45, speed*dt+.12)) {
			return r.sidestep, true
		}
		r.sideLeft = 0
	}
	if !blocked || speed <= 0 {
		return dir, false
	}
	_, _, obstacle := b.sweepCreatures(rl.Vector3Scale(dir, .4))
	if obstacle == nil {
		return dir, false
	}
	// Both runners prefer their own right in a head-on meeting. Commit
	// for one body width instead of steering straight back into the queue.
	side := rl.Vector3{X: -dir.Z, Z: dir.X}
	for range 2 {
		if b.botLane(side, .85) {
			r.sidestep, r.sideLeft = side, .75/speed
			r.sidesteps++
			return side, true
		}
		side = rl.Vector3Negate(side)
	}
	return dir, false
}

func (r *routeRunner) steer(a *arenaPath, b *scene, goal rl.Vector3, dt, speed float32) (rl.Vector3, float32, bool) {
	if b.jumping && r.downhill != (rl.Vector3{}) {
		return r.downhill, speed, false
	}
	r.downhill = rl.Vector3{}
	r.refresh -= dt
	if !b.jumping && floorDistance(r.last, b.pos) < .01 {
		r.idle += dt
	} else {
		r.idle = 0
	}
	r.last = b.pos
	// A collision missed by the coarse grid, or another unit, may make
	// a particular approach impractical. Detours are local to this runner.
	// A full ascent out of a shaft is progress. Repeated short jumps
	// against a wall still need a detour.
	if floorDistance(b.pos, r.since) > 1.15 || abs32(b.pos.Y-r.since.Y) > 3.5 {
		r.since, r.stuck = b.pos, 0
	} else {
		r.stuck += dt
	}
	// A knockback can drop a runner a whole floor while the target
	// stays put. A walking marker above jump height is then stale.
	// Rebuild from the landing to find the open side of the shaft.
	if !b.jumping && r.cursor < len(r.path) {
		next := r.path[r.cursor]
		if !next.jump && next.portal == 0 && next.to.pos.Y-b.pos.Y > 3 {
			r.path = r.path[:0]
		}
	}
	// Circling a companion can cover more than a body width without
	// passing the blocked waypoint. Replan after repeated attempts.
	crowded := r.cursor < len(r.path) && r.sidesteps >= 4 && r.sideLeft <= 0
	retry := !b.jumping && (r.stuck > 1.45 || crowded)
	if retry && r.cursor < len(r.path) {
		copy(r.obstructed[1:], r.obstructed[:])
		r.obstructed[0] = r.path[r.cursor].to
	}
	if len(r.path) == 0 || !b.jumping && (retry || r.refresh <= 0 && rl.Vector3DistanceSqr(goal, r.goal) > 9) {
		// A moving target can trigger a new search every .6 seconds.
		// Remember a local obstruction until the runner has passed it.
		for i, bad := range r.obstructed {
			if bad != nil {
				if rl.Vector3DistanceSqr(b.pos, bad.pos) > 36 {
					r.obstructed[i] = nil
				} else {
					bad.avoid = a.search + 1
				}
			}
		}
		if retry || len(r.path) == 0 {
			r.since, r.stuck, r.idle = b.pos, 0, 0
		}
		r.path = a.route(r.path, b.pos, goal)
		r.cursor, r.sidesteps, r.goal, r.refresh = 0, 0, goal, .6
		// A knockback can leave the fighter on an incline too steep for
		// any walking node. Jump downhill, then route from the landing
		// to the exit portal instead of trying to climb the same face.
		if len(r.path) == 0 && !b.jumping {
			h := a.level.hitWithin(rl.Vector3Add(b.pos, up), down, 1.1)
			if h.Hit && h.Normal.Y > .1 && h.Normal.Y < .55 {
				r.downhill = rl.Vector3Normalize(rl.Vector3{X: h.Normal.X, Z: h.Normal.Z})
				return r.downhill, speed, true
			}
		}
	}
	previous := r.cursor
	point := goal
	jump := false
	for r.cursor < len(r.path) {
		step := r.path[r.cursor]
		point = step.to.pos
		if step.portal > 0 {
			point = worldPoint(a.level.teleports[step.portal-1].Origin)
			break
		}
		rise := point.Y - b.pos.Y
		if rise > 1 && !step.jump && r.cursor+1 < len(r.path) && r.path[r.cursor+1].to.pos.Y <= b.pos.Y+.6 {
			// Feet may leave a ledge a few centimetres before the last
			// sampled tread. Continue the descent instead of climbing back.
			r.cursor++
			continue
		}
		d := floorDistance(point, b.pos)
		// A body blocking the path can trigger takeoff a few steps
		// early. Steer toward the launch column while rising, then use
		// the original landing. Never seek a marker far below our feet.
		if b.jumping && rise < -.68 && d < 1.5*routeSpacing && b.verticalSpeed > 0 {
			for i := r.cursor + 1; i < len(r.path) && i <= r.cursor+4; i++ {
				next := r.path[i]
				if next.portal != 0 || next.jump || abs32(next.to.pos.Y-point.Y) > .68 {
					if next.jump && next.to.pos.Y-point.Y > 3 {
						r.cursor = i
					}
					break
				}
			}
			if r.path[r.cursor].to != step.to {
				continue
			}
		}
		precision := float32(.32)
		if step.to.margin > 1 {
			precision = .09
		}
		if r.cursor+1 < len(r.path) && r.path[r.cursor+1].jump {
			precision = .14
		}
		if r.cursor+1 < len(r.path) && r.path[r.cursor+1].to.pos.Y < point.Y-3 {
			precision = .035
		}
		if d > precision || abs32(rise) > .68 {
			// In low gravity only jump for a planned crossing. An
			// ordinary hop over a blocker can cost ten seconds.
			hop := r.idle > .3 && b.level.accelerationAt(b.pos) >= gravity
			jump = !b.jumping && (step.jump || hop)
			if jump && rise < -3 {
				// Walk off open drops. A low rim (Mammoth) can stop
				// the feet despite a clear approach at chest height.
				// Only hop toward a checked landing after stalling,
				// never straight up or into a low-gravity shaft.
				jump = r.idle > .3 && r.cursor > 0 && d > .45 && b.level.accelerationAt(point) == gravity
			}
			if rise > 3 && step.jump && r.cursor > 0 {
				point = r.path[r.cursor-1].to.pos
			}
			break
		}
		if step.jump && b.jumping {
			break
		}
		point = goal
		r.cursor++
	}
	if r.cursor != previous {
		r.sidesteps = 0
	}
	dir := rl.Vector3Subtract(point, b.pos)
	dir.Y = 0
	distance := rl.Vector3Length(dir)
	dir = rl.Vector3Normalize(dir)
	if b.level.waves != nil && !b.jumping && !jump {
		if side, ok := r.passBody(b, dir, speed, dt, r.idle >= .09); ok {
			return side, speed, false
		}
	}
	return dir, min(speed, distance/max(dt, .001)), jump
}

// Arrivals are sometimes above the next room. Resume the vertical sweep
// at the exit instead of snapping through a bridge onto the floor below.
func (s *scene) enterArenaPortal() bool {
	for _, w := range s.level.teleports {
		if gate := warpTrigger(w); gate.contains(s.pos) && abs32(s.pos.Y-gate.center.Y) < gate.half[1] {
			s.pos, s.facing = worldPoint(w.Destination), w.Heading
			s.yaw = float64(w.Heading) * math.Pi / 180
			s.stepOffset, s.verticalSpeed = 0, 0
			s.jumping, s.cameraFollowing = true, false
			return true
		}
	}
	return false
}

// The radar may be drawn many times between movement ticks. Rebuild a
// hint only after the player or objective has actually changed position.
type arenaGuide struct {
	path     []routeLink
	from, to rl.Vector3
	after    float32
}

func (a *arenaBattle) guidePath(s *scene, goal *stageCreature) []routeLink {
	h := &a.guide
	if g := s.level.waves.guest(); g != nil {
		h = &g.guide
	}
	if goal == nil || goal.enemyHP <= 0 || s.level.duel.playerHP <= 0 || a.field.finished {
		return nil
	}
	moved := rl.Vector3DistanceSqr(s.pos, h.from) > 1.4 || rl.Vector3DistanceSqr(goal.pos, h.to) > 2
	if h.path == nil || moved && h.after <= a.field.elapsed {
		if s.jumping && len(h.path) > 0 && rl.Vector3DistanceSqr(s.pos, h.from) < 144 {
			return h.path
		}
		h.from, h.to, h.after = s.pos, goal.pos, a.field.elapsed+.35
		h.path = a.route.route(h.path, h.from, h.to)
	}
	return h.path
}

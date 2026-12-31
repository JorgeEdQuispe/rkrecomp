package main

import rl "github.com/gen2brain/raylib-go/raylib"

const lavaSource = -2

// Match the feet to the top of the liquid even if the normal collision
// mesh ends there. Free exploration and the other game modes keep the
// original floor queries.
func (g *geometry) battleFloor(origin rl.Vector3, floor rl.RayCollision) rl.RayCollision {
	if g.lavaPool == nil || !g.duelRoom && (g.waves == nil || g.waves.battle == nil) {
		return floor
	}
	order, limit := 0, float32(4)
	if floor.Hit {
		limit = min(limit, floor.Distance)
	}
	var h rl.RayCollision
	g.lavaPool.trace(rl.NewRay(origin, down), &limit, &order, &h)
	if h.Hit {
		return h
	}
	return floor
}

// The first pool is a passable brush over a void. The second has a solid
// bottom a metre below the glowing surface. Use the visible sheet in both.
func (g *geometry) lavaBelow(pos rl.Vector3) rl.RayCollision {
	var h rl.RayCollision
	if g.lavaPool != nil {
		order, limit := 0, float32(4)
		g.lavaPool.trace(rl.NewRay(rl.Vector3Add(pos, rl.Vector3{Y: 1.5}), down), &limit, &order, &h)
	}
	return h
}

func (g *geometry) inLava(pos rl.Vector3) bool {
	if g.lavaPool == nil || pos.Y > g.lavaPool.box.Max.Y+.02 {
		return false
	}
	h := g.lavaBelow(pos)
	return h.Hit && pos.Y <= h.Point.Y+.02
}

func (a *arenaBattle) checkLava(i int) bool {
	p := &a.players[i]
	b := p.body
	if b.level.duel.playerHP == 0 || a.field.elapsed < p.burnAfter || !b.level.inLava(b.pos) {
		return false
	}
	dealt := a.hitPlayer(lavaSource, i, 35, false, b.pos)
	if dealt == 0 {
		return false
	}
	a.recordImpact(lavaSource, i, dealt, nil, nil)
	p.burnAfter = a.field.elapsed + .5
	if i == 0 && !a.series.cpu && b.level.duel.playerHP > 0 {
		a.announce("¡Lava! Salta a una plataforma.")
	}
	return true
}

// The islands in Lava2 can be several jumps apart. Search from
// the surface, only accepting banks within a normal jump's height.
// These waypoints are never used by the regular dry-land graph.
func (a *arenaPath) lavaBank(pos rl.Vector3) *routeNode {
	const rise = float32(jumpSpeed*jumpSpeed/(2*gravity) - .04)
	g := a.level
	clear := func(from, to rl.Vector3) bool {
		dir := rl.Vector3Subtract(to, from)
		dir.Y = 0
		length := rl.Vector3Length(dir)
		dir = rl.Vector3Normalize(dir)
		// A knockback can leave the fighter closer to a wall than
		// the side probes. Allow a short first step away from it,
		// keeping the centre ray and the actual travel sweep.
		if from == pos && length < 2 {
			pad := min(float32(.4), length)
			if g.hitWithin(rl.Vector3Add(from, rl.Vector3{Y: rise}), dir, pad).Hit {
				return false
			}
			from = rl.Vector3Add(from, rl.Vector3Scale(dir, pad))
			length -= pad
		}
		return !g.wallContact(from, dir, length, .40, rise-.07, rise+1.45).Hit
	}
	type hop struct {
		cell   routeColumn
		point  rl.Vector3
		parent int
	}
	// Only liquid cells are expanded. Stop at the first reachable
	// bank, without connecting these shortcuts to the normal routes.
	start := routeCell(pos)
	queue := []hop{{start, pos, -1}}
	seen := map[routeColumn]bool{start: true}
	for cursor := 0; cursor < len(queue); cursor++ {
		at := queue[cursor]
		for _, d := range routeDirections {
			c := routeColumn{at.cell.x + d.x, at.cell.z + d.z}
			if seen[c] {
				continue
			}
			p := c.point(pos.Y)
			if !clear(at.point, p) {
				continue
			}
			seen[c] = true
			for _, n := range a.column(c) {
				h := n.pos.Y - pos.Y
				if h <= .02 || h > rise || !a.clear(n) {
					continue
				}
				if clear(pos, n.pos) {
					return n
				}
				// Follow the first leg of a detour up to the last
				// waypoint in sight. Plan again on landing.
				for k := cursor; k > 0; k = queue[k].parent {
					if q := queue[k].point; clear(pos, q) {
						return &routeNode{pos: q}
					}
				}
			}
			if g.inLava(p) {
				queue = append(queue, hop{c, p, cursor})
			}
		}
	}
	return nil
}

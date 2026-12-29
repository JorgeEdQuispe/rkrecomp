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
	if a.hitPlayer(lavaSource, i, 35, false, b.pos) == 0 {
		return false
	}
	p.burnAfter = a.field.elapsed + .5
	if i == 0 && b.level.duel.playerHP > 0 {
		a.announce("¡Lava! Salta a una plataforma.")
	}
	return true
}

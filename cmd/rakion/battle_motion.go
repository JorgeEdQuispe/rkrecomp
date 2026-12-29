package main

import rl "github.com/gen2brain/raylib-go/raylib"

// A bot has a private list of targets. In its own position in that list it
// sees the local hero. All other players and creatures keep their field index.
func (a *arenaBattle) targetBody(seat, index int) (*stageCreature, *scene) {
	if index >= len(a.players)-1 {
		return &a.field.enemies[index], nil
	}
	victim := index + 1
	if seat == victim {
		victim = 0
	}
	return a.avatar(victim), a.players[victim].body
}

// Copy a displacement to the shared body *before* hit resolution refreshes
// the avatar from its owner. This also handles the mage's zero-damage wall.
func (a *arenaBattle) applyMotion(m *waveRun, i int, move movementState) {
	c := &m.enemies[i]
	real, b := a.targetBody(m.seat, i)
	if b != nil && (b.jumping || b.activeActor() != b.actor || b.level.duel.playerHP <= 0) {
		c.pos, c.pushLeft = b.pos, 0
		return
	}
	if real != c {
		real.pos = c.pos
		if c.pushLeft > 0 {
			real.pushDir, real.pushLeft = c.pushDir, c.pushLeft
		}
	}
	if b != nil {
		if b.pos != real.pos {
			b.pos = real.pos
			b.stepOffset = b.level.stairOffset(b.pos)
		}
		if move == guardSpecial && m.enemies[i].knockedDown && !b.level.duel.recovering() &&
			a.players[m.seat].body.actor.class.id == "mage" && !c.immortal {
			b.knockPlayerDown(b.faces(a.players[m.seat].body.pos))
		}
	}
}

// Residual throws belong to the shared field, even if the fighter that
// caused one has died. Integrate exactly once, independently of seat count.
func (a *arenaBattle) advancePushes(dt float32) {
	s := a.players[0].body
	advance := func(c *stageCreature, b *scene) {
		if c.pushLeft <= 0 {
			return
		}
		if b != nil && (b.jumping || b.activeActor() != b.actor || b.level.duel.playerHP <= 0) {
			c.pushLeft = 0
			return
		}
		c.advancePush(s, dt)
		if b != nil {
			b.pos = c.pos
			b.stepOffset = b.level.stairOffset(b.pos)
		}
	}
	advance(&a.human, s)
	for i := range a.field.enemies {
		c, b := a.targetBody(0, i)
		advance(c, b)
	}
}

// Keep the three-second barrier at the completed cast, even when the
// owner starts walking again. The growing front is handled by the strike.
// A horizontal sweep lets a fighter move along the rim or away from it.
func (a *arenaBattle) windLimit(team int, body movementBody, delta rl.Vector3) (float32, rl.Vector3) {
	first := float32(1)
	var normal rl.Vector3
	for i := range a.players {
		caster := &a.players[i]
		fx := &caster.body.level.combatFX
		if caster.team == team || fx.tornadoLeft <= 0 || abs32(body.foot.Y-fx.tornadoPos.Y) >= 2 {
			continue
		}
		wall := movementBody{foot: fx.tornadoPos, radius: tornadoRadius, height: 2}
		wall.foot.Y = body.foot.Y
		if t, n := body.sweep(wall, delta); t < first && (&encounter{pos: fx.tornadoPos}).canTarget(caster.body.level, body.foot) {
			first, normal = t, n
		}
	}
	return first, normal
}

func (a *arenaBattle) windBlocksCell(m *waveRun, d *encounter, next rl.Vector3) bool {
	// A player's displacement is already constrained by sweepCreatures.
	// Only NPC movement needs a second entry point for the same perimeter.
	for i := len(a.players) - 1; i < len(m.enemies); i++ {
		c := &m.enemies[i]
		if &c.encounter != d {
			continue
		}
		if c.cellSlot == 0 {
			return false
		}
		t, _ := a.windLimit(a.players[c.cellOwner].team, c.movementBody(), rl.Vector3Subtract(next, c.pos))
		return t < 1
	}
	return false
}

package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Caloff lifts and the two Holy Spring drops separate summoned companions
// from the player. Only a living, player-owned campaign cell can regroup.
func (m *waveRun) distantAlly(c *stageCreature, pos rl.Vector3) bool {
	return m.tutorial == nil && m.battle == nil && m.formation == nil && !m.finished &&
		c.friendly && c.cellSlot != 0 && c.enemyHP > 0 &&
		(abs32(pos.Y-c.pos.Y) >= 5 || floorDistance(pos, c.pos) >= 16)
}

func (m *waveRun) recallAlly(s *scene, c *stageCreature) string {
	if s.jumping {
		return "Aterriza para llamar a tu criatura"
	}
	if c.recallAt > m.elapsed {
		return fmt.Sprintf("Podrás volver a llamar a %s en %.1f s", c.foe().name, c.recallAt-m.elapsed)
	}
	if c.heldLeft > 0 || c.knockedDown || c.stunLeft > 0 || c.attackWindup > 0 || c.pushLeft > 0 {
		return "Espera a que tu criatura termine su acción"
	}
	if !m.sharedField().bringAlly(s, c) {
		return "Busca espacio libre para llamar a tu criatura"
	}
	c.recallAt = m.elapsed + 5
	return fmt.Sprintf("%s ha vuelto a tu lado · %d/%d HP", c.foe().name, c.enemyHP, c.foe().hp)
}

// Recall and portals move the existing body. A blocked exit must leave it
// and its action intact. Never carry a pending strike across a portal.
func (m *waveRun) bringAlly(s *scene, c *stageCreature) bool {
	old, facing, drop := c.pos, c.facing, c.dropRemaining
	caller := s.heroBody()
	// Luman's east portal releases the player 95 cm above the floor.
	// Reserve the player's landing spot, even for a short Nak that fits
	// under the airborne hero. Do not project through an entire storey.
	if floor := s.level.hitWithin(rl.Vector3Add(caller.foot, rl.Vector3{Y: .1}), down, 1.6); floor.Hit && floor.Normal.Y >= .55 && floor.Distance > .55 {
		caller.foot.Y = floor.Point.Y
	}
	c.pos, c.facing, c.dropRemaining = caller.foot, s.facing, 0
	if !m.tryPlaceCreature(s.level, c, &caller) {
		c.pos, c.facing, c.dropRemaining = old, facing, drop
		return false
	}
	m.moveCellLight(c, old)
	c.aim, c.attackTarget = rl.Vector3{}, ""
	c.fallSpeed, c.dropDrift = 0, rl.Vector3{}
	c.attackWindup, c.pushLeft, c.dangerLeft = 0, 0, 0
	c.cellStrike, c.detourRemaining = nil, 0
	c.clip, c.time, c.bodyClip, c.bodyTime = "Recall", 0, "Recall", 0
	c.enemyWait = max(1.5, c.enemyWait)
	return true
}

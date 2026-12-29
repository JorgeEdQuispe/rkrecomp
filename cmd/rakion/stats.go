package main

import "fmt"

func (c *playerClass) maxHealth() int {
	if c == nil {
		return 100 // Loose models have no v292 character record.
	}
	return c.stats.health
}

func (c *playerClass) meleeRate() float32 {
	if c == nil {
		return 1
	}
	return c.stats.attackSpeed / 98
}

func meleeTimed(move movementState) bool {
	return isCombo(move) || move == jumpStrike || move == chargedStrike || move == guardSpecial || move == frontGrip || move == backGrip || move == riseAttack || move == thrust || move == thrustRight
}

// Local hit strengths are expressed at 100 attack. Cell Destruction is
// a bonus against creatures; normal and Chaos avatars are characters.
func (c *playerClass) hitDamage(strength int, move movementState, target *opponent) int {
	if c == nil || strength <= 0 {
		return strength
	}
	p := c.stats
	attack := p.basic
	switch move {
	case attacking, airThrow, runningThrow, castingFireBall, projection:
		attack = p.ranged
	case jumpStrike, thrust, thrustRight:
		if c.id != "ninja" {
			attack = p.ranged
		}
	case chargedStrike, guardSpecial:
		attack = p.special
	case frontGrip, backGrip:
		attack = p.grip
	}
	bonus := float32(100)
	if !target.character {
		bonus += p.cellDestruction
	}
	return max(1, int(float64(strength)*float64(attack)*float64(bonus)/10000+.5))
}

func (d *encounter) startVitals(c *playerClass) {
	d.hurtLeft = 0
	d.hero, d.playerHP, d.playerArmor = c, c.maxHealth(), 0
	if c != nil {
		d.playerArmor = c.stats.armor
	}
}

// Local armor rule: absorb half of each hit while durability lasts.
func (d *encounter) takeHit(damage int) {
	d.receiveDamage(damage, 0)
}

// Triple Projection, Phoenix and the shadow volley bypass armour. Keep
// the direct portion separate from ordinary contacts on the same tick.
func (d *encounter) receiveDamage(damage, direct int) {
	absorbed := min(d.playerArmor, max(0, damage-direct)/2)
	d.hurtHP, d.hurtArmor = min(d.playerHP, damage-absorbed), absorbed
	if d.hurtHP+d.hurtArmor > 0 {
		d.hurtLeft = 1
	}
	d.playerArmor -= absorbed
	d.playerHP = max(0, d.playerHP-(damage-absorbed))
}

func (c *playerClass) statSheet() string {
	p := c.stats
	return fmt.Sprintf("%s · Atributos activos\nBásico %.2f   ·   Distancia %.2f   ·   Especial %.2f\nLlave %.2f   ·   Destrucción de Cell %.2f\nVida %d   ·   Armadura %d   ·   CP máx. %d\nVel. de ataque %.2f   ·   Movimiento %.3f",
		c.label, p.basic, p.ranged, p.special, p.grip, p.cellDestruction, p.health, p.armor, p.cellCapacity, p.attackSpeed, p.moveSpeed)
}

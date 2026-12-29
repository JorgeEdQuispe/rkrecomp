package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A cell locks its aim when the attack starts. Map that attack's local
// warning time to the original animation markers. Thus the attacking limb,
// the projectile and the victim coincide at contact, even when the same
// model is fighting with several independent animation clocks.
type cellMissile uint8

const (
	cellMelee cellMissile = iota
	cellPoison
	cellBolt
	cellArrow
	cellFire
	cellStone
	cellBreath
	cellShell
	cellIce
	cellMissiles
)

type cellStrike struct {
	clip                                                  string
	kind                                                  cellMissile
	duration, release, fireAt, contactAt, endAt, recovery float32
	start, target                                         rl.Vector3
	arc, second                                           float32
	landed, launched, blocked                             bool
}

func creatureFamily(name string) string {
	switch name {
	case "BloodNak":
		return "nak"
	case "AssultPanzer", "AssaultPanzer", "BlackPanzer", "blackpanzer":
		return "panzer"
	case "SkyBlazer", "BlackBlazer", "blackblazer":
		return "blazer"
	case "IronGolem", "golem-event":
		return "golem"
	case "BlackCrossbow", "blackcrossbow":
		return "crossbow"
	case "BlackTaurus", "blacktaurus":
		return "taurus"
	}
	return strings.ToLower(name)
}

func creatureMissile(name string) cellMissile {
	switch creatureFamily(name) {
	case "nak":
		return cellPoison
	case "crossbow":
		return cellBolt
	case "longbow":
		return cellArrow
	case "blazer":
		return cellFire
	case "golem":
		return cellStone
	case "dragon":
		return cellBreath
	case "soulcannon":
		return cellShell
	case "icewind":
		return cellIce
	}
	return cellMelee
}

func (d *encounter) beginCellStrike(foe *opponent) *cellStrike {
	if d.motion == nil || d.motion.play == nil || foe.windup <= 0 || foe.character {
		return nil
	}
	p := d.motion.play
	end := p.ClipTime(foe.attack)
	if end <= 0 {
		return nil
	}
	c := &cellStrike{clip: foe.attack, duration: foe.windup, endAt: end, recovery: foe.recovery}
	if a, ok := p.ClipFlagTime(c.clip, "HIT_Flag", true); ok {
		b, _ := p.ClipFlagTime(c.clip, "HIT_Flag", false)
		c.contactAt = a + max(0, b-a)*.45
		return c
	}
	t, ok := p.ClipFlagTime(c.clip, "FIRE_Flag", true)
	if !ok {
		return nil
	}
	c.kind = creatureMissile(foe.name)
	if c.kind == cellMelee {
		return nil
	}
	c.fireAt = t
	joint := p.PoseAt(c.clip, float64(t))
	place := placedModel(d.model.Transform, d.pos, d.facing)
	bone := func(name string) rl.Vector3 {
		if mat, ok := joint(name); ok {
			return rl.Vector3Transform(rl.NewVector3(mat[0][3], mat[1][3], mat[2][3]), place)
		}
		return rl.Vector3Add(d.pos, up)
	}
	speed := float32(16)
	switch c.kind {
	case cellPoison:
		c.start = rl.Vector3Lerp(bone("RMouse_Bone00"), bone("LMouse_Bone00"), .5)
		speed = 10
	case cellBolt, cellArrow:
		c.start = bone("L_Weapon")
		speed = 19
	case cellFire:
		c.start = rl.Vector3Lerp(bone("R_Weapon"), bone("L_Weapon"), .5)
		speed = 14
	case cellIce:
		c.start = bone("Head")
	default:
		c.start = bone("FIRE_Point")
	}
	c.target = rl.Vector3Add(d.aim, rl.Vector3{Y: .7})
	distance := rl.Vector3Distance(c.start, c.target)
	travel := min(c.duration*.50, max(.12, distance/speed))
	switch c.kind {
	case cellStone:
		travel = c.duration * .48
		c.arc = min(1.9, .09*distance)
	case cellPoison, cellArrow, cellBolt:
		c.arc = 1.25 * travel * travel
	case cellBreath:
		travel = c.duration * .60
	case cellShell:
		c.arc = .65
	}
	c.release = c.duration - travel
	c.contactAt = min(end-.01, c.fireAt+travel)
	if c.kind == cellBolt {
		// Both FIRE windows are part of one crossbow volley.
		if w := p.ClipFlagWindows(c.clip, "FIRE_Flag"); len(w) > 1 {
			c.contactAt = max(c.contactAt, w[1][0]+.18)
			c.second = (w[1][0] - t) / (c.contactAt - c.fireAt)
		}
	}
	return c
}

func (c *cellStrike) time(left float32) float32 {
	age := max(0, c.duration-left)
	if c.kind == cellMelee {
		return c.contactAt * age / c.duration
	}
	if age < c.release {
		return c.fireAt * age / c.release
	}
	return c.fireAt + (c.contactAt-c.fireAt)*min(1, (age-c.release)/(c.duration-c.release))
}

func (d *encounter) cellPose(base string) (string, float64) {
	c := d.cellStrike
	if c == nil || d.enemyHP <= 0 {
		return base, -1
	}
	if d.attackWindup > 0 && c.clip == base {
		return base, float64(c.time(d.attackWindup))
	}
	if c.landed && (base == c.clip || base == "Idle00") {
		age := c.recovery - d.enemyWait
		tail := min(c.recovery, c.endAt-c.contactAt)
		if age >= 0 && age < tail {
			return c.clip, float64(c.contactAt + (c.endAt-c.contactAt)*age/tail)
		}
	}
	d.cellStrike = nil
	return base, -1
}

func (c *cellStrike) point(f float32) rl.Vector3 {
	t := max(0, min(1, f))
	p := rl.Vector3Lerp(c.start, c.target, t)
	p.Y += 4 * c.arc * t * (1 - t)
	return p
}

func (c *cellStrike) phase(left float32) float32 {
	return 1 - left/(c.duration-c.release)
}

func (c *cellStrike) advance(g *geometry, before, after float32) {
	c.landed = after == 0
	if c.kind == cellMelee || c.blocked || c.phase(after) < 0 {
		return
	}
	c.launched = true
	from, to := c.point(c.phase(before)), c.point(c.phase(after))
	v := rl.Vector3Subtract(to, from)
	dist := rl.Vector3Length(v)
	if dist < .0001 {
		return
	}
	if wall := g.hitWithin(from, rl.Vector3Scale(v, 1/dist), dist); wall.Hit && wall.Distance < dist {
		c.target = wall.Point
		c.blocked = true
	}
}

func (d *encounter) blockedMissile() bool { return d.cellStrike != nil && d.cellStrike.blocked }

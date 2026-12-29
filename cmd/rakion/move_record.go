package main

import rl "github.com/gen2brain/raylib-go/raylib"

// A frame is indexed from zero, like the combat audit. The viewer's seek
// position counts simulated steps, so the result of frame n is at n+1.
type victimEvent struct {
	frame, damage int
	projectiles   uint8
	effect        string
}

type victimRecord struct {
	start                             rl.Vector3
	events                            []victimEvent
	total, downCount, interrupt, free int
	blocked, down                     bool
	distance                          float32
}

func newVictimRecord(e *encounter) victimRecord {
	return victimRecord{start: e.pos, free: -1, interrupt: -1}
}

func (r *victimRecord) observe(frame int, d *encounter) {
	blocked := d.knockedDown || d.stunLeft > 0 || d.heldLeft > 0
	damage := 0
	if d.practiceHit.left == 1 {
		damage = d.practiceHit.damage
	}
	if d.knockedDown && !r.down {
		r.downCount++
	}
	if damage > 0 || !r.blocked && blocked || !r.down && d.knockedDown {
		effect := "golpe"
		switch {
		case d.knockedDown:
			effect = "suelo"
		case d.gripped:
			effect = "agarre"
		case d.heldLeft > 0:
			effect = "retenido"
		case d.stunLeft > 0:
			effect = "aturdido"
		}
		r.total += damage
		r.events = append(r.events, victimEvent{frame, damage, d.practiceHit.projectiles, effect})
	}
	if r.interrupt < 0 && d.attackWindup == 0 {
		r.interrupt = frame
	}
	if r.blocked && !blocked {
		r.free = frame
		r.events = append(r.events, victimEvent{frame: frame, effect: "libre"})
	}
	r.blocked, r.down = blocked, d.knockedDown
}

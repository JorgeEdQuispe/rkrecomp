package main

import rl "github.com/gen2brain/raylib-go/raylib"

// The server owns the shot, including collisions on ticks where neither
// client sends a packet. Only the compact visual state crosses the socket.
type duelWeapon struct {
	Pitch        float32
	Slot, Used   uint8
	Drawn        bool
	Held, Refill float32
	Count        uint8
	Shots        [16]duelMissile
	Spell        duelSpell
}

type duelMissile struct {
	Pos, Velocity           rl.Vector3
	Age, Held, Flash, After float32
	Ended                   bool
}

type duelSpell struct {
	Charging, Flying, Last             mageSpell
	Held, Age, Flash, FireWait, Travel float32
	Origin, Pos, Velocity              rl.Vector3
	Flames                             [2]duelFlame
}

type duelFlame struct {
	Pos    rl.Vector3
	Active bool
	Flash  float32
}

func (r *pcRound) targetBody(i int) {
	b, other := &r.bodies[i], &r.bodies[1-i]
	d := &b.level.duel
	d.pos, d.facing = other.playerDrawPos(), movementState(r.state.Fighters[1-i].Pose).rollFacing(other.facing)
	a := other.activeActor()
	d.motion = a.motion
	d.model.Transform = a.model.Transform
	d.enemyHP = max(1, other.level.duel.playerHP+other.level.duel.playerArmor)
	if m := d.motion; m != nil {
		d.bodyClip, d.bodyTime = m.play.Name(), m.time
		if other.guarding && !d.guardsFrom(b.pos) && other.faces(b.pos) {
			d.bodyClip = "Guard"
			if m.play.ClipTime(m.stance+"_Guard") > 0 {
				d.bodyClip = m.stance + "_Guard"
			}
			d.bodyTime = 0
		} else if !other.guarding && d.guardsFrom(b.pos) {
			d.bodyClip, d.bodyTime = m.idle, 0
		}
	}
}

func (r *pcRound) rangedInput(i int, primary, heavy attackButton, dt float32, pose *movementState) {
	b, f := &r.bodies[i], &r.state.Fighters[i]
	d := &b.level.duel
	gear := b.actor.gear().clipPrefix
	f.Charge = 0
	if d.inStandingHit() || d.recovering() || b.guarding {
		d.cancelDraw()
		d.chargeTime = 0
		b.level.cast.charging = noSpell
		b.attackInput(d, nil, pose, false, false, false)
		return
	}
	// Use the room's copy of the player's weapon pose as the muzzle, even
	// when the guest is looking at a delayed snapshot.
	before := d.enemyHP
	click, melee := b.weaponInput(dt, primary, heavy)
	b.attackInput(d, d, pose, click, melee, true)
	c := &b.level.cast
	switch {
	case c.charging != noSpell:
		*pose = drawingBow
		if c.charging == fireBall {
			*pose = drawingFireBall
		}
		f.Charge = c.held / fireBallCharge
	case gear == "Shuriken" && d.chargeTime > 0:
		f.Charge = min(1, d.chargeTime/rainCharge)
		*pose = drawingFireBall
	case d.bowDrawn:
		*pose = drawingBow
		f.Charge = min(1, d.bowHeld/bowDrawTime)
	}
	r.instant[i] = max(0, before-d.enemyHP)
	d.enemyHP = before
}

// Resolve direct shots, flying weapons, bouncing bombs and both fireballs
// before applying either player's damage. A launched projectile can outlive
// the weapon change and can still complete a simultaneous knockout.
func (r *pcRound) advanceFlights(i int, dt float32) int {
	b, other := &r.bodies[i], &r.bodies[1-i]
	d, victim := &b.level.duel, &other.level.duel
	f := &r.state.Fighters[1-i]
	r.targetBody(i)
	damage := r.instant[i]
	r.instant[i] = 0
	blocked := false
	if damage > 0 && other.guarding && other.faces(b.pos) {
		blocked, damage = true, 0
	}
	damage += d.starHits[d]
	d.starHits = nil
	hits := b.stepBallistics(dt)
	damage += hits[d]
	for _, contact := range b.level.combatFX.contacts {
		if contact.blocked && contact.left >= contactFlashLife {
			blocked = true
		}
	}
	blast, _ := b.spellDamage(b.spellStep(dt), d)
	damage += blast
	d.motion = nil
	d.bodyClip = ""
	r.syncWeapon(i)
	if victim.recoveryProtected() || victim.specialProtected() {
		return 0
	}
	if damage > 0 || blocked {
		f.HitPoint, f.HitLeft, f.Blocked = rl.Vector3Add(other.pos, up), contactFlashLife, damage == 0
	}
	return damage
}

func (r *pcRound) syncWeapon(i int) {
	b := &r.bodies[i]
	d, c, fx := &b.level.duel, &b.level.cast, &b.level.combatFX
	w := &r.state.Fighters[i].Weapon
	*w = duelWeapon{Slot: uint8(b.actor.weaponSlot), Pitch: w.Pitch, Used: uint8(d.shurikenUsed), Drawn: d.bowDrawn, Held: d.bowHeld, Refill: d.shurikenRefill}
	add := func(p duelMissile) {
		if int(w.Count) < len(w.Shots) {
			w.Shots[w.Count] = p
			w.Count++
		}
	}
	for _, p := range fx.ballistics {
		add(duelMissile{Pos: p.pos, Velocity: p.velocity, Age: p.age})
	}
	for _, p := range fx.shots {
		trail := p.trail()
		add(duelMissile{Pos: trail.pos, Velocity: trail.velocity, Age: trail.age, After: trail.after, Ended: trail.after > 0})
	}
	for _, p := range fx.fadingTrails {
		add(duelMissile{Pos: p.pos, Velocity: p.velocity, Age: p.age, After: p.after, Ended: true})
	}
	for _, p := range c.bombs {
		add(duelMissile{Pos: p.pos, Velocity: p.velocity, Age: p.age, Held: p.held, Flash: p.flash})
	}
	w.Spell = duelSpell{Charging: c.charging, Flying: c.flying, Last: c.last, Held: c.held, Age: c.age, Flash: c.flash, FireWait: c.fireWait, Travel: c.fireTravel, Origin: c.fireStart, Pos: c.pos, Velocity: c.velocity}
	for i, p := range c.flames {
		w.Spell.Flames[i] = duelFlame{Pos: p.pos, Active: p.active, Flash: p.flash}
	}
}

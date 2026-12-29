package main

import (
	"log"
	"math"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type mageSpell uint8

const (
	noSpell mageSpell = iota
	magicBomb
	fireBall
)

const mageBlastDamage = 45
const mageBlastRadius = 3
const fireBallCharge = 2
const fireBallCooldown = 3 // seconds after release before the next Fire Ball charge
const fireBallSpeed = 18
const spellLifetime = 4
const spellTick float32 = 1. / 60
const flameFlashTime = .28
const fireBurstScale = 1.55

// The tutorial specifies the controls, the bounce and the two-second
// Fire Ball charge. Flight, blast radius and damage are local rules.
type mageCast struct {
	charging, flying, last mageSpell
	held, age, flash       float32
	fireWait               float32
	bombs                  []bombFlight
	bombWait               float32
	remainder              float32
	pos, velocity          rl.Vector3
	fireStart              rl.Vector3
	fireTravel             float32
	flames                 [2]fireFlame
}

type bombFlight struct {
	pos, velocity               rl.Vector3
	held, age, remainder, flash float32
	bounced                     bool
}

func (b bombFlight) scale() float32 { return .32 + .68*b.held/fireBallCharge }

type fireFlame struct {
	pos    rl.Vector3
	active bool
	flash  float32
}

type spellImpact struct {
	pos      rl.Vector3
	radius   float32
	strength int
	spell    mageSpell
}

func (s *scene) holdSpell(dt float32, press, release mageSpell) {
	c := &s.level.cast
	player := &s.level.duel
	gear := s.activeActor().gear()
	if gear == nil || gear.clipPrefix != "Mace" || s.activeActor() != s.actor || s.guarding || s.jumping ||
		(player.active || s.level.inStage()) && (player.playerHP <= 0 || player.playerWait > 0) ||
		s.level.waves != nil && s.level.waves.finished || s.level.tower != nil && s.level.tower.phase >= towerWon {
		c.charging = noSpell
		return
	}
	if press == fireBall && c.fireWait > 0 {
		press = noSpell
	}
	if press == magicBomb && c.bombWait > 0 {
		press = noSpell
	}
	if c.charging == noSpell && press != noSpell && c.flying == noSpell && c.flash == 0 && c.flames[0].flash == 0 && c.flames[1].flash == 0 {
		c.charging, c.held = press, 0
	} else if c.charging != noSpell {
		c.held = min(fireBallCharge, c.held+dt)
		if fireBallCharge-c.held < .00001 {
			c.held = fireBallCharge
		}
	}
	if c.charging == noSpell {
		return
	}
	s.facing = float32(s.yaw) * rl.Rad2deg
	if release != c.charging {
		return
	}
	c.charging = noSpell
	from, dir := s.shotRay()
	s.facing = facingDirection(dir)
	attack := attacking
	wait := float32(1)
	if release == magicBomb {
		c.bombs = append(c.bombs, bombFlight{pos: from, velocity: bombVelocity(dir, c.held), held: c.held})
		wait = .35 + .65*c.held/fireBallCharge
		c.bombWait = wait
		s.playerCue("bombshoot")
	} else {
		c.age, c.remainder, c.flying = 0, 0, fireBall
		_, distance := s.firstShotContact(from, dir, fireBallSpeed*spellLifetime)
		s.startFlames(c, rl.Vector3Add(from, rl.Vector3Scale(dir, distance)))
		c.fireWait = fireBallCooldown
		s.playerCue("fireballshoot")
		attack = castingFireBall
	}
	if player.active || s.level.inStage() {
		player.playerWait, player.playerAttack = wait, attack
	}
}

func (s *scene) staffTip() rl.Vector3 {
	g := s.actor
	if g.motion == nil || g.gear() == nil {
		return rl.Vector3Add(s.playerDrawPos(), up)
	}
	tip := rl.Vector3Transform(g.weaponTip[g.weaponSlot], g.weaponTransform(g.gear()))
	return rl.Vector3Add(s.playerDrawPos(), rl.Vector3RotateByAxisAngle(tip, up, s.poseFacing()*rl.Deg2rad))
}

func (s *scene) startFlames(c *mageCast, aim rl.Vector3) {
	c.fireStart = s.staffTip()
	// If the animation puts the staff through cover, launch on the near side.
	from, _ := s.shotRay()
	grip := rl.Vector3Subtract(c.fireStart, from)
	dir := rl.Vector3Normalize(grip)
	if wall := s.level.hitWithin(from, dir, rl.Vector3Length(grip)); wall.Hit {
		c.fireStart = rl.Vector3Add(from, rl.Vector3Scale(dir, max(0, wall.Distance-.015)))
	}
	path := rl.Vector3Subtract(aim, c.fireStart)
	c.fireTravel = rl.Vector3Length(path)
	c.velocity = rl.Vector3Scale(rl.Vector3Normalize(path), fireBallSpeed)
	c.pos = c.fireStart
	for i := range c.flames {
		c.flames[i] = fireFlame{pos: c.fireStart, active: true}
	}
}

func bombVelocity(dir rl.Vector3, charge float32) rl.Vector3 {
	v := rl.Vector3Scale(dir, 4+5*charge)
	v.Y += 4
	return v
}

func (s *scene) spellStep(dt float32) (impacts []spellImpact) {
	c := &s.level.cast
	c.fireWait = max(0, c.fireWait-dt)
	if c.fireWait < .00001 {
		c.fireWait = 0
	}
	c.flash = max(0, c.flash-dt)
	c.bombWait = max(0, c.bombWait-dt)
	if s.showHitboxes {
		defer func() {
			for _, hit := range impacts {
				s.traceContact(hit.pos, hit.pos, hit.radius)
			}
		}()
	}
	bombs := c.bombs[:0]
	for _, b := range c.bombs {
		if b.flash > 0 {
			b.flash = max(0, b.flash-dt)
			if b.flash == 0 {
				continue
			}
		} else {
			b.remainder += dt
			for b.remainder >= spellTick && b.age < spellLifetime {
				b.remainder -= spellTick
				bounced := b.bounced
				from := b.pos
				hit := s.flyBomb(&b, spellTick)
				s.traceContact(from, b.pos, 0)
				if hit {
					b.flash = flameFlashTime
					power := b.held / fireBallCharge
					strength := 4 + int((mageBlastDamage-4)*power*power+.5)
					impacts = append(impacts, spellImpact{b.pos, mageBlastRadius * b.scale(), strength, magicBomb})
					break
				}
				if b.bounced && !bounced {
					s.classCue("bombbound", soundSource{pos: b.pos})
				}
			}
			if b.age >= spellLifetime && b.flash == 0 {
				continue
			}
		}
		bombs = append(bombs, b)
	}
	c.bombs = bombs
	for i := range c.flames {
		c.flames[i].flash = max(0, c.flames[i].flash-dt)
	}
	if c.flying == noSpell {
		return impacts
	}
	c.remainder += dt
	for c.remainder >= spellTick && c.flying != noSpell {
		c.remainder -= spellTick
		impacts = s.advanceFlames(c, impacts)
	}
	return impacts
}

func (c *mageCast) flamePoint(index int, age float32) rl.Vector3 {
	dir := rl.Vector3Normalize(c.velocity)
	distance := min(c.fireTravel, age*fireBallSpeed)
	t := distance / max(.0001, c.fireTravel)
	spread := 4 * t * (1 - t) * min(2.5, c.fireTravel*.22)
	spread += t * (1 - c.held/fireBallCharge) * min(7, c.fireTravel*.22)
	if index == 0 {
		spread = -spread
	}
	side := rl.Vector3Normalize(rl.Vector3CrossProduct(dir, up))
	center := rl.Vector3Add(c.fireStart, rl.Vector3Scale(dir, distance))
	return rl.Vector3Add(center, rl.Vector3Scale(side, spread))
}

func (s *scene) advanceFlames(c *mageCast, impacts []spellImpact) []spellImpact {
	c.age += spellTick
	arrived := c.age*fireBallSpeed >= c.fireTravel
	charged := c.held >= fireBallCharge
	joined := 0
	for i := range c.flames {
		f := &c.flames[i]
		if !f.active {
			continue
		}
		next := c.flamePoint(i, c.age)
		delta := rl.Vector3Subtract(next, f.pos)
		dir := rl.Vector3Normalize(delta)
		length := rl.Vector3Length(delta)
		end := length
		wall := s.level.hitWithin(f.pos, dir, length)
		if wall.Hit {
			end = wall.Distance
		}
		hit := wall.Hit
		s.hostiles(func(e *encounter) {
			if d, ok := shotBodyDistance(e, f.pos, dir); ok && d < end {
				end, hit = d, true
			}
		})
		if hit && !(arrived && length-end < .005) {
			if c == &s.level.cast {
				s.traceContact(f.pos, rl.Vector3Add(f.pos, rl.Vector3Scale(dir, end)), 0)
			}
			// Stay on the incident side so a splash cannot cross the wall.
			f.pos = rl.Vector3Add(f.pos, rl.Vector3Scale(dir, max(0, end-.005)))
			if wall.Hit && end == wall.Distance {
				normal := wall.Normal
				if rl.Vector3DotProduct(normal, dir) > 0 {
					normal = rl.Vector3Negate(normal)
				}
				f.pos = rl.Vector3Add(wall.Point, rl.Vector3Scale(normal, .025))
			}
			f.active = false
			f.flash = flameFlashTime
			if charged {
				impacts = append(impacts, spellImpact{f.pos, 1.25, 16, fireBall})
			}
		} else {
			if c == &s.level.cast {
				s.traceContact(f.pos, next, 0)
			}
			f.pos = next
			joined++
		}
	}
	if joined == 2 {
		c.pos = rl.Vector3Lerp(c.flames[0].pos, c.flames[1].pos, .5)
	} else if joined == 1 {
		for _, f := range c.flames {
			if f.active {
				c.pos = f.pos
			}
		}
	}
	if arrived || joined == 0 {
		c.last, c.flying = fireBall, noSpell
		if charged && joined == 2 {
			c.flash = .28
			// A merged shot aimed at a wall bursts on its near face.
			from := rl.Vector3Subtract(c.pos, rl.Vector3Scale(rl.Vector3Normalize(c.velocity), .015))
			impacts = append(impacts, spellImpact{from, mageBlastRadius, mageBlastDamage, fireBall})
		} else {
			for i := range c.flames {
				f := &c.flames[i]
				if f.active {
					f.active, f.flash = false, flameFlashTime
					if charged {
						impacts = append(impacts, spellImpact{f.pos, 1.25, 16, fireBall})
					}
				}
			}
		}
	}
	return impacts
}

// Sweep the segment before advancing. Even a fast bolt must hit the
// first body or wall it crosses, including between two rendered frames.
func (s *scene) flyBomb(c *bombFlight, dt float32) bool {
	c.age += dt
	c.velocity.Y -= 14 * dt
	delta := rl.Vector3Scale(c.velocity, dt)
	dir := rl.Vector3Normalize(delta)
	step := rl.Vector3Length(delta)
	hit := s.level.hitWithin(c.pos, dir, step)
	end := step
	if hit.Hit {
		end = hit.Distance
	}
	bodyHit := false
	s.hostiles(func(e *encounter) {
		if dist, ok := shotBodyDistance(e, c.pos, dir); ok && dist < end {
			bodyHit, end = true, dist
		}
	})
	if bodyHit {
		c.pos = rl.Vector3Add(c.pos, rl.Vector3Scale(dir, end))
		return true
	}
	if hit.Hit {
		normal := hit.Normal
		if rl.Vector3DotProduct(normal, dir) > 0 {
			normal = rl.Vector3Negate(normal)
		}
		c.pos = rl.Vector3Add(hit.Point, rl.Vector3Scale(normal, .025))
		if !c.bounced && normal.Y > .5 && c.velocity.Y < 0 {
			c.velocity = rl.Vector3Scale(rl.Vector3Reflect(c.velocity, normal), .56)
			c.bounced = true
			return false
		}
	} else {
		c.pos = rl.Vector3Add(c.pos, delta)
		return false
	}
	return true
}

func (impact spellImpact) reaches(level *geometry, target *encounter) bool {
	for _, b := range target.bodyBoxes() {
		delta := rl.Vector3Subtract(b.nearest(impact.pos), impact.pos)
		d := rl.Vector3Length(delta)
		if d > impact.radius {
			continue
		}
		if d < .001 || !level.hitWithin(impact.pos, rl.Vector3Scale(delta, 1/d), d).Hit {
			return true
		}
	}
	return false
}

func (s *scene) spellDamage(impacts []spellImpact, target *encounter) (int, mageSpell) {
	damage := 0
	last := noSpell
	for _, impact := range impacts {
		if impact.reaches(s.level, target) {
			damage += s.combatClass().hitDamage(impact.strength, castingFireBall, target.foe())
			last = impact.spell
		}
	}
	return damage, last
}

func (s *scene) drawSpell(camera rl.Camera3D) {
	c := &s.level.cast
	fx := &s.level.combatFX
	if s.actor == nil || fx.ninjaBlastLeft == 0 && len(c.bombs) == 0 && c.charging == noSpell && c.flying == noSpell && c.flash == 0 && c.flames[0].flash == 0 && c.flames[1].flash == 0 {
		return
	}
	g := s.actor
	g.loadSpellTextures()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	defer rl.EnableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	defer rl.EndBlendMode()
	orb := func(pos rl.Vector3, size float32, tint rl.Color) {
		if tex := g.spellTextures[1]; tex.ID != 0 {
			rl.DrawBillboard(camera, tex, pos, size, tint)
		} else {
			rl.DrawSphere(pos, size*.23, tint)
		}
	}
	if c.charging != noSpell {
		p := s.staffTip()
		if c.charging == fireBall {
			orb(p, .30+.52*c.held/fireBallCharge, rl.White)
		} else {
			orb(p, .18+.52*c.held/fireBallCharge, rl.Violet)
		}
		return
	}
	burst := func(pos rl.Vector3, life, scale float32, fire bool) {
		t := 1 - life
		radius := mageBlastRadius * scale
		core := (1.1 + 2*t) * scale
		if fire {
			core += .75 * scale * life
			if s.lights != nil {
				rl.DrawBillboard(camera, s.lights.glowTexture(), pos, core*.85, rl.Fade(rl.NewColor(255, 240, 192, 255), .85*life))
			}
		}
		orb(pos, core, rl.Fade(rl.White, .52*life))
		if floor := s.level.hitWithin(pos, down, radius); floor.Hit {
			base := rl.Vector3Add(floor.Point, rl.NewVector3(0, .025, 0))
			r := radius * (.18 + .82*t)
			if fire && s.lights != nil {
				// The low, wide flash expands early enough to read against a wall.
				r = radius * (.38 + .62*(1-life*life))
				glow := s.lights.glowTexture()
				src := rl.NewRectangle(0, 0, float32(glow.Width), float32(glow.Height))
				wave := rl.Vector3Add(base, rl.Vector3Scale(up, .10*scale))
				rl.DrawBillboardRec(camera, glow, src, wave, rl.NewVector2(2.4*r, .72*scale), rl.Fade(rl.NewColor(255, 194, 98, 255), .9*life))
				rl.DrawBillboardRec(camera, glow, src, wave, rl.NewVector2(2*r, .32*scale), rl.Fade(rl.White, life))
			}
			rl.DrawCircle3D(base, r, rl.NewVector3(1, 0, 0), 90, rl.Fade(rl.Gold, .65*life))
		}
		for i := range 10 {
			a := float64(i) * 2 * math.Pi / 10
			d := rl.NewVector3(float32(math.Cos(a)), float32(i%3)*.28, float32(math.Sin(a)))
			p := rl.Vector3Add(pos, rl.Vector3Scale(d, radius*(.16+.84*t)))
			orb(p, (.8-.3*t)*scale, rl.Fade(rl.White, .75*life))
		}
	}
	if fx.ninjaBlastLeft > 0 {
		burst(fx.ninjaBlastPos, fx.ninjaBlastLeft/ninjaBlastLife, ninjaBlastRadius/mageBlastRadius, true)
	}
	for _, b := range c.bombs {
		scale := b.scale()
		if b.flash > 0 {
			burst(b.pos, b.flash/flameFlashTime, scale, false)
			continue
		}
		dir := rl.Vector3Normalize(b.velocity)
		tail := rl.Vector3Subtract(b.pos, rl.Vector3Scale(dir, .55*scale))
		rl.DrawCylinderEx(tail, b.pos, .025*scale, .12*scale, 8, rl.SkyBlue)
		rl.DrawSphere(b.pos, .17*scale, rl.Violet)
		if tex := g.spellTextures[0]; tex.ID != 0 {
			rl.DrawBillboard(camera, tex, b.pos, .5*scale, rl.White)
		}
	}
	if c.flash > 0 {
		scale := float32(1)
		if c.last == fireBall {
			scale = fireBurstScale
		}
		burst(c.pos, c.flash/.28, scale, c.last == fireBall)
		return
	}
	for _, f := range c.flames {
		if f.flash > 0 {
			burst(f.pos, f.flash/flameFlashTime, fireBurstScale/2, true)
		}
	}
	if c.flying == noSpell {
		return
	}
	for side, f := range c.flames {
		if !f.active {
			continue
		}
		for i := 3; i >= 0; i-- {
			tail := c.flamePoint(side, max(0, c.age-float32(i)*.013))
			power := .35 + .65*c.held/fireBallCharge
			orb(tail, (1.05-float32(i)*.19)*power, rl.Fade(rl.White, (1-float32(i)*.21)*power))
		}
	}
}

func (g *geometry) loadSpellTextures() {
	a := g.acquireArt()
	if a.spellsLoaded {
		return
	}
	f, pack, err := openPack(g.actorPack)
	if err != nil {
		a.spellsLoaded = true
		log.Print(err)
		return
	}
	defer f.Close()
	a.readSpells(pack)
}

func (g *combatArt) readSpells(pack *rkassets.XFS2) {
	if g.spellsLoaded {
		return
	}
	g.spellsLoaded = true
	var err error
	for i, name := range [chargeFireTexture]string{
		"magebomb/mageboom_main", "magefireball/fireball", "hiteffect/hit00", "smithboom/smithboom00",
		thunderTexture: "thunder/thunder", sparkTexture: "explosion/spark01", energyTexture: "weapons/flare01/flare",
	} {
		ref := "modelssv/effects/" + name + ".tex"
		img, err := pack.TextureImage(ref)
		if err != nil {
			log.Print(err)
			continue
		}
		size := img.Rect.Size()
		image := rl.NewImage(img.Pix, int32(size.X), int32(size.Y), 1, rl.UncompressedR8g8b8a8)
		g.spellTextures[i] = rl.LoadTextureFromImage(image)
		g.filter.apply(&g.spellTextures[i], "")
		if i >= thunderTexture {
			rl.SetTextureWrap(g.spellTextures[i], rl.WrapClamp)
		}
		localTextures.bind(&g.spellTextures[i], ref, true)
		runtime.KeepAlive(img)
	}
	g.spellTextures[chargeFireTexture], err = loadArmFire(pack)
	if err != nil {
		log.Printf("Carga sin fuego: %v", err)
	} else {
		localTextures.bind(&g.spellTextures[chargeFireTexture], armFireRef, false)
	}
}

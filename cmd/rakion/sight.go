package main

import (
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (s *scene) usingSight() bool {
	a := s.actor
	return s.mouseLook && s.onFloor && a != nil && a == s.activeActor() &&
		a.weaponSlot == 1 && a.gear() != nil && !a.changingWeapon() && s.canAttack()
}

// Chaos usually replaces both weapons. Ranged forms still project the
// centre ray from the character, with the same cover test as chaosFan.
func (s *scene) usingChaosSight() bool {
	if !s.mouseLook || !s.onFloor || s.level == nil || s.actor == nil || s.activeActor() == s.actor || !s.canAttack() {
		return false
	}
	id := s.actor.class.id
	return id == "battlebow" || id == "mage" || id == "ninja" && s.level.duel.chaos.charge > 0
}

type aimMarker struct {
	point  rl.Vector3
	locked bool
	wings  [2]rl.Vector3
	spread bool
	rain   bool
	grid   [9]rl.Vector3
}

func (s *scene) sightMarker() aimMarker {
	if s.usingChaosSight() {
		d := &s.level.duel
		id := s.actor.class.id
		if id == "mage" {
			if d.chaos.charge > 0 {
				p, slot := s.guidedAim()
				return aimMarker{point: p, locked: slot >= 0}
			}
			v := iceProjection{Yaw: float32(s.yaw) * rl.Rad2deg, Lines: iceLines}
			var end [iceLines]rl.Vector3
			for i := range end {
				line := s.level.iceLine(s.pos, v.angle(i), s.jumping)
				end[i] = rl.Vector3Add(line[iceSpikes-1], rl.Vector3{Y: .1})
			}
			return aimMarker{point: end[1], wings: [2]rl.Vector3{end[0], end[2]}, spread: true}
		}
		from, dir := s.shotRay()
		ray := func(dir rl.Vector3) rl.Vector3 {
			_, d := s.firstShotContact(from, dir, bowRange)
			return rl.Vector3Add(from, rl.Vector3Scale(dir, d))
		}
		m := aimMarker{point: ray(dir)}
		if d.chaos.charge > 0 {
			degrees := float32(10)
			if id == "ninja" {
				degrees = 16
			}
			m.spread = true
			for i := range m.wings {
				m.wings[i] = ray(rl.Vector3RotateByAxisAngle(dir, up, float32(2*i-1)*degrees*rl.Deg2rad))
			}
		}
		return m
	}
	if s.shurikenEquipped() && s.level.duel.chargeTime > 0 {
		return s.rainSight()
	}
	return aimMarker{point: s.normalSightPoint()}
}

func (s *scene) normalSightPoint() rl.Vector3 {
	if weapon := s.ballisticWeapon(); weapon != "" {
		shot := s.newBallisticFlight(weapon)
		for {
			if _, done := shot.tick(s); done {
				return shot.pos
			}
		}
	}
	from, dir := s.shotRay()
	if c := &s.level.cast; c.charging == magicBomb {
		// Show where releasing *now* would explode, including the bounce.
		preview := bombFlight{pos: from, velocity: bombVelocity(dir, c.held)}
		for preview.age < spellLifetime {
			if s.flyBomb(&preview, spellTick) {
				break
			}
		}
		return preview.pos
	}
	_, dist := s.firstShotContact(from, dir, s.shotRange())
	return rl.Vector3Add(from, rl.Vector3Scale(dir, dist))
}

func (s *scene) fireAimPoints(aim rl.Vector3) [2]rl.Vector3 {
	preview := mageCast{flying: fireBall, held: s.level.cast.held}
	s.startFlames(&preview, aim)
	for preview.flying != noSpell {
		s.advanceFlames(&preview, nil)
	}
	return [2]rl.Vector3{preview.flames[0].pos, preview.flames[1].pos}
}

func (s *scene) drawSight(camera rl.Camera3D, scale float32) {
	if (!s.usingSight() && !s.usingChaosSight()) || scale <= 0 {
		return
	}
	g := s.actor
	if !g.sightLoaded {
		g.sightLoaded = true
		f, pack, err := openPack(filepath.Join(filepath.Dir(g.actorPack), "TexturesSV.xfs"))
		if err == nil {
			const ref = "texturessv/ui/gameinterface/img_crosshair_pw.tex"
			img, err := pack.TextureImage(ref)
			if err == nil {
				g.sight = menuTexture(img)
				localTextures.bind(&g.sight, ref, false)
			}
			f.Close()
		}
	}
	marker := s.sightMarker()
	point := marker.point
	if rl.Vector3DotProduct(rl.Vector3Subtract(point, camera.Position), rl.Vector3Subtract(camera.Target, camera.Position)) <= 0 {
		return
	}
	p := s.projectView(point, camera)
	size := max(18, 32*scale)
	tint := rl.White
	q := s.level.duel.chaos.charge
	if q >= chaosChargeTime && marker.locked {
		tint = rl.NewColor(255, 68, 50, 255)
		rl.DrawCircleLinesV(p, .39*size, rl.Fade(rl.Black, .85))
		rl.DrawCircleLinesV(p, .36*size, tint)
	}
	if marker.rain {
		tint = rl.SkyBlue
		if s.level.duel.chargeTime+1e-6 >= rainCharge {
			tint = gold
		}
		for i, point := range marker.grid {
			if i == 4 || rl.Vector3DotProduct(rl.Vector3Subtract(point, camera.Position), rl.Vector3Subtract(camera.Target, camera.Position)) <= 0 {
				continue
			}
			tip := s.projectView(point, camera)
			rl.DrawCircleV(tip, max(3, 3.75*scale), rl.Fade(rl.Black, .85))
			rl.DrawCircleV(tip, max(2, 2.65*scale), tint)
		}
	}
	if marker.spread {
		for _, wing := range marker.wings {
			if rl.Vector3DotProduct(rl.Vector3Subtract(wing, camera.Position), rl.Vector3Subtract(camera.Target, camera.Position)) <= 0 {
				continue
			}
			tip := s.projectView(wing, camera)
			color := rl.SkyBlue
			if q >= chaosChargeTime {
				color = rl.Gold
			}
			rl.DrawCircleV(tip, max(3, 3.5*scale), rl.Fade(rl.Black, .78))
			rl.DrawCircleV(tip, max(2, 2.5*scale), color)
		}
	}
	if g.sight.ID != 0 {
		src := rl.NewRectangle(0, 0, float32(g.sight.Width), float32(g.sight.Height))
		// The bright intersection in img_crosshair_pw is pixel (15,10);
		// the lower spoke is longer. Center the intersection, not the tile.
		hotspot := rl.NewVector2(size*15.5/32, size*10.5/32)
		rl.DrawTexturePro(g.sight, src, rl.NewRectangle(p.X, p.Y, size, size), hotspot, 0, tint)
	} else {
		rl.DrawLineV(rl.NewVector2(p.X-size/3, p.Y), rl.NewVector2(p.X+size/3, p.Y), tint)
		rl.DrawLineV(rl.NewVector2(p.X, p.Y-size/3), rl.NewVector2(p.X, p.Y+size/3), tint)
	}
	c := &s.level.cast
	if c.charging == fireBall {
		for _, endpoint := range s.fireAimPoints(point) {
			if rl.Vector3DotProduct(rl.Vector3Subtract(endpoint, camera.Position), rl.Vector3Subtract(camera.Target, camera.Position)) <= 0 {
				continue
			}
			dot := s.projectView(endpoint, camera)
			r := max(2, 2.5*scale)
			rl.DrawCircleV(dot, r+1, rl.Fade(rl.Black, .8))
			rl.DrawCircleV(dot, r, rl.Gold)
		}
	}
	d := &s.level.duel
	if s.shurikenEquipped() && !marker.rain {
		w, h := size*.25, max(3, size*.12)
		start := p.X - (w+2)*shurikenCapacity/2
		for i := range shurikenCapacity {
			box := rl.NewRectangle(start+float32(i)*(w+2), p.Y+size*.58, w, h)
			rl.DrawRectangleRec(box, rl.Fade(rl.Black, .8))
			if i < shurikenCapacity-d.shurikenUsed {
				rl.DrawRectangleRec(box, rl.NewColor(205, 198, 255, 230))
			} else if d.shurikenUsed == shurikenCapacity {
				box.Width *= 1 - d.shurikenRefill/shurikenReload
				rl.DrawRectangleRec(box, rl.Fade(rl.SkyBlue, .9))
			}
		}
	}
	bow := g.gear().clipPrefix == "Bow" && d.bowDrawn
	cooling := g.gear().clipPrefix == "Mace" && c.charging == noSpell && c.fireWait > 0
	if c.charging != noSpell || bow || cooling || q > 0 || marker.rain {
		charge := c.held / fireBallCharge
		tint := rl.SkyBlue
		if cooling {
			charge = c.fireWait / fireBallCooldown
			tint = rl.Orange
		}
		if bow {
			charge = d.bowHeld / bowDrawTime
		}
		if marker.rain {
			charge = min(1, (s.level.duel.chargeTime+1e-6)/rainCharge)
			if charge >= 1 {
				tint = gold
			}
		}
		if q > 0 {
			charge = min(1, q/chaosChargeTime)
			if charge >= 1 {
				tint = rl.Gold
			}
		}
		w, h := size*2, max(4, 6*scale)
		x, y := p.X-w/2, p.Y+size*.55
		rl.DrawRectangleRec(rl.NewRectangle(x-1, y-1, w+2, h+2), rl.Fade(rl.Black, .85))
		rl.DrawRectangleRec(rl.NewRectangle(x, y, w, h), rl.DarkBlue)
		fill := w * charge
		rl.DrawRectangleRec(rl.NewRectangle(x, y, fill, h), tint)
		if !cooling && charge >= 1 {
			rl.DrawRectangleRec(rl.NewRectangle(x+w-2, y-1, 2, h+2), rl.White)
		}
	}
}

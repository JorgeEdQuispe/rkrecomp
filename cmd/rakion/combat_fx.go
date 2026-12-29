package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type combatEffects struct {
	grip                            gripIce
	prayerFloor                     *runeFloor
	damage                          damageFeed
	heals                           []healFlash
	confirmed                       []confirmedContact
	debugTraces                     []debugTrace
	contactSample                   combatSample
	ballistics                      []ballisticFlight
	shots                           []linearShot
	fadingTrails                    []projectileTrail
	spent                           []spentWeapon
	chaosTraces                     []chaosTrace
	traceLeft, ringLeft, ringRadius float32
	ringCenter                      rl.Vector3
	ringTint                        rl.Color
	contacts                        []contactFlash
	ninjaBlastPos                   rl.Vector3
	ninjaBlastLeft                  float32
	tornadoPos                      rl.Vector3
	tornadoFoot                     rl.Vector3 // planted staff point, retained while the wall is standing
	tornadoLeft                     float32
	ground                          rl.Vector3
	groundLeft                      float32
	groundMove                      movementState
	ice                             iceProjection
	fire                            guidedFire
	trail                           [32]trailEdge
	edges                           int
	trailMove                       movementState
	trailTime                       float64
	trailPos                        rl.Vector3
	weapon                          weaponEffects
}

type contactFlash struct {
	point   rl.Vector3
	part    contactBox
	left    float32
	blocked bool
}

type linearShot struct {
	from, to       rl.Vector3
	normal         rl.Vector3
	left, duration float32
	weapon         string
}

type trailEdge struct {
	inner, outer rl.Vector3
	weaponPose   rl.Matrix
	age          float32
}

const swingTrailLife = .17
const contactFlashLife = .24
const ninjaBlastLife = .32
const ninjaBlastRadius = 2.8 // local radius, matching the ninja's Chaos burst
const tornadoRadius = 4

func (c *playerClass) auraColor() rl.Color {
	if c == nil {
		return rl.White
	}
	t := c.chaosTint
	return rl.NewColor(uint8(t[0]*255), uint8(t[1]*255), uint8(t[2]*255), 255)
}

// Sample the previous 30 ms of flight, including the rotation at each
// sample. Keep the leading model sharp so the player can identify it.
func (s *scene) drawFlyingWeapon(model rl.Model, weapon string, pos, velocity rl.Vector3, age float32) {
	if model.MeshCount == 0 {
		return
	}
	scale := float32(1)
	if weapon == "Shuriken" {
		scale = 1.5 // the original throwing star is only 14 cm across
	}
	size := rl.NewVector3(scale, scale, scale)
	rl.DrawRenderBatchActive()
	samples := 3
	if weapon == "Axe" {
		samples = 0 // the ribbon already traces its path; keep one solid rotating blade
	}
	for sample := samples; sample >= 0; sample-- {
		lag := float32(sample) * .01
		if lag > age {
			continue
		}
		p := rl.Vector3Subtract(pos, rl.Vector3Scale(velocity, lag))
		v := velocity
		if weapon == "Axe" || weapon == "Bow" {
			p.Y -= .5 * flightGravity * lag * lag
			v.Y += flightGravity * lag
		}
		dir := rl.Vector3Normalize(v)
		pitch := float32(math.Asin(float64(max(-1, min(1, dir.Y)))))
		model.Transform = rl.MatrixRotateX(pitch)
		switch weapon {
		case "Shuriken":
			spin := rl.MatrixRotateY((age - lag) * 10 * math.Pi)
			model.Transform = rl.MatrixMultiply(spin, model.Transform)
		case "Axe":
			model.Transform = axeRotation(s.actor.axePivot, age-lag, pitch)
		case "Bow", "Dagger":
			// The simulated point is the tip, not the nock or pommel.
			tip := s.actor.projectileBite
			model.Transform = rl.MatrixMultiply(rl.MatrixTranslate(-tip.X, -tip.Y, -tip.Z), model.Transform)
		}
		tint := rl.White
		opacity := float32(1)
		if sample > 0 {
			opacity = .12 * float32(4-sample)
			rl.DisableDepthMask()
		} else {
			rl.EnableDepthMask()
		}
		if s.lights != nil {
			// Fade after the material's alpha test (the shuriken is a cutout).
			s.lights.scalar(s.lights.projectileFade, 1-opacity)
		} else {
			tint = rl.Fade(tint, opacity)
		}
		drawBM(model, p, up, facingDirection(dir), size, tint)
	}
}

// Both edges follow the animated attachment, so a miss leaves a short
// ribbon on the weapon without producing an impact on an invisible target.
func (s *scene) sampleSwingTrail(a *geometry, move movementState, dt float32) {
	f := &s.level.combatFX
	s.sampleWeaponEffects(a, dt)
	if !(isCombo(move) || move == jumpStrike || move == drawingStrike || move == chargedStrike || move == projection || move == guardSpecial || move == riseAttack && a.class.id != "ninja") || a.gear() == nil || a.weapons[a.weaponSlot].MeshCount == 0 || a.weaponTip[a.weaponSlot] == (rl.Vector3{}) {
		f.edges = 0
		return
	}
	if move == guardSpecial || move == riseAttack || isCombo(move) && s.groundedSwing() {
		if flag, ok := a.motion.play.BonePose("BLADE_Flag"); ok && flag[1][3] <= 0 {
			f.edges = 0
			return
		}
	}
	pos, facing, now := s.playerDrawPos(), s.poseFacing(), a.motion.time
	if move == drawingStrike || move != f.trailMove || dt > .12 || now < f.trailTime || rl.Vector3DistanceSqr(pos, f.trailPos) > 4 {
		f.edges = 0
	}
	n := 0
	for _, previous := range f.trail[:f.edges] {
		previous.age += dt
		if previous.age < swingTrailLife {
			f.trail[n] = previous
			n++
		}
	}
	f.edges = n
	outer := a.weaponTip[a.weaponSlot]
	inner := rl.Vector3Scale(outer, .20)
	if a.weaponSlot == 0 && len(a.maul.vertices) > 0 {
		inner, outer = a.maul.inner, a.maul.outer
	}
	hand, ok := a.weaponPose(a.weaponSlot)
	if !ok {
		f.edges = 0
		return
	}
	mat := rl.MatrixMultiply(affineMatrix(hand), placedModel(a.model.Transform, pos, facing))
	if f.edges == len(f.trail) {
		copy(f.trail[:], f.trail[1:])
		f.edges--
	}
	f.trail[f.edges] = trailEdge{inner: rl.Vector3Transform(inner, mat), outer: rl.Vector3Transform(outer, mat), weaponPose: mat}
	f.edges++
	f.trailMove, f.trailTime, f.trailPos = move, now, pos
}

// A cubic with a shared tangent on either side of each sample. Limiting
// each handle to its own segment avoids loops as the weapon slows to rest.
func swingCurve(prev, a, b, next rl.Vector3, t float32) rl.Vector3 {
	chord := rl.Vector3Subtract(b, a)
	length := rl.Vector3Length(chord)
	unit := rl.Vector3Normalize(chord)
	tangent := func(neighbor rl.Vector3) rl.Vector3 {
		return rl.Vector3Scale(rl.Vector3Normalize(rl.Vector3Add(unit, rl.Vector3Normalize(neighbor))), length)
	}
	left := tangent(rl.Vector3Subtract(a, prev))
	right := tangent(rl.Vector3Subtract(next, b))
	p := rl.Vector3Lerp(a, b, t*t*(3-2*t))
	p = rl.Vector3Add(p, rl.Vector3Scale(left, t*(1-t)*(1-t)))
	return rl.Vector3Subtract(p, rl.Vector3Scale(right, t*t*(1-t)))
}

func (f *combatEffects) drawSwingTrail(tint rl.Color) {
	if f.edges < 2 {
		return
	}
	const maxSteps = 24
	var points [1 + (len(f.trail)-1)*maxSteps]ribbonPoint
	count := 0
	for i := 0; i < f.edges-1; i++ {
		prev, a := f.trail[max(0, i-1)], f.trail[i]
		b, next := f.trail[i+1], f.trail[min(i+2, f.edges-1)]
		length := max(rl.Vector3Distance(a.outer, b.outer), rl.Vector3Distance(a.inner, b.inner))
		steps := min(maxSteps, max(1, int(math.Ceil(float64(length)/.06))))
		for j := range steps {
			t := float32(j) / float32(steps)
			inner := swingCurve(prev.inner, a.inner, b.inner, next.inner, t)
			outer := swingCurve(prev.outer, a.outer, b.outer, next.outer, t)
			center := rl.Vector3Lerp(inner, outer, .5)
			points[count] = ribbonPoint{center, rl.Vector3Subtract(outer, center), 1 - (a.age+(b.age-a.age)*t)/swingTrailLife}
			count++
		}
	}
	head := f.trail[f.edges-1]
	center := rl.Vector3Lerp(head.inner, head.outer, .5)
	points[count] = ribbonPoint{center, rl.Vector3Subtract(head.outer, center), 1}
	count++
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	drawTrailRibbon(points[:count], 1, tint)
	rl.BeginBlendMode(rl.BlendAdditive)
	for i := range count {
		// Concentrate the hot edge near the weapon tip, not the grip.
		points[i].center = rl.Vector3Add(points[i].center, rl.Vector3Scale(points[i].edge, .76))
	}
	drawTrailRibbon(points[:count], .32, tint)
	drawTrailRibbon(points[:count], .09, rl.White)
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

func (s *scene) weaponBurning() bool {
	f := &s.level.combatFX
	if f.edges == 0 || !s.normalPrimaryEquipped() {
		return false
	}
	d := &s.level.duel
	if f.trailMove == drawingStrike {
		return d.chargeTime >= chargeHoldDelay
	}
	if d.playerWait <= 0 || d.playerAttack != f.trailMove || (f.trailMove != chargedStrike && !s.actor.class.basicKnockdown(f.trailMove)) {
		return false
	}
	// The attack pose continues during recovery. Keep the fire across a
	// multi-cut swing, but extinguish it when its final contact window closes.
	if w := d.blade; w != nil && w.move == f.trailMove {
		for w.next != nil {
			w = w.next
		}
		return w.duration-d.playerWait*w.rate < w.close
	}
	return d.playerWait > d.impactAt // single impact, including the maul's ground strike
}

func (s *scene) weaponFirePower() float32 {
	if s.level == nil || !s.weaponBurning() {
		return 0
	}
	if s.level.combatFX.trailMove == drawingStrike {
		held := s.level.duel.chargeTime - chargeHoldDelay
		return .6 + .4*min(1, held/max(.001, s.actor.motion.play.ClipTime("Swing_Draw")))
	}
	return 1
}

// Integrate the bright part of the swept ribbon, not the number of poses
// in it. A stationary blade has no visible arc and emits no trail light.
func (f *combatEffects) swingLight() (rl.Vector3, float32) {
	var center rl.Vector3
	var length float32
	for i := 1; i < f.edges; i++ {
		a, b := f.trail[i-1], f.trail[i]
		p := rl.Vector3Lerp(a.inner, a.outer, .78)
		q := rl.Vector3Lerp(b.inner, b.outer, .78)
		weight := rl.Vector3Distance(p, q) * max(0, 1-(a.age+b.age)/(2*swingTrailLife))
		center = rl.Vector3Add(center, rl.Vector3Scale(rl.Vector3Lerp(p, q, .5), weight))
		length += weight
	}
	if length < .01 {
		return rl.Vector3{}, 0
	}
	return rl.Vector3Scale(center, 1/length), min(1, length)
}

func (s *scene) drawWeaponFire(camera rl.Camera3D, tint rl.Color, power float32) {
	if power <= 0 {
		return
	}
	f := &s.level.combatFX
	s.actor.loadSpellTextures()
	flame := s.actor.spellTextures[chargeFireTexture]
	frame := int(s.activeActor().motion.time / .06)
	size := .35 * power
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	head := f.trail[f.edges-1]
	sites := s.actor.flameSites
	if s.lights != nil {
		glow := s.lights.glowTexture()
		for j := 0; j < len(sites); j += 3 {
			at := rl.Vector3Transform(sites[j], head.weaponPose)
			rl.DrawBillboard(camera, glow, at, size*1.2, rl.Fade(tint, .32*power))
		}
	}
	rl.EndBlendMode()
	// Keep the brightest flames on the moving weapon. The trailing poses
	// leave fewer and fainter tongues of fire on the same arc as the ribbon.
	previous := head
	for i := f.edges - 1; i >= 0; i-- {
		edge := f.trail[i]
		life := 1 - edge.age/.11
		if life <= 0 {
			break
		}
		trailing := i < f.edges-1
		if trailing && (edge.age-previous.age < .026 || rl.Vector3DistanceSqr(edge.outer, previous.outer) < .14*.14) {
			continue
		}
		previous = edge
		height := size * (.45 + .55*life)
		opacity := float32(.325)
		if trailing {
			opacity = .225 * life
		}
		for j, site := range sites {
			if trailing && j%3 != 0 {
				continue
			}
			at := rl.Vector3Transform(site, edge.weaponPose)
			at.Y += .22 * height
			drawFireFrame(camera, flame, at, rl.NewVector2(.76*height, height), max(0, frame+j*7-int(edge.age/.06)), rl.Fade(rl.NewColor(255, 220, 158, 255), opacity))
		}
	}
	rl.DrawRenderBatchActive()
	// Light the roots of the flames without washing out the steel or making
	// the faded part of the ribbon as bright as the weapon itself.
	rl.BeginBlendMode(rl.BlendAdditive)
	for j, site := range sites {
		at := rl.Vector3Transform(site, head.weaponPose)
		at.Y += .22 * size
		drawFireFrame(camera, flame, at, rl.NewVector2(.76*size, size), frame+j*7, rl.Fade(rl.White, .36))
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

func (s *scene) stepCombatFX(dt float32) {
	d := &s.level.duel
	d.hurtLeft = max(0, d.hurtLeft-dt)
	for i := range s.level.blessings.lights {
		s.level.blessings.lights[i].age += float64(dt)
	}
	f := &s.level.combatFX
	f.damage.advance(dt)
	activeHeals := f.heals[:0]
	for _, h := range f.heals {
		h.left -= dt
		if h.left > 0 {
			activeHeals = append(activeHeals, h)
		}
	}
	f.heals = activeHeals
	f.ninjaBlastLeft = max(0, f.ninjaBlastLeft-dt)
	f.tornadoLeft = max(0, f.tornadoLeft-dt)
	f.contactSample.left = max(0, f.contactSample.left-dt)
	active := f.debugTraces[:0]
	for _, t := range f.debugTraces {
		t.left -= dt
		if t.left > 0 {
			active = append(active, t)
		}
	}
	f.debugTraces = active
	confirmed := f.confirmed[:0]
	for _, c := range f.confirmed {
		c.left -= dt
		if c.left > 0 {
			confirmed = append(confirmed, c)
		}
	}
	f.confirmed = confirmed
	trails := f.fadingTrails[:0]
	spent := f.spent[:0]
	for _, item := range f.spent {
		if item.step(s.level, dt) {
			spent = append(spent, item)
		}
	}
	f.spent = spent
	for _, trail := range f.fadingTrails {
		trail.after += dt
		if trail.after < trailAfterImpact {
			trails = append(trails, trail)
		}
	}
	f.fadingTrails = trails
	f.traceLeft = max(0, f.traceLeft-dt)
	if f.traceLeft == 0 {
		f.chaosTraces = f.chaosTraces[:0]
	}
	f.ringLeft = max(0, f.ringLeft-dt)
	shots := f.shots[:0]
	for _, shot := range f.shots {
		shot.left -= dt
		if shot.left > 0 {
			shots = append(shots, shot)
		} else if shot.hasModel(s.actor) {
			f.finishProjectile(shot.trail(), shot.normal)
		}
	}
	f.shots = shots
	contacts := f.contacts[:0]
	for _, c := range f.contacts {
		c.left -= dt
		if c.left > 0 {
			contacts = append(contacts, c)
		}
	}
	f.contacts = contacts
	f.groundLeft = max(0, f.groundLeft-dt)
}

func (shot linearShot) hasModel(a *geometry) bool {
	return a != nil && a.projectile.MeshCount > 0 && a.class.gear[1].clipPrefix == shot.weapon
}

func (shot linearShot) trail() projectileTrail {
	age := shot.duration - max(0, shot.left)
	return projectileTrail{
		weapon: shot.weapon, age: age, after: max(0, -shot.left),
		pos:      rl.Vector3Lerp(shot.from, shot.to, age/shot.duration),
		velocity: rl.Vector3Scale(rl.Vector3Subtract(shot.to, shot.from), 1/shot.duration),
	}
}

func (f *combatEffects) chaosRing(pos rl.Vector3, radius float32, tint rl.Color) {
	f.ringCenter, f.ringRadius, f.ringTint, f.ringLeft = pos, radius, tint, .4
}

func (s *scene) contactFX(pos rl.Vector3, blocked bool) {
	s.contactAt(rl.Vector3Add(pos, up), blocked)
}

func (s *scene) contactAt(point rl.Vector3, blocked bool) {
	s.emitContact(contactFlash{point: point, blocked: blocked})
}

func (s *scene) emitContact(c contactFlash) {
	if s.level == nil {
		return
	}
	s.level.combatFX.addContactFlash(c)
	if c.blocked {
		s.effects.playAt("action/hit_guard01", c.point)
	} else {
		s.effects.playAt("action/hit02", c.point)
	}
}

func (f *combatEffects) addContactFlash(c contactFlash) {
	c.left = contactFlashLife
	f.contacts = append(f.contacts, c)
}

func (s *scene) emitHammer(origin rl.Vector3) {
	f := &s.level.combatFX
	f.groundMove, f.ground, f.groundLeft = chargedStrike, origin, hammerLife
	s.effects.playAt("action/hit_ground", origin)
}

// Keep the white spokes facing the camera, including from above. The halo
// carries the class colour; the narrow points keep the contact easy to locate.
func drawContactStar(camera rl.Camera3D, point rl.Vector3, size, strength float32) {
	view := rl.Vector3Normalize(rl.Vector3Subtract(camera.Position, camera.Target))
	side := rl.Vector3Normalize(rl.Vector3CrossProduct(camera.Up, view))
	vertical := rl.Vector3CrossProduct(view, side)
	rl.Begin(rl.Triangles)
	for i := range 6 {
		angle := .32 + float64(i)*math.Pi/3
		x, y := float32(math.Cos(angle)), float32(math.Sin(angle))
		along := rl.Vector3Add(rl.Vector3Scale(side, x), rl.Vector3Scale(vertical, y))
		across := rl.Vector3Scale(rl.Vector3Subtract(rl.Vector3Scale(vertical, x), rl.Vector3Scale(side, y)), .075*size)
		length := size * [3]float32{1, .73, .55}[i%3]
		tip := rl.Vector3Add(point, rl.Vector3Scale(along, length))
		a, b := rl.Vector3Subtract(point, across), rl.Vector3Add(point, across)
		rl.Color4ub(255, 255, 250, uint8(255*strength))
		rl.Vertex3f(a.X, a.Y, a.Z)
		rl.Color4ub(255, 255, 250, 0)
		rl.Vertex3f(tip.X, tip.Y, tip.Z)
		rl.Color4ub(255, 255, 250, uint8(255*strength))
		rl.Vertex3f(b.X, b.Y, b.Z)
	}
	rl.End()
}

// Rendering and repulsion share the centre and radius from the staff plant.
func (s *scene) formingTornado() (center rl.Vector3, radius, age float32) {
	d := &s.level.duel
	if d.playerAttack != guardSpecial || d.playerWait <= d.impactAt || !s.normalPrimaryEquipped() || s.actor.class.id != "mage" {
		return
	}
	remaining := (d.playerWait - d.impactAt) * s.combatClass().meleeRate()
	age = tornadoCastTime - tornadoPlantTime - remaining
	if age < 0 {
		return
	}
	growth := tornadoFront(age) / tornadoRadius
	center = rl.Vector3Lerp(d.tornadoSeed, s.pos, growth)
	radius = tornadoRadius * growth
	return
}

// Distance travelled by wind emitted at the staff, in animation seconds.
func tornadoFront(travel float32) float32 {
	t := max(0, min(1, travel/(tornadoCastTime-tornadoPlantTime)))
	return .32*min(1, t*8) + (tornadoRadius-.32)*t*t*(3-2*t)
}

func drawTornado(foot, wall rl.Vector3, age, opacity float32) {
	const rise = tornadoCastTime - tornadoPlantTime
	const interval = .15
	const lifetime = rise + .3
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	// Each gust has a birth time and a finite tail. Older wind is already
	// high and wide when the next wisp is still curling off the staff.
	last := int(age / interval)
	for gust := max(0, int((age-lifetime-.65)/interval)); gust <= last; gust++ {
		head := age - float32(gust)*interval
		tail := max(0, head-(.54+.055*float32(gust%3)))
		end := min(head, lifetime)
		if end <= tail {
			continue
		}
		const segments = 48
		var glow, core [2 * (segments + 1)]rl.Vector3
		for i := 0; i <= segments; i++ {
			fraction := float32(i) / segments
			travel := tail + (end-tail)*fraction
			t := travel / rise
			reach := tornadoFront(travel)
			angle := float64(gust)*2.4 + float64(age)*2.2 + float64(t)*(10.8+.45*float64(gust%3))
			sin, cos := math.Sincos(angle)
			out := rl.NewVector3(float32(cos), 0, float32(sin))
			axis := rl.Vector3Lerp(foot, wall, reach/tornadoRadius)
			pos := rl.Vector3Add(axis, rl.Vector3Scale(out, reach))
			pos.Y += .025 + (2.65+.17*float32(gust%4))*t
			taper := min(1, fraction*7, (1-fraction)*9, (lifetime-travel)*6)
			width := (.016 + .026*min(1, t)) * taper
			edge := rl.Vector3Scale(rl.Vector3Add(out, up), width)
			glow[2*i], glow[2*i+1] = rl.Vector3Subtract(pos, edge), rl.Vector3Add(pos, edge)
			edge = rl.Vector3Scale(edge, .32)
			core[2*i], core[2*i+1] = rl.Vector3Subtract(pos, edge), rl.Vector3Add(pos, edge)
		}
		rl.DrawTriangleStrip3D(glow[:], rl.Fade(rl.NewColor(255, 153, 35, 255), .64*opacity))
		rl.BeginBlendMode(rl.BlendAdditive)
		rl.DrawTriangleStrip3D(core[:], rl.Fade(rl.NewColor(255, 240, 191, 255), opacity))
		rl.EndBlendMode()
	}
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

func (s *scene) drawCombatFX(camera rl.Camera3D, weaponPower float32) {
	f := &s.level.combatFX
	if s.actor == nil {
		return
	}
	tint := s.actor.class.auraColor()
	for _, h := range f.heals {
		pos := s.playerDrawPos()
		height := max(1.2, s.activeActor().bounds.Max.Y-s.activeActor().bounds.Min.Y)
		if h.target != healingPlayer {
			m := s.level.waves
			if m == nil || h.target >= len(m.enemies) {
				continue
			}
			c := &m.enemies[h.target]
			if !c.friendly || c.enemyHP <= 0 {
				continue
			}
			pos, height = c.pos, c.foe().height
		}
		if h.gain > 0 {
			if e := s.actor.effect(healRays); e != nil {
				t := 1 - h.left/healFlashLife
				drawLuminous(func() {
					center := rl.Vector3Add(pos, rl.Vector3{Y: height * .53})
					e.draw(effectTransform(center, 0, min(.92, height*.29)), 0, t*e.skin.Duration(), rl.Fade(healMint, .66*min(1, (1-t)*4)))
				})
			}
		}
		h.draw(camera, s.lights, pos, height)
	}
	s.drawBlessings(camera)
	s.drawCellAttacks(camera)
	for _, item := range f.spent {
		item.draw(s)
	}
	for _, shot := range f.ballistics {
		if s.actor.class != nil && s.actor.class.gear[1].clipPrefix == shot.weapon {
			s.drawFlyingWeapon(s.actor.projectile, shot.weapon, shot.pos, shot.velocity, shot.age)
		}
		shot.trail().draw(camera, s.lights, tint)
	}
	for _, trail := range f.fadingTrails {
		trail.draw(camera, s.lights, tint)
	}
	s.drawChaosEffects()
	s.drawGripIce()
	s.drawChaosFire(camera)
	if _, radius, age := s.formingTornado(); radius > 0 {
		drawTornado(s.level.duel.tornadoSeed, s.pos, age, 1)
	}
	if f.tornadoLeft > 0 {
		age := float32(tornadoCastTime-tornadoPlantTime) + tornadoWallTime - f.tornadoLeft
		drawTornado(f.tornadoFoot, f.tornadoPos, age, min(1, f.tornadoLeft*4))
	}
	for _, trace := range f.chaosTraces {
		t := 1 - f.traceLeft/.15
		p := rl.Vector3Lerp(trace.start, trace.end, t)
		tip := rl.Vector3Lerp(trace.start, trace.end, min(1, t+.16))
		if rl.Vector3DistanceSqr(p, tip) > .0001 {
			rl.DrawCylinderEx(p, tip, .035, .015, 6, trace.color)
		}
	}
	f.drawSwingTrail(tint)
	s.drawWeaponFire(camera, tint, weaponPower)
	s.drawWeaponEffects(camera, weaponPower)
	for _, shot := range f.shots {
		trail := shot.trail()
		if shot.hasModel(s.actor) {
			s.drawFlyingWeapon(s.actor.projectile, shot.weapon, trail.pos, trail.velocity, trail.age)
			trail.draw(camera, s.lights, tint)
		} else {
			tip := rl.Vector3Lerp(shot.from, shot.to, min(1, trail.age/shot.duration+.12))
			if rl.Vector3DistanceSqr(trail.pos, tip) > .0001 {
				rl.DrawCylinderEx(trail.pos, tip, .018, .035, 5, rl.NewColor(255, 228, 164, 230))
			}
		}
	}
	s.drawContactFlashes(camera, tint, f.contacts)
	if f.groundLeft <= 0 {
		return
	}
	if f.groundMove == projection {
		s.drawIce()
		return
	}
	age := float32(hammerLife) - f.groundLeft
	s.drawHammerBurst(f.ground, 3.5, age, false)
	if age >= .50 {
		return
	}
	s.actor.loadSpellTextures()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	t := age / .5
	if f.groundMove == chargedStrike {
		center := rl.Vector3Add(f.ground, rl.NewVector3(0, .08, 0))
		var ring [97]ribbonPoint
		radius := .2 + 3.3*t
		for i := range ring {
			angle := 2 * math.Pi * float64(i) / float64(len(ring)-1)
			dir := rl.NewVector3(float32(math.Cos(angle)), 0, float32(math.Sin(angle)))
			ring[i] = ribbonPoint{rl.Vector3Add(center, rl.Vector3Scale(dir, radius)), rl.Vector3Scale(dir, .06+.15*t), 1 - t}
		}
		rl.DisableBackfaceCulling()
		drawTrailRibbon(ring[:], 1, tint)
		drawTrailRibbon(ring[:], .25, rl.White)
		rl.DrawRenderBatchActive()
		rl.EnableBackfaceCulling()
		if tex := s.actor.spellTextures[3]; tex.ID != 0 {
			rl.DrawBillboard(camera, tex, center, 1+2*t, rl.Fade(rl.White, 1-t))
		}
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

func (s *scene) drawContactFlashes(camera rl.Camera3D, tint rl.Color, flashes []contactFlash) {
	if len(flashes) == 0 {
		return
	}
	s.actor.loadSpellTextures()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	for _, c := range flashes {
		point, shade := c.point, tint
		if c.blocked {
			shade = rl.SkyBlue
		}
		if c.part.half[0] > 0 {
			ray := rl.Vector3Subtract(point, camera.Position)
			dir := rl.Vector3Normalize(ray)
			if dist, ok := c.part.ray(camera.Position, dir, rl.Vector3Length(ray)); ok {
				point = rl.Vector3Add(camera.Position, rl.Vector3Scale(dir, max(0, dist-.035)))
			}
		}
		life := c.left / contactFlashLife
		brightness := min(1, 1.6*life)
		size := .9 + .45*(1-life)
		if c.blocked {
			size *= .72
		}
		if s.lights != nil {
			glow := s.lights.glowTexture()
			rl.DrawBillboard(camera, glow, point, 2.25*size, rl.Fade(shade, brightness))
			rl.DrawBillboard(camera, glow, point, .65*size, rl.Fade(rl.White, brightness))
		}
		if tex := s.actor.spellTextures[2]; tex.ID != 0 {
			rl.DrawBillboard(camera, tex, point, 1.5*size, rl.Fade(rl.White, brightness))
		}
		drawContactStar(camera, point, size, brightness)
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

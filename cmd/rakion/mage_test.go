package main

import (
	"image/color"
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestFireBallChargeAndImpact(t *testing.T) {
	s := scene{
		actor: &geometry{class: &classes[0], weaponSlot: 1, integratedWeapon: true},
		level: &geometry{collisionMeshes: []collisionMesh{}},
	}
	state := standing
	d := &s.level.duel
	d.active, d.playerHP, d.enemyHP, d.stationary = true, 100, 100, true
	d.pos = rl.NewVector3(0, 0, -8)
	s.holdSpell(0, fireBall, noSpell)
	s.holdSpell(1.99, noSpell, fireBall)
	if s.level.cast.flying != fireBall {
		t.Fatal("early release should show both flames in flight")
	}
	for range 45 {
		s.fight(.05, &state, false, false)
	}
	if d.enemyHP != 100 || s.level.cast.flash != 0 || s.level.cast.flying != noSpell {
		t.Fatal("an incomplete charge must fizzle without damaging the target", d.enemyHP)
	}
	s.holdSpell(0, magicBomb, noSpell)
	if s.level.cast.charging != magicBomb {
		t.Fatal("Fire Ball cooldown blocked Magic Bomb")
	}
	s.level.cast.charging = noSpell
	for range 15 {
		s.holdSpell(0, fireBall, noSpell)
		if s.level.cast.charging != noSpell {
			t.Fatal("repeated presses bypassed Fire Ball cooldown")
		}
		s.fight(.05, &state, false, false)
	}
	s.holdSpell(0, fireBall, noSpell)
	s.holdSpell(2, noSpell, fireBall)
	if d.enemyHP != 100 || s.level.cast.flying != fireBall || d.playerAttack != castingFireBall {
		t.Fatal("releasing Fire Ball should launch it without instant damage")
	}
	for range 45 {
		s.fight(.05, &state, false, false)
	}
	if d.enemyHP != 53 || s.level.cast.flying != noSpell || s.level.cast.fireWait <= 0 {
		t.Fatal("expected one projectile impact", d.enemyHP)
	}
}

func TestFireBallAimPoints(t *testing.T) {
	s := scene{actor: &geometry{class: &classes[0], weaponSlot: 1, integratedWeapon: true},
		level: &geometry{collisionMeshes: []collisionMesh{}}}
	previous := float32(100)
	for _, held := range []float32{0, .5, 1, 1.5, 2} {
		s.level.cast = mageCast{}
		s.holdSpell(0, fireBall, noSpell)
		s.holdSpell(held, noSpell, noSpell)
		points := s.fireAimPoints(s.sightMarker().point)
		s.holdSpell(0, noSpell, fireBall)
		c := &s.level.cast
		if c.flames[0].pos != s.staffTip() || c.flames[1].pos != s.staffTip() {
			t.Fatal("flames didn't start together")
		}
		for c.flying != noSpell {
			s.spellStep(.033)
		}
		width := c.flames[1].pos.X - c.flames[0].pos.X
		if width >= previous || width < 0 || (width == 0) != (held == fireBallCharge) ||
			c.flames[0].pos != points[0] || c.flames[1].pos != points[1] {
			t.Fatalf("charge %.2f: width %g, flight %v, preview %v", held, width, c.flames, points)
		}
		previous = width
	}
}
func checkNakThroughSpell(t *testing.T, s *scene) {
	t.Helper()
	d := &s.level.duel
	d.pos, d.active, d.enemyHP, d.playerWait = rl.NewVector3(-33, 0, 27), true, 100, 0
	s.pos, s.yaw, s.pitch = rl.NewVector3(-26, 0, 27), math.Pi/2, 0
	s.level.cast = mageCast{}
	s.holdSpell(0, fireBall, noSpell)
	s.holdSpell(1, noSpell, noSpell)
	s.actor.motion.update(s.actor.model, .016, 1, drawingFireBall, s.pos, s.facing)
	s.actor.motion.update(s.actor.model, 1, 1, drawingFireBall, s.pos, s.facing)
	center := rl.Vector3Add(d.pos, rl.NewVector3(0, .62, 0))
	cam := rl.NewCamera3D(rl.NewVector3(-23, 1.5, 28), center, up, 30, rl.CameraPerspective)
	rt := rl.LoadRenderTexture(640, 400)
	defer rl.UnloadRenderTexture(rt)
	render := func(withNak bool) []color.RGBA {
		d.active = withNak
		rl.BeginTextureMode(rt)
		rl.ClearBackground(slate)
		s.drawWorld(cam, false, 0)
		rl.EndTextureMode()
		d.active = true
		img := rl.LoadImageFromTexture(rt.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	// Measure the live Nak's silhouette against the same frame without
	// the Nak. Transparent flame texels must not replace it with floor.
	check := func(phase string) {
		cast := s.level.cast
		s.level.cast = mageCast{}
		bare, bg := render(true), render(false)
		s.level.cast = cast
		with, without := render(true), render(false)
		total, visible := 0, 0
		for i, p := range bare {
			if p == bg[i] {
				continue
			}
			total++
			if with[i] != without[i] {
				visible++
			}
		}
		if total < 100 || visible < 9*total/10 {
			t.Fatalf("%s: only %d of %d Nak pixels visible", phase, visible, total)
		}
		t.Logf("%s: %d/%d Nak pixels visible, HP %d", phase, visible, total, d.enemyHP)
	}
	check("half charge")
	s.holdSpell(0, noSpell, fireBall)
	state := standing
	var burst [2]bool
	for frame := 0; frame <= fireBallCooldown*60; frame++ {
		s.fight(spellTick, &state, false, false)
		for i, f := range s.level.cast.flames {
			if f.flash > 0 && !burst[i] {
				burst[i] = true
				check("small explosion")
			}
		}
		if d.enemyHP != 100 || s.level.cast.flash > 0 {
			t.Fatal("partial charge caused damage or a merged explosion", d.enemyHP)
		}
	}
	if !burst[0] || !burst[1] {
		t.Fatal("missing individual fire bursts", burst)
	}
	s.holdSpell(0, fireBall, noSpell)
	s.holdSpell(2, noSpell, noSpell)
	check("charging")
	// Aim the merge at the floor in front of the Nak. Aiming through its
	// articulated legs can now detonate the two flames separately.
	s.pitch = math.Atan2(1, 5.8)
	s.holdSpell(0, noSpell, fireBall)
	for frame := 0; frame < 90 && s.level.cast.flash == 0; frame++ {
		s.fight(spellTick, &state, false, false)
	}
	if d.enemyHP != 53 || s.level.cast.flash <= 0 {
		t.Fatal("expected live Nak and merged impact", d.enemyHP)
	}
	check("impact")
}

func TestMageWaveImpact(t *testing.T) {
	m := &waveRun{target: -1, data: &rkassets.WaveStage{Limit: 30}}
	s := scene{
		actor: &geometry{class: &classes[0], weaponSlot: 1, integratedWeapon: true},
		level: &geometry{waves: m, collisionMeshes: []collisionMesh{}, duel: encounter{playerHP: 100}},
	}
	for i := range 4 {
		m.enemies = append(m.enemies, stageCreature{
			encounter: encounter{enemyHP: 40, pos: rl.NewVector3(float32(i)*.5, 0, -4)},
			dummy:     true, friendly: i == 2, immortal: i == 3, chaos: 1,
		})
	}
	s.holdSpell(0, fireBall, noSpell)
	s.holdSpell(2, noSpell, fireBall)
	state := standing
	for range 30 {
		m.update(&s, .05, &state, false, false, false)
	}
	if m.kills != 2 || m.cp != 2*killCP || m.chaosPoints != 2 || m.enemies[0].hitMove != "range_shoot_r" || m.enemies[1].hitMove != "range_shoot_r" {
		t.Fatal("area damage was not credited once per hostile", m.kills, m.cp, m.chaosPoints)
	}
	if m.enemies[2].enemyHP != 40 || m.enemies[3].enemyHP != 40 {
		t.Fatal("area damage hit a protected target")
	}
}

// Run on the graphics thread with a real collision mesh. Put a narrow
// column on one flame's path, then repeat with the column mirrored.
func checkMageCover(t *testing.T, actor *geometry) {
	t.Helper()
	column := rl.LoadModelFromMesh(rl.GenMeshCube(.7, 2, 1))
	defer rl.UnloadModel(column)
	for blocked := range 2 {
		x := -2.5 + 5*float32(blocked)
		s := scene{actor: actor, level: &geometry{collisionMeshes: []collisionMesh{
			{mesh: column.GetMeshes()[0], transform: rl.MatrixTranslate(x, 1, -6)},
		}}}
		d := &s.level.duel
		d.active, d.stationary, d.playerHP, d.enemyHP, d.pos.Z = true, true, 100, 100, -12
		s.holdSpell(0, fireBall, noSpell)
		s.holdSpell(2, noSpell, fireBall)
		c := &s.level.cast
		hitCount := 0
		for range 100 {
			for _, impact := range s.spellStep(.025) {
				hitCount++
				if impact.strength >= mageBlastDamage {
					t.Fatal("full explosion after losing a flame")
				}
				if hitCount == 1 && (c.flames[blocked].active || c.flames[blocked].flash <= 0 || !c.flames[1-blocked].active ||
					abs32(impact.pos.X-x) > .38 || abs32(impact.pos.Z+6) > .53) {
					t.Fatal("wrong flame/impact at the column", blocked, impact.pos, c.flames)
				}
				if impact.reaches(s.level, d) {
					d.enemyHP -= s.actor.class.hitDamage(impact.strength, castingFireBall, d.foe())
				}
			}
		}
		if hitCount != 2 || d.enemyHP != 100-s.actor.class.hitDamage(16, castingFireBall, d.foe()) || c.flash != 0 {
			t.Fatal("expected one wall contact and one weaker hit", hitCount, d.enemyHP)
		}
	}

	// A low ledge behind the player misses the original chest-height
	// camera ray but cuts across the legs while holding the mouse.
	ledge := rl.LoadModelFromMesh(rl.GenMeshCube(3, .8, .5))
	defer rl.UnloadModel(ledge)
	s := scene{actor: actor, mouseLook: true, onFloor: true, radius: 5, level: &geometry{
		collisionMeshes: []collisionMesh{{mesh: ledge.GetMeshes()[0], transform: rl.MatrixTranslate(0, .4, 1.7)}},
	}}
	s.holdSpell(0, magicBomb, noSpell)
	s.holdSpell(2, noSpell, noSpell)
	s.followCamera(.016)
	foot := rl.NewVector3(0, .32, 0)
	toEye := rl.Vector3Subtract(s.viewCamera().Position, foot)
	if s.cameraDistance >= s.radius || s.level.hitWithin(foot, rl.Vector3Normalize(toEye), rl.Vector3Length(toEye)).Hit {
		t.Fatal("ledge still hides the charging mage", s.cameraDistance)
	}
}

// Use Cage's floor and the original mage costume, on the GL test thread.
func checkMagicBomb(t *testing.T, s *scene) {
	t.Helper()
	pos, yaw := s.pos, s.yaw
	defer func() { s.pos, s.yaw, s.level.cast = pos, yaw, mageCast{} }()
	s.pos, s.yaw = rl.NewVector3(-25, 0, 23), math.Pi/2
	var previous float32
	for _, hold := range []float32{0, 1, 2} {
		s.level.cast = mageCast{}
		s.holdSpell(0, magicBomb, noSpell)
		s.holdSpell(hold, noSpell, magicBomb)
		c := &s.level.cast
		var impacts []spellImpact
		for range 240 {
			if impacts = s.spellStep(spellTick); len(impacts) > 0 {
				break
			}
		}
		if len(impacts) != 1 || len(c.bombs) != 1 {
			t.Fatal("missing bomb explosion", hold, impacts)
		}
		b := c.bombs[0]
		travel := s.pos.X - b.pos.X
		if !b.bounced || travel <= previous+1 || impacts[0].radius != mageBlastRadius*b.scale() ||
			impacts[0].strength != [...]int{4, 14, 45}[int(hold)] {
			t.Fatalf("Magic Bomb: hold %.1f, travel %.2f, bounce %t, impact %+v", hold, travel, b.bounced, impacts[0])
		}
		previous = travel
	}
	s.level.cast = mageCast{}
	s.level.duel.playerWait = 0
	for range 2 {
		s.holdSpell(0, magicBomb, magicBomb)
		state := standing
		for range 22 {
			s.fight(spellTick, &state, false, false)
		}
	}
	if bombs := s.level.cast.bombs; len(bombs) != 2 || bombs[0].age <= bombs[1].age {
		t.Fatal("quick throws must remain independent", bombs)
	}
	// The box at Z=22 must stop a blast from hitting its far side.
	s.level.cast.pos = rl.NewVector3(-25, 1, 22.025)
	if (spellImpact{pos: s.level.cast.pos, radius: mageBlastRadius}).reaches(s.level, &encounter{pos: rl.NewVector3(-25, 0, 21)}) {
		t.Fatal("blast passed through the box")
	}
	if (&encounter{pos: rl.NewVector3(-25, 0, 23)}).canSeeWithin(s.level, rl.NewVector3(-25, 0, 21), bowRange) {
		t.Fatal("arrow passed through the box")
	}
	s.actor.loadSpellTextures()
	for _, tex := range s.actor.spellTextures {
		if tex.ID == 0 {
			t.Fatal("missing original mage spell texture")
		}
	}
	m := s.actor.motion
	for _, state := range []movementState{drawingFireBall, castingFireBall} {
		if !m.selectMovement(state) {
			t.Fatal("missing mage spell pose", state)
		}
	}
}

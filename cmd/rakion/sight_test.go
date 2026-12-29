package main

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestCombatCameraShoulders(t *testing.T) {
	s := scene{mouseLook: true, onFloor: true, radius: 5, pitch: .2, level: &geometry{}, actor: &geometry{class: &classes[3], integratedWeapon: true}}
	right := s.viewCamera()
	origin, dir := s.shotRay()
	s.leftShoulder = true
	left := s.viewCamera()
	if right.Position.X <= 0 || left.Position.X != -right.Position.X || left.Target != right.Target || left.Position.Y != right.Position.Y {
		t.Fatal("combat shoulders must mirror the camera around the same aim line", right, left)
	}
	s.actor.weaponSlot = 1
	if s.viewCamera() != left {
		t.Fatal("ranged and melee framing differ")
	}
	if p, d := s.shotRay(); p != origin || d != dir {
		t.Fatal("swapping shoulders moved the shot")
	}
	s.mouseLook = false
	orbit := s.viewCamera()
	s.leftShoulder = false
	if s.viewCamera() != orbit {
		t.Fatal("combat preference altered the free camera")
	}
}

func TestSavedCameraShoulder(t *testing.T) {
	dir := t.TempDir()
	settings := loadDisplaySettings(dir)
	for _, left := range []bool{true, false} {
		settings.LeftShoulder = left
		if err := settings.save(dir); err != nil {
			t.Fatal(err)
		}
		if got := loadDisplaySettings(dir); got.LeftShoulder != left {
			t.Fatalf("restored left shoulder = %t, want %t", got.LeftShoulder, left)
		}
	}
}

func TestCameraOptions(t *testing.T) {
	dir := t.TempDir()
	p := loadDisplaySettings(dir)
	s := scene{mouseLook: true, onFloor: true, radius: 5, pitch: .2, fieldOfView: p.FieldOfView, level: &geometry{},
		actor: &geometry{class: &classes[3], integratedWeapon: true, weaponSlot: 1}}
	s.followCamera(0)
	start := s.viewCamera()
	origin, ray := s.shotRay()
	for _, fov := range cameraFOVs {
		candidate := p
		candidate.FieldOfView = fov
		right := s.optionsCamera(candidate)
		candidate.LeftShoulder = true
		left := s.optionsCamera(candidate)
		if right.Position.X <= 0 || right.Position.X != -left.Position.X || left.Target != right.Target ||
			left.Fovy != float32(fov) || right.Fovy != left.Fovy || s.viewCamera() != start {
			t.Fatalf("preview at %d degrees changed the live camera or dropped the shoulder: %+v %+v", fov, right, left)
		}
	}
	seen := map[int]bool{}
	for _, row := range p.generalOptions(&s) {
		seen[row.key] = !row.disabled
	}
	if !seen[fieldOfViewOption] || !seen[shoulderOption] {
		t.Fatal("missing camera option")
	}
	change := func(option, step int) {
		t.Helper()
		if err := changeDisplaySetting(&p, &s, dir, option, step); err != nil {
			t.Fatal(err)
		}
		if p != loadDisplaySettings(dir) || s.cameraFOV() != p.FieldOfView || s.leftShoulder != p.LeftShoulder {
			t.Fatal("saved and live settings differ", p)
		}
		if at, dir := s.shotRay(); at != origin || dir != ray {
			t.Fatal("adjusting the camera moved the shot")
		}
	}
	change(shoulderOption, 1)
	if !p.LeftShoulder {
		t.Fatal("did not switch shoulder")
	}
	for _, want := range []int{60, 65, 70, 75, 80, 45, 52} {
		change(fieldOfViewOption, 1)
		if p.FieldOfView != want {
			t.Fatal(p.FieldOfView, want)
		}
	}
	change(fieldOfViewOption, -1)
	if p.FieldOfView != 45 {
		t.Fatal(p.FieldOfView)
	}
}

func TestV292OptionsPreview(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	defer s.surface.close()
	pos, yaw, pitch, live := s.pos, s.yaw, s.pitch, s.viewCamera()
	p := loadDisplaySettings("")
	var o optionsMenu
	dst := rl.NewRectangle(240, 30, 360, 270)
	frame := func() []color.RGBA {
		t.Helper()
		rl.BeginDrawing()
		rl.ClearBackground(iron)
		o.drawPreview(&s, p, rl.Camera3D{}, dst)
		rl.EndDrawing()
		target := s.surface.target
		if !rl.IsRenderTextureValid(target) || o.preview.target != target.ID || !o.prepared {
			t.Fatal("missing options render target")
		}
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	right := frame()
	if len(right) != 360*270 || !slices.Equal(right, frame()) {
		t.Fatal("idle options preview changed")
	}
	p.LeftShoulder = true
	left := frame()
	p.FieldOfView = 80
	wide := frame()
	if slices.Equal(right, left) || slices.Equal(left, wide) {
		t.Fatal("stale preview after changing shoulder or field of view")
	}
	p.Quality = 50
	if len(frame()) != 180*135 {
		t.Fatal("ignored 3D quality")
	}
	dst.Width = 320
	if len(frame()) != 160*135 {
		t.Fatal("ignored viewport size")
	}
	s.surface.releaseTarget()
	if len(frame()) != 160*135 || pos != s.pos || yaw != s.yaw || pitch != s.pitch || live != s.viewCamera() {
		t.Fatal("failed to restore preview or modified the paused game")
	}
}

func TestDisplaySaveFailure(t *testing.T) {
	// A regular file in place of the configuration directory fails even
	// when running tests with permission to write read-only directories.
	dir := t.TempDir()
	p := loadDisplaySettings(dir)
	if err := p.save(dir); err != nil {
		t.Fatal(err)
	}
	s := scene{fieldOfView: p.FieldOfView}
	initial := p
	for _, key := range []int{fieldOfViewOption, shoulderOption, qualityOption, interfaceOption, fpsOption, lightOption, promptsOption} {
		if err := changeDisplaySetting(&p, &s, filepath.Join(dir, "pantalla.json"), key, 1); err == nil {
			t.Fatalf("missing save error for setting %d", key)
		}
		if p != initial || loadDisplaySettings(dir) != initial || s.leftShoulder != initial.LeftShoulder || s.fieldOfView != initial.FieldOfView {
			t.Fatalf("partial update after a failed save of setting %d", key)
		}
	}
}

func TestCameraFramingKeepsSelectedFOV(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pantalla.json"), []byte(`{"camara_hombro_izquierdo":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := loadDisplaySettings(dir)
	if p.FieldOfView != defaultFieldOfView || !p.LeftShoulder {
		t.Fatalf("unexpected legacy camera settings: %+v", p)
	}
	s := scene{mouseLook: true, onFloor: true, level: &geometry{},
		actor: &geometry{class: &classes[3], integratedWeapon: true, weaponSlot: 1}}
	// Changing graphics must preserve the FOV stored by older clients.
	p.FieldOfView = 65
	if err := changeDisplaySetting(&p, &s, dir, qualityOption, 1); err != nil {
		t.Fatal(err)
	}
	s.fieldOfView = loadDisplaySettings(dir).FieldOfView
	if s.fieldOfView == defaultFieldOfView || s.fieldOfView != p.FieldOfView {
		t.Fatal("FOV selection did not persist")
	}
	advance := func(frames int) float32 {
		for range frames {
			s.followCamera(1.0 / 60)
			if s.viewCamera().Fovy != float32(p.FieldOfView) {
				t.Fatal("framing changed the configured field of view")
			}
		}
		return s.cameraDistance
	}
	base := advance(1)
	s.scrollCamera(1)
	if near := advance(180); near >= base {
		t.Fatalf("scrolling forward did not move closer: %.3f → %.3f", base, near)
	}
	s.scrollCamera(-2)
	idle := advance(180)
	if idle <= base {
		t.Fatalf("scrolling back did not move farther away: %.3f → %.3f", base, idle)
	}
	// Separate taps must not accumulate enough time to move the camera.
	for range 4 {
		s.primaryAttack(true, false)
		for range 8 {
			s.advancePlayerSwing(&s.level.duel, 1.0/60)
			if advance(1) != idle {
				t.Fatal("a quick tap moved the camera")
			}
		}
		s.primaryAttack(false, true)
		advance(1)
	}
	s.primaryAttack(true, false)
	s.advancePlayerSwing(&s.level.duel, cameraAimHold)
	first, aimed := advance(1), advance(120)
	if !(aimed < first && first < idle) {
		t.Fatalf("expected a smooth approach: %.3f → %.3f → %.3f", idle, first, aimed)
	}
	s.level.duel.bowDrawn = false
	if released := advance(180); math.Abs(float64(released-idle)) > .001 {
		t.Fatalf("releasing aim left distance %.3f, want %.3f", released, idle)
	}
	s.actor.motion = &actorMotion{state: striding}
	first, jog := advance(1), advance(180)
	if !(idle < first && first < jog) || abs32(jog/idle-1.05) > .001 {
		t.Fatalf("expected a smooth jog pullback, got %.3f → %.3f → %.3f", idle, first, jog)
	}
	s.actor.motion.sprintBlend = 1
	sprint := advance(180)
	if abs32(sprint/idle-1.10) > .001 {
		t.Fatalf("expected a little more space at sprint, got %.3f → %.3f", jog, sprint)
	}
	s.actor.motion.state, s.actor.motion.aiming = runningThrow, true
	s.actor.motion.aimTravel.Z = -.1
	if throwing := advance(30); abs32(throwing-sprint) > .001 {
		t.Fatalf("throwing on the run changed distance %.3f → %.3f", sprint, throwing)
	}
	s.actor.motion.aiming = false
	s.jumping, s.actor.motion.state = true, airborne
	s.actor.motion.sprintBlend = 0
	if inAir := advance(50); abs32(inAir-sprint) > .001 {
		t.Fatalf("taking off at sprint changed distance %.3f → %.3f", sprint, inAir)
	}
	s.jumping = false
	s.actor.motion.state = standing
	if stopped := advance(180); abs32(stopped-idle) > .001 {
		t.Fatalf("stopping left distance %.3f, want %.3f", stopped, idle)
	}
}

// Exercise Q, aim, press/release and HP through a real Cage duel. Use the
// same box as the movement test for the obstructed shots.
func TestV292SecondarySight(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(640, 400, "Ranged combat test")
	defer rl.CloseWindow()
	s := scene{mouseLook: true, radius: 5.5, progressDir: t.TempDir()}
	s.shader = rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(s.shader)
	s.lights = newSceneLights(s.shader)
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	defer func() { s.actor.unload() }()
	for i := range classes {
		c := &classes[i]
		s.smc = c.body()
		if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
			t.Fatal(err)
		}
		s.pos, s.yaw, s.pitch = rl.NewVector3(-25, 0, 23), math.Pi/2, 0
		if err := s.startEncounter(false); err != nil {
			t.Fatal(err)
		}
		d := &s.level.duel
		d.stationary = true
		if s.usingSight() {
			t.Fatal(c.label, "sight on initial weapon")
		}
		checkFastTurns(t, &s, false)
		s.switchWeapon()
		s.actor.motion.update(s.actor.model, 2, 1, standing, s.pos, s.facing)
		if !s.usingSight() {
			t.Fatal(c.label, "missing ranged sight")
		}
		checkFastTurns(t, &s, true)
		spells := []mageSpell{noSpell}
		if c.id == "mage" {
			spells = []mageSpell{magicBomb, fireBall}
			checkMageCover(t, s.actor)
		} else if s.actor.projectile.MeshCount == 0 {
			t.Fatal(c.label, "missing projectile model")
		}
		state := standing
		if c.id == "ninja" {
			checkShurikenPlayback(t, &s)
		} else {
			checkAimWalk(t, &s)
		}
		for _, spell := range spells {
			for _, shot := range []string{"front", "miss", "wall"} {
				s.level.cast = mageCast{}
				s.level.combatFX = combatEffects{}
				s.yaw = math.Pi / 2
				s.pos.X = -21
				d.playerWait, d.enemyHP = 0, 100
				d.pos = rl.NewVector3(-33, 0, 23)
				s.pitch = 0
				if shot == "front" && c.id == "ninja" {
					aimRouteCamera(&s, rl.Vector3Subtract(d.bodyAim(), up))
				}
				if shot == "miss" {
					d.pos.Z += 6
				} else if shot == "wall" {
					s.yaw = 0
					s.pos.X = -25
					d.pos = rl.NewVector3(-25, 0, 16)
				}
				if spell != noSpell {
					s.holdSpell(0, spell, noSpell)
					s.holdSpell(2, noSpell, noSpell)
				}
				marker := s.sightMarker().point
				if shot == "front" {
					s.followCamera(.05)
					rl.BeginDrawing()
					s.drawSight(s.viewCamera(), 1)
					rl.EndDrawing()
					if s.actor.sight.ID == 0 {
						t.Fatal("original sight texture failed to load")
					}
				}
				if spell != noSpell {
					s.holdSpell(0, noSpell, spell)
					cast := &s.level.cast
					point := cast.pos
					for frame := 0; frame < 130; frame++ {
						s.fight(1./30, &state, false, false)
						point = cast.pos
						if spell == magicBomb && len(cast.bombs) > 0 {
							point = cast.bombs[0].pos
							if cast.bombs[0].flash == 0 {
								continue
							}
						}
						if cast.flying == noSpell {
							break
						}
					}
					if shot == "front" && rl.Vector3Distance(marker, point) > .1 {
						t.Fatal(c.label, spell, "sight and explosion disagree", marker, point)
					}
				} else {
					s.fight(.01, &state, s.primaryAttack(true, false), false)
					if c.id == "battlebow" {
						for range 30 {
							s.fight(.05, &state, false, false)
						}
					}
					if d.bowDrawn {
						if c.id == "battlebow" && shot == "front" {
							aimRouteCamera(&s, rl.Vector3Subtract(d.bodyAim(), up))
						}
						marker = s.sightMarker().point
					}
					if c.id != "ninja" && d.enemyHP != 100 {
						t.Fatal(c.label, "damage before release")
					}
					s.fight(.01, &state, s.primaryAttack(false, true), false)
					if s.ballisticWeapon() != "" {
						if d.enemyHP != 100 || len(s.level.combatFX.ballistics) != 1 {
							t.Fatal("expected one projectile in flight, no immediate damage")
						}
						for frame := 0; frame < 130 && len(s.level.combatFX.ballistics) > 0; frame++ {
							s.fight(1./30, &state, false, false)
						}
						// A stationary Nak still moves its limbs between aiming
						// and arrival. Only the scenery endpoint is immutable.
						if f := &s.level.combatFX; len(f.ballistics) > 0 || len(f.spent) != 1 || shot != "front" && rl.Vector3Distance(marker, f.spent[0].pos) > .015 {
							t.Fatal("flight did not end at the predicted contact", marker, f.spent)
						}
					} else {
						shots := s.level.combatFX.shots
						index := len(shots) - 1
						if c.id == "ninja" {
							index--
						} // centre of the three-star fan
						if index < 0 || rl.Vector3Distance(marker, shots[index].to) > .01 {
							t.Fatal(c.label, "sight and projectile disagree", marker, shots)
						}
					}
				}
				if (d.enemyHP < 100) != (shot == "front") {
					t.Fatalf("%s spell=%d %s: HP=%d; impact=%v", c.label, spell, shot, d.enemyHP, marker)
				}
				t.Logf("%s spell=%d %s: 100 → %d HP", c.label, spell, shot, d.enemyHP)
				if spell == noSpell && shot != "miss" {
					checkSpentWeapon(t, &s, shot == "wall")
				}
			}
		}
		if c.id == "mage" {
			checkNakThroughSpell(t, &s)
		}
		if c.id == "battlebow" {
			checkArrowFloor(t, &s)
		}
		if c.id == "blacksmith" {
			s.pos, s.yaw = rl.NewVector3(-17, 0, 27), math.Pi/2
			d.pos = rl.NewVector3(-33, 0, 27)
			// At 16 m this arc passes through the Nak's low body.
			for _, pitch := range []float64{0, -.095} {
				s.pitch, d.enemyHP, d.playerWait = pitch, 100, 0
				marker := s.sightMarker().point
				s.fight(.01, &state, s.primaryAttack(true, false), false)
				s.fight(.01, &state, s.primaryAttack(false, true), false)
				for range 100 {
					s.fight(.02, &state, false, false)
				}
				if pitch == 0 && (marker.Y > .05 || d.enemyHP != 100) ||
					pitch < 0 && d.enemyHP != 65 {
					t.Fatalf("axe at 16 m: pitch %v, sight %v, HP %d", pitch, marker, d.enemyHP)
				}
			}
		}
	}
}

func checkFastTurns(t *testing.T, s *scene, ranged bool) {
	t.Helper()
	m := s.actor.motion
	pos := s.pos
	start, yaw, oldFacing := s.pos, s.yaw, s.facing
	m.hasPoseYaw = false
	defer func() {
		s.pos, s.yaw, s.facing = start, yaw, oldFacing
		s.level.duel.cancelDraw()
		m.hasPoseYaw, m.aiming = false, false
		m.aimTravel = rl.Vector3{}
		m.update(s.actor.model, 1, 1, standing, s.pos, s.facing)
	}()
	const dt = float32(1. / 60)
	facing := m.turnTo(0, dt, pos)
	s.facing, s.yaw = 0, 0
	state := standing
	if ranged {
		state = drawingBow
		if s.actor.class.id == "ninja" {
			state = runningThrow
		}
		if m.stance == "Bow" {
			s.primaryAttack(true, false)
		}
	}
	for range 90 {
		if s.level.duel.bowDrawn {
			s.advancePlayerSwing(&s.level.duel, dt)
		}
		s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, 1)
	}
	if ranged && m.stance == "Bow" && (!s.level.duel.bowDrawn || m.bowTension != 1) {
		t.Fatal("expected a fully drawn bow before the stationary turn")
	}
	stanceLine := func() rl.Vector3 {
		l, _ := m.play.BonePose("L_Foot")
		r, _ := m.play.BonePose("R_Foot")
		return rl.NewVector3(l[0][3]-r[0][3], 0, l[2][3]-r[2][3])
	}
	spread := stanceLine()
	var before [2]rl.Vector3
	var plants [2]int
	for frame := range 108 {
		goal := float32(175)
		if frame >= 12 && frame < 48 {
			goal = -95
		}
		if frame >= 48 {
			goal = 90
		}
		var travel rl.Vector3
		if frame >= 24 {
			travel = rl.NewVector3(.6*dt, 0, 0)
			pos = rl.Vector3Add(pos, travel)
			if !ranged {
				state = striding
			}
		}
		s.pos, s.yaw, s.facing = pos, float64(goal)*math.Pi/180, goal
		s.updatePlayerPose(s.actor, state, travel, dt, 1)
		next := s.poseFacing()
		change := math.Abs(math.Remainder(float64(next-facing), 360))
		if change > 6.01 || frame == 107 && abs32(goal-next) > .01 {
			t.Fatal(m.stance, "turn jumped or failed to finish", frame, next)
		}
		facing = next
		if ranged && state == drawingBow {
			if rl.Vector3DotProduct(spread, stanceLine()) < .05*rl.Vector3LengthSqr(spread) {
				t.Fatal(m.stance, "ankles crossed on pivot", frame, stanceLine(), spread)
			}
			for side, name := range []string{"L_Foot", "R_Foot"} {
				p, _ := m.play.BonePose(name)
				at := rl.Vector3Add(pos, rl.Vector3RotateByAxisAngle(rl.NewVector3(p[0][3], p[1][3], p[2][3]), up, facing*rl.Deg2rad))
				if frame > 0 && rl.Vector3Distance(before[side], at) > .18 {
					t.Fatal(m.stance, "foot jumped during pivot", frame, name, at, before[side])
				}
				if frame < 24 && m.stepContacts[side] {
					plants[side]++
				}
				before[side] = at
			}
		}
	}
	if ranged && state == drawingBow && (plants[0] == 0 || plants[1] == 0) {
		t.Fatal(m.stance, "failed to step through a stationary turn", plants)
	}
}

// Aim down at Cage from both shoulders. The predicted mark, the physical
// contact and the model's buried tip should describe the same shot.
func checkArrowFloor(t *testing.T, s *scene) {
	t.Helper()
	pos, yaw, pitch := s.pos, s.yaw, s.pitch
	defer func() { s.pos, s.yaw, s.pitch = pos, yaw, pitch; s.leftShoulder = false }()
	s.pos, s.yaw, s.pitch = rl.NewVector3(-26, 0, 27), math.Pi/2, .42
	m := s.actor.motion
	m.aiming = true
	defer func() { m.aiming = false }()
	for _, held := range []float32{.15, bowDrawTime} {
		m.aiming = true
		d := &s.level.duel
		d.playerWait = 0
		s.primaryAttack(true, false)
		state := standing
		for elapsed := float32(0); elapsed < held-.001; elapsed += .025 {
			s.fight(.025, &state, false, false)
			m.bowTension = d.bowHeld / bowDrawTime
			m.aimPitch = s.pitch
			m.update(s.actor.model, .025, 1, drawingBow, s.pos, s.facing)
		}
		s.level.combatFX = combatEffects{}
		s.leftShoulder = false
		for range 100 {
			s.followCamera(.025)
		}
		right := s.viewCamera()
		mark := s.sightMarker().point
		s.leftShoulder = true
		for range 100 {
			s.followCamera(.025)
		}
		left := s.viewCamera()
		if mark != s.sightMarker().point || right.Position == left.Position || rl.Vector3Distance(right.Target, left.Target) > .0001 {
			t.Fatal("switching shoulders changed aim or failed to move camera")
		}
		s.fight(.025, &state, s.primaryAttack(false, true), false)
		m.update(s.actor.model, .025, 1, state, s.pos, s.facing)
		if _, shown := s.actor.heldArrowPose(); shown {
			t.Fatal("released arrow still in hand")
		}
		sawPickup, nocked := false, false
		for range 120 {
			state = standing
			s.fight(spellTick, &state, false, false)
			m.aiming = state == attacking
			m.update(s.actor.model, spellTick, 1, state, s.pos, s.facing)
			pose, shown := s.actor.heldArrowPose()
			switch m.play.Name() {
			case "Range_Shoot":
				if shown {
					t.Fatal("extra arrow during recoil")
				}
			case bowPickupClip:
				if shown {
					shaft := rl.Vector3Length(rl.NewVector3(pose.M0, pose.M1, pose.M2))
					if shaft > 0 && shaft < .8 {
						sawPickup = true
					}
				}
			default:
				nocked = shown
			}
			if nocked && len(s.level.combatFX.spent) > 0 {
				break
			}
		}
		if !sawPickup || !nocked {
			t.Fatal("missing quiver-to-ready sequence", held, sawPickup, nocked)
		}
		items := s.level.combatFX.spent
		if len(items) != 1 || items[0].normal.Y < .5 || items[0].dir.Y >= -.25 || rl.Vector3Distance(items[0].pos, mark) > .015 {
			t.Fatal("expected arrow entering the floor at the sight mark", held, mark, items)
		}
	}
	m.aimPitch = 0
}

func checkAimWalk(t *testing.T, s *scene) {
	t.Helper()
	m := s.actor.motion
	m.aiming = true
	if m.stance == "Bow" {
		m.bowTension = .25
		m.update(s.actor.model, .4, 1, drawingBow, s.pos, s.facing)
		if m.play.Name() != "Range_Draw" || m.time != .25*m.play.LastFrameTime() {
			t.Fatal("bow pose did not follow quarter draw")
		}
		m.bowTension = 1
	}
	const facing = 63
	m.update(s.actor.model, .01, 1, drawingBow, s.pos, facing)
	m.update(s.actor.model, 1, 1, drawingBow, s.pos, facing)
	file, pack, err := openPack(s.actor.actorPack)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	ref, err := pack.NewPlayback(s.actor.bodySMC, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ref.Select(m.play.Name()) {
		t.Fatal("missing reference aim pose", m.play.Name())
	}
	pos := s.pos
	point := func(bone string, heading float32) rl.Vector3 {
		p, ok := m.play.BonePose(bone)
		if !ok {
			t.Fatal(m.stance, "missing bone", bone)
		}
		return rl.Vector3Add(pos, rl.Vector3RotateByAxisAngle(rl.NewVector3(p[0][3], p[1][3], p[2][3]), up, heading*rl.Deg2rad))
	}
	feet := func() [2]rl.Vector3 { return [2]rl.Vector3{point("L_Foot", facing), point("R_Foot", facing)} }
	prev := feet()
	for _, i := range []int{0, 2, 6, 3, 7, 1, 5, 4} {
		const dt = .02
		m.aimTravel = rl.Vector3RotateByAxisAngle(rl.NewVector3(0, 0, -dt*s.aimedWalkSpeed()), up, facing*rl.Deg2rad-float32(i)*math.Pi/4)
		var plants [2]int
		fixedFrames := 0
		for range 60 {
			pos = rl.Vector3Add(pos, m.aimTravel)
			m.update(s.actor.model, dt, 1, drawingBow, pos, facing)
			ref.Sample(m.time)
			pelvis, _ := m.play.BonePose("Pelvis")
			authored, _ := ref.BonePose("Pelvis")
			for _, name := range []string{"Pelvis", "Spine_Lower", "Spine_Upper", "L_UpperArm", "R_UpperArm", "L_Hand", "R_Hand"} {
				pose, _ := m.play.BonePose(name)
				want, _ := ref.BonePose(name)
				for axis := range 3 {
					for j := range 3 {
						if abs32(pose[axis][j]-want[axis][j]) > .001 {
							t.Fatal(m.stance, name, "twisted out of aim pose")
						}
					}
					if abs32((pose[axis][3]-pelvis[axis][3])-(want[axis][3]-authored[axis][3])) > .001 {
						t.Fatal(m.stance, name, "detached from waist")
					}
				}
			}
			now := feet()
			var drift [2]float32
			for side := range now {
				if m.stepContacts[side] {
					plants[side]++
				}
				d := rl.Vector3Subtract(now[side], prev[side])
				d.Y = 0
				drift[side] = rl.Vector3Length(d)
			}
			if min(drift[0], drift[1]) < .002 {
				fixedFrames++
			}
			left, _ := ref.BonePose("L_Foot")
			right, _ := ref.BonePose("R_Foot")
			if min(abs32(now[0].Y-pos.Y-left[1][3]), abs32(now[1].Y-pos.Y-right[1][3])) > .01 {
				t.Fatal(m.stance, "both feet left the floor")
			}
			if min(drift[0], drift[1]) > .025 || max(drift[0], drift[1]) > .10 {
				t.Fatalf("%s direction %d: feet slipped or jumped: %v", m.stance, i, drift)
			}
			prev = now
		}
		if fixedFrames < 40 {
			t.Fatal(m.stance, i, "feet sliding throughout the stride", fixedFrames)
		}
		if plants[0] == 0 || plants[1] == 0 || plants[0]+plants[1] > 4 {
			t.Fatal(m.stance, i, "expected alternating walking pace", plants)
		}
	}
	m.aimTravel = rl.Vector3{}
	for range 60 {
		m.update(s.actor.model, .02, 1, drawingBow, pos, facing)
	}
	if m.play.Name() != "Range_Standby" {
		t.Fatal("stopping lost aim")
	}
	for _, pitch := range []float64{-.85, .85} {
		m.aimPitch = pitch
		m.update(s.actor.model, .02, 1, drawingBow, pos, facing)
		ref.Sample(m.time)
		for j, name := range []string{"Spine_Lower", "Spine_Middle", "Spine_Upper", "R_Hand"} {
			angle := -float32(pitch) * float32(min(3, j+1)) / 3
			authored, ok := ref.BonePose(name)
			if !ok {
				t.Fatal(m.stance, "missing spine or hand", name)
			}
			got, _ := m.play.BonePose(name)
			for axis := range 3 {
				want := rl.Vector3RotateByAxisAngle(rl.NewVector3(authored[0][axis], authored[1][axis], authored[2][axis]), rl.NewVector3(1, 0, 0), angle)
				if rl.Vector3Distance(want, rl.NewVector3(got[0][axis], got[1][axis], got[2][axis])) > .002 {
					t.Fatal(m.stance, "uneven aim bend", name, pitch)
				}
			}
		}
	}
	m.aimPitch = 0
	// Releasing aim into either strafe turns the simulated heading by 90
	// degrees. The shoulders and soles should not rotate by 90 in one frame.
	for _, turn := range []float32{-90, 90} {
		m.aiming = true
		for range 20 {
			m.update(s.actor.model, .02, 1, drawingBow, pos, facing)
		}
		for range 12 {
			m.update(s.actor.model, .02, 1, attacking, pos, facing)
		}
		if turn > 0 {
			m.aiming = false
			for range 30 {
				m.update(s.actor.model, .02, 1, standing, pos, facing)
			}
		}
		names := []string{"Pelvis", "R_Hand", "L_Foot", "R_Foot"}
		before := make([]rl.Vector3, len(names))
		for i, name := range names {
			before[i] = point(name, facing)
		}
		m.aiming = false
		m.update(s.actor.model, .02, 1, striding, pos, facing+turn)
		for i, name := range names {
			if d := rl.Vector3Distance(before[i], point(name, facing+turn)); d > .08 {
				t.Fatal(m.stance, "snap leaving aim", name, d)
			}
		}
		for range 4 {
			m.update(s.actor.model, .02, 1, striding, pos, facing+turn)
		}
		for i, name := range names {
			before[i] = point(name, facing+turn)
		}
		m.update(s.actor.model, .02, 1, striding, pos, facing-turn)
		for i, name := range names {
			if d := rl.Vector3Distance(before[i], point(name, facing-turn)); d > .08 {
				t.Fatal(m.stance, "snap reversing during release", name, d)
			}
		}
		for range 20 {
			m.update(s.actor.model, .02, 1, striding, pos, facing-turn)
		}
	}
	m.update(s.actor.model, .025, 1, standing, s.pos, facing)
}

func checkSpentWeapon(t *testing.T, s *scene, wall bool) {
	t.Helper()
	f := &s.level.combatFX
	hp := s.level.duel.enemyHP
	state := standing
	count := 1
	if s.shurikenEquipped() {
		count = 3
	}
	for frame := 0; frame < 90 && (len(f.spent) != count || f.spent[0].normal == (rl.Vector3{})); frame++ {
		s.fight(.025, &state, false, false)
	}
	if len(f.spent) != count || f.spent[0].normal == (rl.Vector3{}) || wall && abs32(f.spent[0].normal.Y) > .5 {
		t.Fatalf("%s: missing weapon on the expected surface: %+v", s.actor.class.id, f.spent)
	}
	pos := f.spent[0].pos
	for range 40 {
		s.fight(.025, &state, false, false)
	}
	if len(f.spent) != count || f.spent[0].pos != pos || len(f.fadingTrails) != 0 {
		t.Fatal("the landed model should remain after its trail has faded", pos)
	}
	// Side projectiles can settle later than the central one.
	for range 150 {
		s.fight(.025, &state, false, false)
	}
	if len(f.spent) != 0 || s.level.duel.enemyHP != hp {
		t.Fatal("spent weapon did not expire harmlessly")
	}
}

func checkShurikenPlayback(t *testing.T, s *scene) {
	t.Helper()
	const dt = 1. / 60
	d, m := &s.level.duel, s.actor.motion
	start := s.pos
	yaw, pitch := s.yaw, s.pitch
	defer func() { s.pos, s.yaw, s.pitch = start, yaw, pitch }()
	for _, base := range []movementState{standing, striding, airborne} {
		s.pos = rl.NewVector3(-21, 0, 27)
		d.playerWait, d.playerHP, d.enemyHP = 0, 100, 200
		d.pos = rl.Vector3Add(s.pos, rl.NewVector3(-6, 0, 0))
		want := map[movementState]movementState{standing: attacking, striding: runningThrow, airborne: airThrow}[base]
		throws, shots := 0, 0
		var traveled float32
		for frame := 0; frame < 180; frame++ {
			// Five rapid clicks, a sixth during reload, then one after it.
			press := frame%14 == 0 && frame <= 70 || frame == 112
			release := frame%14 == 1 && frame <= 71 || frame == 113
			s.jumping = base == airborne && (frame < 70 || frame >= 112 && frame < 155)
			state := base
			var travel rl.Vector3
			if base == striding {
				input := rl.NewVector3(0, 0, -1)
				if frame/20%2 == 1 {
					input.Z = 1
				}
				before := s.pos
				state = s.movePlayer(input, dt, s.classSpeed(runSpeed), false)
				travel = rl.Vector3Subtract(s.pos, before)
				traveled += rl.Vector3Length(travel)
			}
			if base == airborne && !s.jumping {
				state = standing
			}
			beforeTime := m.time
			if press {
				aimRouteCamera(s, rl.Vector3Subtract(d.bodyAim(), up))
			}
			s.fight(dt, &state, s.primaryAttack(press, release), false)
			fx := &s.level.combatFX
			if n := len(fx.shots); n > 0 && fx.shots[n-1].left == fx.shots[n-1].duration {
				shots++
			}
			previous := m.state
			s.updatePlayerPose(s.actor, state, travel, dt, 1)
			if m.state == want {
				if previous != want || m.time < beforeTime {
					throws++
				}
				if m.time > m.play.LastFrameTime() {
					t.Fatalf("%s looped at %.3f", m.play.Name(), m.time)
				}
			} else if frame >= 160 && base != airborne && m.state != base {
				t.Fatalf("expected locomotion %d after throw, got %d", base, m.state)
			}
		}
		if throws != 6 || shots != 6 || d.enemyHP != 62 {
			t.Fatalf("shuriken state %d: %d animations, %d projectiles, HP %d", base, throws, shots, d.enemyHP)
		}
		if base == striding && traveled < 20 {
			t.Fatalf("run test only traveled %.2f m", traveled)
		}
	}
	s.jumping = false
}

func TestBowDropAtRange(t *testing.T) {
	for _, test := range []struct {
		holdFrames int
		hit        bool
	}{
		{0, false}, {10, false}, {50, true}, {80, true},
	} {
		s := scene{actor: &geometry{class: &classes[3], weaponSlot: 1, integratedWeapon: true}, level: &geometry{}}
		d := &s.level.duel
		d.active, d.stationary, d.playerHP, d.enemyHP = true, true, 100, 100
		d.pos.Z = -16
		state := standing
		s.primaryAttack(true, false)
		for range test.holdFrames {
			s.fight(.025, &state, false, false)
		}
		s.fight(.025, &state, s.primaryAttack(false, true), false)
		if d.enemyHP != 100 {
			t.Fatal("damage before the arrow arrived")
		}
		for range 60 {
			s.fight(.025, &state, false, false)
		}
		if (d.enemyHP < 100) != test.hit || d.bowHeld != 0 {
			t.Fatalf("draw %d: HP %d", test.holdFrames, d.enemyHP)
		}
	}
}

func TestBowSpeedAndDamageAtSameDistance(t *testing.T) {
	for _, shot := range []struct {
		frames, strength int
		speed            float32
	}{{0, 30, 9}, {10, 36, 19.56}, {25, 45, 75}, {50, 45, 75}} {
		s := scene{actor: &geometry{class: &classes[3], weaponSlot: 1, integratedWeapon: true}, level: &geometry{}}
		d := &s.level.duel
		d.active, d.stationary, d.playerHP, d.enemyHP, d.pos.Z = true, true, 100, 100, -2
		state := standing
		s.primaryAttack(true, false)
		for range shot.frames {
			s.fight(.025, &state, false, false)
		}
		s.fight(.025, &state, s.primaryAttack(false, true), false)
		arrow := s.level.combatFX.ballistics[0]
		speed := rl.Vector3Length(arrow.velocity)
		for range 20 {
			s.fight(.025, &state, false, false)
		}
		if abs32(speed-shot.speed) > .001 || 100-d.enemyHP != s.actor.class.hitDamage(shot.strength, attacking, d.foe()) {
			t.Fatalf("%d draw frames: speed %.2f, damage %d", shot.frames, speed, 100-d.enemyHP)
		}
	}
}

func TestShurikenBurst(t *testing.T) {
	for _, move := range []movementState{standing, striding, airborne} {
		s := scene{actor: &geometry{class: &classes[2], weaponSlot: 1, integratedWeapon: true}, level: &geometry{}}
		s.actor.projectile.MeshCount = 1
		d := &s.level.duel
		d.active, d.stationary, d.playerHP, d.enemyHP, d.pos.Z = true, true, 100, 300, -16
		fx := &s.level.combatFX
		s.jumping = move == airborne
		for frame := 0; frame <= 105; frame++ {
			pressed := frame%14 == 0 && frame <= 70 || frame == 105
			state := move
			before := d.enemyHP
			s.fight(1./60, &state, s.primaryAttack(pressed, false), false)
			fired := d.enemyHP < before
			if fired != (pressed && frame != 70) {
				t.Fatalf("move %d frame %d: fired=%t", move, frame, fired)
			}
			if frame == 14 && (len(fx.shots) != 6 || fx.shots[0].left >= fx.shots[3].left) {
				t.Fatal("second star replaced the first star in flight", fx.shots)
			}
			if frame == 21 && (len(fx.fadingTrails) != 1 || fx.fadingTrails[0].pos.Z > -14) {
				t.Fatal("missing trail at the first impact", fx.fadingTrails)
			}
			if frame == 70 && d.shurikenUsed != shurikenCapacity {
				t.Fatal("sixth click bypassed reload")
			}
		}
		if d.enemyHP != 162 || d.shurikenUsed != 1 {
			t.Fatal("expected five hits, a reload and one hit", d.enemyHP, d.shurikenUsed)
		}
	}
}

package main

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestV292Practice(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(960, 620, "Sala de ataques")
	defer rl.CloseWindow()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	s := scene{smc: classes[2].body(), shader: shader, progressDir: t.TempDir(), mouseLook: true}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer func() { s.level.unload() }()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	if msg, ok := s.consoleCommand("/practica"); !ok {
		t.Fatal(msg)
	}
	d := &s.level.duel
	if !s.level.practiceFloor || len(s.level.obstacles.GetMeshes()) != 0 || len(s.level.teleports) != 0 {
		t.Fatal("practice must use an empty test floor")
	}
	p := d.practice
	startHP := d.playerHP
	const dt = float32(1. / 120)
	combo := []movementState{meleeStrike, comboTwo, comboThree, comboFour}
	var fell, rose bool
	var retreat float32
	origin := s.pos
	for range 1200 {
		state := s.movePlayer(p.walkInput(&s), dt, travelSpeed, false)
		at := s.pos
		click, secondary := p.input(&s, dt)
		if s.pos != at {
			t.Fatal("demo attack input repositioned the hero", at, s.pos)
		}
		before, move := p.hits, d.playerAttack
		s.fight(dt, &state, click, secondary)
		if p.hits > before && (move != combo[before%len(combo)] || p.lastDamage != 25) {
			t.Fatalf("demo hit %d: move %d, damage %d", p.hits, move, p.lastDamage)
		}
		previousClip := s.actor.motion.play.Name()
		s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
		s.sampleSwingTrail(s.actor, state, dt)
		if move == comboFour && p.hits == 4 {
			if p.hits > before && (d.motion.play.Name() != "Struck_FrontDown" || !d.knockedDown) {
				t.Fatalf("fourth hit did not knock the Nak down: %s", d.motion.play.Name())
			}
			fell = fell || d.motion.play.Name() == "Struck_FrontDown"
			rose = rose || d.motion.play.Name() == "Rise_Front"
			retreat = max(retreat, rl.Vector3Distance(s.pos, origin))
		}
		if state == comboFour && previousClip != "Swing_4" && previousClip != "Swing_3" {
			t.Fatalf("fourth katana cut started after %q, want Swing_3", previousClip)
		}
	}
	if !fell || !rose || retreat < 3.8 {
		t.Fatalf("finisher: fall=%v rise=%v retreat %.3f m", fell, rose, retreat)
	}
	if p.hits < 2*len(combo) || d.playerHP != startHP || d.enemyHP != d.foe().hp || !s.showHitboxes {
		t.Fatalf("practice: %d contacts, %d damage, hero HP %d, Nak HP %d", p.hits, p.lastDamage, d.playerHP, d.enemyHP)
	}
	checkFirstLink(t, &s)
	dirToNak := rl.Vector3Normalize(rl.Vector3Subtract(d.pos, s.pos))
	for range 90 {
		s.walkAtSpeed(dirToNak, 1./30, runSpeed)
	}
	want := s.heroBody().radius + d.movementBody().radius
	if distance := rl.Vector3Distance(s.pos, d.pos); abs32(distance-want) > .002 || d.movementBody().radius != .35 {
		t.Fatal("running into the Nak did not stop at body contact", distance)
	}
	before := s.pos
	s.walkAtSpeed(dirToNak, .05, 16) // Ninja Chaos lunge.
	if rl.Vector3Distance(before, s.pos) > .001 {
		t.Fatal("lunge crossed the stationary target")
	}
	if err := s.togglePracticeTarget(); err != nil || d.active {
		t.Fatal("could not clear practice floor", err)
	}
	s.walkAtSpeed(dirToNak, .05, 16)
	if rl.Vector3Distance(before, s.pos) < .7 {
		t.Fatal("removed Nak still blocked the floor")
	}
	if err := s.togglePracticeTarget(); err != nil || d.practice == nil || !d.active {
		t.Fatal("could not restore target", err)
	}
	if err := s.startEncounter(false); err != nil || d.practice != nil {
		t.Fatal("could not resume normal duel", err)
	}
	if err := s.togglePracticeTarget(); err != nil {
		t.Fatal(err)
	}
	checkPrimaryControls(t, &s, combo)
}

func checkFirstLink(t *testing.T, s *scene) {
	t.Helper()
	const dt = float32(1. / 120)
	m := s.actor.motion
	branch, ok := m.play.ClipFlagTime("Swing_1", "KEY_Flag", false)
	if !ok {
		t.Fatal("missing first follow-up marker")
	}
followUps:
	for _, followUp := range []struct {
		name string
		at   float32 // seconds into the first animation
	}{{"quick", .10}, {"late", branch + .15}} {
		if err := s.startPractice(); err != nil {
			t.Fatal(err)
		}
		rate := s.actor.class.meleeRate()
		secondPress := int(followUp.at / (rate * dt))
		hand := func() rl.Vector3 {
			pose, _ := m.play.BonePose("R_Hand")
			return rl.NewVector3(pose[0][3], pose[1][3], pose[2][3])
		}
		for frame := range 150 {
			pressed := frame == 0 || frame == secondPress
			input := padMotion{primary: attackButton{pressed: pressed, held: pressed}}
			click, secondary := s.combatInput(dt, input)
			state := standing
			s.fight(dt, &state, click, secondary)
			before := hand()
			s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, rate)
			switch m.play.Name() {
			case "Swing_1":
			case "Swing_2":
				at := float32(frame) * dt
				want := max(branch/rate, float32(secondPress)*dt)
				if abs32(at-want) > 2*dt || rl.Vector3Distance(before, hand()) > .05 {
					t.Fatalf("handoff at %.3f s (want %.3f), hand moved %.3f m", at, want, rl.Vector3Distance(before, hand()))
				}
				t.Logf("%s R1 at %.3f s; Swing_2 at %.3f s; hand moved %.3f m", followUp.name, float32(secondPress)*dt, at, rl.Vector3Distance(before, hand()))
				continue followUps
			default:
				t.Fatalf("unexpected pose %s between cuts at frame %d", m.play.Name(), frame)
			}
		}
		t.Fatal("second R1 did not start Swing_2")
	}
}

// Start on the practice floor with no active enemy and a loaded Nak model.
func checkPrimaryControls(t *testing.T, s *scene, combo []movementState) {
	t.Helper()
	const dt = float32(1. / 120)
	d := &s.level.duel
	// Hold the same stick direction before, during and after both R1s.
	s.pos, s.yaw = rl.Vector3{}, 0
	stick := rl.NewVector3(1, 0, 0)
	walk := func() movementState { return s.movePlayer(stick, dt, travelSpeed, false) }
	var state movementState
	var click, secondary bool
	for _, move := range combo[:2] {
		state = walk()
		click, secondary = s.combatInput(dt, padMotion{walk: stick, primary: attackButton{pressed: true, held: true}})
		s.fight(dt, &state, click, secondary)
		startX := s.pos.X
		if state != move {
			t.Fatalf("walking combo: got %v, want %v", state, move)
		}
		play := s.actor.motion.play
		clip := comboClip(move)
		authored := play.ClipTravel(clip, 0, play.ClipTime(clip))
		var slide float32
		for d.playerWait > 0 {
			x := s.pos.X
			state = walk()
			slide += s.pos.X - x
			click, secondary := s.combatInput(dt, padMotion{walk: stick, primary: attackButton{held: d.playerWait > dt, released: d.playerWait <= dt}})
			s.fight(dt, &state, click, secondary)
			step := s.pos.X - x
			if isCombo(state) && state != move {
				t.Fatalf("held stick and R1: step %.3f, state %v", step, state)
			}
			s.updatePlayerPose(s.actor, state, rl.NewVector3(step, 0, 0), dt, s.actor.class.meleeRate())
			if isCombo(state) && s.actor.motion.stepContacts != ([2]bool{}) {
				t.Fatal("walking steps during a ground swing")
			}
		}
		if abs32(slide-meleeSlideDistance) > .001 || abs32(s.pos.X-startX-slide-authored) > .001 {
			t.Fatalf("held stick: moved %.3f m, want %.3f from the clip plus %.3f of slide (got %.3f)", s.pos.X-startX, authored, meleeSlideDistance, slide)
		}
		t.Logf("%s %s: avance %.3f m, deslizamiento adicional %.3f m", s.actor.class.id, clip, s.pos.X-startX-slide, slide)
	}
	beforeWalk := s.pos
	if walk() != striding || s.pos.X <= beforeWalk.X {
		t.Fatal("held stick did not resume walking after the cut")
	}
	checkSwingSteering(t, s)

	// Change heading after each confirmed hit, through the wave combat
	// path that actually resolves multiple living enemies in one frame.
	s.pos = rl.Vector3{}
	d.resetChain()
	wave := &waveRun{data: &rkassets.WaveStage{Limit: 60}}
	s.level.waves = wave
	// Place one opponent in reach for each turn. A walking combo cannot
	// cover the several metres between opponents that a running combo did.
	directions := []rl.Vector3{{X: 1}, {Z: 1}, {X: -1}, {Z: -1}}
	for i := range combo {
		pos := rl.Vector3Scale(directions[i], 12)
		if i == 0 {
			pos = directions[i]
		}
		wave.enemies = append(wave.enemies, stageCreature{dummy: true, encounter: encounter{
			pos: pos, enemyHP: 100, model: d.model, motion: d.motion, bodyClip: d.idleClip(),
		}})
	}
	target, presses := 0, 0
	for frame := 0; frame < 500 && target < len(combo); frame++ {
		enemy := &wave.enemies[target]
		stick = directions[target]
		before := s.pos
		state = walk()
		press := frame == 0 || presses < len(combo) && !d.comboQueued && d.comboBranchAt > 0 && d.playerWait <= d.comboBranchAt+.05
		if press {
			presses++
		}
		click, secondary = s.combatInput(dt, padMotion{walk: stick, primary: attackButton{pressed: press, held: press}})
		wave.update(s, dt, &state, click, secondary, false)
		s.updatePlayerPose(s.actor, state, rl.Vector3Subtract(s.pos, before), dt, s.actor.class.meleeRate())
		if state == combo[target] && floorDistance(enemy.pos, s.pos) > 8 {
			enemy.pos = rl.Vector3Add(s.pos, stick)
		}
		if enemy.enemyHP < 100 {
			if enemy.lastBlade == nil || enemy.lastBlade.move != combo[target] {
				t.Fatalf("target %d missed its intended cut", target+1)
			}
			enemy.pos = rl.Vector3Add(s.pos, rl.Vector3Scale(stick, 12))
			target++
		}
	}
	if target != len(combo) || presses != len(combo) {
		t.Fatalf("redirected combo: %d targets hit with %d presses", target, presses)
	}
	for i, e := range wave.enemies {
		damage := s.actor.class.hitDamage(35, combo[i], e.foe())
		if e.enemyHP != 100-damage {
			t.Fatalf("target %d: %d HP, want one hit for %d", i+1, e.enemyHP, damage)
		}
	}
	// With no movement input, turn the camera between buffered attacks.
	// Both the next cut and its weapon boxes must take the new heading.
	s.level.waves, stick, s.pos = nil, rl.Vector3{}, rl.Vector3{}
	d.playerWait, d.playerAttack = 0, standing
	d.resetChain()
	headings := []float32{90, -90, 0, 135}
	presses = 0
	for frame := 0; frame < 500 && (presses < len(combo) || d.playerWait > 0); frame++ {
		press := frame == 0 || presses < len(combo) && !d.comboQueued && d.comboBranchAt > 0 && d.playerWait <= d.comboBranchAt+.1
		if press {
			s.yaw = float64(headings[presses]) * rl.Deg2rad
			presses++
		}
		state = walk()
		previous := d.playerAttack
		click, secondary = s.weaponButtons(press, false, false)
		s.fight(dt, &state, click, secondary)
		if d.playerAttack != previous && (d.playerAttack != combo[presses-1] || abs32(s.poseFacing()-headings[presses-1]) > .01) {
			t.Fatalf("camera R1 %d: move %d, blade heading %.2f", presses, d.playerAttack, s.poseFacing())
		}
		s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
	}
	if presses != len(combo) || d.playerAttack != combo[len(combo)-1] {
		t.Fatal("camera-directed combo did not reach its final hit")
	}
	for i, move := range combo {
		s.land(rl.Vector3{})
		d.resetChain()
		for j := 0; j <= i; j++ {
			s.swing(d)
		}
		if d.playerAttack != move || d.blade == nil {
			t.Fatalf("missing ground cut %d before jump", i+1)
		}
		d.comboQueued = true
		state = s.movePlayer(stick, dt, travelSpeed, true)
		s.fight(dt, &state, false, false)
		if state != airborne || s.pos.Y <= 0 || d.comboQueued || d.blade != nil || d.playerWait != 0 {
			t.Fatalf("jump did not interrupt cut %d on takeoff", i+1)
		}
		s.fight(dt, &state, true, false)
		if state != jumpStrike || d.blade == nil || d.blade.move != jumpStrike {
			t.Fatalf("fresh R1 after cut %d did not start an aerial strike", i+1)
		}
	}
}

func checkSwingSteering(t *testing.T, s *scene) {
	t.Helper()
	d := &s.level.duel
	for _, hz := range []int{30, 120} {
		dt := 1 / float32(hz)
		s.pos, s.yaw = rl.Vector3{}, 177*math.Pi/180
		d.resetChain()
		state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
		click, alt := s.combatInput(dt, padMotion{primary: attackButton{pressed: true, held: true}})
		s.fight(dt, &state, click, alt)
		if state != meleeStrike {
			t.Fatal("expected opening R1", state)
		}
		start := s.facing
		var largest float64
		for frame := 0; d.playerWait > 0; frame++ {
			stick := rl.Vector3{X: -1}
			if frame >= hz/4 {
				// Rotate the stick rapidly, alternating with camera-only turns.
				stick = [...]rl.Vector3{{Z: 1}, {X: 1}, {}, {Z: -1}, {X: -1}}[frame%5]
				s.yaw += .7
			}
			previous, pos := s.facing, s.pos
			state = s.movePlayer(stick, dt, travelSpeed, false)
			s.fight(dt, &state, false, false)
			s.updatePlayerPose(s.actor, state, rl.Vector3Subtract(s.pos, pos), dt, s.actor.class.meleeRate())
			offset := math.Abs(math.Remainder(float64(s.facing-start), 360))
			step := math.Abs(math.Remainder(float64(s.facing-previous), 360))
			if offset > 8.001 || step > 45*float64(dt)+.001 || math.Abs(math.Remainder(float64(s.poseFacing()-s.facing), 360)) > .001 {
				t.Fatalf("%d Hz: swing turned %.2f° in a frame, %.2f° from start, pose %.2f°", hz, step, offset, s.poseFacing())
			}
			largest = max(largest, offset)
		}
		if largest < 7.99 {
			t.Fatalf("%d Hz: intended correction reached only %.2f°", hz, largest)
		}
	}
	s.yaw = 0
}

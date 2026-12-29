package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Exercise actual attack edges, weapon windows, damage and the victim's rendered
// skeleton. Keep all OpenGL work on the window thread, including each target.
func TestV292NinjaTargets(t *testing.T) {
	testPrimaryTargets(t, []int{2})
}

func TestV292OtherPrimaryTargets(t *testing.T) {
	testPrimaryTargets(t, []int{0, 1, 3, 4})
}

func testPrimaryTargets(t *testing.T, heroes []int) {
	t.Helper()
	withPracticeHeroes(t, heroes, func(t *testing.T, s *scene) {
		checkChargeWalk(t, s)
		checkPrimaryTargets(t, s)
		checkNakLanding(t, s)
		checkAerialRecovery(t, s)
	})
}

func withPracticeHeroes(t *testing.T, heroes []int, check func(*testing.T, *scene)) {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(640, 400, "Pruebas de combate")
	defer rl.CloseWindow()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	s := scene{smc: classes[heroes[0]].body(), shader: shader, progressDir: t.TempDir(), mouseLook: true, effects: &effectBank{}}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer func() { s.level.unload() }()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer func() { s.actor.unload() }()
	if err := s.openPractice(s.level.levelPack); err != nil {
		t.Fatal(err)
	}
	for _, index := range heroes {
		if s.actor.class != &classes[index] {
			if err := s.selectClass(index); err != nil {
				t.Fatal(err)
			}
		}
		t.Log(classes[index].label)
		check(t, &s)
	}
}

// F3 retains the current target. Put away the dummy before measuring
// an unobstructed stride. Trials against a target place it explicitly.
func clearPracticeLane(t *testing.T, s *scene) {
	t.Helper()
	if s.level.duel.active {
		if err := s.togglePracticeTarget(); err != nil {
			t.Fatal(err)
		}
	}
}

func checkChargeWalk(t *testing.T, s *scene) {
	t.Helper()
	clearPracticeLane(t, s)
	const dt = float32(1. / 60)
	origin, yaw, facing := s.pos, s.yaw, s.facing
	s.yaw = 0
	m := s.actor.motion
	readyClip := "Swing_Standby"
	if m.play.ClipTime(readyClip) == 0 {
		readyClip = "Swing_Draw"
	}
	wait := int(m.play.ClipTime("Swing_Draw")/dt) + 30
	var plants [2]int
	for frame := range wait + 210 {
		input := rl.Vector3{}
		switch {
		case frame >= wait && frame < wait+75:
			input.X = 1
		case frame >= wait+75 && frame < wait+150:
			input.Z = 1
		}
		before := s.pos
		state := s.movePlayer(input, dt, s.classSpeed(runSpeed), false)
		click, alt := s.combatInput(dt, padMotion{secondary: attackButton{pressed: frame == 0, held: true}})
		if click || alt {
			t.Fatal("walking fired the charged attack before release")
		}
		if s.level.duel.chargeTime >= chargeHoldDelay {
			state = drawingStrike
		}
		travel := rl.Vector3Subtract(s.pos, before)
		s.updatePlayerPose(s.actor, state, travel, dt, 1)
		if frame >= wait {
			if m.play.Name() != readyClip || s.facing != 0 || rl.Vector3Distance(travel, rl.Vector3Scale(input, dt*s.aimedWalkSpeed())) > .001 {
				t.Fatal("charging lost its stance, heading or walking pace", frame, m.play.Name(), s.facing, travel)
			}
		}
		if input != (rl.Vector3{}) {
			for side, planted := range m.stepContacts {
				if planted {
					plants[side]++
				}
			}
		}
		if frame == wait+74 || frame == wait+149 {
			if plants[0] == 0 || plants[1] == 0 {
				t.Fatal("feet did not alternate while charging", frame, plants)
			}
			plants = [2]int{}
		}
	}
	s.combatInput(dt, padMotion{secondary: attackButton{released: true}})
	if s.level.duel.request != chargedStrike {
		t.Fatal("walking or stopping cancelled the charged release")
	}
	s.level.duel.request = standing
	s.pos, s.yaw, s.facing = origin, yaw, facing
}

func checkAerialRecovery(t *testing.T, s *scene) {
	t.Helper()
	const dt = float32(1. / 60)
	origin := s.pos
	m := s.actor.motion
	for _, slot := range []int{1, 0} {
		s.actor.equip(slot)
		// A model can enter the arena from the animation viewer.
		m.play.Select("Choice_Idle00")
		m.paused = true
		for range 65 {
			s.updatePlayerPose(s.actor, standing, rl.Vector3{}, dt, 1)
			if m.paused || m.play.Name() != s.actor.gear().clipPrefix+"_Stand" {
				t.Fatal("resting hero kept the preview pose", m.play.Name())
			}
			for _, foot := range []string{"L_Toe", "R_Toe"} {
				toe, ok := m.play.BonePose(foot)
				if !ok || abs32(toe[1][3]) > .02 {
					t.Fatal(m.play.Name(), foot, "not planted", toe[1][3])
				}
			}
		}
	}
	for _, height := range []float32{0, 12} {
		s.land(origin)
		s.pos.Y += height
		d := &s.level.duel
		d.playerWait, d.playerAttack = 0, standing
		d.resetChain()
		attacked, descending := false, false
		live := m.play.ClipFlagWindows("Swing_Jumping", "HIT_Flag")
		for frame := range 240 {
			state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, frame == 0)
			click, secondary := s.weaponButtons(frame == 10, false, false)
			s.fight(dt, &state, click, secondary)
			s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
			s.sampleSwingTrail(s.actor, state, dt)
			wantFire := state == jumpStrike && (s.actor.class.id == "swordman" || s.actor.class.id == "blacksmith" || s.actor.class.id == "battlebow")
			if len(live) > 0 {
				wantFire = wantFire && m.time < float64(live[len(live)-1][1])
			} else {
				wantFire = wantFire && d.playerWait > d.impactAt
			}
			if s.weaponBurning() != wantFire {
				t.Fatalf("%s: unexpected airborne weapon fire in %s", s.actor.class.id, m.play.Name())
			}
			if state == jumpStrike {
				attacked = true
			}
			if !attacked {
				continue
			}
			if height == 0 && (m.state == landing || m.state == airborne) {
				t.Fatalf("%s: second fall after aerial R1: %s", s.actor.class.label, m.play.Name())
			}
			if m.state == airborne {
				descending = true
				if !s.jumping || m.time != m.play.LastFrameTime() {
					t.Fatal("mid-air recovery restarted takeoff", m.play.Name(), m.time)
				}
			}
		}
		if !attacked || s.jumping || m.state != standing || descending != (height > 0) {
			t.Fatal("incomplete aerial recovery", height, m.play.Name())
		}
	}
	// Land with Swing_Jumping still recovering, then jump again on the
	// first grounded frame. Only a fresh R1 may start another attack.
	s.land(origin)
	rejumped := false
	var takeoffClip string
	for frame := range 180 {
		jumpAgain := frame > 10 && !s.jumping && !rejumped
		state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, frame == 0 || jumpAgain)
		click, secondary := s.weaponButtons(frame == 10, false, false)
		s.fight(dt, &state, click, secondary)
		s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, 1)
		if frame == 0 {
			takeoffClip = m.play.Name()
			if !strings.HasSuffix(takeoffClip, "Jump") {
				t.Fatal("missing takeoff clip", takeoffClip)
			}
		}
		if jumpAgain {
			rejumped = true
			if !s.jumping || m.state != airborne || m.play.Name() != takeoffClip || m.time > float64(dt) || s.level.duel.blade != nil {
				t.Fatalf("new jump inherited the previous strike: %s at %.3f", m.play.Name(), m.time)
			}
		}
		if rejumped && s.jumping && m.state != airborne {
			t.Fatalf("playing %s during the second jump", m.play.Name())
		}
	}
	if !rejumped || s.jumping || m.state != standing {
		t.Fatal("second jump did not complete")
	}
	s.land(origin)
}

func checkPrimaryTargets(t *testing.T, s *scene) {
	t.Helper()
	const dt = float32(1. / 60)
	n := map[string]int{"ninja": 4, "swordman": 3, "battlebow": 2, "mage": 2, "blacksmith": 2}[s.actor.class.id]
	lights := []movementState{meleeStrike, comboTwo, comboThree, comboFour}[:n]
	knockdown := s.actor.class.id == "ninja" || s.actor.class.id == "swordman" || s.actor.class.id == "blacksmith"
	spawn := s.pos
	for _, target := range practiceTargets() {
		s.pos = spawn
		if err := s.startPracticeTarget(&target); err != nil {
			t.Errorf("%s: %v", target.id, err)
			continue
		}
		d := &s.level.duel
		origin, near := s.pos, d.pos
		// Test each prefix, a late follow-up, then a full combo out of reach.
		for trial := 1; trial <= n+2; trial++ {
			count := min(trial, n)
			far := trial == n+2
			s.pos = origin
			d.pos = near
			if far {
				// Repeat the full combo facing the same target but well
				// outside the combined reach of the weapon and the body.
				d.pos = rl.Vector3Add(near, rl.Vector3Scale(rl.Vector3Normalize(rl.Vector3Subtract(near, s.pos)), 16))
			}
			d.playerAttack, d.playerWait, d.reactionClip = standing, 0, ""
			d.knockedDown = false
			d.resetChain()
			d.motion.play.Select(d.idleClip())
			d.motion.time = 0
			d.motion.sample(d.model)
			d.body = bodyPose{}
			var hits []movementState
			var swings []movementState
			reactions := 0
			var impactPose []contactBox
			presses := 0
			sawFire := false
			previousState := standing
			for frame := 0; frame < 240; frame++ {
				window := d.comboBranchAt + .1
				if trial == n+1 {
					window = d.comboBranchAt - .1
				}
				press := frame == 0 || presses < count && d.playerWait > 0 && !d.comboQueued && d.playerWait <= window
				if press {
					presses++
				}
				input := padMotion{primary: attackButton{held: press || count == 1, pressed: press}}
				click, secondary := s.combatInput(dt, input)
				before, move := d.practice.hits, d.playerAttack
				state := standing
				s.effects.pending = s.effects.pending[:0]
				s.fight(dt, &state, click, secondary)
				sounded := slices.ContainsFunc(s.effects.pending, func(e soundEvent) bool { return e.cue == "action/hit02" })
				if sounded != (d.practice.hits > before) {
					t.Fatalf("%s: impact sound without matching damage on %s", target.id, comboClip(move))
				}
				s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
				if target.id == "nak" {
					s.sampleSwingTrail(s.actor, state, dt)
					if s.weaponBurning() {
						if !knockdown || state != lights[n-1] {
							t.Fatal("normal cut ignited the weapon", s.actor.class.id, state)
						}
						sawFire = true
					}
				}
				if isCombo(state) && (len(swings) == 0 || swings[len(swings)-1] != state) {
					if len(swings) > 0 && previousState != swings[len(swings)-1] {
						t.Fatalf("%s: idle between cuts %v and %v", target.id, previousState, state)
					}
					swings = append(swings, state)
					if clip := s.actor.motion.play.Name(); clip != comboClip(state) {
						t.Errorf("%s move %d: playing %q, want %q", target.id, state, clip, comboClip(state))
					}
				}
				if d.practice.hits > before {
					hits = append(hits, move)
					impactPose = slices.Clone(d.bodyBoxes())
					if len(s.level.combatFX.contacts) == 0 || d.practice.lastDamage != s.actor.class.hitDamage(35, move, d.foe()) || !strings.Contains(d.motion.play.Name(), "Struck_") {
						t.Errorf("%s move %d: damage %d, pose %q", target.id, move, d.practice.lastDamage, d.motion.play.Name())
					}
					if target.id == "nak" && d.knockedDown != (knockdown && move == lights[n-1]) {
						t.Errorf("unexpected knockdown on %s", comboClip(move))
					}
				}
				previousState = state
				if impactPose != nil && d.motion.time > 0 && strings.Contains(d.motion.play.Name(), "Struck_") && !slices.Equal(impactPose, d.bodyBoxes()) {
					reactions++
					impactPose = nil
				}
				if presses == count && d.playerWait == 0 && !d.comboQueued {
					break
				}
			}
			want := lights[:count]
			if target.id == "nak" && sawFire != (knockdown && count == n) {
				t.Fatal("weapon fire does not match the final knockdown swing", s.actor.class.id, swings)
			}
			if !slices.Equal(swings, want) || presses != count || d.playerWait != 0 {
				t.Errorf("%s: %d presses, swings %v, recovery %.3f; want %v", target.id, presses, swings, d.playerWait, want)
			}
			if far {
				want = nil
			}
			if !slices.Equal(hits, want) || reactions != len(want) {
				t.Errorf("%s trial %v: impacts %v, animated reactions %d, want %v", target.id, trial, hits, reactions, want)
			}
		}
		if target.id == "blacksmith" {
			s.pos, d.pos = origin, near
			if !d.motion.play.Select("Guard") {
				t.Fatal("missing blacksmith guard pose")
			}
			d.motion.time = 0
			d.motion.sample(d.model)
			hp := d.enemyHP
			last := lights[n-1]
			q := combatSample{boxes: d.bodyBoxes(), window: &bladeWindow{move: last}}
			s.swingContact(d, last, true, q)
			flashes := s.level.combatFX.contacts
			if d.enemyHP != hp || d.knockedDown || len(flashes) == 0 || !flashes[len(flashes)-1].blocked {
				t.Fatal("last hit passed a frontal guard")
			}
			d.facing += 180
			q.window = &bladeWindow{move: last}
			s.swingContact(d, last, true, q)
			flashes = s.level.combatFX.contacts
			if d.enemyHP >= hp || d.knockedDown != knockdown || len(flashes) == 0 || flashes[len(flashes)-1].blocked {
				t.Fatal("incorrect finisher against a guard facing away")
			}
			// Isolate the victim's response to a connecting aerial R1.
			d.knockedDown, d.reactionClip, s.jumping = false, "", true
			q.window = &bladeWindow{move: jumpStrike}
			s.swingContact(d, jumpStrike, true, q)
			airDown := s.actor.class.id == "swordman" || s.actor.class.id == "battlebow" || s.actor.class.id == "blacksmith"
			if d.lastBlade != q.window || d.knockedDown != airDown {
				t.Fatal("incorrect aerial hit response")
			}
			s.jumping = false
		}
	}
	if s.actor.class.id != "ninja" { // TestV292Practice already exercises her controls.
		s.pos = spawn
		if err := s.startPracticeTarget(nil); err != nil {
			t.Fatal(err)
		}
		d := &s.level.duel
		var rose, trail bool
		for frame := 0; frame < 900 && d.practice.hits < 2*n; frame++ {
			state := s.movePlayer(d.practice.walkInput(s), dt, travelSpeed, false)
			at := s.pos
			click, secondary := d.practice.input(s, dt)
			if at != s.pos {
				t.Fatal("demo attack input repositioned the hero", at, s.pos)
			}
			hits, move := d.practice.hits, d.playerAttack
			s.fight(dt, &state, click, secondary)
			s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
			s.sampleSwingTrail(s.actor, state, dt)
			rose = rose || d.motion.play.Name() == "Rise_Front"
			trail = trail || s.level.combatFX.edges >= 2
			if d.practice.hits > hits && move != lights[hits%n] {
				t.Fatalf("demo hit %d played %s", hits+1, comboClip(move))
			}
		}
		if d.practice.hits != 2*n || rose != knockdown || !trail {
			t.Fatalf("demo: hits=%d rise=%v trail=%v", d.practice.hits, rose, trail)
		}
		checkFirstLink(t, s)
		if err := s.togglePracticeTarget(); err != nil {
			t.Fatal(err)
		}
		d.playerAttack, d.playerWait = standing, 0
		checkPrimaryControls(t, s, lights)
		s.land(spawn)
	}
}

func checkNakLanding(t *testing.T, s *scene) {
	t.Helper()
	from := s.pos
	if err := s.startPracticeTarget(nil); err != nil {
		t.Fatal(err)
	}
	d := &s.level.duel
	for _, offset := range []float32{0, .7} {
		s.pos = d.pos
		s.pos.X += offset
		s.pos.Y += d.movementBody().height + .5
		s.jumping, s.verticalSpeed = true, 0
		for frame := 0; s.jumping && frame < 180; frame++ {
			before := s.pos
			var toward rl.Vector3
			if offset != 0 {
				s.yaw = 0
				toward = rl.NewVector3(d.pos.X-s.pos.X, 0, d.pos.Z-s.pos.Z)
				toward = rl.Vector3Normalize(toward)
			}
			s.movePlayer(toward, 1./60, travelSpeed, false)
			if floorDistance(before, s.pos) > travelSpeed/60+.001 {
				t.Fatal("landing displaced the hero in a single step", before, s.pos)
			}
		}
		if s.jumping || abs32(s.pos.Y-d.pos.Y) > .01 || floorDistance(s.pos, d.pos) < s.heroBody().radius+d.foe().radius {
			t.Fatal("hero did not land on the floor beside the Nak", s.pos, d.pos)
		}
	}
	s.land(from)
}

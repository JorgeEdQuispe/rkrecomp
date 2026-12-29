package main

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func checkWeaponChange(t *testing.T, s *scene, slot int) {
	t.Helper()
	a := s.actor
	m := a.motion
	s.switchWeapon()
	clip := [2]string{"ChangeTo_Weapon01", "ChangeTo_Weapon02"}[slot]
	if !a.changingWeapon() || m.play.Name() != clip || a.weaponInHand(slot) || !a.weaponInHand(1-slot) {
		t.Fatal(a.class.id, "incorrect initial pose for", clip, m.play.Name())
	}
	s.switchWeapon()
	stow, draw := m.switchAt[1-slot], m.switchAt[slot]
	if !(0 < stow && stow < draw && draw < m.play.Duration()) {
		t.Fatal(a.class.id, clip, "missing stow/draw markers", stow, draw)
	}
	m.update(a.model, float32((stow+draw)/2), 1, standing, s.pos, s.facing)
	if a.weaponInHand(0) || a.weaponInHand(1) {
		t.Fatal(a.class.id, clip, "weapon still in the hand between markers")
	}
	if a.class.id == "battlebow" {
		bow, ok := a.weaponPose(1)
		left, _ := m.play.BonePose("L_Weapon")
		if a.arrow.MeshCount == 0 || !ok || bow != left {
			t.Fatal("missing arrow or bow in the wrong hand")
		}
		pose, ok := a.weaponPose(0)
		sheath, _ := m.play.BonePose("Weapon01_OFF")
		if !ok || pose != sheath {
			t.Fatal("archer's dirk did not meet its sheath")
		}
	}
	m.update(a.model, float32(m.play.Duration()), 1, standing, s.pos, s.facing)
	if a.changingWeapon() || !a.weaponInHand(slot) || a.weaponSlot != slot || m.play.Name() != a.gear().clipPrefix+"_Stand" {
		t.Fatal(a.class.id, "did not finish", clip)
	}
}

func TestV292BowGrip(t *testing.T) {
	withPracticeHeroes(t, []int{guideArcher}, func(t *testing.T, s *scene) {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		for _, a := range []*geometry{s.actor, s.actor.chaosForm} {
			a.equip(1)
			play := a.motion.play
			chaos := a == s.actor.chaosForm
			clips := []string{"Bow_Stand", "Bow_MoveForward", "Bow_MoveLeft", "Bow_TurnRight", "Bow_Jump", "Range_Draw", "Range_Standby", "Range_Shoot"}
			if chaos {
				clips = append(clips, "Range_Draw_R", "Range_Standby_R", "Range_Shoot_R", "Swing_Invincible")
			}
			for _, clip := range clips {
				if !play.Select(clip) {
					t.Fatalf("missing %s (Chaos=%t)", clip, chaos)
				}
				for i := range 13 {
					play.Sample(play.LastFrameTime() * float64(i) / 12)
					left, ok := play.BonePose("L_Weapon")
					bow, shown := a.weaponPose(1)
					if !ok || !shown || bow != left || a.weaponTransform(a.gear()) != rl.MatrixMultiply(affineMatrix(left), a.model.Transform) {
						t.Fatalf("%s sample %d (Chaos=%t): bow left its grip", clip, i, chaos)
					}
					arrow, held := a.heldArrowPose()
					right, found := play.BonePose("Weapon02_ON")
					if held != (!chaos && clip != "Range_Shoot") || held && (!found || arrow != affineMatrix(right)) {
						t.Fatalf("%s sample %d (Chaos=%t): unexpected nocked arrow", clip, i, chaos)
					}
				}
			}
		}
	})
}

func TestV292MaulHandOff(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original smith animations")
	}
	file, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, class := range classes {
		if class.id != "blacksmith" {
			continue
		}
		play, err := pack.NewPlayback(class.body(), nil)
		if err != nil {
			t.Fatal(err)
		}
		g := geometry{class: &class, motion: &actorMotion{play: play}}
		g.model.Transform = rl.MatrixIdentity()
		for _, move := range []movementState{meleeStrike, comboTwo, chargedStrike, chaosPrayer} {
			if !g.motion.selectMovement(move) {
				t.Fatal("missing smith attack", move)
			}
			var leftFrames, rightFrames int
			for frame := 0; frame <= 120; frame++ {
				play.Sample(play.LastFrameTime() * float64(frame) / 120)
				marker, _ := play.BonePose("Weapon01_Hand_Switch")
				bone := "Weapon01_ON_R"
				if marker[1][3] < 0 {
					bone = "Weapon01_ON_L"
					leftFrames++
				} else {
					rightFrames++
				}
				want, ok := play.BonePose(bone)
				pose, shown := g.weaponPose(0)
				if !ok || !shown || pose != want || g.weaponTransform(&class.gear[0]) != affineMatrix(want) {
					t.Fatalf("%s at sample %d: maul or trail missed %s", play.Name(), frame, bone)
				}
			}
			if leftFrames == 0 || rightFrames == 0 {
				t.Fatal(play.Name(), "did not pass the maul between hands")
			}
		}
	}
}

func TestStairCamera(t *testing.T) {
	for _, fps := range []int{12, 60, 144} {
		s := scene{radius: 5, onFloor: true, level: &geometry{collisionMeshes: []collisionMesh{}}}
		dt := 1 / float32(fps)
		s.followCamera(dt)
		for _, direction := range []float32{1, -1} {
			for range 8 {
				s.pos.Y += .3 * direction
				for frame := 0; frame < max(1, fps/8); frame++ {
					before := s.target.Y
					s.pos.X += dt * 7
					s.followCamera(dt)
					if frame == 0 && abs32(s.target.Y-before) >= .3 || s.target.X != s.pos.X || abs32(s.target.Y-s.pos.Y-1) > .66 {
						t.Fatal("stair follow", fps, direction, s.target, s.pos)
					}
				}
			}
			for range fps {
				s.followCamera(dt)
			}
			if abs32(s.target.Y-s.pos.Y-1) > .001 {
				t.Fatal("camera did not settle", fps)
			}
		}
	}
}

func TestIcefieldStairTraversal(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original Icefield collision meshes")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(640, 400, "Icefield stair traversal")
	defer rl.CloseWindow()
	id, err := arenaIndex("Icefield")
	if err != nil {
		t.Fatal(err)
	}
	s := scene{arenaIndex: id, radius: 5}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	s.yaw = 0
	for _, fps := range []int{12, 60, 144} {
		for _, speed := range []float32{travelSpeed, runSpeed} {
			s.pos = rl.NewVector3(-5, 0, 23)
			for _, direction := range []float32{-1, 1} {
				dt := 1 / float32(fps)
				for range int(7.5/(speed*dt)) + 1 {
					state := s.movePlayer(rl.NewVector3(0, 0, direction), dt, speed, false)
					s.followCamera(dt)
					draw := s.playerDrawPos()
					// Icefield's lower flight: ten 0.4 m risers spaced
					// 0.6 m apart. The model crosses their edges continuously.
					want := max(0, min(4, (22.3-draw.Z)*2/3))
					if state != striding || abs32(draw.Y-want) > .025 {
						t.Fatalf("%d FPS, dir %g, speed %g: physics %v, model y %.3f, want %.3f; state %d", fps, direction, speed, s.pos, draw.Y, want, state)
					}
				}
				if direction < 0 && abs32(s.pos.Y-4) > .01 || direction > 0 && abs32(s.pos.Y) > .01 {
					t.Fatal("did not traverse flight", s.pos)
				}
			}
		}
	}
}

// Cage's wooden ramp rises from (-33,-8,3) to (-33,0,14).
// The room floor underneath is valid collision geometry: checking only
// the final landing position misses the frame where the player tunnels.
func TestCageRampContact(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires Cage and the v292 mage")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(640, 400, "Cage ramp contact")
	defer rl.CloseWindow()
	s := scene{smc: standardMage, radius: 5, pitch: .2}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	s.actor.equip(1)
	for _, fps := range []int{12, 30, 60, 144} {
		dt := 1 / float32(fps)
		for _, route := range []string{"run", "jump attack", "run off ledge"} {
			s.spawn()
			s.yaw = 0
			s.pos = rl.NewVector3(-33, -8, 3)
			if route == "run off ledge" {
				s.pos = rl.NewVector3(-29.9, 0, 14.15)
			}
			s.level.duel = encounter{}
			var airborneSeen, landed, attacked bool
			for frame := 0; frame < fps*3/2; frame++ {
				input := rl.NewVector3(0, 0, 1)
				if route == "run off ledge" {
					input = rl.Vector3Normalize(rl.NewVector3(-1, 0, .5))
					if frame < fps*5/12 {
						input = rl.NewVector3(0, 0, -1)
					}
				}
				jump := route == "jump attack" && frame == fps/4
				state := s.movePlayer(input, dt, runSpeed, jump)
				s.fight(dt, &state, s.primaryAttack(jump, false), false)
				s.actor.motion.update(s.actor.model, dt, 1, state, s.pos, s.facing)
				attacked = attacked || state == jumpStrike
				landed = landed || airborneSeen && !s.jumping
				airborneSeen = airborneSeen || s.jumping
				p := s.pos
				if p.X >= -36 && p.X <= -30 && p.Z >= 3 && p.Z <= 14 && p.Y < (p.Z-14)*8/11-.002 {
					t.Fatalf("%s at %d FPS, frame %d: feet inside ramp at %v", route, fps, frame, p)
				}
			}
			if route == "run" && airborneSeen || route != "run" && (!airborneSeen || !landed) || route == "jump attack" && !attacked {
				t.Fatalf("%s at %d FPS: airborne=%t landed=%t attack=%t", route, fps, airborneSeen, landed, attacked)
			}
			if route != "run off ledge" && (s.pos.Z < 14 || abs32(s.pos.Y) > .01) {
				t.Fatalf("%s at %d FPS: did not reach the upper landing: %v", route, fps, s.pos)
			}
		}
	}
}

func TestUndergroundRampSideEntry(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the original Underground bridge")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(400, 320, "Underground ramp contact")
	defer rl.CloseWindow()
	id, err := arenaIndex("Underground")
	if err != nil {
		t.Fatal(err)
	}
	s := scene{arenaIndex: id}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	for _, fps := range []int{12, 30, 60, 144} {
		for _, side := range []float32{-1, 1} {
			for _, end := range []float32{-1, 1} {
				// Step onto the narrow bridge diagonally, then run uphill.
				// At 60 FPS the side is below step height at entry but the
				// deck is above it at the end of the very same step.
				s.pos = rl.NewVector3(side*1.093, 0, end*15.223)
				s.jumping = false
				input := rl.Vector3Normalize(rl.NewVector3(-.523*side, 0, -.852*end))
				for range fps / 2 {
					if abs32(s.pos.X) < .8 {
						input = rl.NewVector3(0, 0, -end)
					}
					s.travel(input, 1/float32(fps), runSpeed, false)
					deck := (16 - abs32(s.pos.Z)) * 4 / 9
					if abs32(s.pos.X) < 1 && abs32(s.pos.Y-deck) > .002 {
						t.Fatalf("%d FPS: feet at %v, deck at %.3f", fps, s.pos, deck)
					}
				}
				if s.pos.Y < 2 || s.jumping {
					t.Fatalf("%d FPS: blocked on the approach: %v", fps, s.pos)
				}
				// At the higher end of the same face, refuse the step.
				s.pos = rl.NewVector3(side*1.093, 0, end*13)
				for range fps / 2 {
					s.travel(rl.NewVector3(-side, 0, 0), 1/float32(fps), runSpeed, false)
				}
				if abs32(s.pos.X) < 1 || abs32(s.pos.Y) > .002 {
					t.Fatalf("%d FPS: crossed tall side at %v", fps, s.pos)
				}
			}
		}
	}
}

func TestV292FootContacts(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 animations")
	}
	file, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, class := range classes {
		for _, chaos := range []bool{false, true} {
			path := class.body()
			if chaos {
				path = "modelssv/players/" + class.id + "/chaos/" + class.id + ".smc"
			}
			play, err := pack.NewPlayback(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			var clips []string
			for slot, gear := range class.gear {
				if chaos && (class.id == "battlebow") != (slot == 1) {
					continue
				}
				clips = append(clips, gear.clipPrefix+"_MoveForward")
			}
			if class.id == "blacksmith" && !chaos {
				for _, suffix := range strideClips {
					clips = append(clips, "Guard"+suffix)
				}
			}
			if class.id == "ninja" && !chaos {
				clips = append(clips, "Range_Shoot_Run")
			}
			for _, clip := range clips {
				if !play.Select(clip) {
					t.Fatal(path, clip)
				}
				for _, fps := range []int{12, 60} {
					var count [2]int
					// Two seconds at wall-clock speed; sweep over frame boundaries.
					for frame := 1; frame <= 2*fps; frame++ {
						t0, t1 := float64(frame-1)/float64(fps), float64(frame)/float64(fps)
						hits := play.FootContacts(t0, t1)
						for foot, hit := range hits {
							if !hit {
								continue
							}
							count[foot]++
							// At least one pose during this display frame must
							// have its toe close to the ground.
							lowest := float32(1)
							for i := 0; i <= 12; i++ {
								play.Sample(t0 + (t1-t0)*float64(i)/12)
								pose, _ := play.BonePose([2]string{"L_Toe", "R_Toe"}[foot])
								lowest = min(lowest, pose[1][3])
							}
							if lowest > .065 {
								t.Fatal("airborne footstep", path, clip, foot, lowest)
							}
						}
					}
					if chaos && class.id == "mage" {
						if count != [2]int{} {
							t.Fatal("hovering mage", count)
						}
					} else if min(count[0], count[1]) < 2 || abs32(float32(count[0]-count[1])) > 1 {
						t.Fatal("missing plants", path, clip, fps, count)
					}
				}
			}
		}
	}
}

func TestCageGuardMovement(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(640, 400, "Cage guard test")
	defer rl.CloseWindow()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	s := scene{shader: shader, progressDir: t.TempDir()}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	defer func() { s.actor.unload() }()
	start := s.pos
	const guardFacing float32 = 42
	for i := range classes {
		s.smc = classes[i].body()
		if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
			t.Fatal(err)
		}
		if err := s.actor.prepareChaos(shader); err != nil {
			t.Fatal(err)
		}
		for _, chaos := range []bool{false, true} {
			if chaos {
				s.level.setChaosTime(20)
			} else {
				s.level.setChaosTime(0)
			}
			actor := s.activeActor()
			if (actor == s.actor.chaosForm) != chaos {
				t.Fatalf("%s: forma activa incorrecta (Chaos=%t)", classes[i].id, chaos)
			}
			slots := 1
			if !chaos {
				slots = 2
			}
			for slot := 0; slot < slots; slot++ {
				if !chaos {
					actor.equip(slot)
				}
				for _, tc := range []struct {
					x, z float32
					clip string
				}{
					{0, 0, "Guard"}, {0, -1, "Guard_MoveForward"}, {0, 1, "Guard_MoveBackward"},
					{-1, 0, "Guard_MoveLeft"}, {1, 0, "Guard_MoveRight"},
					{-1, -1, "Guard_MoveForwardLeft"}, {1, -1, "Guard_MoveForwardRight"},
					{-1, 1, "Guard_MoveBackwardLeft"}, {1, 1, "Guard_MoveBackwardRight"},
				} {
					s.pos, s.guarding, s.jumping = start, true, false
					s.facing = guardFacing
					back := cameraDirection(float64(guardFacing)*math.Pi/180, 0)
					// Start guarding while the camera is already off-axis,
					// then orbit to the front without releasing guard.
					s.yaw = float64(guardFacing)*math.Pi/180 + .75
					if state := s.movePlayer(rl.Vector3{}, .05, runSpeed, false); state != defending || s.facing != guardFacing {
						t.Fatal("raising guard turned the hero toward the camera")
					}
					s.yaw = float64(guardFacing)*math.Pi/180 + math.Pi
					input := rl.NewVector3(-tc.x, 0, -tc.z)
					state := s.movePlayer(input, .05, runSpeed, true)
					actor.motion.update(actor.model, .05, 1, state, s.pos, s.facing)
					wantPos, wantClip := start, "Guard"
					if !chaos && actor.class.id == "blacksmith" && input != (rl.Vector3{}) {
						dir := rl.Vector3RotateByAxisAngle(rl.Vector3Normalize(input), up, float32(s.yaw))
						wantPos = rl.Vector3Add(start, rl.Vector3Scale(dir, guardSpeed*.05))
						wantClip = tc.clip
					}
					if rl.Vector3Distance(wantPos, s.pos) > .01 || !s.guarding || s.jumping || actor.motion.play.Name() != wantClip {
						t.Fatalf("%s Chaos=%t slot=%d: got %s at %v; want %s at %v", actor.class.id, chaos, slot, actor.motion.play.Name(), s.pos, wantClip, wantPos)
					}
					if s.facing != guardFacing || !s.faces(rl.Vector3Subtract(s.pos, back)) || s.faces(rl.Vector3Add(s.pos, back)) {
						t.Fatal("orbiting or moving changed the direction of the block")
					}
					if input == (rl.Vector3{}) {
						// Resolve two actual impacts while the camera faces the hero.
						foe := encounter{pos: rl.Vector3Subtract(s.pos, back), enemyHP: 100, playerHP: 100}
						strike := func() {
							foe.enemyWait = 0
							s.advanceFoe(&foe, &foe, .01, true)
							if foe.attackWindup <= 0 || !foe.danger.touches(s.playerBoxes()) {
								t.Fatal("attack did not lock onto the guarding character")
							}
							s.advanceFoe(&foe, &foe, foe.attackWindup, true)
						}
						strike()
						if foe.playerHP != 100 {
							t.Fatalf("%s Chaos=%t slot=%d: frontal hit bypassed guard", actor.class.id, chaos, actor.weaponSlot)
						}
						foe.pos = rl.Vector3Add(s.pos, back)
						strike()
						if foe.playerHP != 100-foe.foe().damage {
							t.Fatalf("%s Chaos=%t slot=%d: rear hit did not deal expected damage", actor.class.id, chaos, actor.weaponSlot)
						}
					}
					if input != (rl.Vector3{}) {
						s.guarding = false
						before := s.pos
						state = s.movePlayer(input, .05, travelSpeed, false)
						if state != striding || abs32(rl.Vector3Distance(before, s.pos)-travelSpeed*.05) > .01 {
							t.Fatal("guard release delayed movement", actor.class.id)
						}
					}
				}
			}
		}
	}
}

// Run under a display with RAKION_TEST_V292 pointing to the three original
// packs. These particular contacts depend on Cage's real collision meshes.
func initCageScene(t *testing.T, s *scene) string {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	rl.InitWindow(640, 400, "Cage movement test")
	t.Cleanup(rl.CloseWindow)
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	t.Cleanup(func() { rl.UnloadShader(shader) })
	*s = scene{shader: shader, smc: standardMage, pitch: .28, progressDir: t.TempDir()}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.level.unload() })
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.actor.unload() })
	return dir
}

func TestCageMovement(t *testing.T) {
	var s scene
	dir := initCageScene(t, &s)
	const dt = 1.0 / 60
	// Identical input for 1/3 s at 12 and 60 FPS. Check both horizontal
	// travel and jump height, then reverse without a frame of old velocity.
	start := s.pos
	forward := rl.Vector3Negate(cameraDirection(s.yaw, 0))
	var apexSample rl.Vector3
	for _, fps := range []int{60, 12} {
		s.pos, s.jumping, s.verticalSpeed = start, false, 0
		for i := range fps / 3 {
			s.travel(forward, 1/float32(fps), runSpeed, i == 0)
		}
		distance := rl.Vector3DotProduct(rl.Vector3Subtract(s.pos, start), forward)
		if abs32(distance-runSpeed/3) > .02 || !s.jumping {
			t.Fatalf("jump travel at %d FPS: %.3f, jumping=%t", fps, distance, s.jumping)
		}
		if fps == 60 {
			apexSample = s.pos
		} else if rl.Vector3Distance(s.pos, apexSample) > .02 {
			t.Fatal("frame-dependent jump", apexSample, s.pos)
		}
		before := s.pos
		s.travel(rl.Vector3Negate(forward), dt, travelSpeed, false)
		if rl.Vector3DotProduct(rl.Vector3Subtract(s.pos, before), forward) > -.1 {
			t.Fatal("direction change was delayed")
		}
	}
	s.spawn()
	s.jumpStep(dt, true)
	m := s.actor.motion
	if s.actor.weapons[0].MeshCount == 0 {
		t.Fatal("missing standard mage wand")
	}
	grip, ok := m.play.BonePose("Weapon01_ON")
	if !ok {
		t.Fatal("missing mage grip")
	}
	m.update(s.actor.model, dt, 1, airborne, s.pos, s.facing)
	m.update(s.actor.model, .2, 1, airborne, s.pos, s.facing)
	jumpGrip, _ := m.play.BonePose("Weapon01_ON")
	if jumpGrip == grip {
		t.Fatal("staff did not follow jump pose")
	}
	if m.play.Name() != "Wand_Jump" || !s.jumping {
		t.Fatal("missing jump", m.play.Name())
	}
	for range 120 {
		s.jumpStep(dt, false)
	}
	m.update(s.actor.model, dt, 1, striding, s.pos, s.facing)
	if s.jumping || m.play.Name() != "Wand_Landing" {
		t.Fatal("missing landing", m.play.Name())
	}
	for range 8 {
		m.update(s.actor.model, dt, 1, striding, s.pos, s.facing)
	}
	if m.state != striding {
		t.Fatal("landing pose delayed running")
	}
	// Press just before touching down. A queued jump must launch once
	// on contact, without another keypress or an extra jump in midair.
	s.pos.Y += .06
	s.jumping, s.verticalSpeed = true, -5
	s.jumpStep(dt, true)
	if s.jumping {
		t.Fatal("buffered input interrupted descent")
	}
	s.jumpStep(dt, false)
	if !s.jumping || s.verticalSpeed <= 0 {
		t.Fatal("lost jump pressed before landing")
	}
	s.jumpStep(dt, true)
	for range 120 {
		s.jumpStep(dt, false)
	}
	if s.jumping || s.jumpBuffer != 0 {
		t.Fatal("early air input repeated on landing")
	}
	s.pos = rl.NewVector3(-34, 2, 31)
	for range 75 {
		s.jumpStep(dt, false)
		s.walkAtSpeed(rl.NewVector3(0, 0, -1), dt, travelSpeed)
	}
	if s.jumping || math.Abs(float64(s.pos.Y)) > .05 || s.pos.Z > 27 {
		t.Fatal("stuck on platform edge", s.pos)
	}
	s.pos = rl.NewVector3(-25, 0, 22.6)
	for range 30 {
		s.walkAtSpeed(rl.NewVector3(0, 0, -1), dt, travelSpeed)
	}
	atWall := s.pos
	// Orbit into the wall, then away. Retract immediately for clearance;
	// a single clear frame between stair edges must not kick the camera out.
	s.yaw, s.pitch, s.radius = math.Pi, 0, 5
	s.followCamera(dt)
	near := s.cameraDistance
	if near >= 1 {
		t.Fatal("camera crossed Cage wall", near, atWall)
	}
	s.yaw = 0
	s.followCamera(dt)
	if s.cameraDistance != near {
		t.Fatal("camera jumped away from wall", near, s.cameraDistance)
	}
	for range 90 {
		s.followCamera(dt)
	}
	if abs32(s.cameraDistance-s.radius) > .01 {
		t.Fatal("camera stayed against wall", s.cameraDistance)
	}
	// Slide along the face, stopping before its right-hand corner.
	for range 6 {
		s.walkAtSpeed(rl.Vector3Normalize(rl.NewVector3(1, 0, -1)), dt, runSpeed)
	}
	if s.pos.X < atWall.X+.5 || s.pos.Z < 22.15 {
		t.Fatal("invalid wall slide", atWall, s.pos)
	}
	for range 10 {
		s.walkAtSpeed(rl.NewVector3(0, 0, 1), dt, travelSpeed)
	}
	if s.pos.Z < atWall.Z+.5 {
		t.Fatal("stuck against box", s.pos)
	}
	// Keep GL uploads on this OS thread (t.Run starts another goroutine).
	checkNak(t, &s)
	checkArenaChallenge(t, &s)
	for turn := range classes {
		before := s.pos
		prev := s.actor.motion
		s.jumping = turn%2 == 0
		state := striding
		if s.jumping {
			state = airborne
		}
		prev.selectMovement(state)
		prev.time = .21
		expectedPhase := prev.time / prev.play.Duration()
		if err := s.nextClass(); err != nil {
			t.Fatal(err)
		}
		if s.level.duel.active || s.pos != before || s.jumping != (state == airborne) {
			t.Fatal("invalid class switch")
		}
		motion := s.actor.motion
		if motion.state != state || state == airborne && motion.time != prev.time || state == striding && math.Abs(motion.time/motion.play.Duration()-expectedPhase) > 1e-6 {
			t.Fatal("F3 restarted movement", s.actor.class.id, motion.play.Name(), motion.time)
		}
		beforeTime := motion.time
		motion.update(s.actor.model, 1./60, 1, state, s.pos, s.facing)
		if motion.time <= beforeTime {
			t.Fatal("F3 froze the animation", s.actor.class.id)
		}
		s.jumping = false
		motion.selectMovement(standing)
		form, err := s.actor.loadChaosActor(nil, s.shader)
		if err != nil {
			t.Fatal(s.actor.class.id, err)
		}
		if form.gear() == nil || !form.motion.selectMovement(striding) || !form.motion.selectMovement(airborne) {
			t.Fatal("missing Chaos equipment or movement", form.class.id)
		}
		checkRunningLanding(t, form)
		form.unload()
		for slot := range 2 {
			if slot == 1 {
				checkWeaponChange(t, &s, slot)
			}
			gear := s.actor.gear()
			if gear == nil || s.actor.weaponSlot != slot {
				t.Fatal("missing equipment", s.smc, slot)
			}
			m := s.actor.motion
			if gear.clipPrefix == "Mace" {
				checkMagicBomb(t, &s)
			}
			if gear.clipPrefix == "Bow" && !m.selectMovement(drawingBow) {
				t.Fatal("missing bow draw animation")
			}
			for _, state := range []movementState{striding, airborne, jumpStrike, landing, defending, attacking, meleeStrike, defeated, standing} {
				if !m.selectMovement(state) {
					t.Fatalf("%s: missing clip for %v", gear.label, state)
				}
				m.sample(s.actor.model)
			}
			checkRunningLanding(t, s.actor)
		}
		checkWeaponChange(t, &s, 0)
	}
	if _, err := os.Stat(filepath.Join(dir, "DataSetup.xfs")); err == nil {
		checkTower(t, &s)
		checkZadro(t, &s)
		checkTimeAttack(t, &s, 2)
		checkTimeAttack(t, &s, 3)
		checkForbiddenArea(t, &s)
		checkTimeAttack(t, &s, 6)
		checkTimeAttack(t, &s, 7)
		checkHolySpring(t, &s)
		checkSoundOfWar(t, &s)
		checkTimeAttack(t, &s, 10)
		checkUpperTower(t, &s)
		checkCampaignScripts(t, &s)
		checkMineLift(t, &s)
		checkMineExit(t, &s)
		checkShaftSpawn(t, &s)
		checkClosingMineDoor(t, &s)
		checkZadroChaos(t, &s)
		for _, id := range []int{18, 32} {
			if err := s.enterStage(id); err != nil {
				t.Fatal(err)
			}
			playTowerRoute(t, &s)
		}
		checkLumanSurvival(t, &s)
		checkFreeEquipment(t, &s)
	}
}

func checkRunningLanding(t *testing.T, actor *geometry) {
	t.Helper()
	m := actor.motion
	m.update(actor.model, 1.0/60, 1, airborne, rl.Vector3{}, 0)
	for range 9 {
		m.update(actor.model, 1.0/60, 1, striding, rl.Vector3{}, 0)
	}
	if m.state != striding || !strings.HasSuffix(m.play.Name(), "MoveForward") {
		t.Fatal(actor.class.id, "did not resume running:", m.play.Name())
	}
}

func checkTower(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterTower(); err != nil {
		t.Fatal(err)
	}
	m := s.level.tower
	if len(m.data.Rooms) != 4 || m.data.Limit != 240 || m.data.Ranks[0].Value != 84 {
		t.Fatal("incorrect stage 004")
	}
	for i, room := range m.data.Rooms {
		start := rl.Vector3Add(worldPoint(room.Gate), up)
		dir := rl.Vector3Normalize(rl.Vector3Subtract(worldPoint(room.Enemy), worldPoint(room.Gate)))
		probe := rl.Vector3Subtract(start, rl.Vector3Scale(dir, 2))
		closed := s.level.hit(probe, dir)
		if !closed.Hit || closed.Distance > 4 {
			t.Fatalf("room %d: no solid door at marker: %v", i, closed)
		}
		m.update(s, .1)
		if m.phase != towerSearch {
			t.Fatal("opened from outside marker")
		}
		s.pos = worldPoint(room.Gate)
		m.update(s, .1)
		opened := s.level.hit(probe, dir)
		if m.phase != towerSpawning || opened.Hit && opened.Distance < 8 {
			t.Fatalf("room %d: door stayed closed: %v", i, opened)
		}
		m.update(s, room.SpawnDelay)
		d := &s.level.duel
		if m.phase != towerFight || d.pos != worldPoint(room.Enemy) || d.playerHP != s.actor.class.stats.health {
			t.Fatal("incorrect spawn")
		}
		d.enemyHP = 0
		m.update(s, .1)
	}
	if m.phase != towerWon {
		t.Fatal("missing tower victory")
	}
	if err := s.enterTower(); err != nil {
		t.Fatal(err)
	}
	s.level.tower.update(s, 240)
	if p := s.level.tower.progress; p.Clears != 1 || p.Gold != 132 || p.Exp != 64 {
		t.Fatal("stage clear not persisted", p)
	}
	if s.level.tower.phase != towerLost {
		t.Fatal("missing time limit")
	}
	// Play the actual spiral with the same walk, jump, attack and trigger
	// updates used by the window. This catches missing bridge geometry that
	// a test placed directly at the door markers would not detect.
	if err := s.enterTower(); err != nil {
		t.Fatal(err)
	}
	if s.actor.weaponSlot != 0 {
		s.switchWeapon()
	}
	playTowerRoute(t, s)
	if err := s.nextArena(); err != nil || s.level.name != "Cage" || s.level.tower != nil {
		t.Fatal("return from tower", err)
	}
}

func playTowerRoute(t *testing.T, s *scene) {
	t.Helper()
	const dt = float32(1.0 / 60)
	m := s.level.tower
	waves := s.level.waves
	longbows := waves != nil && waves.data.ID == 32
	clearStaircase := waves != nil && (waves.data.ID == 18 || longbows)
	tick := func(click bool) {
		state := standing
		if clearStaircase {
			inRange := waves.target >= 0 && waves.enemies[waves.target].canTarget(s.level, s.pos)
			updateCampaignRoute(waves, s, dt, &state, click, false, click && !inRange)
			return
		}
		if waves != nil {
			// Leave the platform guards alive. Cycle with T to the named
			// mage when the top room opens, then use the normal attack.
			boss := waves.target >= 0 && waves.enemies[waves.target].name == "room9_npc1"
			updateCampaignRoute(waves, s, dt, &state, click && boss, false, click && !boss)
			return
		}
		if click && s.level.duel.active {
			aimRouteCamera(s, s.level.duel.pos)
		}
		s.fight(dt, &state, click, false)
		m.update(s, dt)
	}
	move := func(x, z, y float32, jump bool) {
		t.Helper()
		for frame := 0; frame < 1200; frame++ {
			dir := rl.NewVector3(x-s.pos.X, 0, z-s.pos.Z)
			dist := rl.Vector3Length(dir)
			s.jumpStep(dt, jump && frame == 0)
			if dist > .05 {
				s.walkAtSpeed(rl.Vector3Normalize(dir), dt, min(6.5, dist/dt))
			}
			tick(frame%10 == 0)
			if !s.jumping && dist < .07 && math.Abs(float64(s.pos.Y-y)) < .3 {
				return
			}
		}
		t.Fatalf("could not reach (%g,%g,%g) from tower floor at %v", x, y, z, s.pos)
	}
	fightOnLanding := func(frames int) {
		for frame := range frames {
			// A Taurus can launch a stationary player. Gravity must still
			// advance during the fight so the player can land and get up.
			s.jumpStep(dt, false)
			tick(frame%6 == 0)
		}
	}
	climb := func(x, z, y float32) {
		dir := rl.Vector3Normalize(rl.NewVector3(x-s.pos.X, 0, z-s.pos.Z))
		lead := float32(2)
		if s.pos.Y == 9 || s.pos.Y == 18 || s.pos.Y == 27 {
			lead = 1.35
		}
		move(s.pos.X+dir.X*lead, s.pos.Z+dir.Z*lead, s.pos.Y, false)
		move(x-dir.X*1.4, z-dir.Z*1.4, y, true)
		move(x, z, y, false)
		if longbows {
			fightOnLanding(370)
		} else if clearStaircase {
			fightOnLanding(220)
		}
	}
	clearRoom := func(room int, x, z, y float32) {
		t.Helper()
		move(x, z, y, false)
		for i := 0; i < 600 && m.phase == towerFight; i++ {
			tick(i%10 == 0)
		}
		if m.room != room+1 {
			t.Fatalf("room %d not cleared", room)
		}
	}
	if clearStaircase {
		// Draw the lower mages into range as the four pairs appear.
		frames := 2750
		if longbows {
			frames = 600
		}
		for frame := range frames {
			angle := float64(frame) * .012
			dir := rl.NewVector3(6*float32(math.Cos(angle))-s.pos.X, 0, 6*float32(math.Sin(angle))-s.pos.Z)
			s.jumpStep(dt, false)
			if rl.Vector3Length(dir) > .05 {
				s.walkAtSpeed(rl.Vector3Normalize(dir), dt, 6.5)
			}
			tick(frame%6 == 0)
		}
	}
	move(-3.4, -3.4, 0, false)
	move(-7, -7, 1.5, true)
	if longbows {
		fightOnLanding(370)
	}
	climb(-10, 0, 3)
	climb(-7, 7, 4.5)
	climb(0, 10, 6)
	climb(7, 7, 7.5)
	climb(9, 0, 9)
	if m != nil {
		move(-11, 0, 9, false)
		clearRoom(0, -36, 0, 9)
	}
	move(-9, 0, 9, false)
	if clearStaircase {
		fightOnLanding(750)
	}
	climb(-7, -7, 10.5)
	climb(0, -10, 12)
	climb(7, -7, 13.5)
	climb(10, 0, 15)
	climb(7, 7, 16.5)
	climb(0, 9, 18)
	if m != nil {
		clearRoom(1, 0, 36, 18)
		clearRoom(2, 0, -36, 18)
	}
	move(0, -9, 18, false)
	climb(-7, -7, 19.5)
	climb(-10, 0, 21)
	climb(-7, 7, 22.5)
	climb(0, 10, 24)
	climb(7, 7, 25.5)
	climb(9, 0, 27)
	if waves != nil {
		move(-9, 0, 27, false)
		climb(-7, -7, 28.5)
		climb(0, -10, 30)
		climb(7, -7, 31.5)
		climb(10, 0, 33)
		climb(7, 7, 34.5)
		climb(0, 9, 36)
		if clearStaircase {
			fightOnLanding(360)
			move(0, -9, 36, false)
			if longbows {
				fightOnLanding(1200)
				if waves.kills != 23 || waves.reward.Class == "" || waves.saveError != nil {
					t.Fatalf("Cozy Tower IV: kills=%d reward=%+v save=%v", waves.kills, waves.reward, waves.saveError)
				}
				t.Logf("Cozy Tower IV: 20 enemigos en la escalera y tres jefes, %.2f s, rango %s", waves.elapsed, waves.reward.Class)
				return
			}
			if waves.kills != 8 {
				t.Fatalf("reached the top with %d of eight mages defeated", waves.kills)
			}
			move(0, -40, 36, false)
			fightOnLanding(1800)
			if waves.kills != 9 || waves.reward.Class == "" || waves.saveError != nil {
				t.Fatalf("Cozy Tower III: kills=%d reward=%+v save=%v", waves.kills, waves.reward, waves.saveError)
			}
			t.Logf("Cozy Tower III: ocho magos y el jefe, %.2f s, rango %s", waves.elapsed, waves.reward.Class)
			return
		}
		move(0, -12, 36, false)
		for range 240 {
			tick(false)
		}
		opened := 0
		for _, door := range s.level.doors {
			switch door.id {
			case "door151", "door152", "door161", "door162":
				if door.open {
					opened++
				}
			}
		}
		if opened != 4 {
			t.Fatalf("top marker opened %d of four door leaves", opened)
		}
		move(0, -40, 36, false)
		for frame := 0; frame < 900; frame++ {
			tick(frame%10 == 0)
			if e, ok := s.locateMarker(); ok && e.Target == "start_position" {
				break
			}
		}
		marker, ok := s.locateMarker()
		if !ok || marker.Target != "start_position" || waves.kills != 1 || waves.live() != 4 || waves.finished {
			t.Fatalf("expected return objective with four live guards: kills=%d live=%d pos=%v hp=%d", waves.kills, waves.live(), s.pos, s.level.duel.playerHP)
		}
		move(0, -4, 36, false)
		move(4, -4, 0, false)
		move(-.62, -.12, 0, false)
		for frame := 0; frame < 360 && !waves.finished; frame++ {
			tick(false)
		}
		return
	}
	clearRoom(3, -36, 0, 27)
	if m.phase != towerWon || m.saveError != nil || m.reward.Class != "S" || m.progress.Clears != 2 {
		t.Fatalf("invalid finish at %.2fs: %+v", m.elapsed, m.progress)
	}
	t.Logf("Cozy Tower: %s, %.2f s, %d HP", m.reward.Class, m.elapsed, s.level.duel.playerHP)
}

func checkUpperTower(t *testing.T, s *scene) {
	t.Helper()
	if err := s.enterStage(11); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	if m.data.Limit != 240 || m.data.Ranks[0].Value != 78 || s.level.minimap.texture.ID == 0 {
		t.Fatal("incorrect Cozy Tower II timer, rank or minimap")
	}
	playTowerRoute(t, s)
	progress, err := readProgress(s.stageDirectory("011"))
	if !m.finished || m.reward.Class == "" || m.saveError != nil || err != nil || progress.Clears != 1 || progress.Gold != m.reward.Gold || progress.Exp != m.reward.Exp {
		t.Fatalf("Cozy Tower II: result=%+v history=%+v errors=%v/%v", m.reward, progress, m.saveError, err)
	}
	t.Logf("Cozy Tower II: %s, %.2f s, %d HP", m.reward.Class, m.elapsed, s.level.duel.playerHP)
	if err := s.enterStage(11); err != nil {
		t.Fatal(err)
	}
	retry := s.level.waves
	if retry.elapsed != 0 || retry.kills != 0 || len(retry.enemies) != 0 {
		t.Fatal("restart retained tower state")
	}
	state := standing
	retry.update(s, float32(retry.data.Limit), &state, false, false, false)
	after, err := readProgress(s.stageDirectory("011"))
	if !retry.finished || retry.reward.Class != "" || err != nil || after != progress {
		t.Fatal("incorrect tower timeout", after, err)
	}
}

func checkNak(t *testing.T, s *scene) {
	const dt = 1.0 / 60
	s.spawn()
	if err := s.startEncounter(false); err != nil {
		t.Fatal(err)
	}
	d := &s.level.duel
	d.pos = rl.NewVector3(-25, 0, 25)
	target := rl.NewVector3(-25, 0, 16)
	s.pos = target
	hit := func(damage int, _ contactBox) { d.takeHit(damage) }
	for range 420 {
		clip := d.stepEnemy(s, target, d.canTarget(s.level, target), dt, s.playerBoxes, hit)
		if clip == "Shoot_Poison" {
			break
		}
		if math.Abs(float64(d.pos.X+25)) < 1 && math.Abs(float64(d.pos.Z-21)) < 1 {
			t.Fatal("Nak crossed crate", d.pos)
		}
	}
	if d.attackWindup == 0 || d.playerHP != 125 {
		t.Fatalf("Nak did not reach its target around crate: %+v hp=%d", d.pos, d.playerHP)
	}
	dodge := rl.Vector3Add(target, rl.NewVector3(2, 0, 0))
	s.pos = dodge
	for d.attackWindup > 0 {
		d.stepEnemy(s, dodge, true, dt, s.playerBoxes, hit)
	}
	if d.playerHP != 125 {
		t.Fatal("damage after dodging locked target")
	}
	d.enemyWait = 0
	s.pos = target
	d.stepEnemy(s, target, true, dt, s.playerBoxes, hit)
	for d.attackWindup > 0 {
		d.stepEnemy(s, target, true, dt, s.playerBoxes, hit)
	}
	if d.playerHP != 120 || d.playerArmor != 120 {
		t.Fatal("missing poison hit", d.playerHP)
	}
	d.enemyWait = 0
	d.stepEnemy(s, target, true, dt, s.playerBoxes, hit)
	for d.attackWindup > 0 {
		d.stepEnemy(s, target, false, dt, s.playerBoxes, hit)
	}
	if d.playerHP != 120 || d.playerArmor != 120 {
		t.Fatal("poison hit behind cover")
	}
	d.pos = rl.NewVector3(-34, 2, 31)
	for range 160 {
		d.stepEnemy(s, rl.NewVector3(-34, 0, 26), false, dt, s.playerBoxes, hit)
	}
	if d.pos.Y < 1.95 {
		t.Fatal("Nak walked off a high ledge", d.pos)
	}
}

func checkArenaChallenge(t *testing.T, s *scene) {
	t.Helper()
	for i := 1; i <= len(arenas); i++ {
		name := arenas[i%len(arenas)]
		if err := s.nextArena(); err != nil {
			t.Fatal(name, err)
		}
		if s.level.name != name || !s.onFloor || s.level.decor.MeshCount == 0 || s.level.duel.active {
			t.Fatalf("incomplete arena switch to %s", name)
		}
		before := s.pos
		for range 20 {
			s.walkAtSpeed(rl.Vector3Negate(cameraDirection(s.yaw, 0)), 1.0/60, runSpeed)
		}
		if rl.Vector3Distance(before, s.pos) < .05 {
			t.Fatalf("spawn blocked in %s", name)
		}
		s.spawn()
		if err := s.startEncounter(true); err != nil {
			t.Fatalf("challenge in %s: %v", name, err)
		}
	}
	d := &s.level.duel
	for i, foe := range opponents {
		if !d.challenge || d.rival != i || d.enemyHP != foe.hp || d.motion == nil || !d.motion.play.Select(foe.attack) {
			t.Fatal("missing challenge opponent or attack", foe.name)
		}
		d.playerHP = 70
		d.enemyHP = 0
		if i+1 < len(opponents) {
			if err := s.startEncounter(true); err != nil {
				t.Fatal(err)
			}
			if d.playerHP != 70 {
				t.Fatal("lost player health between rounds")
			}
		}
	}
	if err := s.startEncounter(true); err != nil || d.rival != 0 || d.playerHP != 125 || d.playerArmor != 125 {
		t.Fatal("restart after victory", err)
	}
	d.playerHP = 0
	if err := s.startEncounter(true); err != nil || d.playerHP != 125 || d.playerArmor != 125 || d.enemyHP != 100 {
		t.Fatal("restart after defeat", err)
	}
}

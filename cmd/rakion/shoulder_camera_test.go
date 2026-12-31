package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292CageJumpView(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the Cage platforms")
	}
	openTestWindow(t, 960, 540, "Cage platform jump")
	s := scene{mouseLook: true, pitch: restingPitch}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	s.actor = &geometry{class: &classes[1]}
	const dt = 1.0 / 60
	for _, route := range []struct {
		left           bool
		fov, runFrames int
		landingY       float32
	}{
		{false, defaultFieldOfView, 59, 2},
		{true, 80, 59, 2},
		{false, 45, 30, 0}, // stop over the gap; the cue must be on the lower floor
	} {
		s.pos, s.yaw = rl.NewVector3(-25, 2, 29), 0
		s.cameraFollowing, s.leftShoulder, s.fieldOfView = false, route.left, route.fov
		s.followCamera(dt)
		rest := s.framing.distance
		start := s.viewCamera()
		boom := s.cameraBoom()
		for frame := 1; frame <= 59; frame++ {
			input := rl.Vector3{}
			if frame <= route.runFrames {
				input.Z = -1
			}
			s.movePlayer(input, dt, s.classSpeed(runSpeed), frame == 1)
			s.followCamera(dt)
			camera := s.viewCamera()
			// At narrow FOV the back wall can shorten the boom at takeoff.
			// The requested distance and inclination must still be constant.
			if rl.Vector3Distance(boom, s.cameraBoom()) > .001 || abs32(s.framing.distance-rest) > .001 {
				t.Fatalf("frame %d FOV %d: jumping changed the requested framing", frame, route.fov)
			}
			if frame == 30 && abs32(camera.Target.Y-start.Target.Y) > .7 {
				t.Fatalf("camera rode the full jump arc: target height %.2f → %.2f", start.Target.Y, camera.Target.Y)
			}
			if frame == 30 || frame == 54 {
				ground := s.level.hit(rl.Vector3Add(s.pos, rl.Vector3{Y: .05}), down)
				wantY := float32(0)
				if frame == 54 {
					wantY = route.landingY
				}
				if !s.jumping || !ground.Hit || abs32(ground.Point.Y-wantY) > .01 {
					t.Fatalf("frame %d: expected ground at %.1f, got %v", frame, wantY, ground)
				}
				for _, point := range []rl.Vector3{ground.Point, {X: -25, Y: 2, Z: 21}} {
					p := rl.GetWorldToScreen(point, camera)
					if p.X < 10 || p.X > 950 || p.Y < 10 || p.Y > 535 {
						t.Errorf("frame %d FOV %d: point %v out of view at %v", frame, route.fov, point, p)
					}
				}
			}
		}
		for range 120 {
			s.movePlayer(rl.Vector3{}, dt, 0, false)
			s.followCamera(dt)
		}
		settled := s.viewCamera()
		s.cameraFollowing = false
		s.followCamera(dt)
		if s.jumping || abs32(s.pos.Y-route.landingY) > .01 || rl.Vector3Distance(settled.Position, s.viewCamera().Position) > .001 {
			t.Fatalf("landing did not restore the ground view: pos=%v distance=%.2f", s.pos, s.cameraDistance)
		}
	}
}

func TestV292StandingShoulderCrop(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the dressed v292 player meshes")
	}
	openTestWindow(t, 960, 540, "Standing portrait")
	s := scene{mouseLook: true, pitch: restingPitch, progressDir: t.TempDir()}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	defer func() { s.actor.unload() }()
	// Include the tall helmet and the body from the reported Cage shot.
	if err := savePreference(s.progressDir, "armadura-mage.json", `{"body":"body_03","items":[4008,4108,4208,4308,4408,4508]}`); err != nil {
		t.Fatal(err)
	}
	for _, class := range classes {
		s.smc = class.body()
		if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
			t.Fatal(err)
		}
		if err := s.restoreOutfit(); err != nil {
			t.Fatal(err)
		}
		for slot := range class.gear {
			s.actor.equip(slot)
			for _, left := range []bool{false, true} {
				s.leftShoulder, s.cameraFollowing = left, false
				s.followCamera(1.0 / 60)
				camera := s.viewCamera()
				top := float32(540)
				for _, v := range s.actor.motion.play.Positions {
					p := rl.Vector3Transform(rl.NewVector3(v[0], v[1], v[2]), s.actor.model.Transform)
					p = rl.Vector3Add(s.pos, rl.Vector3RotateByAxisAngle(p, up, s.poseFacing()*rl.Deg2rad))
					top = min(top, rl.GetWorldToScreen(p, camera).Y)
				}
				// Leave room above the head for the jump and below the
				// soles for the edge of the platform, on either shoulder.
				if top < 540*.24 || top > 540*.51 {
					t.Errorf("%s slot %d left=%t: visible top at %.0f/540", class.label, slot, left, top)
				}
				head, ok := s.actor.motion.play.BonePose("Head")
				x := rl.GetWorldToScreen(s.actor.posePoint(head, s.pos, s.poseFacing()), camera).X / 960
				if left {
					x = 1 - x
				}
				if !ok || x < .30 || x > .48 {
					t.Errorf("%s slot %d left=%t: head at %.3f across frame from character side", class.label, slot, left, x)
				}
				var feet [2]float32
				for i, bone := range []string{"L_Foot", "R_Foot"} {
					pose, ok := s.actor.motion.play.BonePose(bone)
					if !ok {
						t.Fatal(class.label, bone)
					}
					p := s.actor.posePoint(pose, s.pos, s.poseFacing())
					feet[i] = rl.GetWorldToScreen(p, camera).Y
				}
				if min(feet[0], feet[1]) < 540*.52 || max(feet[0], feet[1]) > 540*.94 {
					t.Errorf("%s slot %d left=%t: feet outside exploration framing at %v", class.label, slot, left, feet)
				}
			}
		}
	}
}

func TestV292MageJumpsOntoCageCrate(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the Cage platforms")
	}
	openTestWindow(t, 960, 540, "Jump onto crate")
	s := scene{mouseLook: true, pitch: restingPitch, smc: standardMage}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	for _, left := range []bool{false, true} {
		for _, fps := range []int{30, 60, 144} {
			dt := 1 / float32(fps)
			s.pos, s.yaw, s.facing = rl.NewVector3(-25, 0, 22.7), 0, 0
			s.leftShoulder, s.cameraFollowing = left, false
			s.followCamera(dt)
			for i := range fps {
				input := rl.Vector3{}
				if i < fps/2 {
					input.Z = -1
				}
				s.movePlayer(input, dt, s.classSpeed(travelSpeed), i == 0)
				s.followCamera(dt)
				// Nothing between the mage and the desired eye. The lagging
				// pivot crossing the crate lip must not retract the camera.
				camera := s.viewCamera()
				want := rl.Vector3Add(s.target, rl.Vector3Scale(s.cameraBoom(), s.framing.distance))
				if rl.Vector3Distance(want, camera.Position) > .01 {
					t.Fatalf("%d FPS left=%t frame %d: false obstruction at %v, distance %.2f", fps, left, i, s.pos, s.cameraDistance)
				}
			}
			if s.jumping || abs32(s.pos.Y-2) > .01 {
				t.Fatalf("mage missed crate: %v", s.pos)
			}
		}
	}
}

func towerCameraScene(t *testing.T) *scene {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires Cozy Tower and the v292 blacksmith")
	}
	openTestWindow(t, 960, 540, "Cozy Tower camera")
	s := &scene{mouseLook: true, smc: classes[4].body(), progressDir: t.TempDir()}
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.level.unload() })
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.actor.unload() })
	if err := s.enterTower(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestV292CloseTowerJumpView(t *testing.T) {
	s := towerCameraScene(t)
	s.actor.equip(1)
	s.scrollCamera(8)
	const dt = 1.0 / 60
	s.followCamera(dt)
	start := s.target.Y
	for frame := range 90 {
		before := s.pos
		state := s.movePlayer(rl.Vector3{}, dt, 0, frame == 0)
		s.updatePlayerPose(s.actor, state, rl.Vector3Subtract(s.pos, before), dt, 1)
		s.followCamera(dt)
		head, ok := s.actor.motion.play.BonePose("Head")
		y := rl.GetWorldToScreen(s.actor.posePoint(head, s.pos, s.poseFacing()), s.viewCamera()).Y
		if !ok || y < 5 || y > 535 {
			t.Fatalf("frame %d: blacksmith's head out of view at %.1f", frame, y)
		}
		if frame == 29 && s.target.Y-start < 1 {
			t.Fatal("close camera stayed at the launch height")
		}
	}
	if s.jumping || abs32(s.target.Y-start) > .02 {
		t.Fatal("camera did not settle after landing")
	}
}

func TestV292TowerCameraObstructions(t *testing.T) {
	s := towerCameraScene(t)
	const dt = 1.0 / 60
	// This slab in the central room is between the two wall-probe heights.
	start := rl.NewVector3(-6.01, 0, -9.72)
	s.pos = start
	for range 40 {
		s.travel(rl.Vector3{Z: 1}, dt, travelSpeed, false)
		if s.level.hitWithin(rl.Vector3Add(s.pos, rl.Vector3{Y: .02}), up, 1.78).Hit {
			t.Fatal("walked into the slab", s.pos)
		}
	}
	s.pos = start
	for i := range 75 {
		dir := rl.Vector3{}
		if i < 21 {
			dir.Z = 1
		}
		s.travel(dir, dt, travelSpeed, i == 0)
		if !s.jumping && s.pos.Y > .9 {
			break
		}
	}
	if s.jumping || s.pos.Y < .9 {
		t.Fatal("could not jump onto the slab", s.pos)
	}
	// Face away from the wall at x=12, first directly and then obliquely.
	s.pos, s.pitch = rl.NewVector3(11.5, 0, -1), restingPitch
	s.yaw, s.cameraFollowing = math.Pi/2-.27, false
	s.followCamera(dt)
	if s.cameraActorFade < .99 {
		t.Fatal("armor would cover the lens against the wall", s.cameraDistance)
	}
	s.yaw += .75
	for range 90 {
		s.followCamera(dt)
	}
	cam := s.viewCamera()
	if cam.Position.X > 11.91 || s.cameraDistance < 2 || s.cameraActorFade > 0 {
		t.Fatal("failed to keep a clear view alongside the wall", cam.Position, s.cameraDistance)
	}
	s.pos.X -= 9
	for range 180 {
		s.followCamera(dt)
	}
	if abs32(s.cameraDistance-s.framing.distance) > .01 || rl.Vector3Length(s.cameraEyeOffset) > .01 || s.cameraActorFade != 0 {
		t.Fatal("open space did not restore the shoulder view")
	}
}

// A right step against the post at the blue entrance to Castle catches
// the outside knee probe. The wall is in front of the fighter. There is
// room behind them for the full shoulder view, even as a spectator.
func TestV292CastleShoulderCorner(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	s.smc = classes[1].body()
	if err := s.load(s.actor.actorPack, false); err != nil {
		t.Fatal(err)
	}
	castle, err := arenaIndex("Castle")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.startBattleRound(castle, golemBattle, 6, botLineup{}, battleSeries{total: 1}); err != nil {
		t.Fatal(err)
	}
	a := s.level.waves.battle
	s.mouseLook = true
	corner := rl.NewVector3(-75.32, 8, 46.32)
	for _, seat := range []int{0, 2, 4} {
		if seat != 0 {
			s.level.duel.playerHP = 0
			a.watchTeammate(true)
			if a.issueOrder("/juntos") == "" || a.rallySeat() != seat {
				t.Fatal("squad did not follow the watched ally", seat)
			}
		}
		subject := a.players[seat].body
		if s.cameraSubject() != subject {
			t.Fatal("watching wrong fighter", seat)
		}
		origin := s.pos
		for _, left := range []bool{false, true} {
			for _, hz := range []int{30, 60, 120} {
				dt := 1 / float32(hz)
				subject.pos = corner
				s.cameraFollowing, s.leftShoulder, s.yaw, s.pitch = false, left, 0, restingPitch
				p, d := s.shotRay()
				s.followCamera(dt)
				eye := s.viewCamera().Position
				for range hz {
					s.followCamera(dt)
					if s.cameraDistance < s.framing.distance-.001 || s.cameraActorFade > 0 || rl.Vector3Distance(eye, s.viewCamera().Position) > .001 {
						t.Fatalf("seat %d, left %t, %d Hz: camera collapsed or drifted from %v to %v at %.2f m", seat, left, hz, eye, s.viewCamera().Position, s.cameraDistance)
					}
				}
				if q, v := s.shotRay(); q != p || v != d || s.leftShoulder != left {
					t.Fatal("moved aim or changed shoulder")
				}
				subject.pos.X -= 1.2
				for range hz {
					s.followCamera(dt)
				}
				if rl.Vector3Length(s.cameraEyeOffset) > .01 || s.cameraActorFade != 0 {
					t.Fatal("camera stayed off center in open space", s.cameraEyeOffset)
				}
			}
		}
		if seat != 0 && s.pos != origin {
			t.Fatal("spectating moved the fallen hero")
		}
	}
}

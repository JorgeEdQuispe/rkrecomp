package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestGuideCameraTiming(t *testing.T) {
	const radians = math.Pi / 180
	for _, hz := range []int{20, 30, 60, 120} {
		dt := 1 / float32(hz)
		s := &scene{mouseLook: true, onFloor: true, actor: &geometry{class: &classes[0]},
			level: &geometry{}, yaw: 179 * radians, pitch: restingPitch}
		r := stageGuide{world: s, rate: 2, tracks: [][]routeFrame{{{}, {}}}}
		s.followCamera(dt)
		if cam := r.playbackCamera(dt); cam != s.viewCamera() {
			t.Fatal("initial view changed")
		}
		s.yaw = -179 * radians
		for range hz {
			r.playbackCamera(dt)
			if r.look.yaw < 179*radians || r.look.yaw > 181.001*radians {
				t.Fatalf("long rotation across pi at %d Hz", hz)
			}
		}
		s.yaw, s.pitch = -10*radians, 1.36
		s.followCamera(dt)
		aim, pivot := s.viewCamera(), s.target
		origin, dir := s.shotRay()
		for frame := range hz {
			yaw, pitch := r.look.yaw, r.look.pitch
			cam := r.playbackCamera(dt)
			if math.Abs(r.look.yaw-yaw) > 480.001*radians/float64(hz) ||
				math.Abs(r.look.pitch-pitch) > 240.001*radians/float64(hz) {
				t.Fatalf("instant turn at %d Hz on frame %d", hz, frame)
			}
			if frame == 0 && cam == aim {
				t.Fatal("camera snapped to recorded aim")
			}
		}
		if math.Abs(math.Remainder(r.look.yaw-s.yaw, 2*math.Pi)) > .0001 || math.Abs(r.look.pitch-s.pitch) > .0001 {
			t.Fatalf("camera did not settle at %d Hz", hz)
		}
		if o, d := s.shotRay(); o != origin || d != dir || pivot != s.target || aim != s.viewCamera() || r.next != 0 {
			t.Fatal("viewer affected simulation, aim or gameplay camera")
		}
		s.pos.X, s.yaw = 20, math.Pi
		s.followCamera(dt)
		if r.playbackCamera(dt) != s.viewCamera() {
			t.Fatal("teleport must cut to the new room")
		}
		s.yaw, r.paused = 0, true
		if r.playbackCamera(dt) != s.viewCamera() || r.look.active {
			t.Fatal("paused frame did not use exact aim")
		}
	}
}

func TestV292GuideCameraClearance(t *testing.T) {
	s := towerCameraScene(t)
	r := stageGuide{world: s, rate: 2, tracks: [][]routeFrame{{{}, {}}}}
	s.guide = &r
	const dt = 1.0 / 60
	// Both endpoints face along the wall. The interpolated boom points
	// straight through it partway through the turn.
	s.pos, s.pitch, s.yaw = rl.NewVector3(11.5, 0, -1), restingPitch, -.28
	s.cameraFollowing = false
	s.followCamera(dt)
	r.playbackCamera(dt)
	s.yaw = 2.84
	s.followCamera(dt)
	aim := s.viewCamera()
	compressed := false
	for frame := range 150 {
		cam := r.playbackCamera(dt)
		if cam.Position.X > 11.91 || s.viewCamera() != aim {
			t.Fatalf("wall or aiming error at %d: %v", frame, cam.Position)
		}
		compressed = compressed || s.actorView(cam).selfFade > .5
	}
	if !compressed || r.look.fade != 0 || r.look.distance < 3 {
		t.Fatalf("shoulder did not compress and recover: %+v", r.look)
	}
}

// Use the actual final poses from each campaign. A forward lunge, a raised
// maul or a bow in a corner can extend well outside the standing body box.
func checkGuideVictory(t *testing.T, s *scene, stage int) {
	t.Helper()
	actor, feet := s.activeActor(), s.playerDrawPos()
	if actor.hidesForStrike() {
		t.Fatalf("stage %d: invisible final pose", stage)
	}
	torso := rl.Vector3Add(feet, rl.Vector3{Y: actor.motion.standingHeight * .5})
	head := rl.Vector3Add(feet, rl.Vector3{Y: actor.motion.standingHeight * .9})
	if bone, ok := actor.motion.play.BonePose("Head"); ok {
		head = actor.posePoint(bone, feet, s.poseFacing())
	}
	for _, fov := range cameraFOVs {
		for _, left := range []bool{false, true} {
			view := *s
			view.fieldOfView, view.leftShoulder = fov, left
			view.lights = &sceneLights{} // exercise the cutaway even in a simulation-only run
			r := stageGuide{world: &view, tracks: [][]routeFrame{{{}}}, next: 1, paused: true}
			view.guide = &r
			aim := view.viewCamera()
			cam := r.playbackCamera(0)
			if !view.showingGuideVictory() || cam == aim || cam.Fovy != float32(fov) || cam != r.playbackCamera(.05) ||
				view.viewCamera() != aim || view.actorView(cam).selfFade != 0 {
				t.Fatalf("stage %d, %d° left=%t: final shot lost or recorded aim changed", stage, fov, left)
			}
			cut := view.decorView(cam, feet)
			for _, point := range []rl.Vector3{torso, head} {
				ray := rl.Vector3Subtract(point, cam.Position)
				dir, d := rl.Vector3Normalize(ray), rl.Vector3Length(ray)
				if view.level.hitWithin(point, rl.Vector3Negate(dir), d+.1).Hit {
					t.Fatalf("stage %d, %d° left=%t: camera behind a wall", stage, fov, left)
				}
				h := view.level.decorHit(rl.NewRay(cam.Position, dir), d*.96)
				if h.Hit && (!cut.portrait || cut.length <= 0 || floorDistance(h.Point, feet) >= victoryClearRadius) {
					t.Fatalf("stage %d, %d° left=%t: decoration between eye and hero at %v", stage, fov, left, h.Point)
				}
			}
			forward := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
			right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
			vertical := rl.Vector3CrossProduct(right, forward)
			slope := float32(math.Tan(float64(fov) * math.Pi / 360))
			offset := rl.Vector3Subtract(feet, cam.Position)
			actor.previewPoints(view.poseFacing(), -1, func(p rl.Vector3) {
				v := rl.Vector3Add(p, offset)
				z := rl.Vector3DotProduct(v, forward)
				x, y := rl.Vector3DotProduct(v, right)/(z*slope), rl.Vector3DotProduct(v, vertical)/(z*slope)
				// Reserve the top 15% for the heading and the lower 28% for controls.
				if !(z > 1 && abs32(x) < .8 && y > -.44 && y < .70) {
					t.Fatalf("stage %d, %d° left=%t: pose clipped at %v, projected %.3f %.3f depth %.3f", stage, fov, left, p, x, y, z)
				}
			})
			r.jumpTo(s, r.length())
			if view.showingGuideVictory() || r.look.active {
				t.Fatal("a seek retained the previous victory shot")
			}
		}
	}
}

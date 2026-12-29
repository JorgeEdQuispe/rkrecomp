package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292CharacterSoundSources(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 player skeletons")
	}
	file, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, c := range classes {
		for _, body := range []string{c.body(), "modelssv/players/" + c.id + "/chaos/" + c.id + ".smc"} {
			play, err := pack.NewPlayback(body, nil)
			if err != nil {
				t.Fatal(err)
			}
			play.Sample(0)
			g := geometry{class: &c, motion: &actorMotion{play: play}}
			g.model.Transform = rl.MatrixIdentity()
			pos := rl.NewVector3(11, 2, -3)
			s := scene{actor: &g, level: &geometry{}, pos: pos, facing: 90, effects: &effectBank{}}
			for _, foot := range []string{"L_Foot", "R_Foot"} {
				pose, ok := play.BonePose(foot)
				if !ok {
					t.Fatal(body, foot)
				}
				s.footfall(&g, pos, 90, foot == "L_Foot")
				point := s.effects.pending[len(s.effects.pending)-1].source
				if got := point.worldPoint(&g, rl.Vector3{}, 0); got != g.posePoint(pose, pos, 90) {
					t.Fatal(body, foot, "contact moved from its world point")
				}
			}
			s.playerCue("jump_voice")
			voice := s.effects.pending[len(s.effects.pending)-1].source
			head, ok := play.BonePose("Head")
			if !ok || voice.worldPoint(&g, pos, 90) != g.posePoint(head, pos, 90) {
				t.Fatal(body, "jump voice did not follow head")
			}
			if body == c.body() {
				for slot := range c.gear {
					g.weaponSlot = slot
					if c.id == "battlebow" && slot == 1 {
						g.arrow.MeshCount = 1 // the bow and arrow use different hands
					}
					grip, ok := g.weaponPose(slot)
					s.playerCue("swing_1")
					swing := s.effects.pending[len(s.effects.pending)-1].source
					if !ok || swing.worldPoint(&g, pos, 90) != g.posePoint(grip, pos, 90) {
						t.Fatal(body, slot, "swing sound did not follow the held weapon")
					}
				}
			}
		}
	}
}

func TestListenerDistanceAndStereo(t *testing.T) {
	s := scene{radius: 3, target: up}
	source := rl.Vector3{X: 1}
	sample := func() (float32, float32) {
		cam := s.viewCamera()
		right := rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Subtract(cam.Target, cam.Position), cam.Up))
		return spatialLevels(cam.Position, right, source)
	}
	near, pan := sample()
	s.radius = 18
	far, _ := sample()
	s.yaw = math.Pi
	_, reverse := sample()
	if near < far*4 || pan <= 0 || reverse >= 0 {
		t.Fatalf("zoom/orbit mix: near %g far %g, pan %g -> %g", near, far, pan, reverse)
	}
}

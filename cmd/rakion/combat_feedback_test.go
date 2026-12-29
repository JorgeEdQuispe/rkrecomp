package main

import (
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestDamageFeedBounds(t *testing.T) {
	var f damageFeed
	f.record(up, 0)
	f.record(up, -1)
	if len(f.marks) != 0 {
		t.Fatal("a miss produced damage text")
	}
	for i := 1; i <= 40; i++ {
		f.record(up, i)
	}
	if len(f.marks) != 32 || f.marks[0].amount != 9 || f.marks[31].amount != 40 {
		t.Fatal("wrong damage tail")
	}
	f.advance(damageLife)
	if len(f.marks) != 0 {
		t.Fatal("stale marks")
	}
}
func TestChaosBeadReveal(t *testing.T) {
	m := waveRun{elapsed: 2}
	m.gainChaos(1)
	m.elapsed += chargeReveal / 2
	if fill := m.beadFill(0); fill < .49 || fill > .51 || m.beadFill(1) != 0 || m.chaosReady() {
		t.Fatal("incorrect single bead", fill)
	}
	m.gainChaos(5)
	m.elapsed += 1
	if !m.chaosReady() || m.beadFill(4) != 1 {
		t.Fatal("incomplete arc")
	}
	m.activateChaos()
	if m.chaosReady() || m.chaosPoints != 1 || m.beadFill(0) != 1 || m.beadFill(1) != 0 {
		t.Fatal("incorrect remaining charge")
	}
}
func TestV292FloatingDamageSweep(t *testing.T) {
	withPracticeHeroes(t, []int{4}, func(t *testing.T, s *scene) {
		s.pos, s.yaw = rl.Vector3{}, 0
		if err := s.startPracticeGroup("nak"); err != nil {
			t.Fatal(err)
		}
		s.actor.motion.hasPoseYaw = false
		s.updatePlayerPose(s.actor, standing, rl.Vector3{}, 1./60, 1)
		const dt = float32(1. / 60)
		m := s.level.waves
		held := int((chargeHoldDelay+s.actor.motion.play.ClipTime("Swing_Draw"))/dt) + 3
		for frame := 0; frame < held+240; frame++ {
			state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
			click, alt := s.combatInput(dt, padMotion{secondary: attackButton{pressed: frame == 0, held: frame < held, released: frame == held}})
			m.update(s, dt, &state, click, alt, false)
			s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, 1)
			marks := s.level.combatFX.damage.marks
			if len(marks) == 0 {
				continue
			}
			if len(marks) != 6 {
				t.Fatalf("six targets, got %d marks", len(marks))
			}
			for i, mark := range marks {
				if mark.amount != m.enemies[i].practiceHit.damage || mark.amount == 0 {
					t.Fatalf("target %d: %+v", i, mark)
				}
			}
			if path := os.Getenv("RAKION_DAMAGE_CAPTURE"); path != "" {
				rl.SetWindowSize(960, 600)
				uiFont = loadInterfaceFont()
				defer func() { rl.UnloadFont(uiFont); uiFont = rl.Font{} }()
				if s.lights == nil {
					s.lights = newSceneLights(s.shader)
					defer s.lights.close()
				}
				s.showHitboxes = false
				camera := rl.NewCamera3D(rl.NewVector3(3.2, 3, 4.8), rl.NewVector3(0, .7, 0), up, 42, rl.CameraPerspective)
				target := rl.LoadRenderTexture(960, 600)
				defer rl.UnloadRenderTexture(target)
				rl.BeginTextureMode(target)
				rl.ClearBackground(rl.Gray)
				s.drawWorld(camera, false, 0)
				s.drawRivalHUD(camera, 1, 960, 600)
				rl.EndTextureMode()
				img := rl.LoadImageFromTexture(target.Texture)
				defer rl.UnloadImage(img)
				rl.ImageFlipVertical(img)
				rl.ExportImage(*img, path)
			}
			return
		}
		t.Fatal("no confirmed hit")
	})
}

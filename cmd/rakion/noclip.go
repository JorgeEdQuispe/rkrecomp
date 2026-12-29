package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type flightView struct {
	yaw, pitch float64
}

// Count press edges, including those made while the first jump is airborne.
// Only the third press is consumed instead of going to normal jump handling.
func (s *scene) tapJump(now float64) bool {
	if !s.noclipEnabled || s.level == nil || !s.onFloor || s.showSector {
		return false
	}
	if now-s.lastJumpTap > .32 {
		s.jumpTaps = 0
	}
	s.lastJumpTap = now
	s.jumpTaps++
	if s.jumpTaps < 3 {
		return false
	}
	s.jumpTaps = 0
	if s.noclip != nil {
		s.stopFlight()
	} else {
		s.noclip = &flightView{yaw: s.yaw, pitch: s.pitch}
		if p := s.level.duel.practice; p != nil {
			p.demo = false
		}
	}
	return true
}

func (s *scene) fly(input rl.Vector3, distance float32) {
	v := s.noclip
	back := cameraDirection(v.yaw, v.pitch)
	right := cameraDirection(v.yaw+math.Pi/2, 0)
	dir := rl.Vector3Add(rl.Vector3Scale(right, input.X), rl.Vector3Scale(back, input.Z))
	dir.Y += input.Y
	s.pos = rl.Vector3Add(s.pos, rl.Vector3Scale(dir, distance/max(1, rl.Vector3Length(dir))))
}

func (s *scene) stopFlight() {
	if v := s.noclip; v != nil {
		s.yaw, s.pitch = v.yaw, v.pitch
		s.noclip = nil
		s.cameraFollowing = false
		s.stepOffset, s.cameraObstructionHold = 0, 0
		// The ordinary fall sweep finds the floor under the new position.
		s.jumping, s.verticalSpeed = true, 0
		s.jumpBuffer, s.ledgeGrace = 0, 0
	}
}

func (s *scene) setNoclip(enabled bool) (string, bool) {
	if s.level == nil || !s.onFloor || s.showSector {
		return "Entra en un mapa jugable para usar /noclip.", false
	}
	s.jumpTaps = 0
	s.noclipEnabled = enabled
	if !enabled {
		s.stopFlight()
		return "Noclip desactivado.", true
	}
	return "Noclip habilitado. Pulsa salto 3 veces para entrar o salir del vuelo.", true
}

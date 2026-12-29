package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Local seats own emitters only. Resolve a guest's bone on the correct
// skeleton before passing the event to the shared bank. Never retain a
// pointer to a character after a replay seek, respawn or class change.
type localEmitter struct {
	bank *effectBank
	body *scene
}

func (s *scene) bindLocalAudio() {
	if s.level == nil || s.level.waves == nil || s.level.waves.seat != 0 {
		return
	}
	m := s.level.waves
	if a := m.battle; a != nil {
		// AI fighters are sources too. A human in one of these seats
		// uses the same path, even when there is a second viewport.
		for i := 1; i < len(a.players); i++ {
			a.players[i].body.relayAudio(s.effects)
		}
	} else if p := m.party; p != nil {
		for i := 1; i < len(p.seats); i++ {
			p.seats[i].body.relayAudio(s.effects)
		}
	}
}

func (s *scene) relayAudio(bank *effectBank) {
	if s == nil {
		return
	}
	if bank == nil {
		s.effects = nil
	} else if s.effects == nil || s.effects.relay.bank != bank {
		s.effects = &effectBank{pack: bank.pack, relay: localEmitter{bank, s}}
	}
}

type listener struct{ eye, right rl.Vector3 }

func soundListener(cam rl.Camera3D) listener {
	return listener{cam.Position, rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Subtract(cam.Target, cam.Position), cam.Up))}
}

// One speaker pair serves every viewport. Use the nearest eye for
// attenuation, and bias the stereo image towards that player's panel.
// A shared impact is still played only once even if four players see it.
func localLevels(views []listener, pos rl.Vector3) (float32, float32) {
	if len(views) == 1 {
		return spatialLevels(views[0].eye, views[0].right, pos)
	}
	var volume, pan, total float32
	for i, v := range views {
		gain, direction := spatialLevels(v.eye, v.right, pos)
		side := float32(-.42)
		if i%2 == 1 {
			side = .42
		}
		weight := gain * gain
		total += weight
		pan += weight * (side + .58*direction)
		volume = max(volume, gain)
	}
	return volume, pan / max(.00000001, total)
}

func (s *scene) listenField(cam rl.Camera3D) {
	if s.effects == nil {
		return
	}
	var views [4]listener
	views[0] = soundListener(cam)
	n := 1
	if s.splitRound() != nil {
		n = s.localCount()
		for i := 1; i < n; i++ {
			b := s.localView(i)
			c := b.lastCamera
			if c.Fovy == 0 {
				c = b.viewCamera()
			}
			views[i] = soundListener(c)
		}
	}
	s.effects.listenViews(views[:n], s.activeActor(), s.playerDrawPos(), s.poseFacing())
}

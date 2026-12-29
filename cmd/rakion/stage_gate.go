package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A room switch can also open the exit, start a wave or display a message.
// Delay only the closing panel. Keep each crossing while a teammate catches
// up, even when the first player has already reached the next room.
func (a *armedEvent) doorClear(m *waveRun, host *scene, e rkassets.StageEvent) bool {
	var door *levelDoor
	for i := range host.level.doors {
		d := &host.level.doors[i]
		if d.id == e.Doors[0] {
			door = d
			break
		}
	}
	if door == nil || !door.open {
		return true
	}
	count := 1
	if m.party != nil {
		count = len(m.party.seats)
	}
	clear := true
	for i := 0; i < count; i++ {
		b := host
		if m.party != nil {
			b = m.party.seats[i].body
			if b.level.duel.playerHP <= 0 {
				continue
			}
		}
		bit := uint8(1) << i
		if b.level.inRoom(a.entry, b.pos) && b.beyondGate(a.entry, door) {
			a.arrived |= bit
		} else if rl.Vector3DistanceSqr(b.pos, worldPoint(door.path.Pivot)) < 16 {
			// Stepping back across the threshold cancels the crossing.
			a.arrived &^= bit
		}
		clear = clear && a.arrived&bit != 0
	}
	return clear
}

// The script cuts power on arrival at each Caloff floor. The previous
// hatch remains open for teammates still climbing. Match the actual pivot
// to its shaft so this cannot unlock a higher floor's guardian.
func (g *geometry) poweredShaft(shaft rkassets.RoomBounds) bool {
	m := g.waves
	if m == nil || !m.liftDisabled {
		return true
	}
	if m.party != nil {
		for i := range g.doors {
			d := &g.doors[i]
			if d.open && strings.HasPrefix(d.id, "door") && shaft.Contains(d.path.Pivot) {
				return true
			}
		}
	}
	return false
}

func (s *scene) activeLift() (rl.Vector3, bool) {
	for _, shaft := range s.level.rooms["magic square"] {
		if s.pos.Y >= shaft.Min[1]-1 && s.pos.Y < shaft.Max[1]-1 && s.level.poweredShaft(shaft) {
			pos := rl.Vector3Lerp(worldPoint(shaft.Min), worldPoint(shaft.Max), .5)
			pos.Y = shaft.Min[1]
			return pos, true
		}
	}
	return rl.Vector3{}, false
}

// In Thora the corridor starts half a metre BEFORE the front of its
// sliding panel. A hero leaning against a closed door is already inside
// the sector. Check the trailing edge of the hero against the mesh.
func (s *scene) beyondGate(entry string, d *levelDoor) bool {
	rooms := s.level.rooms[entry]
	if !strings.HasPrefix(entry, "way") || len(rooms) != 1 || d.path.Degrees != 0 {
		return true
	}
	centre := rl.Vector3Scale(rl.Vector3Add(worldPoint(rooms[0].Min), worldPoint(rooms[0].Max)), .5)
	radius := s.heroBody().radius
	for _, part := range s.level.collisionMeshes {
		if part.door != d {
			continue
		}
		lo, hi := part.bounds.Min, part.bounds.Max
		x, goal, a, b := s.pos.X, centre.X, lo.X, hi.X
		if hi.Z-lo.Z < hi.X-lo.X {
			x, goal, a, b = s.pos.Z, centre.Z, lo.Z, hi.Z
		}
		if goal > b && x-radius < b || goal < a && x+radius > a {
			return false
		}
	}
	return true
}

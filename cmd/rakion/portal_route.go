package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func (m *waveRun) linkedRooms() bool {
	return m != nil && m.data != nil && (m.data.ID == 27 || m.data.ID == 44 || m.data.ID == 47)
}

func (m *waveRun) portalTrigger(w rkassets.WorldTeleport) contactBox {
	box := warpTrigger(w)
	// Thora's room 4 -> 8 pad starts 4.25 m above a flat floor.
	// Even the apex (2.401 m plus a 1.8 m body) misses by ~5 cm.
	// Give its lower edge 10 cm of clearance, keeping the top and
	// sides fixed. Other pads and the actual jump remain unchanged.
	if m != nil && m.data != nil && strings.HasSuffix(m.data.Map, "/stageb.wld") &&
		w.Origin == [3]float32{-46.13, 4.25, -165} {
		box.center.Y -= .05
		box.half[1] += .05
	}
	return box
}

// Some walls and props have solid faces far below the playable floor.
// Landing there never reaches the world's out-of-bounds respawn. Keep the
// exit the player actually used even when the script removes that portal.
func (m *waveRun) recoverStageFall(s *scene) bool {
	if s.pos.Y >= -3 || m == nil || m.data == nil || m.finished || m.battle != nil || m.tutorial != nil || m.formation != nil {
		return false
	}
	switch {
	case strings.HasSuffix(m.data.Map, "/stagee.wld"):
		// The playable lower deck in Luman is at 0 m. The "down"
		// sectors under the entry hall and ramps go to -40 m.
	case strings.HasSuffix(m.data.Map, "/stageb.wld"):
		// Thora's third room has a real lower floor at -8 m and a
		// return portal. Keep the whole recess including its rim.
		for _, r := range s.level.rooms["room3"] {
			if s.pos.Y >= r.Min[1]-1 && s.pos.X >= r.Min[0]-1 && s.pos.X <= r.Max[0]+1 &&
				s.pos.Z >= r.Min[2]-1 && s.pos.Z <= r.Max[2]+1 {
				return false
			}
		}
	default:
		return false
	}
	s.spawn()
	if pad := m.lastPortal; pad != nil {
		s.pos, s.facing = worldPoint(pad.Destination), pad.Heading
		s.yaw = float64(s.facing) * math.Pi / 180
		s.jumping = true
	}
	if m.elapsed >= m.messageUntil {
		m.message, m.messageUntil = "Has caído. Vuelves a la entrada de la sala.", m.elapsed+2
	}
	return true
}

// A bridge and the floor beneath it can share a sector. While the hero is
// below the bridge, its exit is unreachable even when it is closer in 3D.
// Do not treat a one-way link to a different room as a recovery pad.
func (g *geometry) recoveryPortal(feet rl.Vector3) (rkassets.WorldTeleport, bool) {
	var pad rkassets.WorldTeleport
	best := float32(85 * 85)
	for _, w := range g.teleports {
		if abs32(w.Origin[1]-feet.Y) > 2 || w.Destination[1]-feet.Y <= 3 {
			continue
		}
		origin := worldPoint(w.Origin)
		d := rl.Vector3DistanceSqr(feet, origin)
		if d >= best {
			continue
		}
		for name := range g.rooms {
			if strings.HasPrefix(name, "room") && g.inRoom(name, feet) && g.inRoom(name, origin) && g.inRoom(name, worldPoint(w.Destination)) {
				best, pad = d, w
				break
			}
		}
	}
	return pad, best < 85*85
}

// Thora and Zadro open one-way links as rooms are cleared. A marker in
// a neighbouring room may take several portals to reach, while walking
// toward its coordinates leads straight into the separating wall.
func (g *geometry) portalRoom(pos rl.Vector3) string {
	var room string
	best := float32(math.MaxFloat32)
	for name, bounds := range g.rooms {
		if !strings.HasPrefix(name, "room") && !strings.HasPrefix(name, "sroom") {
			continue
		}
		// Zadro's portals are recessed into the wall, outside the BSP
		// sector. In Thora the walkable floor extends a fraction beyond
		// the sector. Only navigation may use the bounding box fallback.
		for _, r := range bounds {
			d := float32(-1)
			if !r.Contains([3]float32{pos.X, pos.Y + .8, pos.Z}) {
				d = max(0, r.Min[0]-pos.X, pos.X-r.Max[0], r.Min[2]-pos.Z, pos.Z-r.Max[2],
					r.Min[1]-pos.Y-.8, pos.Y+.8-r.Max[1])
				if d > .5 {
					continue
				}
			}
			if d < best || d == best && name < room {
				room, best = name, d
			}
		}
	}
	return room
}

func (s *scene) linkedPortal() (rkassets.WorldTeleport, bool) {
	g := s.level
	m := g.waves
	here := g.portalRoom(s.pos)
	if m.data.ID == 44 && here == "room12" {
		here = "room1"
	}
	if here == "" {
		return rkassets.WorldTeleport{}, false
	}
	for _, c := range m.enemies {
		if !c.friendly && c.enemyHP > 0 && c.room == here {
			return rkassets.WorldTeleport{}, false
		}
	}
	// Build distances backwards from all outstanding rooms, considering
	// only links which the script has actually opened.
	steps := make(map[string]int)
	for _, p := range m.pending {
		if p.triggered || m.occupied[p.key] {
			continue
		}
		event := m.data.Events[p.key]
		switch event.Action {
		case "locate":
			room, _, _ := strings.Cut(event.Target, "_")
			steps[room] = 1
		case "entered":
			for _, room := range event.Subjects {
				steps[room] = 1
			}
		}
	}
	if m.data.ID == 44 && strings.HasPrefix(here, "sroom") {
		// The final side room unlocks a door in the central hall.
		steps["room1"] = 1
	}
	if len(steps) == 0 {
		for _, c := range m.enemies {
			if !c.friendly && c.enemyHP > 0 {
				steps[c.room] = 1
			}
		}
	}
	if steps[here] != 0 || len(steps) == 0 {
		return rkassets.WorldTeleport{}, false
	}
	type edge struct {
		from, to string
		portal   rkassets.WorldTeleport
	}
	edges := make([]edge, 0, len(g.teleports))
	for _, w := range g.teleports {
		a, b := g.portalRoom(worldPoint(w.Origin)), g.portalRoom(worldPoint(w.Destination))
		if a != "" && b != "" && a != b {
			edges = append(edges, edge{a, b, w})
		}
	}
	for depth := 1; depth <= len(edges); depth++ {
		changed := false
		for _, e := range edges {
			if steps[e.to] == depth && steps[e.from] == 0 {
				steps[e.from] = depth + 1
				changed = true
			}
		}
		if !changed || steps[here] > 0 {
			break
		}
	}
	best := float32(math.MaxFloat32)
	var next rkassets.WorldTeleport
	for _, e := range edges {
		if e.from == here && steps[e.to]+1 == steps[here] {
			d := rl.Vector3DistanceSqr(s.pos, worldPoint(e.portal.Origin))
			if d < best {
				best, next = d, e.portal
			}
		}
	}
	return next, best < math.MaxFloat32
}

// Luman IV alternates between the bridge, its lower floor and a sealed
// hall. A distant target can be closer than the guard holding the portal
// closed. Guide each player from their own floor without retargeting them.
type lumanCue struct {
	guard *stageCreature
	pad   rkassets.WorldTeleport
	text  string
}

func (s *scene) lumanRoute() lumanCue {
	g := s.level
	m := g.waves
	if m == nil || m.data == nil || m.data.ID != 48 || m.battle != nil || m.finished {
		return lumanCue{}
	}
	room, other := "room4", "room5"
	if g.inRoom(other, s.pos) {
		room, other = other, room
	} else if !g.inRoom(room, s.pos) {
		return lumanCue{}
	}
	outside := false
	var guard *stageCreature
	distance := float32(math.MaxFloat32)
	for i := range m.enemies {
		c := &m.enemies[i]
		if c.friendly || c.enemyHP <= 0 {
			continue
		}
		if c.room != room {
			outside = outside || c.room == other
			continue
		}
		if room != "room4" || c.pos.Y >= 5 {
			return lumanCue{}
		}
		if d := rl.Vector3DistanceSqr(s.pos, c.pos); d < distance {
			guard, distance = c, d
		}
	}
	if guard != nil {
		text := "Vence al guardia marcado en dorado"
		if s.pos.Y >= 5 {
			text = "Baja por un lateral del puente y vence al guardia"
		}
		return lumanCue{guard: guard, text: text}
	}
	if room == "room4" && s.pos.Y < 5 {
		if w, ok := g.recoveryPortal(s.pos); ok {
			return lumanCue{pad: w, text: "Usa el portal verde para subir al puente"}
		}
	}
	if !outside {
		return lumanCue{}
	}
	var cue lumanCue
	for _, w := range g.teleports {
		from := worldPoint(w.Origin)
		d := rl.Vector3DistanceSqr(s.pos, from)
		if d < distance && g.inRoom(room, from) && g.inRoom(other, worldPoint(w.Destination)) {
			cue, distance = lumanCue{pad: w, text: "Entra en el portal verde para cambiar de sala"}, d
		}
	}
	return cue
}

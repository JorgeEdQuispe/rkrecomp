package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The foot material follows the original brush, independent of the current
// shading mode or an optional user paint. A moving brush keeps its own table.
type footMaterial uint8

const (
	footGround footMaterial = iota
	footWood
	footSnow
	footGrass
	footSand
	footWater
)

var footCues = [...]struct{ left, right, land string }{
	footGround: {"action/walkl", "action/walkr", "action/land_ground"},
	footWood:   {"action/walkwoodl", "action/walkwoodr", "action/land_ground"},
	footSnow:   {"action/walksnowl", "action/walksnowr", "action/land_snow"},
	footGrass:  {"action/walkgrassl", "action/walkgrassr", "action/land_grass"},
	footSand:   {"action/walksandl", "action/walksandr", "action/land_ground"},
	footWater:  {"action/walkwaterl", "action/walkwaterr", "action/land_water"},
}

func footTexture(ref string) footMaterial {
	switch ref {
	case "texturessv/levels/icefield/greenfield_a8.tex", "texturessv/levels/icefield/greenfield_b1.tex", "texturessv/levels/icefield/greenfield_c2.tex", "texturessv/levels/icefield/greenfield_c2b.tex", "texturessv/levels/stagea/grass.tex":
		return footGrass
	case "texturessv/levels/icefield/icefield_h5.tex":
		return footGround
	}
	switch arenaMaterialNames[arenaMaterials[ref]] {
	case "wood":
		return footWood
	case "snow":
		return footSnow
	case "soil":
		return footSand
	}
	// Lava, ice, pool rims and other painted scenery are not water.
	if strings.HasSuffix(ref, "/water.tex") {
		return footWater
	}
	return footGround
}

// Use the animated toe position horizontally, and limit the probe to the
// current tread. A toe over the edge of a balcony cannot hear the basement.
func (g *geometry) footing(at rl.Vector3) footMaterial {
	if g == nil || len(g.floorSounds) == 0 && len(g.doors) == 0 {
		return footGround
	}
	origin := at
	origin.Y += maxStepUp + .04
	var floor footMaterial
	hit := g.traceHit(origin, down, 2*(maxStepUp+.04), &floor)
	if !hit.Hit || abs32(hit.Normal.Y) < .55 {
		return footGround
	}
	return floor
}

func (s *scene) footfall(actor *geometry, at rl.Vector3, yaw float32, left bool) {
	if s.effects == nil {
		return
	}
	bone := "R_Foot"
	if left {
		bone = "L_Foot"
	}
	pos := footPlant(actor, at, yaw, bone)
	cue := footCues[s.level.footing(rl.NewVector3(pos.X, at.Y, pos.Z))]
	if left {
		s.effects.playAt(cue.left, pos)
	} else {
		s.effects.playAt(cue.right, pos)
	}
}

func footPlant(actor *geometry, pos rl.Vector3, yaw float32, bone string) rl.Vector3 {
	if actor != nil && actor.motion != nil {
		if pose, ok := actor.motion.play.BonePose(bone); ok {
			return actor.posePoint(pose, pos, yaw)
		}
	}
	return pos
}

// Repeated network samples must not play the same plant twice. Read the
// clip clock that was used for the two displayed actors, even with lag.
func (s *scene) duelFootfalls(g *geometry, pos rl.Vector3, old, now duelFighter) {
	if old.Class != now.Class || old.Portals != now.Portals || now.HP <= 0 || g == nil || g.motion == nil || s.effects == nil {
		return
	}
	state := movementState(now.Pose)
	if state == landing && movementState(old.Pose) != landing {
		s.effects.playAt(footCues[s.level.footing(now.Pos)].land, now.Pos)
	}
	m := g.motion
	if now.Pos == old.Pos || floorDistance(now.Pos, old.Pos) < .001 {
		return
	}
	hits := m.stepContacts
	if state != walking && state != drawingStrike && !m.aiming {
		if !m.walkingClip() {
			return
		}
		from := float64(old.PoseTime)
		if old.Clip != now.Clip || old.Pose != now.Pose || now.PoseTime < old.PoseTime {
			from = -.000001
		}
		hits = m.play.FootContacts(from, float64(now.PoseTime))
	}
	for i, hit := range hits {
		if hit {
			s.footfall(g, pos, now.BodyYaw, i == 0)
		}
	}
}

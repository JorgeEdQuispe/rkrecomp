package main

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	iceSpikes    = 5
	iceLines     = 3
	iceInterval  = .09      // seconds between successive rows, measured on the swing clip
	iceDuration  = 29 * .03 // ADAT in spine.mdl
	iceHalfWidth = .36
)

// The caster samples the ground once. Both duel clients receive the same
// coordinates, even if the caster has turned or a door has moved since.
type iceProjection struct {
	Point         [iceLines][iceSpikes]rl.Vector3
	Lines         uint8
	Yaw, Interval float32
}

func (v *iceProjection) duration() float32 {
	return iceDuration + (iceSpikes-1)*v.Interval
}

func (v *iceProjection) angle(line int) float32 {
	return v.Yaw + float32(line-int(v.Lines)/2)*10
}

// Follow walkable steps with short probes so a small gap or a low wall
// cannot be skipped between two adjacent spikes. Pack the remaining ice
// against the last valid surface at a ledge or wall.
func (g *geometry) iceLine(from rl.Vector3, yaw float32, air bool) (out [iceSpikes]rl.Vector3) {
	dir := rl.Vector3Negate(cameraDirection(float64(yaw)*rl.Deg2rad, 0))
	last, stopped := from, air
	var travelled float32
	for i := range out {
		goal := .55 + float32(i)
		for !stopped && goal-travelled > .0001 {
			step := min(.19, goal-travelled)
			probe := rl.Vector3Add(last, rl.Vector3{Y: maxStepUp + .02})
			if wall := g.hitWithin(probe, dir, step+.045); wall.Hit {
				stopped = true
				break
			}
			probe = rl.Vector3Add(probe, rl.Vector3Scale(dir, step))
			floor := g.hitWithin(probe, down, 1.13)
			if !floor.Hit {
				// A loose, unmeshed training scene has a level floor.
				if g.staticCollision != nil || len(g.collisionMeshes) > 0 {
					stopped = true
					break
				}
				last = rl.Vector3Add(last, rl.Vector3Scale(dir, step))
			} else if floor.Normal.Y < .5 || floor.Point.Y-last.Y > maxStepUp {
				stopped = true
				break
			} else {
				last = floor.Point
			}
			travelled += step
		}
		out[i] = last
	}
	return
}

func (s *scene) plantIce(lines uint8, interval float32) {
	f := &s.level.combatFX
	v := iceProjection{Yaw: s.facing, Lines: lines, Interval: interval}
	for line := range int(lines) {
		v.Point[line] = s.level.iceLine(s.pos, v.angle(line), s.jumping)
	}
	f.ice, f.ground, f.groundMove, f.groundLeft = v, s.pos, projection, v.duration()
	s.effects.playAt("action/spinejut", s.pos)
}

// Ice is an area attack. One column may reach several bodies and three
// columns may overlap. A long body does not score again on the next row.
func (s *scene) strikeIce(row int) map[*encounter]chaosImpact {
	f, c := &s.level.combatFX, &s.level.duel.chaos
	if row == 0 {
		s.plantIce(iceLines, iceInterval/max(.01, c.rate))
		clear(c.iced)
		if c.iced == nil {
			c.iced = make(map[int]uint8)
		}
	}
	var boxes [iceLines]contactBox
	for i := range boxes {
		base := f.ice.Point[i][row]
		mat := placedModel(rl.MatrixIdentity(), base, f.ice.angle(i))
		bounds := rl.BoundingBox{Min: rl.NewVector3(-iceHalfWidth, -.16, -.5), Max: rl.NewVector3(iceHalfWidth, 1.7, .5)}
		boxes[i] = transformedBox(bounds, mat)
	}
	if s.showHitboxes {
		s.rememberContact(combatSample{boxes: boxes[:]})
	}
	var hits map[*encounter]chaosImpact
	visit := func(slot int, e *encounter) {
		if e.enemyHP <= 0 || c.iced[slot] == (1<<iceLines)-1 || rl.Vector3DistanceSqr(f.ground, e.pos) > 8*8 {
			return
		}
		body := e.bodyBoxes()
		for i := range boxes {
			bit := uint8(1 << i)
			if c.iced[slot]&bit != 0 {
				continue
			}
			q := combatSample{boxes: boxes[i : i+1]}
			part, ok := q.firstPart(body)
			if !ok || !e.canSeeWithin(s.level, f.ice.Point[i][row], 5) || !e.canTarget(s.level, f.ground) {
				continue
			}
			if s.showHitboxes {
				f.confirmPart(part)
			}
			c.iced[slot] |= bit
			if hits == nil {
				hits = make(map[*encounter]chaosImpact)
			}
			// At a wall the remaining ice concentrates in the same place.
			strength := 24
			for j := row + 1; j < iceSpikes && f.ice.Point[i][j] == f.ice.Point[i][row]; j++ {
				strength += 6
			}
			amount := hits[e].damage + s.combatClass().hitDamage(strength, projection, e.foe())
			hits[e] = chaosImpact{damage: amount, direct: amount, knock: true}
		}
	}
	if m := s.level.waves; m != nil {
		for i := range m.enemies {
			e := &m.enemies[i]
			if !e.friendly && !e.immortal {
				visit(i, &e.encounter)
			}
		}
	} else if e := &s.level.duel; e.active {
		visit(0, e)
	}
	return hits
}

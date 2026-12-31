package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Locomotion uses a stable footprint. A swinging arm or an extended weapon
// can hit the other actor without pushing either actor's feet.
type movementBody struct {
	foot           rl.Vector3
	radius, height float32
}

func (s *scene) heroBody() movementBody { return movementBody{s.pos, .32, 1.8} }

func (d *encounter) movementBody() movementBody {
	foe := d.foe()
	height := foe.height
	if d.motion != nil && d.motion.standingHeight > 0 {
		height = d.motion.standingHeight
	}
	return movementBody{d.pos, foe.radius, height}
}

// Sweep upright cylinders. Intersect the horizontal and vertical time
// intervals, so actors on separate floors don't block each other's path.
func (b movementBody) sweep(obstacle movementBody, delta rl.Vector3) (float32, rl.Vector3) {
	const epsilon = 1e-6
	offset := rl.Vector3Subtract(b.foot, obstacle.foot)
	r := b.radius + obstacle.radius
	horizontal := delta.X*delta.X + delta.Z*delta.Z
	dot := offset.X*delta.X + offset.Z*delta.Z
	outside := offset.X*offset.X + offset.Z*offset.Z - r*r
	side, end := float32(-math.MaxFloat32), float32(1)
	if horizontal > epsilon*epsilon {
		discriminant := dot*dot - horizontal*outside
		if discriminant <= 0 {
			return 1, rl.Vector3{}
		}
		root := float32(math.Sqrt(float64(discriminant)))
		side = (-dot - root) / horizontal
		end = min(end, (-dot+root)/horizontal)
	} else if outside >= 0 {
		return 1, rl.Vector3{}
	}
	capTime := float32(-math.MaxFloat32)
	if delta.Y != 0 {
		t0 := (-b.height - offset.Y) / delta.Y
		t1 := (obstacle.height - offset.Y) / delta.Y
		capTime = min(t0, t1)
		end = min(end, max(t0, t1))
	} else if offset.Y >= obstacle.height-epsilon || offset.Y <= -b.height+epsilon {
		return 1, rl.Vector3{}
	}
	enter := max(side, capTime)
	if end <= max(0, enter) || enter >= 1 {
		return 1, rl.Vector3{}
	}
	if enter < -epsilon {
		// A scripted spawn or teleport can already overlap. Allow escape
		// rather than trapping both actors inside the initial footprint.
		if dot >= 0 {
			return 1, rl.Vector3{}
		}
		enter, side, capTime = 0, 0, -1
	}
	if capTime > side {
		if delta.Y > 0 {
			return max(0, enter), down
		}
		return max(0, enter), up
	}
	n := rl.Vector3Normalize(rl.NewVector3(offset.X+delta.X*enter, 0, offset.Z+delta.Z*enter))
	return max(0, enter), n
}

// At normal speed the slide crosses two player diameters in under 0.2 s.
const bodySlideDelay = .4

// A creature can stop a fall but only terrain can land the player.
// Move across the top using ordinary collision sweeps. The returned
// direction also stops the player's input from cancelling the slide.
func (s *scene) slideOffBody(obstacle *encounter, previous rl.Vector3, step float32) rl.Vector3 {
	before := s.pos
	if previous != (rl.Vector3{}) {
		s.moveOnMap(previous, step)
		if floorDistance(s.pos, before) >= .001 {
			s.cornerSlide = previous
			return previous
		}
	}
	away := rl.NewVector3(before.X-obstacle.pos.X, 0, before.Z-obstacle.pos.Z)
	if rl.Vector3Length(away) < .001 {
		away = cameraDirection(float64(s.facing)*rl.Deg2rad, 0)
	}
	away = rl.Vector3Normalize(away)
	side := rl.NewVector3(-away.Z, 0, away.X)
	if s.timeOnBody >= bodySlideDelay {
		dir := s.bodyExit(obstacle, away, side, step)
		s.moveOnMap(dir, step)
		if s.jumping && floorDistance(before, s.pos) >= .001 {
			s.cornerSlide = dir
		} else {
			s.timeOnBody = 0
		}
		return dir
	}
	for _, dir := range [...]rl.Vector3{away, side, rl.Vector3Negate(side)} {
		s.moveOnMap(dir, step)
		if floorDistance(s.pos, before) >= .001 {
			return away
		}
	}
	// Two walls can block both sides. Cross the top in the opposite
	// direction until the fall resumes, or the next step would undo it.
	s.cornerSlide = rl.Vector3Negate(away)
	s.moveOnMap(s.cornerSlide, step)
	return s.cornerSlide
}

// At a slanted wall two consecutive slides can cancel each other out.
// Probe a complete way off the supporting body, starting with the nearest
// edge and widening by 15 degrees on either side. Only the probe moves
// ahead. The real actor still sweeps one physics step at a time.
func (s *scene) bodyExit(obstacle *encounter, away, side rl.Vector3, step float32) rl.Vector3 {
	radius := s.heroBody().radius + obstacle.movementBody().radius
	stride := max(step, radius/12)
	probe := scene{level: s.level, jumping: true}
	for k := 0; k < 24; k++ {
		angle := float64((k+1)/2) * math.Pi / 12
		if k%2 == 0 {
			angle = -angle
		}
		sin, cos := math.Sincos(angle)
		dir := rl.Vector3Add(rl.Vector3Scale(away, float32(cos)), rl.Vector3Scale(side, float32(sin)))
		probe.pos = s.pos
		for left := 3*radius + stride; left > 0; left -= stride {
			before := probe.pos
			probe.moveOnMap(dir, stride)
			if !probe.jumping || floorDistance(probe.pos, obstacle.pos) >= radius+.0001 {
				return dir
			}
			if floorDistance(before, probe.pos) < .001 {
				break
			}
		}
	}
	return rl.Vector3Negate(away)
}

func (s *scene) sweepCreatures(delta rl.Vector3) (float32, rl.Vector3, *encounter) {
	first := float32(1)
	var normal rl.Vector3
	var obstacle *encounter
	hero := s.heroBody()
	check := func(e *encounter) {
		if e.enemyHP <= 0 {
			return
		}
		if t, n := hero.sweep(e.movementBody(), delta); t < first {
			first, normal, obstacle = t, n, e
		}
	}
	if m := s.level.waves; m != nil {
		for i := range m.enemies {
			check(&m.enemies[i].encounter)
		}
		if a := m.battle; a != nil && delta.Y == 0 && !s.level.duel.specialProtected() {
			if t, n := a.windLimit(a.players[m.seat].team, hero, delta); t < first {
				first, normal, obstacle = t, n, nil
			}
		}
	} else if d := &s.level.duel; d.active {
		check(d)
	}
	return first, normal, obstacle
}

// Campaign creatures use the same solid footprints as the player. Checking
// the proposed step lets chase try another heading before feet interpenetrate.
func (d *encounter) stepLimit(s *scene, delta rl.Vector3) float32 {
	body := d.movementBody()
	m := s.level.waves
	first := float32(1)
	if m != nil && m.party != nil {
		for _, seat := range m.party.seats {
			if seat.body.level.duel.playerHP > 0 {
				t, _ := body.sweep(seat.body.heroBody(), delta)
				first = min(first, t)
			}
		}
	} else if m == nil || m.battle == nil || d != &m.battle.human.encounter {
		first, _ = body.sweep(s.heroBody(), delta)
	}
	if m != nil && (d.pushLeft > 0 || m.data != nil && m.data.ID > 0) {
		for i := range m.enemies {
			other := &m.enemies[i].encounter
			if other != d && other.enemyHP > 0 {
				t, _ := body.sweep(other.movementBody(), delta)
				first = min(first, t)
			}
		}
	}
	return first
}

func (b movementBody) overlaps(other movementBody) bool {
	dx, dz := b.foot.X-other.foot.X, b.foot.Z-other.foot.Z
	r := b.radius + other.radius
	return b.foot.Y < other.foot.Y+other.height && other.foot.Y < b.foot.Y+b.height && dx*dx+dz*dz < r*r
}

// Some reinforcements fall from above a lift that stays powered even
// after the door closes. Below the rim the player is propelled back up
// and cannot fight a creature on the door. Keep the airborne spawn and
// steer its descent to the nearest walkable edge of the opening.
func (m *waveRun) aimLiftDrop(level *geometry, c *stageCreature) {
	if c.dropRemaining <= 0 {
		return
	}
	for _, shaft := range level.rooms["magic square"] {
		rim := shaft.Max[1]
		drop := c.pos.Y - rim
		if drop < 1 || drop >= c.dropRemaining || !shaft.Contains([3]float32{c.pos.X, rim - .1, c.pos.Z}) || !level.poweredShaft(shaft) {
			continue
		}
		landing := *c
		landing.pos.Y = rim
		m.placeCreature(level, &landing)
		if landing.dropRemaining > 0 {
			continue
		}
		delta := rl.Vector3Subtract(landing.pos, c.pos)
		distance := rl.Vector3Length(delta)
		if level.hitWithin(c.pos, rl.Vector3Normalize(delta), distance-.05).Hit {
			continue
		}
		c.dropRemaining = -delta.Y
		delta.Y = 0
		c.dropDrift = rl.Vector3Scale(delta, 1/c.dropRemaining)
		return
	}
}

// Scripted reinforcements and recalled cells can share a marker. Keep an
// unoccupied marker exactly as authored; otherwise look on the same floor.
func (m *waveRun) placeCreature(level *geometry, c *stageCreature) {
	m.tryPlaceCreature(level, c, nil)
}

// A returning ally needs a free spot beside the caller. Keep the exact
// scripted spawn when the caller's body is irrelevant.
func (m *waveRun) tryPlaceCreature(level *geometry, c *stageCreature, caller *movementBody) bool {
	if m.crowd != nil {
		return false
	}
	body := c.movementBody()
	free := func(pos rl.Vector3) bool {
		body.foot = pos
		if (caller != nil || m.battle != nil) && level.inLava(pos) {
			return false
		}
		if caller != nil {
			if body.overlaps(*caller) {
				return false
			}
			if m.party != nil {
				for _, seat := range m.party.seats {
					if seat.body.level.duel.playerHP > 0 && body.overlaps(seat.body.heroBody()) {
						return false
					}
				}
			}
		}
		if m.battle != nil && body.overlaps(m.battle.players[0].body.heroBody()) {
			return false
		}
		for i := range m.enemies {
			other := &m.enemies[i]
			if other != c && other.enemyHP > 0 && body.overlaps(other.movementBody()) {
				return false
			}
		}
		return true
	}
	// Some ground reinforcements spawn on the top plane of a gravity
	// shaft. Only the player can ride the lift. Without a closed door
	// underneath, find footing on the rim instead of dropping a required
	// enemy into the shaft. Preserve airborne and scripted high drops.
	overLift := false
	if c.dropRemaining > 0 {
		for _, lift := range level.rooms["magic square"] {
			if abs32(lift.Max[1]-c.pos.Y) < .1 && lift.Contains([3]float32{c.pos.X, lift.Max[1] - .1, c.pos.Z}) {
				overLift = true
				break
			}
		}
	}
	if !overLift && free(c.pos) {
		return true
	}
	spacing := max(.5, 2*body.radius+.03)
	// Keep a lane open for the hero's first step and shot. Try both
	// flanks at arm's length before the compact ring in tight quarters.
	flank := caller != nil && m.battle == nil
	first := 1
	if flank {
		first = 0
	}
	for ring := first; ring <= 6; ring++ {
		count, dist := ring*8, float32(ring)*spacing
		if ring == 0 {
			count, dist = 2, max(1.35, caller.radius+body.radius+.55)
		}
		for i := range count {
			angle := 2 * math.Pi * float64(i) / float64(count)
			if flank {
				angle += float64(c.facing)*math.Pi/180 + math.Pi/2
			}
			dir := rl.NewVector3(float32(math.Sin(angle)), 0, float32(math.Cos(angle)))
			pos := rl.Vector3Add(c.pos, rl.Vector3Scale(dir, dist))
			if !free(pos) || level.wallContact(c.pos, dir, dist, body.radius, .45, body.height-.15).Hit {
				continue
			}
			if overLift || c.dropRemaining == 0 && c.class != "dragon" {
				floor := level.hit(rl.Vector3Add(pos, up), down)
				tolerance := float32(.45)
				if overLift {
					tolerance = .65
				}
				if !floor.Hit || floor.Normal.Y < .55 || abs32(floor.Point.Y-c.pos.Y) > tolerance || !free(floor.Point) {
					continue
				}
				pos = floor.Point
				c.dropRemaining = 0
			}
			c.pos = pos
			return true
		}
	}
	return false
}

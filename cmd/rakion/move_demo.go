package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	demoStep      = float32(1. / 60)
	maxDemoFrames = 600
)

// These commands also drive the per-target combat audit. A demonstration
// feeds normal input events. Reach, hit frames and recovery all come from
// the current actor, weapon, opponent and encounter.
type moveSequence struct{ form, cmd string }

func moveSequences(a *geometry) []moveSequence {
	var moves []moveSequence
	id := a.class.id
	add := func(form, cmd string) { moves = append(moves, moveSequence{form, cmd}) }
	primary := []string{"combo", "carga", "guardia+I", "avance+I", "salto+I", "llave-frontal", "llave-posterior", "levante"}
	if a.motion.play.ClipTime("Stab_R") > 0 {
		primary = append(primary, "avance+D")
	}
	for _, link := range []movementState{meleeStrike, comboTwo, comboThree} {
		if alt := a.class.rightFinisher(link); alt != standing {
			primary = append(primary, comboClip(alt))
		}
	}
	for _, cmd := range primary {
		add("principal", cmd)
	}
	for _, cmd := range []string{"I", "D", "salto+I", "levante"} {
		add("secundaria", cmd)
	}
	if id == "ninja" {
		add("secundaria", "carga")
	}
	for _, cmd := range []string{"combo", "D", "I+D"} {
		add("caos", cmd)
	}
	if id != "mage" && id != "battlebow" {
		add("caos", "salto+I")
	}
	return moves
}

type moveRun struct {
	moveSequence
	victims                              []*encounter
	center                               *encounter
	ranged, combo                        bool
	links, hold, presses, rightAt, frame int
	jumpAt                               int
}

func (seq moveSequence) linkCount(id string) int {
	form, cmd := seq.form, seq.cmd
	links := 1
	switch cmd {
	case "combo":
		links = len(basicMoveNames[id])
		if form == "caos" {
			links = 3
			if id == "mage" || id == "battlebow" {
				links = 1
			}
		}
	case "Swing_2_R":
		links = 2
	case "Swing_3_R":
		links = 3
	case "Swing_4_R":
		links = 4
	}
	return links
}

func (seq moveSequence) start(s *scene, target practiceTarget, group bool) (*moveRun, error) {
	const dt = demoStep
	form, cmd := seq.form, seq.cmd
	id := s.actor.class.id
	slot := 0
	if form == "secundaria" {
		slot = 1
	}
	s.level.arenaChaosLeft = 0
	s.level.setChaosTime(0)
	s.level.combatFX = combatEffects{}
	s.level.cast = mageCast{}
	s.guarding, s.jumpBuffer, s.ledgeGrace = false, 0, 0
	s.pos, s.jumping, s.verticalSpeed = rl.Vector3{}, false, 0
	s.yaw, s.pitch, s.facing, s.stepOffset, s.padForwardHeld = 0, 0, 0, 0, false
	s.actor.equip(slot)
	var err error
	if group {
		err = s.startPracticeGroup(target.id)
	} else {
		err = s.startPracticeTarget(&target)
	}
	if err != nil {
		return nil, err
	}
	d := &s.level.duel
	m := s.level.waves
	center := d
	victims := []*encounter{d}
	if group {
		victims = nil
		for i := range m.enemies {
			victims = append(victims, &m.enemies[i].encounter)
		}
		center = victims[1]
	}
	if form == "caos" {
		s.level.setChaosTime(60)
		a := s.activeActor()
		a.equip(a.weaponSlot)
		s.demoCombat(standing, padMotion{}, false)
	}
	a := s.activeActor()
	a.motion.hasPoseYaw = false
	if cmd == "llave-posterior" {
		for _, e := range victims {
			e.facing += 180
		}
	}
	ranged := form == "secundaria" && (cmd == "I" || cmd == "carga" || id == "mage" && cmd == "D" || id == "ninja" && cmd == "salto+I")
	if form == "caos" {
		// The bow's two-button spin is a close attack, not a volley.
		ranged = id == "battlebow" && cmd != "I+D" || (id == "ninja" || id == "mage") && cmd == "D"
	}
	rain := id == "ninja" && form == "secundaria" && cmd == "carga"
	// The release itself carries the ninja backwards. Start close
	// enough for the descending fan to reach a low target.
	if ranged && !rain {
		s.pos.Z += 4
	}
	if cmd == "levante" {
		if !s.knockPlayerDown(true) {
			return nil, fmt.Errorf("no se pudo iniciar el levante de %s", id)
		}
	}
	// Point melee at the victim's feet/heading. The largest posed limb
	// can be off to one side, especially at touching distance.
	if ranged {
		seq.aimDemo(s, center)
	}
	hold := 0
	switch {
	case cmd == "carga" && form == "principal":
		hold = int((chargeHoldDelay+s.actor.motion.play.ClipTime("Swing_Draw"))/dt) + 3
	case cmd == "carga" || form == "caos" && cmd == "D":
		hold = 45
	case form == "secundaria" && (cmd == "D" || cmd == "I") && id == "mage":
		hold = 122
	case form == "secundaria" && cmd == "I" && id != "ninja":
		hold = 45
	}

	// The first strike of the demonstration aims at a low target on the
	// way down. The viewer can also test any other input frame from 0–57.
	jumpAt := 43
	if id == "ninja" && form == "secundaria" {
		jumpAt = 57
	}
	if id == "mage" {
		jumpAt = 40
		if cmd == "salto+I" && slot == 1 {
			// The short mace comes down to the right of the caster.
			// Face slightly left to bring the hand over the target.
			s.facing += 24
			s.yaw = float64(s.facing) * rl.Deg2rad
			if target.foe.height > 3 {
				jumpAt = 25 // catch the golem's torso near the apex
			}
			if strings.HasSuffix(target.id, "blazer") {
				// Blazers lean away from the mace. Present their flank.
				center.facing -= 60
			}
		}
	}
	return &moveRun{moveSequence: seq, victims: victims, center: center, ranged: ranged, combo: cmd == "combo" || strings.HasPrefix(cmd, "Swing_"), links: seq.linkCount(id), hold: hold, rightAt: -2, jumpAt: jumpAt}, nil
}

func (r *moveRun) input(s *scene) padMotion {
	form, cmd, frame := r.form, r.cmd, r.frame
	d := &s.level.duel
	press := attackButton{pressed: true, held: true}
	pad := padMotion{}
	switch {
	case r.hold > 0:
		b := attackButton{pressed: frame == 0, held: frame < r.hold, released: frame == r.hold}
		if cmd == "I" {
			pad.primary = b
		} else {
			pad.secondary = b
		}
		if frame == r.hold && r.ranged {
			r.aimDemo(s, r.center)
		}
	case r.combo:
		ready := d.playerWait == 0
		if form != "caos" {
			ready = d.comboBranchAt > 0 && d.playerWait <= d.comboBranchAt+.08 && !d.comboQueued
		}
		if frame == 0 || r.presses < r.links && ready {
			r.presses++
			if strings.HasPrefix(cmd, "Swing_") && r.presses == r.links {
				pad.secondary = press
				r.rightAt = frame
			} else {
				pad.primary = press
			}
		}
		if frame == r.rightAt+1 {
			pad.secondary.released = true
		}
	case strings.HasPrefix(cmd, "avance"):
		if frame == 0 || frame == 2 {
			pad.walk.Z = -1
		}
		if frame == 2 {
			if cmd == "avance+I" {
				pad.primary = press
			} else {
				pad.secondary = press
			}
		}
	case cmd == "salto+I":
		if frame == r.jumpAt {
			pad.primary = press
		}
	case cmd == "D":
		if frame == 0 {
			pad.secondary = press
		}
		if frame == 1 {
			pad.secondary.released = true
		}
	case frame == 0:
		switch cmd {
		case "guardia+I":
			s.guarding = true
			pad.guardHeld = true
			pad.primary = press
		case "I+D":
			pad.primary, pad.secondary = press, press
		case "levante":
			if s.actor.class.id == "swordman" && form == "principal" {
				pad.secondary = press
			} else {
				pad.primary = press
			}
		case "I":
			pad.primary = press
		}
	}

	return pad
}

// A 60 Hz input sample can be replayed or stepped independently of drawing.
func (r *moveRun) advance(s *scene) padMotion {
	pad := r.input(s)
	state := s.movePlayer(rl.Vector3{}, demoStep, travelSpeed, r.cmd == "salto+I" && r.frame == 0)
	s.demoCombat(state, pad, r.frame == 0 && strings.HasPrefix(r.cmd, "llave"))
	r.frame++
	return pad
}

func (s *scene) demoCombat(state movementState, pad padMotion, grip bool) {
	const dt = demoStep
	a, d := s.activeActor(), &s.level.duel
	left, right := s.attackInputFrame(dt, pad, desktopAttacks{grip: grip})
	if m := s.level.waves; m != nil {
		m.update(s, dt, &state, left, right, false)
	} else {
		s.fight(dt, &state, left, right)
	}
	state = s.combatPose(state)
	if d.recovering() {
		state = d.playerAttack
	}
	rate := float32(1)
	if meleeTimed(state) {
		rate = a.class.meleeRate()
	}
	s.updatePlayerPose(a, state, rl.Vector3{}, dt, rate)
	s.sampleSwingTrail(a, state, dt)
}

func (r *moveRun) complete(s *scene) bool {
	g := s.level
	if g.combatFX.groundLeft > .00001 || r.form == "caos" && (g.combatFX.fire.view.visible() || g.prayerLeft() > .00001 || g.combatFX.ringLeft > .00001) {
		return false
	}
	if r.frame <= r.hold+76 || r.combo && r.presses != r.links || g.duel.playerWait > 0 || s.jumping || g.cast.flying != noSpell || len(g.cast.bombs) != 0 || len(g.combatFX.ballistics) != 0 {
		return false
	}
	for _, e := range r.victims {
		if e.knockedDown || e.stunLeft > 0 || e.heldLeft > 0 {
			return false
		}
	}
	return true
}

// Aim only while setting up the demonstration. No change to free aim,
// shot gravity, collision volumes, the human input path or saved routes.
func (seq moveSequence) aimDemo(s *scene, e *encounter) {
	id := s.actor.class.id
	if seq.form == "secundaria" && id == "ninja" && seq.cmd == "carga" {
		aimRouteCamera(s, e.pos)
		if s.level.waves != nil {
			// The sixth target blocks the retreat. Aim down at the
			// front row instead of sending the fan above their heads.
			s.pitch = .75
		}
		return
	}
	point := rl.Vector3Subtract(e.bodyAim(), up)
	aimRouteCamera(s, point)
	if seq.form != "secundaria" || seq.cmd != "I" || id != "blacksmith" && id != "mage" {
		return
	}
	// Both throws add an upward impulse to an aimed velocity. Solve
	// the low arc for the centre of the target at the time of release.
	speed, boost := 18., 4.
	if id == "mage" {
		v := bombVelocity(rl.Vector3{X: 1}, fireBallCharge)
		speed, boost = float64(v.X), float64(v.Y)-.5*flightGravity*float64(demoStep)
	}
	distance := float64(floorDistance(point, s.pos))
	for range 5 {
		t := distance / max(.1, speed*math.Cos(s.pitch))
		height := float64(point.Y-s.pos.Y) - boost*t + .5*flightGravity*t*t
		s.pitch = max(-1.1, min(1.45, -math.Atan2(height, distance)))
	}
}

func aimRouteCamera(s *scene, pos rl.Vector3) {
	look := rl.Vector3Subtract(pos, s.pos)
	s.yaw = math.Atan2(float64(-look.X), float64(-look.Z))
	s.pitch = math.Atan2(float64(-look.Y), math.Hypot(float64(look.X), float64(look.Z)))
	s.facing = float32(s.yaw) * rl.Rad2deg
	if s.ballisticWeapon() == "Bow" {
		// These recordings encode the intended target rather than mouse
		// deltas. Aim a charged shot above distant targets for its drop.
		arrow := s.newBallisticFlight("Bow")
		delta := rl.Vector3Subtract(rl.Vector3Add(pos, up), arrow.pos)
		dist := math.Hypot(float64(delta.X), float64(delta.Z))
		speed := float64(rl.Vector3Length(arrow.velocity))
		s.yaw = math.Atan2(float64(-delta.X), float64(-delta.Z))
		for range 3 {
			t := dist / max(.1, speed*math.Cos(s.pitch))
			s.pitch = -math.Atan2(float64(delta.Y)+.5*flightGravity*t*t, dist)
		}
		s.facing = float32(s.yaw) * rl.Rad2deg
	}
}

package main

import (
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The rolling buffer only runs on the practice floor. Store actual joints
// after the step so jumps, weapon changes and hits keep their original
// timing even when frames are uneven. No keyboard text or screen pixels.
const (
	practiceSeconds = 12.0
	reviewFrames    = 120*12 + 1
)

type practiceInput struct {
	walk                                        rl.Vector3
	left, right                                 attackButton
	jump, roll, grip, guard, swap, sprint, demo bool
}

func livePracticeInput(s *scene) practiceInput {
	if d := s.level.duel.practice; d != nil && d.demo {
		return practiceInput{demo: true}
	}
	if !s.mouseLook {
		return practiceInput{}
	}
	p := gamepadMotion()
	walk := movementInput()
	if walk == (rl.Vector3{}) {
		walk = p.walk
	}
	return practiceInput{
		walk: walk, left: mouseAttackButton(rl.MouseButtonLeft).combined(p.primary), right: mouseAttackButton(rl.MouseButtonRight).combined(p.secondary),
		jump: p.jumpPressed || rl.IsKeyPressed(rl.KeySpace) || rl.IsKeyPressed(rl.KeyJ),
		roll: p.roll(s.level) || rl.IsKeyPressed(rl.KeyB),
		grip: rl.IsKeyPressed(rl.KeyX), guard: p.guardHeld || s.guardHeld(),
		swap: s.hostPress(rl.KeyQ, rl.GamepadButtonRightFaceLeft), sprint: s.padSprinting || s.controls != classic && rl.IsKeyDown(rl.KeyLeftShift),
	}
}

func (input practiceInput) event() bool {
	return input.jump || input.roll || input.grip || input.swap || input.left.pressed || input.right.pressed || input.right.released
}

type recordedMotion struct {
	pose                rkassets.RecordedPose
	time                float64
	state               movementState
	poseYaw, bowTension float32
	hasPoseYaw, aiming  bool
	stance              string
}

func (f *recordedMotion) save(m *actorMotion) {
	if m == nil {
		*f = recordedMotion{}
		return
	}
	f.pose.Capture(m.play)
	f.time, f.state, f.stance = m.time, m.state, m.stance
	f.poseYaw, f.hasPoseYaw = m.poseYaw, m.hasPoseYaw
	f.bowTension, f.aiming = m.bowTension, m.aiming
}

func (f *recordedMotion) apply(m *actorMotion, model rl.Model) {
	if m == nil || !f.pose.Restore(m.play) {
		return
	}
	m.time, m.state, m.stance = f.time, f.state, f.stance
	m.poseYaw, m.hasPoseYaw = f.poseYaw, f.hasPoseYaw
	m.bowTension, m.aiming = f.bowTension, f.aiming
	m.uploadPose(model)
}

type modelFrame struct {
	rig     *geometry
	body    recordedMotion
	weapons [2]recordedMotion
	slot    int
}

func (f *modelFrame) save(g *geometry) {
	if g == nil {
		*f = modelFrame{}
		return
	}
	f.rig, f.slot = g, g.weaponSlot
	f.body.save(g.motion)
	for j, m := range g.weaponMotions {
		f.weapons[j].save(m)
	}
}

func (f *modelFrame) apply() {
	g := f.rig
	if g == nil {
		return
	}
	g.weaponSlot = f.slot
	f.body.apply(g.motion, g.model)
	for j, m := range g.weaponMotions {
		f.weapons[j].apply(m, g.weapons[j])
	}
}

// Effects reuse their slices on the next combat step. Keep a private copy
// in each ring slot, reusing the backing arrays on subsequent laps.
func (dst *combatEffects) snapshot(src *combatEffects) {
	old := *dst
	*dst = *src
	dst.heals = append(old.heals[:0], src.heals...)
	dst.damage.marks = append(old.damage.marks[:0], src.damage.marks...)
	dst.confirmed = append(old.confirmed[:0], src.confirmed...)
	dst.debugTraces = append(old.debugTraces[:0], src.debugTraces...)
	dst.contactSample.boxes = append(old.contactSample.boxes[:0], src.contactSample.boxes...)
	dst.ballistics = append(old.ballistics[:0], src.ballistics...)
	dst.shots = append(old.shots[:0], src.shots...)
	dst.fadingTrails = append(old.fadingTrails[:0], src.fadingTrails...)
	dst.spent = append(old.spent[:0], src.spent...)
	dst.chaosTraces = append(old.chaosTraces[:0], src.chaosTraces...)
	dst.contacts = append(old.contacts[:0], src.contacts...)
}

type practiceVictim struct {
	pos        rl.Vector3
	facing     float32
	clip       string
	time       float64
	hp, damage int
	effect     string
}

func (v *practiceVictim) save(d *encounter, clip string, at float64) {
	*v = practiceVictim{pos: d.pos, facing: d.facing, clip: clip, time: at, hp: d.enemyHP}
	switch {
	case d.knockedDown:
		v.effect = "Derribo"
	case d.gripped:
		v.effect = "Agarre"
	case d.heldLeft > 0:
		v.effect = "Retenido"
	case d.stunLeft > 0:
		v.effect = "Aturdido"
	default:
		v.effect = "En pie"
	}
	if hit := d.practiceHit; hit.left == 1 && hit.damage > 0 {
		v.damage = hit.damage
	}
}

type reviewFrame struct {
	time                             float64
	camera                           rl.Camera3D
	keys                             practiceInput
	pos                              rl.Vector3
	facing, stepOffset, speed, chaos float32
	yaw, pitch                       float64
	jumping, guarding                bool
	rig                              modelFrame
	rival                            recordedMotion
	targets                          [6]practiceVictim
	count, hits, damage              int
	duel                             encounter
	effects                          combatEffects
	cast                             mageCast
	measures                         practiceMeasures
	elapsed                          float32
	prayers                          []prayerArea
}

func (f *reviewFrame) save(s *scene, input practiceInput, cam rl.Camera3D) {
	g := s.level
	f.camera, f.keys = cam, input
	f.pos, f.facing, f.stepOffset = s.pos, s.facing, s.stepOffset
	f.jumping, f.guarding, f.yaw, f.pitch = s.jumping, s.guarding, s.yaw, s.pitch
	f.rig.save(s.activeActor())
	f.chaos = g.chaosTime()
	f.duel = g.duel
	f.duel.body = bodyPose{}
	f.effects.snapshot(&g.combatFX)
	bombs := append(f.cast.bombs[:0], g.cast.bombs...)
	f.cast = g.cast
	f.cast.bombs = bombs
	f.measures = g.measures
	f.hits, f.damage, f.count = 0, 0, 0
	if m := g.waves; m != nil {
		f.elapsed = m.elapsed
		f.prayers = append(f.prayers[:0], m.prayers...)
		f.count = min(len(f.targets), len(m.enemies))
		for i := range f.count {
			c := &m.enemies[i]
			f.targets[i].save(&c.encounter, c.clip, c.time)
		}
	} else if g.duel.active && g.duel.motion != nil {
		f.rival.save(g.duel.motion)
		f.count = 1
		f.targets[0].save(&g.duel, g.duel.motion.play.Name(), g.duel.motion.time)
	}
	for i := range f.count {
		if n := f.targets[i].damage; n > 0 {
			f.hits++
			f.damage += n
		}
	}
}

type practiceReplay struct {
	level, hero                                    *geometry
	waves                                          *waveRun
	rival                                          *actorMotion
	active                                         bool
	frames                                         []*reviewFrame
	head, n                                        int
	open, playing, boxes, clean, original, details bool
	cursor, rate                                   int
	clock                                          float64
	orbit, tilt                                    float64
	zoom                                           float32
	live, chaos                                    modelFrame
	foe                                            recordedMotion
}

func (s *scene) canReview() bool {
	return s.level != nil && s.level.practiceFloor && s.onFloor && !s.lab && s.checkingPad() == nil && s.noclip == nil && s.actor != nil && s.actor.class != nil && s.actor.motion != nil && !s.showSector
}

func (r *practiceReplay) same(s *scene) bool {
	return r.level == s.level && r.hero == s.actor && r.waves == s.level.waves && r.rival == s.level.duel.motion && r.active == s.level.duel.active
}

func (r *practiceReplay) at(index int) *reviewFrame {
	return r.frames[(r.head+index)%len(r.frames)]
}

func (r *practiceReplay) capture(s *scene, dt float32, input practiceInput, cam rl.Camera3D) {
	if dt <= 0 || r.open || !s.canReview() {
		return
	}
	if r.n == 0 || !r.same(s) {
		*r = practiceReplay{level: s.level, hero: s.actor, waves: s.level.waves, rival: s.level.duel.motion, active: s.level.duel.active, frames: make([]*reviewFrame, reviewFrames)}
	}
	var t float64
	var speed float32
	if r.n > 0 {
		last := r.at(r.n - 1)
		t = last.time + float64(min(dt, .2))
		step := dt
		if input.demo {
			step *= .5
		}
		speed = floorDistance(s.pos, last.pos) / min(step, .05)
	}
	i := (r.head + r.n) % len(r.frames)
	for r.n > 0 && (r.n == len(r.frames) || t-r.at(0).time > practiceSeconds) {
		// A 30 Hz session should not allocate 120 frames per second. The
		// next slot can immediately reuse a frame that just expired.
		if r.frames[i] == nil {
			r.frames[i], r.frames[r.head] = r.frames[r.head], nil
		}
		r.head = (r.head + 1) % len(r.frames)
		r.n--
	}
	if r.frames[i] == nil {
		r.frames[i] = new(reviewFrame)
	}
	f := r.frames[i]
	f.time, f.speed = t, speed
	f.save(s, input, cam)
	r.n++
}

func (r *practiceReplay) ready(s *scene) bool { return r.n > 1 && s.canReview() && r.same(s) }

func (r *practiceReplay) start(s *scene) {
	if r.open || !r.ready(s) {
		return
	}
	r.live.save(s.actor)
	r.chaos.save(s.actor.chaosForm)
	r.foe.save(s.level.duel.motion)
	r.open, r.playing, r.original, r.boxes, r.clean = true, false, true, s.showHitboxes, false
	r.orbit, r.tilt, r.zoom = 0, 0, 1
	r.rate = 2
	// Open on the most recent contact or the latest frame in free movement.
	r.goTo(r.n - 1)
	for i := r.n - 1; i >= 0; i-- {
		if r.at(i).hits != 0 {
			r.goTo(i)
			break
		}
	}
}

func (r *practiceReplay) close() {
	if !r.open {
		return
	}
	r.live.apply()
	r.chaos.apply()
	r.foe.apply(r.level.duel.motion, r.level.duel.model)
	r.open = false
}

func (r *practiceReplay) goTo(i int) {
	r.cursor = max(0, min(i, r.n-1))
	r.clock, r.playing = r.at(r.cursor).time, false
}

var reviewRates = [...]float64{.1, .25, .5, 1, 2}

func (r *practiceReplay) tick(dt float32) {
	if !r.playing || dt <= 0 {
		return
	}
	r.clock += float64(min(dt, .2)) * reviewRates[r.rate]
	end := r.at(r.n - 1).time
	if r.clock >= end {
		r.goTo(r.n - 1)
		return
	}
	r.cursor = max(0, sort.Search(r.n, func(i int) bool { return r.at(i).time > r.clock })-1)
}

func (r *practiceReplay) toggle() {
	if r.cursor == r.n-1 {
		r.goTo(0)
	}
	r.playing = !r.playing
}

func (r *practiceReplay) nextContact(step int) {
	for n := 1; n <= r.n; n++ {
		i := (r.cursor + r.n + n*step) % r.n
		if r.at(i).hits > 0 {
			r.goTo(i)
			return
		}
	}
}

// Borrow the loaded meshes. Only their joint buffers are shared with the
// active player. Never call stepPlayer, deal damage, or play a sound here.
func (r *practiceReplay) place(src *scene, view *scene, level *geometry, group *waveRun, foes *[6]stageCreature) {
	f := r.at(r.cursor)
	*view, *level = *src, *src.level
	view.level, view.effects, view.heroBoxes = level, nil, nil
	view.showHitboxes = r.boxes
	view.pos, view.facing, view.stepOffset = f.pos, f.facing, f.stepOffset
	view.yaw, view.pitch = f.yaw, f.pitch
	view.jumping, view.guarding = f.jumping, f.guarding
	level.combatFX, level.cast, level.duel, level.measures = f.effects, f.cast, f.duel, f.measures
	level.arenaChaosLeft = f.chaos
	f.rig.apply()
	if m := src.level.waves; m != nil {
		*group = *m
		group.enemies = foes[:f.count]
		copy(group.enemies, m.enemies)
		for i := range f.count {
			c, v := &group.enemies[i], &f.targets[i]
			c.pos, c.facing, c.enemyHP = v.pos, v.facing, v.hp
			c.clip, c.time, c.bodyClip, c.bodyTime = v.clip, v.time, v.clip, v.time
			c.body = bodyPose{}
		}
		group.prayers = f.prayers
		group.elapsed = f.elapsed
		group.chaosUntil = f.elapsed + f.chaos
		level.waves = group
	} else if level.duel.active {
		f.rival.apply(level.duel.motion, level.duel.model)
	}
}

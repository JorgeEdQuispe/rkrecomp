package main

import (
	"fmt"
	"log"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The viewer owns a separate level, actor and camera. Changing a class,
// watching the other side or leaving mid-swing never replaces the hero in
// the lobby. Only renderer resources and the audio bank are shared.
type battleExhibition struct {
	world                                       *scene
	toModes                                     bool
	eye                                         scene
	automatic, paused, scores, tactical, hidden bool
	orbit, step, holdResults                    bool
	manualSeat                                  int // the spectator's choice, even during a respawn
	rate                                        int
	debt                                        float64
	zoom, nextCut, intermission, centered       float32
	notice                                      string
	book                                        cpuBook
	roundCSV                                    strings.Builder
	recorded                                    bool
}

const exhibitionHz = 60

var exhibitionRates = [...]float64{.25, .5, 1, 2, 4}

func (o *modeOptions) startExhibition(src *scene) (*battleExhibition, error) {
	e := o.editor
	if e == nil || !e.cpu || e.mode < 0 || e.mode >= len(battleChoices) || src.actor == nil || src.level == nil {
		return nil, fmt.Errorf("elige una alineación de CPU")
	}
	hero := e.draft.exhibitionHero(src.classIndex())
	if hero < 0 || hero >= len(classes) {
		return nil, fmt.Errorf("elige una clase para el primer puesto")
	}
	s := &scene{shader: src.shader, lights: src.lights, smc: classes[hero].body(), hudArt: src.hudArt,
		controls: modern, mouseLook: true, filter: src.filter, fieldOfView: src.fieldOfView,
		smoothModels: src.smoothModels, classicLight: src.classicLight}
	if err := s.load(src.actor.actorPack, false); err != nil {
		return nil, err
	}
	s.level = &geometry{levelPack: src.level.levelPack}
	if src.loading != nil && src.loading.g != nil {
		s.loading = &matchLoad{g: src.loading.g, music: src.loading.music}
	}
	x := &battleExhibition{world: s, automatic: true, rate: 2, zoom: 6}
	series := battleSeries{total: e.rounds, cpu: true, reverse: e.reverse}
	if err := s.startBattleRound(o.arena, battleChoices[e.mode].key, o.seats, e.draft, series); err != nil {
		x.close()
		return nil, err
	}
	x.resetView()
	return x, nil
}

func (x *battleExhibition) close() {
	if x == nil || x.world == nil {
		return
	}
	s := x.world
	s.level.unload()
	s.actor.unload()
	s.surface.close()
	x.world = nil
}

func (x *battleExhibition) resetView() {
	x.paused, x.scores, x.tactical, x.hidden = false, false, false, false
	x.orbit, x.step, x.intermission = false, false, 6
	x.debt, x.nextCut, x.notice = 0, 0, ""
	x.centered = 0
	x.recorded = false
	if x.world.level.waves.battle.roundNumber() == 1 {
		x.roundCSV.Reset()
		x.book = cpuBook{}
	}
	x.eye = scene{level: x.world.level, onFloor: true, fieldOfView: x.world.fieldOfView}
	x.world.mouseLook = true
	x.world.lastCamera = x.camera(0)
}

// Keep finished rounds until the next series. Nothing leaves the viewer
// unless the spectator copies the table or exports a recording.
func (x *battleExhibition) recordRound(a *arenaBattle) {
	if x.recorded || !a.series.cpu || !a.field.finished {
		return
	}
	// A strings.Builder has no I/O failure mode.
	_ = a.writeCPUScore(&x.roundCSV, a.roundNumber())
	if a.trace != nil {
		if err := x.book.add(a, a.trace); err != nil {
			log.Printf("Error al registrar el recorrido: %v", err)
			x.book.failed = true
		}
		a.trace = nil
	}
	x.recorded = true
}

// Fixed combat steps keep charges, contacts and the order of the actors
// independent of the refresh rate and of the spectator's playback speed.
func (x *battleExhibition) simulate(elapsed float64, effects *effectBank) float32 {
	s := x.world
	m := s.level.waves
	if m.finished || x.paused && !x.step || elapsed <= 0 {
		return 0
	}
	rate := exhibitionRates[x.rate]
	ticks := 1
	if x.paused {
		x.step = false // do not consume the fractional tick saved at pause
	} else {
		x.debt += min(.2, elapsed) * rate * exhibitionHz
		ticks = int(x.debt + 1e-9)
		x.debt -= float64(ticks)
	}
	if rate > 1 || x.paused {
		effects = nil
	}
	s.effects = effects
	s.bindLocalAudio()
	const dt = float32(1. / exhibitionHz)
	// Hit detection reads joints, never the rendered mesh. Fit clothing
	// and upload the final vertices once, even when a round ends mid-batch.
	if ticks > 1 {
		m.battle.batchMeshes(true)
		defer m.battle.batchMeshes(false)
	}
	var advanced float32
	for i := 0; i < ticks && !m.finished; i++ {
		state := standing
		m.update(s, dt, &state, false, false, false)
		if m.battle.trace != nil {
			m.battle.trace.step(m.battle)
		}
		advanced += dt
	}
	return advanced
}

func (a *arenaBattle) batchMeshes(hold bool) {
	for i := range a.players {
		actor := a.players[i].body.actor
		for _, g := range [...]*geometry{actor, actor.chaosForm} {
			if g == nil || g.motion == nil || g.motion.play == nil {
				continue
			}
			if hold {
				g.motion.play.DeferMesh()
			} else if g.motion.play.FlushMesh() {
				g.motion.uploadPose(g.model)
			}
		}
	}
}

func (a *arenaBattle) liveSeat(start, step int) int {
	for i := 1; i <= len(a.players); i++ {
		seat := (start + len(a.players) + i*step) % len(a.players)
		if a.players[seat].body.level.duel.playerHP > 0 {
			return seat
		}
	}
	return start
}

// Prefer a contested objective or close fight. Never use an invisible
// opponent to frame a shot through a wall.
func (a *arenaBattle) actionScore(seat int) int {
	p := &a.players[seat]
	b := p.body
	if b.level.duel.playerHP <= 0 {
		return -1
	}
	score := 0
	if a.carrier == seat {
		score += 4
	} else if a.isLeader(seat) {
		score++
	}
	if b.level.duel.hurtLeft > 0 {
		score += 2
	}
	if b.level.duel.playerWait > 0 || b.level.cast.charging != noSpell || b.level.duel.bowDrawn {
		score += 2
	}
	if b.activeActor() != b.actor {
		score += 2
	}
	for j := range a.players {
		q := &a.players[j]
		if q.team != p.team && q.body.level.duel.playerHP > 0 && a.avatar(j).canSeeWithin(b.level, b.pos, 6) {
			score += 2
		}
	}
	return score
}

func (x *battleExhibition) selectSeat(seat int) {
	a := x.world.level.waves.battle
	if seat != a.watching && a.players[seat].body.level.duel.playerHP > 0 {
		a.watching = seat
		x.centered = 0
		x.eye.cameraFollowing = false
	}
}

func (x *battleExhibition) trackSeat(seat int) {
	x.automatic, x.manualSeat = false, seat
	x.selectSeat(seat)
}

func (x *battleExhibition) follow(seat int) {
	a := x.world.level.waves.battle
	if seat < 0 || seat >= len(a.players) || a.players[seat].body.level.duel.playerHP <= 0 {
		return
	}
	x.orbit, x.scores, x.tactical = false, false, false
	x.trackSeat(seat)
}

// Resolve the click against the posed fighters in this exact frame. A
// nearer body or a wall must win even when a farther seat is listed first.
func (a *arenaBattle) pickFighter(ray rl.Ray) int {
	g := a.players[0].body.level
	limit := float32(150)
	if hit := g.hitWithin(ray.Position, ray.Direction, limit); hit.Hit {
		limit = hit.Distance
	}
	seat := -1
	for i := range a.players {
		b := a.players[i].body
		if b.level.duel.playerHP <= 0 {
			continue
		}
		for _, part := range b.playerBoxes() {
			if d, hit := part.ray(ray.Position, ray.Direction, limit); hit && d < limit {
				seat, limit = i, d
			}
		}
	}
	return seat
}

func (x *battleExhibition) turn(yaw, pitch float64) {
	if yaw == 0 && pitch == 0 {
		return
	}
	if x.automatic {
		x.trackSeat(x.world.level.waves.battle.watching)
	}
	x.orbit = true
	x.eye.yaw = math.Remainder(x.eye.yaw-yaw, 2*math.Pi)
	x.eye.pitch = max(-.25, min(1.3, x.eye.pitch+pitch))
}

func (x *battleExhibition) direct() {
	a := x.world.level.waves.battle
	now := a.field.elapsed
	if !x.automatic {
		// While the selected fighter is out, stay with their team when
		// possible. Return on the first live frame, including a new round.
		x.selectSeat(x.manualSeat)
		if a.players[a.watching].body.level.duel.playerHP <= 0 {
			for i := range a.players {
				if a.players[i].team == a.players[x.manualSeat].team && a.players[i].body.level.duel.playerHP > 0 {
					x.selectSeat(i)
					break
				}
			}
		}
	}
	if a.players[a.watching].body.level.duel.playerHP <= 0 {
		x.selectSeat(a.liveSeat(a.watching, 1))
		x.nextCut = 0
	}
	if !x.automatic || now < x.nextCut || x.paused {
		return
	}
	seat, best := a.watching, a.actionScore(a.watching)
	for i := 1; i < len(a.players); i++ {
		j := (a.watching + i) % len(a.players)
		if score := a.actionScore(j); score > best {
			seat, best = j, score
		}
	}
	if seat != a.watching {
		x.selectSeat(seat)
		x.nextCut = now + 5*float32(math.Sqrt(max(1, exhibitionRates[x.rate])))
	} else {
		x.nextCut = now + .65
	}
}

// A centered chase view hides a melee opponent behind the fighter. Move
// the pivot partway between them and view short exchanges from the side.
// Keep the pivot on the actor's side of walls and across abrupt turns.
func (a *arenaBattle) frameFight() (rl.Vector3, float64) {
	p := &a.players[a.watching]
	b := p.body
	pivot := rl.Vector3Add(b.playerDrawPos(), rl.Vector3{Y: 1.1})
	yaw := b.yaw
	if p.brain.track.seen && p.brain.focus > 0 && p.brain.focus <= len(b.level.waves.enemies) {
		c := &b.level.waves.enemies[p.brain.focus-1]
		dist := floorDistance(b.pos, c.pos)
		if c.enemyHP > 0 && !c.friendly && dist > .01 {
			center := rl.Vector3Lerp(pivot, rl.Vector3Add(c.pos, up), min(.44, 1.3/dist))
			if !routeBlocked(b.level, pivot, center) {
				pivot = center
				// A dodge or retreat can turn the fighter away from the
				// opponent. Frame the line between them throughout the move.
				yaw = math.Atan2(float64(b.pos.X-c.pos.X), float64(b.pos.Z-c.pos.Z))
				yaw += float64(max(0, min(1, (6-dist)/4)))
			}
		}
	}
	return pivot, yaw
}

func fightOccluded(g *geometry, from, body rl.Vector3) bool {
	head := rl.Vector3Add(body, rl.Vector3{Y: .48})
	return routeBlocked(g, from, body) || routeBlocked(g, from, head)
}

func (x *battleExhibition) angleRoom(angle, elevation float64) float32 {
	eye := &x.eye
	axis := cameraDirection(angle, elevation)
	length := x.zoom
	if h := eye.level.hitWithin(eye.target, axis, x.zoom+.2); h.Hit {
		length = max(.15, h.Distance-.2)
	}
	if x.centered > 0 {
		// Under a balcony the arm can clear the lip while the
		// line from the eye to the fighter's head crosses it.
		from := rl.Vector3Add(eye.target, rl.Vector3Scale(axis, length))
		if fightOccluded(eye.level, from, eye.target) {
			return -2
		}
	}
	return length
}

// If a wall blocks a pan, keep the shot on the same side of the
// action whenever a small tilt or rotation recovers enough space.
func (x *battleExhibition) recoverAngle(yaw, pitch, desired float64, cut bool) (float64, float64) {
	if cut {
		return x.openAngle(desired)
	}
	if x.angleRoom(yaw, pitch) >= 2 {
		return yaw, pitch
	}
	for _, step := range [...]float64{.1, .2, .35, .5, .65, .77, .9} {
		diag := step * math.Sqrt2 / 2
		for _, delta := range [...][2]float64{{0, step}, {0, -step}, {step, 0}, {-step, 0},
			{diag, diag}, {-diag, diag}, {diag, -diag}, {-diag, -diag},
			{diag, -diag / 2}, {-diag, -diag / 2}} {
			angle, tilt := yaw+delta[0], pitch+delta[1]
			if tilt >= .05 && tilt <= 1.3 && x.angleRoom(angle, tilt) >= 2 {
				return angle, tilt
			}
		}
	}
	return x.openAngle(desired)
}

// When there is a wall behind the selected seat, prefer a nearby clear
// view. Measure the actual eye ray before accepting each alternative.
func (x *battleExhibition) openAngle(yaw float64) (float64, float64) {
	eye := &x.eye
	const pitch = .39
	best := x.angleRoom(yaw, pitch)
	if best >= min(x.zoom, 4) {
		return yaw, pitch
	}
	azimuth, tilt := yaw, float64(pitch)
	// Penalize a sudden reversal so the camera stays on one side of an
	// exchange when both views have enough room.
	for _, turn := range [...]float64{0, .71, -.71, 1.42, -1.42, 2.28, -2.28, math.Pi} {
		angle := yaw + turn
		elevation := .55
		if turn == 0 {
			elevation = .86
		}
		value := x.angleRoom(angle, elevation) - float32(.38*math.Abs(turn)+.2*math.Abs(math.Remainder(angle-eye.yaw, 2*math.Pi)))
		if value > best+.05 {
			best, azimuth, tilt = value, angle, elevation
		}
	}
	return azimuth, tilt
}

// Leave room above and below the fighter for the score and controls,
// including during falls when the smoothed pivot lags behind the body.
// Use the central square for horizontal framing. Near a wall a sideways
// step can cross the screen while the target is still at the correct height.
func inFightFrame(view rl.Camera3D, body rl.Vector3) bool {
	forward := rl.Vector3Normalize(rl.Vector3Subtract(view.Target, view.Position))
	side := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
	vertical := rl.Vector3CrossProduct(side, forward)
	delta := rl.Vector3Subtract(body, view.Position)
	depth := rl.Vector3DotProduct(forward, delta)
	halfHeight := depth * float32(math.Tan(float64(view.Fovy)*math.Pi/360))
	return abs32(rl.Vector3DotProduct(side, delta)) < halfHeight &&
		abs32(rl.Vector3DotProduct(vertical, delta)) < .54*halfHeight
}

func (x *battleExhibition) camera(dt float32) rl.Camera3D {
	x.direct()
	s, eye := x.world, &x.eye
	subject := s.cameraSubject()
	pivot, yaw := s.level.waves.battle.frameFight()
	body := rl.Vector3Add(subject.playerDrawPos(), up)
	previousYaw, previousPitch := eye.yaw, eye.pitch
	if x.centered > 0 {
		x.centered = max(0, x.centered-dt)
		pivot = body
	}
	if x.orbit {
		pivot, yaw = body, eye.yaw
	}
	cut := !eye.cameraFollowing || rl.Vector3DistanceSqr(eye.target, pivot) > 8*8
	dt *= float32(math.Sqrt(max(1, exhibitionRates[x.rate])))
	if cut {
		eye.target, eye.yaw = pivot, yaw
	} else {
		eye.target = rl.Vector3Lerp(eye.target, pivot, float32(-math.Expm1(-17*float64(dt))))
		if routeBlocked(s.level, pivot, eye.target) {
			eye.target = pivot
		}
	}
	pitch := eye.pitch
	if !x.orbit {
		yaw, pitch = x.openAngle(yaw)
		// As the fighter drops past a ledge, start turning along its edge
		// while the upper body is still clear. Choose the nearer of the two
		// tangents so the shot stays on the same side of the fight.
		if !cut && subject.verticalSpeed < 0 {
			foot := rl.Vector3Subtract(body, rl.Vector3{Y: .99})
			back := cameraDirection(eye.yaw, 0)
			if wall := s.level.hitWithin(foot, back, .08); wall.Hit && abs32(wall.Normal.Y) < .5 &&
				!s.level.hitWithin(body, back, .08).Hit {
				edge := math.Atan2(float64(-wall.Normal.Z), float64(wall.Normal.X))
				yaw = eye.yaw + math.Remainder(edge-eye.yaw, math.Pi)
				pitch = 1.2
			}
		}
	}
	if cut {
		eye.cameraFollowing = false
		eye.yaw, eye.pitch = yaw, pitch
	} else {
		turn := math.Remainder(yaw-eye.yaw, 2*math.Pi)
		limit := float64(dt) * 4.8
		blend := -math.Expm1(-7 * float64(dt))
		eye.yaw += max(-limit, min(limit, turn*blend))
		eye.pitch += (pitch - eye.pitch) * blend
	}
	eye.radius = x.zoom
	eye.placeCamera(subject, x.zoom, dt, false)
	// A clear ray to the midpoint of a fight can still leave the
	// selected actor behind a corner. Anchor the pivot on their torso
	// for a short time rather than oscillating against the obstruction.
	view := eye.viewCamera()
	occluded := !inFightFrame(view, body) || fightOccluded(s.level, view.Position, body)
	if occluded {
		x.centered, eye.target = .45, body
		eye.placeCamera(subject, x.zoom, 0, false)
		// Even the minimum camera distance can cross a thin wall.
		// Check both points again, including on the first frame of a cut.
		view = eye.viewCamera()
		occluded = fightOccluded(s.level, view.Position, body)
	}
	if !x.orbit && (occluded || rl.Vector3DistanceSqr(view.Position, body) < 1.75*1.75) {
		// Measure from the fighter even if the pivot is still above
		// a ledge. Recover to at least 2 m for a little clearance
		// before the next pan.
		x.centered, eye.target = .45, body
		eye.yaw, eye.pitch = x.recoverAngle(previousYaw, previousPitch, yaw, cut)
		eye.cameraFollowing = false
		eye.placeCamera(subject, x.zoom, dt, false)
		view = eye.viewCamera()
	}
	s.cameraActorFade = max(0, min(1, (1.55-eye.cameraDistance)/.95))
	return view
}

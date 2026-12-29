package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A lab owns a separate practice floor, so leaving a demonstration returns
// to the exact class, formation, camera and equipment the player was using.
type moveLab struct {
	world                 *scene
	framing               labFraming
	clean                 bool
	moves                 []moveSequence
	targets               []practiceTarget
	move, target, rate    int
	group, paused, manual bool
	run                   *moveRun
	debt                  float64
	settle                int
	returnTo              int
	listOpen              bool
	report                moveReport
	cursor                int
	jumpAt                int
	stickHeld             bool
	orbit, tilt           float64
	zoom                  float32
	marks                 []moveMark
	duration              int
	results               moveResults
	warning               string
}

type moveMark struct {
	frame       int
	button, hit bool
}

type moveResults struct {
	hits, damage, falls, targets, projectiles int
	hit, down                                 [6]bool
	reaction                                  string
}

func (v *moveResults) observe(victims []*encounter) bool {
	contact := false
	for i, e := range victims {
		if e.practiceHit.left == 1 && e.practiceHit.damage > 0 {
			v.hits++
			v.projectiles += int(e.practiceHit.projectiles)
			v.damage += e.practiceHit.damage
			if !v.hit[i] {
				v.targets++
				v.hit[i] = true
			}
			contact = true
			v.reaction = "Impacto"
			switch {
			case e.gripped:
				v.reaction = "Agarre"
			case e.heldLeft > 0:
				v.reaction = "Retención"
			case e.stunLeft > 0:
				v.reaction = "Aturdimiento"
			}
		}
		if !v.down[i] && e.knockedDown {
			v.falls++
			v.reaction = "Derribo"
			contact = true
		}
		v.down[i] = e.knockedDown
	}
	return contact
}

func newMoveLab(src *scene, target *practiceTarget, group bool) (*moveLab, error) {
	if src.actor == nil || src.actor.class == nil || src.level == nil || src.actor.actorPack == "" {
		return nil, fmt.Errorf("selecciona una clase para ver sus movimientos")
	}
	l := &moveLab{targets: practiceTargets(), group: group, rate: 1, zoom: 1, jumpAt: -1}
	if target != nil {
		for i, t := range l.targets {
			if t.id == target.id {
				l.target = i
				break
			}
		}
	}
	s := &scene{lab: true, smc: src.actor.class.body(), shader: src.shader, lights: src.lights, hudArt: src.hudArt, controls: src.controls, mouseLook: true, filter: src.filter, classicLight: src.classicLight, smoothModels: src.smoothModels, fieldOfView: src.fieldOfView, leftShoulder: src.leftShoulder}
	if err := s.load(src.actor.actorPack, false); err != nil {
		return nil, err
	}
	l.world = s
	if err := s.preparePractice(src.level.levelPack, func(*scene) error { return nil }); err != nil {
		l.close()
		return nil, err
	}
	l.moves = moveSequences(s.actor)
	s.level.measures.hidden = true
	if src.activeActor() != src.actor {
		l.selectForm("caos")
	} else if src.actor.weaponSlot == 1 {
		l.selectForm("secundaria")
	}
	if err := l.measure(); err != nil {
		l.close()
		return nil, err
	}
	return l, nil
}

func (l *moveLab) close() {
	if l != nil && l.world != nil {
		l.world.actor.unload()
		l.world.level.unload()
		l.world = nil
	}
}

func (l *moveLab) selectForm(form string) {
	for i, seq := range l.moves {
		if seq.form == form {
			l.move = i
			return
		}
	}
}

func (l *moveLab) nextClass() error {
	s := l.world
	hero := &classes[(s.classIndex()+1)%len(classes)]
	old := l.moves[l.move]
	prev := s.smc
	s.smc = hero.body()
	if err := s.load(s.actor.actorPack, false); err != nil {
		s.smc = prev
		return err
	}
	l.moves = moveSequences(s.actor)
	l.selectForm(old.form)
	for i, seq := range l.moves {
		if seq == old {
			l.move = i
			break
		}
	}
	return nil
}

func (l *moveLab) reset() error {
	s := l.world
	s.effects = nil
	s.spawn()
	s.framing = shoulderFraming{}
	s.padSprinting = false
	s.level.scenerySeconds = 0
	seq := l.moves[l.move]
	if seq.form == "caos" {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			return err
		}
	}
	run, err := seq.start(s, l.targets[l.target], l.group)
	if err != nil {
		return err
	}
	if seq.cmd == "salto+I" && l.jumpAt >= 0 {
		run.jumpAt = l.jumpAt
	}
	if p := s.level.duel.practice; p != nil {
		p.demo = false
	}
	l.results = moveResults{}
	l.run, l.debt, l.manual = run, 0, false
	return nil
}

// Measure each command once, including an empty swing, to place the input
// and contact marks on the seek bar. No pose or damage is read from a file.
func (l *moveLab) measure() error {
	if err := l.reset(); err != nil {
		return err
	}
	l.marks = l.marks[:0]
	l.framing.direction = rl.Vector3{}
	l.framing.poses = append(l.framing.poses[:0], l.poseBounds())
	r, s := l.run, l.world
	l.report = moveReport{origin: s.pos, records: make([]victimRecord, len(r.victims))}
	for i, e := range r.victims {
		l.report.records[i] = newVictimRecord(e)
	}
	for r.frame < maxDemoFrames && !r.complete(s) {
		pad := r.advance(s)
		l.framing.poses = append(l.framing.poses, l.poseBounds())
		button := pad.primary.pressed || pad.secondary.pressed || pad.primary.released || pad.secondary.released || pad.walk.Z != 0 || r.frame == 1
		hit := l.results.observe(r.victims)
		for i, e := range r.victims {
			l.report.records[i].observe(r.frame-1, e)
		}
		if button || hit {
			l.marks = append(l.marks, moveMark{r.frame, button, hit})
		}
	}
	if !r.complete(s) {
		return fmt.Errorf("el movimiento no terminó en 10 segundos")
	}
	for i, e := range r.victims {
		n := &l.report.records[i]
		n.distance = floorDistance(e.pos, n.start)
	}
	l.duration = r.frame
	l.paused = false
	return l.reset()
}

func (l *moveLab) advance(n int) {
	for range min(n, l.duration-l.run.frame) {
		l.run.advance(l.world)
		l.results.observe(l.run.victims)
	}
}

func (l *moveLab) seek(frame int) error {
	frame = max(0, min(frame, l.duration))
	l.world.effects = nil
	if l.manual || frame < l.run.frame {
		if err := l.reset(); err != nil {
			return err
		}
	}
	l.advance(frame - l.run.frame)
	l.paused, l.debt = true, 0
	return nil
}

func (l *moveLab) tick(dt float32) float32 {
	if l.paused || l.run.frame == l.duration {
		return 0
	}
	l.debt += min(.2, max(0, float64(dt))) * guideRates[l.rate] * 60
	n := min(int(l.debt), l.duration-l.run.frame)
	l.debt -= float64(n)
	l.advance(n)
	return float32(n) * demoStep
}

// Start at the demonstrated position with the selected weapon already
// equipped. The user can repeat a fall, grip or charged shot immediately.
func (l *moveLab) practice(src *scene) error {
	if !l.manual {
		l.returnTo = l.run.frame
	}
	if err := l.reset(); err != nil {
		return err
	}
	s := l.world
	l.manual, l.settle = true, 2
	s.effects = src.effects
	s.jumpTaps = 0
	if l.group && !l.run.ranged {
		s.pitch = .72
	}
	if l.run.form == "caos" {
		s.level.setChaosTime(chaosDuration)
	}
	s.followCamera(0)
	s.lastCamera = s.viewCamera()
	return nil
}

func (v moveResults) score() string {
	if v.projectiles > 0 {
		return fmt.Sprintf("Aciertos %d   ·   Combo %d   ·   Daño %d", v.projectiles, v.hits, v.damage)
	}
	return fmt.Sprintf("Golpes %d   ·   Daño %d   ·   Caídas %d", v.hits, v.damage, v.falls)
}

package main

import (
	"fmt"
	"path/filepath"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var guideRates = [...]float64{.25, .5, 1, 2, 4, 8}

// Each guide has its own scene, including the character, level, companions,
// camera and encounter. Only rendering and audio resources are borrowed.
// The host may already have a mission in progress when F10 is opened.
type stageGuide struct {
	id, hero       int
	lesson         *lessonGuide
	world          *scene
	tracks         [][]routeFrame
	next, rate     int
	debt           float64
	seek           int
	pendingDraw    float32
	waveMarks      []int
	findWave       bool
	look           guideLook
	paused, manual bool
	fail           string
	settle         int
	hint           string
	mapView        mapMode
	allyOpen       bool
	allySlot       int
	hintUntil      float64
}

// Team recordings use the same archer formation for every seat. A single
// player starts with the class they brought to the stage selector.
func (s *scene) guideHero(players int) int {
	if players == 1 && s.actor != nil {
		if hero := s.classIndex(); hero >= 0 {
			return hero
		}
	}
	return guideArcher
}

func newStageGuide(src *scene, id, players, hero int) (*stageGuide, error) {
	if id < 1 || id > len(campaignNames) || src.level == nil || src.level.levelPack == "" {
		return nil, fmt.Errorf("etapa %d no disponible", id)
	}
	tracks, err := readGuideTracks(id, players, hero)
	if err != nil {
		return nil, err
	}
	r := &stageGuide{id: id, hero: hero, tracks: tracks, rate: 2}
	if err := r.reset(src); err != nil {
		return nil, err
	}
	return r, nil
}

// Class routes have different timings and objectives in flight. Start at
// frame zero and keep the previous scene alive until the new one is ready.
func (r *stageGuide) changeHero(src *scene, hero int) error {
	if r.manual || r.lesson != nil || len(r.tracks) != 1 {
		return fmt.Errorf("solo se puede cambiar de clase en una guía individual")
	}
	tracks, err := readGuideTracks(r.id, 1, hero)
	if err != nil {
		return err
	}
	oldHero, oldTracks := r.hero, r.tracks
	r.hero, r.tracks = hero, tracks
	if err := r.reset(src); err != nil {
		r.hero, r.tracks = oldHero, oldTracks
		return err
	}
	r.waveMarks = nil
	return nil
}

func (r *stageGuide) close() {
	if r == nil || r.world == nil {
		return
	}
	r.world.actor.unload()
	r.world.level.unload()
	r.world = nil
}

// Only the loading artwork and music are shared. The host may already have
// a level and a progress display of its own.
func (r *stageGuide) loadView(host *matchLoad, hero int) *matchLoad {
	if host == nil || host.g == nil {
		return nil
	}
	label := classes[hero].label
	if n := len(r.tracks); n > 1 {
		label = fmt.Sprintf("%d arqueras", n)
	}
	return &matchLoad{g: host.g, music: host.music, guide: label}
}

// A seek starts from the original spawn, never a fabricated pose or a
// partially restored encounter. The simulation advances in 50 ms ticks.
func (r *stageGuide) reset(src *scene) error {
	pack := src.level.levelPack
	hero := r.hero
	if r.lesson != nil {
		hero = r.lesson.hero
		r.lesson.findNext = false
	}
	fresh := &scene{guide: r, smc: classes[hero].body(), shader: src.shader, lights: src.lights,
		hudArt: src.hudArt, controls: classic, mouseLook: true, filter: src.filter,
		classicLight: src.classicLight, smoothModels: src.smoothModels, fieldOfView: src.fieldOfView,
		leftShoulder: src.leftShoulder}
	if err := fresh.load(filepath.Join(filepath.Dir(pack), "ModelsSV.xfs"), false); err != nil {
		return err
	}
	fresh.level = &geometry{levelPack: pack}
	fresh.loading = r.loadView(src.loading, hero)
	var err error
	if r.lesson != nil {
		err = fresh.enterTutorial(r.lesson.temple)
	} else {
		slots := partyLineup{count: len(r.tracks), classes: [4]int{hero, hero, hero, hero}, cells: [4]int{0, 0, 1, 2}}
		err = fresh.enterParty(r.id, slots)
	}
	if err != nil {
		fresh.actor.unload()
		fresh.level.unload()
		return err
	}
	if r.lesson == nil && fresh.actor.weaponSlot != 1 {
		fresh.switchWeapon()
	}
	// A paused class change or rewind can display frame zero indefinitely.
	// Establish the spawn view without simulating a single input.
	for seat := range r.tracks {
		view := fresh.localView(seat)
		view.followCamera(0)
		view.lastCamera = view.viewCamera()
	}
	r.close()
	r.world = fresh
	r.look = guideLook{}
	r.pendingDraw = 0
	r.next, r.debt, r.manual, r.fail, r.seek = 0, 0, false, "", 0
	r.hint, r.hintUntil, r.findWave = "", 0, false
	r.mapView, r.allyOpen = radarMap, false
	return nil
}

func (r *stageGuide) length() int { return len(r.tracks[0]) }

// Use the mission's own wave counter. The first tower counts rooms
// instead, and advances past the last room when it declares victory.
func (r *stageGuide) waveNumber() int {
	level := r.world.level
	if m := level.waves; m != nil {
		return m.wave
	}
	t := level.tower
	return min(t.room+1, len(t.data.Rooms))
}

// Keep only times reached by playing the recording. Restoring a mark
// still simulates every input, including all guests and summons.
func (r *stageGuide) seekWave(src *scene, dir int) {
	if r.manual || r.lesson != nil || r.fail != "" {
		return
	}
	r.paused = true
	if dir < 0 {
		at := 0
		for _, frame := range r.waveMarks {
			if frame >= r.next {
				break
			}
			at = frame
		}
		r.jumpTo(src, at)
		return
	}
	for _, frame := range r.waveMarks {
		if frame > r.next {
			r.jumpTo(src, frame)
			return
		}
	}
	r.jumpTo(src, r.length())
	r.findWave = r.next < r.length()
}

func (r *stageGuide) advance() error {
	s := r.world
	if r.next >= r.length() {
		return nil
	}
	if ended, _ := s.level.campaignResult(); ended {
		return fmt.Errorf("la guía terminó antes de tiempo en el cuadro %d", r.next)
	}
	if l := r.lesson; l != nil {
		if err := playLessonFrame(s, r.tracks[0], r.next); err != nil {
			return fmt.Errorf("cuadro %d del tutorial: %w", r.next, err)
		}
		r.next++
		m := s.level.waves
		if l.observe(m, r.next) && l.findNext {
			r.seek, l.findNext = r.next, false
		}
		if r.next == r.length() && (!m.finished || !m.tutorial.won || len(m.tutorial.completed) != m.tutorial.total) {
			return fmt.Errorf("no se completaron todos los objetivos del tutorial")
		}
		return nil
	}
	wave := r.waveNumber()
	// All guests must be ready before J1 advances the shared script once.
	for j := 1; j < len(r.tracks); j++ {
		r.tracks[j][r.next].setGuest(&s.level.waves.party.seats[j], r.next == 0)
	}
	if err := r.tracks[0][r.next].play(s); err != nil {
		return fmt.Errorf("cuadro %d de la guía: %w", r.next, err)
	}
	r.next++
	if r.waveNumber() > wave && r.next < r.length() {
		if n := len(r.waveMarks); n == 0 || r.next > r.waveMarks[n-1] {
			r.waveMarks = append(r.waveMarks, r.next)
		}
		if r.findWave {
			r.seek, r.findWave = r.next, false
		}
	}
	if r.next == r.length() {
		r.findWave = false
		alive := s.level.duel.playerHP > 0
		if len(r.tracks) > 1 {
			alive = s.level.waves.party.alive() > 0
		}
		if ended, won := s.level.campaignResult(); !ended || !won || !alive {
			return fmt.Errorf("el resultado de la etapa %d no coincide con el recorrido", r.id)
		}
	}
	return nil
}

func (r *stageGuide) jumpTo(src *scene, at int) {
	r.look = guideLook{}
	r.findWave = false
	if r.lesson != nil {
		r.lesson.findNext = false
	}
	at = max(0, min(r.length(), at))
	if r.manual || at < r.next || r.fail != "" {
		if err := r.reset(src); err != nil {
			r.fail, r.paused, r.manual, r.seek = err.Error(), true, false, 0
			return
		}
	}
	r.seek, r.debt = at, 0
}

// Don't draw and light up to four 3D worlds for discarded frames. Small
// jumps finish in one batch and go straight to the requested view.
func (r *stageGuide) seekMap() bool {
	// Avoid flashing a map on a ten-second skip. Once visible, retain it
	// until the destination is reached or the player cancels.
	return r.seek > r.next && (r.pendingDraw > 0 || r.seek-r.next > 10*routeHz) &&
		!r.manual && r.lesson == nil && r.mapView != tacticalMap && r.world.level.minimap.texture.ID != 0
}

// Accumulate scenery and pickup animation time while the map is shown.
// Sky, player and AI clocks are advanced separately by the simulation.
func (r *stageGuide) worldDelta(dt float32, preview bool) float32 {
	if preview {
		r.pendingDraw += dt
		return 0
	}
	dt += r.pendingDraw
	r.pendingDraw = 0
	return dt
}

func (r *stageGuide) finished() bool { return r.next >= r.length() || r.fail != "" }

func (r *stageGuide) tick(src *scene, dt float32) float32 {
	s := r.world
	fast := r.seek > r.next
	if !fast && (r.paused || r.finished()) {
		return 0
	}
	s.effects = nil
	count := r.seek - r.next
	if !fast {
		if guideRates[r.rate] <= 1 {
			s.effects = src.effects
		}
		r.debt += min(.2, max(0, float64(dt))) * guideRates[r.rate] * routeHz
		count = int(r.debt)
		r.debt -= float64(count)
	}
	start := r.next
	// Long jumps draw a map between batches. Reserve about 30 updates
	// per second for the search bar and its cancel controls.
	var deadline time.Time
	if fast {
		deadline = time.Now().Add(32 * time.Millisecond)
	}
	for count > 0 && !r.finished() {
		if err := r.advance(); err != nil {
			r.fail, r.paused, r.seek = err.Error(), true, 0
			break
		}
		count--
		// Long seeks stay responsive to cancellation on slower CPUs.
		if fast && (r.next >= r.seek || time.Now().After(deadline)) {
			break
		}
	}
	return float32(r.next-start) / routeHz
}

func (r *stageGuide) takeControl(src *scene) {
	if r.finished() || r.seek > r.next {
		return
	}
	s := r.world
	r.manual, r.paused, r.settle = true, false, 2
	r.look = guideLook{}
	s.effects = src.effects
	// Do not turn an ongoing recorded draw into an involuntary shot.
	for i := range r.tracks {
		b := s.localView(i)
		b.controls = src.controls
		b.level.duel.cancelDraw()
		if b.level.cast.charging != noSpell {
			b.level.cast.charging, b.level.cast.held = noSpell, 0
		}
		b.level.duel.chargeTime = 0
		b.level.duel.chaos.charge = 0
		b.level.duel.chord = chordTiming{}
		b.level.duel.discardPrimary, b.level.duel.discardSecondary = false, false
		b.level.duel.resetChain()
		b.padForwardHeld = false
	}
}

func (s *scene) watchingGuide() bool { return s.guide != nil && !s.guide.manual }

func (r *stageGuide) practiceInput() {
	s := r.world
	if s.hostPress(rl.KeyQ, rl.GamepadButtonRightFaceLeft) {
		s.switchWeapon()
	}
	if m := s.level.waves; m != nil {
		if r.lesson != nil {
			if s.hostPress(rl.KeyOne, rl.GamepadButtonMiddleLeft) || rl.IsKeyPressed(rl.KeyI) {
				r.callAlly(1)
			}
			return
		}
		for i, key := range []int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree} {
			if !(rl.IsKeyDown(rl.KeyLeftControl) && rl.IsKeyPressed(key)) {
				continue
			}
			r.callAlly(i + 1)
		}
	}
}

func (r *stageGuide) callAlly(slot int) {
	msg, err := r.world.level.waves.summon(r.world, slot)
	if err != nil {
		msg = err.Error()
	}
	r.hint, r.hintUntil = msg, rl.GetTime()+2.5
}

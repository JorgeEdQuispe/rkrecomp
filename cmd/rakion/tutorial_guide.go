package main

import (
	"fmt"
	"slices"
)

// In class and temple lessons the first two bits represent held mouse
// buttons. Presses and releases belong to the transition between samples.
// Camera zoom and the double tap for a rush are also part of the lesson.
const (
	lessonPrimary uint16 = 1 << iota
	lessonSecondary
	lessonGuard
	lessonJump
	lessonSwap
	lessonSummon
	lessonForward
	lessonZoomIn
	lessonZoomOut
)

type lessonGuide struct {
	hero     int
	temple   bool
	marks    []int
	findNext bool
}

func newLessonGuide(src *scene, temple bool) (*stageGuide, error) {
	if src.level == nil || src.level.levelPack == "" || src.actor == nil || src.actor.class == nil {
		return nil, fmt.Errorf("selecciona un héroe para ver la guía")
	}
	hero := slices.IndexFunc(classes[:], func(c playerClass) bool { return c.id == src.actor.class.id })
	if hero < 0 {
		return nil, fmt.Errorf("clase sin tutorial")
	}
	name := classes[hero].id
	if temple {
		if name == "mage" {
			name = "stage"
		} else {
			name = "stage-" + name
		}
	} else if name == "battlebow" {
		name = "archer"
	}
	tracks, err := loadTracks("lesson-"+name, 1, true)
	if err != nil {
		return nil, err
	}
	r := &stageGuide{tracks: tracks, rate: 2, lesson: &lessonGuide{hero: hero, temple: temple}}
	if err := r.reset(src); err != nil {
		return nil, err
	}
	return r, nil
}

func playLessonFrame(s *scene, track []routeFrame, i int) error {
	m := s.level.waves
	if m == nil || m.tutorial == nil || m.finished {
		return fmt.Errorf("el ejercicio no está activo")
	}
	f := track[i]
	var last uint16
	if i > 0 {
		last = track[i-1].buttons
	}
	button := func(mask uint16) attackButton {
		now, old := f.buttons&mask != 0, last&mask != 0
		return attackButton{pressed: now && !old, held: now, released: !now && old}
	}
	pad := padMotion{primary: button(lessonPrimary), secondary: button(lessonSecondary), guardHeld: f.buttons&lessonGuard != 0}
	if f.buttons&lessonForward != 0 {
		pad.walk.Z = -1
	}
	if f.buttons&lessonSwap != 0 {
		s.switchWeapon()
	}
	if f.buttons&lessonSummon != 0 {
		msg, err := m.summon(s, 1)
		if err != nil {
			return err
		}
		if m.activeCell(1) == nil {
			return fmt.Errorf("invocación de Taurus: %s", msg)
		}
	}
	if f.buttons&lessonZoomIn != 0 {
		s.scrollCamera(1)
	}
	if f.buttons&lessonZoomOut != 0 {
		s.scrollCamera(-1)
	}
	s.yaw, s.pitch = f.yaw, f.pitch
	const dt = float32(1.0 / routeHz)
	s.stepPlayer(dt, f.walk, pad, nil, button(lessonJump).pressed, false)
	s.followCamera(dt)
	return nil
}

// Marks are discovered from the running script. Going back replays the
// inputs up to the same switch, including any prior actions in progress.
func (l *lessonGuide) observe(m *waveRun, at int) bool {
	n := len(m.tutorial.completed)
	key, _ := m.currentExercise()
	if key == "" {
		return false
	}
	if n >= len(l.marks) {
		l.marks = append(l.marks, make([]int, n+1-len(l.marks))...)
	}
	if l.marks[n] == 0 {
		l.marks[n] = at
	}
	return l.marks[n] == at
}

func (r *stageGuide) seekExercise(src *scene, dir int) {
	l := r.lesson
	if l == nil || r.manual {
		return
	}
	r.paused = true
	n := len(r.world.level.waves.tutorial.completed)
	if dir < 0 {
		// At the start of a step the previous command selects the prior task.
		// Inside a step it first returns to the beginning of the current task.
		for i := min(n, len(l.marks)-1); i >= 0; i-- {
			if at := l.marks[i]; at > 0 && at < r.next {
				r.jumpTo(src, at)
				return
			}
		}
		r.jumpTo(src, 0)
		return
	}
	for _, at := range l.marks {
		if at > r.next {
			r.jumpTo(src, at)
			return
		}
	}
	r.jumpTo(src, r.length())
	l.findNext = true
}

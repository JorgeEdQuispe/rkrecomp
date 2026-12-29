package main

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Every objective is an armed switch from the selected v292 script.
// Accumulation starts when the switch opens. Walking into a wall or
// holding a direction while stunned must not earn distance.
type tutorialRun struct {
	controls             map[string]float32
	progress             map[string]float32
	completed            map[string]bool
	cameraReady          bool
	yaw, pitch           float64
	zoom                 float32
	blocked, guardStep   bool
	loan, summoned, won  bool
	total                int
	lastPass, resetUntil float32
	safe                 rl.Vector3
	heading              float32
}

func (s *scene) enterTutorial(temple bool) error {
	if s.level == nil || s.level.levelPack == "" || s.actor == nil || s.actor.class == nil || s.actor.motion == nil {
		return errors.New("elige un héroe de la v292 para el tutorial")
	}
	f, p, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return err
	}
	defer f.Close()
	name := s.actor.class.id
	if temple {
		name = "stage"
	}
	stage, err := p.ReadTutorial(name)
	if err != nil {
		return err
	}
	if err = s.loadWaveStage(stage, s.actor.class, gearEffects{}); err != nil {
		return err
	}
	s.showHitboxes, s.guarding = false, false
	s.actor.equip(0)
	return nil
}

func (m *waveRun) beginTutorial(g *geometry) error {
	stage := m.data
	if stage.Tutorial != "stage" {
		if len(g.starts) != 1 {
			return fmt.Errorf("inicio de tutorial ambiguo en %s", stage.Map)
		}
		h := g.hit(rl.Vector3Add(worldPoint(g.starts[0]), up), down)
		if !h.Hit || h.Distance > 2.5 {
			return fmt.Errorf("punto de tutorial sin suelo en %s", stage.Map)
		}
		stage.Start = [3]float32{h.Point.X, h.Point.Y, h.Point.Z}
	}
	m.tutorial = &tutorialRun{progress: make(map[string]float32), completed: make(map[string]bool),
		safe: worldPoint(stage.Start), heading: stage.Heading}
	for key, e := range stage.Events {
		if strings.HasPrefix(key, "switch:") && e.Action != "start" {
			m.tutorial.total++
		}
		// Show contextual Spanish instructions while the corresponding
		// switch is armed. The original scrolling popups need no waiting
		// time in this interface. Reinforcement timing is still scripted.
		switch e.Action {
		case "start", "show popupmsg", "show indicator", "hide indicator", "pass":
			e.Delay = 0
		case "spawn npc":
			e.Delay = min(e.Delay, 2)
		default:
			e.Delay = min(e.Delay, .23)
		}
		stage.Events[key] = e
	}
	return nil
}

func (l *tutorialRun) arm(key string, e rkassets.StageEvent) {
	if !strings.HasPrefix(key, "switch:") {
		return
	}
	switch e.Action {
	case "control check":
		l.controls = e.Controls
		clear(l.progress)
	case "player check":
		l.blocked, l.guardStep = false, false
	}
}

func (l *tutorialRun) execute(m *waveRun, key string, e rkassets.StageEvent) {
	if strings.HasPrefix(key, "switch:") && e.Action != "start" && !l.completed[key] {
		l.completed[key] = true
		l.lastPass = m.elapsed
	}
	switch e.Action {
	case "control check":
		l.controls = nil
	case "set cell":
		if e.Required == 1 {
			l.loan = e.Value == "taurus"
		}
	case "entered":
		// The bridge marker is a hint on the way to the warp. Crossing
		// the warp itself proves arrival even if the player skirted it.
		if e.Target == "room4" && m.data.Tutorial != "stage" {
			l.completed["switch:tut_s560"] = true
		}
	}
}

func (l *tutorialRun) zooming() bool { return l.controls["zoom in"] > 0 }

func (l *tutorialRun) count(key string, v float32) {
	if want := l.controls[key]; v > 0 && want > 0 {
		l.progress[key] = min(want, l.progress[key]+v)
	}
}

func (l *tutorialRun) observe(s *scene, before rl.Vector3, jump bool) {
	if l.cameraReady {
		dx := float32(math.Remainder(s.yaw-l.yaw, 2*math.Pi) * 180 / math.Pi)
		dy := float32((s.pitch - l.pitch) * 180 / math.Pi)
		l.count("turn left", dx)
		l.count("turn right", -dx)
		l.count("turn up", -dy)
		l.count("turn down", dy)
		l.count("zoom in", s.shoulderZoomSteps-l.zoom)
		l.count("zoom out", l.zoom-s.shoulderZoomSteps)
	}
	l.yaw, l.pitch, l.zoom, l.cameraReady = s.yaw, s.pitch, s.shoulderZoomSteps, true
	delta := rl.Vector3Subtract(s.pos, before)
	local := rl.Vector3RotateByAxisAngle(delta, up, -float32(s.yaw))
	l.count("move forward", -local.Z)
	l.count("move backward", local.Z)
	l.count("move left", -local.X)
	l.count("move right", local.X)
	if jump {
		l.count("jump", 1)
	}
	if s.guarding && local.Z < -.001 {
		l.guardStep = true
	}
}

func (l *tutorialRun) ready(s *scene, e rkassets.StageEvent) bool {
	switch e.Action {
	case "control check":
		for k, v := range e.Controls {
			if l.progress[k]+.0001 < v {
				return false
			}
		}
		return len(e.Controls) > 0
	case "player check":
		switch e.Target {
		case "struck_guard":
			return l.blocked
		case "guard_moveforward":
			return l.guardStep
		case "changeto_weapon02":
			return s.actor.weaponSlot == 1 && !s.actor.changingWeapon()
		}
	case "player npccheck":
		return l.summoned
	}
	return false
}

func (m *waveRun) currentExercise() (string, rkassets.StageEvent) {
	if m.tutorial != nil {
		for _, active := range m.pending {
			key := active.key
			if !strings.HasPrefix(key, "switch:") || m.tutorial.completed[key] {
				continue
			}
			if e := m.data.Events[key]; e.Action != "start" {
				return key, e
			}
		}
	}
	return "", rkassets.StageEvent{}
}

// The bridge to the first portal in StageE has no return gate below it.
// The later training pit does have one and must remain playable as built.
func (m *waveRun) recoverTutorial(s *scene) {
	checkpoint := worldPoint(m.data.Start)
	facing := float32(-90)
	if m.data.Tutorial == "stage" {
		// The Nak and the portal below the bridge are on the -26 m
		// floor. Only recover a fall *below* that playable area.
		l := m.tutorial
		if !s.jumping && s.pos.Y > -8 {
			l.safe, l.heading = s.pos, s.facing
		}
		if s.pos.Y > -29 {
			return
		}
		checkpoint, facing = l.safe, l.heading
	} else if s.pos.Z > 35 || s.pos.Y >= 12.5 {
		return
	} else if m.tutorial.completed["switch:tut_s530"] {
		checkpoint = rl.NewVector3(17, 14.5, 0)
	}
	s.pos, s.yaw, s.pitch = checkpoint, float64(facing)*math.Pi/180, restingPitch
	s.facing = facing
	s.stepOffset, s.verticalSpeed, s.ledgeGrace, s.jumpBuffer = 0, 0, 0, 0
	s.jumping, s.guarding, s.cameraFollowing = false, false, false
	s.level.duel.cancelDraw()
	s.level.cast.charging = noSpell
	m.tutorial.resetUntil = m.elapsed + 2.5
}

func (m *waveRun) belowTrainingBridge(s *scene) bool {
	return m.data.Tutorial != "stage" && s.pos.Z > 50 && s.pos.Y < 5
}

// Approach and crossing points in StageE. Both beams have a narrow safe
// centre; the final bridge has a raised stepping stone with a gap on each
// side. Reaching the room and dealing damage remain script conditions.
func (m *waveRun) trainingWaypoint(s *scene, key string) (rl.Vector3, string) {
	if m.data.Tutorial == "stage" {
		return m.templeWaypoint(s, key)
	}
	if m.belowTrainingBridge(s) {
		if warp, ok := s.level.recoveryPortal(s.pos); ok {
			return worldPoint(warp.Origin), "El portal verde te devuelve a la pasarela."
		}
	}
	switch key {
	case "switch:tut_s560":
		if s.pos.X < 17.4 && abs32(s.pos.Z) > .7 {
			return rl.NewVector3(18, 14.5, 0), "Entra al puente por el centro de la puerta."
		}
	case "switch:tut_s620":
		pos := rl.NewVector3(-10.8, 8, 68)
		if floorDistance(s.pos, pos) > 2 {
			return pos, "Dispara desde la marca dorada, en el centro de la pasarela."
		}
	case "switch:room5-enter":
		if s.pos.X < -2 {
			for _, door := range s.level.doors {
				if door.id == "door4" && door.fraction < .96 {
					return rl.NewVector3(-7.7, 8, 68), "Espera a que suba la plataforma central."
				}
			}
			return rl.NewVector3(0, 8, 68), "Corre y salta al centro desde el borde de la pasarela."
		}
		if s.pos.X < 6 {
			return rl.NewVector3(8, 8, 68), "Toma impulso y salta otra vez hacia la puerta."
		}
		return rl.NewVector3(34, 8, 68), "Entra por la puerta del fondo."
	}
	return rl.Vector3{}, ""
}

// The Temple uses two floors with overlapping X/Z coordinates. Show the
// descent and the way back up, then point along the bends in each corridor.
func (m *waveRun) templeWaypoint(s *scene, key string) (rl.Vector3, string) {
	if s.pos.Y < -8 {
		for i := range m.enemies {
			e := &m.enemies[i]
			if !e.friendly && e.enemyHP > 0 && e.pos.Y < -8 {
				return e.pos, "Vence al Nak del piso inferior."
			}
		}
		if len(s.level.teleports) > 0 {
			for _, w := range s.level.teleports {
				if w.Origin[1] < -8 {
					return worldPoint(w.Origin), "Entra en el portal verde para regresar al puente."
				}
			}
		}
	}
	switch key {
	case "switch:room2_s1":
		above := false
		var lower bool
		for i := range m.enemies {
			c := &m.enemies[i]
			if c.enemyHP > 0 && !c.friendly {
				if c.pos.Y < -8 {
					lower = true
				} else {
					above = true
				}
			}
		}
		if !above && lower {
			if s.pos.X > 153 {
				return rl.NewVector3(145, 0, -4), "El último Nak está debajo del puente. Acércate al centro."
			}
			return rl.NewVector3(145, 0, 3), "Salta por el lateral hacia la plataforma inferior."
		}
	case "switch:way1-enter", "switch:way1-exit":
		if s.pos.Z < -9 {
			return rl.NewVector3(202, 0, -7), "Cruza la primera puerta y sigue el pasillo."
		}
		if s.pos.X > 185 {
			return rl.NewVector3(187, 0, -4), "Gira por el pasillo y sigue la señal dorada."
		}
		return rl.NewVector3(164, 0, -4), "Entra en la sala del puente."
	case "switch:way2-enter", "switch:way2-exit":
		if s.pos.X > 77 {
			return rl.NewVector3(75, 0, -4), "Sigue el pasillo hasta la curva."
		}
		if s.pos.X > 69 {
			return rl.NewVector3(68, 0, 3.8), "Rodea el pilar por el interior del pasillo."
		}
		return rl.NewVector3(68, 0, 31), "Cruza la puerta de la tercera sala."
	case "switch:way3-enter", "switch:way3-exit":
		if s.pos.Z < 126 {
			return rl.NewVector3(65, 0, 128), "Sal por la puerta del fondo."
		}
		return rl.NewVector3(24, 0, 128), "Entra al santuario para terminar la misión."
	}
	return rl.Vector3{}, ""
}

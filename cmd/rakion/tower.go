package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type towerPhase int
type levelDoor struct {
	floorMeshes []footMaterial
	id          string
	model       rl.Model
	open        bool
	path        rkassets.BrushMotion
	fraction    float32
	rise        float32 // signed vertical travel in this step, for translating floors
	casters     [][3]rl.Vector3
	shadowPose  rl.Matrix
}

func (d *levelDoor) advance(dt float32) {
	path := d.path
	d.rise = 0
	if strings.HasPrefix(d.id, "bridge:") {
		d.fraction += dt / path.Seconds
		angle := float32(math.Mod(float64(d.fraction*path.Degrees), 360) * math.Pi / 180)
		p := worldPoint(path.Pivot)
		rot := rl.MatrixRotate(worldPoint(path.Axis), angle)
		d.model.Transform = rl.MatrixMultiply(rl.MatrixMultiply(rl.MatrixTranslate(-p.X, -p.Y, -p.Z), rot), rl.MatrixTranslate(p.X, p.Y, p.Z))
	} else if d.open && d.fraction < 1 || !d.open && d.fraction > 0 {
		step := dt / path.Seconds
		if !d.open {
			step = -step
		}
		before := d.fraction
		d.fraction = max(0, min(1, d.fraction+step))
		offset := rl.Vector3Scale(worldPoint(path.Offset), d.fraction)
		if path.Degrees == 0 && path.Offset[0] == 0 && path.Offset[2] == 0 {
			d.rise = path.Offset[1] * (d.fraction - before)
		}
		d.model.Transform = rl.MatrixTranslate(offset.X, offset.Y, offset.Z)
		if path.Degrees != 0 {
			p := worldPoint(path.Pivot)
			rot := rl.MatrixRotate(worldPoint(path.Axis), d.fraction*path.Degrees*math.Pi/180)
			end := rl.Vector3Add(p, offset)
			d.model.Transform = rl.MatrixMultiply(rl.MatrixMultiply(rl.MatrixTranslate(-p.X, -p.Y, -p.Z), rot), rl.MatrixTranslate(end.X, end.Y, end.Z))
		}
	}
}

const (
	towerSearch towerPhase = iota
	towerSpawning
	towerFight
	towerWon
	towerLost
)

type towerRun struct {
	progress       stageProgress
	reward         rkassets.StageRank
	saveError      error
	data           *rkassets.Tower
	phase          towerPhase
	room           int
	elapsed, delay float32
}

// Original stage scripts specify the class, level, location and timing.
// The Blazer's combat attributes are for this local simulation.
var towerBlazer = opponent{name: "Blazer", move: "Moving", attack: "Attack_01", warning: "Blazer prepara magia", hp: 100, damage: 12, speed: 2.5, radius: .40, height: 2, reach: 6, windup: .9, impactRadius: 1.1, recovery: 1.4}

func worldPoint(v [3]float32) rl.Vector3 { return rl.NewVector3(v[0], v[1], v[2]) }

func (s *scene) enterTower() error {
	if s.level == nil || s.level.levelPack == "" || s.actor == nil {
		return errors.New("la etapa necesita el mapa y el personaje de la v292")
	}
	file, pack, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return fmt.Errorf("etapa 4: %w", err)
	}
	defer file.Close()
	stage, err := pack.ReadCozyTower()
	if err != nil {
		return err
	}
	progress, readErr := readProgress(s.stageDirectory("004"))
	s.loading.begin(missionBrief(4, 1, stageBrief{mode: "timeattack", limit: stage.Limit}))
	defer s.loading.end()
	if err := s.loadScene(s.level.levelPack, true, "StageD", func(g *geometry) error { return g.prepareTower(stage) }); err != nil {
		return err
	}
	s.level.tower.progress = progress
	s.level.prepareCellArt(towerBlazer.name, s.shader)
	hero, bonus := s.campaignBuild()
	s.level.gearTiers = bonus.tiers
	s.level.duel.startVitals(hero)
	if readErr != nil {
		log.Printf("Historial local: %v", readErr)
	}
	return nil
}

func (g *geometry) prepareTower(stage *rkassets.Tower) error {
	available := map[string]bool{}
	for _, door := range g.doors {
		available[door.id] = true
	}
	for _, room := range stage.Rooms {
		for _, id := range room.Doors {
			if !available[id] {
				return fmt.Errorf("falta la puerta %s en StageD", id)
			}
		}
	}
	if g.enemyPack == "" {
		return errors.New("la torre requiere ModelsSV.xfs")
	}
	model, motion, err := importCostume(g.enemyPack, "modelssv/npc/blazer/blazer.smc")
	if err != nil {
		return err
	}
	g.duel = encounter{model: model, motion: motion, stageFoe: &towerBlazer}
	if motion == nil {
		return errors.New("faltan las animaciones de Blazer")
	}
	g.tower = &towerRun{data: stage}
	g.name = stage.Name
	return nil
}

func (m *towerRun) update(s *scene, dt float32) {
	if m.phase == towerWon || m.phase == towerLost {
		return
	}
	m.elapsed += dt
	d := &s.level.duel
	if m.elapsed >= float32(m.data.Limit) || d.playerHP <= 0 {
		m.phase = towerLost
		d.active = false
		return
	}
	room := m.data.Rooms[m.room]
	switch m.phase {
	case towerSearch:
		if rl.Vector3Distance(s.pos, worldPoint(room.Gate)) <= room.Radius {
			for i := range s.level.doors {
				door := &s.level.doors[i]
				for _, id := range room.Doors {
					if door.id == id {
						door.open = true
					}
				}
			}
			m.phase, m.delay = towerSpawning, room.SpawnDelay
		}
	case towerSpawning:
		m.delay -= dt
		if m.delay <= 0 {
			*d = encounter{model: d.model, motion: d.motion, stageFoe: &towerBlazer, hero: d.hero, playerHP: d.playerHP, playerArmor: d.playerArmor,
				enemyHP: towerBlazer.hp, active: true, pos: worldPoint(room.Enemy), enemyWait: 1.5, detourSign: 1}
			d.motion.play.Select("Idle00")
			d.motion.time = 0
			m.phase = towerFight
		}
	case towerFight:
		if d.enemyHP <= 0 {
			d.active = false
			m.room++
			m.phase = towerSearch
			if m.room == len(m.data.Rooms) {
				m.phase = towerWon
				m.recordClear(s)
			}
		}
	}
	s.advanceDoors(dt)
	s.followTowerFloor()
}

// In Holy Spring the stairs rise through the entry floor after the wave.
// A stationary player must ride the top as it crosses their feet. Waiting
// for another walk step leaves the player inside the block.
func (s *scene) advanceDoors(dt float32) {
	g := s.level
	moving := false
	for i := range g.doors {
		d := &g.doors[i]
		d.advance(dt)
		moving = moving || d.rise != 0
	}
	if !moving {
		return
	}
	if g.collisionMeshes == nil {
		g.indexCollisions()
	}
	s.rideDoor()
	if m := g.waves; m != nil && m.party != nil {
		for _, seat := range m.party.seats[1:] {
			if seat.body.level.duel.playerHP > 0 {
				seat.body.level.collisionMeshes = g.collisionMeshes
				seat.body.rideDoor()
			}
		}
	}
}
func (s *scene) rideDoor() {
	g := s.level
	const skin = .002
	feet := s.pos.Y
	for _, part := range g.collisionMeshes {
		if part.door == nil || part.door.rise == 0 {
			continue
		}
		dy := part.door.rise
		origin := rl.NewVector3(s.pos.X, feet+max(0, dy)+skin, s.pos.Z)
		limit := abs32(dy) + 2*skin
		if !intersectsBox(origin, down, part.bounds, limit) {
			continue
		}
		h := rl.GetRayCollisionMesh(rl.NewRay(origin, down), part.mesh, part.door.model.Transform)
		if !h.Hit || h.Distance > limit || h.Normal.Y < .55 {
			continue
		}
		if dy < 0 {
			if !s.jumping && abs32(h.Point.Y-dy-feet) <= skin {
				// A fixed floor can take over as the block sinks.
				s.followTowerFloor()
			}
		} else if h.Point.Y > s.pos.Y {
			if s.jumping && s.verticalSpeed <= 0 {
				s.land(h.Point)
			} else {
				s.pos.Y = h.Point.Y
			}
		}
	}
}

func (s *scene) followTowerFloor() {
	if !s.jumping {
		// A banking bridge can drop away even when the player stands still.
		h := s.level.hit(rl.Vector3Add(s.pos, rl.NewVector3(0, .45, 0)), down)
		if !h.Hit || h.Distance > 1.1 {
			s.jumping, s.verticalSpeed = true, 0
		} else {
			s.pos.Y = h.Point.Y
		}
	}
}

func (m *towerRun) recordClear(s *scene) {
	for _, rank := range m.data.Ranks {
		if m.elapsed <= float32(rank.Value) {
			m.reward = rank
			m.saveVictory(s)
			if m.saveError != nil {
				log.Printf("No se guardó la etapa: %v", m.saveError)
			}
			return
		}
	}
}

func (m *towerRun) hud(s *scene) {
	d := &s.level.duel
	seconds := max(0, m.data.Limit-int(m.elapsed))
	hudInscription(fmt.Sprintf("Cozy Tower  |  %d:%02d  |  Blazers: %d/%d", seconds/60, seconds%60, m.room, len(m.data.Rooms)), 28, 74, 20, gold)
	label := ""
	switch m.phase {
	case towerSearch, towerSpawning, towerFight:
		room := m.data.Rooms[m.room]
		target := worldPoint(room.Gate)
		label = "Busca la puerta marcada"
		if room.Gate[1] > s.pos.Y+2 {
			label = "Sube corriendo y salta con Espacio"
		}
		if m.phase == towerSpawning {
			label = "Puerta activada"
		}
		if m.phase == towerFight {
			target = d.pos
			label = fmt.Sprintf("Blazer Nv. %d  |  Vida: %d", room.Level, d.enemyHP)
			if d.attackWindup > 0 {
				label += "  |  ¡Esquiva!"
			}
		}
		delta := rl.Vector3Subtract(target, s.pos)
		bearing := math.Atan2(float64(-delta.X), float64(-delta.Z)) - s.yaw
		degrees := math.Remainder(bearing*180/math.Pi, 360)
		direction := "delante"
		switch {
		case math.Abs(degrees) > 135:
			direction = "detrás"
		case degrees > 30:
			direction = "izquierda"
		case degrees < -30:
			direction = "derecha"
		}
		label += fmt.Sprintf("  |  %s, %.0f m  |  Altura: %+.0f m", direction, rl.Vector3Length(delta), delta.Y)
	case towerLost:
		label = "Etapa perdida  |  N / Y: etapas   F4: reintentar"
	case towerWon:
		label = fmt.Sprintf("¡Etapa superada!  |  %s  %.1f s  |  +%d oro  +%d EXP", m.reward.Class, m.elapsed, m.reward.Gold, m.reward.Exp)
		label += "  |  N / Y: etapas   F4: repetir"
	}
	hudInscription(label, 28, 105, 17, ink)
	if m.saveError != nil {
		hudInscription("No se pudo guardar el resultado local.", 28, 132, 16, ink)
	} else if p := m.progress; p.Clears > 0 {
		hudInscription(fmt.Sprintf("Historial local: %d victorias   Mejor: %.1f s   Oro: %d   EXP: %d", p.Clears, p.Best, p.Gold, p.Exp), 28, 132, 16, dim)
	}
}

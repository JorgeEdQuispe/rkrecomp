package main

import (
	"fmt"
	"math"

	"rakion/internal/rkassets"
)

// Slot zero belongs to the active player. Guests play at base level.
// Assigned profiles bring their own class, equipment and cell levels.
type partyLineup struct {
	count    int
	classes  [4]int
	cells    [4]int
	profiles [4]int
}

func (l partyLineup) hasProfiles() bool {
	for i := 1; i < l.count; i++ {
		if l.profiles[i] != 0 {
			return true
		}
	}
	return false
}

type stageSeat struct {
	body     *scene
	controls splitArena
	kills    int
	contacts []*bladeWindow
	cell     rkassets.StageSpawn
}

type stageParty struct {
	field    *waveRun
	lineup   partyLineup
	seats    []stageSeat
	keyboard int
	devices  [4]int32
	targets  []int
	receipts localReceipts
}

func (s *scene) enterParty(id int, slots partyLineup) error {
	if slots.count <= 1 {
		return s.enterStage(id)
	}
	if id == 4 {
		return fmt.Errorf("la etapa 04 es individual")
	}
	return s.loadStageTeam(id, slots)
}

func (s *scene) repeatStage(id int) error {
	if s.level != nil && s.level.waves != nil {
		m := s.level.waves
		if m.party != nil && m.data.ID == id {
			return s.enterParty(id, m.party.lineup)
		}
	}
	return s.enterStage(id)
}

func (l partyLineup) check(m *rkassets.WaveStage) error {
	if l.count < 2 || l.count > len(m.Starts) || l.count > 4 {
		return fmt.Errorf("la etapa %02d admite hasta %d jugadores", m.ID, len(m.Starts))
	}
	for i := 1; i < l.count; i++ {
		if l.classes[i] < 0 || l.classes[i] >= len(classes) || l.cells[i] < 0 || l.cells[i] >= len(m.Cells) {
			return fmt.Errorf("selección inválida para J%d", i+1)
		}
	}
	return nil
}

func (m *waveRun) prepareParty(s *scene, g *geometry, slots partyLineup, cells [3]rkassets.StageSpawn, pack *rkassets.XFS2) error {
	if err := slots.check(m.data); err != nil {
		return err
	}
	// On a solo map the first floor probe builds this index lazily.
	// Build it on the owning level before sharing it with other views.
	if g.collisionMeshes == nil {
		g.indexCollisions()
	}
	p := &stageParty{field: m, lineup: slots, keyboard: 1, seats: make([]stageSeat, slots.count), devices: [4]int32{-1, -1, -1, -1}}
	m.party = p
	modelFile, models, err := openPack(s.actor.actorPack)
	if err != nil {
		return err
	}
	defer modelFile.Close()
	models = models.WithAnimationCache()
	p.seats[0].body = s
	for i := 1; i < slots.count; i++ {
		// The world retains ownership of doors, items, enemy models and
		// acceleration structures. A guest owns only an actor and combat state.
		level := &geometry{name: g.name, bounds: g.bounds, levelPack: g.levelPack, enemyPack: g.enemyPack, staticCollision: g.staticCollision, floorSounds: g.floorSounds, collisionMeshes: g.collisionMeshes, probeCells: g.probeCells, cliffSurfaces: g.cliffSurfaces, lavaPool: g.lavaPool, cameraBlockers: g.cameraBlockers, rooms: g.rooms, teleports: g.teleports, doors: g.doors, crystals: g.crystals}
		level.waves = &waveRun{data: m.data, party: p, seat: i, target: -1, skins: m.skins}
		b := &scene{level: level, onFloor: true, mouseLook: true, controls: s.controls, shader: s.shader, filter: s.filter, smoothModels: s.smoothModels, classicLight: s.classicLight, fieldOfView: s.fieldOfView, radius: 5, mapName: g.name, leftShoulder: s.leftShoulder, hudArt: s.hudArt}
		start := m.data.Starts[i]
		b.pos, b.facing = worldPoint(start.Position), start.Heading
		b.yaw, b.pitch = float64(start.Heading)*math.Pi/180, restingPitch
		p.seats[i] = stageSeat{body: b, controls: splitArena{seat: i, watching: i}, cell: cells[slots.cells[i]]}
		number := slots.profiles[i]
		if !s.players.available(number, slots.profiles[1:i]) {
			return fmt.Errorf("perfil no disponible para J%d", i+1)
		}
		if err := s.loadSeat(models, b, number, slots.classes[i]); err != nil {
			return err
		}
		hero := b.actor.class
		if number > 0 {
			if pack == nil {
				return fmt.Errorf("faltan los datos de criaturas para J%d", i+1)
			}
			data, err := pack.ReadWaveStageWithTeam(m.data.ID, b.cellTeam)
			if err != nil {
				return err
			}
			var bonus gearEffects
			hero, bonus = b.waveBuild(pack, data)
			level.gearTiers = bonus.tiers
			level.waves.chaosBonus = float32(bonus.chaos)
			p.seats[i].cell = data.Cells[slots.cells[i]]
		}
		level.duel.startVitals(hero)
	}
	return nil
}

func (p *stageParty) close() {
	for i := 1; i < len(p.seats); i++ {
		if b := p.seats[i].body; b != nil {
			if model := b.level.blessingModel; model != nil && model.MeshCount > 0 {
				unloadTexturedModel(*model)
				b.level.blessingModel = nil
			}
			b.actor.unload()
			b.actor = nil
		}
	}
}

func (p *stageParty) alive() int {
	n := 0
	for i := range p.seats {
		if p.seats[i].body.level.duel.playerHP > 0 {
			n++
		}
	}
	return n
}

func (p *stageParty) health() int {
	hp, full := 0, 0
	for i := range p.seats {
		d := &p.seats[i].body.level.duel
		hp += max(0, d.playerHP)
		full += d.hero.maxHealth()
	}
	return hp * 100 / max(1, full)
}

// The host runs the script. Copy slice headers again after any spawn,
// teleport, door activation or summon that might move a backing array.
func (p *stageParty) syncViews() {
	m := p.field
	g := p.seats[0].body.level
	for i := 1; i < len(p.seats); i++ {
		v := p.seats[i].body.level
		w := v.waves
		w.enemies, w.elapsed, w.kills, w.finished = m.enemies, m.elapsed, m.kills, m.finished
		w.wave, w.lastGate, w.hasGate, w.factions, w.liftDisabled = m.wave, m.lastGate, m.hasGate, m.factions, m.liftDisabled
		w.armed, w.pending, w.occupied = m.armed, m.pending, m.occupied
		w.chargers, w.heals = m.chargers, m.heals
		v.teleports, v.doors, v.collisionMeshes = g.teleports, g.doors, g.collisionMeshes
		v.items.pickupProgress = g.items.pickupProgress
	}
}

func (p *stageParty) subject(i int) *scene {
	return p.seats[p.seats[i].controls.watching].body
}

func (p *stageParty) watch(i int, next bool) {
	seat := &p.seats[i]
	b := seat.body
	if b.level.duel.playerHP > 0 {
		seat.controls.watching = i
		return
	}
	start := seat.controls.watching
	if next {
		start++
	}
	for offset := range p.seats {
		j := (start + offset) % len(p.seats)
		ally := p.seats[j].body
		if ally.level.duel.playerHP <= 0 {
			continue
		}
		if seat.controls.watching != j {
			seat.controls.watching = j
			b.cameraFollowing = false
			b.yaw, b.pitch = ally.yaw, restingPitch
		}
		return
	}
}

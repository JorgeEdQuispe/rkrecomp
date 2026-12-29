package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"path"
	"path/filepath"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type stageCreature struct {
	encounter
	name, room       string
	friendly, marked bool
	class, clip      string
	tint             rl.Color
	level            int
	time             float64
	chaos            int
	dummy, immortal  bool
	hitMove          string
	hitTime          float32
	attackTarget     string
	dropDrift        rl.Vector3 // horizontal travel per metre of a scripted fall
	cellSlot         int        // 1–3 for a player summon; zero for scripted NPCs
	cellOwner        int        // seat in the arena, zero for the local player
	hold             *battleHold
	lockedTarget     npcTarget // victim at the start of an arena NPC's windup
	recallAt         float32
}

type creatureSkin struct {
	model  rl.Model
	motion *actorMotion
	foe    opponent
	// The mesh holds one pose. Reuse it across instances with the same
	// sampled clip and time without reordering transparent surfaces.
	sampled     bool
	sampledClip string
	sampledTime float64
}

type armedEvent struct {
	key       string
	due       float32
	triggered bool
	armedAt   float32
	entry     string // destination of a switch that closes a door behind the team
	arrived   uint8
}

type waveRun struct {
	prayers             []prayerArea
	cellLights          []cellLight
	party               *stageParty
	battle              *arenaBattle
	tutorial            *tutorialRun
	seat                int
	crowd               *arenaCrowd
	formation           *practiceFormation
	data                *rkassets.WaveStage
	skins               map[string]*creatureSkin
	enemies             []stageCreature
	pending             []armedEvent
	armed               map[string]bool
	occupied            map[string]bool // entry switches fired during this visit
	guide               *springGuide
	lastPortal          *rkassets.WorldTeleport
	elapsed             float32
	kills, target, wave int
	finished            bool
	reward              rkassets.StageRank
	saveError           error
	message             string
	messageUntil        float32
	lastGate            rl.Vector3
	hasGate             bool
	factions            bool
	chargers            pickups
	heals               pickups
	cp                  int
	chaosPoints         int
	chaosHalf           bool
	beadUntil           [chaosPointCost]float32
	chaosUntil          float32
	chaosBonus          float32
	pushing             bool
	liftDisabled        bool
}

// The script supplies the types, levels, poses and order. Combat attributes
// are local approximations shared by the supported wave stages.
func stageOpponent(id string) (opponent, error) {
	var foe opponent
	switch id {
	case "nak", "bloodnak":
		foe = opponents[0]
		foe.hp, foe.damage = 25, 2
		if id == "bloodnak" {
			foe.name = "BloodNak"
		}
	case "panzer", "assultpanzer", "blackpanzer":
		foe = opponents[1]
		foe.hp, foe.damage = 35, 3
	case "blazer", "skyblazer", "blackblazer":
		foe = towerBlazer
	case "golem", "irongolem":
		foe = opponents[2]
	case "taurus", "blacktaurus":
		foe = opponent{name: "Taurus", move: "Walk", attack: "Attack_01", hp: 125, damage: 16, speed: 3, radius: .9, height: 2.8, reach: 2.8, windup: .85, impactRadius: 1.3, recovery: 1.6}
	case "dragon":
		foe = opponent{name: "Dragon", move: "Idle01", attack: "ShootFlame_Sky", hp: 200, damage: 12, speed: 4.8, radius: .60, height: 3, reach: 5, windup: 1.4, impactRadius: 1.2, recovery: 2}
	case "icewind":
		foe = opponent{name: "IceWind", move: "Move", attack: "Attack_01", hp: 100, damage: 10, speed: 3.4, radius: .22, height: 1.8, reach: 6, windup: 1.25, impactRadius: 1, recovery: 1.6}
	case "crossbow", "longbow", "soulcannon", "blackcrossbow":
		foe = opponent{name: "Crossbow", move: "Walk", attack: "Attack_01", hp: 25, damage: 3, speed: 2.7, radius: .30, height: 1.8, reach: 6, windup: .9, impactRadius: 1, recovery: 2}
		if id == "longbow" {
			foe.name, foe.move, foe.radius = "Longbow", "Move", .27
		}
		if id == "soulcannon" {
			foe.name, foe.hp, foe.damage, foe.radius = "SoulCannon", 75, 9, .5
		}
	default:
		return foe, fmt.Errorf("criatura no admitida: %s", id)
	}
	switch id {
	case "assultpanzer":
		foe.name = "AssultPanzer"
	case "irongolem":
		foe.name = "IronGolem"
	case "skyblazer":
		foe.name = "SkyBlazer"
	case "blackblazer", "blackcrossbow", "blackpanzer", "blacktaurus":
		kind, _ := rkassets.LookupCell(id)
		foe.name = kind.Name
	}
	return foe, nil
}

func (s *scene) enterStage(id int) error {
	if id == 4 {
		return s.enterTower()
	}
	return s.enterWaveStage(id)
}

func (s *scene) enterWaveStage(id int) error {
	return s.loadStageTeam(id, partyLineup{})
}
func (s *scene) loadStageTeam(id int, slots partyLineup) error {
	if s.level == nil || s.level.levelPack == "" || s.actor == nil {
		return errors.New("la etapa requiere el mapa y el personaje de la v292")
	}
	f, pack, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return err
	}
	defer f.Close()
	team := s.cellTeam
	if team == (rkassets.CellTeam{}) {
		team = rkassets.DefaultCellTeam()
	}
	stage, err := pack.ReadWaveStageWithTeam(id, team)
	if err != nil {
		return err
	}
	if slots.count > 1 {
		if err := slots.check(stage); err != nil {
			return err
		}
	}
	cells := stage.Cells
	hero, bonus := s.waveBuild(pack, stage)
	return s.loadWaveTeam(stage, hero, bonus, slots, cells, pack)
}

func (s *scene) loadWaveStage(stage *rkassets.WaveStage, hero *playerClass, bonus gearEffects) error {
	return s.loadWaveTeam(stage, hero, bonus, partyLineup{}, stage.Cells, nil)
}
func (s *scene) loadWaveTeam(stage *rkassets.WaveStage, hero *playerClass, bonus gearEffects, slots partyLineup, cells [3]rkassets.StageSpawn, pack *rkassets.XFS2) error {
	brief := missionBrief(stage.ID, slots.count, stageBrief{mode: stage.Mode, limit: stage.Limit, protected: len(stage.Protected), ranks: stage.Ranks})
	if stage.Tutorial != "" {
		brief = loadBrief{"Práctica", "Tutorial de clase", "Sigue las indicaciones y completa los ejercicios.", s.actor.class.label}
		if stage.Tutorial == "stage" {
			brief.title = "Primera misión"
		}
	}
	s.loading.begin(brief)
	defer s.loading.end()
	return s.loadScene(s.level.levelPack, true, path.Base(path.Dir(stage.Map)), func(g *geometry) error {
		m := &waveRun{data: stage, target: -1, skins: map[string]*creatureSkin{}}
		g.waves = m
		if stage.Tutorial != "" {
			if err := m.beginTutorial(g); err != nil {
				return err
			}
		}
		var err error
		for _, e := range stage.Events {
			switch e.Action {
			case "spawn item":
				for _, item := range e.Chargers {
					supply := &m.chargers
					if item.HP > 0 {
						supply = &m.heals
					}
					if supply.model.MeshCount > 0 {
						continue
					}
					if item.HP > 0 {
						supply.model, err = newHealthVial()
					} else {
						supply.model, supply.motion, err = importCostume(g.enemyPack, "modelssv/effects/cphp_item/cp_item/cp_item.smc")
					}
					if err != nil {
						return err
					}
					setModelShader(supply.model, s.shader)
				}
			case "entered", "eliminate":
				for _, room := range e.Subjects {
					if _, ok := g.rooms[room]; !ok {
						return fmt.Errorf("falta el sector %s", room)
					}
				}
			case "open door", "close door":
				for _, id := range e.Doors {
					if !slices.ContainsFunc(g.doors, func(d levelDoor) bool { return d.id == id }) {
						return fmt.Errorf("falta la puerta %s", id)
					}
				}
			}
			for _, spawn := range e.Spawns {
				if spawn.Chaos > 0 && s.actor.class != nil {
					if err := s.actor.prepareChaos(s.shader); err != nil {
						return err
					}
				}
				m.factions = m.factions || spawn.Friendly
				if err := m.loadSkin(g, s.shader, spawn.Class); err != nil {
					return err
				}
			}
		}
		g.name = stage.Name
		m.chaosBonus = float32(bonus.chaos)
		g.gearTiers = bonus.tiers
		g.duel.startVitals(hero)
		m.arm(stage.First)
		if slots.count > 1 {
			return m.prepareParty(s, g, slots, cells, pack)
		}
		return nil
	})
}

func (m *waveRun) loadSkin(g *geometry, shader rl.Shader, id string) error {
	if m.skins[id] != nil {
		return nil
	}
	foe, err := stageOpponent(id)
	if err != nil {
		return err
	}
	kind, ok := rkassets.LookupCell(id)
	if !ok {
		return fmt.Errorf("falta el modelo de %s", id)
	}
	model, motion, err := importCostume(g.enemyPack, kind.Model())
	if err != nil {
		return err
	}
	if motion == nil {
		unloadTexturedModel(model)
		return fmt.Errorf("faltan animaciones de %s", id)
	}
	g.setCreatureShader(model, shader)
	m.skins[id] = &creatureSkin{model: model, motion: motion, foe: foe}
	g.prepareCellArt(foe.name, shader)
	g.filter.filterModel(model, "")
	return nil
}

func (m *waveRun) summon(s *scene, slot int) (string, error) {
	if m.finished || slot < 1 || slot > len(m.data.Cells) {
		return "", nil
	}
	if (m.battle != nil || m.party != nil) && (s.level.duel.playerHP <= 0 || m.heldInBattle()) {
		return "Espera a volver al combate para invocar", nil
	}
	cell := m.data.Cells[slot-1]
	if m.tutorial != nil {
		if m.data.Tutorial == "stage" {
			return "En el templo luchas sin invocaciones", nil
		}
		if !m.tutorial.loan || slot != 1 || cell.Class != "taurus" {
			return "El ejercicio de invocación todavía no está activo", nil
		}
		// The level 50 tutorial Taurus is loaned for this exercise and
		// costs more CP than the base capacity of any of the five heroes.
		cell.SummonCP = 0
	}
	if c := m.activeCell(slot); c != nil {
		if m.distantAlly(c, s.pos) {
			return m.recallAlly(s, c), nil
		}
		return fmt.Sprintf("%s ya está en combate", c.foe().name), nil
	}
	if m.cp < cell.SummonCP {
		return fmt.Sprintf("Invocar %s: necesitas %d CP (tienes %d)", cell.Class, cell.SummonCP, m.cp), nil
	}
	if s.jumping {
		return "Aterriza para invocar", nil
	}
	return m.deployCell(s, slot, cell)
}

func (m *waveRun) deployCell(s *scene, slot int, cell rkassets.StageSpawn) (string, error) {
	// One field owns the meshes and the bodies. The summoner owns just
	// the cost, the slot and the resulting credit for an elimination.
	field, level, friendly := m, s.level, true
	if a := m.battle; a != nil {
		field, level = a.field, a.players[0].body.level
		friendly = a.players[m.seat].team == a.players[0].team
	}
	if p := m.party; p != nil {
		field, level = p.field, p.seats[0].body.level
	}
	if err := field.loadSkin(level, s.shader, cell.Class); err != nil {
		return "", err
	}
	skin := field.skins[cell.Class]
	foe := skin.foe
	foe.hp = cell.Energy
	foe.damage = alliedDamage(cell)
	name := fmt.Sprintf("player_cell_%d", slot)
	if m.seat != 0 {
		name = fmt.Sprintf("bot_%d_cell_%d", m.seat, slot)
	}
	ally := stageCreature{
		encounter: encounter{stageFoe: &foe, motion: skin.motion, model: skin.model, bodyClip: "Recall", enemyHP: foe.hp, pos: s.pos, facing: s.facing, enemyWait: 1.5, detourSign: 1},
		cellSlot:  slot, cellOwner: m.seat, name: name, class: cell.Class, level: cell.Level,
		friendly: friendly, tint: cell.Tint, clip: "Recall",
	}
	if caller := s.heroBody(); !field.tryPlaceCreature(level, &ally, &caller) {
		return "Busca espacio libre para invocar", nil
	}
	field.enemies = append(field.enemies, ally)
	field.cellLight(&ally, ally.pos, false)
	field.factions = true
	if field.party != nil {
		field.party.syncViews()
	}
	m.cp -= cell.SummonCP
	if m.tutorial != nil {
		m.tutorial.summoned = true
		return "Taurus se ha unido al combate", nil
	}
	return fmt.Sprintf("%s invocado   |   %d CP", foe.name, m.cp), nil
}

// Camera and combat views can be per-seat. Mutable level effects and
// summons belong to a single field even in three- or four-player stages.
func (m *waveRun) sharedField() *waveRun {
	if m != nil {
		if m.party != nil && m.party.field != nil {
			return m.party.field
		}
		if m.battle != nil && m.battle.field != nil {
			return m.battle.field
		}
	}
	return m
}

func (m *waveRun) activeCell(slot int) *stageCreature {
	field := m.sharedField()
	for i := len(field.enemies) - 1; i >= 0; i-- {
		c := &field.enemies[i]
		if c.cellSlot == slot && c.cellOwner == m.seat && c.enemyHP > 0 {
			return c
		}
	}
	return nil
}

// Estimate damage from cell power using the fractions reported in the May
// 2008 cell guide. Power itself comes from the v292 table at the NPC's level.
func alliedDamage(spawn rkassets.StageSpawn) int {
	switch spawn.Class {
	case "nak", "bloodnak", "crossbow", "blackcrossbow":
		return spawn.Attack / 4
	default:
		return spawn.Attack / 2
	}
}

func (m *waveRun) unload() {
	if m.party != nil && m.seat == 0 {
		m.party.close()
	}
	if m.battle != nil && m.seat == 0 {
		m.battle.close()
	}
	if m.crowd != nil {
		m.crowd.close()
		m.crowd = nil
	}
	if m.heals.model.MeshCount > 0 {
		unloadTexturedModel(m.heals.model)
	}
	if m.chargers.model.MeshCount > 0 {
		unloadTexturedModel(m.chargers.model)
	}
	for _, skin := range m.skins {
		unloadTexturedModel(skin.model)
	}
}

func (m *waveRun) arm(key string) {
	if m.armed == nil {
		m.armed = map[string]bool{}
	}
	if m.armed[key] {
		return
	}
	m.armed[key] = true
	e := m.data.Events[key]
	if m.tutorial != nil {
		m.tutorial.arm(key, e)
	}
	m.pending = append(m.pending, armedEvent{key: key, due: m.elapsed + e.Delay, triggered: strings.HasPrefix(key, "trigger:"), armedAt: m.elapsed})
}

func (m *waveRun) live() int {
	n := 0
	for _, c := range m.enemies {
		if c.enemyHP > 0 && !c.friendly {
			n++
		}
	}
	return n
}

const chaosPointCost = 5

func (m *waveRun) chaosReady() bool {
	return m != nil && !m.finished && m.chaosUntil <= m.elapsed && m.chaosPoints >= chaosPointCost &&
		(m.party == nil || m.party.seats[m.seat].body.level.duel.playerHP > 0) &&
		(m.battle == nil || m.battle.players[m.seat].body.level.duel.playerHP > 0)
}

func (m *waveRun) activateChaos() {
	if m.chaosReady() {
		m.chaosPoints -= chaosPointCost
		m.beadUntil = [chaosPointCost]float32{}
		m.chaosUntil = m.elapsed + chaosDuration + m.chaosBonus
	}
}

func (m *waveRun) finish(s *scene, scriptWon bool) {
	if m.finished {
		return
	}
	m.finished = true
	if m.tutorial != nil {
		m.tutorial.won = scriptWon && s.level.duel.playerHP > 0
		return
	}
	alive := s.level.duel.playerHP > 0
	if m.party != nil {
		alive = m.party.alive() > 0
	}
	if !alive || m.data.TimeAttack && !scriptWon {
		return
	}
	score := m.kills
	switch m.data.Mode {
	case "survival":
		score = 100 * s.level.duel.playerHP / s.level.duel.hero.maxHealth()
		if m.party != nil {
			score = m.party.health()
		}
	case "guard":
		hp, total := 0, 0
		for _, name := range m.data.Protected {
			i := slices.IndexFunc(m.enemies, func(c stageCreature) bool { return c.name == name })
			if i < 0 || m.enemies[i].enemyHP <= 0 {
				return
			}
			hp += m.enemies[i].enemyHP
			total += m.enemies[i].foe().hp
		}
		if hp <= 0 || total <= 0 {
			return
		}
		score = 100 * hp / total
	}
	for _, rank := range m.data.Ranks {
		if m.data.TimeAttack && m.elapsed > float32(rank.Value) || !m.data.TimeAttack && score < rank.Value {
			continue
		}
		m.reward = rank
		m.saveVictory(s)
		if m.saveError != nil {
			log.Print(m.saveError)
		}
		return
	}
}

func (m *waveRun) spawn(level *geometry, spawns []rkassets.StageSpawn) {
	if m.live() == 0 {
		m.wave++
		// Faction stages retain surviving allies between reinforcements
		// and named corpses referenced by death switches.
		if !m.factions && m.data.ID <= 11 {
			m.enemies = m.enemies[:0]
			for _, r := range m.prayers {
				for index := range r.healed {
					if index >= 0 {
						delete(r.healed, index)
					}
				}
			}
			level.combatFX.heals = slices.DeleteFunc(level.combatFX.heals, func(h healFlash) bool { return h.target != healingPlayer })
			if p := m.party; p != nil {
				// Shorter waves reuse the same indices. A guest can still
				// have an old enemy selected when a teammate kills it.
				clear(p.targets)
				for i := 1; i < len(p.seats); i++ {
					seat := &p.seats[i]
					seat.contacts = nil
					g := seat.body.level
					g.waves.target = -1
					g.combatFX.heals = slices.DeleteFunc(g.combatFX.heals, func(h healFlash) bool { return h.target != healingPlayer })
				}
			}
		}
		m.target = -1
	}
	for _, spawn := range spawns {
		skin := m.skins[spawn.Class]
		foe := &skin.foe
		if spawn.Friendly && m.data.ID > 11 && spawn.Energy > 0 {
			// Escort ranks depend on the surviving allies' energy. A level
			// 40 guardian does not have the health of a practice opponent.
			ally := *foe
			ally.hp = spawn.Energy
			ally.damage = alliedDamage(spawn)
			foe = &ally
		}
		d := encounter{stageFoe: foe, motion: skin.motion, model: skin.model, bodyClip: "Idle00", pos: worldPoint(spawn.Position), facing: spawn.Heading, enemyHP: foe.hp, enemyWait: 1.5, detourSign: 1}
		room, _, _ := strings.Cut(spawn.Name, "_")
		if m.data.ID > 11 {
			if len(level.rooms[spawn.Room]) > 0 {
				room = spawn.Room
			} else if len(level.rooms[room]) == 0 {
				// Tower markers use names like "tower1" and "stair1",
				// but the defeat-all condition tests the actual BSP room.
				var sector string
				for name := range level.rooms {
					if strings.Contains(name, "room") && (sector == "" || name < sector) && level.inRoom(name, d.pos) {
						sector = name
					}
				}
				if sector != "" {
					room = sector
				}
			}
		}
		c := stageCreature{name: spawn.Name, room: room, friendly: spawn.Friendly, marked: spawn.Marked, encounter: d, class: spawn.Class, level: spawn.Level, clip: "Idle00", tint: spawn.Tint}
		c.stationary, c.chaos, c.attackTarget = spawn.Stationary, spawn.Chaos, spawn.AttackTarget
		c.dummy, c.immortal = spawn.Dummy, spawn.NoDamage
		// Temple II drops ground creatures from markers 20 m above room 3.
		// Keep their authored spawn height and land on the actual mesh.
		if spawn.Class != "dragon" {
			h := level.hit(rl.Vector3Add(d.pos, rl.NewVector3(0, .45, 0)), down)
			if h.Hit && h.Distance > 1.1 {
				c.dropRemaining = d.pos.Y - h.Point.Y
			}
		}
		m.placeCreature(level, &c)
		m.aimLiftDrop(level, &c)
		m.enemies = append(m.enemies, c)
	}
}

func (m *waveRun) events(s *scene) {
	// The moving mazes periodically rearm their exit while the hero may
	// still be in the next chamber. One visit must not keep spawning the
	// same defenders. Permit another entry after leaving the entire sector.
	for key := range m.occupied {
		if !m.ready(m.data.Events[key], s, 0) {
			delete(m.occupied, key)
		}
	}
	// Process newly armed zero-delay triggers at the same instant. Waiting
	// switches remain armed without blocking independent timers.
	waiting := 0
	var executed map[string]bool
	for i := 0; i < len(m.pending); i++ {
		current := m.pending[i]
		e := m.data.Events[current.key]
		if !current.triggered && !m.occupied[current.key] && m.ready(e, s, current.armedAt) {
			if e.Action == "entered" {
				if m.occupied == nil {
					m.occupied = make(map[string]bool)
				}
				m.occupied[current.key] = true
			}
			current.triggered = true
			current.due = m.elapsed + e.Delay
		}
		clear := current.entry == "" || current.doorClear(m, s, e)
		if !current.triggered || current.due > m.elapsed || !clear || executed[current.key] {
			m.pending[waiting] = current
			waiting++
			continue
		}
		delete(m.armed, current.key)
		if executed == nil {
			executed = map[string]bool{}
		}
		executed[current.key] = true
		if m.tutorial != nil {
			m.tutorial.execute(m, current.key, e)
		}
		if e.Action == "alive" && !m.ready(e, s, current.armedAt) {
			continue
		}
		switch e.Action {
		case "spawn item":
			for _, item := range e.Chargers {
				v := item.Position
				items, amount := &m.chargers, item.CP
				if item.HP > 0 {
					items, amount = &m.heals, item.HP
				}
				items.placements = append(items.placements, pickup{id: item.ID, amount: amount, transform: rl.MatrixTranslate(v[0], v[1], v[2])})
			}
		case "warp":
			if !slices.Contains(s.level.teleports, e.Warp) {
				s.level.teleports = append(s.level.teleports, e.Warp)
			}
		case "remove warp":
			s.level.teleports = slices.DeleteFunc(s.level.teleports, func(w rkassets.WorldTeleport) bool { return w == e.Warp })
		case "magic on", "magic off":
			m.liftDisabled = e.Action == "magic off"
		case "lose":
			m.finished = true
			return
		case "destroy", "kill":
			for i := range m.enemies {
				c := &m.enemies[i]
				if c.enemyHP > 0 && (e.Action == "destroy" && c.room == e.Target || slices.Contains(e.Subjects, c.name)) {
					c.enemyHP, c.clip, c.time = 0, "Die", 0
				}
			}
		case "set npcstate":
			for i := range m.enemies {
				c := &m.enemies[i]
				if !slices.Contains(e.Subjects, c.name) {
					continue
				}
				for _, flag := range strings.Split(e.Value, "|") {
					switch strings.TrimSpace(flag) {
					case "dummy":
						c.dummy = true
					case "no move":
						c.stationary = true
					case "immortality", "no damage":
						c.immortal = true
					case "normal":
						c.dummy, c.stationary = false, false
					case "mortality", "damage":
						c.immortal = false
					}
				}
			}
		case "spawn npc":
			m.spawn(s.level, e.Spawns)
		case "show popupmsg":
			m.message, m.messageUntil = stageMessage(m.data.ID, current.key, e.Message), m.elapsed+e.Duration
		case "win":
			m.finish(s, true)
			return
		case "open door", "close door":
			for i := range s.level.doors {
				d := &s.level.doors[i]
				if slices.Contains(e.Doors, d.id) {
					d.open = e.Action == "open door"
					if d.open {
						m.lastGate, m.hasGate = worldPoint(d.path.Pivot), true
					}
				}
			}
		}
		for _, next := range e.Next {
			before := len(m.pending)
			m.arm(next)
			if len(m.pending) > before && e.Action == "entered" && len(e.Subjects) == 1 {
				a := m.data.Events[next]
				if a.Action == "close door" && len(a.Doors) == 1 && strings.HasPrefix(a.Doors[0], "door") &&
					(m.party != nil || strings.HasPrefix(e.Subjects[0], "way")) {
					m.pending[before].entry = e.Subjects[0]
				}
			}
		}
	}
	m.pending = m.pending[:waiting]
}

func (m *waveRun) ready(e rkassets.StageEvent, s *scene, armedAt float32) bool {
	if l := m.tutorial; l != nil {
		switch e.Action {
		case "control check", "player check", "player npccheck":
			return l.ready(s, e)
		case "locate":
			return floorDistance(s.pos, worldPoint(e.Position)) <= e.Radius && abs32(s.pos.Y-e.Position[1]) <= max(e.Radius, 2.25)
		}
	}
	if m.party != nil && (e.Action == "entered" || e.Action == "locate") {
		inside, alive := 0, 0
		for i := range m.party.seats {
			b := m.party.seats[i].body
			if b.level.duel.playerHP > 0 {
				alive++
				if stageAt(e, b) {
					inside++
				}
			}
		}
		// Zadro IV arms two switches on the same sector. The first
		// arrival gets a rally message, the full group gets the guards.
		if m.data.ID == 45 && e.Action == "entered" && e.Target == "room1" {
			if e.Required == 1 {
				return inside == 1 && inside < alive
			}
			return inside > 0 && inside == alive
		}
		return inside >= max(1, e.Required)
	}
	switch e.Action {
	case "entered", "locate":
		return stageAt(e, s)
	case "eliminate":
		for _, c := range m.enemies {
			if slices.Contains(e.Subjects, c.room) && c.enemyHP > 0 && !c.friendly {
				return false
			}
		}
		return true
	case "death", "alive":
		matches := 0
		for _, name := range e.Subjects {
			for i := len(m.enemies) - 1; i >= 0; i-- {
				c := &m.enemies[i]
				if c.name != name {
					continue
				}
				if (c.enemyHP > 0) == (e.Action == "alive") {
					matches++
				}
				break
			}
		}
		return matches >= e.Required
	case "timecheck":
		return float32(m.data.Limit)-m.elapsed <= float32(e.Required)
	case "liveplayer":
		if m.party != nil {
			// The two v292 switches choose the opening script once.
			// A later KO must not start the solo branch as well.
			return len(m.party.seats) == e.Required
		}
		return e.Required == 1
	case "control check":
		return e.Target == "chaos = 1" && m.chaosUntil > m.elapsed
	case "damage check":
		for _, c := range m.enemies {
			if c.hitTime <= armedAt || !slices.Contains(e.Subjects, c.name) {
				continue
			}
			for _, move := range strings.Split(e.Value, "|") {
				if strings.TrimSpace(move) == c.hitMove {
					return true
				}
			}
		}
		return false
	}
	return true
}
func stageAt(e rkassets.StageEvent, s *scene) bool {
	switch e.Action {
	case "entered":
		for _, room := range e.Subjects {
			if s.level.inRoom(room, s.pos) {
				return true
			}
		}
		return false
	case "locate":
		return rl.Vector3Distance(s.pos, worldPoint(e.Position)) <= e.Radius
	}
	return false
}

func (m *waveRun) chooseTarget(pos rl.Vector3, cycle bool) {
	if m.target >= 0 && m.target < len(m.enemies) && m.enemies[m.target].enemyHP > 0 && !cycle {
		return
	}
	nearest := float32(1e30)
	best := -1
	for step := 1; step <= len(m.enemies); step++ {
		i := (m.target + step) % len(m.enemies)
		c := &m.enemies[i]
		if c.enemyHP <= 0 || c.friendly {
			continue
		}
		dist := rl.Vector3Distance(pos, c.pos)
		if cycle || dist < nearest {
			best, nearest = i, dist
		}
		if cycle {
			break
		}
	}
	m.target = best
}

func (m *waveRun) update(s *scene, dt float32, state *movementState, click, staff, cycle bool) {
	s.level.hitChain.advance(dt)
	s.stepCombatFX(min(dt, .05))
	if m.finished {
		return
	}
	player := &s.level.duel
	m.elapsed += dt
	m.expireCellLights()
	if len(m.prayers) > 0 {
		m.advancePrayers(s.level)
	}
	if m.battle != nil {
		m.battle.tick(s, min(dt, .05), state, click, staff, cycle)
		return
	}
	if m.party != nil {
		m.party.tick(min(dt, .05), state, click, staff, cycle)
		return
	}
	if m.tutorial != nil {
		m.recoverTutorial(s)
	}
	s.collectBlessings()
	if m.formation == nil && (m.elapsed >= float32(m.data.Limit) || player.playerHP == 0) {
		m.elapsed = min(m.elapsed, float32(m.data.Limit))
		m.finish(s, false)
		return
	}
	m.checkPortal(s)
	m.events(s)
	if m.finished {
		return
	}
	s.advanceDoors(dt)
	m.stageSupplies(s, m)
	m.chooseTarget(s.pos, cycle && !player.techniqueLocked() && !((isCombo(player.playerAttack) || player.playerAttack == jumpStrike) && player.playerWait > player.contactTime()))
	m.resolveCombat(s, min(dt, .05), state, click, staff)
}

func (m *waveRun) checkPortal(s *scene) {
	m.recoverStageFall(s)
	for _, warp := range s.level.teleports {
		box := m.portalTrigger(warp)
		if box.contains(s.pos) && abs32(s.pos.Y-box.center.Y) < box.half[1] {
			exit := warp
			m.lastPortal = &exit
			s.pos, s.facing = worldPoint(warp.Destination), warp.Heading
			s.cameraFollowing = false
			s.stepOffset = 0
			field := m.sharedField()
			for i := range field.enemies {
				if c := &field.enemies[i]; c.cellSlot != 0 && c.cellOwner == m.seat && c.enemyHP > 0 {
					field.bringAlly(s, c)
				}
			}
			s.jumping, s.verticalSpeed = true, 0
			break
		}
	}

}

func (m *waveRun) stageSupplies(s *scene, field *waveRun) {
	player := &s.level.duel
	if strings.HasSuffix(m.data.Map, "/staged.wld") {
		s.followTowerFloor()
	}
	if s.verticalSpeed <= 0 {
		for _, shaft := range s.level.rooms["magic square"] {
			if shaft.Contains([3]float32{s.pos.X, s.pos.Y + .8, s.pos.Z}) && s.level.poweredShaft(shaft) {
				s.jumping, s.verticalSpeed = true, 35
				break
			}
		}
	}
	if player.hero == nil || m.cp < player.hero.stats.cellCapacity {
		_, charge := field.chargers.collectWithSound(s.pos, s.effects)
		m.addCP(charge, player.hero)
	}
	if player.playerHP < player.hero.maxHealth() {
		_, heal := field.heals.collectWithSound(s.pos, s.effects)
		s.level.combatFX.restoreHealth(healingPlayer, &player.playerHP, player.hero.maxHealth(), heal)
	}

}

// All modes use the same projectile simulation, weapon windows, grip
// checks and victim poses. Only the reaction and scoring rules differ.
func (m *waveRun) resolveCombat(s *scene, dt float32, state *movementState, click, staff bool) {
	player := &s.level.duel
	guest := m.party != nil && m.seat != 0
	if guest {
		m.party.swapContacts(m.seat)
		defer m.party.swapContacts(m.seat)
	}
	blast := s.spellStep(dt)
	projectileDamage := s.stepBallistics(dt)
	// Advance already moving victims before testing this frame's lunge
	// against them. Skip the scan in rooms with no pending pushes.
	if m.pushing && m.battle == nil && !guest {
		m.pushing = false
		for i := range m.enemies {
			e := &m.enemies[i]
			if e.pushLeft > 0 {
				e.advancePush(s, dt)
				m.pushing = m.pushing || e.pushLeft > 0
			}
		}
	}
	var aim *encounter
	if click || staff || player.request == frontGrip {
		aim = s.aimedOpponent(player)
	}
	fire := s.advanceChaosFire(dt)
	activeChaos, impacts := s.chaosStep(dt, state, click, staff, aim)
	move := player.playerAttack
	contact := !activeChaos && s.advancePlayerSwing(player, dt)
	if contact && m.battle != nil {
		m.battle.strikeBlessings(m.seat, player.strike)
	}
	if s.shurikenEquipped() && player.request != frontGrip {
		// Resolve the entire fan before counting damage for each victim.
		aim = nil
	}
	if aim == nil && !activeChaos {
		s.attackInput(player, nil, state, click, staff, false)
	}
	var inSight []bool
	seenFrom := s.pos
	if m.crowd != nil {
		clear(m.crowd.advanced[:len(m.enemies)])
		if !click && !staff && !contact && aim == nil && !activeChaos && len(fire) == 0 && len(blast) == 0 && len(projectileDamage) == 0 && len(player.starHits) == 0 && player.playerAttack != guardSpecial && s.level.combatFX.tornadoLeft <= 0 && s.level.staticCollision != nil && len(s.level.collisionMeshes) == 0 {
			m.crowd.advanceIndependent(s, m.enemies, dt)
			inSight = m.crowd.inSight
		}
	}
	for i := range m.enemies {
		if m.crowd != nil && m.crowd.advanced[i] {
			m.enemies[i].practiceHit.update(0, dt)
			continue
		}
		c := &m.enemies[i]
		if c.enemyHP <= 0 {
			if guest {
				continue
			}
			c.practiceHit.update(0, dt)
			if !activeChaos && &c.encounter == aim {
				s.attackInput(player, nil, state, click, staff, false)
			}
			c.time += float64(dt)
			continue
		}
		// A Blazer can push the player midway through this loop.
		// Only reuse rays cast at the current target position.
		var visible bool
		if inSight != nil && s.pos == seenFrom {
			visible = inSight[i]
		} else {
			visible = c.canTarget(s.level, s.pos)
		}
		before := c.enemyHP
		hitMove := move
		if damage := projectileDamage[&c.encounter]; damage > 0 {
			s.applyBallisticDamage(&c.encounter, damage)
			hitMove = attacking
		}
		if hit := fire[&c.encounter]; hit.damage > 0 && !c.immortal {
			s.applyChaosHit(&c.encounter, hit)
			hitMove = castingFireBall
		}
		if activeChaos {
			if !c.immortal {
				s.applyChaosHit(&c.encounter, impacts[&c.encounter])
			}
		} else if !c.friendly {
			if damage := player.starHits[&c.encounter]; damage > 0 {
				s.applyBallisticDamage(&c.encounter, damage)
				hitMove = player.playerAttack
			}
			if contact && m.canStrike(c, move, s) {
				s.swingContact(&c.encounter, move, visible, player.strike)
			}
			if &c.encounter == aim {
				hp := c.enemyHP
				s.attackInput(player, aim, state, click, staff, visible)
				if c.enemyHP < hp {
					hitMove = player.playerAttack
				}
			}
		}
		spell := noSpell
		if !c.friendly {
			var spellDamage int
			spellDamage, spell = s.spellDamage(blast, &c.encounter)
			c.enemyHP = max(0, c.enemyHP-spellDamage)
		}
		if m.chaosUntil > m.elapsed && c.enemyHP < before {
			c.enemyHP = max(0, c.enemyHP-(before-c.enemyHP))
		}
		if m.battle != nil {
			direct := impacts[&c.encounter].direct
			if m.chaosUntil > m.elapsed {
				direct *= 2
			}
			m.battle.resolveHit(m, i, before, direct, hitMove, dt)
			continue
		}
		if guest && c.enemyHP == before {
			continue
		}
		if !c.immortal {
			if !c.friendly {
				s.level.hitChain.record(before - c.enemyHP)
			}
			if c.practiceHit.update(before-c.enemyHP, dt) {
				s.level.combatFX.damage.record(c.hitAnchor(), before-c.enemyHP)
			}
		} else {
			c.practiceHit.update(0, dt)
		}
		if c.enemyHP < before {
			c.hitTime = m.elapsed
			c.hitMove = damageClip(hitMove, spell)
			if m.formation != nil {
				m.formation.hits[i]++
				m.formation.damage[i] += before - c.enemyHP
				c.enemyHP = before
			} else if c.immortal {
				c.enemyHP = before
			}
		}
		clip := "Die"
		if c.enemyHP == 0 {
			field := m
			if p := m.party; p != nil {
				field = p.field
				p.seats[m.seat].kills++
			}
			field.kills++
			// Local campaign income; scripted CP boxes retain their own amounts.
			m.addCP(killCP, player.hero)
			m.gainChaos(c.chaos)
			s.cellDeath(c.foe().name, rl.Vector3Add(c.pos, up))
			if guest {
				c.clip, c.bodyClip, c.time, c.bodyTime = "Die", "Die", 0, 0
				continue
			}
		} else if guest {
			continue
		} else if c.dropRemaining > 0 {
			step := min(c.dropRemaining, c.fallSpeed*dt+10*dt*dt)
			// The shaft door can close after the creature starts falling.
			// Test this frame's travel against the current geometry.
			floor := s.level.hit(rl.Vector3Add(c.pos, rl.NewVector3(0, .05, 0)), down)
			if floor.Hit && floor.Distance <= step+.05 {
				step = max(0, c.pos.Y-floor.Point.Y)
				c.dropRemaining = step
			}
			fall := rl.Vector3Add(down, c.dropDrift)
			t, _ := c.movementBody().sweep(s.heroBody(), rl.Vector3Scale(fall, step))
			step *= t
			c.pos = rl.Vector3Add(c.pos, rl.Vector3Scale(fall, step))
			c.dropRemaining -= step
			if c.dropRemaining == 0 {
				c.dropDrift = rl.Vector3{}
				m.placeCreature(s.level, c)
			}
			if t < 1 {
				c.fallSpeed = 0
			} else {
				c.fallSpeed += 20 * dt
			}
			clip = "Idle00"
		} else if c.heldStep(dt) {
			clip = c.heldClip
		} else if c.dummy || c.knockedDown || c.stunLeft > 0 {
			clip = c.idleClip()
		} else if c.cellSlot != 0 && c.clip == "Recall" && c.time < 1 {
			clip = "Recall"
		} else if m.party != nil {
			clip = m.party.npcStep(i, dt)
		} else if m.factions {
			clip = m.stepFaction(s, i, dt, visible)
		} else if m.crowd != nil {
			clip = m.crowd.stepFoe(s, c, i, dt, visible)
		} else {
			clip = m.fightPlayer(s, c, dt, visible)
		}
		clip, at := c.hitPose(clip, dt)
		if clip != c.clip {
			c.time = 0
			c.clip = clip
		}
		c.time += float64(dt)
		if at >= 0 {
			c.time = at
		}
		c.bodyClip, c.bodyTime = c.clip, c.time
		if c.heldLeft > 0 && c.motion != nil {
			c.bodyTime = min(c.bodyTime, float64(c.motion.play.ClipTime(c.clip)))
		}
		if player.playerHP == 0 && (m.party == nil || m.party.alive() == 0) || m.data.Mode == "butchery" && m.kills >= m.data.Goal {
			m.finish(s, false)
			return
		}
	}
}

func (m *waveRun) fightPlayer(s *scene, c *stageCreature, dt float32, visible bool) string {
	// Entire rooms can spawn ahead of the player. Summoning a cell
	// elsewhere must not make their guards abandon their posts.
	if m.data.ID > 11 && len(s.level.rooms[c.room]) > 0 &&
		rl.Vector3DistanceSqr(c.pos, s.pos) > 12*12 && !s.level.inRoom(c.room, s.pos) {
		return "Idle00"
	}
	return s.advanceFoe(&c.encounter, &s.level.duel, dt, visible)
}

func (m *waveRun) addCP(amount int, class *playerClass) {
	m.cp += amount
	if class != nil {
		m.cp = min(m.cp, class.stats.cellCapacity)
	}
}

const (
	stageRockRange = 16
	killCP         = 20
)

// In faction stages both teams have scripted spawns. Use the same
// windup, pursuit, cover and damage checks for an NPC striking another NPC.
func (m *waveRun) stepFaction(s *scene, index int, dt float32, visible bool) string {
	c := &m.enemies[index]
	sentry := c.friendly && c.stationary && (c.class == "golem" || c.class == "irongolem")
	distance := float32(1e30)
	if !c.friendly {
		distance = rl.Vector3Distance(s.pos, c.pos)
	}
	var opponent *stageCreature
	for i := range m.enemies {
		other := &m.enemies[i]
		if other.enemyHP <= 0 || other.friendly == c.friendly {
			continue
		}
		if sentry && !c.canSeeWithin(s.level, other.pos, stageRockRange) {
			continue
		}
		if c.attackTarget != "" && other.name == c.attackTarget {
			opponent = other
			break
		}
		d := rl.Vector3Distance(c.pos, other.pos)
		if c.cellSlot != 0 || other.cellSlot != 0 {
			if d > 16 {
				continue
			}
		} else if other.room != c.room {
			continue
		}
		if d < distance {
			opponent, distance = other, d
		}
	}
	if opponent == nil {
		if c.friendly {
			if c.cellSlot != 0 {
				dir := rl.Vector3Subtract(s.pos, c.pos)
				drop := -dir.Y
				dir.Y = 0
				if rl.Vector3Length(dir) > 2 && c.chase(s, rl.Vector3Normalize(dir), dt, drop) {
					return c.foe().move
				}
			}
			return "Idle00"
		}
		return m.fightPlayer(s, c, dt, visible)
	}
	windup := c.attackWindup
	clip := c.stepEnemy(s, opponent.pos, sentry || c.canTarget(s.level, opponent.pos), dt, opponent.bodyBoxes, func(damage int, part contactBox) {
		if !opponent.immortal {
			before := opponent.enemyHP
			opponent.enemyHP = max(0, opponent.enemyHP-damage)
			if opponent.practiceHit.update(before-opponent.enemyHP, 0) {
				s.level.combatFX.damage.record(part.center, before-opponent.enemyHP)
				s.emitContact(contactFlash{point: part.center, part: part})
			}
		}
	})
	if !c.friendly && windup > 0 && c.attackWindup == 0 && !c.blockedMissile() {
		s.strikeBlessings(rl.Vector3Add(c.pos, up), c.danger)
	}
	if opponent.enemyHP == 0 {
		opponent.clip, opponent.time = "Die", 0
		m.cellLight(opponent, opponent.pos, true)
		if !opponent.friendly {
			m.kills++
			if m.party != nil && c.cellSlot != 0 {
				m.party.seats[c.cellOwner].kills++
			}
		}
	}
	return clip
}

func (m *waveRun) draw(dt float32, lights *sceneLights, camera rl.Camera3D, sight actorSight) {
	m.chargers.draw(&m.chargers.pickupProgress, dt, &sight.volume)
	m.heals.drawVials(&m.heals.pickupProgress, dt, &sight.volume)
	var reliefRange float32
	if lights != nil && lights.materialMode == 2 {
		reliefRange = reliefRangeSquared(camera)
		defer lights.applyMaterialMode(lights.activeMaterialMode)
	}
	if p := m.party; p != nil {
		for i := 1; i < len(p.seats); i++ {
			b := p.seats[i].body
			b.drawPartner(p.seats[0].body, lights, camera, reliefRange, partyColor(i), sight)
		}
	}
	for _, skin := range m.skins {
		skin.sampled = false
	}
	count := len(m.enemies)
	if m.crowd != nil {
		defer m.crowd.drawShared(m, lights)
		count = len(m.crowd.full)
	}
	for i := range count {
		if m.crowd != nil {
			i = m.crowd.full[i]
		}
		c := &m.enemies[i]
		if m.battle != nil && i < len(m.battle.players)-1 {
			m.battle.drawPlayer(i+1, lights, camera, reliefRange, sight)
			continue
		}
		if m.crowd == nil {
			foe := c.foe()
			if sight.volume.outside(c.pos, max(fighterRadius, 3*foe.height, 4*foe.radius)) {
				continue
			}
		}
		skin := m.skins[c.class]
		motion := skin.motion
		if motion.play.Name() != c.clip {
			motion.play.Select(c.clip)
		}
		if c.enemyHP == 0 && c.time >= motion.play.LastFrameTime() {
			continue
		}
		motion.time = c.time
		if c.heldLeft > 0 {
			motion.time = min(motion.time, motion.play.LastFrameTime())
		}
		clip := motion.play.Name()
		if !skin.sampled || skin.sampledClip != clip || skin.sampledTime != motion.time {
			motion.sample(skin.model)
			skin.sampled, skin.sampledClip, skin.sampledTime = true, clip, motion.time
		}
		if reliefRange > 0 {
			lights.fitReliefWithin(camera.Position, c.pos, reliefRange)
		}
		faded := sight.reach > 0 && sight.begin(lights, c.movementBody())
		drawBM(skin.model, c.pos, up, c.facing, rl.NewVector3(1, 1, 1), c.tint)
		if faded {
			lights.scalar(lights.cameraFade, 0)
		}
		if c.friendly && c.enemyHP > 0 {
			rl.DrawCircle3D(rl.Vector3Add(c.pos, rl.NewVector3(0, .04, 0)), c.foe().radius, rl.NewVector3(1, 0, 0), 90, rl.SkyBlue)
		} else if c.cellSlot != 0 && c.enemyHP > 0 {
			rl.DrawCircle3D(rl.Vector3Add(c.pos, rl.NewVector3(0, .04, 0)), c.foe().radius, rl.NewVector3(1, 0, 0), 90, rl.NewColor(242, 103, 71, 255))
		}
		if !c.friendly && c.chaos > 0 && c.enemyHP > 0 {
			rl.DrawCircle3D(rl.Vector3Add(c.pos, rl.NewVector3(0, .06, 0)), c.foe().radius+.15, rl.NewVector3(1, 0, 0), 90, rl.Blue)
		}
		if !c.friendly && c.marked && c.enemyHP > 0 {
			rl.DrawCircle3D(rl.Vector3Add(c.pos, rl.NewVector3(0, c.foe().height+.25, 0)), .4, rl.NewVector3(1, 0, 0), 90, rl.Yellow)
		}
	}
}

func (m *waveRun) hud(s *scene, width, height int32) {
	if m.tutorial != nil {
		m.tutorialHUD(s, width, height)
		return
	}
	if f := m.formation; f != nil {
		hudChip("Grupo de "+f.target.foe.name+"    ·    F3  Clase    ·    Q  Arma    ·    Z  Movimientos   ·   9  Repetición", 20, 73, 16, gold)
		f.drawScores(width, m.enemies)
		return
	}
	if !m.finished && len(m.data.Cells) > 0 {
		// Names, costs, capacity and companion health are available in the bag.
		// Between the arcs leave only the slots, current CP and readiness.
		cx := width / 2
		y := height - 49
		cp := fmt.Sprintf("%d CP", m.cp)
		hudInscription(cp, cx-textWidth(cp, 15)/2, y-22, 15, gold)
		for i, cell := range m.data.Cells {
			x := cx + int32(2*i+1-len(m.data.Cells))*cellSlotPitch/2
			live := m.activeCell(i + 1)
			ready := m.cp >= cell.SummonCP || live != nil
			s.hudArt.drawCell(cell.Class, rl.NewRectangle(float32(x-cellSlotSize/2), float32(y), cellSlotSize, cellSlotSize), ready)
			if live != nil {
				hudMeter(x-cellSlotSize/2+2, y+cellSlotSize, cellSlotSize-4, 2, live.enemyHP, live.foe().hp, rl.DarkBlue, rl.SkyBlue)
				if m.distantAlly(live, s.pos) {
					hudInscription("!", x-cellSlotSize/2+2, y, 16, gold)
				}
			}
			if prompts.row == 0 {
				hudInscription(fmt.Sprint(i+1), x+8, y+19, 13, ink)
			}
		}
	}
	if m.battle != nil {
		m.battle.hud(s, width, height)
		return
	}
	sec := max(0, m.data.Limit-int(m.elapsed))
	_, title := s.level.campaignTitle()
	if title == "" {
		title = m.data.Name
	}
	score := fmt.Sprintf("%d/%d", m.kills, m.data.Goal)
	if m.data.Mode != "butchery" {
		score = fmt.Sprint(m.kills)
	}
	const x int32 = 22
	y := int32(14)
	if s.showHitboxes || s.noclip != nil {
		y = 78
	}
	heading := fmt.Sprintf("%02d   /   %s", m.data.ID, title)
	hudInscription(heading, x, y, 18, ink)
	hudInscription(fmt.Sprintf("%d:%02d", sec/60, sec%60), x+textWidth(heading, 18)+16, y+2, 16, gold)
	hudInscription(fmt.Sprintf("Bajas %s   ·   Oleada %d   ·   Rivales %d", score, m.wave, m.live()), x, y+25, 13, hudMetal)
	if !m.finished && m.target >= 0 && m.enemies[m.target].enemyHP > 0 {
		c := &m.enemies[m.target]
		right := width - 22
		name := fmt.Sprintf("%s   Nv. %d", c.foe().name, c.level)
		hudInscription(name, right-textWidth(name, 16), y+24, 16, ink)
		vitals := fmt.Sprintf("%d HP", c.enemyHP)
		if dy := c.pos.Y - s.pos.Y; dy < -8 {
			vitals += fmt.Sprintf("   ↓ %.0f m", -dy)
		}
		if prompts.row == 0 {
			vitals += "   ·   T: cambiar"
		}
		hudInscription(vitals, right-textWidth(vitals, 13), y+46, 13, hudAmber)
	}
	label := fmt.Sprintf("Objetivo: consigue al menos %d bajas", m.data.Ranks[len(m.data.Ranks)-1].Value)
	if m.data.TimeAttack {
		label = "Avanza por la puerta abierta"
		if _, ok := s.locateMarker(); ok {
			label = "Pisa la marca dorada del suelo"
		}
		if guide := s.springRoute(); guide != nil && len(guide.path) > 0 {
			label = "Sigue la ruta del radar hasta la salida"
			if guide.target >= 0 {
				label = "Derrota al " + m.enemies[guide.target].foe().name + " marcado para abrir el camino"
			}
		}
		if m.data.ID == 9 {
			label = "Ayuda a tus aliados a despejar el campo de batalla"
		}
	}
	if m.data.Mode == "guard" {
		label = "Protege a los aliados marcados hasta el final"
	}
	if m.data.Mode == "survival" {
		label = "Sobrevive a las oleadas"
	}
	if m.finished {
		label = "Etapa perdida"
		if m.reward.Class != "" {
			label = fmt.Sprintf("¡Victoria! Rango %s   %.1f s   +%d oro   +%d EXP", m.reward.Class, m.elapsed, m.reward.Gold, m.reward.Exp)
		}
		if m.saveError != nil {
			label += "   (sin guardar)"
		}
	} else if clue := s.lumanRoute(); clue.text != "" {
		label = clue.text
	} else if m.target < 0 || m.linkedRooms() {
		if w, ok := s.routePortal(); ok {
			label = "Entra en el portal marcado en verde en el minimapa"
			if w.Origin[1] > s.pos.Y+1.8 {
				label = "Salta al portal elevado marcado en verde"
			}
		}
	}
	y += 45
	hudInscription(label, x, y, 15, ink)
	y += 25
	if m.finished {
		hudInscription("N / Y: etapas     F10 + Intro: repetir     F2: volver", x+4, y, 14, gold)
		return
	}
	if m.elapsed < m.messageUntil {
		// Keep instructions clear of the radar and any protected allies.
		lines := consoleReplyLines(m.message, func(line string) bool { return textWidth(line, 15) <= min(640, width-215) })
		for _, line := range lines {
			hudInscription(line, x+4, y, 15, ink)
			y += 21
		}
	}
	if s.mineExitRise() > 0 {
		hudInscription("Salta y avanza hacia el borde para salir del pozo", x+4, y, 15, gold)
	} else if m.data.Mode == "guard" {
		var health []string
		for _, c := range m.enemies {
			if slices.Contains(m.data.Protected, c.name) {
				health = append(health, fmt.Sprintf("%s: %d/%d", c.foe().name, c.enemyHP, c.foe().hp))
			}
		}
		hudInscription(strings.Join(health, "   |   "), x+4, y, 15, rl.SkyBlue)
	} else if _, hint := s.springExit(); m.elapsed >= m.messageUntil && hint != "" {
		hudInscription(hint, x+4, y, 15, ink)
	} else if m.elapsed >= m.messageUntil && m.data.ID == 11 {
		hint := "Derrota al Blazer de la cima"
		if marker, ok := s.locateMarker(); ok {
			if marker.Target == "start_position" {
				hint = "Regresa a la marca de la planta baja"
			} else {
				hint = "Sube por las plataformas hasta la puerta más alta"
			}
		}
		hudInscription(hint, x+4, y, 15, ink)
	}
}

func (m *waveRun) holySpring() bool {
	return m.data != nil && strings.HasSuffix(m.data.Map, "/stageg.wld")
}

// In Holy Spring many "open door" events move puzzle blocks simultaneously.
// Mark the passage out of the current maze rather than the last block moved.
func (s *scene) springExit() (rl.Vector3, string) {
	m := s.level.waves
	if m.finished || !m.holySpring() || m.armed["switch:room6_s1"] {
		return rl.Vector3{}, ""
	}
	if s.pos.Y < -50 {
		if m.data.ID == 26 || m.armed["switch:room1-reenter"] || m.armed["switch:room6-enter"] {
			if warp, ok := s.routePortal(); ok {
				return worldPoint(warp.Origin), "Baja de la plataforma del manantial y entra en el portal"
			}
		}
		return rl.Vector3{}, ""
	}
	for _, door := range s.level.doors {
		if !door.open {
			continue
		}
		if door.id == "end_door" && s.pos.Y < -35 {
			return rl.NewVector3(66, -64, -91), "Cruza la puerta y baja al manantial"
		}
		if door.id != "stair01" {
			continue
		}
		switch {
		case s.pos.Z > 100 && s.pos.Y >= 18:
			return rl.NewVector3(0, 26, 105), "Salta por la escalera y déjate caer por el pozo"
		case m.data.Mode == "butchery":
			return rl.Vector3{}, ""
		case s.pos.Z > 1 && s.pos.Y >= -.5:
			if (m.data.ID == 36 || m.data.ID == 41) && !m.armed["switch:room3-enter"] {
				return rl.Vector3{}, ""
			}
			return rl.NewVector3(-48, 0, 4), "Busca el pozo en la esquina del primer laberinto"
		case s.pos.X < 8 && s.pos.Y < -.5:
			if (m.data.ID == 36 || m.data.ID == 41) && !m.armed["switch:room4-enter"] {
				return rl.Vector3{}, ""
			}
			return rl.NewVector3(0, -31, -91), "Busca la rampa que baja a la sala de bloques"
		}
	}
	return rl.Vector3{}, ""
}

// In Caloff the closed lift door is 6–7 m below the landing. Falling back
// onto it after the switch has cut power would trap the player. Only boost
// a jump from this upper recess. The locked pad at the bottom must still
// require the guardian, and an active lift owns the ascent itself.
func (s *scene) mineExitRise() float32 {
	g := s.level
	if g == nil || g.waves == nil || !g.waves.liftDisabled || s.jumping {
		return 0
	}
	for _, shaft := range g.rooms["magic square"] {
		rise := shaft.Max[1] - s.pos.Y
		if rise > jumpSpeed*jumpSpeed/(2*gravity) && rise < 8 && shaft.Contains([3]float32{s.pos.X, s.pos.Y + .8, s.pos.Z}) && !g.poweredShaft(shaft) {
			return rise
		}
	}
	return 0
}

func (g *geometry) inRoom(name string, pos rl.Vector3) bool {
	for _, room := range g.rooms[name] {
		if room.Contains([3]float32{pos.X, pos.Y + .8, pos.Z}) {
			return true
		}
	}
	return false
}

// Highlight a recovery pad below the bridge, or a portal whose exit is
// inside the next room required by the mission script.
func (s *scene) routePortal() (rkassets.WorldTeleport, bool) {
	m := s.level.waves
	if m == nil || m.data == nil || m.finished || m.battle != nil {
		return rkassets.WorldTeleport{}, false
	}
	if clue := s.lumanRoute(); clue.text != "" {
		return clue.pad, clue.guard == nil
	}
	// Zadro has two same-room portals that lead to the overlooking
	// platforms. On the main floor, finish local objectives first and
	// then show a link to a pending room. Below the floor keep the
	// recovery pad, as on the Luman bridge.
	if m.linkedRooms() && s.pos.Y > -3 {
		return s.linkedPortal()
	}
	if pad, ok := s.level.recoveryPortal(s.pos); ok {
		return pad, true
	}
	if m.data.ID > 11 {
		// A room can have several entrances (Thora opens one in each
		// cleared room). Exclude recovery pads already inside the target.
		best := float32(math.MaxFloat32)
		var entrance rkassets.WorldTeleport
		for _, p := range m.pending {
			e := m.data.Events[p.key]
			if p.triggered || m.occupied[p.key] || e.Action != "entered" {
				continue
			}
			for _, room := range e.Subjects {
				for _, w := range s.level.teleports {
					d := rl.Vector3DistanceSqr(s.pos, worldPoint(w.Origin))
					if d < best && s.level.inRoom(room, worldPoint(w.Destination)) && !s.level.inRoom(room, worldPoint(w.Origin)) {
						best, entrance = d, w
					}
				}
			}
		}
		if best < math.MaxFloat32 {
			return entrance, true
		}
		// Some portals lead to a floor marker rather than an entrance
		// switch. In Thora several such rooms are armed at once.
		if marker, ok := s.locateMarker(); ok {
			room, _, _ := strings.Cut(marker.Target, "_")
			if !s.level.inRoom(room, s.pos) {
				best := float32(1e30)
				var next rkassets.WorldTeleport
				for _, w := range s.level.teleports {
					origin := worldPoint(w.Origin)
					d := rl.Vector3Distance(s.pos, origin)
					if d >= best || !s.level.inRoom(room, worldPoint(w.Destination)) || s.level.inRoom(room, origin) {
						continue
					}
					for name := range s.level.rooms {
						if s.level.inRoom(name, origin) && s.level.inRoom(name, s.pos) {
							best, next = d, w
							break
						}
					}
				}
				if best < 1e30 {
					return next, true
				}
			}
		}
		// Thora and Luman can have populated rooms behind solid doors.
		// Luman creates the return pads when the marked enemies die.
		if (strings.HasSuffix(m.data.Map, "/stageb.wld") || strings.HasSuffix(m.data.Map, "/stagee.wld")) && m.target >= 0 {
			liveRooms := map[string]bool{}
			for _, c := range m.enemies {
				if c.friendly || c.enemyHP <= 0 {
					continue
				}
				liveRooms[c.room] = true
			}
			local := false
			for room := range liveRooms {
				if s.level.inRoom(room, s.pos) {
					local = true
					break
				}
			}
			if !local {
				best := float32(30)
				var next rkassets.WorldTeleport
				for _, w := range s.level.teleports {
					d := rl.Vector3Distance(s.pos, worldPoint(w.Origin))
					if d >= best {
						continue
					}
					for room := range liveRooms {
						if s.level.inRoom(room, worldPoint(w.Destination)) {
							best, next = d, w
							break
						}
					}
				}
				if best < 30 {
					return next, true
				}
			}
		}
	}
	for _, w := range s.level.teleports {
		if rl.Vector3Distance(s.pos, worldPoint(w.Origin)) >= 85 {
			continue
		}
		if s.pos.Y < w.Destination[1]-3 {
			return w, true
		}
		for _, p := range m.pending {
			e := m.data.Events[p.key]
			if !p.triggered && !m.occupied[p.key] && e.Action == "entered" && s.level.inRoom(e.Target, worldPoint(w.Destination)) {
				return w, true
			}
		}
	}
	return rkassets.WorldTeleport{}, false
}

func (s *scene) locateMarker() (rkassets.StageEvent, bool) {
	m := s.level.waves
	var best rkassets.StageEvent
	bestLocal, distance := false, float32(1e30)
	for _, p := range m.pending {
		e := m.data.Events[p.key]
		if e.Action == "locate" && !p.triggered && (m.tutorial == nil || !m.tutorial.completed[p.key]) {
			room, _, _ := strings.Cut(e.Target, "_")
			local := s.level.inRoom(room, s.pos)
			d := rl.Vector3DistanceSqr(s.pos, worldPoint(e.Position))
			if local && !bestLocal || local == bestLocal && d < distance {
				best, bestLocal, distance = e, local, d
			}
		}
	}
	return best, best.Action != ""
}

// A projectile may arrive after the caster has switched weapons or
// returned from Chaos. Match the damage event to the source of the hit.
func damageClip(move movementState, spell mageSpell) string {
	if spell == fireBall {
		return "range_shoot_r"
	}
	if spell != noSpell {
		return "range_shoot"
	}
	if isCombo(move) {
		return strings.ToLower(comboClip(move))
	}
	switch move {
	case riseAttack:
		return "swing_rising"
	case projection, thrust:
		return "stab"
	case thrustRight:
		return "stab_r"
	case phoenix, guardSpecial:
		return "swing_invincible"
	case fallingStars, castingFireBall:
		return "range_shoot_r"
	case jumpStrike:
		return "swing_jumping"
	case attacking:
		return "range_shoot"
	case airThrow:
		return "range_shoot_jumping"
	case runningThrow:
		return "range_shoot_run"
	case frontGrip:
		return "holdfront"
	case backGrip:
		return "holdback"
	case chargedStrike:
		return "swing_shoot"
	}
	return ""
}

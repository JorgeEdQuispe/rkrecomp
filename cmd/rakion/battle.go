package main

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const (
	teamBattle   = "teamdeath"
	soloBattle   = "deathmatch"
	leaderBattle = "boss"
	golemBattle  = "golem"

	goldenSeconds  = 90
	respawnSeconds = 3
)

type battlePlayer struct {
	body                    *scene
	team                    int
	name                    string
	base                    rkassets.BattlePoint
	foe                     opponent
	brain                   battleBrain
	kills, deaths, damage   int
	revive, shield          float32
	burnAfter, staggerAfter float32
	chaosUnavailable        bool
	cellCasts               int
	nextCell                float32
	halfCP, cellKills       int
	objectiveDamage, goalXP int
}

type arenaBattle struct {
	guests     []*splitArena // J2..J4 in local screen order
	keyboard   int
	devices    [4]int32
	order      battleOrder
	series     battleSeries
	totalsView bool
	saved      bool
	receipts   localReceipts
	saveError  error
	cells      []rkassets.StageSpawn
	lineup     botLineup
	guide      arenaGuide
	arena      int
	mode       string
	field      *waveRun
	route      *arenaPath
	players    []battlePlayer
	human      stageCreature
	target     int
	score      [2]int
	soloLeader int // first seat to reach the leading kill count
	// In Golem War, three NPCs follow the player bodies in the field.
	// One neutral body presents a different health pool to each team.
	gold           int
	masters        [2]int
	goldHP         [2]int
	carrier        int
	openMasters    bool
	masterKill     bool
	expires        float32
	watching       int
	winner         int // team number, or individual seat in solo. -1 is a draw.
	reason, notice string
	until          float32
}

func (s *scene) startConfiguredBattle(arena int, mode string, count int, lineup botLineup) error {
	return s.startBattleRound(arena, mode, count, lineup, battleSeries{total: 1})
}

func (s *scene) startBattleRound(arena int, mode string, count int, lineup botLineup, series battleSeries) error {
	if series.total < 1 || series.total > maxArenaRounds || series.played < 0 || series.played >= series.total {
		return fmt.Errorf("serie de arena inválida")
	}
	if s.level == nil || s.actor == nil || s.actor.class == nil || s.actor.motion == nil || arena < 0 || arena >= len(arenas) {
		return fmt.Errorf("la batalla requiere un héroe y una arena de la v292")
	}
	f, p, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return err
	}
	defer f.Close()
	maps, err := p.ReadBattles()
	if err != nil {
		return err
	}
	meta := maps[strings.ToLower(arenas[arena])]
	if !slices.Contains(meta.Modes, mode) {
		return fmt.Errorf("modalidad no disponible en %s", arenas[arena])
	}
	if count > len(lineup) || count < meta.Minimum || count > meta.Maximum || mode != soloBattle && count%2 != 0 {
		return fmt.Errorf("cantidad de jugadores inválida")
	}
	seats := lineup.guests(count)
	if len(seats) > 3 {
		return fmt.Errorf("se admiten hasta cuatro jugadores locales")
	}
	for _, seat := range seats {
		if !s.players.available(lineup[seat].profile, lineup.usedProfiles(count, seat)) {
			return fmt.Errorf("elige perfiles distintos para cada puesto local")
		}
	}
	stage := &rkassets.WaveStage{ID: meta.ID, Name: meta.Name, Map: meta.World, Mode: mode, Limit: meta.Limit}
	team := s.cellTeam
	if !team.Valid() {
		team = rkassets.DefaultCellTeam()
	}
	roster, err := p.ReadCellRoster()
	if err != nil {
		return err
	}
	for j, k := range team {
		for _, cell := range roster {
			if cell.Class == k {
				stage.Cells[j] = cell
				break
			}
		}
	}
	s.loading.begin(battleBrief(arenas[arena], mode, count, series))
	defer s.loading.end()
	err = s.loadScene(s.level.levelPack, true, arenas[arena], func(g *geometry) error {
		m := &waveRun{data: stage, target: -1, skins: map[string]*creatureSkin{}}
		g.waves = m
		match := &arenaBattle{series: series, lineup: lineup, cells: roster, field: m, arena: arena, mode: mode, players: make([]battlePlayer, count), gold: -1, carrier: -1, winner: -1}
		m.battle = match
		return match.prepare(s, g)
	})
	if err == nil {
		s.arenaIndex = arena
		s.actor.equip(0)
		s.showHitboxes = false
		s.guarding = false
	}
	return err
}

func (a *arenaBattle) prepare(s *scene, g *geometry) error {
	m, n := a.field, len(a.players)
	a.route = buildArenaPath(g)
	sites := &g.sites
	if a.mode == soloBattle {
		if len(sites.Solo) < n {
			return fmt.Errorf("faltan puntos individuales en %s", g.name)
		}
		a.target = 5
	} else if len(sites.Blue) < n/2 || len(sites.Red) < n/2 {
		return fmt.Errorf("faltan puntos de equipo en %s", g.name)
	}
	if a.mode == teamBattle {
		a.target = 10
	}
	for _, seat := range a.lineup.guests(n) {
		a.guests = append(a.guests, &splitArena{seat: seat, watching: seat})
	}
	a.keyboard, a.devices = 1, [4]int32{-1, -1, -1, -1}
	modelFile, models, err := openPack(s.actor.actorPack)
	if err != nil {
		return err
	}
	defer modelFile.Close()
	models = models.WithAnimationCache()
	m.enemies = make([]stageCreature, n-1, n+12)
	for i := range a.players {
		p := &a.players[i]
		p.team = i % 2
		if a.mode == soloBattle {
			p.team = i
			p.base = sites.Solo[(i*len(sites.Solo)/n+a.series.played)%len(sites.Solo)]
		} else {
			line := a.startLine(sites, p.team)
			slot := (i/2 + a.series.played/2) % (n / 2)
			j := slot * len(line) / (n / 2)
			if g.name == "EightArenas" {
				j = slot
			}
			p.base = line[j]
		}
		floor := g.hit(rl.Vector3Add(worldPoint(p.base.Position), up), down)
		if !floor.Hit || floor.Distance > 3 {
			return fmt.Errorf("punto sin suelo en %s", g.name)
		}
		p.base.Position = [3]float32{floor.Point.X, floor.Point.Y, floor.Point.Z}
		if i == 0 {
			p.body = s
			p.name = "Tú"
			if len(a.guests) > 0 {
				p.name = "J1"
			}
			m.data.Start, m.data.Heading = p.base.Position, p.base.Heading
			g.duel.startVitals(s.actor.class)
			m.addCP(800, s.actor.class)
		} else {
			// Borrow the immutable collision structures. Each actor owns
			// its animation, weapons, contacts, guard and recovery clocks.
			level := &geometry{name: g.name, bounds: g.bounds, staticCollision: g.staticCollision, floorSounds: g.floorSounds, collisionMeshes: g.collisionMeshes, probeCells: g.probeCells, cliffSurfaces: g.cliffSurfaces, lavaPool: g.lavaPool, crystals: g.crystals, teleports: g.teleports, sites: g.sites}
			level.waves = &waveRun{data: m.data, battle: a, seat: i, target: -1}
			p.body = &scene{level: level, onFloor: true, mouseLook: true, controls: modern, shader: s.shader}
			c := a.rosterClass(s.classIndex(), i)
			number := 0
			if a.lineup[i].guest {
				number = a.lineup[i].profile
			}
			if err := s.loadSeat(models, p.body, number, c); err != nil {
				return err
			}
			p.name = fmt.Sprintf("%s %d", classes[c].label, i)
			p.reset(p.base)
			if a.lineup[i].guest {
				p.name = fmt.Sprintf("J%d   %s", a.number(i), classes[c].label)
				b := p.body
				b.level.cameraBlockers = g.cameraBlockers
				b.radius, b.mapName, b.controls, b.fieldOfView = 5, arenas[a.arena], s.controls, s.fieldOfView
				b.leftShoulder, b.hudArt = s.leftShoulder, s.hudArt
				b.filter, b.smoothModels, b.classicLight = s.filter, s.smoothModels, s.classicLight
			}
			level.waves.addCP(800, p.body.actor.class)
		}
		if a.series.played > 0 {
			w := g.waves
			if i != 0 {
				w = p.body.level.waves
			}
			w.cp = a.series.scores[i].cp
			w.restoreArenaBeads(a.series.scores[i].chaos)
		}
		s.loading.mark(1, i+1, n)
		hero := p.body.actor.class
		p.foe = opponent{character: true, name: p.name, hp: hero.maxHealth() + hero.stats.armor, radius: .32, height: 1.8}
		p.shield = 1
		if i != 0 {
			a.syncPlayer(i)
		}
	}
	if a.mode == golemBattle {
		if sites.Gold == nil || sites.BlueMaster == nil || sites.RedMaster == nil {
			return fmt.Errorf("faltan puntos de gólem en %s", g.name)
		}
		if err := m.loadSkin(g, s.shader, "golem"); err != nil {
			return err
		}
		a.gold = n - 1
		a.masters = [2]int{n, n + 1}
		a.addGolem(sites.Gold, "Gólem dorado", 220, rl.NewColor(255, 209, 97, 255))
		a.addGolem(sites.BlueMaster, "Maestro azul", 260, rl.NewColor(130, 193, 255, 255))
		a.addGolem(sites.RedMaster, "Maestro rojo", 260, rl.NewColor(255, 132, 105, 255))
		a.restoreGold()
	}
	return nil
}

// Alternate sides in successive rounds so both teams get the same terrain.
// Golem teams must always start at their own master.
func (a *arenaBattle) startLine(sites *rkassets.BattleSites, team int) []rkassets.BattlePoint {
	if a.mode != golemBattle {
		team ^= a.series.played % 2
	}
	if team == 1 {
		return sites.Red
	}
	return sites.Blue
}

// Rotate the opposing class with the arena. From two per side onwards
// use the same selection on each side, in a different starting order.
func (a *arenaBattle) rosterClass(hero, seat int) int {
	return a.lineup.class(a.arena, a.mode, len(a.players), hero, seat)
}

func (slots botLineup) class(arena int, mode string, n, hero, seat int) int {
	if seat == 0 {
		return hero
	}
	if c := slots[seat].classNumber; c > 0 && c <= len(classes) {
		return c - 1
	}
	stride := 1 + arena%(len(classes)-1)
	if mode == soloBattle || n == 2 {
		return (hero + stride*seat) % len(classes)
	}
	slot := (seat/2 + seat%2) % (n / 2)
	return (hero + stride*slot) % len(classes)
}

func (a *arenaBattle) close() {
	for i := 1; i < len(a.players); i++ {
		if b := a.players[i].body; b != nil {
			if model := b.level.blessingModel; model != nil && model.MeshCount > 0 {
				unloadTexturedModel(*model)
				b.level.blessingModel = nil
			}
			b.actor.unload()
			b.actor = nil
		}
	}
}

func (p *battlePlayer) reset(pt rkassets.BattlePoint) {
	b := p.body
	b.pos, b.facing = worldPoint(pt.Position), pt.Heading
	b.yaw, b.pitch = float64(b.facing)*math.Pi/180, restingPitch
	b.cameraFollowing, b.guarding, b.jumping = false, false, false
	b.verticalSpeed, b.stepOffset, b.jumpBuffer, b.ledgeGrace = 0, 0, 0, 0
	b.level.duel = encounter{}
	b.level.duel.startVitals(b.actor.class)
	b.level.cast = mageCast{}
	b.level.waves.chaosUntil = 0
	b.level.duel.cancelDraw()
	b.actor.equip(0)
	b.actor.motion.hasPoseYaw = false
	p.brain = battleBrain{}
	p.revive, p.burnAfter, p.staggerAfter = 0, 0, 0
}

func (a *arenaBattle) addGolem(site *rkassets.BattlePoint, name string, hp int, tint rl.Color) {
	m := a.field
	skin := m.skins["golem"]
	foe := skin.foe
	foe.hp, foe.damage = hp, 12
	i := len(m.enemies)
	d := encounter{stageFoe: &foe, enemyHP: hp, stationary: true, model: skin.model, motion: skin.motion, bodyClip: "Idle00", enemyWait: 1.5, pos: worldPoint(site.Position), facing: site.Heading}
	m.enemies = append(m.enemies, stageCreature{encounter: d, name: name, friendly: i == a.masters[0], class: "golem", clip: d.bodyClip, tint: tint})
}

func (a *arenaBattle) restoreGold() {
	g := &a.field.enemies[a.gold]
	g.enemyHP, g.attackWindup, g.enemyWait = g.foe().hp, 0, 1.5
	g.clip, g.bodyClip, g.time = "Idle00", "Idle00", 0
	g.reactionClip, g.knockedDown, g.stunLeft = "", false, 0
	a.goldHP = [2]int{g.enemyHP, g.enemyHP}
	a.carrier, a.expires = -1, 0
}

func (a *arenaBattle) announce(message string) {
	a.notice, a.until = message, a.field.elapsed+3
}

func (a *arenaBattle) finish(winner int, reason string) {
	if a.field.finished {
		return
	}
	a.winner, a.reason, a.field.finished = winner, reason, true
}

func bestScore(scores []int) int {
	best, value := -1, -1
	for i, n := range scores {
		if n > value {
			best, value = i, n
		} else if n == value {
			best = -1
		}
	}
	return best
}

func (a *arenaBattle) timeout() {
	var scores []int
	switch a.mode {
	case soloBattle:
		if a.players[a.soloLeader].kills > 0 {
			a.finish(a.soloLeader, "Tiempo agotado")
			return
		}
	case teamBattle:
		scores = a.score[:]
	case leaderBattle:
		for team := range 2 {
			p := &a.players[a.leader(team)]
			scores = append(scores, p.body.level.duel.playerHP)
		}
	case golemBattle:
		for _, i := range a.masters {
			scores = append(scores, a.field.enemies[i].enemyHP)
		}
	}
	a.finish(bestScore(scores), "Tiempo agotado")
}

func (a *arenaBattle) onKill(attacker, victim int) {
	p := &a.players[victim]
	p.deaths++
	p.body.level.setChaosTime(0)
	if attacker >= 0 && attacker != victim {
		p.spendDeathCP()
		p.body.level.waves.gainArenaChaos(1)
	}
	p.revive = a.field.elapsed + respawnSeconds
	if victim == a.carrier {
		a.restoreGold()
	}
	if attacker >= 0 && attacker != victim {
		k := &a.players[attacker]
		k.kills++
		if a.mode == soloBattle {
			if k.kills > a.players[a.soloLeader].kills {
				a.soloLeader = attacker
			}
		} else {
			a.score[k.team]++
		}
		a.announce(fmt.Sprintf("%s  /  %s", k.name, p.name))
		run := k.body.level.waves
		run.kills++
		k.creditHalf(p.body.actor.class.maxHealth())
		run.gainArenaChaos(2)
	} else if a.mode == teamBattle {
		a.score[1-p.team]++
	}
	switch a.mode {
	case teamBattle:
		if a.score[1-p.team] >= a.target {
			a.finish(1-p.team, "Meta de bajas alcanzada")
		}
	case soloBattle:
		if attacker >= 0 && a.players[attacker].kills >= a.target {
			a.finish(attacker, "Meta de bajas alcanzada")
		}
	case leaderBattle:
		if a.isLeader(victim) {
			a.finish(1-p.team, "Cayó el líder")
		}
	case golemBattle:
		p.revive = 0
		for i := range a.players {
			if a.players[i].team == p.team && a.players[i].body.level.duel.playerHP > 0 {
				return
			}
		}
		a.finish(1-p.team, "Equipo eliminado")
	}
}

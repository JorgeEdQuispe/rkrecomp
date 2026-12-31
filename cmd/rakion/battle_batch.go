package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Each fixture has a fresh world and no inherited rewards, CP or Chaos.
// A reversed start exchanges the bases without exchanging the CPU seats.
type cpuFixture struct {
	arena, mode, seats, rounds int
	reverse                    bool
	line                       botLineup
}

func cpuFixtures(maps map[string]rkassets.BattleMap, arena, preset string) ([]cpuFixture, error) {
	if preset == "" {
		preset = "arena"
	}
	if preset != "arena" && preset != "equipos" && preset != "duelos" && preset != "quintetos" {
		return nil, fmt.Errorf("elige arena, equipos, duelos o quintetos con -serie-cpu")
	}
	all := strings.EqualFold(arena, "todas")
	if !all {
		if _, err := arenaIndex(arena); err != nil {
			return nil, err
		}
	}
	var list []cpuFixture
	for i, name := range arenas {
		if !all && !strings.EqualFold(name, arena) {
			continue
		}
		meta := maps[strings.ToLower(name)]
		for j, mode := range battleChoices {
			if !slices.Contains(meta.Modes, mode.key) {
				continue
			}
			add := func(n, blue, red int) *cpuFixture {
				f := cpuFixture{arena: i, mode: j, seats: n, rounds: 1}
				f.line[0].classNumber = i%len(classes) + 1
				for seat := range n {
					f.line[seat].difficulty = [2]int{blue, red}[seat%2]
				}
				list = append(list, f)
				return &list[len(list)-1]
			}
			switch preset {
			case "arena":
				add(10, veteranBot, veteranBot)
			case "equipos":
				if mode.key == soloBattle {
					continue
				}
				for _, n := range []int{2, 4, 6, 8} {
					add(n, regularBot, regularBot)
				}
				// Swap the levels between colours with the same classes.
				// No cells in the level comparison: isolate fighter AI.
				for _, levels := range [][2]int{{veteranBot, trainingBot}, {trainingBot, veteranBot}} {
					f := add(10, levels[0], levels[1])
					for seat := 0; seat < 10; seat += 2 {
						class := f.line.class(i, mode.key, 10, i%len(classes), seat) + 1
						f.line[seat].classNumber, f.line[seat+1].classNumber = class, class
						f.line[seat].cell, f.line[seat+1].cell = -1, -1
					}
				}
			case "duelos", "quintetos":
				n, target := 2, leaderBattle
				if preset == "quintetos" {
					n, target = 10, teamBattle
				}
				if mode.key != target {
					continue
				}
				for first := range classes {
					for second := range classes {
						for _, reverse := range []bool{false, true} {
							f := add(n, veteranBot, veteranBot)
							f.reverse = reverse
							for seat := range n {
								f.line[seat].classNumber = [2]int{first, second}[seat%2] + 1
								f.line[seat].cell = -1
							}
						}
					}
				}
			}
		}
	}
	// Append the other two pairings after the original fixtures so codes
	// already copied from the report still open the same matches.
	if preset == "equipos" {
		base := list
		for _, level := range []int{veteranBot, trainingBot} {
			for _, f := range base {
				if f.seats != 10 {
					continue
				}
				for i := range f.seats {
					if f.line[i].difficulty == level {
						f.line[i].difficulty = regularBot
					}
				}
				list = append(list, f)
			}
		}
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no hay partidas de %s en %s", preset, arena)
	}
	return list, nil
}

func (f *cpuFixture) prepare(o *modeOptions) {
	o.arena, o.activity, o.seats = f.arena, len(arenaGames)+f.mode, f.seats
	o.editor = &lineupEditor{mode: f.mode, rounds: f.rounds, cpu: true, reverse: f.reverse, draft: f.line}
}

// The offline report uses the one-based IDs of the all-map series.
// Rebuild the lineup locally. Never interpret pasted paths or commands.
func (o *modeOptions) loadCPUReference(code string) error {
	f, err := o.cpuReference(code)
	if err == nil {
		f.prepare(o)
	}
	return err
}

func (o *modeOptions) cpuReference(code string) (cpuFixture, error) {
	code = strings.TrimPrefix(strings.TrimSpace(code), "#")
	if len(code) > 100 {
		return cpuFixture{}, fmt.Errorf("el código de CPU es demasiado largo")
	}
	if strings.HasPrefix(code, formationPrefix) {
		if f, ok := o.decodeFormation(code); ok {
			return f, nil
		}
		return cpuFixture{}, fmt.Errorf("la alineación está incompleta o no es compatible con este mapa")
	}
	preset, id, _ := strings.Cut(code, "-")
	n, err := strconv.Atoi(id)
	if err != nil || n < 1 || strings.TrimLeft(id, "0") != strconv.Itoa(n) || preset == "" {
		return cpuFixture{}, fmt.Errorf("usa el código de una partida, por ejemplo arena-1")
	}
	fixtures, err := cpuFixtures(o.battles, "todas", preset)
	if err != nil || n > len(fixtures) {
		return cpuFixture{}, fmt.Errorf("partida no disponible en las series de referencia")
	}
	return fixtures[n-1], nil
}

// A formation carries the map, mode, round count and active CPU seats.
// Only the first automatic class depends on the hero in the lobby. Keep
// the other automatic choices, especially the cell spending rule.
const formationPrefix = "cpu1-"
const formationSkills = "anv" // aprendiz, normal, veterano

func (o *modeOptions) cpuCode(hero int) string {
	e := o.editor
	f := cpuFixture{arena: o.arena, mode: e.mode, seats: o.seats, rounds: e.rounds, reverse: e.reverse, line: e.draft}
	return f.code(hero)
}

func (f cpuFixture) code(hero int) string {
	var code strings.Builder
	fmt.Fprintf(&code, "%s%s-%s-%d", formationPrefix, arenas[f.arena], battleChoices[f.mode].key, f.rounds)
	if f.reverse {
		code.WriteByte('r')
	}
	for i, slot := range f.line[:f.seats] {
		if i == 0 {
			slot.classNumber = f.line.exhibitionHero(hero) + 1
		}
		cell := strconv.Itoa(slot.cell)
		if slot.cell == -1 {
			cell = "x"
		}
		fmt.Fprintf(&code, "-%d%c%s", slot.classNumber, formationSkills[slot.difficulty-trainingBot], cell)
		if slot.lead {
			code.WriteByte('L')
		}
	}
	return code.String()
}

func (o *modeOptions) decodeFormation(code string) (cpuFixture, bool) {
	fields := strings.Split(strings.TrimPrefix(code, formationPrefix), "-")
	f := cpuFixture{seats: len(fields) - 3}
	if f.seats < 2 || f.seats > len(f.line) {
		return cpuFixture{}, false
	}
	index, err := arenaIndex(fields[0])
	key := fields[1]
	if err != nil || !slices.Contains(o.battles[strings.ToLower(arenas[index])].Modes, key) {
		return cpuFixture{}, false
	}
	f.arena = index
	f.mode = battleModeIndex(key)
	if f.mode < 0 || key != soloBattle && f.seats%2 != 0 {
		return cpuFixture{}, false
	}
	f.reverse = strings.HasSuffix(fields[2], "r")
	if f.reverse && key != teamBattle && key != leaderBattle {
		return cpuFixture{}, false
	}
	rounds := strings.TrimSuffix(fields[2], "r")
	f.rounds, err = strconv.Atoi(rounds)
	if err != nil || f.rounds < 1 || f.rounds > maxArenaRounds || strconv.Itoa(f.rounds) != rounds {
		return cpuFixture{}, false
	}
	var leaders [2]bool
	for i, field := range fields[3:] {
		slot := &f.line[i]
		if strings.HasSuffix(field, "L") {
			if key != leaderBattle || i < 2 || leaders[i%2] {
				return cpuFixture{}, false
			}
			slot.lead, leaders[i%2] = true, true
			field = strings.TrimSuffix(field, "L")
		}
		if len(field) < 3 || field[0] < '0' || int(field[0]-'0') > len(classes) || i == 0 && field[0] == '0' {
			return cpuFixture{}, false
		}
		slot.classNumber = int(field[0] - '0')
		slot.difficulty = strings.IndexByte(formationSkills, field[1]) + trainingBot
		if slot.difficulty < trainingBot {
			return cpuFixture{}, false
		}
		slot.cell = -1
		if value := field[2:]; value != "x" {
			slot.cell, err = strconv.Atoi(value)
			if err != nil || slot.cell < 0 || slot.cell > len(o.botCells) || strconv.Itoa(slot.cell) != value {
				return cpuFixture{}, false
			}
		}
	}
	return f, true
}

// A result copied from the viewer can go straight back into the editor.
// Only use the formation shared by all rows. Never import scores, CP or HP.
func (o *modeOptions) pasteCPU(text string) error {
	text = strings.TrimSpace(strings.TrimPrefix(text, "\uFEFF"))
	if !strings.HasPrefix(text, "Partida;") {
		return o.loadCPUReference(text)
	}
	invalid := fmt.Errorf("pega un código o CSV de CPU")
	// Even a full 21-round series of 10 bots fits well below this limit.
	if len(text) > 128<<10 {
		return invalid
	}
	in := csv.NewReader(strings.NewReader(text))
	in.Comma = ';'
	if header, err := in.Read(); err != nil || !slices.Equal(header, cpuColumns) {
		return invalid
	}
	var code string
	for {
		row, err := in.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return invalid
		}
		value := row[len(row)-1]
		if !strings.HasPrefix(value, formationPrefix) {
			return invalid
		}
		if code != "" && value != code {
			return fmt.Errorf("pega una sola formación")
		}
		code = value
	}
	if code == "" {
		return invalid
	}
	return o.loadCPUReference(code)
}

var cpuColumns = []string{
	"Partida", "Mapa", "Modo", "Salida", "Participantes", "Segundos", "Resultado", "Ganador",
	"Puesto", "Equipo", "Clase", "Nivel", "Bajas", "Muertes", "Asistencias", "Daño", "Daño al objetivo",
	"Invocaciones", "Criaturas abatidas", "Bendiciones", "Vida", "Armadura", "Marcador", "Ronda", "Formación",
}

func (a *arenaBattle) writeCPUScore(out io.Writer, number int) error {
	w := csv.NewWriter(out)
	w.Comma = ';'
	if number == 1 {
		if err := w.Write(cpuColumns); err != nil {
			return err
		}
	}
	team := func(t int) string {
		if t < 0 {
			return "Empate"
		}
		if a.mode == soloBattle {
			return fmt.Sprintf("Puesto %02d", t+1)
		}
		if t == 0 {
			return "Azul"
		}
		return "Rojo"
	}
	start := "Normal"
	if a.mode == soloBattle {
		start = "Individual"
	} else if a.reversedStart() {
		start = "Invertida"
	}
	seconds := strings.ReplaceAll(fmt.Sprintf("%.2f", a.field.elapsed), ".", ",")
	n := strconv.Itoa
	series := cpuFixture{
		arena: a.arena, mode: battleModeIndex(a.mode), seats: len(a.players),
		rounds: a.rounds(), reverse: a.series.reverse, line: a.lineup,
	}
	code := series.code(a.players[0].body.classIndex())
	for i := range a.players {
		p := &a.players[i]
		g := p.body.level
		score := p.kills
		if a.mode != soloBattle {
			score = a.score[p.team]
		}
		row := []string{
			n(number), arenas[a.arena], battleLabel(a.mode), start, n(len(a.players)), seconds, a.reason, team(a.winner),
			n(i + 1), team(p.team), p.body.actor.class.label, a.lineup[i].level(),
			n(p.kills), n(p.deaths), n(p.assists), n(p.damage), n(p.objectiveDamage),
			n(p.cellCasts), n(p.cellKills), n(g.blessings.casts), n(g.duel.playerHP), n(g.duel.playerArmor), n(score), n(a.roundNumber()), code,
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// The reversed leg of a reference matchup has the same map and rigs.
// Start a new series with fresh CP, Chaos, spawns and scores.
func (f *cpuFixture) start(host *scene, previous *battleExhibition) (*battleExhibition, error) {
	if previous != nil {
		s := previous.world
		a := s.level.waves.battle
		if f.arena == a.arena && battleChoices[f.mode].key == a.mode && f.seats == len(a.players) && f.line == a.lineup {
			series := battleSeries{cpu: true, total: f.rounds, reverse: f.reverse}
			if err := s.restartExhibition(a, series); err != nil {
				return previous, err
			}
			previous.resetView()
			return previous, nil
		}
		previous.close()
	}
	var o modeOptions
	f.prepare(&o)
	return o.startExhibition(host)
}

func (x *battleExhibition) simulateSeries(w io.Writer, n int, book *cpuBook) error {
	x.rate = len(exhibitionRates) - 1
	for round := range x.world.level.waves.battle.rounds() {
		if round > 0 {
			if err := x.world.restartRun(); err != nil {
				return err
			}
			x.resetView()
		}
		a := x.world.level.waves.battle
		if book != nil {
			a.trace = newCPUTrace(a)
		}
		if err := x.simulateRound(w, n+round); err != nil {
			return fmt.Errorf("ronda %d: %w", round+1, err)
		}
		if book != nil {
			if err := book.add(a, a.trace); err != nil {
				return err
			}
			a.trace = nil
		}
	}
	return nil
}

func (x *battleExhibition) simulateRound(w io.Writer, n int) error {
	m := x.world.level.waves
	for i := 0; i < 2*m.data.Limit && !m.finished; i++ {
		x.simulate(.2, nil)
		if i%30 == 0 {
			rl.PollInputEvents()
			if rl.WindowShouldClose() {
				return fmt.Errorf("simulación interrumpida")
			}
		}
	}
	if !m.finished {
		return fmt.Errorf("partida sin resolver")
	}
	return m.battle.writeCPUScore(w, n)
}

func runCPUSet(dir, arena, preset, path, page string) error {
	if path == "" && page == "" {
		return fmt.Errorf("indica un archivo nuevo con -simular-cpu resultados.csv o -recorrido-cpu mapa.html")
	}
	if err := validateInstall(dir); err != nil {
		return err
	}
	f, p, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		return err
	}
	maps, err := p.ReadBattles()
	if err != nil {
		f.Close()
		return err
	}
	var fixtures []cpuFixture
	if strings.Contains(preset, "-") {
		o := modeOptions{battles: maps}
		o.botCells, err = p.ReadCellRoster()
		if err == nil {
			var game cpuFixture
			game, err = o.cpuReference(preset)
			fixtures = []cpuFixture{game}
		}
	} else {
		fixtures, err = cpuFixtures(maps, arena, preset)
	}
	f.Close()
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.SetTraceLogLevel(rl.LogWarning)
	if err := openClientWindow(640, 400, rl.FlagWindowHidden|rl.FlagWindowAlwaysRun, "Rakion · Simulación CPU"); err != nil {
		return err
	}
	defer rl.CloseWindow()
	// The batch owns the graphics context and never presents a frame.
	// Keep the same meshes, collision order and base texture validation.
	previous := localTextures
	localTextures = textureLibrary{baseOnly: true}
	defer func() { localTextures = previous }()
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(shader)
	host := scene{shader: shader, smc: standardMage}
	if err := host.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		return err
	}
	defer host.level.unload()
	if err := host.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		return err
	}
	defer host.actor.unload()
	// Reserve the HTML destination before running a long series. Never
	// present an incomplete recording as a playable file on cancellation.
	var book *cpuBook
	var html *os.File
	if page != "" {
		html, err = os.OpenFile(page, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		reserved, err := html.Stat()
		if err != nil {
			html.Close()
			return err
		}
		defer func() {
			if html != nil {
				html.Close()
				// The user may have replaced the file during a long batch.
				if current, err := os.Lstat(page); err == nil && os.SameFile(reserved, current) {
					os.Remove(page)
				}
			}
		}()
		book = &cpuBook{}
	}
	var out io.Writer = io.Discard
	var csvFile *os.File
	if path != "" {
		csvFile, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer csvFile.Close()
		out = csvFile
	}
	total := 0
	for i := range fixtures {
		total += fixtures[i].rounds
	}
	var x *battleExhibition
	defer func() { x.close() }()
	played := 0
	for i := range fixtures {
		game := &fixtures[i]
		x, err = game.start(&host, x)
		if err == nil {
			err = x.simulateSeries(out, played+1, book)
		}
		if err != nil {
			return fmt.Errorf("partida %d en %s: %w", i+1, arenas[game.arena], err)
		}
		played += game.rounds
		fmt.Printf("%d/%d   %s   %s   %d CPU\n", played, total, arenas[game.arena], battleChoices[game.mode].label, game.seats)
	}
	if csvFile != nil {
		if err := csvFile.Sync(); err != nil {
			return err
		}
	}
	if book != nil {
		if err := book.write(html); err != nil {
			return err
		}
		if err := html.Close(); err != nil {
			return err
		}
		html = nil
	}
	return nil
}

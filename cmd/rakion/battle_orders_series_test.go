package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A local match with automated input for J1. Orders only apply to the
// other four blue slots. Spectator mode would ignore them.
type orderFixture struct {
	name, mode, order string
	shift             int
	archers           bool
}

func (f orderFixture) play(t *testing.T, s *scene, number int, book *cpuBook) []string {
	t.Helper()
	index, err := arenaIndex(f.name)
	if err != nil {
		t.Fatal(err)
	}
	first := (index + f.shift) % len(classes)
	if s.classIndex() != first {
		s.smc = classes[first].body()
		if err := s.load(s.actor.actorPack, false); err != nil {
			t.Fatal(err)
		}
	}
	var line botLineup
	for seat := range line {
		class := (seat/2+first)%len(classes) + 1
		if f.archers && seat%2 == 1 {
			class = 4
		}
		line[seat] = botSlot{classNumber: class, difficulty: veteranBot, cell: -1}
	}
	if f.mode == leaderBattle {
		line.toggleLeader(4)
		line.toggleLeader(5)
	}
	if err := s.startConfiguredBattle(index, f.mode, len(line), line); err != nil {
		t.Fatal(f, err)
	}
	s.controls, s.mouseLook = classic, true
	m := s.level.waves
	a := m.battle
	if !a.canOrder() || a.order != orderFree {
		t.Fatal("stale or unavailable orders", f)
	}
	if book != nil {
		// Match the numbered slots in the viewer, including the host.
		for i := range a.players {
			p := &a.players[i]
			p.name = fmt.Sprintf("%s %02d", p.body.actor.class.label, i+1)
			a.syncPlayer(i)
		}
		a.trace = newCPUTrace(a)
	}
	const hz = 60
	const interval = hz * 3
	var orders []cpuOrder
	command := f.order
	calls, swaps := 0, 0
	for tick := 0; tick < (m.data.Limit+2)*hz && !m.finished; tick++ {
		if tick == 0 || f.order == "alternar" && tick%interval == 0 {
			text := f.order
			if f.order == "alternar" {
				c := battleCommands[calls%len(battleCommands)]
				command, text = c.key, c.call
			}
			if a.issueOrder(text) == "" {
				t.Fatal("ignored order", f, tick, text)
			}
			calls++
		}
		if f.order == "alternar" && f.mode == teamBattle && a.order == orderAttack && tick%interval == interval/2 {
			m.chooseTarget(s.pos, true)
			swaps++
		}
		if book != nil {
			label, _, _ := strings.Cut(a.orderLabel(), "    /    T")
			if len(orders) == 0 || orders[len(orders)-1].Key != command || orders[len(orders)-1].Label != label {
				ms := int(math.Round(float64(m.elapsed) * 1000))
				// A new target can appear between the regular 100 ms samples.
				// Give the viewer the actual positions at the time of the call.
				if frames := a.trace.Frames; frames[len(frames)-1].T != ms {
					a.trace.capture(a)
				}
				orders = append(orders, cpuOrder{T: ms, Key: command, Label: label})
			}
		}
		stepBattleHost(s, tick, 1./hz)
		if book != nil {
			a.trace.step(a)
		}
		for j := range a.players {
			pos := a.players[j].body.pos
			d := float64(rl.Vector3LengthSqr(pos))
			if math.IsNaN(d) || math.IsInf(d, 0) || pos.Y < s.level.bounds.Min.Y-10 {
				t.Fatal("left arena", f, j, pos)
			}
		}
	}
	if !m.finished || a.reason == "" || a.canOrder() {
		t.Fatal("unfinished round", f)
	}
	if book != nil {
		if err := book.add(a, a.trace); err != nil {
			t.Fatal(err)
		}
		a.trace = nil
		game := &book.Games[len(book.Games)-1]
		game.Plan, game.Orders = f.order, orders
	}
	return f.result(t, a, number, calls, swaps)
}

func (f orderFixture) result(t *testing.T, a *arenaBattle, number, calls, swaps int) []string {
	t.Helper()
	rival := "Mismas clases"
	if f.archers {
		rival = "Cinco arqueras"
	}
	winner := "Empate"
	if a.winner >= 0 {
		winner = [2]string{"Azul", "Rojo"}[a.winner]
	}
	n := strconv.Itoa
	row := []string{n(number), f.name, battleLabel(f.mode), rival, f.order, n(f.shift)}
	for i := 0; i < len(a.players); i += 2 {
		row = append(row, a.players[i].body.actor.class.label)
	}
	seconds := strings.ReplaceAll(fmt.Sprintf("%.2f", a.field.elapsed), ".", ",")
	row = append(row, n(calls), n(swaps), seconds, a.reason, winner, n(a.score[0]), n(a.score[1]))
	var damage, kills, assists, red, noDamage int
	for i := range a.players {
		p := &a.players[i]
		if p.cellCasts != 0 {
			t.Fatal("unexpected summon", f, i)
		}
		if i%2 == 1 {
			red += p.damage
			continue
		}
		row = append(row, n(p.damage))
		if i == 0 {
			continue
		}
		damage += p.damage
		kills += p.kills
		assists += p.assists
		if p.damage == 0 {
			noDamage++
		}
	}
	if f.mode == golemBattle && f.order == "/defensa" && damage == 0 {
		t.Fatal("all four guards ignored the attack", f)
	}
	return append(row, n(kills), n(assists), n(damage), n(red), n(noDamage))
}

func orderOutput(t *testing.T, path string) *os.File {
	t.Helper()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := out.Close(); err != nil {
			t.Error(err)
		}
		if t.Failed() {
			os.Remove(path)
		}
	})
	return out
}

// Setting a CSV destination runs the full comparison. Without one the
// standard suite covers one fight per mode. Either can record an HTML book.
func TestV292BattleOrderSeries(t *testing.T) {
	if testing.Short() {
		t.Skip("full rounds")
	}
	var s scene
	dir := initCageScene(t, &s)
	var book *cpuBook
	if path := os.Getenv("RAKION_ORDERS_HTML"); path != "" {
		out := orderOutput(t, path)
		book = &cpuBook{}
		defer func() {
			if !t.Failed() {
				if err := book.write(out); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	path := os.Getenv("RAKION_ORDERS_CSV")
	if path == "" {
		for i, f := range []orderFixture{
			{name: "Cage", mode: teamBattle, order: "alternar"},
			{name: "Icefield", mode: golemBattle, order: "/defensa"},
			{name: "Lava", mode: leaderBattle, order: "/ataque", archers: true},
		} {
			f.play(t, &s, i+1, book)
		}
		return
	}
	f, p, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	maps, err := p.ReadBattles()
	f.Close()
	if err != nil {
		t.Fatal(err)
	}

	out := orderOutput(t, path)
	rows := [][]string{{
		"Partida", "Mapa", "Modo", "Rival", "Orden", "Rotación",
		"J1", "IA 2", "IA 4", "IA 6", "IA 8", "Órdenes", "Pulsaciones de T",
		"Segundos", "Resultado", "Ganador", "Bajas azules", "Bajas rojas",
		"Daño J1", "Daño IA 2", "Daño IA 4", "Daño IA 6", "Daño IA 8",
		"Bajas aliados", "Asistencias aliados", "Daño aliados", "Daño rojos", "Aliados sin daño",
	}}
	play := func(f orderFixture) {
		rows = append(rows, f.play(t, &s, len(rows), book))
	}
	for _, name := range arenas {
		t.Logf("%s · %d partidas completadas", name, len(rows)-1)
		for _, mode := range maps[strings.ToLower(name)].Modes {
			if mode == soloBattle {
				continue
			}
			for _, order := range []string{"/libre", "/juntos", "/defensa", "/ataque", "alternar"} {
				play(orderFixture{name: name, mode: mode, order: order})
				if mode != golemBattle {
					play(orderFixture{name: name, mode: mode, order: order, archers: true})
				}
			}
			// Rotate every class through each spawn point on master defense.
			if mode == golemBattle {
				for shift := 1; shift < len(classes); shift++ {
					play(orderFixture{name: name, mode: mode, order: "/defensa", shift: shift})
				}
			}
		}
	}
	if len(rows)-1 != 310 {
		t.Fatal("unexpected fixture count", len(rows)-1)
	}
	report := csv.NewWriter(out)
	report.Comma = ';'
	if err := report.WriteAll(rows); err != nil {
		t.Fatal(err)
	}
}

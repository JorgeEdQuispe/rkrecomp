package main

import (
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"
)

var battleChoices = [...]struct{ key, label string }{
	{teamBattle, "Batalla por equipos"},
	{soloBattle, "Todos contra todos"},
	{leaderBattle, "Guerra de líderes"},
	{golemBattle, "Guerra de gólems"},
}

func battleModeIndex(key string) int {
	for i, choice := range battleChoices {
		if choice.key == key {
			return i
		}
	}
	return -1
}

func battleLabel(key string) string {
	if i := battleModeIndex(key); i >= 0 {
		return battleChoices[i].label
	}
	return ""
}

func (o *modeOptions) loadBattles(path string) {
	f, p, err := openPack(filepath.Join(filepath.Dir(path), "DataSetup.xfs"))
	if err == nil {
		defer f.Close()
		o.battles, err = p.ReadBattles()
		roster, loadErr := p.ReadCellRoster()
		if loadErr != nil {
			log.Printf("Rivales de arena: %v", loadErr)
		}
		o.rivals = arenaOpponents(o.targets, roster)
		o.botCells = roster
	}
	if err != nil {
		log.Printf("batallas locales: %v", err)
	}
	o.seats = 6
}

func (o *modeOptions) modesForMap() []int {
	ids := []int{0, 1, 2}
	meta := o.battles[strings.ToLower(arenas[o.arena])]
	for i, choice := range battleChoices {
		if slices.Contains(meta.Modes, choice.key) {
			ids = append(ids, i+len(arenaGames))
		}
	}
	return ids
}

// Quick entry from exploration can follow an odd-sized free-for-all.
// Apply the same pairing rule as the visible participant selector.
func (o *modeOptions) normalizeSeats(mode int) int {
	if o.seats < 2 || o.seats > len(botLineup{}) {
		o.seats = 6
	}
	if battleChoices[mode].key == soloBattle {
		return 1
	}
	o.seats += o.seats % 2
	return 2
}

func (g *gallery) selectArenaGame(x, y float32) {
	o := &g.mode
	choices := o.modesForMap()
	i := slices.Index(choices, o.activity)
	if i < 0 {
		i = 0
	}
	o.activity = choices[i]
	title := ""
	if o.activity < len(arenaGames) {
		title = arenaGames[o.activity]
	} else {
		title = battleChoices[o.activity-len(arenaGames)].label
	}
	g.modeChoice(x, y+43, "Actividad", title, &i, len(choices), true)
	o.activity = choices[i]
	if o.activity == 1 {
		g.selectRival(x, y)
	}
	if o.activity < len(arenaGames) {
		return
	}
	step := o.normalizeSeats(o.activity - len(arenaGames))
	hint := "Jugadores    -   /   +"
	if prompts.row != 0 {
		hint = "Jugadores    L3 / R3"
	}
	centered(g.body, hint, x+842, y+8, 15, 0, bronze)
	o.seats += step * g.arenaStepper(x+742, y+43, 200)
	if o.seats < 2 {
		o.seats = 10
	}
	if o.seats > 10 {
		o.seats = 2
	}
	amount := fmt.Sprintf("%d vs %d", o.seats/2, o.seats/2)
	if step == 1 {
		amount = fmt.Sprintf("%d en total", o.seats)
	}
	centered(g.body, amount, x+842, y+49, 16, .3, ink)
	i = o.activity - len(arenaGames)
	desc := ""
	if n := o.rounds[i]; n > 1 {
		desc = fmt.Sprintf("Serie de %d rondas", n)
	}
	if n := len(o.lineups[i].guests(o.seats)); n > 0 {
		desc = fmt.Sprintf("%d en PC    ·    %d ronda", n+1, max(1, o.rounds[i]))
		if o.rounds[i] > 1 {
			desc += "s"
		}
	}
	centered(g.body, desc, x+842, y+82, 14, 0, gold)
}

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

func battleLabel(key string) string {
	for _, choice := range battleChoices {
		if choice.key == key {
			return choice.label
		}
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
	choice := battleChoices[o.activity-len(arenaGames)]
	step := 2
	if choice.key == soloBattle {
		step = 1
	}
	if o.seats < 2 || o.seats > 10 {
		o.seats = 6
	}
	if o.seats%step != 0 {
		o.seats++
	}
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

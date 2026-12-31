package main

import (
	"fmt"
	"slices"
)

const maxArenaRounds = 21

type arenaPay struct {
	Gold int `json:"oro"`
	Exp  int `json:"exp"`
}
type payScale struct {
	cp       int
	brackets [3]arenaPay // 2–4, 5–8 and 9–10 seats in the local arenas
}

const (
	battleWin = iota
	battleLoss
	battleTie
	battleMaster
)

// Softnyx mode tables. CP carries into the next round of this same match.
// The table on each mode page already accounts for its different XP rate.
var battlePrizes = map[string][4]payScale{
	soloBattle: {
		{300, [3]arenaPay{{15, 7}, {40, 15}, {90, 25}}},
		{100, [3]arenaPay{{7, 3}, {25, 7}, {50, 12}}},
		{100, [3]arenaPay{{2, 1}, {4, 2}, {6, 3}}},
	},
	teamBattle: {
		{100, [3]arenaPay{{10, 4}, {30, 7}, {50, 12}}},
		{900, [3]arenaPay{{3, 2}, {10, 3}, {22, 4}}},
		{0, [3]arenaPay{{5, 0}, {12, 1}, {25, 3}}},
	},
	leaderBattle: {
		{300, [3]arenaPay{{10, 2}, {30, 4}, {50, 7}}},
		{900, [3]arenaPay{{3, 1}, {10, 2}, {22, 3}}},
		{0, [3]arenaPay{{5, 0}, {12, 1}, {25, 4}}},
	},
	golemBattle: {
		{100, [3]arenaPay{{12, 3}, {30, 6}, {55, 11}}},
		{900, [3]arenaPay{{4, 1}, {10, 2}, {22, 4}}},
		{0, [3]arenaPay{{6, 2}, {12, 3}, {25, 5}}},
		{200, [3]arenaPay{{20, 5}, {40, 8}, {65, 13}}},
	},
}

func (a *arenaBattle) outcome(seat int) int {
	switch {
	case a.winner < 0:
		return battleTie
	case a.winner != a.players[seat].team:
		return battleLoss
	case a.masterKill:
		return battleMaster
	}
	return battleWin
}

type battleStanding struct {
	cp, chaos, wins, kills, deaths, assists, damage, cells, objective int
	pay                                                               arenaPay
}
type battleSeries struct {
	total, played int
	elapsed       float32 // combat time in completed rounds
	cpu           bool    // spectator match, including the first seat
	reverse       bool    // swap starting bases from round one
	scores        [10]battleStanding
}

func (a *arenaBattle) roundNumber() int { return a.series.played + 1 }
func (a *arenaBattle) rounds() int      { return max(1, a.series.total) }
func (a *arenaBattle) finalRound() bool { return a.roundNumber() >= a.rounds() }

// Calculate standings from the unmodified start-of-round snapshot.
// Redrawing a result, resuming a pause or retrying a save cannot add points.
func (a *arenaBattle) standings() battleSeries {
	next := a.series
	bracket := (len(a.players) - 1) / 4
	for i := range a.players {
		p, score := &a.players[i], &next.scores[i]
		score.kills += p.kills
		score.deaths += p.deaths
		score.assists += p.assists
		score.cells += p.cellKills
		score.damage += p.damage
		score.objective += p.objectiveDamage
		if !a.field.finished {
			continue
		}
		if p.team == a.winner {
			score.wins++
		}
		scale := battlePrizes[a.mode][a.outcome(i)]
		if !next.cpu {
			reward := scale.brackets[bracket]
			score.pay.Gold += reward.Gold
			score.pay.Exp += reward.Exp + p.kills + p.goalXP
		}
		w := p.body.level.waves
		score.cp = min(p.body.actor.class.stats.cellCapacity, w.cp+scale.cp)
		score.chaos = w.arenaBeads()
	}
	if a.field.finished {
		next.played++
		next.elapsed += a.field.elapsed
		if !next.cpu && a.finalRound() {
			next.awardLeaders(len(a.players), a.mode)
		}
	}
	return next
}

// End-of-match awards are for a unique leader. Equal tallies cannot be
// resolved by the slot order, which always favours the local player.
func (s *battleSeries) awardLeaders(count int, mode string) {
	type category struct {
		minimum int
		value   func(battleStanding) int
		prizes  []arenaPay
	}
	awards := []category{
		{20, func(p battleStanding) int { return p.kills }, []arenaPay{{25, 5}}},
		{30, func(p battleStanding) int { return p.cells }, []arenaPay{{25, 5}}},
	}
	if mode == golemBattle && count > 4 {
		pay := []arenaPay{{50, 5}}
		if count > 8 {
			pay = append(pay, arenaPay{40, 3})
		}
		awards = append(awards, category{1, func(p battleStanding) int { return p.objective }, pay})
	}
	var order [10]int
	for i := range count {
		order[i] = i
	}
	for _, cat := range awards {
		value := func(i int) int { return cat.value(s.scores[i]) }
		slices.SortFunc(order[:count], func(i, j int) int { return value(j) - value(i) })
		for rank, prize := range cat.prizes {
			i := order[rank]
			n := value(i)
			if n < cat.minimum || rank > 0 && value(order[rank-1]) == n || rank+1 < count && value(order[rank+1]) == n {
				continue
			}
			s.scores[i].pay.Gold += prize.Gold
			s.scores[i].pay.Exp += prize.Exp
		}
	}
}

func (a *arenaBattle) seriesText(series battleSeries) string {
	if a.mode != soloBattle {
		return fmt.Sprintf("Azul   %d    /    %d   Rojo", series.scores[0].wins, series.scores[1].wins)
	}
	var best int
	for i := range a.players {
		best = max(best, series.scores[i].wins)
	}
	if a.series.cpu {
		if best == 1 {
			return "Máximo   1 victoria"
		}
		return fmt.Sprintf("Máximo   %d victorias", best)
	}
	return fmt.Sprintf("Victorias   %d    /    Máximo   %d", series.scores[0].wins, best)
}

func (a *arenaBattle) seriesWinner(series battleSeries) string {
	count := 2
	if a.mode == soloBattle {
		count = len(a.players)
	}
	var scores [10]int
	for i := range count {
		scores[i] = series.scores[i].wins
	}
	winner := bestScore(scores[:count])
	if winner < 0 {
		return "Serie empatada"
	}
	if a.mode == soloBattle {
		if winner == 0 && !a.series.cpu && len(a.guests) == 0 {
			return "Ganaste la serie"
		}
		return "Gana la serie   ·   " + a.players[winner].name
	}
	return []string{"Gana la serie el equipo azul", "Gana la serie el equipo rojo"}[winner]
}

package main

import "slices"

// Slot zero always belongs to the human. The empty lineup keeps the
// balanced automatic selection and original cadence for both teams.
type botLineup [10]botSlot

type botSlot struct {
	lead        bool
	guest       bool
	order       int
	profile     int
	classNumber int // 0 = automatic; 1..5 select an entry in classes
	cell        int // -1 = disabled, 0 = automatic, 1..18 = chosen creature
	difficulty  int
}

const (
	trainingBot = iota - 1
	regularBot
	veteranBot
)

type lineupEditor struct {
	draft      botLineup
	seat, mode int
	rounds     int
}

func (s botSlot) level() string {
	switch s.difficulty {
	case trainingBot:
		return "Aprendiz"
	case veteranBot:
		return "Veterano"
	default:
		return "Normal"
	}
}

// Arena classes enter at their base level. When everyone is tied, the
// first seat of each team is the default, or a teammate chosen in setup.
func (l botLineup) leader(team, n int) int {
	for i := team + 2; i < n; i += 2 {
		if l[i].lead {
			return i
		}
	}
	return team
}

func (l *botLineup) toggleLeader(seat int) {
	was := l[seat].lead
	for i := seat % 2; i < len(l); i += 2 {
		l[i].lead = false
	}
	if seat >= 2 {
		l[seat].lead = !was
	}
}

func (a *arenaBattle) leader(team int) int {
	return a.lineup.leader(team, len(a.players))
}

func (a *arenaBattle) isLeader(seat int) bool {
	return a.mode == leaderBattle && seat >= 0 && seat == a.leader(seat%2)
}

// Guest selection is per mode. Moving J2 to another seat restores the
// existing AI options there without changing either seat's class.
func (l *botLineup) toggleGuest(seat int) {
	enabled := seat > 0 && seat < len(l) && !l[seat].guest
	for i := range l {
		l[i].guest = enabled && i == seat
		l[i].order = 0
		if !l[i].guest {
			l[i].profile = 0
		}
	}
}

func (l botLineup) guests(count int) []int {
	var seats []int
	for i := 1; i < min(count, len(l)); i++ {
		if l[i].guest {
			seats = append(seats, i)
		}
	}
	slices.SortStableFunc(seats, func(i, j int) int { return l[i].order - l[j].order })
	return seats
}

func (l botLineup) guestSeat(count int) int {
	if v := l.guests(count); len(v) > 0 {
		return v[0]
	}
	return 0
}

// Screen order follows assignment, independent of the match's team
// order. Removing a player keeps their class and companion for the AI.
func (l *botLineup) toggleLocal(seat, count int) {
	if seat < 1 || seat >= count || count > len(l) {
		return
	}
	active := l.guests(count)
	if !l[seat].guest && len(active) >= 3 {
		return
	}
	for i := count; i < len(l); i++ {
		l[i].guest, l[i].order, l[i].profile = false, 0, 0
	}
	if l[seat].guest {
		l[seat].guest, l[seat].order, l[seat].profile = false, 0, 0
	} else {
		l[seat].guest, l[seat].order = true, len(l)+1
	}
	for j, i := range l.guests(count) {
		l[i].order = j + 1
	}
}

func (l botLineup) seatNumber(seat, count int) int {
	if seat == 0 {
		return 1
	}
	if j := slices.Index(l.guests(count), seat); j >= 0 {
		return j + 2
	}
	return 0
}

func (l botLineup) usedProfiles(count, except int) []int {
	var used []int
	for _, i := range l.guests(count) {
		if i != except && l[i].profile != 0 {
			used = append(used, l[i].profile)
		}
	}
	return used
}

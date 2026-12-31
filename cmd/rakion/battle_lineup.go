package main

import "slices"

// Slot zero uses the selected hero in a playable match. The empty lineup
// keeps the balanced automatic selection for both teams.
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
	cpu        bool
	reverse    bool
}

// An exhibition can borrow a local formation without binding controllers
// or profiles. Return a copy so the next playable match keeps every guest.
func (l botLineup) automated() botLineup {
	for i := range l {
		l[i].guest, l[i].order, l[i].profile = false, 0, 0
	}
	return l
}

func (l botLineup) exhibitionHero(hero int) int {
	if n := l[0].classNumber; n > 0 && n <= len(classes) {
		return n - 1
	}
	return hero
}

func (o *modeOptions) editExhibition(mode int) {
	o.normalizeSeats(mode)
	draft := o.exhibitions[mode]
	if draft.rounds == 0 {
		draft = lineupEditor{cpu: true, mode: mode, rounds: max(1, o.rounds[mode]), draft: o.lineups[mode].automated()}
	}
	draft.seat = min(draft.seat, o.seats-1)
	o.editor = &draft
}

// Resolve automatic classes against the original hero before mirroring
// the red side, which can also change the first blue slot. Leave the
// selected AI levels alone so the same squad can face different skills.
func (e *lineupEditor) mirrorRoster(arena, hero, count int) {
	for i := e.seat % 2; i < count; i += 2 {
		class := e.draft.class(arena, battleChoices[e.mode].key, count, hero, i) + 1
		// An automatic apprentice has no summon. Freeze the actual choice,
		// so both sides still match when their difficulty changes.
		cell := e.draft[i].companionNumber(i)
		e.draft[i].classNumber, e.draft[i].cell = class, cell
		opponent := &e.draft[i^1]
		opponent.classNumber, opponent.cell = class, cell
	}
}

// Repeat the selected fighter on one side, leaving the nominated leader
// and inactive seats alone. Automatic classes depend on seat zero. Keep
// the opponents on their displayed classes if that reference changes.
func (e *lineupEditor) repeatBot(arena, hero, count int) {
	source := e.draft[e.seat]
	mode := battleChoices[e.mode].key
	class := e.draft.class(arena, mode, count, hero, e.seat) + 1
	cell := source.companionNumber(e.seat)
	for i := range count {
		slot := &e.draft[i]
		if i%2 == e.seat%2 {
			slot.classNumber, slot.cell, slot.difficulty = class, cell, source.difficulty
		} else if e.seat%2 == 0 && class != hero+1 && slot.classNumber == 0 {
			slot.classNumber = e.draft.class(arena, mode, count, hero, i) + 1
		}
	}
}

func (e *lineupEditor) setSideLevel(count int) {
	for i := e.seat % 2; i < count; i += 2 {
		e.draft[i].difficulty = e.draft[e.seat].difficulty
	}
}

func (e *lineupEditor) setTeamLevels(count int) {
	skill := e.draft[e.seat].difficulty
	for i := range count {
		e.draft[i].difficulty = skill
	}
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

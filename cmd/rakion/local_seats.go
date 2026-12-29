package main

import (
	"fmt"
	"slices"
	"strings"

	"rakion/internal/rkassets"
)

// Profile numbers in a lineup are one-based. Zero means a guest, so old
// lineups and guided runs cannot credit another save by default.
func (p *localPlayers) available(number int, taken []int) bool {
	return number == 0 || p != nil && p.directory(number-1) != "" &&
		number != p.active+1 && !slices.Contains(taken, number)
}

func (p *localPlayers) nextSeat(current, step int, taken []int) int {
	for range localPlayerCount + 1 {
		current = cycleIndex(current, step, localPlayerCount+1)
		if p.available(current, taken) {
			return current
		}
	}
	return 0
}

func (p *localPlayers) seatName(number int) string {
	if p == nil || number < 1 || number > len(p.names) {
		return "Invitado"
	}
	return p.names[number-1]
}

func (s *scene) loadSeat(pack *rkassets.XFS2, b *scene, number, class int) error {
	if !s.players.available(number, nil) {
		return fmt.Errorf("elige un perfil distinto de J1")
	}
	if number == 0 {
		return s.duelActorView(pack, &b.actor, uint8(class))
	}
	// Load the outfit independently so a failed read cannot change J1 or
	// any of the other views. The shared world is installed separately.
	next := scene{actor: &geometry{actorPack: s.actor.actorPack}, shader: s.shader, filter: s.filter, wardrobe: s.wardrobe, wardrobePack: s.wardrobePack}
	if err := next.loadPlayerSlots(s.players.directory(number - 1)); err != nil {
		return fmt.Errorf("%s · %w", s.players.seatName(number), err)
	}
	if err := next.selectClass(class); err != nil {
		return fmt.Errorf("%s · %w", s.players.seatName(number), err)
	}
	b.progressDir, b.cellTeam, b.cellLevels = next.progressDir, next.cellTeam, next.cellLevels
	b.potionSlots = next.potionSlots
	b.actor, b.smc = next.actor, next.smc
	b.actor.shareArt(s.actor)
	b.wardrobe, b.wardrobePack = next.wardrobe, next.wardrobePack
	b.actor.equip(0)
	return nil
}

// A successful write belongs to its participant. If a different save
// directory fails, retry just those receipts that are still missing.
type localReceipts [4]bool

func (r localReceipts) labels() string {
	var names []string
	for i, ok := range r {
		if ok {
			names = append(names, fmt.Sprintf("J%d", i+1))
		}
	}
	return strings.Join(names, " · ")
}

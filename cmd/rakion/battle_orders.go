package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type battleOrder int

const (
	orderFree battleOrder = iota
	orderFollow
	orderProtect
	orderAttack
)

var battleCommands = [...]struct {
	order     battleOrder
	key, call string
}{
	{orderFollow, "/juntos", "¡Reúnanse conmigo!"},
	{orderProtect, "/defensa", "¡Protejan el objetivo!"},
	{orderAttack, "/ataque", "¡Concentren el ataque!"},
	{orderFree, "/libre", "¡Actúen por su cuenta!"},
}

func (a *arenaBattle) canOrder() bool {
	if a == nil || a.series.cpu || a.mode == soloBattle || a.field.finished {
		return false
	}
	for i := 2; i < len(a.players); i += 2 {
		if !a.lineup[i].guest {
			return true
		}
	}
	return false
}

func (a *arenaBattle) issueOrder(text string) string {
	if !a.canOrder() {
		return ""
	}
	for _, c := range battleCommands {
		if !strings.EqualFold(text, c.key) && text != c.call {
			continue
		}
		a.order = c.order
		// All fighters already have the sword. Do not restart their routes
		// or promise to follow an order they cannot act on.
		if a.mode == golemBattle && a.openMasters {
			return a.orderLabel()
		}
		for seat := 2; seat < len(a.players); seat += 2 {
			if !a.lineup[seat].guest {
				a.players[seat].brain.runner = routeRunner{}
			}
		}
		reply, _, _ := strings.Cut(a.orderLabel(), "    /    T")
		return reply
	}
	return ""
}

// Seat zero leads the local squad. A spectator can call the surviving
// players to the teammate being watched without moving a fallen body.
func (a *arenaBattle) rallySeat() int {
	if a.players[0].body.level.duel.playerHP > 0 {
		return 0
	}
	if a.watching > 0 && a.players[a.watching].body.level.duel.playerHP > 0 {
		return a.watching
	}
	for i := 2; i < len(a.players); i += 2 {
		if a.players[i].body.level.duel.playerHP > 0 {
			return i
		}
	}
	return -1
}

func (a *arenaBattle) defenseSeat() int {
	if a.mode == leaderBattle {
		return a.leader(0)
	}
	if a.mode == golemBattle {
		if a.carrier >= 0 && a.players[a.carrier].team == 0 {
			return a.carrier
		}
		return -1 // defend the blue master
	}
	weakest := a.rallySeat()
	for i := 0; i < len(a.players); i += 2 {
		d := &a.players[i].body.level.duel
		if weakest < 0 || d.playerHP <= 0 {
			continue
		}
		prev := &a.players[weakest].body.level.duel
		if d.playerHP*prev.hero.maxHealth() < prev.playerHP*d.hero.maxHealth() {
			weakest = i
		}
	}
	return weakest
}

// Return the shared field index. In team deathmatch T cycles the focus,
// while a mode with a dedicated objective supplies its own target.
func (a *arenaBattle) attackIndex() int {
	switch a.mode {
	case leaderBattle:
		return a.leader(1) - 1
	case golemBattle:
		if a.openMasters {
			return a.masters[1]
		}
		if a.carrier < 0 {
			return a.gold
		}
		if a.players[a.carrier].team == 1 {
			return a.carrier - 1
		}
		return -1 // escort a friendly sword
	}
	target := a.field.target
	if target >= 0 && target < len(a.field.enemies) {
		c := &a.field.enemies[target]
		if !c.friendly && c.enemyHP > 0 {
			return target
		}
	}
	return -1
}

// A summoned creature's internal name identifies its slot, not its species.
// Include its owner so two summons of the same kind can be told apart.
func (a *arenaBattle) targetName(c *stageCreature) string {
	if c.cellSlot == 0 {
		return c.name
	}
	return cellLabel(c.class) + " de " + a.players[c.cellOwner].name
}

func (a *arenaBattle) orderLabel() string {
	if a.mode == golemBattle && a.openMasters && a.order != orderFree {
		return "Ataque final   ·   Maestro rojo"
	}
	who := func(i int) string {
		if i == 0 && len(a.guests) == 0 {
			return "Tu héroe"
		}
		return a.players[i].name
	}
	switch a.order {
	case orderFollow:
		if seat := a.rallySeat(); seat >= 0 {
			return "Reunión   ·   " + who(seat)
		}
		return "Reunión al reaparecer"
	case orderProtect:
		if seat := a.defenseSeat(); seat >= 0 {
			return "Defensa   ·   " + who(seat)
		}
		if a.mode == golemBattle {
			return "Defensa   ·   Maestro azul"
		}
		return "Defensa al reaparecer"
	case orderAttack:
		if j := a.attackIndex(); j >= 0 {
			text := "Ataque   ·   " + a.targetName(&a.field.enemies[j])
			if a.mode == teamBattle {
				text += "    /    T   Cambiar"
			}
			return text
		}
		if a.mode == golemBattle && a.carrier >= 0 {
			return "Escolta   ·   " + who(a.carrier)
		}
		return "Buscando un rival"
	}
	return "Formación libre"
}

// Stay close to the chosen body and intercept threats nearby. An isolated
// escort may first clear an opponent blocking the way. Never divert the sword.
func (a *arenaBattle) orderedGoal(seat int, near *stageCreature, distance float32) *stageCreature {
	if a.order == orderFree || seat == 0 || !a.canOrder() || a.players[seat].team != 0 ||
		a.mode == golemBattle && (seat == a.carrier || a.openMasters) {
		return nil
	}
	b := a.players[seat].body
	enemies := b.level.waves.enemies
	anchor := a.rallySeat()
	if a.order == orderAttack {
		if i := a.attackIndex(); i >= 0 {
			return &enemies[i]
		}
		if a.mode != golemBattle {
			return nil
		}
		anchor = a.carrier
	} else if a.order == orderProtect {
		anchor = a.defenseSeat()
	}
	if anchor == seat {
		return nil
	}
	idx := anchor - 1
	if anchor == 0 {
		idx = seat - 1
	}
	if anchor < 0 {
		if a.mode != golemBattle || a.order != orderProtect {
			return nil
		}
		idx = a.masters[0]
	}
	point := &enemies[idx]
	if point.enemyHP <= 0 {
		return nil
	}
	// Only the sword bearer can hurt the master. A bow, dagger or spell
	// can reach it well outside the normal escort radius. Intercept the
	// bearer once there is a clear shot at the master, even from range.
	if anchor < 0 && a.carrier > 0 {
		rival := &enemies[a.carrier-1]
		if rival.enemyHP > 0 && !rival.friendly && rival.canSeeWithin(b.level, point.pos, 30) {
			return rival
		}
	}
	if distance < 1.6 && near != nil {
		return near
	}
	// A fighter already intercepting can go two metres further before
	// falling back. A single threshold makes it reverse every few steps.
	focus := 0
	if anchor >= 0 {
		focus = a.players[seat].brain.focus
	}
	radius := float32(5)
	if focus > 0 && focus <= len(enemies) && !enemies[focus-1].friendly {
		radius = 7
	}
	if floorDistance(point.pos, b.pos) > radius {
		return point
	}
	best := float32(8)
	goal := point
	for i := range enemies {
		c := &enemies[i]
		if c.enemyHP <= 0 || c.friendly || c.immortal {
			continue
		}
		score := rl.Vector3Distance(point.pos, c.pos)
		if i+1 == focus {
			score -= 1
		}
		if score < best && c.canSeeWithin(b.level, point.pos, 9) {
			best, goal = score, c
		}
	}
	if goal != point || anchor < 0 {
		return goal
	}
	// With no close threat, cover a teammate taking fire. Prefer an
	// attacker we are already facing over switching after every arrow.
	recent := a.field.elapsed + assistSeconds - 3
	latest := recent
	for attacker := 1; attacker < len(a.players); attacker += 2 {
		until := a.players[anchor].assistUntil[attacker]
		c := &enemies[attacker-1]
		if until <= recent || c.enemyHP <= 0 || c.friendly || c.immortal {
			continue
		}
		if (attacker == focus || until > latest) && c.canSeeWithin(b.level, b.pos, 30) {
			if attacker == focus {
				return c
			}
			latest, goal = until, c
		}
	}
	return goal
}

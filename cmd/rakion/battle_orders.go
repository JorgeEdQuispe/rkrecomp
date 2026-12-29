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
	if a == nil || a.mode == soloBattle || a.field.finished {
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

func (a *arenaBattle) orderLabel() string {
	who := func(i int) string {
		if i == 0 {
			return "Tu héroe"
		}
		if i < 0 {
			return "Maestro azul"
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
		return "Defensa   ·   " + who(a.defenseSeat())
	case orderAttack:
		if j := a.attackIndex(); j >= 0 {
			text := "Ataque   ·   " + a.field.enemies[j].name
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
	if distance < 1.6 && near != nil {
		return near
	}
	if floorDistance(point.pos, b.pos) > 5 {
		return point
	}
	best := float32(8)
	goal := point
	for i := range enemies {
		c := &enemies[i]
		if c.enemyHP <= 0 || c.friendly || c.immortal {
			continue
		}
		if d := rl.Vector3Distance(point.pos, c.pos); d < best && c.canTarget(b.level, point.pos) {
			best, goal = d, c
		}
	}
	return goal
}

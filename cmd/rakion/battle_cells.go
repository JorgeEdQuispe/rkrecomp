package main

import (
	"fmt"
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Give each automated seat one active companion. The default parties
// are mirrored across the two teams. A manual choice takes priority.
func (slot botSlot) companionNumber(seat int) int {
	if slot.cell != 0 {
		return slot.cell
	}
	if slot.difficulty == trainingBot && !slot.guest {
		return -1
	}
	return 1 + (seat/2)%3
}

func (slot botSlot) companion(cells []rkassets.StageSpawn, seat int) (rkassets.StageSpawn, bool) {
	n := slot.companionNumber(seat)
	if n <= 0 || n > len(cells) {
		return rkassets.StageSpawn{}, false
	}
	return cells[n-1], true
}

func (a *arenaBattle) summonBot(seat int) {
	p, slot := &a.players[seat], a.lineup[seat]
	b, now := p.body, a.field.elapsed
	if slot.guest || seat == 0 && !a.series.cpu || now < max(p.nextCell, 1.5+.2*float32(seat)) || a.field.finished ||
		b.jumping || b.actor.changingWeapon() || b.level.inLava(b.pos) ||
		b.level.duel.playerHP <= 0 || b.level.duel.playerWait > 0 || b.activeActor() != b.actor {
		return
	}
	// Normal bots save their starting CP until their first kill. Veterans
	// and explicitly configured seats can spend it in the opening.
	budget := p.kills
	if slot.difficulty == veteranBot || slot.cell > 0 {
		budget++
	}
	if p.cellCasts >= budget {
		return
	}
	w := b.level.waves
	cell, ok := slot.companion(a.cells, seat)
	if !ok || w.cp < cell.SummonCP || w.activeCell(1) != nil {
		return
	}
	p.nextCell = now + 1.5
	before := w.cp
	if _, err := w.deployCell(b, 1, cell); err != nil {
		log.Printf("Invocación de %s: %v", p.name, err)
		p.nextCell = now + 30
		return
	}
	if w.cp < before {
		p.cellCasts++
		p.nextCell = now + 12
		a.announce(fmt.Sprintf("%s   ·   %s", p.name, cellLabel(cell.Class)))
	}
}

func (a *arenaBattle) transportCells(seat int) {
	b := a.players[seat].body
	level := a.players[0].body.level
	caller := b.heroBody()
	for i := range a.field.enemies {
		c := &a.field.enemies[i]
		if c.cellSlot == 0 || c.cellOwner != seat || c.enemyHP <= 0 {
			continue
		}
		previous := c.pos
		c.pos = b.pos
		if !a.field.tryPlaceCreature(level, c, &caller) {
			c.pos = previous
			continue
		}
		a.field.moveCellLight(c, previous)
		c.dropRemaining, c.attackWindup, c.pushLeft = 0, 0, 0
		c.cellStrike, c.aim, c.dangerLeft = nil, rl.Vector3{}, 0
		c.clip, c.time, c.bodyClip, c.bodyTime = "Recall", 0, "Recall", 0
		c.enemyWait = max(c.enemyWait, 1.5)
	}
}

// Field indices and player seats overlap. A committed attack must keep
// both its target type and its index, even if the original body goes away.
type npcTarget struct {
	index    int
	creature bool
}

func (a *arenaBattle) npcGoal(index int) (npcTarget, bool) {
	c := &a.field.enemies[index]
	team := -1
	if c.cellSlot > 0 {
		team = a.players[c.cellOwner].team
	} else if index != a.gold {
		team = 0
		if index == a.masters[1] {
			team = 1
		}
	}
	level := a.players[0].body.level
	best := float32(stageRockRange * stageRockRange)
	target := npcTarget{index: -1}
	consider := func(t npcTarget, at rl.Vector3) {
		if c.attackWindup > 0 && t != c.lockedTarget {
			return
		}
		if dist := rl.Vector3DistanceSqr(at, c.pos); dist < best && c.canSeeWithin(level, at, stageRockRange) {
			target, best = t, dist
		}
	}
	for i := range a.players {
		p := &a.players[i]
		if p.team != team && p.body.level.duel.playerHP > 0 {
			consider(npcTarget{index: i}, p.body.pos)
		}
	}
	for j := len(a.players) - 1; j < len(a.field.enemies); j++ {
		other := &a.field.enemies[j]
		if j == index || other.enemyHP <= 0 {
			continue
		}
		if other.cellSlot > 0 {
			if a.players[other.cellOwner].team == team {
				continue
			}
		} else {
			// Only a living summoner can claim the sword. During the final
			// 30 seconds both teams and their cells can attack the enemy master.
			if c.cellSlot == 0 || a.mode != golemBattle || a.players[c.cellOwner].body.level.duel.playerHP <= 0 {
				continue
			}
			if j == a.gold {
				if a.carrier >= 0 || a.openMasters {
					continue
				}
			} else if j != a.masters[1-team] || !a.openMasters && c.cellOwner != a.carrier {
				continue
			}
		}
		consider(npcTarget{index: j, creature: true}, other.pos)
	}
	return target, target.index >= 0
}

func (a *arenaBattle) npcStrike(index, target, damage int) int {
	c, other := &a.field.enemies[index], &a.field.enemies[target]
	if damage <= 0 || a.field.finished || c.enemyHP <= 0 || other.enemyHP <= 0 {
		return 0
	}
	if c.cellSlot > 0 {
		dealt := a.hitCreature(c.cellOwner, target, damage)
		if dealt > 0 && a.masterKill {
			a.players[c.cellOwner].goalXP += 2
		}
		return dealt
	}
	// A defending master or the neutral golem can kill an attacking
	// companion. Nobody gets the CP, kill or XP for a sentry's strike.
	if other.cellSlot == 0 || index == a.masters[a.players[other.cellOwner].team] {
		return 0
	}
	damage = min(damage, other.enemyHP)
	other.enemyHP -= damage
	if other.enemyHP == 0 {
		other.clip, other.time = "Die", 0
		a.field.cellLight(other, other.pos, true)
	}
	return damage
}

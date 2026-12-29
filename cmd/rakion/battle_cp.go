package main

// Carry odd damage between contacts. Splitting a 30 point hit into many
// smaller impacts must not change the 15 CP earned or bypass capacity.
func (p *battlePlayer) creditHalf(units int) {
	if units <= 0 {
		return
	}
	m, c := p.body.level.waves, p.body.actor.class
	units += p.halfCP
	m.addCP(units/2, c)
	p.halfCP = units % 2
	if m.cp >= c.stats.cellCapacity {
		p.halfCP = 0
	}
}

func (p *battlePlayer) spendDeathCP() {
	w := p.body.level.waves
	w.cp = w.cp * 9 / 10
	p.halfCP = 0
}

func (a *arenaBattle) rewardCell(p *battlePlayer, victim *stageCreature) {
	p.cellKills++
	for _, cell := range a.cells {
		if cell.Class == victim.class {
			p.body.level.waves.addCP(cell.DefeatCP, p.body.actor.class)
			break
		}
	}
}

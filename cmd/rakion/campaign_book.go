package main

import (
	"fmt"
	"log"
)

func (g *geometry) campaignTitle() (int, string) {
	if !g.inStage() {
		return 0, ""
	}
	id := 4 // Cozy Tower has a separate stage controller.
	if m := g.waves; m != nil {
		if m.data == nil {
			return 0, ""
		}
		id = m.data.ID
	}
	if id < 1 || id > len(campaignNames) {
		return 0, ""
	}
	return id, campaignNames[id-1]
}

var campaignNames = [...]string{
	"Sacrifice of Zadro", "Discovery of Temple I", "Maze of Thora I", "Cozy Tower",
	"The Forbidden Area", "Discovery of Temple II", "Maze of Thora II", "Holy Spring",
	"Sound of War", "Discovery of Temple III", "Cozy Tower II", "The Forbidden Area I",
	"Maze of Thora III", "The Forbidden Area II", "Sacrifice of Zadro II", "The Forbidden Area III",
	"Holy Spring II", "Cozy Tower III", "Sound of War II", "Holy Spring III",
	"Caloff Iron Mine I", "Sound of War III", "Sound of War IV", "Caloff Iron Mine II",
	"Caloff Iron Mine III", "Holy Spring IV", "Maze of Thora IV", "Discovery of Temple V",
	"The Forbidden Area V", "Discovery of Temple VI", "The Tower of Luman I", "Cozy Tower IV",
	"Holy Spring V", "Discovery of Temple VII", "Caloff Iron Mine IV", "Holy Spring VI",
	"The Tower of Luman II", "Discovery of Temple VIII", "The Tower of Luman III", "Caloff Iron Mine V",
	"Holy Spring VII", "Sound of War V", "Sound of War VI", "Sacrifice of Zadro III",
	"Sacrifice of Zadro IV", "Sound of War VII", "Maze of Thora V", "The Tower of Luman IV",
}

// Snapshot the receipts when opening the selector, never in the drawing loop.
// next is a stage ID (1-based); zero means there is no reliable next stage.
type campaignBook struct {
	party                 *partyEditor
	arena                 battleHistory
	arenaError            error
	briefs                [len(campaignNames)]stageBrief
	loadError             string
	earnedGold, earnedExp int
	stages                [len(campaignNames)]stageProgress
	credits               [len(classes)]heroCredit
	cellExp               map[string]int
	unreadable            [len(campaignNames)]bool
	cleared, next         int
	incomplete            bool
}

// One menu opening or one seat of a new mission may need the same receipts
// for attributes, equipment and cells. Do not retain this between actions:
// another window can have earned or spent gold in the meantime.
type profileRead struct {
	*scene
	history *campaignBook
}

func (s *profileRead) book() *campaignBook {
	if s.history == nil {
		h := s.readCampaignHistory(totalsOnly)
		s.history = &h
	}
	return s.history
}

func (s *scene) readCampaignBook() campaignBook {
	b := s.readCampaignHistory(totalsOnly)
	if s.level != nil && s.level.levelPack != "" {
		b.loadBriefs(s.level.levelPack)
	}
	return b
}

func (s *scene) readCampaignHistory(detail historyDetail) campaignBook {
	b := campaignBook{cellExp: make(map[string]int)}
	for i := range campaignNames {
		id := i + 1
		var chapter [len(classes)]heroCredit
		cells := make(map[string]int)
		p, err := readReceipts(s.stageDirectory(fmt.Sprintf("%03d", id)), func(r stageClear) {
			if r.Cells != nil && r.Cells.Valid() {
				for _, class := range *r.Cells {
					cells[class] += cellReward(r.Exp)
				}
			}
			for j := range classes {
				if classes[j].id == r.Class {
					chapter[j].add(r)
					break
				}
			}
		})
		if s.progressDir == "" || err != nil {
			if err != nil {
				log.Printf("Etapa %02d: %v", id, err)
			}
			b.unreadable[i], b.incomplete = true, true
			continue
		}
		b.stages[i] = p
		if p.Clears > 0 {
			for class, exp := range cells {
				b.cellExp[class] += exp
			}
			for j, credit := range chapter {
				b.credits[j].merge(credit)
			}
			b.cleared++
			b.earnedGold += p.Gold
			b.earnedExp += p.Exp
		} else if b.next == 0 {
			b.next = id
		}
	}
	b.arena, b.arenaError = readBattleHistory(s.progressDir, detail)
	if b.arenaError == nil {
		for i, score := range b.arena.classes {
			b.credits[i].exp += score.Exp
		}
		for class, exp := range b.arena.cells {
			b.cellExp[class] += exp
		}
	} else {
		log.Printf("Historial de arena: %v", b.arenaError)
	}
	if b.incomplete {
		b.next = 0
	}
	return b
}

// Practice formations also use waveRun; their results do not belong to the campaign.
func (g *geometry) campaignResult() (ended, savedVictory bool) {
	if !g.inStage() {
		return false, false
	}
	if t := g.tower; t != nil {
		return t.phase == towerWon || t.phase == towerLost, t.phase == towerWon && t.reward.Class != "" && t.saveError == nil
	}
	m := g.waves
	return m.finished, m.finished && m.reward.Class != "" && m.saveError == nil
}

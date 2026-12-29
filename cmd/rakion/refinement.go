package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"rakion/internal/rkassets"
)

// Serial numbers follow the order of purchase. Identical rings are worn
// strongest first, then oldest first, independently for each class.
type gearCopy struct {
	ID     int `json:"id"`
	Serial int `json:"copy"`
}
type polish struct {
	Level  int `json:"level"`
	Misses int `json:"misses"`
}
type refinement struct {
	Receipt  int      `json:"purchase,omitempty"`
	Piece    gearCopy `json:"piece"`
	Before   polish   `json:"before"`
	Material int      `json:"material"`
	Chance   int      `json:"chance"`
	Roll     int      `json:"roll"`
}

// Versioned by the receipt format. Only the cost and allowed levels are
// recorded in v292. The offline progression never destroys a purchase.
func (p polish) chance(id int) int {
	gem, ok := rkassets.GoldGem(id)
	if !ok || p.Level < 0 || p.Level >= gem.Limit {
		return 0
	}
	odds := [...]int{95, 88, 80, 70, 62, 55, 48, 41, 34, 27}[p.Level]
	if id == rkassets.Mithril {
		odds = 65 - 10*p.Level
	}
	return min(100, odds+10*p.Misses)
}

func (r refinement) result() polish {
	if r.Roll <= r.Chance {
		return polish{Level: r.Before.Level + 1}
	}
	return polish{Level: r.Before.Level, Misses: r.Before.Misses + 1}
}

func (bag *playerInventory) checkRefinement(t inventoryTrade) error {
	r := t.Upgrade
	gem, ok := rkassets.GoldGem(r.Material)
	if !ok || gem.Gold != t.Gold || t.Gear != 0 || t.Heal != 0 || t.Item != 0 || t.Qty != 0 || r.Roll < 1 || r.Roll > 100 {
		return errors.New("operación de refinería inválida")
	}
	if r.Piece.Serial < 1 || bag.owned[r.Piece.ID] < r.Piece.Serial {
		return errors.New("adquiere la pieza antes de refinarla")
	}
	previous := bag.refined[r.Piece]
	// Earlier receipts predate sales and carry no purchase number.
	if previous != r.Before || r.Receipt != 0 && bag.purchases[r.Piece].number != r.Receipt {
		return errors.New("la pieza cambió en otra ventana. Vuelve a la armería")
	}
	if r.Chance < 1 || r.Chance != previous.chance(gem.ID) {
		return errors.New("nivel o probabilidad de refinería inválidos")
	}
	if bag.gold < t.Gold {
		return fmt.Errorf("te faltan %d de oro", t.Gold-bag.gold)
	}
	return nil
}

func (bag *playerInventory) refine(root string, piece gearCopy, id, roll int) (refinement, error) {
	current := bag.refined[piece]
	gem, _ := rkassets.GoldGem(id)
	if bag.purchases[piece].number == 0 {
		return refinement{}, errors.New("adquiere la pieza antes de refinarla")
	}
	r := refinement{Receipt: bag.purchases[piece].number, Piece: piece, Before: current, Material: id, Chance: current.chance(id), Roll: roll}
	next, err := tradeInventory(root, inventoryTrade{Upgrade: &r, Gold: gem.Gold})
	if err == nil {
		*bag = next
	}
	return r, err
}

func (bag *playerInventory) rankedCopy(id, rank int) gearCopy {
	// At most three ring copies. An unowned slot always previews base stats.
	if rank < 1 || rank > bag.owned[id] {
		return gearCopy{}
	}
	order := [3]gearCopy{}
	for i := 0; i < bag.owned[id]; i++ {
		v := gearCopy{id, i + 1}
		j := i
		for j > 0 && bag.refined[order[j-1]].Level < bag.refined[v].Level {
			order[j] = order[j-1]
			j--
		}
		order[j] = v
	}
	return order[rank-1]
}

func (a *armory) wornCopy(worn equipment, slot int) gearCopy {
	id := worn[slot]
	rank := 1
	if slot >= rkassets.Ring {
		for _, other := range worn[rkassets.Ring:slot] {
			if id == other {
				rank++
			}
		}
	}
	return a.bag.rankedCopy(id, rank)
}

// Local additive gains in players.dat units. Keep curses, absent stats,
// summon discounts and Chaos time untouched. HP, armour and CP stay whole.
func refinedGear(item rkassets.GearItem, level int) rkassets.GearItem {
	if level == 0 {
		return item
	}
	for i, x := range item.Bonus {
		if x <= 0 {
			continue
		}
		step := float32(.25)
		switch i {
		case rkassets.EnergyPoints, rkassets.ArmorPoints:
			step = 1
		case rkassets.CellCapacity:
			step = 20
		case rkassets.MoveSpeed:
			step = .005
		case rkassets.AttackSpeed:
			step = .04
		}
		item.Bonus[i] = x + float32(level)*step
	}
	return item
}

func (s *scene) refiningGems() ([2]rkassets.RefiningGem, error) {
	f, data, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return [2]rkassets.RefiningGem{}, err
	}
	defer f.Close()
	return data.ReadRefiningGems()
}

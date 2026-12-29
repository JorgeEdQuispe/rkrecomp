package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"rakion/internal/rkassets"
)

type inventoryTrade struct {
	Sale    *gearSale       `json:"sale,omitempty"`
	Upgrade *refinement     `json:"refine,omitempty"`
	Gold    int             `json:"spent"`
	Heal    int             `json:"heal,omitempty"` // old HP receipts
	Item    rkassets.Potion `json:"item,omitempty"`
	Qty     int             `json:"quantity"`
	Gear    int             `json:"equipment,omitempty"`
}

type playerInventory struct {
	gold, trades int
	stock        map[rkassets.Potion]int
	owned        map[int]int
	refined      map[gearCopy]polish
	purchases    map[gearCopy]gearPurchase
}

func (t inventoryTrade) kind() rkassets.Potion {
	switch {
	case t.Item.Valid() && t.Heal == 0:
		return t.Item
	case t.Item == 0 && t.Heal == 20:
		return rkassets.Life
	case t.Item == 0 && t.Heal == 40:
		return rkassets.LifePlus
	}
	return 0
}

func (bag *playerInventory) check(t inventoryTrade) error {
	if t.Sale != nil {
		return bag.checkSale(t)
	}
	if t.Upgrade != nil {
		return bag.checkRefinement(t)
	}
	if t.Gear != 0 {
		if t.Gear < 1000 || t.Gear >= 8000 || t.Qty != 1 || t.Item != 0 || t.Heal != 0 || t.Gold <= 0 {
			return errors.New("compra de equipo inválida")
		}
		if bag.owned[t.Gear] >= maxCopies(t.Gear) {
			return errors.New("ya tienes todas las copias equipables")
		}
		if t.Gold > bag.gold {
			return fmt.Errorf("te faltan %d de oro", t.Gold-bag.gold)
		}
		return nil
	}
	k := t.kind()
	if k == 0 || !(t.Qty == -1 && t.Gold == 0 || t.Qty > 0 && t.Gold > 0) {
		return errors.New("operación de inventario inválida")
	}
	if t.Gold > bag.gold {
		return fmt.Errorf("te faltan %d de oro", t.Gold-bag.gold)
	}
	if t.Qty == -1 && bag.stock[k] == 0 {
		return fmt.Errorf("no te queda %s", potionName(k))
	}
	if bag.stock[k]+t.Qty < 0 {
		return errors.New("cantidad de inventario demasiado grande")
	}
	return nil
}

func (bag *playerInventory) apply(t inventoryTrade) {
	bag.gold -= t.Gold
	if t.Sale != nil {
		bag.removePiece(t.Sale.Piece)
	} else if r := t.Upgrade; r != nil {
		if bag.refined == nil {
			bag.refined = make(map[gearCopy]polish)
		}
		bag.refined[r.Piece] = r.result()
	} else if t.Gear != 0 {
		bag.owned[t.Gear]++
		if bag.purchases == nil {
			bag.purchases = make(map[gearCopy]gearPurchase)
		}
		bag.purchases[gearCopy{t.Gear, bag.owned[t.Gear]}] = gearPurchase{bag.trades + 1, t.Gold}
	} else {
		bag.stock[t.kind()] += t.Qty
	}
	bag.trades++
}

func (g *geometry) canShop() bool {
	return !g.inStage() && (!g.duel.active || g.duel.playerHP == 0 || g.duel.enemyHP == 0)
}

func readInventory(root string) (playerInventory, error) {
	if root == "" {
		return playerInventory{}, errors.New("carpeta de progreso no disponible")
	}
	gold := 0
	for id := 1; id <= len(campaignNames); id++ {
		history, err := readProgress(filepath.Join(root, fmt.Sprintf("%03d", id)))
		if err != nil {
			return playerInventory{}, err
		}
		gold += history.Gold
	}
	arena, err := readBattleHistory(root, totalsOnly)
	if err != nil {
		return playerInventory{}, err
	}
	return readTrades(root, gold+arena.total.Gold)
}

// Only replay purchases against a complete set of campaign and arena awards.
func readTrades(root string, earnedGold int) (playerInventory, error) {
	bag := playerInventory{gold: earnedGold, stock: map[rkassets.Potion]int{}, owned: map[int]int{}}
	dir := filepath.Join(root, "inventario")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return bag, nil
	}
	if err != nil {
		return bag, err
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "op-") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if entry.Name() != fmt.Sprintf("op-%012d.json", bag.trades+1) {
			return bag, fmt.Errorf("historial de inventario incompleto: %s", entry.Name())
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return bag, err
		}
		var trade inventoryTrade
		if err := json.Unmarshal(data, &trade); err != nil {
			return bag, err
		}
		if err := bag.check(trade); err != nil {
			return bag, fmt.Errorf("%s en %s", err, entry.Name())
		}
		bag.apply(trade)
	}
	return bag, nil
}

// Link a fully written receipt into the next free slot without replacing
// it. Concurrent instances that picked the same slot must reread their
// balances before they can spend the same gold or potion.
func tradeInventory(root string, trade inventoryTrade) (playerInventory, error) {
	if trade.Sale != nil {
		guard, err := lockEquipment(root)
		if err != nil {
			return playerInventory{}, err
		}
		defer guard.Close()
	}
	for {
		bag, err := readInventory(root)
		if err != nil {
			return bag, err
		}
		if err := bag.check(trade); err != nil {
			return bag, err
		}
		if r := trade.Sale; r != nil {
			inUse, err := bag.wearers(root)
			if err != nil {
				return bag, err
			}
			if heroes := inUse[r.Piece]; len(heroes) > 0 {
				return bag, fmt.Errorf("quita la pieza de %s para venderla", classes[heroes[0]].label)
			}
		}
		dir := filepath.Join(root, "inventario")
		if err := os.MkdirAll(dir, 0700); err != nil {
			return bag, err
		}
		f, err := os.CreateTemp(dir, "pendiente-")
		if err != nil {
			return bag, err
		}
		err = json.NewEncoder(f).Encode(trade)
		if err == nil {
			err = f.Sync()
		}
		err = errors.Join(err, f.Close())
		if err == nil {
			err = os.Link(f.Name(), filepath.Join(dir, fmt.Sprintf("op-%012d.json", bag.trades+1)))
		}
		os.Remove(f.Name())
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err == nil {
			bag.apply(trade)
		}
		return bag, err
	}
}

func (s *scene) potionShop() ([]rkassets.PotionPack, playerInventory, error) {
	bag, err := readInventory(s.progressDir)
	if err != nil {
		return nil, bag, err
	}
	f, data, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return nil, bag, err
	}
	defer f.Close()
	packs, err := data.ReadPotionPacks()
	return packs, bag, err
}

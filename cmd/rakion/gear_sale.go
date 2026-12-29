package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// A ring's serial is its position among current copies. The operation
// number identifies the actual purchase across sales and re-purchases.
type gearPurchase struct{ number, price int }
type gearSale struct {
	Piece   gearCopy `json:"piece"`
	Receipt int      `json:"purchase"`
	Before  polish   `json:"before"`
}

func (p gearPurchase) resale() int {
	return p.price/5*2 + p.price%5*2/5
}

func (bag *playerInventory) sale(v gearCopy) inventoryTrade {
	p := bag.purchases[v]
	return inventoryTrade{Gear: v.ID, Qty: -1, Gold: -p.resale(), Sale: &gearSale{Piece: v, Receipt: p.number, Before: bag.refined[v]}}
}

func (bag *playerInventory) checkSale(t inventoryTrade) error {
	r := t.Sale
	p, ok := bag.purchases[r.Piece]
	if !ok || r.Receipt != p.number || r.Before != bag.refined[r.Piece] {
		return errors.New("la pieza ha cambiado. Vuelve a abrir la caja")
	}
	if t.Upgrade != nil || t.Gear != r.Piece.ID || t.Qty != -1 || t.Item != 0 || t.Heal != 0 || t.Gold >= 0 || -t.Gold != p.resale() || bag.gold-t.Gold < 0 {
		return errors.New("venta de equipo inválida")
	}
	return nil
}

func (bag *playerInventory) removePiece(v gearCopy) {
	// Compact the active copies without transferring a refinement or
	// losing the purchase order that decides ties between equal levels.
	n := bag.owned[v.ID]
	for v.Serial < n {
		next := gearCopy{v.ID, v.Serial + 1}
		bag.purchases[v] = bag.purchases[next]
		if b, ok := bag.refined[next]; ok {
			bag.refined[v] = b
		} else {
			delete(bag.refined, v)
		}
		v = next
	}
	delete(bag.purchases, v)
	delete(bag.refined, v)
	bag.owned[v.ID]--
	if n == 1 {
		delete(bag.owned, v.ID)
	}
}

func readWorn(root, class string) (equipment, error) {
	var worn equipment
	b, err := os.ReadFile(filepath.Join(root, gearFile(class)))
	if errors.Is(err, os.ErrNotExist) {
		return worn, nil
	}
	if err != nil {
		return worn, err
	}
	var ids []int
	if json.Unmarshal(b, &ids) != nil || len(ids) != len(worn) {
		return worn, errors.New("no se pudo leer el equipo de la clase")
	}
	copy(worn[:], ids)
	return worn, nil
}

func (bag *playerInventory) wearers(root string) (map[gearCopy][]int, error) {
	result := make(map[gearCopy][]int)
	for i, c := range classes {
		worn, err := readWorn(root, c.id)
		if err != nil {
			return nil, fmt.Errorf("%s · %w", c.label, err)
		}
		used := map[int]int{}
		for _, id := range worn {
			if id == 0 {
				continue
			}
			used[id]++
			v := bag.rankedCopy(id, used[id])
			if v.ID == 0 {
				return nil, fmt.Errorf("revisa el equipo de %s", c.label)
			}
			result[v] = append(result[v], i)
		}
	}
	return result, nil
}

// Equipping writes a preference, selling appends a receipt. Serialize
// these two actions across windows while rechecking the five loadouts.
// Purchases, potions and refinements already contend on the receipt ID.
func lockEquipment(root string) (*os.File, error) {
	if root == "" {
		return nil, errors.New("carpeta de progreso no disponible")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(root, "equipo.lock")
	until := time.Now().Add(time.Second)
	for {
		f, err := tryGearLock(path)
		if f != nil || err != nil {
			return f, err
		}
		if time.Now().After(until) {
			return nil, errors.New("otra ventana está cambiando el equipo")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

package rkassets

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// The three quantities of a potion share an icon and an effect in v292.
// Record that stable identity rather than a translated name or a shop row.
type Potion int

const (
	Life      Potion = 12000
	LifePlus  Potion = 12001
	Armor     Potion = 12010
	ArmorPlus Potion = 12011
	SteamPack Potion = 12020
	Fear      Potion = 12030
	Scouter   Potion = 12050
	CellPower Potion = 12070
)

type PotionPack struct {
	ID, Gold, Count int
	Kind            Potion
	Name            string
}

func (k Potion) Percent() int {
	switch k {
	case Life, Armor:
		return 20
	case LifePlus, ArmorPlus:
		return 40
	case CellPower, SteamPack:
		return 30
	}
	return 0
}

// Use the regular gold lots, like the six original HP offers. Later event
// prices repeat the same effects. Fear's regular gold lot uses script 12040
// and shares icon 12030 with the separate cash offer.
var potionCatalog = [...]struct {
	kind          Potion
	first, script int
	description   string
}{
	{Life, 12000, 12000, "Re-charge 20% of HP"},
	{LifePlus, 12003, 12001, "Re-charge 40% of HP"},
	{Armor, 12006, 12010, "Re-charge 20% of AP"},
	{ArmorPlus, 12060, 12011, "Re-charge 40% of AP"},
	{CellPower, 12090, 12070, "Fill up 30% of CP"},
	{SteamPack, 12020, 12020, "consume 30% energy and boost |up 30% attack power in 30 seconds"},
	{Fear, 12041, 12040, "Knock down surrounded enemy"},
	{Scouter, 12050, 12050, "Scouter item can search enemy| Energy for 1minute."},
}

const PotionLots = 3
const PotionCount = len(potionCatalog)

func Potions() (kinds [PotionCount]Potion) {
	for i, group := range potionCatalog {
		kinds[i] = group.kind
	}
	return kinds
}

func (k Potion) Valid() bool {
	for _, group := range potionCatalog {
		if group.kind == k {
			return true
		}
	}
	return false
}

func (p *XFS2) ReadPotionPacks() ([]PotionPack, error) {
	records, err := p.itemRecords()
	if err != nil {
		return nil, err
	}
	return readPotionRecords(records)
}

func readPotionRecords(records []itemRecord) ([]PotionPack, error) {
	packs := make([]PotionPack, PotionCount*PotionLots)
	for _, r := range records {
		for i, group := range potionCatalog {
			offset := r.id - group.first
			if offset < 0 || offset >= PotionLots {
				continue
			}
			slot := i*PotionLots + offset
			if len(r.attr) < 20 || packs[slot].ID != 0 || r.icon != int(group.kind) ||
				r.script != fmt.Sprintf("scripts/item/%d.lua", group.script) ||
				!strings.HasPrefix(r.description, group.description) {
				return nil, fmt.Errorf("poción v292 inválida o repetida, ID %d", r.id)
			}
			price := int(binary.LittleEndian.Uint32(r.attr[2:]))
			cash := binary.LittleEndian.Uint32(r.attr[6:])
			count := int(binary.LittleEndian.Uint16(r.attr[18:]))
			if cash != 0 || price <= 0 || count <= 0 {
				return nil, fmt.Errorf("lote de oro inválido, ID %d", r.id)
			}
			packs[slot] = PotionPack{ID: r.id, Gold: price, Count: count, Kind: group.kind, Name: r.name}
			break
		}
	}
	for i, pack := range packs {
		if pack.ID == 0 {
			return nil, fmt.Errorf("falta el lote de pociones %d", potionCatalog[i/PotionLots].first+i%PotionLots)
		}
	}
	return packs, nil
}

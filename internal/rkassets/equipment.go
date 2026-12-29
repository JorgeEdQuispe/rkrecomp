package rkassets

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// The first six item types use the same slots as the wardrobe. A character
// can wear one necklace and up to three individual copies of a ring.
const (
	Necklace       = ArmorSlots
	Ring           = Necklace + 1
	EquipmentSlots = Ring + 3
)

type GearItem struct {
	ArmorItem
	Class                    string
	Slot, Level, Gold        int
	Bonus                    [AttributeCount]float32
	CPDiscount, ChaosSeconds int
}

func (i GearItem) Fits(class string, slot int) bool {
	return slot >= 0 && slot < EquipmentSlots && i.ID > 0 && (i.Class == "" || i.Class == class) && min(Ring, slot) == i.Slot
}

// Only ordinary gold offers in the supplied client. Cash, power-user,
// disabled and event offers are distinct records even for matching skins.
func (p *XFS2) ReadEquipment() ([]GearItem, error) {
	records, err := p.itemRecords()
	if err != nil {
		return nil, err
	}
	return gearRecords(records)
}

func gearRecords(records []itemRecord) ([]GearItem, error) {
	var result []GearItem
	seen := map[int]bool{}
	classNames := [...]string{"swordman", "battlebow", "blacksmith", "mage", "ninja"}
	for _, r := range records {
		if r.id < 1000 || r.id >= 8000 {
			continue
		}
		b := r.attr
		if len(b) != 45 {
			return nil, fmt.Errorf("ficha de equipo truncada, ID %d", r.id)
		}
		if b[10] != 1 || b[11] != 0 || binary.LittleEndian.Uint32(b[6:]) != 0 {
			continue
		}
		v := GearItem{ArmorItem: ArmorItem{ID: r.id, Icon: r.icon, Name: strings.TrimSpace(r.name), Model: r.model, Tint: r.tint},
			Slot: int(b[12]), Level: int(b[1]), Gold: int(binary.LittleEndian.Uint32(b[2:])), CPDiscount: int(b[40]), ChaosSeconds: int(b[43])}
		if seen[r.id] || v.Level < 1 || v.Level > PlayerLevelCap || v.Gold < 1 || v.Gold > 10000000 || v.Name == "" || !utf8.ValidString(v.Name) || v.Icon <= 0 || v.CPDiscount > 30 || v.ChaosSeconds > 30 {
			return nil, fmt.Errorf("ficha de equipo inválida o repetida, ID %d", r.id)
		}
		seen[r.id] = true
		group := r.id / 1000
		if group <= 5 {
			v.Class = classNames[group-1]
			if b[0] != 1<<(group-1) || v.Slot >= ArmorSlots || !strings.HasPrefix(v.Model, "modelssv/players/"+v.Class+"/standard/") {
				return nil, fmt.Errorf("clase o ranura incompatible, ID %d", r.id)
			}
		} else if b[0] != 31 || v.Slot != group {
			return nil, fmt.Errorf("accesorio incompatible, ID %d", r.id)
		}
		// Items use eight signed shorts followed by attack and travel speed.
		// The last three fields use a different order in players.dat.
		for n, index := range [...]int{BasicPower, RangedPower, SpecialPower, GripPower, CellDestruction, ArmorPoints, EnergyPoints, CellCapacity} {
			v.Bonus[index] = float32(int16(binary.LittleEndian.Uint16(b[16+2*n:])))
		}
		v.Bonus[AttackSpeed] = math.Float32frombits(binary.LittleEndian.Uint32(b[32:]))
		v.Bonus[MoveSpeed] = math.Float32frombits(binary.LittleEndian.Uint32(b[36:]))
		for index, value := range v.Bonus {
			limit := float32(100)
			if index == CellCapacity {
				limit = 10000
			}
			if index == MoveSpeed || index == AttackSpeed {
				limit = 5
			}
			if !(value >= -limit && value <= limit) {
				return nil, fmt.Errorf("atributo inválido, ID %d", r.id)
			}
		}
		result = append(result, v)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no hay equipo de campaña en items.dat")
	}
	return result, nil
}

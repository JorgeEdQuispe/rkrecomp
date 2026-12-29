package rkassets

import (
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	Mithril          = 13001
	Ereutel          = 13004
	GoldUpgradeLimit = 10
)

// Prices are also used to check saved receipts without mounting the client.
// Limits are given in the descriptions of the two gold gems in v292.
type RefiningGem struct {
	ID, Icon, Gold, Limit int
	Name                  string
}

func GoldGem(id int) (RefiningGem, bool) {
	switch id {
	case Mithril:
		return RefiningGem{id, id, 1000, 4, "Mithril"}, true
	case Ereutel:
		return RefiningGem{id, id, 3000, GoldUpgradeLimit, "Ereutel"}, true
	}
	return RefiningGem{}, false
}

// Check availability in the installed edition before exposing the shop.
// An unavailable refinery must not prevent loading an existing outfit.
func (p *XFS2) ReadRefiningGems() ([2]RefiningGem, error) {
	var result [2]RefiningGem
	records, err := p.itemRecords()
	if err != nil {
		return result, err
	}
	for i, id := range [...]int{Mithril, Ereutel} {
		gem, _ := GoldGem(id)
		for _, r := range records {
			if r.id != id {
				continue
			}
			b := r.attr
			if result[i].ID != 0 || len(b) != 45 || b[0] != 31 || b[1] != 1 || b[10] != 1 || b[11] != 0 || b[12] != 13 || binary.LittleEndian.Uint32(b[6:]) != 0 || int(binary.LittleEndian.Uint32(b[2:])) != gem.Gold || strings.TrimSpace(r.name) != gem.Name || r.icon <= 0 {
				return result, fmt.Errorf("ficha de refinería incompatible, ID %d", id)
			}
			gem.Icon = r.icon
			result[i] = gem
		}
		if result[i].ID == 0 {
			return result, fmt.Errorf("no se encontró %s en items.dat", gem.Name)
		}
	}
	return result, nil
}

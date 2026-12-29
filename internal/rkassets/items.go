package rkassets

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/color"
	"path"
	"strings"
)

// items.dat starts with a two-byte header, followed by variable-length
// records. Names, model paths and the four trailing strings end in NUL.
type itemRecord struct {
	id, icon                         int
	name, model, script, description string
	tint                             color.RGBA
	attr                             []byte
}

func (p *XFS2) itemRecords() ([]itemRecord, error) {
	b, err := p.ReadFile("datasetup/items.dat")
	if err != nil {
		return nil, err
	}
	c := cursor{data: b}
	text := func() string {
		n := bytes.IndexByte(c.data, 0)
		if n < 0 {
			c.err = fmt.Errorf("cadena truncada en items.dat")
			return ""
		}
		value := string(c.take(n))
		c.take(1)
		return value
	}
	c.take(2)
	var records []itemRecord
	for len(c.data) > 0 && c.err == nil {
		header := c.take(10)
		name := text()
		tint := c.take(4)
		model := assetName(text())
		attr := c.take(45)
		text()
		text()
		script, description := assetName(text()), text()
		if c.err != nil {
			break
		}
		id := int(binary.LittleEndian.Uint16(header))
		icon := int(binary.LittleEndian.Uint32(header[6:]))
		records = append(records, itemRecord{id, icon, name, model, script, description, color.RGBA{tint[3], tint[2], tint[1], tint[0]}, attr})
	}
	return records, c.err
}

const (
	Helmet = iota
	BodyArmor
	Shoulders
	Bracers
	PrimarySkin
	SecondarySkin
	ArmorSlots
)

type ArmorItem struct {
	ID, Icon    int
	Name, Model string
	Tint        color.RGBA
}
type ArmorSet [ArmorSlots]ArmorItem
type Wardrobe map[string][ArmorSlots][]ArmorItem

func otherSide(model string) string {
	return path.Join(path.Dir(model), "r_"+strings.TrimPrefix(path.Base(model), "l_"))
}

func (p *XFS2) ReadWardrobe(models *XFS2) (Wardrobe, error) {
	records, err := p.itemRecords()
	if err != nil {
		return nil, err
	}
	slots := map[string]int{"02_helmet": Helmet, "01_body": BodyArmor, "03_shoulder": Shoulders, "04_forearm": Bracers, "weapon_primary": PrimarySkin, "weapon_secondary": SecondarySkin}
	result := Wardrobe{}
	type appearance struct {
		model string
		tint  color.RGBA
	}
	seen := map[appearance]bool{}
	for _, r := range records {
		parts := strings.Split(r.model, "/")
		if len(parts) < 7 || parts[0] != "modelssv" || parts[1] != "players" || parts[3] != "standard" {
			continue
		}
		group := parts[4]
		if group == "05_item" {
			group = parts[5]
		}
		slot, known := slots[group]
		if _, exists := models.entries[r.model]; !known || !exists {
			continue
		}
		if slot == Shoulders || slot == Bracers {
			if _, ok := models.entries[otherSide(r.model)]; !ok {
				continue
			}
		}
		key := appearance{r.model, r.tint}
		if seen[key] {
			continue
		}
		seen[key] = true
		name, _, _ := strings.Cut(r.name, "(")
		options := result[parts[2]]
		options[slot] = append(options[slot], ArmorItem{r.id, r.icon, strings.TrimSpace(name), r.model, r.tint})
		result[parts[2]] = options
	}
	// The base armor lives in ModelsSV but has no shop record, price or
	// item icon. -1 identifies it within a class and slot in local saves;
	// zero stays unequipped, and all actual shop IDs remain unchanged.
	for class, options := range result {
		base := "modelssv/players/" + class + "/standard/"
		for _, slot := range []struct {
			index int
			model string
		}{
			{Helmet, "02_helmet/helmet_00/helmet.smc"},
			{Shoulders, "03_shoulder/shoulder_00/l_shoulder.smc"},
			{Bracers, "04_forearm/forearm_00/l_forearm.smc"},
		} {
			model := base + slot.model
			if _, ok := models.entries[model]; !ok {
				continue
			}
			if slot.index != Helmet {
				if _, ok := models.entries[otherSide(model)]; !ok {
					continue
				}
			}
			options[slot.index] = append(options[slot.index], ArmorItem{ID: -1, Name: "Inicial", Model: model, Tint: color.RGBA{255, 255, 255, 255}})
		}
		result[class] = options
	}
	return result, nil
}

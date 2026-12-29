package rkassets

import (
	"encoding/binary"
	"fmt"
	"testing"
)

func TestPotionRecords(t *testing.T) {
	var records []itemRecord
	for _, group := range potionCatalog {
		for i := range PotionLots {
			a := make([]byte, 20)
			binary.LittleEndian.PutUint32(a[2:], 800)
			binary.LittleEndian.PutUint16(a[18:], 10)
			records = append(records, itemRecord{id: group.first + i, icon: int(group.kind), attr: a, description: group.description, script: fmt.Sprintf("scripts/item/%d.lua", group.script)})
		}
	}
	if _, err := readPotionRecords(records); err != nil {
		t.Fatal(err)
	}
	if _, err := readPotionRecords(records[1:]); err == nil {
		t.Fatal("accepted an incomplete set")
	}
	if _, err := readPotionRecords(append(records, records[0])); err == nil {
		t.Fatal("accepted a duplicate")
	}
	for i := range 7 {
		r := &records[0]
		before := *r
		r.attr = append([]byte(nil), r.attr...)
		switch i {
		case 0:
			r.attr[6] = 1
		case 1:
			r.attr = r.attr[:19]
		case 2:
			r.icon = 12001
		case 3:
			r.script = ""
		case 4:
			r.description = "Different effect"
		case 5:
			clear(r.attr[2:6])
		case 6:
			r.attr[18] = 0
		}
		if _, err := readPotionRecords(records); err == nil {
			t.Fatal("accepted changed item", i)
		}
		*r = before
	}
}

package rkassets

import (
	"fmt"
	"testing"
)

func TestV292CellGrowth(t *testing.T) {
	p := v292Pack(t, "DataSetup")
	all, err := p.ReadCellGrowth()
	if err != nil || len(all) != 18 {
		t.Fatal(len(all), err)
	}
	initial, err := p.ReadCellRoster()
	if err != nil {
		t.Fatal(err)
	}
	for i := range all {
		g := &all[i]
		if g.Class != initial[i].Class || g.Stats[0] != initial[i].CreatureAttributes || g.Level(0) != 1 {
			t.Fatalf("changed level 1 for %s", g.Class)
		}
		for j, c := range g.Stats {
			if c.DefeatCP <= 0 || c.DefeatCP != c.SummonCP/20 {
				t.Fatalf("%s level %d: unexpected defeat reward %d for %d CP", g.Class, j+1, c.DefeatCP, c.SummonCP)
			}
		}
		for j, xp := range g.Thresholds {
			if g.Level(xp-1) != j+1 || g.Level(xp) != j+2 || g.Stats[j+1].SummonCP < g.Stats[j].SummonCP {
				t.Fatalf("%s level %d, xp %d, stats %+v", g.Class, j+1, xp, g.Stats[j])
			}
		}
		if g.Level(9999999) != 99 {
			t.Fatalf("%s exceeded the table", g.Class)
		}
	}
	nak := &all[0]
	if nak.Thresholds[0] != 35 || nak.Thresholds[1] != 105 || nak.Thresholds[97] != 169785 || nak.Stats[1].Energy != 52 || nak.Stats[1].Attack != 94 || nak.Stats[1].SummonCP != 424 {
		t.Fatal("Nak experience or attributes read at the wrong offset")
	}
}

func TestV292SummonAssets(t *testing.T) {
	data := v292Pack(t, "DataSetup")
	roster, err := data.ReadCellRoster()
	if err != nil {
		t.Fatal(err)
	}
	records, err := data.itemRecords()
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[int]itemRecord)
	for _, item := range records {
		byID[item.id] = item
	}
	models := v292Pack(t, "ModelsSV")
	textures := v292Pack(t, "TexturesSV")
	ids := make(map[int]bool)
	for i, kind := range CellTypes() {
		id := 8000 + kind.Portrait
		item, ok := byID[id]
		if !ok || ids[id] || kind.Model() != item.model || item.tint != roster[i].Tint || kind.Class != roster[i].Class {
			t.Errorf("row, tint or model mismatch: %s (%d)", kind.Class, id)
		}
		ids[id] = true
		if _, ok := models.entries[kind.Model()]; !ok {
			t.Errorf("no mesh for %s", kind.Class)
		}
		for _, state := range []string{"charged", "uncharged"} {
			path := fmt.Sprintf("texturessv/ui/cells/%s_%d.tex", state, kind.Portrait)
			if _, ok := textures.entries[path]; !ok {
				t.Error("missing portrait", path)
			}
		}
	}
}

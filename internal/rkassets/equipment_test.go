package rkassets

import (
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestGearRecords(t *testing.T) {
	b := make([]byte, 45)
	b[0], b[1], b[2], b[10], b[12] = 31, 12, 50, 1, Ring
	binary.LittleEndian.PutUint16(b[22:], 65534)
	binary.LittleEndian.PutUint16(b[30:], 400)
	binary.LittleEndian.PutUint32(b[36:], math.Float32bits(-.03))
	sample := itemRecord{id: 7001, name: "Ring", icon: 7000, attr: b}
	gear, err := gearRecords([]itemRecord{sample})
	if err != nil {
		t.Fatal(err)
	}
	if len(gear) != 1 || gear[0].Bonus[GripPower] != -2 || gear[0].Bonus[MoveSpeed] != -.03 || gear[0].Bonus[CellCapacity] != 400 {
		t.Fatal(gear)
	}
	if _, err := gearRecords([]itemRecord{sample, sample}); err == nil {
		t.Fatal("duplicate record")
	}
	for _, i := range []int{0, 1, 6, 10, 11, 12, 40, 43} {
		old := b[i]
		b[i] = 255
		if _, err := gearRecords([]itemRecord{sample}); err == nil {
			t.Error("accepted invalid or ineligible offer", i)
		}
		b[i] = old
	}
	binary.LittleEndian.PutUint32(b[32:], 0x7fc00000)
	if _, err := gearRecords([]itemRecord{sample}); err == nil {
		t.Fatal("accepted non-finite speed")
	}
}

func TestV292Equipment(t *testing.T) {
	data, models, textures := v292Pack(t, "DataSetup"), v292Pack(t, "ModelsSV"), v292Pack(t, "TexturesSV")
	list, err := data.ReadEquipment()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 278 {
		t.Fatal(len(list), "gold offers")
	}
	byClass := map[string]int{}
	for _, v := range list {
		if !v.Fits(v.Class, v.Slot) || v.Fits("dummy", EquipmentSlots) || v.Fits(v.Class, -1) {
			t.Fatal(v)
		}
		byClass[v.Class]++
		if v.Slot < ArmorSlots {
			if _, ok := models.entries[v.Model]; !ok {
				t.Errorf("missing model %d: %s", v.ID, v.Model)
			}
		}
		if _, err := textures.TextureImage(fmt.Sprintf("texturessv/item/%d.tex", v.Icon)); err != nil {
			t.Errorf("%d icon %d: %v", v.ID, v.Icon, err)
		}
		switch v.ID {
		case 1001:
			if v.Level != 2 || v.Gold != 2700 || v.Bonus[CellDestruction] != 1 || v.Bonus[CellCapacity] != 100 || v.Bonus[EnergyPoints] != 6 || v.Fits("ninja", Helmet) {
				t.Error(v)
			}
		case 1201:
			if v.Bonus[ArmorPoints] != 3 || v.Slot != Shoulders {
				t.Error(v)
			}
		case 6000:
			if v.Bonus[CellCapacity] != 100 || v.Bonus[AttackSpeed] != .18 || v.Fits("mage", Ring) {
				t.Error(v)
			}
		case 6036:
			if v.CPDiscount != 15 || v.ChaosSeconds != 5 {
				t.Error(v)
			}
		case 7000:
			if v.Bonus[MoveSpeed] != .026 || v.Bonus[AttackSpeed] != .09 || !v.Fits("mage", Ring+2) {
				t.Error(v)
			}
		case 7003:
			if v.Bonus[AttackSpeed] != -.27 {
				t.Error(v)
			}
		}
	}
	if len(byClass) != 6 || byClass[""] != 33 {
		t.Error(byClass)
	}
	for key, n := range byClass {
		if key != "" && n != 49 {
			t.Fatal(byClass)
		}
	}
	t.Logf("%v", byClass)
}

func TestV292RefiningGems(t *testing.T) {
	gems, err := v292Pack(t, "DataSetup").ReadRefiningGems()
	if err != nil {
		t.Fatal(err)
	}
	textures := v292Pack(t, "TexturesSV")
	for n, want := range [...]RefiningGem{{13001, 13001, 1000, 4, "Mithril"}, {13004, 13004, 3000, 10, "Ereutel"}} {
		g := gems[n]
		if g != want {
			t.Fatal(g)
		}
		if _, err := textures.TextureImage(fmt.Sprintf("texturessv/item/%d.tex", g.Icon)); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int{0, 13002, 13003, 13005, 13006, 14001, 14003} {
		if _, ok := GoldGem(id); ok {
			t.Fatal("unavailable material", id)
		}
	}
}

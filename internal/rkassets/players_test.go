package rkassets

import (
	"math"
	"testing"
)

func TestAttributeTiers(t *testing.T) {
	g := AttributeGrowth{Base: 100, Gains: [3]float32{1, .47, .23}, Limit: 180}
	for n, want := range map[int]float32{-1: 100, 0: 100, 50: 150, 51: 150.47, 80: 164.1, 81: 164.33, 180: 187.1, 181: 187.1} {
		if math.Abs(float64(g.Value(n)-want)) > .00002 {
			t.Fatalf("%d: %f instead of %f", n, g.Value(n), want)
		}
	}
	if _, err := parsePlayerGrowth(make([]byte, 2979)); err == nil {
		t.Fatal("truncated player table accepted")
	}
}

func TestV292PlayerGrowth(t *testing.T) {
	p := v292Pack(t, "DataSetup")
	book, err := p.ReadPlayerGrowth()
	if err != nil || len(book) != 5 {
		t.Fatal(len(book), err)
	}
	for id, want := range map[string]int{"mage": 240, "ninja": 120, "blacksmith": 200, "battlebow": 180, "swordman": 200} {
		g := book[id]
		if g == nil || g.Stats[CellCapacity].Gains[0] != float32(want) {
			t.Fatal(id, g)
		}
		for exp, level := range map[int]int{0: 1, 46: 1, 47: 2, 132: 2, 133: 3, 13840: 19, 928155: 98, 928156: 99, 9999999: 99} {
			if g.Level(exp) != level {
				t.Fatalf("%s %d EXP, level %d want %d", id, exp, g.Level(exp), level)
			}
		}
		for _, a := range g.Stats {
			if a.Limit != 180 || a.Value(1) <= a.Base || a.Value(180) <= a.Value(80) {
				t.Fatal(id, a)
			}
		}
	}
	raw, err := p.ReadFile("datasetup/players.dat")
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []int{0, 144, 1000, 1392, 2976} {
		b := append([]byte(nil), raw...)
		clear(b[at : at+4])
		if _, err := parsePlayerGrowth(b); err == nil {
			t.Fatalf("accepted missing data at %d", at)
		}
	}
}

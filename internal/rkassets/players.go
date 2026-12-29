package rkassets

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Order of the ten assignable attributes in v292 players.dat. Capacity
// uses a short integer record instead of the four floats used elsewhere.
const (
	BasicPower = iota
	RangedPower
	SpecialPower
	GripPower
	CellDestruction
	ArmorPoints
	EnergyPoints
	MoveSpeed
	CellCapacity
	AttackSpeed
	AttributeCount
)

const PlayerLevelCap = 99

type AttributeGrowth struct {
	Base  float32
	Gains [3]float32
	Limit int
}

func (a AttributeGrowth) Value(points int) float32 {
	n := max(0, min(points, a.Limit))
	return a.Base + float32(min(n, 50))*a.Gains[0] +
		float32(max(0, min(n, 80)-50))*a.Gains[1] + float32(max(0, n-80))*a.Gains[2]
}

type PlayerGrowth struct {
	Stats [AttributeCount]AttributeGrowth
	// Index 0 is the threshold for level 2. The final sentinel isn't a
	// playable level, even when the hero keeps earning EXP at the cap.
	Thresholds [PlayerLevelCap - 1]int
}

func (g *PlayerGrowth) Level(exp int) int {
	for i, next := range g.Thresholds {
		if exp < next {
			return i + 1
		}
	}
	return PlayerLevelCap
}

func (p *XFS2) ReadPlayerGrowth() (map[string]*PlayerGrowth, error) {
	raw, err := p.ReadFile("datasetup/players.dat")
	if err != nil {
		return nil, err
	}
	return parsePlayerGrowth(raw)
}

func parsePlayerGrowth(raw []byte) (map[string]*PlayerGrowth, error) {
	ids := [...]string{"swordman", "battlebow", "blacksmith", "mage", "ninja"}
	// Five 176-byte hero records, five groups of six more floats, then
	// one cumulative EXP table per class, each with 99 uint32 entries.
	const stride = 176
	const start = len(ids) * (stride + 6*4)
	if len(raw) < start+len(ids)*PlayerLevelCap*4 {
		return nil, fmt.Errorf("players.dat: faltan datos del personaje")
	}
	out := make(map[string]*PlayerGrowth, len(ids))
	for i, id := range ids {
		g := &PlayerGrowth{}
		r := raw[i*stride : (i+1)*stride]
		for j := range g.Stats {
			size := 4
			if j == CellCapacity {
				size = 2
			}
			read := func() float32 {
				b := r[:size]
				r = r[size:]
				if size == 2 {
					return float32(binary.LittleEndian.Uint16(b))
				}
				return math.Float32frombits(binary.LittleEndian.Uint32(b))
			}
			a := AttributeGrowth{Base: read(), Gains: [3]float32{read(), read(), read()}}
			a.Limit = int(binary.LittleEndian.Uint16(r))
			r = r[2:]
			if !(a.Base >= 0 && a.Base < 65536) || a.Base == 0 && j != CellDestruction ||
				!(a.Gains[0] > a.Gains[1] && a.Gains[1] > a.Gains[2] && a.Gains[2] > 0 && a.Gains[0] <= 1000) ||
				a.Limit < 80 || a.Limit > 500 {
				return nil, fmt.Errorf("players.dat: atributo %d inválido para %s", j, id)
			}
			g.Stats[j] = a
		}
		table := raw[start+i*PlayerLevelCap*4:]
		prev := 0
		for j := range g.Thresholds {
			next := int(binary.LittleEndian.Uint32(table[j*4:]))
			if next <= prev || next >= 9999999 {
				return nil, fmt.Errorf("players.dat: EXP inválida para %s nivel %d", id, j+2)
			}
			prev, g.Thresholds[j] = next, next
		}
		if binary.LittleEndian.Uint32(table[len(g.Thresholds)*4:]) != 9999999 {
			return nil, fmt.Errorf("players.dat: tabla de EXP inválida para %s", id)
		}
		out[id] = g
	}
	return out, nil
}

package rkassets

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
)

// Sector contains brush-local geometry, without an entity placement. Keeping
// sectors separate avoids superimposing moving brushes at a fictitious origin.
type Sector struct {
	Points [][3]float32
	Edges  [][2]int
}

// WorldSectors locates the consecutive VTXs, PLNs, EDGs, BPOs records from
// Serious Engine BrushIO. This is an inspection view, not a WLD world loader.
func WorldSectors(data []byte) ([]Sector, error) {
	start := bytes.Index(data, []byte("WRLD"))
	if start < 0 {
		return nil, errors.New("no se encontró la firma WRLD")
	}
	var sectors []Sector
	for pos := start + 4; pos < len(data); {
		offset := bytes.Index(data[pos:], []byte("VTXs"))
		if offset < 0 {
			break
		}
		pos += offset + 4
		c := cursor{data: data[pos:]}
		n := c.count(2_000_000)
		points := c.take(n * 24)
		if string(c.take(4)) != "PLNs" {
			continue
		}
		c.take(c.count(2_000_000) * 32)
		if string(c.take(4)) != "EDGs" {
			continue
		}
		e := c.count(2_000_000)
		edges := c.take(e * 8)
		if string(c.take(4)) != "BPOs" || n == 0 || e == 0 {
			continue
		}
		s := Sector{Points: make([][3]float32, n), Edges: make([][2]int, e)}
		for i := range s.Points {
			for j := range s.Points[i] {
				v := math.Float64frombits(binary.LittleEndian.Uint64(points))
				if math.IsNaN(v) || math.Abs(v) > math.MaxFloat32 {
					return nil, errors.New("coordenada de sector no válida")
				}
				s.Points[i][j] = float32(v)
				points = points[8:]
			}
		}
		for i := range s.Edges {
			for j := range s.Edges[i] {
				v := binary.LittleEndian.Uint32(edges)
				if v >= uint32(n) {
					return nil, errors.New("arista fuera del sector")
				}
				s.Edges[i][j] = int(v)
				edges = edges[4:]
			}
		}
		sectors = append(sectors, s)
		pos = len(data) - len(c.data)
	}
	if len(sectors) == 0 {
		return nil, errors.New("este WLD no contiene sectores de geometría reconocibles")
	}
	return sectors, nil
}

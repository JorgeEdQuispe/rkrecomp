package rkassets

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// These fixtures are generated locally and contain no game assets.
func put(t *testing.T, b *bytes.Buffer, values ...any) {
	t.Helper()
	for _, value := range values {
		if err := binary.Write(b, binary.LittleEndian, value); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBrushNormalsAcrossTextureSeam(t *testing.T) {
	ground := &Mesh{Normals: [][3]float32{{0, 1, 0}, {0, 0, 1}}}
	slope := &Mesh{Normals: [][3]float32{{.6, .8, 0}}}
	smoothSector([][]brushCorner{{
		{ground, 0, ground.Normals[0]}, {ground, 1, ground.Normals[1]}, {slope, 0, slope.Normals[0]},
	}})
	if ground.Normals[0] != slope.Normals[0] || ground.Normals[0][0] <= 0 || ground.Normals[1] != [3]float32{0, 0, 1} {
		t.Fatal("lost slope continuity or hard wall edge", ground.Normals, slope.Normals)
	}
}

func TestMeshSurfaceIndices(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("MESH")
	put(t, &b, []uint32{16, 0, 1, 4, 1, 1, 0, 0, 0, 0}, float32(10), uint32(0))
	put(t, &b, [4][3]float32{{}, {1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, [12]float32{})
	put(t, &b, uint32(0), [8]float32{}, []uint32{0, 0, 1, 3, 1})
	offset := b.Len()
	put(t, &b, []uint16{0, 1, 2}, uint32(0), uint32(0))
	m, err := ReadMesh16(b.Bytes())
	if err != nil || len(m.Triangles) != 1 || m.Triangles[0] != [3]int{1, 2, 3} {
		t.Fatalf("surface-relative triangle: %v, %v", m, err)
	}
	for i := 0; i < b.Len(); i++ {
		if _, err := ReadMesh16(b.Bytes()[:i]); err == nil {
			t.Fatalf("accepted truncated geometry at byte %d", i)
		}
	}
	b.Bytes()[offset] = 3
	if _, err := ReadMesh16(b.Bytes()); err == nil {
		t.Fatal("accepted index outside surface")
	}
}

func TestWLDRequiresConsecutiveSectorRecords(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("WRLD...VTXs...not a sector...VTXs")
	put(t, &b, uint32(2), [6]float64{0, 0, 0, 1, 2, 3})
	b.WriteString("PLNs")
	put(t, &b, uint32(1), [4]float64{})
	b.WriteString("EDGs")
	put(t, &b, []uint32{1, 1, 0})
	b.WriteString("BPOs")
	sectors, err := WorldSectors(b.Bytes())
	if err != nil || len(sectors) != 1 || sectors[0].Edges[0] != [2]int{1, 0} || sectors[0].Points[1][2] != 3 {
		t.Fatalf("sector geometry: %v, %v", sectors, err)
	}
	if _, err := WorldSectors(b.Bytes()[:b.Len()-1]); err == nil {
		t.Fatal("recognized an incomplete sector")
	}
}

func TestWorldBasePlacementUsesEntityID(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("ENs2")
	put(t, &b, uint32(2), uint32(9), uint32(0), [6]float32{-8, 0, 1}, uint32(2), uint32(1), [6]float32{7, 2, 3})
	b.WriteString("ENT4")
	put(t, &b, uint32(2), uint32(0))
	b.WriteString("ENT4")
	put(t, &b, uint32(9), uint32(64), uint32(4), [4]uint32{}, [9]float32{1, 0, 0, 0, 1, 0, 0, 0, 1}, uint32(13))
	b.WriteString("PRPS")
	names := []string{"classes/worldbase.ecl", "classes/playermarker.ecl"}
	var arena Arena
	places, err := arena.readPlacements(b.Bytes(), names)
	starts := arena.Starts
	if err != nil || len(places) != 1 || places[13].position != [3]float32{-8, 0, 1} || len(starts) != 1 || starts[0] != [3]float32{7, 2, 3} {
		t.Fatalf("placements %v starts %v: %v", places, starts, err)
	}
	if _, err := arena.readPlacements(b.Bytes()[:b.Len()-1], names); err == nil {
		t.Fatal("accepted truncated WorldBase record")
	}
}

func TestPropUsesInstanceTextureAndSeparateBrush(t *testing.T) {
	names := []string{"object.smc", "screen.bm", "glass.tex", "solid.bm"}
	for _, version := range []string{"MI03", "MI3A"} {
		var b bytes.Buffer
		b.WriteString(version + "MISF")
		put(t, &b, uint32(0), uint32(0), uint32(0), [3]float32{2, 3, 4}, uint32(0xffffffff))
		b.WriteString("MSHI")
		put(t, &b, uint32(1))
		b.WriteString("MESH")
		put(t, &b, uint32(1))
		b.WriteString("MITS")
		put(t, &b, uint32(1))
		b.WriteString("TITX")
		put(t, &b, uint32(2), uint32(5))
		b.WriteString("Glass")
		if version == "MI3A" {
			b.WriteString("BRSI")
			put(t, &b, uint32(1))
			b.WriteString("MESH")
			put(t, &b, uint32(3))
		}
		b.WriteString("SKEL")
		placement := brushPlacement{position: [3]float32{1, 2, 3}, matrix: [3][3]float32{{0, 0, 1}, {0, 1, 0}, {-1, 0, 0}}}
		prop, err := readWorldProp(&cursor{data: b.Bytes()}, names, placement)
		if err != nil || len(prop.visible) != 1 || prop.visible[0].path != "screen.bm" || prop.visible[0].textures["glass"] != "glass.tex" {
			t.Fatalf("%s: %+v, %v", version, prop, err)
		}
		if version == "MI3A" && (len(prop.brushes) != 1 || prop.brushes[0] != "solid.bm") || version == "MI03" && len(prop.brushes) != 0 {
			t.Fatalf("%s brushes: %v", version, prop.brushes)
		}
		if got := prop.transform.point([3]float32{1, 2, 3}); got != [3]float32{13, 8, 1} {
			t.Fatalf("placement: %v", got)
		}
		if _, err := readWorldProp(&cursor{data: b.Bytes()[:b.Len()-1]}, names, placement); err == nil {
			t.Fatal("accepted incomplete model instance")
		}
	}
}

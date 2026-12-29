package rkassets

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// StageD contains sliding door leaves and bridges that bank around their
// local Z axis. Their ENs2 poses and linked MovingBrushMarkers share world
// coordinates with the static mesh; speed is seconds per marker segment.
type BrushMotion struct {
	Pivot, Axis, Offset [3]float32
	Degrees, Seconds    float32
}
type brushMarker struct {
	pos, angle [3]float32
	next       int
	seconds    float32
}

func markerProperty(record []byte, tag [4]byte) (uint32, bool) {
	i := bytes.Index(record, tag[:])
	if i < 0 || i+8 > len(record) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(record[i+4:]), true
}

func readBrushMarker(data []byte, pos, angle [3]float32) (brushMarker, error) {
	i := bytes.LastIndex(data, []byte("PRPS"))
	if i < 0 {
		return brushMarker{}, fmt.Errorf("marcador móvil sin propiedades")
	}
	props := data[i+4:]
	next, ok := markerProperty(props, [4]byte{7, 2, 202, 0})
	speed, valid := markerProperty(props, [4]byte{3, 2, 102, 0})
	if !ok || !valid {
		return brushMarker{}, fmt.Errorf("marcador móvil incompleto")
	}
	return brushMarker{pos, angle, int(int32(next)), math.Float32frombits(speed)}, nil
}

func motionBetween(p brushPlacement, markers map[int]brushMarker) (BrushMotion, error) {
	first, ok := markers[p.marker]
	end, linked := markers[first.next]
	if !ok || !linked {
		return BrushMotion{}, fmt.Errorf("brush %s sin destino", p.door)
	}
	m := BrushMotion{Pivot: p.position, Seconds: p.seconds}
	if end.seconds > 0 {
		m.Seconds = end.seconds
	}
	if m.Seconds <= 0 || math.IsNaN(float64(m.Seconds)) || math.IsInf(float64(m.Seconds), 0) {
		return m, fmt.Errorf("tiempo no válido en %s", p.door)
	}
	for j := range m.Offset {
		m.Offset[j] = end.pos[j] - first.pos[j]
		m.Axis[j] = p.matrix[j][2]
	}
	m.Degrees = float32(math.Remainder(float64(end.angle[2]-first.angle[2]), 360))
	return m, nil
}

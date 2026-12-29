package rkassets

import "testing"

func TestV292StageStarts(t *testing.T) {
	p := v292Pack(t, "DataSetup")
	counts := [5]int{0, 1}
	for id := 1; id <= 48; id++ {
		if id == 4 {
			continue
		}
		m, err := p.ReadWaveStage(id)
		if err != nil {
			t.Fatal(err)
		}
		n := len(m.Starts)
		if n < 1 || n > 4 || m.Starts[0].Position != m.Start || m.Starts[0].Heading != m.Heading {
			t.Fatal(id, m.Starts)
		}
		counts[n]++
		if id == 45 && (n != 2 || m.Starts[0].Position[0] < 60 || m.Starts[1].Position[0] > -60) {
			t.Fatal("opposite rooms", m.Starts)
		}
	}
	if counts != [5]int{0, 15, 18, 10, 5} {
		t.Fatal(counts)
	}
}

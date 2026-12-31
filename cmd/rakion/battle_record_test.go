package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type brokenRecording struct{}

func (brokenRecording) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

type recordingChunks struct {
	data bytes.Buffer
	max  int
}

func (c *recordingChunks) Write(p []byte) (int, error) {
	c.max = max(c.max, len(p))
	return c.data.Write(p)
}

func TestCPURecordingChunks(t *testing.T) {
	// A long export must not build the entire JSON archive in one write.
	b := cpuBook{Maps: map[string]cpuTerrain{"Cage": {Plan: []byte{1, 2, 3}}}}
	data := bytes.Repeat([]byte{7}, 32<<10)
	for i := 0; i < 32; i++ {
		b.Games = append(b.Games, cpuGame{CSV: "Ninja </script> & Mago\n", Data: data[:len(data)-i]})
	}
	var w recordingChunks
	if err := b.write(&w); err != nil {
		t.Fatal(err)
	}
	if w.max > 128<<10 {
		t.Fatalf("whole archive sent in one block of %d bytes", w.max)
	}
	raw, err := json.Marshal(&b)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(routePage, "@@DATOS@@", string(raw)+"\n", 1)
	if w.data.String() != want {
		t.Fatal("chunked export changed the embedded JSON")
	}
}

func TestCPURecordingFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Prueba #1 con ñ y %")
	var b cpuBook
	if _, err := b.save(dir); err == nil {
		t.Fatal("saved an empty recording")
	}
	const score = "Nombre</script><script>bad()</script>\n"
	b.Games = []cpuGame{{CSV: score, Data: []byte{1, 2, 3}}}
	b.failed = true
	if err := b.write(io.Discard); err == nil {
		t.Fatal("saved a partial series")
	}
	b.failed = false
	if b.write(brokenRecording{}) == nil {
		t.Fatal("ignored a write error")
	}
	first, err := b.save(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := b.save(dir)
	if err != nil || first == second || !strings.HasPrefix(first, "file:///") || strings.ContainsAny(first, "# ") {
		t.Fatal(first, second, err)
	}
	files, err := os.ReadDir(filepath.Join(dir, "recorridos"))
	if err != nil || len(files) != 2 {
		t.Fatal("stray file or missing export", files, err)
	}
	for _, link := range []string{first, second} {
		u, err := url.Parse(link)
		if err != nil || !strings.HasSuffix(u.Path, ".html") || !strings.Contains(u.Path, filepath.Base(dir)) {
			t.Fatal(link, err)
		}
		page, err := os.ReadFile(filepath.Join(dir, "recorridos", filepath.Base(u.Path)))
		if err != nil {
			t.Fatal(err)
		}
		_, body, ok := strings.Cut(string(page), `id="archive">`)
		raw, _, closed := strings.Cut(body, "</script>")
		var restored cpuBook
		if !ok || !closed || strings.Contains(string(page), "@@DATOS@@") ||
			json.Unmarshal([]byte(raw), &restored) != nil || len(restored.Games) != 1 ||
			restored.Games[0].CSV != score || !bytes.Equal(restored.Games[0].Data, b.Games[0].Data) {
			t.Fatal("invalid or unescaped recording")
		}
	}
}

func TestCPUImpactSources(t *testing.T) {
	a := testBattle(golemBattle)
	// Recording is completely optional in player battles and in batches.
	a.recordImpact(0, 1, 4, nil, nil)
	if a.trace != nil {
		t.Fatal("unrequested trace")
	}
	a.trace = &cpuTrace{}
	golem := &a.field.enemies[a.gold]
	golem.name = "Gólem dorado"
	unit := &stageCreature{cellSlot: 1, cellOwner: 2, class: "nak"}
	unit.enemyHP = 13
	a.recordImpact(0, 1, 0, nil, nil)
	a.recordImpact(-1, -1, 5, golem, unit)
	a.recordImpact(-1, 1, 9, unit, nil)
	a.players[0].body.level.duel.playerHP = 0
	a.recordImpact(lavaSource, 0, 15, nil, nil)
	hits := a.trace.pending
	if len(hits) != 3 || hits[0].From != 0 || hits[0].By != golem.name || hits[0].To != 3 || hits[0].Unit != cellLabel("nak") || hits[0].Down ||
		hits[1].From != 3 || hits[1].By != hits[0].Unit || hits[1].To != 2 || hits[1].Unit != "" ||
		hits[2] != (cpuImpact{To: 1, Amount: 15, By: "Lava", Down: true}) {
		t.Fatal(hits)
	}
}

func TestV292CPURecording(t *testing.T) {
	var host scene
	initCageScene(t, &host)
	f := cpuFixture{mode: battleModeIndex(leaderBattle), seats: 4, rounds: 2}
	for i := range f.seats {
		f.line[i] = botSlot{lead: i >= 2, classNumber: i + 1, difficulty: veteranBot}
	}
	x, err := f.start(&host, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer x.close()
	var book cpuBook
	var csv strings.Builder
	if err := x.simulateSeries(&csv, 1, &book); err != nil {
		t.Fatal(err)
	}
	if len(book.Maps) != 1 || len(book.Games) != f.rounds || x.world.level.waves.battle.trace != nil {
		t.Fatal("incomplete export or retained a live recording")
	}
	terrain := book.Maps[arenas[f.arena]]
	if img, err := png.Decode(bytes.NewReader(terrain.Plan)); err != nil || img.Bounds().Empty() {
		t.Fatal("bad terrain", err)
	}
	lines := strings.Split(csv.String(), "\n")
	for i, game := range book.Games {
		r, err := gzip.NewReader(bytes.NewReader(game.Data))
		if err != nil {
			t.Fatal(err)
		}
		var trace cpuTrace
		if err = json.NewDecoder(r).Decode(&trace); err != nil {
			t.Fatal(err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if trace.Leaders != [2]int{3, 4} || len(trace.Frames) < 2 || trace.Frames[0].T != 0 {
			t.Fatal("missing starting state", trace.Leaders)
		}
		if len(lines) != 2+f.rounds*f.seats || !strings.HasPrefix(game.CSV, lines[0]+"\n") {
			t.Fatal("score header")
		}
		for j := range f.seats {
			if !strings.Contains(game.CSV, "1;"+strings.SplitN(lines[1+i*f.seats+j], ";", 2)[1]+"\n") {
				t.Fatal("different CSV in recording")
			}
		}
		var damage, kills, deaths [4]int
		for k, frame := range trace.Frames {
			if k > 0 {
				dt := frame.T - trace.Frames[k-1].T
				if dt < 1 || dt > 101 {
					t.Fatal("timer jump", dt)
				}
			}
			if len(frame.Actors) != f.seats {
				t.Fatal("lost seats")
			}
			for _, h := range frame.Impacts {
				if h.Amount <= 0 || h.From < 1 || h.From > f.seats || h.To < 1 || h.To > f.seats {
					t.Fatal("invalid impact", h)
				}
				damage[h.From-1] += h.Amount
				if h.Down && h.Unit == "" {
					kills[h.From-1]++
					deaths[h.To-1]++
				}
			}
			for j, a := range frame.Actors {
				if a.Damage != damage[j] || a.Kills != kills[j] || a.Deaths != deaths[j] || trace.Labels[a.Action] == "" ||
					a.X < terrain.Bounds[0] || a.Z < terrain.Bounds[1] || a.X > terrain.Bounds[0]+terrain.Bounds[2] || a.Z > terrain.Bounds[1]+terrain.Bounds[3] {
					t.Fatal("recording differs from fight", i, k, j, a)
				}
			}
		}
		if deaths[2]+deaths[3] != 1 {
			t.Fatal("missing leader defeat", deaths)
		}
	}
}

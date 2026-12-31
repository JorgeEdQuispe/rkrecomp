package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

//go:embed recorrido.html
var routePage string

// Keep the live round uncompressed. Earlier rounds only retain their
// compressed data and the final score, never a scene or a fighter.
type cpuBook struct {
	Maps   map[string]cpuTerrain
	Games  []cpuGame
	failed bool
}

type cpuGame struct {
	CSV  string
	Data []byte
	// Only local team comparisons include orders. Normal exhibitions
	// keep the original recording format and both teams act freely.
	Plan   string     `json:",omitempty"`
	Orders []cpuOrder `json:",omitempty"`
}

type cpuOrder struct {
	T          int // clock in milliseconds, including changes of target
	Key, Label string
}

type cpuTrace struct {
	Frames  []cpuMoment
	Labels  []string
	Leaders [2]int // one-based seats, zero if the mode has no leaders
	ticks   int
	index   map[string]int
	pending []cpuImpact
}

type cpuMoment struct {
	T       int // elapsed milliseconds in the actual fight
	Score   [2]int
	Carrier int // one-based, zero when nobody has the golden sword
	Actors  []cpuActor
	Units   []cpuUnit   `json:",omitempty"`
	Impacts []cpuImpact `json:",omitempty"`
}

// Integer coordinates in centimetres preserve the jumps and platforms
// while keeping long recordings compact. Labels repeat across seats.
type cpuActor struct {
	X, Y, Z                        int
	HP, Armor                      int
	Kills, Deaths, Assists, Damage int
	Casts, Heals, Action, Target   int
	Chaos                          bool
	Objective, CellKills           int `json:",omitempty"`
}

type cpuUnit struct {
	X, Z, HP int
	Owner    int // summoner, or 0 for gold and -1 / -2 for the two masters
	Name     int
}

// A seat is one-based. A creature carries its owner's seat as well as
// its name. Neutral attackers (golems and lava) have no credited seat.
type cpuImpact struct {
	From, To, Amount int
	By, Unit         string `json:",omitempty"`
	Down             bool   `json:",omitempty"`
}

func recordedUnit(c *stageCreature) (int, string) {
	if c.cellSlot > 0 {
		return c.cellOwner + 1, cellLabel(c.class)
	}
	return 0, c.name
}

// Observe the resolved hit, not the bot's current aim. A projectile or
// a summoned creature can hit someone else after a change of target.
func (a *arenaBattle) recordImpact(from, to, amount int, source, target *stageCreature) {
	if a.trace == nil || amount <= 0 {
		return
	}
	h := cpuImpact{From: from + 1, To: to + 1, Amount: amount}
	if source != nil {
		h.From, h.By = recordedUnit(source)
	} else if from == lavaSource {
		h.From, h.By = 0, "Lava"
	}
	if target != nil {
		h.To, h.Unit = recordedUnit(target)
		h.Down = target.enemyHP == 0
	} else {
		h.Down = a.players[to].body.level.duel.playerHP <= 0
	}
	a.trace.pending = append(a.trace.pending, h)
}

func (t *cpuTrace) label(name string) int {
	if id, ok := t.index[name]; ok {
		return id
	}
	id := len(t.Labels)
	t.Labels = append(t.Labels, name)
	t.index[name] = id
	return id
}

func newCPUTrace(a *arenaBattle) *cpuTrace {
	t := &cpuTrace{index: make(map[string]int)}
	if a.mode == leaderBattle {
		for i := range t.Leaders {
			t.Leaders[i] = a.leader(i) + 1
		}
	}
	t.capture(a)
	return t
}

// The clock is the simulation's, independent of the camera, refresh rate
// and speed. Keep additional samples on impacts, summons and respawns.
func (t *cpuTrace) step(a *arenaBattle) {
	t.ticks++
	last := &t.Frames[len(t.Frames)-1]
	if len(t.pending) == 0 && t.ticks%(exhibitionHz/10) != 0 && !a.field.finished && last.Carrier == a.carrier+1 {
		changed := false
		for i := range a.players {
			p := &a.players[i]
			g := p.body.level
			r := &last.Actors[i]
			if g.duel.playerHP != r.HP || g.duel.playerArmor != r.Armor || p.kills != r.Kills ||
				p.deaths != r.Deaths || p.cellCasts != r.Casts || g.blessings.casts != r.Heals ||
				p.damage != r.Damage || (p.body.activeActor() != p.body.actor) != r.Chaos {
				changed = true
				break
			}
		}
		if !changed {
			return
		}
	}
	t.capture(a)
}

func cpuCM(n float32) int { return int(math.Round(float64(n) * 100)) }

func (t *cpuTrace) capture(a *arenaBattle) {
	f := cpuMoment{T: int(math.Round(float64(a.field.elapsed) * 1000)), Score: a.score, Carrier: a.carrier + 1, Actors: make([]cpuActor, len(a.players))}
	f.Impacts, t.pending = t.pending, nil
	for i := range a.players {
		p := &a.players[i]
		b := p.body
		g := b.level
		f.Actors[i] = cpuActor{
			X: cpuCM(b.pos.X), Y: cpuCM(b.pos.Y), Z: cpuCM(b.pos.Z),
			HP: g.duel.playerHP, Armor: g.duel.playerArmor,
			Kills: p.kills, Deaths: p.deaths, Assists: p.assists, Damage: p.damage,
			Objective: p.objectiveDamage, CellKills: p.cellKills,
			Casts: p.cellCasts, Heals: g.blessings.casts, Chaos: b.activeActor() != b.actor,
			Action: t.label(p.exhibitionAction()), Target: t.label(p.exhibitionTarget()),
		}
	}
	for i := range a.field.enemies {
		c := &a.field.enemies[i]
		if c.enemyHP <= 0 {
			continue
		}
		owner, label := recordedUnit(c)
		if c.cellSlot == 0 {
			if a.mode != golemBattle {
				continue
			}
			switch i {
			case a.gold:
				if a.carrier >= 0 || a.openMasters {
					continue
				}
			case a.masters[0]:
				owner = -1
			case a.masters[1]:
				owner = -2
			default:
				continue
			}
		}
		f.Units = append(f.Units, cpuUnit{cpuCM(c.pos.X), cpuCM(c.pos.Z), c.enemyHP, owner, t.label(label)})
	}
	t.Frames = append(t.Frames, f)
}

func (b *cpuBook) add(a *arenaBattle, t *cpuTrace) error {
	var csv strings.Builder
	if err := a.writeCPUScore(&csv, 1); err != nil {
		return err
	}
	var data bytes.Buffer
	zip := gzip.NewWriter(&data)
	if err := json.NewEncoder(zip).Encode(t); err != nil {
		return err
	}
	if err := zip.Close(); err != nil {
		return err
	}
	if b.Maps == nil {
		b.Maps = make(map[string]cpuTerrain)
	}
	name := arenas[a.arena]
	if _, ok := b.Maps[name]; !ok {
		terrain, err := a.cpuTerrain()
		if err != nil {
			return err
		}
		b.Maps[name] = terrain
	}
	b.Games = append(b.Games, cpuGame{CSV: csv.String(), Data: data.Bytes()})
	return nil
}

func (b *cpuBook) write(w io.Writer) error {
	if b.failed || len(b.Games) == 0 {
		return fmt.Errorf("recorrido incompleto")
	}
	top, bottom, ok := strings.Cut(routePage, "@@DATOS@@")
	if !ok {
		return fmt.Errorf("falta la plantilla de recorridos")
	}
	if _, err := io.WriteString(w, top); err != nil {
		return err
	}
	// Marshal one game at a time. Encoding the entire book also builds
	// a second, base64-expanded copy of every recording in a long batch.
	maps, err := json.Marshal(b.Maps)
	if err != nil {
		return err
	}
	var chunk bytes.Buffer
	chunk.WriteString(`{"Maps":`)
	chunk.Write(maps)
	chunk.WriteString(`,"Games":[`)
	// Reuse this buffer, including the CSV's default JSON/HTML escaping.
	enc := json.NewEncoder(&chunk)
	for i := range b.Games {
		if i != 0 {
			chunk.WriteByte(',')
		}
		if err := enc.Encode(&b.Games[i]); err != nil {
			return err
		}
		// Encode appends a newline. Only the complete archive has one.
		chunk.Truncate(chunk.Len() - 1)
		if _, err := chunk.WriteTo(w); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(w, "]}\n"); err != nil {
		return err
	}
	_, err = io.WriteString(w, bottom)
	return err
}

func (b *cpuBook) save(dir string) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("no se encontró la carpeta de configuración")
	}
	dir, err := filepath.Abs(filepath.Join(dir, "recorridos"))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "arena-*.html")
	if err != nil {
		return "", err
	}
	err = b.write(f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	path := filepath.ToSlash(f.Name())
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String(), nil
}

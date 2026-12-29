package rkassets

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBattleMap(t *testing.T) {
	const example = `{
Stage : type = [Battle]
name = [Room]
mapid=[220]
map=[LevelsSV\Room\Room.wld]
usablemode=[DEATHMATCH,TeamDeath,teamdeath]
player_min_number=[2]
player_max_number=[10]
time_limit=[600]
}`
	b, err := parseBattleMap(example)
	if err != nil || b.Name != "Room" || !reflect.DeepEqual(b.Modes, []string{"deathmatch", "teamdeath"}) {
		t.Fatal(b, err)
	}
	for from, to := range map[string]string{"Room.wld": "Cage.wld", "220": "256", "Battle": "Stage", "600": "0", "[2]": "[12]", "DEATHMATCH,TeamDeath,teamdeath": "other"} {
		if _, err := parseBattleMap(strings.Replace(example, from, to, 1)); err == nil {
			t.Errorf("accepted invalid %s", from)
		}
	}
}

func v292Pack(t *testing.T, name string) *XFS2 {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("set RAKION_TEST_V292 to the game directory")
	}
	f, err := os.Open(filepath.Join(dir, name+".xfs"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	p, err := OpenXFS2(f, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestV292BattleSites(t *testing.T) {
	setup := v292Pack(t, "DataSetup")
	maps, err := setup.ReadBattles()
	if err != nil {
		t.Fatal(err)
	}
	if len(maps) != 15 {
		t.Fatalf("%d arenas", len(maps))
	}
	levels, tex, models := v292Pack(t, "LevelsSV"), v292Pack(t, "TexturesSV"), v292Pack(t, "ModelsSV")
	totals := map[string]int{}
	for key, m := range maps {
		raw, err := levels.ReadFile(m.World)
		if err != nil {
			t.Fatal(err)
		}
		a, err := ReadArena(raw, tex, models)
		if err != nil {
			t.Fatal(key, err)
		}
		s := a.Battle
		t.Log(key, m.ID, m.Modes, len(s.Blue), len(s.Red), len(s.Solo), len(a.Teleports))
		if m.Limit != 600 || m.Minimum != 2 || m.Maximum != 10 || len(s.Blue) < 5 || len(s.Red) < 5 {
			t.Error(key, "invalid capacity")
		}
		for _, mode := range m.Modes {
			totals[mode]++
			if mode == "golem" && (s.BlueMaster == nil || s.RedMaster == nil || s.Gold == nil) {
				t.Error(key, "missing golem sites")
			}
			if mode == "deathmatch" && len(s.Solo) < m.Maximum {
				t.Error(key, "missing individual sites")
			}
		}
	}
	if !reflect.DeepEqual(totals, map[string]int{"teamdeath": 12, "deathmatch": 9, "boss": 10, "golem": 10}) {
		t.Error(totals)
	}
}

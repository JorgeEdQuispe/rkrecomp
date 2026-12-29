package rkassets

import "testing"

func TestV292Tutorials(t *testing.T) {
	p := v292Pack(t, "DataSetup")
	for index, name := range tutorialKeys {
		t.Run(name, func(t *testing.T) {
			stage, err := p.ReadTutorial(name)
			if err != nil {
				t.Fatal(err)
			}
			if stage.ID != 250+index || stage.Tutorial != name || stage.First == "" || len(stage.Ranks) != 0 {
				t.Fatal("tutorial header", stage.ID, stage.Tutorial, stage.First)
			}
			var count, win, exercises, checks int
			for _, e := range stage.Events {
				switch e.Action {
				case "win":
					win++
				case "player npccheck":
					checks++
				case "player check", "control check", "damage check":
					exercises++
				}
				count += len(e.Spawns)
			}
			t.Logf("%d events, %d enemies, %d exercises, %d CP", len(stage.Events), count, exercises, stage.Cells[0].SummonCP)
			if win != 1 {
				t.Fatal("no unique finish")
			}
			if name == "stage" {
				if count != 12 || stage.Limit != 600 || stage.Start == [3]float32{} {
					t.Fatal("temple", count, stage.Start)
				}
			} else if count != 11 || checks != 1 || stage.Limit != 900 || exercises < 11 || stage.Cells[0].Class != "taurus" || stage.Cells[0].Level != 50 {
				t.Fatal("class tutorial", count, checks, exercises)
			}
		})
	}
}
func TestInvalidTutorialControls(t *testing.T) {
	m := WaveStage{Tutorial: "mage"}
	for _, text := range []string{"yaw = 1", "jump = 0", "move left = -1", "turn up = NaN", "zoom in = 5.0.0", ""} {
		if m.readExercise(&StageEvent{Action: "control check", Target: text}, nil, nil) == nil {
			t.Errorf("accepted %s", text)
		}
	}
}

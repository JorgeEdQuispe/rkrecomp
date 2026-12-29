package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestCellProjectileHitsCover(t *testing.T) {
	for _, fps := range []int{20, 30, 60, 120, 240} {
		for _, blocked := range []bool{false, true} {
			g := &geometry{collisionMeshes: []collisionMesh{}}
			s := &scene{level: g}
			if blocked {
				faces := appendFace(nil, rl.NewVector3(-2, -2, -3), rl.NewVector3(2, -2, -3), rl.NewVector3(0, 4, -3))
				g.staticCollision = buildCollisionTree(faces)
			}
			foe, _ := stageOpponent("blazer")
			shot := &cellStrike{
				kind: cellFire, clip: foe.attack, duration: 1, release: .25,
				start: rl.NewVector3(0, 1, -6), target: rl.NewVector3(0, .7, 0), arc: .5,
			}
			d := &encounter{pos: shot.start, stageFoe: &foe, cellStrike: shot, attackWindup: 1}
			d.danger = combatSample{origin: shot.target, reach: 1}
			body := func() []contactBox {
				return []contactBox{alignedBox(rl.NewVector3(0, .7, 0), rl.NewVector3(.3, .7, .3))}
			}
			hits, flashes := 0, 0
			for i := 0; d.attackWindup > 0 && i <= fps; i++ {
				last := d.dangerLeft
				d.stepEnemy(s, rl.Vector3{}, true, 1/float32(fps), body, func(int, contactBox) { hits++ })
				if d.dangerLeft > last {
					flashes++
				}
				if d.attackWindup > .751 && shot.launched {
					t.Fatal("attack fired before its release")
				}
			}
			if !shot.launched || !shot.landed || shot.blocked != blocked || flashes != 1 || hits != 1 && !blocked || hits != 0 && blocked {
				t.Errorf("%d FPS, wall=%v, hits=%d, flashes=%d, shot=%+v", fps, blocked, hits, flashes, shot)
			}
			if blocked && (abs32(shot.target.Z+3) > .001 || abs32(shot.target.Y-1.35) > .01) {
				t.Errorf("%d FPS, wall impact at %v", fps, shot.target)
			}
		}
	}
}

func TestV292CellAttackMarkers(t *testing.T) {
	withPracticeHeroes(t, []int{0}, func(t *testing.T, s *scene) {
		seen := [cellMissiles]bool{}
		for _, target := range practiceTargets() {
			if target.foe.character {
				continue
			}
			s.pos, s.jumping = rl.Vector3{}, false
			if err := s.startTargetEncounter(false, &target); err != nil {
				t.Fatal(err)
			}
			d := &s.level.duel
			d.aim = s.pos
			foe := *d.foe()
			clips := []string{foe.attack}
			if creatureFamily(foe.name) == "golem" {
				clips = append(clips, "ThrowStone")
			}
			for _, clip := range clips {
				foe.attack = clip
				c := d.beginCellStrike(&foe)
				if c == nil {
					t.Fatalf("%s %s has no attack marker", target.id, clip)
				}
				seen[c.kind] = true
				if c.contactAt <= 0 || c.contactAt > c.endAt || abs32(c.time(0)-c.contactAt) > .0001 {
					t.Fatalf("%s %s invalid contact %+v", target.id, clip, c)
				}
				p := d.motion.play
				if c.kind == cellMelee {
					a, ok := p.ClipFlagTime(clip, "HIT_Flag", true)
					b, _ := p.ClipFlagTime(clip, "HIT_Flag", false)
					if !ok || c.contactAt < a || c.contactAt > b {
						t.Errorf("%s %s hits outside [%v,%v]", target.id, clip, a, b)
					}
				} else {
					fire, ok := p.ClipFlagTime(clip, "FIRE_Flag", true)
					if !ok || abs32(c.time(c.duration-c.release)-fire) > .0001 || c.release <= 0 || c.duration <= c.release {
						t.Errorf("%s %s fires outside its window", target.id, clip)
					}
					if !(rl.Vector3Distance(c.start, d.pos) <= 12) || rl.Vector3Distance(c.point(1), c.target) > .0001 {
						t.Errorf("%s %s bad trajectory %+v", target.id, clip, c)
					}
					if c.kind == cellBolt && !(c.second > 0 && c.second < 1) {
						t.Errorf("%s missing second bolt", target.id)
					}
					s.level.prepareCellArt(foe.name, s.shader)
					if art := s.level.cellArt[c.kind]; cellAssets[c.kind].path != "" && (art == nil || art.model.MeshCount == 0) {
						t.Errorf("%s missing missile model", target.id)
					}
				}
				d.cellStrike, d.attackWindup, d.enemyWait = c, 0, c.recovery
				c.landed = true
				if name, frame := d.cellPose("Idle00"); name != clip || abs32(float32(frame)-c.contactAt) > .0001 {
					t.Errorf("%s cut off immediately after impact", target.id)
				}
				d.enemyWait = 0
				if _, frame := d.cellPose("Idle00"); frame != -1 || d.cellStrike != nil {
					t.Errorf("%s never finished recovery", target.id)
				}
			}
		}
		for i, ok := range seen {
			if !ok {
				t.Errorf("attack kind %d was not exercised", i)
			}
		}
	})
}

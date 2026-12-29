package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestStarGrid(t *testing.T) {
	for _, yaw := range []float64{-math.Pi, -.6, 0, .8, math.Pi / 2} {
		for _, pitch := range []float64{-1, 0, .65, 1.45} {
			grid := starGrid(yaw, pitch)
			right := rl.Vector3Normalize(rl.Vector3CrossProduct(grid[4], up))
			rise := rl.Vector3CrossProduct(right, grid[4])
			for i, d := range grid {
				if d.Y >= 0 || abs32(1-rl.Vector3Length(d)) > .00001 {
					t.Fatal("bad direction", d)
				}
				// Intersect the nine rays with a plane four metres in front of the ninja.
				p := rl.Vector3Scale(d, 4/rl.Vector3DotProduct(d, grid[4]))
				spacing := float32(4 * math.Tan(14*math.Pi/180))
				x, y := rl.Vector3DotProduct(p, right), rl.Vector3DotProduct(p, rise)
				if abs32(x-spacing*float32(i%3-1)) > .0001 || abs32(y-spacing*float32(i/3-1)) > .0001 {
					t.Fatalf("star #%d no longer on 3×3 grid (%v,%v)", i, x, y)
				}
			}
		}
	}
}

func TestV292RainSight(t *testing.T) {
	withPracticeHeroes(t, []int{2}, func(t *testing.T, host *scene) {
		host.actor.equip(1)
		count := 0
		for _, hz := range []int{20, 30, 60, 120, 144, 240} {
			dt := float32(1) / float32(hz)
			for _, pitch := range []float64{0, .75, 1.15} {
				for _, obstacle := range []string{"open", "behind", "ahead", "enemy"} {
					wallZ := float32(12)
					switch obstacle {
					case "behind":
						wallZ = 1.4
					case "ahead":
						wallZ = -1.5
					}
					s := scene{actor: host.actor, level: motionLane(wallZ), mouseLook: true, onFloor: true, pitch: pitch}
					d := &s.level.duel
					d.startVitals(s.actor.class)
					if obstacle == "enemy" {
						d.active, d.pos, d.enemyHP, d.stageFoe = true, rl.Vector3{Z: 1.1}, 100, &opponents[0]
					}
					for n := range int(math.Ceil(.7 * float64(hz))) {
						s.weaponInput(dt, attackButton{}, attackButton{pressed: n == 0, held: true})
					}
					pos, hp, charge := s.pos, d.enemyHP, d.chargeTime
					marker := s.sightMarker()
					if !marker.rain || marker.point != marker.grid[4] || s.pos != pos || d.enemyHP != hp || charge != d.chargeTime || len(s.level.combatFX.shots) != 0 {
						t.Fatal("sight triggered a shot or moved the hero")
					}
					s.weaponInput(dt, attackButton{}, attackButton{released: true})
					pose := standing
					s.attackInput(d, d, &pose, false, false, true)
					if pose != fallingStars {
						t.Fatalf("missed hold at %d Hz: %v", hz, charge)
					}
					for range hz {
						s.advancePlayerSwing(d, dt)
						if len(s.level.combatFX.shots) > 0 {
							break
						}
					}
					shots := s.level.combatFX.shots
					if len(shots) != 9 {
						t.Fatalf("%d Hz: %d shurikens", hz, len(shots))
					}
					for i, shot := range shots {
						if delta := rl.Vector3Distance(shot.to, marker.grid[i]); delta > .001 {
							t.Fatalf("%d Hz %s pitch=%.2f star %d: %.5fm (%v vs %v)", hz, obstacle, pitch, i, delta, shot.to, marker.grid[i])
						}
						if obstacle == "ahead" && shot.to.Z < wallZ-.001 {
							t.Fatal("stars went through the wall")
						}
						count++
					}
					if obstacle == "behind" && s.pos.Z >= wallZ || obstacle == "enemy" && s.pos.Z > .8 {
						t.Fatal("ignored obstruction behind the ninja", s.pos)
					}
				}
			}
		}
		t.Log("predicted endpoints", count)
	})
}

func TestShurikenHold(t *testing.T) {
	for _, hz := range []int{20, 30, 60, 120, 144, 240} {
		dt := 1 / float32(hz)
		for _, pose := range []movementState{standing, striding, airborne} {
			s := scene{mouseLook: true, onFloor: true, actor: &geometry{class: &classes[2], weaponSlot: 1, integratedWeapon: true}, level: &geometry{}}
			s.actor.projectile.MeshCount = 1
			d := &s.level.duel
			d.active, d.stationary, d.playerHP, d.enemyHP, d.pos.Z = true, true, 100, 500, -16
			s.jumping = pose == airborne
			hits := 0
			for frame := range hz * 5 {
				press := frame == 0 || frame == hz*4
				held := frame < hz*3+hz/2 || press
				left, right := s.attackInputFrame(dt, padMotion{primary: attackButton{pressed: press, held: held, released: frame == hz*3+hz/2 || frame == hz*4+1}}, desktopAttacks{})
				hp := d.enemyHP
				state := pose
				s.fight(dt, &state, left, right)
				if hp > d.enemyHP {
					hits++
				}
				if (hp > d.enemyHP) != (frame%hz == 0) {
					t.Fatalf("%dHz %d frame=%d hits=%d", hz, pose, frame, hits)
				}
			}
		}
	}
	for _, cancel := range []string{"guard", "charge", "pause", "hit", "release"} {
		d := encounter{}
		held := attackButton{held: true}
		if !d.starPress(.01, attackButton{pressed: true, held: true}, false) {
			t.Fatal("missed press")
		}
		switch cancel {
		case "guard", "charge":
			d.starPress(.01, held, true)
		case "pause", "hit":
			d.cancelDraw()
		case "release":
			d.starPress(.01, attackButton{released: true}, false)
		}
		for range 180 {
			if d.starPress(1./60, held, false) {
				t.Fatal("continued after", cancel)
			}
		}
	}
}

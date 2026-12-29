package main

import (
	"os"
	"testing"
)

// The tap on the second button is a single short swing, including on the
// ninja if press and release arrive in one network tick. The mage uses
// this button for a fireball. All five weapons have an aerial input.
func TestV292DuelSecondaryStrike(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for seat := range 2 {
		other := 1 - seat
		for index, c := range classes {
			for _, defense := range []string{"tap", "guard", "rear", "jump", "sidestep"} {
				if index == 0 && defense != "jump" {
					continue
				}
				for _, hz := range []int{30, 60, 120} {
					r.state.Next = [2]uint8{1, 1}
					r.state.Next[seat] = uint8(index)
					r.reset()
					dt := 1 / float32(hz)
					tick := func(in, out duelControls) {
						var inputs [2]duelControls
						inputs[seat], inputs[other] = in, out
						r.step(inputs, dt)
					}
					for n := range 2 * hz {
						tick(duelControls{Swap: n == 0}, duelControls{})
					}
					if r.state.Fighters[seat].Weapon.Slot != 1 {
						t.Fatal("wrong weapon")
					}
					victim := &r.state.Fighters[other]
					if defense == "rear" {
						victim.Facing = r.state.Fighters[seat].Facing
					}
					out := duelControls{Guard: defense == "guard" || defense == "rear"}
					initial := victim.HP + victim.Armor
					expected := meleeStrike
					if defense == "jump" {
						expected = jumpStrike
						if index == 2 {
							expected = airThrow
						}
					}
					blocked, seen, falls := false, false, false
					for n := range hz * 2 {
						in := duelControls{HeavyPress: n == 0}
						switch defense {
						case "jump":
							in = duelControls{Jump: n == 0, Attack: n == hz*2/3}
						case "tap", "rear":
							in.Heavy = n < hz/15
						case "sidestep":
							if n > 0 {
								in.Side = 1
							}
						}
						tick(in, out)
						blocked = blocked || victim.Blocked && victim.HitLeft > 0
						seen = seen || r.bodies[seat].level.duel.playerAttack == expected && r.bodies[seat].level.duel.playerWait > 0
						falls = falls || r.bodies[other].level.duel.recovering()
					}
					loss := initial - victim.HP - victim.Armor
					if !seen || blocked != (defense == "guard") || (defense != "jump" && defense != "sidestep" && (loss == 0) != (defense == "guard")) || falls {
						t.Errorf("J%d %s %s %dHz swing=%t blocked=%t hurt=%d falling=%v", seat+1, c.id, defense, hz, seen, blocked, loss, falls)
					}
					count++
				}
			}
		}
	}
	t.Log("secondary contacts and aerial orders", count)
}

package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestMovementBodySweep(t *testing.T) {
	nak := movementBody{rl.Vector3{}, 1, 1.2}
	for _, tc := range []struct {
		name        string
		foot, delta rl.Vector3
		want        float32
	}{
		{"fast crossing", rl.Vector3{X: -3}, rl.Vector3{X: 6}, .28},
		{"tangent", rl.Vector3{X: -1.32}, rl.Vector3{Z: 1}, 1},
		{"other floor", rl.Vector3{X: -3, Y: 2}, rl.Vector3{X: 6}, 1},
		{"fall onto body", rl.Vector3{Y: 2.2}, rl.Vector3{Y: -2}, .5},
		{"leave scripted overlap", rl.Vector3{X: .3}, rl.Vector3{X: 1}, 1},
	} {
		body := movementBody{tc.foot, .32, 1.8}
		got, _ := body.sweep(nak, tc.delta)
		if abs32(got-tc.want) > .0001 {
			t.Errorf("%s: travel %f, want %f", tc.name, got, tc.want)
		}
	}
}

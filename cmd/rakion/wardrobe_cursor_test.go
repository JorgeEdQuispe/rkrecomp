package main

import "testing"

func TestWardrobeCursorWrapsIncompleteRow(t *testing.T) {
	const count = 19
	c := wardrobeCursor{}
	for _, move := range []struct{ dx, dy, want int }{
		{-1, 0, 18}, {1, 0, 0}, {0, -1, 16}, {1, 1, 1},
		{1, 0, 2}, {1, 0, 3}, {0, -1, 18}, {0, 1, 2},
	} {
		c.move(move.dx, move.dy, count)
		c.follow(count, 2, 1./60)
		if got := c.index(count); got != move.want || c.row < c.first || c.row >= c.first+2 {
			t.Fatalf("after (%d,%d): cursor %+v, item %d; want %d in view", move.dx, move.dy, c, got, move.want)
		}
	}
}

func TestWardrobeStickRepeat(t *testing.T) {
	c := wardrobeCursor{}
	if !c.held(1, -1, 0) || c.held(1, -1, .1) || !c.held(1, -1, .3) || !c.held(0, 1, .31) ||
		c.held(0, 0, .32) || !c.held(0, 1, .33) {
		t.Fatal("stick must respond immediately to a tilt or direction change and repeat while held")
	}
}

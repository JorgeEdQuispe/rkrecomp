package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const wardrobeColumns = 4

// Row and first are positions on a repeating strip. Item lookups wrap;
// the viewport can therefore slide one row across either end of the catalog.
type wardrobeCursor struct {
	row, column int
	first       int
	scroll      float32
	menuRepeat
}

type menuRepeat struct {
	dx, dy   int
	repeatAt float64
}

func catalogRow(row, rows int) int {
	return (row%rows + rows) % rows
}

func (c wardrobeCursor) index(count int) int {
	if count == 0 {
		return -1
	}
	rows := (count + wardrobeColumns - 1) / wardrobeColumns
	return min(count-1, catalogRow(c.row, rows)*wardrobeColumns+c.column)
}

func (c *wardrobeCursor) move(dx, dy, count int) {
	if count == 0 {
		return
	}
	rows := (count + wardrobeColumns - 1) / wardrobeColumns
	c.row += dy
	last := min(wardrobeColumns, count-catalogRow(c.row, rows)*wardrobeColumns) - 1
	c.column = min(c.column, last) + dx
	switch {
	case c.column < 0:
		if dy == 0 {
			c.row--
		}
		c.column = min(wardrobeColumns, count-catalogRow(c.row, rows)*wardrobeColumns) - 1
	case c.column > last:
		if dy == 0 {
			c.row++
		}
		c.column = 0
	}
}

func (c *wardrobeCursor) follow(count, visible int, dt float32) {
	rows := (count + wardrobeColumns - 1) / wardrobeColumns
	// Rebase all three coordinates together so long sessions don't lose
	// pixel precision, including when scrolling backwards across row zero.
	shift := c.row - catalogRow(c.row, rows)
	c.row -= shift
	c.first -= shift
	c.scroll -= float32(shift)
	if rows <= visible {
		c.first, c.scroll = 0, 0
		return
	}
	c.first = max(c.row-visible+1, min(c.first, c.row))
	c.scroll += (float32(c.first) - c.scroll) * float32(1-math.Exp(-17*float64(dt)))
	if abs32(float32(c.first)-c.scroll) < .003 {
		c.scroll = float32(c.first)
	}
}

func wardrobeAxis(v float32, minus, plus int32) int {
	if rl.IsKeyDown(minus) || v < -.38 {
		return -1
	}
	if rl.IsKeyDown(plus) || v > .38 {
		return 1
	}
	return 0
}

func (c *menuRepeat) held(dx, dy int, now float64) bool {
	if dx != c.dx || dy != c.dy {
		c.dx, c.dy, c.repeatAt = dx, dy, now+.29
		return dx != 0 || dy != 0
	}
	if (dx != 0 || dy != 0) && now >= c.repeatAt {
		c.repeatAt = now + .105
		return true
	}
	return false
}

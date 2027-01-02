package menu

import (
	"image/color"

	"github.com/benny123tw/mahjong-cli/internal/paint"
)

// page is a screen with rows, of which one is selected.
type page struct {
	heading string // empty on the main menu, which has only the name of the game
	rows    []row
	cursor  int
	keys    []paint.Key
}

type row struct {
	label string
	value string
	off   bool // the cursor skips it
	wrong bool // the value does not count
	typed bool // the player types the value
}

// choice marks a value that ← and → change.
func choice(value string) string { return "‹ " + value + " ›" }

// moveCursor returns the row to select after the key.
func moveCursor(rows []row, cursor int, key string) int {
	var step int
	switch key {
	case "up", "k":
		step = -1
	case "down", "j":
		step = 1
	default:
		return cursor
	}
	for i := cursor + step; i >= 0 && i < len(rows); i += step {
		if !rows[i].off {
			return i
		}
	}
	return cursor
}

const (
	listWidth = 50
	// labelsAt is the column of the labels in the list, after the mark of the selected row.
	labelsAt = 3

	// The parts of a page have the same places on all of them, so that nothing jumps when
	// the player goes from one to the next. They are in rows after the top of the tiles.

	headingRow = nameRows + 1
	listRow    = headingRow + 2

	// roomyHeight is the height with room for an empty row between the rows of the list,
	// and for one more above the heading and below it.
	roomyHeight = 32
)

// draw draws the page as the terminal shows it.
func (m Model) draw(p page) *paint.Canvas {
	colors := paint.For(m.colors)
	c := paint.New(m.width, m.height, colors.Felt)
	top := m.height/2 - 8
	drawName(c, (m.width-nameWidth)/2, top, colors)

	x := (m.width - listWidth) / 2
	heading, y, pitch := top+headingRow, top+listRow, 1
	if m.height >= roomyHeight {
		heading, y, pitch = heading+1, y+2, 2
	}
	c.Text(x+labelsAt, heading, p.heading, paint.Pen{Ink: colors.High, Bold: true})
	for i, r := range p.rows {
		r.draw(c, x, y+i*pitch, i == p.cursor, colors)
		if !r.off {
			c.Target(x, y+i*pitch, listWidth, 1, clickedRow(i))
		}
	}

	// The note is below the longest list, so that it has the same place on every page.
	c.TextCenter(0, m.width, y+4*pitch+1, m.note, paint.Pen{Ink: colors.Loss, Bold: true})
	left := c.Text(2, m.height-1, m.version, paint.Pen{Ink: colors.Low})
	c.Hints(left+2, m.width-2, m.height-1, p.keys, colors)
	c.Hover(m.mouse, colors)
	return c
}

func (r row) draw(c *paint.Canvas, x, y int, selected bool, colors *paint.Palette) {
	label, value := paint.Pen{Ink: colors.Mid}, paint.Pen{Ink: colors.Mid}
	switch {
	case selected:
		c.Fill(x, y, listWidth, 1, colors.FeltDark)
		c.Text(x, y, paint.Mark.Bar, paint.Pen{Ink: colors.Gold})
		label = paint.Pen{Ink: colors.High, Bold: true}
	case r.off:
		label, value = paint.Pen{Ink: colors.Low}, paint.Pen{Ink: colors.Low}
	}
	if r.wrong {
		value = paint.Pen{Ink: colors.Loss}
	}
	c.Text(x+labelsAt, y, r.label, label)
	c.TextRight(x+listWidth-2, y, r.value, value)
}

// The name of the game is a row of tiles, and the last one is the tile that was just
// drawn. It is a picture, and the same one in every language.
const (
	gameName = "MAHJONG"

	letterWidth = 7
	letterRows  = 5
	letterGap   = 1
	drawnGap    = 2 // more before the last one

	nameWidth = len(gameName)*(letterWidth+letterGap) - letterGap + drawnGap
	nameRows  = letterRows + 1 // and the front edge
)

// drawName draws the name of the game. The last tile is one row higher than y.
func drawName(c *paint.Canvas, x, y int, colors *paint.Palette) {
	inks := [len(gameName)]color.Color{0: colors.Red, 3: colors.Blue, 6: colors.Green}
	for i, letter := range gameName {
		ink := inks[i]
		if ink == nil {
			ink = colors.Black
		}
		if i == len(gameName)-1 {
			x += drawnGap
			y--
		}
		drawLetter(c, x, y, string(letter), ink, colors)
		x += letterWidth + letterGap
	}
}

func drawLetter(
	c *paint.Canvas, x, y int, letter string, ink color.Color, colors *paint.Palette,
) {
	c.Fill(x, y, letterWidth, letterRows, colors.Ivory)
	if paint.Blocks {
		if ink == nil {
			ink = paint.Inverse // without colors, a letter has the color of the text
		}
		c.Pixels(x+(letterWidth-paint.PixelWidth(letter))/2, y+1, letter, ink)
	} else {
		c.TextCenter(x, letterWidth, y+letterRows/2, letter, paint.Pen{Ink: ink, Bold: true})
	}
	for column := x; column < x+letterWidth; column++ {
		c.Half(column, 2*(y+letterRows), colors.Back)
		c.Half(column, 2*(y+letterRows)+1, colors.BackAlt)
	}
}

// The keys of the pages.

const enterKey = "Enter"

func (m Model) moveKey() paint.Key {
	return paint.Key{Name: paint.Mark.UpDown, Label: m.texts().MenuMove}
}

func (m Model) changeKey() paint.Key {
	return paint.Key{Name: paint.Mark.LeftRight, Label: m.texts().MenuChange}
}

func (m Model) confirmKey() paint.Key {
	return paint.Key{Name: enterKey, Label: m.texts().MenuConfirm}
}

func (m Model) backKey() paint.Key {
	return paint.Key{Name: "Esc", Label: m.texts().KeyBack}
}

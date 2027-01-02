// Package paint draws screens on a grid of cells, so that a tile can lie on a table and
// a window can lie on both.
//
// Layout split:
//   - canvas.go   — Canvas, the grid
//   - palette.go  — the colors for each kind of terminal
//   - marks.go    — the characters that are not letters
//   - pixels.go   — large letters and digits
//   - controls.go — buttons and key hints
//   - mouse.go    — what a click hits, and what lights up under the mouse
package paint

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Pen is the style of a text. Without an ink, the text has the color of the terminal.
// Without a paper, it lies on what is below it.
type Pen struct {
	Ink, Paper             color.Color
	Bold, Underline, Faint bool
}

type cell struct {
	text string // "" is the second column of a wide character
	pen  Pen

	// half has the colors of the upper and the lower half of an empty cell. nil leaves
	// the paper as it is.
	half [2]color.Color
}

// Canvas is a grid of cells. Everything outside of it is cut off.
type Canvas struct {
	width, height int
	cells         []cell
	targets       []target
}

// New returns an empty canvas on the paper.
func New(width, height int, paper color.Color) *Canvas {
	c := &Canvas{width: width, height: height, cells: make([]cell, width*height)}
	c.Fill(0, 0, width, height, paper)
	return c
}

// Size returns the columns and the rows.
func (c *Canvas) Size() (width, height int) { return c.width, c.height }

// at returns a cell, or nil outside of the canvas.
func (c *Canvas) at(x, y int) *cell {
	if x < 0 || x >= c.width || y < 0 || y >= c.height {
		return nil
	}
	return &c.cells[y*c.width+x]
}

// set replaces a cell. The other half of a wide character that was there becomes a
// space.
func (c *Canvas) set(x, y int, next cell) {
	old := c.at(x, y)
	if old == nil {
		return
	}
	if old.text == "" {
		if left := c.at(x-1, y); left != nil {
			left.text = " "
		}
	}
	if right := c.at(x+1, y); right != nil && right.text == "" {
		right.text = " "
	}
	*old = next
}

// Fill removes everything in a part of the canvas and gives it a paper.
func (c *Canvas) Fill(x, y, width, height int, paper color.Color) {
	for row := y; row < y+height; row++ {
		for column := x; column < x+width; column++ {
			c.set(column, row, cell{text: " ", pen: Pen{Paper: paper}})
		}
	}
}

// Text writes one line and returns the column after it.
func (c *Canvas) Text(x, y int, text string, pen Pen) int {
	for _, r := range text {
		width := lipgloss.Width(string(r))
		first, last := c.at(x, y), c.at(x+width-1, y)
		if width > 0 && first != nil && last != nil {
			next := pen
			if next.Paper == nil {
				next.Paper = first.pen.Paper
			}
			for i := 1; i < width; i++ {
				c.set(x+i, y, cell{pen: next})
			}
			c.set(x, y, cell{text: string(r), pen: next})
			for i := 1; i < width; i++ {
				c.at(x+i, y).text = "" // set made it a space again
			}
		}
		x += width
	}
	return x
}

// TextRight writes one line that ends before the column right.
func (c *Canvas) TextRight(right, y int, text string, pen Pen) {
	c.Text(right-lipgloss.Width(text), y, text, pen)
}

// TextCenter writes one line in the middle of a part of the row.
func (c *Canvas) TextCenter(x, width, y int, text string, pen Pen) {
	c.Text(x+(width-lipgloss.Width(text))/2, y, text, pen)
}

// Half paints half a cell. Two halves are about as wide as they are high, so row counts
// half rows from the top. Nothing happens without an ink, or when the terminal
// draws block characters too wide.
func (c *Canvas) Half(x, row int, ink color.Color) {
	at := c.at(x, row/2)
	if at == nil || row < 0 || ink == nil || !Blocks {
		return
	}
	half := at.half
	half[row%2] = ink
	c.set(x, row/2, cell{text: " ", pen: Pen{Paper: at.pen.Paper}, half: half})
}

// Dim takes back a part of the canvas, so that a window in front of it stands out.
func (c *Canvas) Dim(x, y, width, height int, p *Palette) {
	for row := y; row < y+height; row++ {
		for column := x; column < x+width; column++ {
			if at := c.at(column, row); at != nil {
				at.pen = p.dim(at.pen)
				for i, ink := range at.half {
					if ink != nil {
						at.half[i] = p.dim(Pen{Ink: ink}).Ink
					}
				}
			}
		}
	}
}

// String returns the canvas with the escape codes of its colors.
func (c *Canvas) String() string {
	var out strings.Builder
	for y := range c.height {
		if y > 0 {
			out.WriteByte('\n')
		}
		var run strings.Builder
		var last Pen
		flush := func() {
			if run.Len() > 0 {
				out.WriteString(last.style().Styled(run.String()))
				run.Reset()
			}
		}
		for x := range c.width {
			text, pen := c.at(x, y).look()
			if text == "" {
				continue
			}
			if pen != last {
				flush()
				last = pen
			}
			run.WriteString(text)
		}
		flush()
	}
	return out.String()
}

// look returns what the terminal shows in a cell.
func (c *cell) look() (string, Pen) {
	up, down := c.half[0], c.half[1]
	switch {
	case up == nil && down == nil:
		return c.text, c.pen
	case up == nil:
		return "▄", Pen{Ink: down, Paper: c.pen.Paper}
	case down == nil:
		return "▀", Pen{Ink: up, Paper: c.pen.Paper}
	case up == down:
		return "█", Pen{Ink: up, Paper: c.pen.Paper}
	}
	return "▀", Pen{Ink: up, Paper: down}
}

func (p Pen) style() ansi.Style {
	var s ansi.Style
	if p.Bold {
		s = s.Bold()
	}
	if p.Faint {
		s = s.Faint()
	}
	if p.Underline {
		s = s.Underline(true)
	}
	if p.Paper == Inverse {
		s = s.Reverse(true)
	} else if p.Paper != nil {
		s = s.BackgroundColor(p.Paper)
	}
	if p.Ink != nil && p.Ink != Inverse && p.Paper != Inverse {
		s = s.ForegroundColor(p.Ink)
	}
	return s
}

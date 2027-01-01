package paint

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// PixelRows is the height of large text in rows.
const PixelRows = 3

// glyphs have one pixel for each half of a cell.
var glyphs = map[rune][2 * PixelRows]string{
	'A': {" ### ", "#   #", "#   #", "#####", "#   #", "#   #"},
	'G': {" ####", "#    ", "#    ", "#  ##", "#   #", " ### "},
	'H': {"#   #", "#   #", "#####", "#   #", "#   #", "#   #"},
	'J': {"  ###", "   # ", "   # ", "   # ", "#  # ", " ##  "},
	'M': {"#   #", "## ##", "# # #", "# # #", "#   #", "#   #"},
	'N': {"#   #", "##  #", "# # #", "#  ##", "#   #", "#   #"},
	'O': {" ### ", "#   #", "#   #", "#   #", "#   #", " ### "},
	'0': {" ## ", "#  #", "#  #", "#  #", "#  #", " ## "},
	'1': {"  # ", " ## ", "  # ", "  # ", "  # ", " ###"},
	'2': {" ## ", "#  #", "   #", "  # ", " #  ", "####"},
	'3': {"### ", "   #", " ## ", "   #", "   #", "### "},
	'4': {"  # ", " ## ", "# # ", "####", "  # ", "  # "},
	'5': {"####", "#   ", "### ", "   #", "   #", "### "},
	'6': {" ## ", "#   ", "### ", "#  #", "#  #", " ## "},
	'7': {"####", "   #", "  # ", "  # ", " #  ", " #  "},
	'8': {" ## ", "#  #", " ## ", "#  #", "#  #", " ## "},
	'9': {" ## ", "#  #", "#  #", " ###", "   #", " ## "},
}

// PixelWidth is the width of large text in columns.
func PixelWidth(text string) int {
	if !Blocks {
		return lipgloss.Width(text)
	}
	width := -1 // no gap after the last one
	for _, r := range text {
		width += len(glyphs[r][0]) + 1
	}
	return max(0, width)
}

// Pixels writes large text. Without block characters, it is normal text in the last row.
func (c *Canvas) Pixels(x, y int, text string, ink color.Color) {
	if !Blocks {
		c.Text(x, y+PixelRows-1, text, Pen{Ink: ink, Bold: true})
		return
	}
	for _, r := range text {
		glyph := glyphs[r]
		for row, line := range glyph {
			for column, pixel := range line {
				if pixel != ' ' {
					c.Half(x+column, 2*y+row, ink)
				}
			}
		}
		x += len(glyph[0]) + 1
	}
}

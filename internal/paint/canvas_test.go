package paint

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	red  = lipgloss.Color("#ff0000")
	blue = lipgloss.Color("#0000ff")
)

// plainText returns what the canvas shows, without colors.
func plainText(c *Canvas) string { return ansi.Strip(c.String()) }

func TestTextStaysInTheCanvas(t *testing.T) {
	for name, tc := range map[string]struct {
		x, y int
		text string
		want string
	}{
		"inside":                 {1, 0, "ab", " ab  \n     "},
		"cut at the right":       {3, 0, "abc", "   ab\n     "},
		"cut at the left":        {-1, 1, "abc", "     \nbc   "},
		"below":                  {0, 2, "abc", "     \n     "},
		"above":                  {0, -1, "abc", "     \n     "},
		"wide":                   {1, 0, "一二", " 一二\n     "},
		"wide does not fit":      {2, 0, "一二", "  一 \n     "},
		"wide starts before":     {-1, 0, "一二", " 二  \n     "},
		"wide with narrow after": {0, 1, "一a", "     \n一a  "},
	} {
		t.Run(name, func(t *testing.T) {
			c := New(5, 2, nil)
			end := c.Text(tc.x, tc.y, tc.text, Pen{})
			if got := plainText(c); got != tc.want {
				t.Errorf("the canvas is %q, want %q", got, tc.want)
			}
			if want := tc.x + lipgloss.Width(tc.text); end != want {
				t.Errorf("the next column is %d, want %d", end, want)
			}
		})
	}
}

func needBlocks(t *testing.T) {
	t.Helper()
	if !Blocks {
		t.Skip("there are no halves with wide block characters")
	}
}

// TestHalfAWideCharacterDoesNotStay checks that the row keeps its width when something
// covers one of the two columns.
func TestHalfAWideCharacterDoesNotStay(t *testing.T) {
	for name, tc := range map[string]struct {
		draw func(c *Canvas)
		want string
	}{
		"text on the first column":  {func(c *Canvas) { c.Text(0, 0, "a", Pen{}) }, "a 二"},
		"text on the second column": {func(c *Canvas) { c.Text(1, 0, "a", Pen{}) }, " a二"},
		"wide text between":         {func(c *Canvas) { c.Text(1, 0, "三", Pen{}) }, " 三 "},
		"fill on the first column":  {func(c *Canvas) { c.Fill(2, 0, 1, 1, red) }, "一  "},
		"fill on the second column": {func(c *Canvas) { c.Fill(3, 0, 1, 1, red) }, "一  "},
		"half a cell":               {func(c *Canvas) { c.Half(1, 0, red) }, " ▀二"},
	} {
		if name == "half a cell" && !Blocks {
			continue
		}
		t.Run(name, func(t *testing.T) {
			c := New(4, 1, nil)
			c.Text(0, 0, "一二", Pen{})
			tc.draw(c)
			if got := plainText(c); got != tc.want {
				t.Errorf("the row is %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTextAtTheRightAndInTheMiddle(t *testing.T) {
	c := New(8, 2, nil)
	c.TextRight(7, 0, "一a", Pen{})
	c.TextCenter(2, 6, 1, "一二", Pen{})
	if got, want := plainText(c), "    一a \n   一二 "; got != want {
		t.Errorf("the canvas is %q, want %q", got, want)
	}
}

// TestTextLiesOnThePaper checks that a text without a paper keeps the one below it.
func TestTextLiesOnThePaper(t *testing.T) {
	c := New(3, 1, red)
	c.Text(0, 0, "a", Pen{Ink: blue})
	c.Text(1, 0, "b", Pen{Ink: blue, Paper: blue})
	for x, want := range []color.Color{red, blue, red} {
		if got := c.at(x, 0).pen.Paper; got != want {
			t.Errorf("the paper of column %d is %v, want %v", x, got, want)
		}
	}
}

func TestHalvesShareACell(t *testing.T) {
	needBlocks(t)
	for name, tc := range map[string]struct {
		up, down color.Color
		text     string
		pen      Pen
	}{
		"none":      {nil, nil, " ", Pen{Paper: nil}},
		"upper":     {red, nil, "▀", Pen{Ink: red}},
		"lower":     {nil, red, "▄", Pen{Ink: red}},
		"both":      {red, red, "█", Pen{Ink: red}},
		"different": {red, blue, "▀", Pen{Ink: red, Paper: blue}},
	} {
		t.Run(name, func(t *testing.T) {
			c := New(1, 1, nil)
			c.Half(0, 0, tc.up)
			c.Half(0, 1, tc.down)
			if text, pen := c.at(0, 0).look(); text != tc.text || pen != tc.pen {
				t.Errorf("the cell is %q with %+v, want %q with %+v", text, pen, tc.text, tc.pen)
			}
		})
	}
	c := New(1, 1, nil)
	c.Half(0, -1, red) // above the canvas, not in its first row
	c.Half(0, 2, red)
	if got := plainText(c); got != " " {
		t.Errorf("the canvas is %q, want it empty", got)
	}
}

func TestDimKeepsTheText(t *testing.T) {
	for name, p := range palettes() {
		t.Run(name, func(t *testing.T) {
			c := New(6, 1, p.Felt)
			c.Text(0, 0, "一a", Pen{Ink: p.High, Bold: true})
			c.Half(4, 0, p.Gold)
			before, text := c.String(), plainText(c)
			c.Dim(0, 0, 6, 1, p)
			if got := plainText(c); got != text {
				t.Errorf("the text is %q, want %q", got, text)
			}
			if c.String() == before {
				t.Error("the canvas looks the same as before")
			}
		})
	}
}

// TestRowsResetTheirColors checks that the colors of one row do not go on in the next one.
func TestRowsResetTheirColors(t *testing.T) {
	c := New(3, 2, red)
	for row := range strings.SplitSeq(c.String(), "\n") {
		if !strings.HasPrefix(row, "\x1b[") || !strings.HasSuffix(row, "\x1b[m") {
			t.Errorf("the row is %q", row)
		}
	}
}

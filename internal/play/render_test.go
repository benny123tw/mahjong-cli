package play

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

var renderers = []Renderer{HanziRenderer{}, ASCIIRenderer{}}

// allTiles has the 34 tiles and the three red fives.
func allTiles() []tile.Tile {
	var all []tile.Tile
	for id := range uint8(tile.TileCount) {
		all = append(all, tile.New(id))
	}
	return append(all, tile.NewRed(tile.M5), tile.NewRed(tile.P5), tile.NewRed(tile.S5))
}

type cell struct {
	text   string
	attrs  string // such as bold and underline
	fg, bg color.Color
}

// cells returns what the terminal shows in each column of the text.
func cells(text string) []cell {
	w, h := lipgloss.Size(text)
	canvas := lipgloss.NewCanvas(w, h).Compose(lipgloss.NewLayer(text))
	var out []cell
	for y := range h {
		for x := range w {
			c := canvas.CellAt(x, y)
			attrs := fmt.Sprint(c.Style.Attrs, c.Style.Underline)
			out = append(out, cell{c.Content, attrs, c.Style.Fg, c.Style.Bg})
		}
	}
	return out
}

// withoutColor is the look of the text on a terminal that has no colors.
func withoutColor(text string) string {
	look := cells(text)
	for i := range look {
		look[i].fg, look[i].bg = nil, nil
	}
	return fmt.Sprint(look)
}

func TestTilesShowTheirFace(t *testing.T) {
	for _, r := range renderers {
		for _, x := range allTiles() {
			for _, tc := range []struct{ form, got, want string }{
				{"hand form", plain(r.Tile(x, false)), handForm(r, x)},
				{"small form", plain(r.SmallTile(x)), smallForm(r, x)},
			} {
				if tc.got != tc.want {
					t.Errorf("%T: the %s of %s is\n%s\nwant\n%s", r, tc.form, x, tc.got, tc.want)
				}
			}
		}
	}
}

func TestEveryRowOfATileFillsItsColumns(t *testing.T) {
	for _, r := range renderers {
		for _, x := range allTiles() {
			for _, form := range []string{r.Tile(x, false), r.Tile(x, true), r.SmallTile(x)} {
				for row := range strings.SplitSeq(form, "\n") {
					if w := lipgloss.Width(row); w != tileWidth {
						t.Errorf("%T: a row of %s is %d columns wide, want %d: %q",
							r, x, w, tileWidth, row)
					}
				}
			}
			if h := lipgloss.Height(r.SmallTile(x)); h != 1 {
				t.Errorf("%T: the small form of %s has %d rows, want 1", r, x, h)
			}
		}
	}
}

func TestNoTwoTilesLookTheSame(t *testing.T) {
	for _, r := range renderers {
		for form, draw := range map[string]func(tile.Tile) string{
			"hand form":          func(x tile.Tile) string { return r.Tile(x, false) },
			"hand form, focused": func(x tile.Tile) string { return r.Tile(x, true) },
			"small form":         r.SmallTile,
		} {
			seen := map[string]tile.Tile{}
			for _, x := range allTiles() {
				look := withoutColor(draw(x))
				if other, ok := seen[look]; ok {
					t.Errorf("%T: without color, the %ss of %s and %s look the same:\n%s",
						r, form, other, x, draw(x))
				}
				seen[look] = x
			}
		}
	}
}

func TestSelectedTileShowsWithoutColor(t *testing.T) {
	for _, r := range renderers {
		for _, x := range allTiles() {
			if withoutColor(r.Tile(x, true)) == withoutColor(r.Tile(x, false)) {
				t.Errorf("%T: without color, a selected %s looks like the other tiles", r, x)
			}
		}
	}
	edge, selected := cardEdges()
	for _, x := range allTiles() {
		text := plain(HanziRenderer{}.Tile(x, true))
		if want := strings.ReplaceAll(handForm(HanziRenderer{}, x), edge, selected); text != want {
			t.Errorf("a selected %s is\n%s\nwant the thick edge\n%s", x, text, want)
		}
	}
}

// TestRedFiveIsRedAndUnderlined compares the ink with the one of 中, which is
// always red.
func TestRedFiveIsRedAndUnderlined(t *testing.T) {
	r := HanziRenderer{}
	for form, draw := range map[string]func(tile.Tile) string{
		"hand form":          func(x tile.Tile) string { return r.Tile(x, false) },
		"hand form, focused": func(x tile.Tile) string { return r.Tile(x, true) },
		"small form":         r.SmallTile,
	} {
		characters := func(x tile.Tile) []cell {
			var out []cell
			for _, c := range cells(draw(x)) {
				if strings.Trim(c.text, " ▏▌") != "" {
					out = append(out, c)
				}
			}
			return out
		}
		red := characters(tile.New(tile.Chun))[0]
		for _, id := range []uint8{tile.M5, tile.P5, tile.S5} {
			normal, five := characters(tile.New(id)), characters(tile.NewRed(id))
			if len(normal) != 2 || len(five) != 2 {
				t.Fatalf("%s of %s: %d and %d characters, want 2",
					form, tile.New(id), len(normal), len(five))
			}
			for i, c := range five {
				if c.fg != red.fg {
					t.Errorf("%s: %q of %s is not red", form, c.text, tile.NewRed(id))
				}
				if c.attrs == normal[i].attrs {
					t.Errorf("%s: %q of %s is not underlined", form, c.text, tile.NewRed(id))
				}
			}
			if normal[0].fg == red.fg {
				t.Errorf("%s: the number of a normal %s is red", form, tile.New(id))
			}
		}
	}
}

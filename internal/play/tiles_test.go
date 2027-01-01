package play

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

var renderers = []Renderer{HanziRenderer{}, ASCIIRenderer{}}

// profiles are the terminals that have a palette of their own.
var profiles = []colorprofile.Profile{
	colorprofile.TrueColor, colorprofile.ANSI256, colorprofile.ANSI, colorprofile.ASCII,
}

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

// tileForms draws one tile in a form of the tiles.
var tileForms = map[string]func(Renderer, colorprofile.Profile, tile.Tile) string{
	"hand": func(r Renderer, profile colorprofile.Profile, x tile.Tile) string {
		s := tileScreen(r, profile, handRows)
		s.handTile(0, 0, x)
		return s.String()
	},
	"small": func(r Renderer, profile colorprofile.Profile, x tile.Tile) string {
		s := tileScreen(r, profile, 1)
		s.smallTile(0, 0, x, s.Ivory)
		return s.String()
	},
}

func tileScreen(r Renderer, profile colorprofile.Profile, rows int) screen {
	p := paint.For(profile)
	return screen{
		Canvas: paint.New(tileWidth, rows, p.Felt), Palette: p, m: Model{renderer: r},
	}
}

func TestTilesShowTheirFace(t *testing.T) {
	for _, r := range renderers {
		for _, x := range allTiles() {
			for form, want := range map[string]string{
				"hand": handText(r, x), "small": smallText(r, x),
			} {
				got := plain(tileForms[form](r, colorprofile.TrueColor, x))
				if got != want {
					t.Errorf("%T: the %s form of %s is\n%s\nwant\n%s", r, form, x, got, want)
				}
				for row := range strings.SplitSeq(got, "\n") {
					if w := lipgloss.Width(row); w != tileWidth {
						t.Errorf("%T: a row of %s is %d columns wide, want %d: %q",
							r, x, w, tileWidth, row)
					}
				}
			}
		}
	}
}

// TestNoTwoTilesLookTheSame does not look at the colors, because not every player and not
// every terminal can tell them apart.
func TestNoTwoTilesLookTheSame(t *testing.T) {
	for _, r := range renderers {
		for form, draw := range tileForms {
			for _, profile := range profiles {
				seen := map[string]tile.Tile{}
				for _, x := range allTiles() {
					look := cells(draw(r, profile, x))
					for i := range look {
						look[i].fg, look[i].bg = nil, nil
					}
					key := fmt.Sprint(look)
					if other, ok := seen[key]; ok {
						t.Errorf("%T, %v: without color, the %s forms of %s and %s look the same",
							r, profile, form, other, x)
					}
					seen[key] = x
				}
			}
		}
	}
}

// TestRedFiveIsRedAndUnderlined compares the ink with the one of 中, which is
// always red.
func TestRedFiveIsRedAndUnderlined(t *testing.T) {
	r := HanziRenderer{}
	for form, draw := range tileForms {
		characters := func(x tile.Tile) []cell {
			var out []cell
			for _, c := range cells(draw(r, colorprofile.TrueColor, x)) {
				if strings.Trim(c.text, " "+paint.Mark.Edge) != "" {
					out = append(out, c)
				}
			}
			return out
		}
		red := characters(tile.New(tile.Chun))[0]
		for _, id := range []uint8{tile.M5, tile.P5, tile.S5} {
			normal, five := characters(tile.New(id)), characters(tile.NewRed(id))
			if len(normal) != 2 || len(five) != 2 {
				t.Fatalf("%s form of %s: %d and %d characters, want 2",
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

// TestSelectedTileIsOneRowHigher also covers terminals without colors, where only the place
// of the tile shows that it is the selected one.
func TestSelectedTileIsOneRowHigher(t *testing.T) {
	held := tiles(t, "123456789m1234p6z")
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(HumanSeat, held)
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			m = size.show(m)
			for cursor := range held {
				m.cursor = cursor
				screen := wantFit(t, m, size)
				for i, x := range held {
					want := m.draw().handRow
					if i == cursor {
						want--
					}
					if at := theOnly(t, x, handTiles(screen, size.renderer, x)); at.row != want {
						t.Errorf("cursor on %d: %s is in row %d, want %d", cursor, x, at.row, want)
					}
				}
			}

			g.SetTestHand(HumanSeat, held[:13])
			g.SetTestState(game.StateAwaitingDraw{Player: game.SeatEast})
			screen := wantFit(t, m, size)
			if at := theOnly(
				t,
				held[0],
				handTiles(screen, size.renderer, held[0]),
			); at.row != m.draw().handRow {
				t.Errorf("a tile is selected on the turn of a bot:\n%s", screen)
			}
		})
	}
}

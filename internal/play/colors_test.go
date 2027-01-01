package play

import (
	"image/color"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
)

// colorScreens has each kind of a screen.
func colorScreens(t *testing.T) map[string]Model {
	t.Helper()
	table, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, tenpai+"9m"))
	g.SetTestRiichiDeclared(game.SeatEast, true)
	g.SetTestPond(game.SeatEast, tiles(t, "19m19p"))
	g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
	return map[string]Model{
		"table": table,
		"guide": pressKey(t, table, "y"),
		"end": winPanel(t, &calc.Result{
			YakuMatches: []yaku.Match{{Name: "Riichi", Han: 1}},
			Han:         1, Fu: 40, Award: score.Compute(1, 40, false, false, false),
		}),
	}
}

func withProfile(m Model, profile colorprofile.Profile) Model {
	updated, _ := m.Update(tea.ColorProfileMsg{Profile: profile})
	return updated.(Model)
}

// TestTextIsTheSameWithFewerColors checks that nothing needs a color to be there, except for
// the places of the missing dora indicators, the shadows, and the frame of the console.
func TestTextIsTheSameWithFewerColors(t *testing.T) {
	color := regexp.MustCompile(`\x1b\[[0-9;]*[34]8;|\x1b\[(?:[0-9;]*;)?(?:[349]|10)[0-7][;m]`)
	empty := strings.NewReplacer(paint.Mark.Empty, "   ", "▀", " ", "▄", " ", "█", " ")
	for name, m := range colorScreens(t) {
		for _, size := range screenSizes {
			m := size.show(m)
			want := empty.Replace(wantFit(t, m, size))
			for _, profile := range profiles {
				m := withProfile(m, profile)
				if got := empty.Replace(wantFit(t, m, size)); got != want {
					t.Errorf("%s, %s, %v:\n%s\nwant\n%s", name, size, profile, got, want)
				}
				found := color.FindString(m.View().Content)
				if hasColor := profile > colorprofile.ASCII; (found != "") != hasColor {
					t.Errorf("%s, %s, %v: the screen has the color %q", name, size, profile, found)
				}
			}
		}
	}
}

// TestColorsAreTheOnesOfTheTerminal checks that Bubble Tea has no color to convert.
func TestColorsAreTheOnesOfTheTerminal(t *testing.T) {
	for name, m := range colorScreens(t) {
		for _, profile := range profiles[1:3] {
			m := withProfile(resize(m, 80, 24), profile)
			for _, c := range cells(m.View().Content) {
				for _, used := range []color.Color{c.fg, c.bg} {
					if used != nil && profile.Convert(used) != used {
						t.Fatalf("%s, %v: %q has the color %v", name, profile, c.text, used)
					}
				}
			}
		}
	}
}

// TestHotButtonsStandOutWithoutColors checks the key of a win, which is gold elsewhere.
func TestHotButtonsStandOutWithoutColors(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, tenpai))
	openForClaims(t, g, game.SeatEast, "9s")
	m = withProfile(resize(m, 80, 24), colorprofile.ASCII)
	for key, want := range map[string]bool{" R ": true, " Space ": false} {
		inverse := strings.Contains(m.View().Content, "7m"+key)
		if inverse != want {
			t.Errorf("the key %q is inverse: %v, want %v", key, inverse, want)
		}
	}
	if keys := m.actionKeys(); len(keys) == 0 || !keys[0].Hot {
		t.Errorf("the buttons are %+v, want ron first", keys)
	}
}

// TestSideHandsShowInEveryTerminal covers a terminal that has neither colors nor narrow block
// characters, where two tiles share a cell.
func TestSideHandsShowInEveryTerminal(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			for _, profile := range profiles {
				painted := map[int]int{} // the rows with a part of the hand, by its tiles
				for count := 1; count <= 14; count++ {
					m, g := newTable(t)
					g.SetTestHand(game.SeatEast, tiles(t, noten+"1z")[:count])
					m = withProfile(size.show(m), profile)
					s := m.draw()
					if s.sideHands == 0 {
						return
					}
					g.SetTestHand(game.SeatEast, nil)
					column := s.console - pondWidth - 2 - s.sideHands
					empty := cells(m.draw().String())
					for i, c := range cells(s.String()) {
						if c != empty[i] && i%size.width == column {
							painted[count]++
						}
					}
					rows := (count + 1) / 2 // without colors, only every other tile shows
					if s.tall && profile > colorprofile.ASCII {
						rows = count
					}
					if got := painted[count]; got < rows {
						t.Errorf(
							"%v: %d tiles are on %d rows, want at least %d",
							profile,
							count,
							got,
							rows,
						)
					}
				}
			}
		})
	}
}

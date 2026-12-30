package play

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// windsByHand has the wind of each place at the table in the first five hands.
var windsByHand = []struct {
	hand, you, shimocha, toimen, kamicha string
}{
	{"East 1", "South", "West", "North", "East"},
	{"East 2", "East", "South", "West", "North"},
	{"East 3", "North", "East", "South", "West"},
	{"East 4", "West", "North", "East", "South"},
	{"South 1", "South", "West", "North", "East"},
}

func resize(m Model, width, height int) Model {
	updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return updated.(Model)
}

func plain(screen string) string { return ansiStyle.ReplaceAllString(screen, "") }

// endHand ends the current hand with the outcome and returns the model with the
// panel on the screen.
func endHand(t *testing.T, m Model, outcome game.Outcome) Model {
	t.Helper()
	m.game.SetTestState(game.StateRoundOver{Outcome: outcome})
	if m = m.settle(); m.pendingTransition == nil {
		t.Fatal("the end-of-hand panel is not showing")
	}
	return m
}

// tableInHand plays draws without tenpai until the hand with the given index.
func tableInHand(t *testing.T, renderer Renderer, index int) Model {
	t.Helper()
	m := NewWithMatch(renderer, game.NewMatch(7))
	for range index {
		m = pressKey(t, endHand(t, m, game.OutcomeRyuukyoku{}), "x")
	}
	if got := m.match.HandIndex(); got != index {
		t.Fatalf("hand index = %d, want %d", got, index)
	}
	return m
}

func TestSeatNamesFollowTheDealer(t *testing.T) {
	for index, want := range windsByHand {
		t.Run(want.hand, func(t *testing.T) {
			m := tableInHand(t, UnicodeRenderer{}, index)
			screen := plain(resize(m, 100, 30).View().Content)
			for _, text := range []string{
				fmt.Sprintf("%s  ·  Honba %d", want.hand, index), // every hand was a draw
				"Seat: " + want.you + "  ·",
				"You:    " + want.you + " · 25000",
				"Shimocha · " + want.shimocha + " · 25000",
				"Toimen — " + want.toimen + " · 25000",
				"Kamicha · " + want.kamicha + " · 25000",
			} {
				wantShown(t, screen, text, 1)
			}

			screen = plain(resize(m, 60, 20).View().Content)
			wantShown(t, screen, " · "+want.you[:1]+" · 25000", 1)
			wantShown(t, screen, "You ", 1)
			wantShown(t, screen, want.you+" · 25000", 1)
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

// TestSideLabelsStayOnOneRow covers the small terminals, where "South" and
// "North" are too long for the label that "East" and "West" have.
func TestSideLabelsStayOnOneRow(t *testing.T) {
	for _, size := range []screenSize{{UnicodeRenderer{}, 60, 20}, {ASCIIRenderer{}, 64, 24}} {
		for index, want := range windsByHand {
			t.Run(size.String()+"/"+want.hand, func(t *testing.T) {
				m := resize(tableInHand(t, size.renderer, index), size.width, size.height)
				kamiW, _, shimoW := m.zones()
				for _, side := range []struct {
					label, place, wind string
					room               int
				}{
					{m.renderKamichaColumn(), "Kamicha", want.kamicha, kamiW - 1}, // and a gap
					{m.renderShimochaColumn(), "Shimocha", want.shimocha, shimoW},
				} {
					label, _, _ := strings.Cut(plain(side.label), "\n")
					for _, text := range []string{side.place, side.wind, "25000"} {
						wantShown(t, label, text, 1)
					}
					if w := lipgloss.Width(label); w > side.room {
						t.Errorf("%q is %d columns wide, there is room for %d", label, w, side.room)
					}
				}
			})
		}
	}
}

func TestMeldMarkersNameTheWindOfTheSource(t *testing.T) {
	m := tableInHand(t, UnicodeRenderer{}, 1) // the human is the dealer
	for from, want := range map[game.Seat]string{
		game.SeatEast:  "[N]",
		game.SeatSouth: "[E]",
		game.SeatWest:  "[S]",
		game.SeatNorth: "[W]",
	} {
		owner := from.Next()
		m.game.SetTestMeld(owner, game.Meld{
			Kind: game.MeldPon, Tiles: tiles(t, "555p"), From: from,
		})
		if melds := strings.Join(m.renderMelds(owner), ""); !strings.HasPrefix(melds, want) {
			t.Errorf("the marker of a tile from seat %d is not %s: %q", from, want, melds)
		}
	}
}

// TestEndPanelNamesTheWindsOfTheFinishedHand covers the panel after East 2. The
// match has moved on to East 3 by then.
func TestEndPanelNamesTheWindsOfTheFinishedHand(t *testing.T) {
	won := &calc.Result{Award: score.Compute(1, 30, true, false, false)}
	five := tile.Tile{ID: tile.P5}
	for name, tc := range map[string]struct {
		outcome game.Outcome
		want    []string
	}{
		"ron of the human": {
			game.OutcomeRon{Winner: HumanSeat, Loser: game.SeatWest, Tile: five, Result: won},
			[]string{"RON — East (you) wins on 5p from South", "\n[W] East (you) "},
		},
		"ron from the human": {
			game.OutcomeRon{Winner: game.SeatEast, Loser: HumanSeat, Tile: five, Result: won},
			[]string{"RON — North wins on 5p from East (you)", "\n[W] North "},
		},
		"tsumo of a bot": {
			game.OutcomeTsumo{Winner: game.SeatNorth, Tile: five, Result: won},
			[]string{"TSUMO — West wins on 5p", "\n[W] West "},
		},
		"draw": {game.OutcomeRyuukyoku{}, []string{"RYUUKYOKU"}},
	} {
		t.Run(name, func(t *testing.T) {
			m := tableInHand(t, UnicodeRenderer{}, 1)
			held := tiles(t, "1234m") // one tile for each seat, to tell the rows apart
			for s := range game.Seat(4) {
				m.game.SetTestHand(s, held[s:s+1])
			}
			m = resize(endHand(t, m, tc.outcome), 100, 30)
			panel := plain(m.renderEndPanel())
			for _, want := range tc.want {
				wantShown(t, panel, want, 1)
			}
			for s, name := range []string{"North", "East (you)", "South", "West"} {
				points := fmt.Sprintf("%s %+d (→%d)",
					name, m.pendingTransition.Deltas[s], m.pendingTransition.NewTotals[s])
				wantShown(t, panel, points, 1)
				row := lineWith(t, panel, face(m.renderer, held[s]))
				if got := row[len(nonWinnerRowPrefix):]; !strings.HasPrefix(got, name+" ") {
					t.Errorf("the row of seat %d does not start with %s: %q", s, name, row)
				}
			}
			if t.Failed() {
				t.Log("\n" + panel)
			}
		})
	}
}

func lineWith(t *testing.T, screen, text string) string {
	t.Helper()
	for line := range strings.SplitSeq(screen, "\n") {
		if strings.Contains(line, text) {
			return line
		}
	}
	t.Fatalf("no line with %q:\n%s", text, screen)
	return ""
}

func TestStandingsNameTheWindsOfTheLastHand(t *testing.T) {
	m := tableInHand(t, UnicodeRenderer{}, 1)
	for s, points := range []int{31000, 500, 42000, 26500} {
		m.match.SetTestScore(game.Seat(s), points)
	}
	m = endHand(t, m, game.OutcomeRon{
		Winner: game.SeatWest, Loser: HumanSeat, Tile: tile.Tile{ID: tile.P5},
		Result: &calc.Result{Award: score.Compute(1, 30, false, false, false)},
	})
	screen := plain(pressKey(t, m, "x").View().Content)
	// The win is worth 1000, and 300 more for the honba of the draw in East 1.
	want := `
  South         43300
  North         31000
  West          26500
  East (you)     -800
`
	wantShown(t, screen, want, 1)
	wantShown(t, screen, "tobi: East (you)", 1)
	if t.Failed() {
		t.Log("\n" + screen)
	}
}

func TestToimenRowShowsTheTilesInHand(t *testing.T) {
	for _, renderer := range []Renderer{UnicodeRenderer{}, ASCIIRenderer{}} {
		for name, melds := range meldSets(t, game.SeatEast) {
			t.Run(fmt.Sprintf("%T/%s", renderer, name), func(t *testing.T) {
				m, g := newTable(t)
				m.renderer = renderer
				for _, meld := range melds {
					g.SetTestMeld(game.SeatNorth, meld)
				}
				held := tiles(t, noten)[3*len(melds):]
				for _, hand := range [][]tile.Tile{held, append(held, tile.Tile{ID: tile.P1})} {
					g.SetTestHand(game.SeatNorth, hand)
					back := strings.TrimSpace(renderer.Back()[renderer.Lines()/2])
					if got := strings.Count(m.renderToimenRow(), back); got != len(hand) {
						t.Errorf("%d tile backs, want %d", got, len(hand))
					}
				}
			})
		}
	}
}

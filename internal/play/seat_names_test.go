package play

import (
	"fmt"
	"image/color"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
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

func plain(screen string) string { return ansi.Strip(screen) }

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
		m = pressKey(t, endHand(t, m, game.OutcomeRyuukyoku{}), "enter")
	}
	if got := m.match.HandIndex(); got != index {
		t.Fatalf("hand index = %d, want %d", got, index)
	}
	return m
}

// TestSeatNamesFollowTheDealer looks at the panel beside the table, which has the names,
// and at the console in the middle of every table, which has the winds.
func TestSeatNamesFollowTheDealer(t *testing.T) {
	for index, want := range windsByHand {
		t.Run(want.hand, func(t *testing.T) {
			m := tableInHand(t, HanziRenderer{}, index)
			for s, points := range []int{11100, 22200, 33300, 44400} {
				m.match.SetTestScore(game.Seat(s), points)
			}
			screen := plain(resize(m, 120, 36).View().Content)
			wantShown(t, screen, want.hand, 2)
			wantShown(t, screen, fmt.Sprintf("Honba %d", index), 1) // every hand was a draw
			for _, row := range [][3]string{
				{want.kamicha, "Kamicha", "11100"},
				{want.you, "You", "22200"},
				{want.shimocha, "Shimocha", "33300"},
				{want.toimen, "Toimen", "44400"},
			} {
				line := regexp.MustCompile(" " + row[0][:1] + " " + row[1] + " +" + row[2] + " ")
				if found := line.FindAllString(screen, -1); len(found) != 1 {
					t.Errorf("%d rows for %v, want 1", len(found), row)
				}
			}

			screen = plain(resize(m, 64, 24).View().Content)
			at := func(wind, points string) place {
				found := places(screen, wind[:1]+" "+points)
				if len(found) != 1 {
					t.Fatalf("%d times %s with %s points, want 1:\n%s",
						len(found), wind, points, screen)
				}
				return found[0]
			}
			left, below := at(want.kamicha, "11100"), at(want.you, "22200")
			right, above := at(want.shimocha, "33300"), at(want.toimen, "44400")
			if !(above.row < left.row && left.row < right.row && right.row < below.row) ||
				left.col >= right.col {
				t.Errorf("the seats are not around the console: %v %v %v %v",
					above, left, right, below)
			}
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

// TestConsoleShowsWhoseTurnItIs looks for the wind with the color of what happens now.
func TestConsoleShowsWhoseTurnItIs(t *testing.T) {
	claim := game.StateAwaitingClaims{Discard: tile.New(tile.M5), Discarder: game.SeatWest}
	for name, tc := range map[string]struct {
		hand  string
		state game.State
		want  game.Seat
	}{
		"draw of a bot":              {noten, game.StateAwaitingDraw{Player: game.SeatNorth}, game.SeatNorth},
		"own discard":                {noten + "9m", game.StateAwaitingDiscard{Player: HumanSeat}, HumanSeat},
		"a discard nobody can claim": {"147p147s1122334z", claim, game.SeatWest},
		"a discard the human can pon": {
			"55m47p147s112233z", claim, HumanSeat,
		},
	} {
		for _, size := range screenSizes {
			t.Run(name+"/"+size.String(), func(t *testing.T) {
				m, g := newTable(t)
				g.SetTestHand(HumanSeat, tiles(t, tc.hand))
				g.SetTestState(tc.state)
				m = size.show(m)
				if got := m.activeSeat(); got != tc.want {
					t.Fatalf("the active seat is %d, want %d", got, tc.want)
				}
				s := m.draw()
				all := cells(s.String())
				var lit []string
				for y := s.consoleRow; y < s.consoleRow+consoleRows; y++ {
					for _, c := range all[y*size.width+s.console:][:s.consoleWidth] {
						if c.bg == s.Gold && c.text != "" { // not the second half of a character
							lit = append(lit, c.text)
						}
					}
				}
				if want := []string{m.windMark(tc.want)}; !slices.Equal(lit, want) {
					t.Errorf("the winds %q are lit, want %q:\n%s", lit, want, plain(s.String()))
				}
			})
		}
	}
}

func TestMeldMarksNameTheWindOfTheSource(t *testing.T) {
	five := tile.New(tile.P5)
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			for from, wind := range map[game.Seat]int{
				game.SeatEast: 3, game.SeatSouth: 0, game.SeatWest: 1, game.SeatNorth: 2,
			} {
				for owner := range game.Seat(4) {
					if owner == from {
						continue
					}
					m := size.show(tableInHand(t, size.renderer, 1)) // the human is the dealer
					m.game.SetTestMeld(owner, game.Meld{
						Kind: game.MeldPon, Tiles: tiles(t, "555p"), From: from,
					})
					screen := wantFit(t, m, size)
					shown := smallTiles(screen, size.renderer, five)
					if len(shown) != 3 {
						t.Fatalf("%d 5p, want 3:\n%s", len(shown), screen)
					}
					mark := size.language.WindMarks[wind]
					want := place{shown[0].row, shown[0].col - lipgloss.Width(mark)}
					if !slices.Contains(places(screen, mark), want) {
						t.Errorf("no %s before the tile of seat %d from seat %d:\n%s",
							mark, owner, from, screen)
					}
				}
			}
		})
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
			[]string{" RON ", "You (East)", "on 5p from Shimocha"},
		},
		"ron from the human": {
			game.OutcomeRon{Winner: game.SeatEast, Loser: HumanSeat, Tile: five, Result: won},
			[]string{" RON ", "Kamicha (North)", "on 5p from You"},
		},
		"tsumo of a bot": {
			game.OutcomeTsumo{Winner: game.SeatNorth, Tile: five, Result: won},
			[]string{" TSUMO ", "Toimen (West)", "on 5p"},
		},
		"draw": {game.OutcomeRyuukyoku{}, []string{" RYUUKYOKU "}},
	} {
		t.Run(name, func(t *testing.T) {
			m := tableInHand(t, HanziRenderer{}, 1)
			m = resize(endHand(t, m, tc.outcome), 80, 24)
			panel := plain(m.View().Content)
			wantShown(t, panel, "East 2", 1)
			for _, want := range tc.want {
				wantShown(t, panel, want, 1)
			}
			last := -1
			for _, seat := range []struct {
				name string
				seat game.Seat
			}{
				{"E You", HumanSeat},
				{"S Shimocha", game.SeatWest},
				{"W Toimen", game.SeatNorth},
				{"N Kamicha", game.SeatEast},
			} {
				delta := "0"
				if d := m.pendingTransition.Deltas[seat.seat]; d != 0 {
					delta = fmt.Sprintf("%+d", d)
				}
				row := regexp.MustCompile(fmt.Sprintf(`%s .*%s +%d `,
					seat.name, regexp.QuoteMeta(delta), m.pendingTransition.NewTotals[seat.seat]))
				at := row.FindStringIndex(panel)
				if at == nil || at[0] < last {
					t.Errorf("no row for %s with %s after the one before it", seat.name, delta)
					continue
				}
				last = at[0]
			}
			if t.Failed() {
				t.Log("\n" + panel)
			}
		})
	}
}

func TestStandingsNameTheWindsOfTheLastHand(t *testing.T) {
	m := tableInHand(t, HanziRenderer{}, 1)
	for s, points := range []int{31000, 500, 42000, 26500} {
		m.match.SetTestScore(game.Seat(s), points)
	}
	m = endHand(t, m, game.OutcomeRon{
		Winner: game.SeatWest, Loser: HumanSeat, Tile: tile.Tile{ID: tile.P5},
		Result: &calc.Result{Award: score.Compute(1, 30, false, false, false)},
	})
	screen := plain(pressKey(t, m, "enter").View().Content)
	// The win is worth 1000, and 300 more for the honba of the draw in East 1.
	var rows []string
	for line := range strings.SplitSeq(screen, "\n") {
		fields := strings.Fields(strings.ReplaceAll(line, paint.Mark.Bar, ""))
		if len(fields) == 4 && slices.Contains(text.English.Ranks[:], fields[0]) {
			rows = append(rows, strings.Join(fields, " "))
		}
	}
	want := []string{
		"1st S Shimocha 43300", "2nd N Kamicha 31000", "3rd W Toimen 26500", "4th E You -800",
	}
	if !slices.Equal(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
	wantShown(t, screen, "You (East) has less than 0 points.", 1)
	if t.Failed() {
		t.Log("\n" + screen)
	}
}

// TestOpponentsShowTheirTilesInHand counts the backs of the far seat, and the height of
// the hands at the sides.
func TestOpponentsShowTheirTilesInHand(t *testing.T) {
	for _, size := range screenSizes {
		for name, melds := range meldSets(t, game.SeatEast) {
			t.Run(size.String()+"/"+name, func(t *testing.T) {
				m, g := newTable(t)
				for s := range game.Seat(4) {
					for _, meld := range melds {
						g.SetTestMeld(s, meld)
					}
				}
				m = size.show(m)
				held := tiles(t, noten)[3*len(melds):]
				sides := map[int]int{} // the painted halves at the sides, by the tiles in hand
				for _, hand := range [][]tile.Tile{held, append(slices.Clone(held), tile.New(tile.P1))} {
					for s := range game.Seat(4) {
						if s != HumanSeat {
							g.SetTestHand(s, hand)
						}
					}
					s := m.draw()
					rows := strings.Split(plain(s.String()), "\n")
					backs := slices.DeleteFunc(
						places(rows[s.backsRow], paint.Mark.Back),
						func(at place) bool { return at.col >= s.table }, // no dora yet
					)
					if len(backs) != len(hand) {
						t.Errorf(
							"%d tile backs, want %d:\n%s",
							len(backs),
							len(hand),
							rows[s.backsRow],
						)
					}
					if s.sideHands == 0 {
						continue
					}
					all := cells(s.String())
					for row := range size.height {
						for _, c := range all[row*size.width:][:s.sideHands] {
							for _, ink := range []color.Color{c.fg, c.bg} {
								if ink == s.Back || ink == s.BackAlt {
									sides[len(hand)]++
								}
							}
						}
					}
				}
				if paint.Blocks && len(sides) == 2 && sides[len(held)] >= sides[len(held)+1] {
					t.Errorf("the hand at the side does not grow with a draw: %v", sides)
				}
			})
		}
	}
}

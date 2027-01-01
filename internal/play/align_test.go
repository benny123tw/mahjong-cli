package play

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// spareColumns makes a terminal wider than the smallest one of its tier. A screen
// that fills the width is not centred.
const spareColumns = 5

// theOnly returns the place of a tile that has to be on the screen once.
func theOnly(t *testing.T, x tile.Tile, found []place) place {
	t.Helper()
	if len(found) != 1 {
		t.Fatalf("%s is on the screen %d times, want 1", x, len(found))
	}
	return found[0]
}

// The rows of the hands differ in length, because a winner has one tile more and
// melds need markers and gaps.
func TestEndPanelHandsStartInOneColumn(t *testing.T) {
	win := tile.Tile{ID: tile.S9}
	result := &calc.Result{Award: score.Compute(1, 30, false, false, false)}
	outcomes := map[string]game.Outcome{
		"ron": game.OutcomeRon{
			Winner: HumanSeat, Loser: game.SeatEast, Tile: win, Result: result,
		},
		"tsumo": game.OutcomeTsumo{Winner: HumanSeat, Tile: win, Result: result},
		"draw":  game.OutcomeRyuukyoku{TenpaiPlayers: []game.Seat{HumanSeat}},
	}
	first := tiles(t, "1234m") // the first tile of each hand, to find its row
	for _, size := range screenSizes {
		for kind, outcome := range outcomes {
			t.Run(size.String()+"/"+kind, func(t *testing.T) {
				m := tableInHand(t, size.renderer, 0)
				pon := game.Meld{
					Kind: game.MeldPon, Tiles: tiles(t, "555p"), From: game.SeatWest,
				}
				m.game.SetTestMeld(game.SeatNorth, pon)
				for s, rest := range []string{"111222333444s", "111222333444s", "111222333444s", "111222333s"} {
					m.game.SetTestHand(game.Seat(s), append(tiles(t, rest), first[s]))
				}
				if kind == "tsumo" {
					m.game.SetTestHand(
						HumanSeat,
						append(tiles(t, "111222333444s"), first[HumanSeat], win),
					)
				}
				m = resize(size.show(endHand(t, m, outcome)), size.width+spareColumns, size.height)
				if w := lipgloss.Width(m.renderEndPanel()); w >= m.width {
					t.Fatalf("the panel is %d columns wide and is not centred in %d", w, m.width)
				}
				screen := plain(m.View().Content)

				column := func(x tile.Tile) int {
					return theOnly(t, x, handTiles(screen, size.renderer, x)).col
				}
				want := column(first[0])
				for s := range game.Seat(4) {
					if got := column(first[s]); got != want {
						t.Errorf("the hand of %s starts in column %d, the first one in %d",
							m.windName(s), got, want)
					}
				}
				marker := "[" + size.language.WindMarks[2] + "]"
				if n := strings.Count(screen, marker); n != 1 {
					t.Errorf(
						"%s is on the screen %d times, want 1 for the tile from West",
						marker,
						n,
					)
				}
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
	}
}

// Cards have no border, so two hands without a row between them look like one block.
func TestEndPanelKeepsCardHandsApart(t *testing.T) {
	first := tiles(t, "1234m")
	for _, size := range screenSizes {
		if size.renderer.Boxed() {
			continue
		}
		t.Run(size.String(), func(t *testing.T) {
			m := tableInHand(t, size.renderer, 0)
			for s := range game.Seat(4) {
				m.game.SetTestHand(s, append(tiles(t, "111222333444s"), first[s]))
			}
			m = size.show(endHand(t, m, game.OutcomeRyuukyoku{}))
			screen := m.View().Content
			row := func(s game.Seat) int {
				return theOnly(t, first[s], handTiles(screen, size.renderer, first[s])).row
			}
			for s := range game.Seat(3) {
				if got := row(s+1) - row(s); got <= handRows {
					t.Errorf(
						"the hand of seat %d starts %d rows below the one before, want more than %d:\n%s",
						s+1,
						got,
						handRows,
						plain(screen),
					)
				}
			}
		})
	}
}

func TestRowsOfAPondStartInOneColumn(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m := tableInHand(t, size.renderer, 0)
			for s := range game.Seat(4) {
				m.game.SetTestHand(s, tiles(t, "1112223334445s"))
			}
			ponds := map[game.Seat][]tile.Tile{
				game.SeatNorth: tiles(t, "123456789p34z"),
				HumanSeat:      tiles(t, "123456789m12z"),
			}
			for s, pond := range ponds {
				m.game.SetTestPond(s, pond)
			}
			// The tight form has one row. One more line keeps the smallest terminals out of it.
			m = resize(size.show(m), size.width+spareColumns, size.height+1)
			if w := lipgloss.Width(m.renderLayout()); w >= m.width {
				t.Fatalf("the table is %d columns wide and is not centred in %d", w, m.width)
			}
			screen := plain(m.View().Content)
			for s, pond := range ponds {
				column := func(x tile.Tile) int {
					return theOnly(t, x, smallTiles(screen, size.renderer, x)).col
				}
				want, got := column(pond[0]), column(pond[m.widePondTilesPerRow()])
				if got != want {
					t.Errorf("row 2 of the pond of %s starts in column %d, row 1 in %d",
						m.windName(s), got, want)
				}
			}
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

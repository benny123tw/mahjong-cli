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
const spareColumns = 6

// columnOf returns the screen column where the text starts.
func columnOf(t *testing.T, screen, text string) int {
	t.Helper()
	before, _, _ := strings.Cut(lineWith(t, screen, text), text)
	return lipgloss.Width(before)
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
				m = resize(endHand(t, m, outcome), size.width+spareColumns, size.height)
				if w := lipgloss.Width(m.renderEndPanel()); w >= m.width {
					t.Fatalf("the panel is %d columns wide and is not centred in %d", w, m.width)
				}
				screen := plain(m.View().Content)

				want := columnOf(t, screen, face(size.renderer, first[0]))
				for s := range game.Seat(4) {
					if got := columnOf(t, screen, face(size.renderer, first[s])); got != want {
						t.Errorf("the hand of %s starts in column %d, the first one in %d",
							m.windName(s), got, want)
					}
				}
				if n := strings.Count(screen, "[W]"); n != 1 {
					t.Errorf("[W] is on the screen %d times, want 1 for the tile from West", n)
				}
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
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
			m = resize(m, size.width+spareColumns, size.height+1)
			if w := lipgloss.Width(m.renderLayout()); w >= m.width {
				t.Fatalf("the table is %d columns wide and is not centred in %d", w, m.width)
			}
			screen := plain(m.View().Content)
			for s, pond := range ponds {
				perRow := m.widePondTilesPerRow()
				text := func(i int) string {
					return strings.TrimSpace(pondRendererFor(size.renderer).Tile(pond[i])[0])
				}
				want, got := columnOf(t, screen, text(0)), columnOf(t, screen, text(perRow))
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

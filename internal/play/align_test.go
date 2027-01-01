package play

import (
	"strings"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// theOnly returns the place of a tile that has to be on the screen once.
func theOnly(t *testing.T, x tile.Tile, found []place) place {
	t.Helper()
	if len(found) != 1 {
		t.Fatalf("%s is on the screen %d times, want 1", x, len(found))
	}
	return found[0]
}

// The rows of the hands differ in length, because melds need gaps.
func TestEndPanelHandsStartInOneColumn(t *testing.T) {
	win := tile.Tile{ID: tile.S9}
	result := &calc.Result{Award: score.Compute(1, 30, false, false, false)}
	outcomes := map[string]game.Outcome{
		"ron": game.OutcomeRon{
			Winner: HumanSeat, Loser: game.SeatEast, Tile: win, Result: result,
		},
		"draw": game.OutcomeRyuukyoku{TenpaiPlayers: []game.Seat{HumanSeat}},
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
				m = size.show(endHand(t, m, outcome))
				screen := wantFit(t, m, size)
				if strings.Contains(screen, "V "+size.language.KeyHands) {
					screen = wantFit(t, pressKey(t, m, "v"), size)
				}

				want := theOnly(t, first[0], smallTiles(screen, size.renderer, first[0])).col
				for s := range game.Seat(4) {
					if s == HumanSeat && kind == "ron" {
						theOnly(t, first[s], handTiles(screen, size.renderer, first[s]))
						continue
					}
					got := theOnly(t, first[s], smallTiles(screen, size.renderer, first[s])).col
					if got != want {
						t.Errorf("the hand of %s starts in column %d, the first one in %d",
							m.windName(s), got, want)
					}
				}
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
	}
}

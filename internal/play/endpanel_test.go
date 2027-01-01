package play

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
)

// wantEndPanelKeys checks the last row of an end-of-hand panel in English.
func wantEndPanelKeys(t *testing.T, screen string) {
	t.Helper()
	rows := strings.Split(plain(screen), "\n")
	row := rows[len(rows)-1]
	if !strings.HasPrefix(row, "  Enter  Next hand ") ||
		!strings.HasSuffix(row, " Y Yaku   Q Quit ") {
		t.Errorf("the last row is %q", row)
	}
}

// TestOnlyEnterGoesOnFromTheEndPanel presses the keys that a player can still have in
// mind for the table when the panel comes up.
func TestOnlyEnterGoesOnFromTheEndPanel(t *testing.T) {
	others := []string{
		"l", "h", "left", "right", "up", "down", "1", "9", "d", "r", "t", "k", "p", "c",
		"?", " ", "space", "esc", "x", "n",
	}
	for name, hand := range map[string]int{"East 1": 0, "last hand": 7} {
		t.Run(name, func(t *testing.T) {
			m, g := newTable(t)
			m.match.SetTestHandIndex(hand)
			m = resize(endHand(t, m, game.OutcomeRyuukyoku{}), 80, 24)
			view, saved := m.View().Content, m.saved
			for _, key := range others {
				updated, cmd := m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
				m = updated.(Model)
				if m.pendingTransition == nil || m.View().Content != view || cmd != nil {
					t.Fatalf("%q acts on the panel, with a command = %v:\n%s",
						key, cmd != nil, plain(m.View().Content))
				}
			}
			if m.saved != saved {
				t.Errorf("the save went from %+v to %+v", saved, m.saved)
			}

			m = pressKey(t, m, "enter")
			if m.pendingTransition != nil {
				t.Fatal("enter does not go on")
			}
			if last := hand == 7; m.match.IsFinished() != last || (m.game == g) != last {
				t.Errorf("finished = %v, a new hand = %v", m.match.IsFinished(), m.game != g)
			}
		})
	}
}

// TestHandsKeyShowsTheHandsOfTheOthers wins with so many melds that a small terminal has
// no room for everything. The key of the panel must not skip it.
func TestHandsKeyShowsTheHandsOfTheOthers(t *testing.T) {
	win := tile.New(tile.S9)
	result := &calc.Result{
		YakuMatches: []yaku.Match{
			{Name: "Riichi", Han: 1},
			{Name: "Ippatsu", Han: 1},
			{Name: "Pinfu", Han: 1},
			{Name: "Tanyao", Han: 1},
			{Name: "Iipeikou", Han: 1},
			{Name: "Sanshoku doujun", Han: 2},
		},
		Han: 7, Fu: 30, Award: score.Compute(7, 30, false, false, false),
	}
	for name, size := range map[string][2]int{"needed": {64, 24}, "not needed": {120, 36}} {
		t.Run(name, func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(HumanSeat, tiles(t, "1112223334447z"))
			for _, s := range []game.Seat{game.SeatEast, game.SeatWest, game.SeatNorth} {
				g.SetTestHand(s, tiles(t, "1112223m"))
				for _, meld := range meldSets(t, HumanSeat)["2 melds"] {
					g.SetTestMeld(s, meld)
				}
			}
			m = resize(endHand(t, m, game.OutcomeRon{
				Winner: HumanSeat, Loser: game.SeatEast, Tile: win, Result: result,
			}), size[0], size[1])
			before := plain(m.View().Content)
			needed := name == "needed"
			if got := strings.Contains(before, "V Hands"); got != needed {
				t.Fatalf("shows the key = %v:\n%s", got, before)
			}
			five := tile.New(tile.P5)
			if got := len(smallTiles(before, m.renderer, five)); (got == 0) != needed {
				t.Errorf("%d 5p before the key:\n%s", got, before)
			}

			m = pressKey(t, m, "v")
			after := plain(m.View().Content)
			if got := len(smallTiles(after, m.renderer, five)); got != 12 {
				t.Errorf("%d 5p after the key, want 12:\n%s", got, after)
			}
			if m.pendingTransition == nil {
				t.Error("the key skips the panel")
			}
			if m = pressKey(t, m, "v"); plain(m.View().Content) != before {
				t.Error("the key does not go back to the result")
			}

			m = pressKey(t, endHand(t, pressKey(t, pressKey(t, m, "v"), "enter"), game.OutcomeRon{
				Winner: HumanSeat, Loser: game.SeatEast, Tile: win, Result: result,
			}), "x")
			wantShown(
				t,
				plain(m.View().Content),
				"Riichi",
				1,
			) // the next panel starts with the result
		})
	}
}

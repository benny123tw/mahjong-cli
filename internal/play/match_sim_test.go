package play

import (
	"fmt"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// pressKey sends one key to the model, the way bubbletea does.
func pressKey(t *testing.T, m Model, key string) Model {
	t.Helper()
	msg := tea.KeyPressMsg{Code: rune(key[0]), Text: key}
	updated, _ := m.Update(msg)
	return updated.(Model)
}

// fingerprint identifies the engine position. Two equal fingerprints around
// an input mean that the input did nothing.
func fingerprint(m Model) string {
	return fmt.Sprintf(
		"%d/%d/%v/%d",
		m.match.HandIndex(), m.match.Honba(), m.game.State(), len(m.game.EventLog()),
	)
}

// policies are the keys that the simulated human tries, in order, whenever the
// game waits for a decision. The first key that changes the game counts.
var policies = map[string][]string{
	"closed": {"t", "r", "d", " "},
	// The 2 picks a chi when the c opens the menu.
	"caller": {"t", "r", "k", "p", "c", "d", "2", " "},
}

// playMatch plays a match through Model.Update. Bots move on BotTickMsg.
// check runs after each input.
func playMatch(t *testing.T, gm *game.Match, keys []string, check func(Model)) {
	t.Helper()
	m := NewWithMatch(HanziRenderer{}, gm)
	ticks := 0 // bot ticks on their way
	schedule := func(cmd tea.Cmd) {
		if cmd != nil {
			ticks++
		}
	}
	press := func(key string) {
		updated, cmd := m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
		m = updated.(Model)
		schedule(cmd)
	}
	schedule(m.Init())
	for range 20000 {
		if m.pendingTransition != nil {
			press("x")
			continue
		}
		if m.match.IsFinished() {
			return
		}
		before := fingerprint(m)
		if m.isBotTurn() {
			if ticks != 1 {
				t.Fatalf("%d ticks on their way on a bot's turn, want 1", ticks)
			}
			ticks--
			updated, cmd := m.Update(BotTickMsg{game: m.game})
			m = updated.(Model)
			schedule(cmd)
		} else {
			for _, key := range keys {
				if press(key); m.pendingTransition != nil || fingerprint(m) != before {
					break
				}
			}
		}
		check(m)
		if m.pendingTransition == nil && fingerprint(m) == before {
			t.Fatalf("game is stuck in %#v, ack %q", m.game.State(), m.ackText)
		}
	}
	t.Fatal("match did not finish")
}

func TestMatchesFinishAndConserveTilesAndPoints(t *testing.T) {
	for name, keys := range policies {
		for seed := int64(1); seed <= 25; seed++ {
			t.Run(fmt.Sprintf("%s/seed=%d", name, seed), func(t *testing.T) {
				t.Parallel()
				gm := game.NewMatch(seed)
				scores := gm.Scores()
				playMatch(t, gm, keys, func(m Model) {
					if tr := m.pendingTransition; tr != nil {
						for s := range scores {
							scores[s] += tr.Deltas[s]
						}
						if scores != tr.NewTotals {
							t.Fatalf(
								"deltas %v lead to %v, want %v",
								tr.Deltas,
								scores,
								tr.NewTotals,
							)
						}
					}
					checkPoints(t, m)
					checkTiles(t, m.game)
				})
			})
		}
	}
}

func TestMatchesFinishAfterTheEastRound(t *testing.T) {
	for name, keys := range policies {
		for seed := int64(1); seed <= 25; seed++ {
			t.Run(fmt.Sprintf("%s/seed=%d", name, seed), func(t *testing.T) {
				t.Parallel()
				gm := game.NewMatchWithOptions(
					seed,
					game.MatchOptions{Akadora: true, EastOnly: true},
				)
				playMatch(t, gm, keys, func(m Model) { checkPoints(t, m) })
				reason := gm.FinalOutcome().Reason
				if hands := gm.HandIndex(); hands != 4 && reason != "tobi" {
					t.Errorf("the match ended after %d hands: %s", hands, reason)
				}
			})
		}
	}
}

func checkPoints(t *testing.T, m Model) {
	t.Helper()
	total := 1000 * m.match.RiichiSticks()
	for _, points := range m.match.Scores() {
		total += points
	}
	if total != 100000 {
		t.Fatalf("scores plus riichi sticks = %d, want 100000", total)
	}
}

// checkTiles verifies that calls and kans neither create nor lose tiles.
func checkTiles(t *testing.T, g *game.Game) {
	t.Helper()
	var visible []tile.Tile
	for s := range game.Seat(4) {
		visible = slices.Concat(visible, g.Hand(s), g.Discards(s))
		for _, m := range g.Melds(s) {
			visible = append(visible, m.Tiles...)
		}
	}
	// A kan takes a replacement tile, and the live wall gives one up for it.
	if want := 4*13 + (70 - g.Wall().LiveRemaining()); len(visible) != want {
		t.Fatalf("%d tiles outside the wall, want %d", len(visible), want)
	}
	counts, reds := map[uint8]int{}, map[uint8]int{}
	for _, x := range visible {
		if counts[x.ID]++; counts[x.ID] > 4 {
			t.Fatalf("more than 4 copies of %v outside the wall", x)
		}
		if x.Red {
			reds[x.ID]++
		}
		if reds[x.ID] > 1 || (counts[x.ID] == 4 && reds[x.ID] == 0 && isFive(x)) {
			t.Fatalf("%d red copies among %d of %v", reds[x.ID], counts[x.ID], x)
		}
	}
}

func isFive(x tile.Tile) bool { return x.ID < tile.EastWind && x.Rank() == 5 }

package play

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
)

// endPanelFooter is the last row of the panel in English.
const endPanelFooter = "Enter Continue   Y Yaku   Q Quit"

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

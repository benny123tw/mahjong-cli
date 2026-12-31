package play

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
)

// leaveKey sends the key and returns the message that comes out of it.
func leaveKey(t *testing.T, m Model, key tea.KeyPressMsg) tea.Msg {
	t.Helper()
	_, cmd := m.Update(key)
	if cmd == nil {
		t.Fatalf("%s returned no command", key)
	}
	return cmd()
}

func TestLeavingAMatch(t *testing.T) {
	playing, _ := newTable(t)
	finished, _ := newTable(t)
	finished.match.SetTestScore(game.SeatEast, -100)
	finished.game.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRyuukyoku{}})
	finished = pressKey(t, finished.settle(), "x")
	if !finished.match.IsFinished() || finished.pendingTransition != nil {
		t.Fatal("the final standings are not showing")
	}

	for name, m := range map[string]Model{"playing": playing, "standings": finished} {
		t.Run(name, func(t *testing.T) {
			msg := leaveKey(t, m, tea.KeyPressMsg{Code: 'q', Text: "q"})
			if _, ok := msg.(LeaveMsg); !ok {
				t.Fatalf("q sends %T, want LeaveMsg", msg)
			}
			_, cmd := m.Update(msg)
			if cmd == nil {
				t.Fatal("without a host, LeaveMsg does nothing")
			}
			if msg := cmd(); msg != tea.Quit() {
				t.Errorf("without a host, LeaveMsg leads to %T, want tea.QuitMsg", msg)
			}
			msg = leaveKey(t, m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
			if msg != tea.Quit() {
				t.Errorf("ctrl+c sends %T, want tea.QuitMsg", msg)
			}
		})
	}
}

func TestQOnTheEndPanelGoesOnToTheNextHand(t *testing.T) {
	m, g := newTable(t)
	g.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRyuukyoku{}})
	m = m.settle()
	if m.pendingTransition == nil {
		t.Fatal("the end-of-hand panel is not showing")
	}
	if m = pressKey(t, m, "q"); m.pendingTransition != nil || m.game == g {
		t.Error("q on the panel did not start the next hand")
	}
}

func TestTickOfALeftMatchDoesNotDriveTheNext(t *testing.T) {
	t.Parallel()
	left := NewWithMatch(HanziRenderer{}, game.NewMatch(7))
	next := NewWithMatch(HanziRenderer{}, game.NewMatch(7))
	late := left.Init()()

	before := fingerprint(next)
	updated, cmd := next.Update(late)
	if after := fingerprint(updated.(Model)); after != before {
		t.Errorf("the tick of the left match moved the next one from %s to %s", before, after)
	}
	if cmd != nil {
		t.Error("the tick of the left match scheduled a second tick in the next one")
	}

	before = fingerprint(left)
	if left.Update(late); fingerprint(left) == before {
		t.Error("the tick does not drive its own match")
	}
}

func TestFirstTurnOnTheScreenSelectsTheDrawnTile(t *testing.T) {
	match := game.NewMatch(7)
	g := match.CurrentGame()
	g.SetTestState(game.StateAwaitingDraw{Player: HumanSeat})

	m := NewWithMatch(HanziRenderer{}, match)
	if m.Init() != nil {
		t.Error("Init scheduled a bot tick on the human's turn")
	}
	if got := len(g.Hand(HumanSeat)); got != 14 {
		t.Fatalf("%d tiles in the hand, want 14 after one draw", got)
	}
	if m.cursor != 13 {
		t.Errorf("cursor = %d, want 13, the drawn tile", m.cursor)
	}
}

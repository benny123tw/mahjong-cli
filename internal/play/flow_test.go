package play

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

const (
	noten  = "147m147p147s1234z"
	tenpai = "123m456p78s555z22p" // waits on 6s and 9s
)

func tiles(t *testing.T, s string) []tile.Tile {
	t.Helper()
	out, err := tile.ParseTiles(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return out
}

// newTable returns a model of a round in which nobody is near tenpai.
func newTable(t *testing.T) (Model, *game.Game) {
	t.Helper()
	match := game.NewMatch(7)
	g := match.CurrentGame()
	for s := range game.Seat(4) {
		g.SetTestHand(s, tiles(t, noten))
	}
	return NewWithMatch(UnicodeRenderer{}, match), g
}

func openForClaims(t *testing.T, g *game.Game, from game.Seat, discard string) {
	t.Helper()
	g.SetTestPond(from, tiles(t, discard))
	g.SetTestState(game.StateAwaitingClaims{Discard: tiles(t, discard)[0], Discarder: from})
}

func tick(m Model) Model {
	updated, _ := m.Update(BotTickMsg{})
	return updated.(Model)
}

func wantWinner(t *testing.T, m Model, want game.Seat) {
	t.Helper()
	over, ok := m.game.State().(game.StateRoundOver)
	if !ok {
		t.Fatalf("state = %#v, want a finished round", m.game.State())
	}
	var got game.Seat
	switch o := over.Outcome.(type) {
	case game.OutcomeRon:
		got = o.Winner
	case game.OutcomeTsumo:
		got = o.Winner
	default:
		t.Fatalf("outcome = %#v, want a win", over.Outcome)
	}
	if got != want {
		t.Errorf("winner = %v, want %v", got, want)
	}
	if m.pendingTransition == nil {
		t.Error("the end-of-hand panel is not showing")
	}
}

func TestBotRonBeatsTheHumansAnswer(t *testing.T) {
	for _, key := range []string{"c", " "} {
		t.Run("key "+key, func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(game.SeatSouth, tiles(t, "78s147m147p1s1234z"))
			g.SetTestHand(game.SeatWest, tiles(t, tenpai))
			openForClaims(t, g, game.SeatEast, "9s")
			wantWinner(t, pressKey(t, m, key), game.SeatWest)
		})
	}
}

func TestOpenHandsCanWin(t *testing.T) {
	const concealed = "123m456p78s22p"
	pon := func(t *testing.T) game.Meld {
		return game.Meld{Kind: game.MeldPon, Tiles: tiles(t, "555z"), From: game.SeatNorth}
	}
	t.Run("human ron", func(t *testing.T) {
		m, g := newTable(t)
		g.SetTestHand(game.SeatSouth, tiles(t, concealed))
		g.SetTestMeld(game.SeatSouth, pon(t))
		openForClaims(t, g, game.SeatEast, "9s")
		if m.isBotTurn() {
			t.Fatal("the game does not wait for the human's ron")
		}
		wantWinner(t, pressKey(t, m, "r"), game.SeatSouth)
	})
	t.Run("bot ron", func(t *testing.T) {
		m, g := newTable(t)
		g.SetTestHand(game.SeatWest, tiles(t, concealed))
		g.SetTestMeld(game.SeatWest, pon(t))
		openForClaims(t, g, game.SeatEast, "9s")
		wantWinner(t, tick(m), game.SeatWest)
	})
	t.Run("bot tsumo", func(t *testing.T) {
		m, g := newTable(t)
		g.SetTestHand(game.SeatWest, tiles(t, concealed+"9s"))
		g.SetTestMeld(game.SeatWest, pon(t))
		g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatWest})
		wantWinner(t, tick(m), game.SeatWest)
	})
}

func TestChankanWindowWaitsForTheHuman(t *testing.T) {
	setup := func(t *testing.T) (Model, *game.Game) {
		m, g := newTable(t)
		g.SetTestHand(game.SeatSouth, tiles(t, tenpai))
		g.SetTestHand(game.SeatWest, tiles(t, "9s147m147p1234z"))
		g.SetTestMeld(game.SeatWest, game.Meld{Kind: game.MeldPon, Tiles: tiles(t, "999s")})
		g.SetTestState(game.StateAwaitingChankan{
			UpgradeTile: tile.Tile{ID: tile.S9}, Declarer: game.SeatWest,
		})
		if m.isBotTurn() {
			t.Fatal("the game does not wait for the human's chankan")
		}
		if footer := m.RenderCallFooter(); !strings.Contains(footer, "[R]on") {
			t.Errorf("call footer = %q, want a ron prompt", footer)
		}
		return m, g
	}
	t.Run("ron", func(t *testing.T) {
		m, _ := setup(t)
		wantWinner(t, pressKey(t, m, "r"), game.SeatSouth)
	})
	t.Run("pass", func(t *testing.T) {
		m, g := setup(t)
		pressKey(t, m, " ")
		if got := g.Melds(game.SeatWest)[0].KanKind; got != game.KanShouminkan {
			t.Errorf("kan kind after a pass = %v, want a shouminkan", got)
		}
	})
}

func TestRiichiBotDiscardsTheDrawnTile(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatWest, tiles(t, tenpai+"4m"))
	g.SetTestRiichiDeclared(game.SeatWest, true)
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatWest})
	tick(m)
	pond := g.Discards(game.SeatWest)
	if len(pond) != 1 || pond[0].ID != tile.M4 {
		t.Errorf("pond = %v, want the drawn 4m", pond)
	}
}

func TestKeyDuringABotTurnSchedulesNoSecondTick(t *testing.T) {
	m, g := newTable(t)
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatWest})
	if m.maybeBotTickCmd() == nil {
		t.Fatal("no tick for the bot's turn")
	}
	if _, cmd := m.handleKeyPress("left"); cmd != nil {
		t.Error("a key press on the bot's turn scheduled another tick")
	}
}

func TestLastHandShowsItsPanelBeforeTheStandings(t *testing.T) {
	m, g := newTable(t)
	m.match.SetTestScore(game.SeatEast, 500)
	g.SetTestHand(game.SeatWest, tiles(t, tenpai))
	openForClaims(t, g, game.SeatEast, "9s")

	m = tick(m)
	if view := m.View().Content; !strings.Contains(view, "RON") {
		t.Fatalf("no end-of-hand panel after the winning tick:\n%s", view)
	}
	m = pressKey(t, m, "x")
	if view := m.View().Content; !strings.Contains(view, "tobi: East") {
		t.Errorf("no standings after the panel:\n%s", view)
	}
}

func TestFooterLightsUpTheKeysThatWork(t *testing.T) {
	tests := []struct {
		name, hand string
		live, dead string
	}{
		{"nothing to declare", noten + "9m", "D", "R T K"},
		{"riichi", tenpai + "9m", "D R", "T K"},
		{"win", tenpai + "9s", "D R T", "K"},
		{"ankan", "1111m47m147p147s12z", "D K", "R T"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(game.SeatSouth, tiles(t, tc.hand))
			g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
			footer := m.renderFooter()
			for _, b := range footerKeys {
				label := b.Key + " " + b.Label
				live := strings.Contains(footer, liveKeyStyle.Render(label))
				if strings.Contains(tc.live, b.Key) && !live {
					t.Errorf("%q is not live", label)
				}
				if strings.Contains(tc.dead, b.Key) && live {
					t.Errorf("%q is not greyed", label)
				}
			}
		})
	}
}

func TestFuritenBadgeShowsOnTheHumansTurn(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, tenpai+"4m"))
	g.SetTestPond(game.SeatSouth, tiles(t, "6s"))
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	if footer := m.renderFooter(); !strings.Contains(footer, "FURITEN") {
		t.Errorf("footer = %q, want a furiten badge", footer)
	}
}

func TestDrawnTileGapInAnOpenHand(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, "123m456p78s22p9s"))
	g.SetTestMeld(game.SeatSouth, game.Meld{Kind: game.MeldPon, Tiles: tiles(t, "555z")})
	for _, tc := range []struct {
		state game.StateAwaitingDiscard
		want  int
	}{
		{game.StateAwaitingDiscard{Player: game.SeatSouth}, 10},
		{game.StateAwaitingDiscard{Player: game.SeatSouth, AfterCall: true}, -1},
	} {
		g.SetTestState(tc.state)
		if got := m.drawnTileIndex(); got != tc.want {
			t.Errorf("drawnTileIndex in %+v = %d, want %d", tc.state, got, tc.want)
		}
	}
}

func TestStatusBarShowsEveryDoraIndicator(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, "1111m47m147p147s12z"))
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	m = pressKey(t, m, "k")
	indicators := g.DoraIndicators()
	if len(indicators) != 2 {
		t.Fatalf("%d indicators after a kan, want 2", len(indicators))
	}
	want := indicators[0].String() + " " + indicators[1].String()
	if status := m.renderStatus(); !strings.Contains(status, want) {
		t.Errorf("status = %q, want it to show %q", status, want)
	}
}

func TestPlayScreenFitsTheTerminal(t *testing.T) {
	for _, size := range []struct{ width, height int }{{60, 20}, {80, 24}, {100, 30}, {120, 36}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(game.SeatSouth, tiles(t, "1111m47m147p147s12z"))
			g.SetTestPond(game.SeatSouth, tiles(t, "9m"))
			g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
			updated, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			m = pressKey(t, updated.(Model), "k")
			m = pressKey(t, m, "t") // adds a message to the footer
			screen := m.View().Content
			for line := range strings.Lines(screen) {
				if w := lipgloss.Width(strings.TrimRight(line, "\n")); w > size.width {
					t.Errorf("line is %d columns wide: %q", w, line)
				}
			}
			if h := lipgloss.Height(screen); h > size.height {
				t.Errorf("screen is %d rows high", h)
			}
			for _, want := range []string{"25000", "Quit", m.ackText} {
				if !strings.Contains(screen, want) {
					t.Errorf("screen does not show %q", want)
				}
			}
		})
	}
}

func TestEndPanelShowsEveryScoreOn80Columns(t *testing.T) {
	gm := game.NewMatch(1)
	g := gm.CurrentGame()
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	g.SetTestHand(game.SeatSouth, tiles(t, "19m19p19s12345677z"))
	m := NewWithMatch(UnicodeRenderer{}, gm)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = pressKey(t, updated.(Model), "t")
	screen := m.View().Content
	for line := range strings.Lines(screen) {
		if w := lipgloss.Width(strings.TrimRight(line, "\n")); w > 80 {
			t.Errorf("line is %d columns wide: %q", w, line)
		}
	}
	if !strings.Contains(screen, "North -8000 (→17000)") {
		t.Errorf("no score for North:\n%s", screen)
	}
}

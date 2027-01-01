package play

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
	"github.com/benny123tw/mahjong-cli/internal/text"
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
	return NewWithMatch(HanziRenderer{}, match), g
}

func openForClaims(t *testing.T, g *game.Game, from game.Seat, discard string) {
	t.Helper()
	g.SetTestPond(from, tiles(t, discard))
	g.SetTestState(game.StateAwaitingClaims{Discard: tiles(t, discard)[0], Discarder: from})
}

func tick(m Model) Model {
	updated, _ := m.Update(m.botTick())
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

// A pass on a tile that the human cannot claim moves the bots at once, so it can
// become the human's turn while a tick is still on its way.
func TestQuickDiscardAfterAPassKeepsTheSpeedOfTheBots(t *testing.T) {
	m, g := newTable(t)
	openForClaims(t, g, game.SeatEast, "9s")
	first := m.Init()

	updated, cmd := m.handleKeyPress("space")
	if m = updated.(Model); !m.isHumanDiscard() || cmd != nil {
		t.Fatalf("after the pass: state = %#v, new tick = %v", g.State(), cmd != nil)
	}
	updated, second := m.handleKeyPress("d")
	if m = updated.(Model); !m.isBotTurn() || second == nil {
		t.Fatalf("after the discard: state = %#v, new tick = %v", g.State(), second != nil)
	}

	discarded := fingerprint(m)
	updated, cmd = m.Update(first())
	if m = updated.(Model); fingerprint(m) != discarded || cmd != nil {
		t.Error("the tick from before the pass also moves the bots")
	}
	updated, cmd = m.Update(second())
	if m = updated.(Model); fingerprint(m) == discarded || cmd == nil {
		t.Error("the bots do not go on after their own tick")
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
			position := func() Model {
				m, g := newTable(t)
				g.SetTestHand(game.SeatSouth, tiles(t, tc.hand))
				g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
				m.cursor = len(m.Hand()) - 1
				return m
			}
			footer := position().renderFooter()
			for _, b := range position().footerKeys() {
				if len(b.Key) > 1 {
					continue // the cursor keys
				}
				label := b.Key + " " + b.Label
				live := strings.Contains(footer, liveKeyStyle.Render(label))
				if !strings.Contains(tc.live+tc.dead, b.Key) {
					if !live {
						t.Errorf("%q is not live", label)
					}
					continue
				}
				if want := strings.Contains(tc.live, b.Key); live != want {
					t.Errorf("%q: live = %v, want %v", label, live, want)
				}
			}
			for key := range strings.FieldsSeq(tc.live + " " + tc.dead) {
				m := position()
				before := fingerprint(m)
				m = pressKey(t, m, strings.ToLower(key))
				acts := fingerprint(m) != before
				if live := strings.Contains(tc.live, key); acts != live {
					t.Errorf("%s: live = %v, but it acts = %v", key, live, acts)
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
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, g := newTable(t)
			m.renderer = size.renderer
			g.SetTestHand(game.SeatSouth, tiles(t, "1111m47m147p147s12z"))
			g.SetTestPond(game.SeatSouth, tiles(t, "9m"))
			g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
			updated, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			m = pressKey(t, updated.(Model), "k")
			m = pressKey(t, m, "?") // adds a line
			m = pressKey(t, m, "t") // adds a message
			screen := m.View().Content
			for line := range strings.Lines(screen) {
				if w := lipgloss.Width(strings.TrimRight(line, "\n")); w > size.width {
					t.Errorf("line is %d columns wide: %q", w, line)
				}
			}
			if h := lipgloss.Height(screen); h > size.height {
				t.Errorf("screen is %d rows high", h)
			}
			for _, want := range []string{"25000", "Quit", "Wait:", m.ackText} {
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
	m := NewWithMatch(HanziRenderer{}, gm)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = pressKey(t, updated.(Model), "t")
	screen := m.View().Content
	for line := range strings.Lines(screen) {
		if w := lipgloss.Width(strings.TrimRight(line, "\n")); w > 80 {
			t.Errorf("line is %d columns wide: %q", w, line)
		}
	}
	for _, want := range []string{
		"East -16000 (→9000)", "South (you) +32000 (→57000)",
		"West -8000 (→17000)", "North -8000 (→17000)",
	} {
		if !strings.Contains(screen, want) {
			t.Errorf("the panel does not show %q:\n%s", want, screen)
		}
	}
}

func TestPeekShowsTheWaitAfterTheSelectedDiscard(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, tenpai+"9m"))
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	m.cursor = 13
	m = pressKey(t, m, "?")
	if footer := m.renderFooter(); !strings.Contains(footer, "Wait: 6s 9s  (after 9m)") {
		t.Errorf("footer = %q, want the wait after discarding the drawn 9m", footer)
	}
	m = pressKey(t, m, "1")
	if footer := m.renderFooter(); !strings.Contains(
		footer,
		"Wait: (not tenpai)  Shanten: 1  (after 1m)",
	) {
		t.Errorf("footer = %q, want no wait after discarding 1m", footer)
	}
	if footer := pressKey(t, m, "?").renderFooter(); strings.Contains(footer, "Wait:") {
		t.Errorf("a second ? leaves the peek line: %q", footer)
	}
	if footer := pressKey(t, m, "d").renderFooter(); strings.Contains(footer, "Wait:") {
		t.Errorf("a discard leaves the peek line: %q", footer)
	}
}

func TestCallWindowShowsPeekAndMessages(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, "123m46m456789p22s")) // no yaku on 5m
	g.SetTestPond(game.SeatEast, tiles(t, "5m"))
	g.SetTestState(game.StateAwaitingClaims{Discard: tiles(t, "5m")[0], Discarder: game.SeatEast})
	if footer := pressKey(t, m, "?").renderFooter(); !strings.Contains(footer, "Wait: 5m") {
		t.Errorf("footer = %q, want the wait", footer)
	}
	for key, want := range map[string]string{
		"p": "pon: illegal", "k": "kan: illegal", "r": "ron: no yaku",
	} {
		if footer := pressKey(t, m, key).renderFooter(); !strings.Contains(footer, want) {
			t.Errorf("footer after %s = %q, want %q", key, footer, want)
		}
	}
}

func TestMessageIsGoneWhenTheHumanHasToAct(t *testing.T) {
	m, g := newTable(t)
	g.SetTestState(game.StateAwaitingDraw{Player: game.SeatEast})
	m = pressKey(t, m, "t")
	if m.ackText == "" {
		t.Fatal("tsumo on a bot's turn gives no message")
	}
	for range 20 {
		if !m.isBotTurn() {
			break
		}
		updated, _ := m.Update(m.botTick())
		m = updated.(Model)
	}
	if m.isBotTurn() || m.ackText != "" {
		t.Errorf(
			"state %#v shows %q, want the human's turn without a message",
			g.State(),
			m.ackText,
		)
	}
}

func TestRevealPanelShowsTheWinningTile(t *testing.T) {
	win := func(t *testing.T, setUp func(*game.Game)) string {
		t.Helper()
		gm := game.NewMatch(7)
		g := gm.CurrentGame()
		for s := range game.Seat(4) {
			g.SetTestHand(s, tiles(t, noten))
		}
		g.SetTestHand(game.SeatSouth, tiles(t, tenpai))
		setUp(g)
		return pressKey(t, NewWithMatch(ASCIIRenderer{}, gm), "r").renderEndPanel()
	}
	style := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	row := func(t *testing.T, panel, seat string) string {
		t.Helper()
		lines := strings.Split(style.ReplaceAllString(panel, ""), "\n")
		for i, line := range lines {
			if len(line) > 4 && strings.HasPrefix(line[4:], seat) {
				return strings.Join(lines[i:i+3], "\n")
			}
		}
		t.Fatalf("no row for %s:\n%s", seat, panel)
		return ""
	}
	nine := tiles(t, "9s")[0]
	t.Run("ron", func(t *testing.T) {
		panel := win(t, func(g *game.Game) {
			g.SetTestPond(game.SeatEast, tiles(t, "9s"))
			g.SetTestState(game.StateAwaitingClaims{Discard: nine, Discarder: game.SeatEast})
		})
		if south := row(t, panel, "South"); strings.Count(south, "9s") != 1 {
			t.Errorf("South's row does not show the 9s once:\n%s", south)
		}
	})
	t.Run("chankan", func(t *testing.T) {
		panel := win(t, func(g *game.Game) {
			g.SetTestHand(game.SeatWest, tiles(t, "9s147m147p147s"))
			g.SetTestMeld(game.SeatWest, game.Meld{
				Kind: game.MeldPon, Tiles: tiles(t, "999s"), From: game.SeatNorth,
			})
			g.SetTestState(game.StateAwaitingChankan{UpgradeTile: nine, Declarer: game.SeatWest})
		})
		if south := row(t, panel, "South"); strings.Count(south, "9s") != 1 {
			t.Errorf("South's row does not show the 9s once:\n%s", south)
		}
		if west := row(t, panel, "West"); strings.Count(west, "9s") != 3 {
			t.Errorf("West's row does not show three 9s:\n%s", west)
		}
	})
	t.Run("yakuman chankan", func(t *testing.T) {
		one := tiles(t, "1m")[0]
		panel := win(t, func(g *game.Game) {
			g.SetTestHand(game.SeatSouth, tiles(t, "99m19p19s1234567z"))
			g.SetTestHand(game.SeatWest, tiles(t, "1m147p147s2583m"))
			g.SetTestMeld(game.SeatWest, game.Meld{
				Kind: game.MeldPon, Tiles: tiles(t, "111m"), From: game.SeatNorth,
			})
			g.SetTestState(game.StateAwaitingChankan{UpgradeTile: one, Declarer: game.SeatWest})
		})
		if !strings.Contains(panel, "CHANKAN RON") {
			t.Errorf("the header does not name the chankan:\n%s", panel)
		}
		if west := row(t, panel, "West"); strings.Count(west, "1m") != 3 {
			t.Errorf("West's row does not show three 1m:\n%s", west)
		}
	})
}

func TestWinPanelListsEverythingThatScores(t *testing.T) {
	normal := &calc.Result{
		YakuMatches: []yaku.Match{{Name: "Riichi", Han: 1}},
		DoraHan:     2, Han: 3, Fu: 40,
		Award: score.Compute(3, 40, false, false, false),
	}
	if got, want := formatYakuList(
		&text.English,
		normal,
		80,
	), "Yaku: Riichi 1 · Dora 2"; got != want {
		t.Errorf("yaku = %q, want %q", got, want)
	}
	yakuman := &calc.Result{
		YakuMatches: []yaku.Match{{Name: "Suuankou", Han: 13, IsYakuman: true}},
		Han:         13, Fu: 60,
		Award: score.Compute(13, 60, false, false, true),
	}
	got := formatYakuList(&text.English, yakuman, 80) + " / " +
		formatTotals(&text.English, yakuman)
	if want := "Yaku: Suuankou / Yakuman · Base 8000"; got != want {
		t.Errorf("yakuman = %q, want %q", got, want)
	}
}

func TestAHandWithoutAWinningShapeIsNotCalledYakuless(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, noten+"9m"))
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	if m = pressKey(t, m, "t"); m.ackText != "tsumo: not a winning hand" {
		t.Errorf("tsumo: message = %q", m.ackText)
	}

	m, g = newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, "55m147p147s12345z"))
	g.SetTestPond(game.SeatEast, tiles(t, "5m"))
	g.SetTestState(game.StateAwaitingClaims{Discard: tiles(t, "5m")[0], Discarder: game.SeatEast})
	if m = pressKey(t, m, "r"); m.ackText != "ron: not a winning hand" {
		t.Errorf("ron: message = %q", m.ackText)
	}
}

func TestWinPanelShowsUradoraOnlyAfterRiichi(t *testing.T) {
	for _, size := range screenSizes {
		for _, riichi := range []bool{false, true} {
			t.Run(
				fmt.Sprintf("%s/riichi=%v", size, riichi),
				func(t *testing.T) {
					gm := game.NewMatch(7)
					g := gm.CurrentGame()
					g.SetTestHand(game.SeatWest, tiles(t, noten))
					g.SetTestHand(game.SeatNorth, tiles(t, noten))
					g.SetTestHand(game.SeatSouth, tiles(t, tenpai))
					g.SetTestRiichiDeclared(game.SeatSouth, riichi)
					g.SetTestHand(game.SeatEast, tiles(t, "9s147m147p14s7777z2z"))
					g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})
					for _, in := range []game.Input{
						game.InputDeclareAnkan{TileID: tile.Chun}, game.InputDiscard{Index: 0},
					} {
						if _, err := g.Step(in); err != nil {
							t.Fatal(err)
						}
					}
					m := NewWithMatch(size.renderer, gm)
					updated, _ := m.Update(
						tea.WindowSizeMsg{Width: size.width, Height: size.height},
					)
					screen := pressKey(t, updated.(Model), "r").View().Content

					if !strings.Contains(screen, "RON") {
						t.Fatalf("no win panel:\n%s", screen)
					}
					if h := lipgloss.Height(screen); h > size.height {
						t.Errorf("panel is %d rows high", h)
					}
					if !riichi {
						if strings.Contains(screen, "Ura-dora") {
							t.Errorf("ura-dora shown without riichi:\n%s", screen)
						}
						return
					}
					ura := g.UradoraIndicators(game.SeatSouth)
					if len(ura) != 2 {
						t.Fatalf("%d ura-dora indicators after a kan, want 2", len(ura))
					}
					want := "Ura-dora: " + ura[0].String() + " " + ura[1].String()
					if !strings.Contains(screen, want) {
						t.Errorf("panel does not show %q:\n%s", want, screen)
					}
				},
			)
		}
	}
}

func TestWinPanelShowsTheUradoraOfTheWinner(t *testing.T) {
	for riichi, want := range map[game.Seat]bool{game.SeatWest: true, HumanSeat: false} {
		gm := game.NewMatch(7)
		g := gm.CurrentGame()
		g.SetTestRiichiDeclared(riichi, true)
		g.SetTestState(game.StateRoundOver{Outcome: game.OutcomeTsumo{
			Winner: game.SeatWest,
			Tile:   g.Hand(game.SeatWest)[0],
			Result: &calc.Result{Award: score.Compute(1, 30, false, true, false)},
		}})
		m := NewWithMatch(HanziRenderer{}, gm)
		if got := strings.Contains(m.renderEndPanel(), "Ura-dora"); got != want {
			t.Errorf("West wins, %s in riichi: ura-dora shown = %v, want %v",
				m.windName(riichi), got, want)
		}
	}
}

func TestRiichiMarkerOnTheSeatLabel(t *testing.T) {
	zones := map[game.Seat]func(Model) string{
		game.SeatEast:  Model.renderKamichaColumn,
		game.SeatSouth: Model.renderCentreInfo,
		game.SeatWest:  Model.renderShimochaColumn,
		game.SeatNorth: Model.renderToimenRow,
	}
	for _, size := range screenSizes {
		marker := "[RIICHI]"
		if _, ok := size.renderer.(ASCIIRenderer); ok {
			marker = "(riichi)"
		}
		// The long pond makes the side columns the tallest part of their row.
		for _, pond := range []string{"1234m", "123456789m1234p"} {
			show := func(t *testing.T, riichi ...game.Seat) (Model, string) {
				t.Helper()
				m, g := newTable(t)
				m.renderer = size.renderer
				for s := range game.Seat(4) {
					g.SetTestPond(s, tiles(t, pond))
				}
				for _, s := range riichi {
					g.SetTestRiichiDeclared(s, true)
				}
				updated, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
				m = updated.(Model)
				return m, m.View().Content
			}
			name := fmt.Sprintf("%s/%s", size, pond)
			before, plain := show(t)
			if strings.Contains(plain, marker) {
				t.Errorf("%s: a marker without riichi:\n%s", name, plain)
			}
			for seat, zone := range zones {
				t.Run(name+"/"+before.windName(seat), func(t *testing.T) {
					m, screen := show(t, seat)
					if !strings.Contains(zone(m), marker) {
						t.Errorf("the zone of the seat has no marker:\n%s", zone(m))
					}
					if n := strings.Count(screen, marker); n != 1 {
						t.Errorf("%d markers on the screen, want 1:\n%s", n, screen)
					}
					// View pads a short layout, which would hide an added row.
					rows, want := lipgloss.Height(
						m.renderLayout(),
					), lipgloss.Height(
						before.renderLayout(),
					)
					if rows != want {
						t.Errorf("layout is %d rows high, %d without riichi", rows, want)
					}
					for line := range strings.Lines(screen) {
						if w := lipgloss.Width(strings.TrimRight(line, "\n")); w > size.width {
							t.Errorf("line is %d columns wide: %q", w, line)
						}
					}
				})
			}
		}
	}
}

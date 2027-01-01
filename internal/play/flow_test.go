package play

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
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
		if got := keyNames(m.actionKeys()); got != "R Space" {
			t.Errorf("the buttons are %q, want a ron prompt", got)
		}
		wantShown(t, rail(m), "W Shimocha makes a kan with ", 1)
		wantTiles(t, rail(m), m.renderer, tiles(t, "9s"))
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
	m = pressKey(t, m, "enter")
	if view := m.View().Content; !strings.Contains(view, "Kamicha (East) has less") {
		t.Errorf("no standings after the panel:\n%s", view)
	}
}

// TestButtonsAreTheKeysThatWork presses every key that can be a button.
func TestButtonsAreTheKeysThatWork(t *testing.T) {
	tests := []struct {
		name, hand string
		live, dead string
	}{
		{"nothing to declare", noten + "9m", "D", "R T K"},
		{"riichi", tenpai + "9m", "D R", "T K"},
		{"win", tenpai + "9s", "D T R", "K"},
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
			if got := keyNames(position().actionKeys()); got != tc.live {
				t.Errorf("the buttons are %q, want %q", got, tc.live)
			}
			for _, button := range position().actionKeys() {
				wantShown(t, rail(position()), " "+button.Name+"  "+button.Label+" ", 1)
			}
			for key := range strings.FieldsSeq(tc.live + " " + tc.dead) {
				m := position()
				before := fingerprint(m)
				m = pressKey(t, m, strings.ToLower(key))
				acts := fingerprint(m) != before
				if live := strings.Contains(tc.live, key); acts != live {
					t.Errorf("%s: a button = %v, but it acts = %v", key, live, acts)
				}
			}
		})
	}
}

// TestFuritenBadgeShowsWhenTheHumanCannotRon covers the turns of the bots too, because that
// is when a ron would be possible.
func TestFuritenBadgeShowsWhenTheHumanCannotRon(t *testing.T) {
	bot := game.StateAwaitingDraw{Player: game.SeatEast}
	own := game.StateAwaitingDiscard{Player: HumanSeat}
	claim := game.StateAwaitingClaims{Discard: tile.New(tile.S6), Discarder: game.SeatEast}
	for name, tc := range map[string]struct {
		hand, pond string
		state      game.State
		want       bool
	}{
		"own turn":            {tenpai + "4m", "6s", own, true},
		"turn of a bot":       {tenpai, "6s", bot, true},
		"a discard to win on": {tenpai, "6s", claim, true},
		"no wait in the pond": {tenpai, "1m", bot, false},
		"not tenpai":          {noten, "1m", bot, false},
		"right after a call":  {tenpai + "4m", "6s", game.StateAwaitingDiscard{Player: HumanSeat, AfterCall: true}, false},
	} {
		for _, size := range screenSizes {
			t.Run(name+"/"+size.String(), func(t *testing.T) {
				m, g := newTable(t)
				g.SetTestHand(HumanSeat, tiles(t, tc.hand))
				g.SetTestPond(HumanSeat, tiles(t, tc.pond))
				g.SetTestState(tc.state)
				m = size.show(m)
				wantFit(t, m, size)
				if got := strings.Contains(rail(m), " "+size.language.Furiten+" "); got != tc.want {
					t.Errorf("a badge = %v, want %v:\n%s", got, tc.want, rail(m))
				}
			})
		}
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

func TestEveryDoraIndicatorShows(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(game.SeatSouth, tiles(t, "1111m47m147p147s12z"))
			g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
			m = pressKey(t, size.show(m), "k")
			indicators := g.DoraIndicators()
			if len(indicators) != 2 {
				t.Fatalf("%d indicators after a kan, want 2", len(indicators))
			}
			wantTiles(t, wantFit(t, m, size), size.renderer,
				append(slices.Clone(indicators), tiles(t, "1111m")...))
		})
	}
}

// withEdges returns the text with the edge that the tiles have in this terminal.
func withEdges(s string) string { return strings.ReplaceAll(s, "▏", paint.Mark.Edge) }

func TestPeekShowsTheWaitAfterTheSelectedDiscard(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, tenpai+"9m"))
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	m.cursor = 13
	m = pressKey(t, m, "?")
	wantShown(t, rail(m), withEdges("Waits ▏6索▏9索  after 9m "), 1)
	m = pressKey(t, m, "1")
	wantShown(t, rail(m), "Not tenpai, shanten 1  after 1m ", 1)
	for _, key := range []string{"?", "d"} {
		if line := rail(pressKey(t, m, key)); strings.Contains(line, "shanten") {
			t.Errorf("%s leaves the waits:\n%s", key, line)
		}
	}
}

func TestCallWindowShowsPeekAndMessages(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatSouth, tiles(t, "123m46m456789p22s")) // no yaku on 5m
	g.SetTestPond(game.SeatEast, tiles(t, "5m"))
	g.SetTestState(game.StateAwaitingClaims{Discard: tiles(t, "5m")[0], Discarder: game.SeatEast})
	wantShown(t, rail(m), withEdges("E Kamicha discards ▏5萬 "), 1)
	wantShown(t, rail(pressKey(t, m, "?")), withEdges("Waits ▏5萬 "), 1)
	for key, want := range map[string]string{
		"p": "pon: illegal", "k": "kan: illegal", "r": "ron: no yaku",
	} {
		wantShown(t, rail(pressKey(t, m, key)), want, 1)
	}
}

// TestRailShowsTheLastMoves looks at the newest moves in the row above the keys.
func TestRailShowsTheLastMoves(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatEast, tiles(t, "5m47m147p147s1234z"))
	g.SetTestHand(HumanSeat, tiles(t, "55m47m147p147s123z"))
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})
	if _, err := g.Step(game.InputDiscard{Index: 0}); err != nil {
		t.Fatal(err)
	}
	m = pressKey(t, resize(m, 80, 24), "p")
	m = pressKey(t, m, "1")
	m = pressKey(t, m, "d")
	wantShown(t, rail(m), " E 5m   S pon 5m (E)   S 4m ", 1)

	chinese := m.WithLanguage(&text.TraditionalChinese)
	wantShown(t, rail(chinese), " 東 打 5萬   南 碰 5萬（東）   南 打 4萬 ", 1)
	wide := plain(resize(m, 120, 36).View().Content)
	for _, want := range []string{"E   5m ", "S   pon 5m (E) ", "S   4m "} {
		wantShown(t, wide, want, 1)
	}
}

// TestPondMarksFollowTheMoves covers a riichi tile that somebody calls: the next discard
// is turned in its place.
func TestPondMarksFollowTheMoves(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(game.SeatEast, tiles(t, tenpai+"5m"))
	g.SetTestHand(HumanSeat, tiles(t, "55m47m147p147s123z"))
	g.SetTestPond(game.SeatEast, nil)
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})
	step := func(in game.Input) {
		t.Helper()
		if _, err := g.Step(in); err != nil {
			t.Fatal(err)
		}
	}
	marked := func(m Model) int {
		s := m.draw()
		n := 0
		for _, row := range strings.Split(plain(s.String()), "\n")[s.consoleRow : s.consoleRow+consoleRows] {
			n += strings.Count(row, paint.Mark.Bar)
		}
		return n
	}
	step(game.InputDiscard{Index: 13, Riichi: true})
	if marks := m.pondMarks(); marks.riichi[game.SeatEast] != 0 || !marks.isNew ||
		marks.newest != game.SeatEast {
		t.Errorf("after the riichi: %+v", marks)
	}
	if got := marked(m); got != 1 {
		t.Errorf("%d turned tiles after the riichi, want 1", got)
	}
	step(
		game.InputResolveClaims{Claims: map[game.Seat]game.Claim{HumanSeat: {Kind: game.ClaimPon}}},
	)
	if marks := m.pondMarks(); marks.isNew {
		t.Errorf("after the pon, a discard is still new: %+v", marks)
	}
	if got := marked(m); got != 0 {
		t.Errorf("%d turned tiles after the pon, want 0", got)
	}
	step(game.InputDiscard{Index: 0})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})
	g.SetTestHand(game.SeatEast, tiles(t, tenpai+"9p"))
	step(game.InputDiscard{Index: 13})
	if marks := m.pondMarks(); marks.riichi[game.SeatEast] != 0 {
		t.Errorf("after the next discard: %+v", marks)
	}
	if got := marked(m); got != 1 {
		t.Errorf("%d turned tiles after the next discard, want 1", got)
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

// TestEndPanelShowsTheWinningTileOnce covers the hands in which the engine keeps the tile in
// an unusual place.
func TestEndPanelShowsTheWinningTileOnce(t *testing.T) {
	pon := func(s string) game.Meld {
		return game.Meld{Kind: game.MeldPon, Tiles: tiles(t, s), From: game.SeatNorth}
	}
	nine, one := tile.New(tile.S9), tile.New(tile.M1)
	for name, tc := range map[string]struct {
		setUp  func(*game.Game)
		word   string
		win    tile.Tile
		others int // the same tile in the other hands and melds
	}{
		"ron": {func(g *game.Game) {
			g.SetTestPond(game.SeatEast, tiles(t, "9s"))
			g.SetTestState(game.StateAwaitingClaims{Discard: nine, Discarder: game.SeatEast})
		}, text.English.Ron, nine, 0},
		"chankan": {func(g *game.Game) {
			g.SetTestHand(game.SeatWest, tiles(t, "9s147m147p147s"))
			g.SetTestMeld(game.SeatWest, pon("999s"))
			g.SetTestState(game.StateAwaitingChankan{UpgradeTile: nine, Declarer: game.SeatWest})
		}, text.English.Chankan, nine, 3},
		"yakuman chankan": {func(g *game.Game) {
			for s := range game.Seat(4) {
				g.SetTestHand(s, tiles(t, "2583m147p147s123z"))
			}
			g.SetTestHand(game.SeatSouth, tiles(t, "99m19p19s1234567z"))
			g.SetTestHand(game.SeatWest, tiles(t, "1m147p147s258m"))
			g.SetTestMeld(game.SeatWest, pon("111m"))
			g.SetTestState(game.StateAwaitingChankan{UpgradeTile: one, Declarer: game.SeatWest})
		}, text.English.Chankan, one, 3},
	} {
		t.Run(name, func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(game.SeatSouth, tiles(t, tenpai))
			tc.setUp(g)
			panel := plain(resize(pressKey(t, m, "r"), 120, 36).View().Content)
			wantShown(t, panel, " "+tc.word+" ", 1)
			if got := len(handTiles(panel, m.renderer, tc.win)); got != 1 {
				t.Errorf("the hand of the winner has %d %s, want 1", got, tc.win)
			}
			if got := len(smallTiles(panel, m.renderer, tc.win)); got != tc.others {
				t.Errorf("the other hands have %d %s, want %d", got, tc.win, tc.others)
			}
			if t.Failed() {
				t.Log("\n" + panel)
			}
		})
	}
}

// winPanel returns the panel after a win of the human with the result.
func winPanel(t *testing.T, result *calc.Result) Model {
	t.Helper()
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, tenpai))
	return resize(endHand(t, m, game.OutcomeRon{
		Winner: HumanSeat, Loser: game.SeatEast, Tile: tile.New(tile.S9), Result: result,
	}), 80, 24)
}

func TestWinPanelListsEverythingThatScores(t *testing.T) {
	screen := plain(winPanel(t, &calc.Result{
		YakuMatches: []yaku.Match{{Name: "Riichi", Han: 1}},
		DoraHan:     2, Han: 3, Fu: 40,
		Award: score.Compute(3, 40, false, false, false),
	}).View().Content)
	for _, want := range []string{`Riichi [ ·.]+ 1 han `, `Dora [ ·.]+ 2 han `, `3 han 40 fu `} {
		if got := len(regexp.MustCompile(want).FindAllString(screen, -1)); got != 1 {
			t.Errorf("%d times %q, want 1:\n%s", got, want, screen)
		}
	}
	for _, limit := range text.English.Limits {
		if strings.Contains(screen, limit) {
			t.Errorf("a hand below mangan shows %s:\n%s", limit, screen)
		}
	}

	screen = plain(winPanel(t, &calc.Result{
		YakuMatches: []yaku.Match{{Name: "Suuankou", Han: 13, IsYakuman: true}},
		Han:         13, Fu: 60,
		Award: score.Compute(13, 60, false, false, true),
	}).View().Content)
	wantShown(t, screen, "Suuankou", 1)
	wantShown(t, screen, " Yakuman ", 1)
	for _, no := range []string{" han", " fu"} {
		if strings.Contains(screen, no) {
			t.Errorf("a yakuman shows%s:\n%s", no, screen)
		}
	}
}

func TestLimitNames(t *testing.T) {
	for tier, want := range map[score.Tier]string{
		score.TierNormal: "", score.TierMangan: "Mangan", score.TierHaneman: "Haneman",
		score.TierBaiman: "Baiman", score.TierSanbaiman: "Sanbaiman", score.TierYakuman: "Yakuman",
	} {
		if got := limitName(&text.English, tier); got != want {
			t.Errorf("tier %v: %q, want %q", tier, got, want)
		}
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
					m := pressKey(t, size.show(NewWithMatch(size.renderer, gm)), "r")
					screen := wantFit(t, m, size)
					wantShown(t, screen, size.language.KeyNextHand, 1)

					row := ""
					for line := range strings.SplitSeq(screen, "\n") {
						if strings.Contains(line, size.language.UraDora) {
							row = line
						}
					}
					if !riichi {
						if row != "" {
							t.Errorf("ura-dora shown without riichi:\n%s", screen)
						}
						return
					}
					ura := g.UradoraIndicators(game.SeatSouth)
					if len(ura) != 2 {
						t.Fatalf("%d ura-dora indicators after a kan, want 2", len(ura))
					}
					wantTiles(t, row, size.renderer, ura)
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
		if got := strings.Contains(m.View().Content, "Ura-dora"); got != want {
			t.Errorf("West wins, %s in riichi: ura-dora shown = %v, want %v",
				m.windName(riichi), got, want)
		}
	}
}

// TestRiichiStickLiesInFrontOfItsSeat looks for the seat whose points are next to the stick.
func TestRiichiStickLiesInFrontOfItsSeat(t *testing.T) {
	points := []int{11100, 22200, 33300, 44400}
	for _, size := range screenSizes {
		for seat := range game.Seat(4) {
			t.Run(fmt.Sprintf("%s/%d", size, seat), func(t *testing.T) {
				m, g := newTable(t)
				for s, n := range points {
					m.match.SetTestScore(game.Seat(s), n)
				}
				m = size.show(m)
				before := places(wantFit(t, m, size), paint.Mark.Dot) // the dot can be a letter
				if paint.Blocks && len(before) > 0 {
					t.Errorf("a stick without riichi:\n%s", wantFit(t, m, size))
				}
				g.SetTestRiichiDeclared(seat, true)
				screen := wantFit(t, m, size)
				dots := slices.DeleteFunc(
					places(screen, paint.Mark.Dot),
					func(at place) bool { return slices.Contains(before, at) },
				)
				if len(dots) != 1 {
					t.Fatalf("%d sticks, want 1:\n%s", len(dots), screen)
				}
				nearest, distance := HumanSeat, size.width
				for s, n := range points {
					found := places(screen, strconv.Itoa(n))
					at := slices.MinFunc(
						found,
						func(a, b place) int { return a.col - b.col },
					) // not in the panel
					row, col := abs(at.row-dots[0].row), abs(at.col+2-dots[0].col)
					if d := 2*row + col; d < distance {
						nearest, distance = game.Seat(s), d
					}
				}
				if nearest != seat {
					t.Errorf(
						"the stick is in front of seat %d, want %d:\n%s",
						nearest,
						seat,
						screen,
					)
				}
				if size.width == 120 { // the panel says it with a word
					wantShown(t, screen, m.playerMark(seat)+"  "+size.language.Riichi, 1)
				}
			})
		}
	}
}

func abs(n int) int { return max(n, -n) }

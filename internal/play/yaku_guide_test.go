package play

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// openGuide opens the guide at a yaku, with the keys that a player would press.
func openGuide(t *testing.T, m Model, e guideEntry) Model {
	t.Helper()
	m = pressKey(t, m, "y")
	for range e.tab() {
		m = pressKey(t, m, "right")
	}
	for range guideTab(e.tab()) {
		if guideTab(m.guide.tab)[m.guide.row].name == e.name {
			return m
		}
		m = pressKey(t, m, "down")
	}
	t.Fatalf("the guide does not get to %s", e.name)
	return m
}

func entryNamed(t *testing.T, name string) guideEntry {
	t.Helper()
	i := slices.IndexFunc(guideEntries, func(e guideEntry) bool { return e.name == name })
	if i < 0 {
		t.Fatalf("the guide does not have %s", name)
	}
	return guideEntries[i]
}

func TestGuideHasEveryYakuOnce(t *testing.T) {
	var got []string
	for tab := range (text.Texts{}).GuideTabs {
		for _, e := range guideTab(tab) {
			got = append(got, e.name)
		}
	}
	want := slices.Clone(yaku.Names)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the guide has %q\nthe engine has %q", got, want)
	}
}

// situations has what the game adds to a hand for the yaku that do not depend on
// the tiles.
var situations = map[string]calc.Context{
	"Riichi":         {Riichi: true},
	"Double riichi":  {Riichi: true, DoubleRiichi: true},
	"Ippatsu":        {Riichi: true, Ippatsu: true},
	"Haitei raoyue":  {Haitei: true},
	"Houtei raoyui":  {Houtei: true},
	"Rinshan kaihou": {Rinshan: true},
	"Chankan":        {Chankan: true},
	"Tenhou":         {Tenhou: true, SeatWind: tile.EastWind},
	"Chiihou":        {Chiihou: true},
	"Menzen tsumo":   {},
}

// TestGuideAgreesWithTheEngine scores the example of every yaku, closed and with one
// called group, on every winning tile.
func TestGuideAgreesWithTheEngine(t *testing.T) {
	for _, e := range guideEntries {
		t.Run(e.name, func(t *testing.T) {
			ctx, situational := situations[e.name]
			if situational != (e.example == nil) {
				t.Fatalf("an example = %v, depends on the situation = %v",
					e.example != nil, situational)
			}
			ctx.RoundWind = tile.EastWind
			if ctx.SeatWind == 0 {
				ctx.SeatWind = tile.SouthWind
			}
			example := e.example
			if situational {
				example = groups("555z 345m 678p 234s 99p")
			}

			if got := hanOf(e.name, example, -1, ctx); !slices.Equal(got, []int{e.han}) {
				t.Errorf("closed: the engine gives %v han, the guide %d", got, e.han)
			}
			var open []int
			for called, group := range example {
				if len(group) == 3 || isKan(group) {
					open = append(open, hanOf(e.name, example, called, ctx)...)
				}
			}
			slices.Sort(open)
			var want []int // no yaku
			if e.openHan != 0 {
				want = []int{e.openHan}
			}
			if got := slices.Compact(open); !slices.Equal(got, want) {
				t.Errorf("open: the engine gives %v han, the guide %v", got, want)
			}
		})
	}
}

// TestGuideExamplesExistWithRedFives counts the tiles of the examples, which have no
// red fives. By default, one five of each suit is red.
func TestGuideExamplesExistWithRedFives(t *testing.T) {
	for _, e := range guideEntries {
		for x, n := range countTiles(slices.Concat(e.example...)) {
			available := 4
			if isFive(x) {
				available = 3
			}
			if n > available {
				t.Errorf("%s has %d %s, the wall has %d", e.name, n, x, available)
			}
		}
	}
}

// hanOf returns the different han that the engine gives the yaku in the hand, for
// each winning tile, by tsumo and by ron. The group with the index called comes from
// another seat, and -1 is a closed hand.
func hanOf(name string, example [][]tile.Tile, called int, ctx calc.Context) []int {
	h := hand.Hand{Open: called >= 0}
	var winning []tile.Tile
	for i, group := range example {
		meld := hand.CalledMeld{Kind: hand.CalledAnkan, BaseID: group[0].ID}
		switch kan := isKan(group); {
		case i == called && kan:
			meld.Kind = hand.CalledMinkan
		case i == called && group[0] == group[1]:
			meld.Kind = hand.CalledPon
		case i == called:
			meld.Kind = hand.CalledChi
		case !kan:
			h.Concealed = append(h.Concealed, group...)
			winning = append(winning, group...)
			continue
		}
		h.Concealed = append(h.Concealed, group[:3]...)
		h.CalledMelds = append(h.CalledMelds, meld)
	}
	var found []int
	for _, h.Winning = range winning {
		for _, h.IsTsumo = range []bool{false, true} {
			result := calc.Analyze(h, ctx)
			if result == nil {
				continue
			}
			for _, match := range result.YakuMatches {
				if match.Name == name {
					found = append(found, match.Han)
				}
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func isKan(group []tile.Tile) bool { return len(group) == 4 && group[0] == group[3] }

func TestGuideShowsEveryYakuOnEveryTerminal(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			t.Parallel()
			m, g := newTable(t)
			g.SetTestHand(HumanSeat, tiles(t, "1112223334447z6z"))
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			m = size.show(m)
			for _, e := range guideEntries {
				screen := wantFit(t, openGuide(t, m, e).View().Content, size)
				wantShown(t, screen, "▸ "+size.language.YakuName(e.name)+" ", 1)
				wantShown(t, screen, e.value(size.language), 1)
				wantShown(t, screen, size.language.GuideKeys, 1)
				for _, tab := range size.language.GuideTabs {
					wantShown(t, screen, tab, 1)
				}
				wantRule(t, screen, size.language, e.name)
				for x, n := range countTiles(slices.Concat(e.example...)) {
					if got := len(smallTiles(screen, size.renderer, x)); got != n {
						t.Errorf("%d %s in the example, want %d", got, x, n)
					}
				}
				if got := len(handTiles(screen, size.renderer, tile.New(tile.EastWind))); got != 3 {
					t.Errorf("%d 1z in the hand, want 3", got)
				}
				if size.language == &text.TraditionalChinese {
					wantNoEnglish(t, screen)
				}
				if t.Failed() {
					t.Fatalf("%s:\n%s", e.name, screen)
				}
			}
		})
	}
}

// wantRule checks that the screen shows the whole rule, which can have a second line.
func wantRule(t *testing.T, screen string, language *text.Texts, name string) {
	t.Helper()
	rule := language.YakuRules[name]
	if language == &text.TraditionalChinese {
		for line := range strings.SplitSeq(rule, "\n") {
			wantShown(t, screen, " "+line+" ", 1)
		}
		return
	}
	var words []string
	for line := range strings.SplitSeq(screen, "\n") {
		words = append(words, strings.Fields(strings.Trim(strings.TrimSpace(line), "│|"))...)
	}
	wantShown(t, strings.Join(words, " "), rule, 1)
}

// TestGuideFitsAboveEveryHand covers the hands that need more rows. Riichi has no
// example, so all tiles on the screen are from the hand.
func TestGuideFitsAboveEveryHand(t *testing.T) {
	held := tiles(t, "1112223334447z6z")
	for _, size := range screenSizes {
		for name, melds := range meldSets(t, game.SeatEast) {
			t.Run(size.String()+"/"+name, func(t *testing.T) {
				t.Parallel()
				m, g := newTable(t)
				held := held[3*len(melds):]
				g.SetTestHand(HumanSeat, held)
				for _, meld := range melds {
					g.SetTestMeld(HumanSeat, meld)
				}
				g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
				m = openGuide(t, size.show(m), entryNamed(t, "Riichi"))
				screen := wantFit(t, m.View().Content, size)
				wantShown(t, screen, size.language.GuideKeys, 1)
				for x, n := range countTiles(held) {
					if got := len(handTiles(screen, size.renderer, x)); got != n {
						t.Errorf("%d %s in the hand, want %d", got, x, n)
					}
				}
				wantFives(t, screen, size.renderer, fives(melds))
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
	}
}

// TestGuideShowsTheFinalHand ends hands in every way. Riichi has no example, so all
// tiles on the screen are from the hand.
func TestGuideShowsTheFinalHand(t *testing.T) {
	const waiting = "234678m34p23488s" // and a 5p, which is the winning tile
	win := tiles(t, "5p")[0]
	result := &calc.Result{Award: score.Compute(1, 30, false, false, false)}
	ron := func(winner, loser game.Seat, chankan bool) game.Outcome {
		return game.OutcomeRon{
			Winner: winner, Loser: loser, Tile: win, Result: result, Chankan: chankan,
		}
	}
	for name, tt := range map[string]struct {
		held     string // by the engine
		outcome  game.Outcome
		wins     int // winning tiles in the hand
		selected bool
	}{
		"ron":     {waiting, ron(HumanSeat, game.SeatEast, false), 1, true},
		"chankan": {waiting, ron(HumanSeat, game.SeatEast, true), 1, true},
		"tsumo": {
			waiting + "5p", game.OutcomeTsumo{Winner: HumanSeat, Tile: win, Result: result}, 1, true,
		},
		"robbed of the tile":     {waiting + "5p", ron(game.SeatWest, HumanSeat, true), 0, false},
		"holds the tile as well": {waiting + "5p", ron(game.SeatWest, HumanSeat, false), 1, false},
		"win of two bots":        {waiting, ron(game.SeatWest, game.SeatEast, true), 0, false},
		"draw":                   {waiting, game.OutcomeRyuukyoku{}, 0, false},
	} {
		for _, size := range screenSizes {
			t.Run(name+"/"+size.String(), func(t *testing.T) {
				t.Parallel()
				m, g := newTable(t)
				g.SetTestHand(HumanSeat, tiles(t, tt.held))
				m = openGuide(t, size.show(endHand(t, m, tt.outcome)), entryNamed(t, "Riichi"))
				screen := wantFit(t, m.View().Content, size)
				want := countTiles(tiles(t, waiting))
				want[win] = tt.wins
				for x, n := range want {
					if got := len(handTiles(screen, size.renderer, x)); got != n {
						t.Errorf("%d %s in the hand, want %d", got, x, n)
					}
				}
				marked := places(screen, plain(size.renderer.Tile(win, true)))
				if size.renderer == (HanziRenderer{}) && (len(marked) == 1) != tt.selected {
					t.Errorf("%d marked winning tiles, want one = %v", len(marked), tt.selected)
				}
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
	}
}

// TestGuideWindowKeepsItsSize also covers the time before the first size message.
func TestGuideWindowKeepsItsSize(t *testing.T) {
	table, _ := newTable(t)
	for name, m := range map[string]Model{
		"no size": table, "64x24": resize(table, 64, 24), "120x36": resize(table, 120, 36),
	} {
		t.Run(name, func(t *testing.T) {
			want := lipgloss.Height(pressKey(t, m, "y").renderGuide())
			for _, e := range guideEntries {
				screen := openGuide(t, m, e).renderGuide()
				if got := lipgloss.Height(screen); got != want {
					t.Errorf("%s: %d rows, want %d", e.name, got, want)
				}
			}
		})
	}
}

func TestGuideStopsAtItsEnds(t *testing.T) {
	m, _ := newTable(t)
	m = pressKey(t, m, "y")
	for _, tt := range []struct {
		key      string
		tab, row int
	}{
		{"up", 0, 0},
		{"left", 0, 0},
		{"down", 0, 1},
		{"right", 1, 0}, // a tab starts at its first yaku
		{"right", 2, 0},
		{"down", 2, 1},
		{"down", 2, 2},
		{"down", 2, 3},
		{"down", 2, 3},
		{"up", 2, 2},
		{"right", 3, 0},
		{"down", 3, 1},
		{"right", 3, 1},
		{"left", 2, 0},
	} {
		m = pressKey(t, m, tt.key)
		if m.guide.tab != tt.tab || m.guide.row != tt.row {
			t.Fatalf("after %s: tab %d, row %d, want %d and %d",
				tt.key, m.guide.tab, m.guide.row, tt.tab, tt.row)
		}
	}
}

// guideStates are the positions in which a player can open the guide.
func guideStates(t *testing.T) map[string]Model {
	t.Helper()
	states := map[string]Model{}
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, tenpai+"9s")) // R, T, and D would work
	g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
	m.cursor = 4
	states["own turn"] = m.settle()

	m, g = newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, "4555m147p147s123z")) // P, K, and Space would work
	openForClaims(t, g, game.SeatEast, "5m")
	states["claims"] = m.settle()

	m, g = newTable(t)
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatWest})
	states["turn of a bot"] = m.settle()

	m, _ = newTable(t)
	states["end of the hand"] = endHand(t, m, game.OutcomeRyuukyoku{})
	return states
}

func TestGuideChangesNothingInTheGame(t *testing.T) {
	keys := []string{
		"d", "enter", "r", "t", "k", "p", "c", " ", "space", "?", "1", "9", "q",
		"up", "down", "left", "right", "h", "l", "j",
	}
	for name, m := range guideStates(t) {
		for _, closeKey := range []string{"y", "esc"} {
			t.Run(name+"/"+closeKey, func(t *testing.T) {
				m := resize(m, 80, 24)
				view, before, saved := m.View().Content, fingerprint(m), m.saved
				m = pressKey(t, m, "y")
				if m.View().Content == view {
					t.Fatal("y does not open the guide")
				}
				for _, key := range keys {
					updated, cmd := m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
					if m = updated.(Model); cmd != nil || !m.guide.open {
						t.Fatalf("%s: a command = %v, open = %v", key, cmd != nil, m.guide.open)
					}
				}
				if m = pressKey(t, m, closeKey); m.View().Content != view {
					t.Errorf("the screen is not the same as before:\n%s", m.View().Content)
				}
				if (m.pendingTransition == nil) != (name != "end of the hand") {
					t.Error("the guide skips the result of the hand")
				}
				if fingerprint(m) != before || m.saved != saved {
					t.Errorf("the game went from %s to %s", before, fingerprint(m))
				}
			})
		}
	}
}

func TestCtrlCEndsTheProgramInTheGuide(t *testing.T) {
	m, _ := newTable(t)
	msg := leaveKey(t, pressKey(t, m, "y"), tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if msg != tea.Quit() {
		t.Errorf("ctrl+c sends %T, want tea.QuitMsg", msg)
	}
}

func TestBotsWaitForTheGuide(t *testing.T) {
	m := guideStates(t)["turn of a bot"]
	before, cmd := fingerprint(m), m.Init()
	if cmd == nil {
		t.Fatal("no tick for the bot's turn")
	}
	first := cmd()

	// The tick from before the guide comes while it is open.
	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if m = updated.(Model); cmd != nil {
		t.Error("opening the guide schedules a tick")
	}
	updated, cmd = m.Update(first)
	if m = updated.(Model); fingerprint(m) != before || cmd != nil {
		t.Fatalf("the bot plays behind the guide: %s, a new tick = %v", fingerprint(m), cmd != nil)
	}

	updated, cmd = m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if m = updated.(Model); cmd == nil {
		t.Fatal("the bots do not go on after the guide")
	}
	second := cmd()

	// Quick presses, so that two older ticks are still on their way.
	m = pressKey(t, m, "y")
	updated, newest := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m = updated.(Model)
	for _, old := range []tea.Msg{first, second} {
		updated, cmd = m.Update(old)
		if m = updated.(Model); fingerprint(m) != before || cmd != nil {
			t.Error("a tick from before the last close also moves the bots")
		}
	}
	updated, cmd = m.Update(newest())
	if m = updated.(Model); fingerprint(m) == before || cmd == nil {
		t.Error("the newest tick does not move the bots")
	}
}

func TestGuideDoesNotOpenEverywhere(t *testing.T) {
	t.Run("standings", func(t *testing.T) {
		m, g := newTable(t)
		m.match.SetTestScore(game.SeatEast, -100)
		g.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRyuukyoku{}})
		m = pressKey(t, m.settle(), "enter")
		if !m.match.IsFinished() {
			t.Fatal("the match goes on")
		}
		if m = pressKey(t, m, "y"); m.guide.open {
			t.Error("y opens the guide on the standings")
		}
	})
	t.Run("menu of chis", func(t *testing.T) {
		m, _ := chiWindow(t, "34667m147p147s12z", "5m")
		if m = pressKey(t, pressKey(t, m, "c"), "y"); m.guide.open || m.chiMenu() == nil {
			t.Errorf("y in the menu: open = %v, menu = %v", m.guide.open, m.chiMenu())
		}
	})
}

// TestCallFooterDropsTheGuideWhenItIsTooLong covers the longest call footer, with a
// hand in furiten.
func TestCallFooterDropsTheGuideWhenItIsTooLong(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(HumanSeat, tiles(t, tenpai))
			g.SetTestPond(HumanSeat, tiles(t, "6s"))
			openForClaims(t, g, game.SeatEast, "9s")
			m = size.show(m)
			footer := wantFit(t, m.RenderCallFooter(), size)
			wantShown(t, footer, size.language.CallRonFuriten, 1)
			wantShown(t, footer, size.language.CallPeek, 1)
			if got := strings.Contains(footer, size.language.CallYaku); got != (size.width > 64) {
				t.Errorf("shows the guide = %v on %d columns: %s", got, size.width, footer)
			}
			if !pressKey(t, m, "y").guide.open {
				t.Error("y does not open the guide")
			}
		})
	}
}

func TestGuideValues(t *testing.T) {
	for name, want := range map[string][2]string{
		"Pinfu":         {"1 han · closed hand only", "1 翻 · 門前清限定"},
		"Tanyao":        {"1 han", "1 翻"},
		"Ittsuu":        {"2 han · open 1", "2 翻 · 副露 1 翻"},
		"Chinitsu":      {"6 han · open 5", "6 翻 · 副露 5 翻"},
		"Daisangen":     {"Yakuman", "役滿"},
		"Kokushi musou": {"Yakuman · closed hand only", "役滿 · 門前清限定"},
	} {
		e := entryNamed(t, name)
		got := [2]string{e.value(&text.English), e.value(&text.TraditionalChinese)}
		if got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

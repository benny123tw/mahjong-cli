package play

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

func sendMouse(m Model, msg tea.MouseMsg) (Model, tea.Cmd) {
	updated, cmd := m.Update(msg)
	return updated.(Model), cmd
}

func leftClick(at place) tea.MouseClickMsg {
	return tea.MouseClickMsg{X: at.col, Y: at.row, Button: tea.MouseLeft}
}

// click clicks on a place long after the last click.
func click(m Model, at place) Model {
	m.clicks = paint.ClickGuard{}
	m, _ = sendMouse(m, leftClick(at))
	return m
}

// find returns the only place of a text on the screen.
func find(t *testing.T, m Model, text string) place {
	t.Helper()
	found := places(m.View().Content, text)
	if len(found) != 1 {
		t.Fatalf("%q is at %v, want one place:\n%s", text, found, plain(m.View().Content))
	}
	return found[0]
}

// placeOf returns the first place where a click hits this.
func placeOf(m Model, hit any) (at place, ok bool) {
	s := m.draw()
	for at.row = range s.height {
		for at.col = range s.width {
			if s.TargetAt(at.col, at.row) == hit {
				return at, true
			}
		}
	}
	return place{}, false
}

// clickKey clicks on the button of a key, or on the selected tile for a discard. Nothing
// happens when the screen does not have it.
func clickKey(_ *testing.T, m Model, key string) Model {
	hit := any(paint.Press(key))
	switch key {
	case "d":
		hit = clickedTile(m.cursor)
	case " ":
		hit = paint.Press("space")
	}
	if at, ok := placeOf(m, hit); ok {
		return click(m, at)
	}
	return m
}

// ownTurn returns a model in which the human has to discard a tile of the hand.
func ownTurn(t *testing.T, hand string, melds ...game.Meld) Model {
	t.Helper()
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, hand))
	for _, meld := range melds {
		g.SetTestMeld(HumanSeat, meld)
	}
	g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
	return m.settle().focusDrawnTile()
}

// TestATileIsClickableWhereItIs compares the clickable places with the place of each tile
// on the screen, which is where it rises.
func TestATileIsClickableWhereItIs(t *testing.T) {
	melds := meldSets(t, game.SeatEast)
	hands := map[string]Model{
		"closed":  ownTurn(t, noten+"5z"),
		"1 pon":   ownTurn(t, "147m147p147s12z", melds["1 pon"]...),
		"4 melds": ownTurn(t, "12z", melds["4 melds"]...),
	}
	for _, size := range screenSizes {
		for name, m := range hands {
			t.Run(size.String()+"/"+name, func(t *testing.T) {
				m := size.show(m)
				s := m.draw()
				for i := range m.Hand() {
					m.cursor = i
					row := strings.Split(plain(m.View().Content), "\n")[s.handRow-1]
					edge := strings.Index(row, paint.Mark.Edge)
					if edge < 0 {
						t.Fatalf("no tile rises for the cursor %d: %q", i, row)
					}
					left := lipgloss.Width(row[:edge])
					for x := range s.width {
						for y := range s.height {
							over := x >= left && x < left+tileWidth &&
								y >= s.handRow-1 && y <= s.handRow+handRows
							if hit := s.TargetAt(x, y) == clickedTile(i); hit != over {
								t.Fatalf("tile %d at column %d: a click on %d, %d hits it = %v",
									i, left, x, y, hit)
							}
						}
					}
				}
			})
		}
	}
}

func TestTwoClicksDiscardATile(t *testing.T) {
	m := ownTurn(t, noten+"5z")
	g := m.game
	m.ackText = "old"
	before := fingerprint(m)
	at, ok := placeOf(m, clickedTile(3))
	if !ok {
		t.Fatal("the tile is not clickable")
	}

	// The two clicks can be a double click.
	m, cmd := sendMouse(m, leftClick(at))
	if m.cursor != 3 || m.ackText != "" || cmd != nil || fingerprint(m) != before {
		t.Fatalf("the first click: cursor %d, ack %q, command %v, game %s",
			m.cursor, m.ackText, cmd != nil, fingerprint(m))
	}
	m, cmd = sendMouse(m, leftClick(at))
	if got, want := g.Discards(HumanSeat), tiles(t, "1p"); !slices.Equal(got, want) {
		t.Errorf("the second click discards %v, want %v", got, want)
	}
	if cmd == nil {
		t.Error("the bots do not play on")
	}
	if _, ok := placeOf(m, clickedTile(3)); ok {
		t.Error("a tile is clickable while the human cannot discard")
	}
}

func TestOneClickDiscardsTheDrawnTile(t *testing.T) {
	m := ownTurn(t, noten+"5z")
	m = clickKey(t, m, "d")
	if got, want := m.Pond(HumanSeat), tiles(t, "5z"); !slices.Equal(got, want) {
		t.Errorf("the click discards %v, want %v", got, want)
	}
}

// TestAMatchWithTheMouseIsTheSame plays a match with the keys and with the mouse.
func TestAMatchWithTheMouseIsTheSame(t *testing.T) {
	const seed = 19 // has every kind of decision
	opts := game.MatchOptions{Akadora: true, EastOnly: true}
	want := playWhole(t, game.NewMatchWithOptions(seed, opts), true)
	m := NewWithMatch(HanziRenderer{}, game.NewMatchWithOptions(seed, opts))
	for i := 0; ; m = playOnWith(t, m, true, clickKey) {
		if m.isBotTurn() {
			continue
		}
		if got := position(m); got != want[i] {
			t.Fatalf("with the mouse, the position is\n%s\nwant\n%s", got, want[i])
		}
		if i++; i == len(want) {
			return
		}
	}
}

func TestClickOnAHint(t *testing.T) {
	m := ownTurn(t, noten+"5z")
	if m = click(m, find(t, m, "? Waits")); !m.peekVisible {
		t.Error("the waits are not showing")
	}
	if m = click(m, find(t, m, "Y Yaku")); !m.guide.open {
		t.Error("the guide is not open")
	}
	if m = click(m, find(t, m, "Y Close")); m.guide.open {
		t.Error("the guide is still open")
	}
	m.clicks = paint.ClickGuard{}
	_, cmd := sendMouse(m, leftClick(find(t, m, "Q Quit")))
	if cmd == nil || cmd() != leave() {
		t.Error("the match does not end")
	}
}

func TestClickInTheChiMenu(t *testing.T) {
	m, g := chiWindow(t, "34667m147p147s12z", "5m")
	m = click(m, find(t, m, " C  Chi "))
	if m.chiMenu() == nil {
		t.Fatal("the menu is not open")
	}
	back := click(m, find(t, m, " Space  Back "))
	if back.chiMenu() != nil || !back.isHumanClaim() {
		t.Error("the menu does not close")
	}
	pair := tiles(t, "46m")
	entry := " 2 " + smallText(m.renderer, pair[0]) + smallText(m.renderer, pair[1])
	at := find(t, m, entry)
	at.col += lipgloss.Width(entry) - 1 // also its last column
	click(m, at)
	if melds := g.Melds(HumanSeat); len(melds) != 1 ||
		!slices.Equal(melds[0].Tiles, tiles(t, "465m")) {
		t.Errorf("melds = %v, want the second chi", melds)
	}
}

func TestClicksInTheGuide(t *testing.T) {
	for name, m := range guideStates(t) {
		t.Run(name, func(t *testing.T) {
			m := pressKey(t, resize(m, 80, 24), "y")
			before := fingerprint(m)
			m = click(m, find(t, m, " "+text.English.GuideTabs[1]+" "))
			if m.guide != (guide{open: true, tab: 1}) {
				t.Fatalf("the guide is at %+v, want the second tab", m.guide)
			}
			m = click(m, find(t, m, text.English.YakuName(guideTab(1)[4].name)))
			if m.guide != (guide{open: true, tab: 1, row: 4}) {
				t.Fatalf("the guide is at %+v, want the fifth yaku", m.guide)
			}

			// Nothing else is clickable. The hand and the buttons are behind the window.
			s := m.draw()
			for y := range s.height {
				for x := range s.width {
					switch hit := s.TargetAt(x, y).(type) {
					case nil, clickedTab, clickedYaku:
					default:
						if hit != paint.Press("y") {
							t.Fatalf("a click on %d, %d hits %T %v", x, y, hit, hit)
						}
					}
				}
			}
			if fingerprint(m) != before {
				t.Error("the clicks changed the game")
			}
		})
	}
}

// TestTheGuideShowsTheYakuThatWasClicked checks a list that is longer than the window.
func TestTheGuideShowsTheYakuThatWasClicked(t *testing.T) {
	m := pressKey(t, resize(ownTurn(t, noten+"5z"), minWidth, minHeight), "y")
	entries := guideTab(0)
	m.guide.row = len(entries) - 1
	want := len(entries) - 3
	if m = click(m, find(t, m, text.English.YakuName(entries[want].name))); m.guide.row != want {
		t.Errorf("the guide is at %d, want %d", m.guide.row, want)
	}
}

func TestTheWheelMovesThroughTheGuide(t *testing.T) {
	wheel := func(m Model, button tea.MouseButton) Model {
		m, cmd := sendMouse(m, tea.MouseWheelMsg{X: 30, Y: 8, Button: button})
		if cmd != nil {
			t.Error("the wheel sends a command")
		}
		return m
	}
	m := ownTurn(t, noten+"5z")
	view := m.View().Content
	if m = wheel(m, tea.MouseWheelUp); m.View().Content != view {
		t.Error("the wheel changes the table")
	}

	m = pressKey(t, m, "y")
	last := len(guideTab(0)) - 1
	for i := range last + 3 {
		if m = wheel(m, tea.MouseWheelDown); m.guide.row != min(i+1, last) {
			t.Fatalf("after %d steps down the guide is at %d", i+1, m.guide.row)
		}
	}
	for range last + 3 {
		m = wheel(m, tea.MouseWheelUp)
	}
	if m.guide.row != 0 {
		t.Errorf("the guide is at %d, want the first yaku", m.guide.row)
	}
}

// TestADoubleClickIsOneClick clicks twice where the first click puts another button.
func TestADoubleClickIsOneClick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := pressKey(t, ownTurn(t, noten+"5z"), "y")
		at := find(t, m, "Close")
		m, _ = sendMouse(m, leftClick(at))
		if hit := m.draw().TargetAt(at.col, at.row); m.guide.open || hit != paint.Press("q") {
			t.Fatalf("open = %v, and %v is where the button was", m.guide.open, hit)
		}
		time.Sleep(200 * time.Millisecond)
		if _, cmd := sendMouse(m, leftClick(at)); cmd != nil {
			t.Error("the second click leaves the match")
		}
		time.Sleep(time.Second)
		if _, cmd := sendMouse(m, leftClick(at)); cmd == nil {
			t.Error("a later click does not leave the match")
		}
	})
	synctest.Test(t, func(t *testing.T) {
		m, g := chiWindow(t, "34m147m147p147s12z", "5m")
		g.SetTestHand(HumanSeat, tiles(t, "34m1147p1147s123z"))
		at := find(t, m, "Pass")
		m, _ = sendMouse(m, leftClick(at))
		if !m.isHumanDiscard() {
			t.Fatalf("state = %#v, want the human's discard", g.State())
		}
		before := fingerprint(m)
		for x := range m.draw().width {
			if m, _ = sendMouse(m, leftClick(place{at.row, x})); fingerprint(m) != before {
				t.Fatalf("a second click on column %d does something", x)
			}
		}
		time.Sleep(time.Second)
		m, _ = sendMouse(m, leftClick(find(t, m, " D  Discard ")))
		if fingerprint(m) == before {
			t.Error("a later click does nothing")
		}
	})
}

// TestANewButtonIgnoresAClickThatWasOnItsWay lets a bot discard right before a click on a
// hint. The button to pass is then in the same place, and a pass would lose a win.
func TestANewButtonIgnoresAClickThatWasOnItsWay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m, g := newTable(t)
		g.SetTestHand(HumanSeat, tiles(t, "3345m456p345s666p"))
		g.SetTestHand(game.SeatEast, tiles(t, noten+"3m"))
		g.SetTestRiichiDeclared(game.SeatEast, true) // it discards the last tile
		g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})
		m = resize(m, minWidth, minHeight)
		at := find(t, m, "? Waits")
		time.Sleep(time.Second)

		m = tick(m)
		if hit := m.draw().TargetAt(at.col, at.row); hit != paint.Press("space") {
			t.Fatalf("%v is where the hint was, want the button to pass:\n%s", hit, rail(m))
		}
		before := fingerprint(m)
		time.Sleep(200 * time.Millisecond)
		if m, _ = sendMouse(m, leftClick(at)); fingerprint(m) != before {
			t.Fatal("the click passes")
		}
		time.Sleep(time.Second)
		if m, _ = sendMouse(m, leftClick(at)); fingerprint(m) == before {
			t.Error("a later click does not pass")
		}
	})
}

// TestATileIsClickableAsSoonAsItIsDrawn checks that the player does not have to wait.
func TestATileIsClickableAsSoonAsItIsDrawn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m, g := newTable(t)
		g.SetTestState(game.StateAwaitingClaims{
			Discard: tiles(t, "9s")[0], Discarder: game.SeatEast,
		})
		if m = tick(m); !m.isHumanDiscard() {
			t.Fatalf("state = %#v, want the human's discard", g.State())
		}
		at, _ := placeOf(m, clickedTile(2))
		if m, _ = sendMouse(m, leftClick(at)); m.cursor != 2 {
			t.Error("the click does not select the tile")
		}
		if m, _ = sendMouse(m, leftClick(at)); m.isHumanDiscard() {
			t.Error("the second click does not discard it")
		}
	})
}

// TestADoubleClickSelectsOneYaku clicks on a yaku far down, which scrolls the list.
func TestADoubleClickSelectsOneYaku(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const row = 7
		m := pressKey(t, resize(ownTurn(t, noten+"5z"), minWidth, minHeight), "y")
		at := find(t, m, text.English.YakuName(guideTab(0)[row].name))
		m, _ = sendMouse(m, leftClick(at))
		if hit := m.draw().TargetAt(at.col, at.row); m.guide.row != row || hit == clickedYaku(row) {
			t.Fatalf("the guide is at %d, and %v is below the mouse", m.guide.row, hit)
		}
		time.Sleep(200 * time.Millisecond)
		if m, _ = sendMouse(m, leftClick(at)); m.guide.row != row {
			t.Errorf("the second click selects the yaku %d", m.guide.row)
		}
	})
}

// TestAClickOnTheTableDoesNotSkipTheResult ends the hand right before a click, for which
// the player aimed at a button of the table.
func TestAClickOnTheTableDoesNotSkipTheResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m, _ := newTable(t)
		time.Sleep(time.Second)
		m = endHand(t, m, game.OutcomeRyuukyoku{})
		at := find(t, m, " Enter  Next hand ")
		time.Sleep(300 * time.Millisecond)
		if m, _ = sendMouse(m, leftClick(at)); m.pendingTransition == nil {
			t.Fatal("the click skips the result")
		}
		time.Sleep(300 * time.Millisecond)
		if m, _ = sendMouse(m, leftClick(at)); m.pendingTransition != nil {
			t.Error("a later click does not go on")
		}
	})
}

func moveMouse(m Model, to place) Model {
	m, _ = sendMouse(m, tea.MouseMotionMsg{X: to.col, Y: to.row})
	return m
}

// litCells returns the places that the mouse changes.
func litCells(m Model) map[place]bool {
	lit := map[place]bool{}
	without := cells(m.WithMouse(paint.Mouse{}).View().Content)
	for i, c := range cells(m.View().Content) {
		if c != without[i] {
			lit[place{i / m.width, i % m.width}] = true
		}
	}
	return lit
}

// TestTheMouseLightsUpWhatAClickHits moves over each part of each kind of a screen.
func TestTheMouseLightsUpWhatAClickHits(t *testing.T) {
	for name, m := range colorScreens(t) {
		for _, profile := range profiles {
			t.Run(name+"/"+profile.String(), func(t *testing.T) {
				m := withProfile(resize(m, 80, 24), profile)
				s, seen := m.draw(), map[any]bool{nil: true}
				for y := range s.height {
					for x := range s.width {
						hit := s.TargetAt(x, y)
						if seen[hit] {
							continue
						}
						seen[hit] = true
						next := moveMouse(m, place{y, x})
						lit := litCells(next)
						for at := range lit {
							if s.TargetAt(at.col, at.row) != hit {
								t.Errorf("%v lights up %v", hit, at)
							}
						}
						// The open tab of the guide is gold, and stays like that.
						if len(lit) == 0 && hit != clickedTab(m.guide.tab) {
							t.Errorf("%v does not light up", hit)
						}
						if plain(next.View().Content) != plain(m.View().Content) ||
							next.cursor != m.cursor || next.guide != m.guide ||
							fingerprint(next) != fingerprint(m) {
							t.Errorf("the mouse on %v does more than that", hit)
						}
					}
				}
				if len(seen) < 3 {
					t.Errorf("the screen has only %v", seen)
				}
				if lit := litCells(moveMouse(m, place{5, 79})); len(lit) > 0 {
					t.Errorf("the mouse on nothing lights up %v", lit)
				}
			})
		}
	}
}

// TestOnlyTheTileLightsUp checks the rows, because a click also counts above and below a
// tile. It points at every place where a click hits the tile.
func TestOnlyTheTileLightsUp(t *testing.T) {
	m := resize(ownTurn(t, noten+"5z"), 80, 24)
	for _, tile := range []int{3, m.cursor} {
		for _, profile := range profiles {
			m := withProfile(m, profile)
			s := m.draw()
			at, _ := placeOf(m, clickedTile(tile))
			top := s.handRow
			if tile == m.cursor {
				top-- // it is raised
			}
			want, shown := map[place]bool{}, cells(m.View().Content)
			for row := top; row < top+handRows; row++ {
				for col := at.col; col < at.col+tileWidth; col++ {
					if shown[row*m.width+col].text != "" { // the second column of a character
						want[place{row, col}] = true
					}
				}
			}
			for row := range handRows + 2 {
				got := litCells(moveMouse(m, place{s.handRow - 1 + row, at.col}))
				if !maps.Equal(got, want) {
					t.Errorf("%v, tile %d, row %d: the mouse lights up %v, want %v",
						profile, tile, row, got, want)
				}
			}
		}
	}
}

// TestTheLightStaysBelowTheMouse changes the screen below the mouse.
func TestTheLightStaysBelowTheMouse(t *testing.T) {
	m := resize(ownTurn(t, noten+"5z"), 80, 24)
	at, _ := placeOf(m, clickedTile(3))
	m = moveMouse(m, at)
	m = click(m, at)
	if m.cursor != 3 || !litCells(m)[at] {
		t.Errorf("the tile %d is raised, and the mouse lights up %v", m.cursor, litCells(m))
	}

	// The guide is in front of the hand.
	m.guide.open = true
	if lit := litCells(m); len(lit) > 0 {
		t.Errorf("the mouse lights up %v behind the guide", lit)
	}
	m.guide.open = false
	if len(litCells(m)) == 0 {
		t.Error("the light does not come back with the table")
	}
}

func TestAKeyHidesTheLightUntilTheMouseMoves(t *testing.T) {
	m := resize(ownTurn(t, noten+"5z"), 80, 24)
	at, _ := placeOf(m, clickedTile(3))
	m = moveMouse(m, at)
	m = pressKey(t, m, "left")
	if lit := litCells(m); len(lit) > 0 {
		t.Errorf("after a key, the mouse lights up %v", lit)
	}
	if m = moveMouse(m, at); len(litCells(m)) == 0 {
		t.Error("the next movement does not bring the light back")
	}
}

func TestOnlyALeftClickCounts(t *testing.T) {
	m := ownTurn(t, noten+"5z")
	at, _ := placeOf(m, clickedTile(m.cursor))
	before, view := fingerprint(m), m.View().Content
	mouse := tea.Mouse{X: at.col, Y: at.row, Button: tea.MouseLeft}
	right, middle := mouse, mouse
	right.Button, middle.Button = tea.MouseRight, tea.MouseMiddle
	for _, msg := range []tea.MouseMsg{
		tea.MouseClickMsg(right), tea.MouseClickMsg(middle), tea.MouseReleaseMsg(mouse),
	} {
		next, cmd := sendMouse(m, msg)
		if cmd != nil || fingerprint(next) != before || next.View().Content != view {
			t.Errorf("%T %s does something", msg, msg)
		}
	}
}

func TestTheMouseDoesNothingBehindTheSizeNotice(t *testing.T) {
	for name, m := range guideStates(t) {
		for _, open := range []bool{false, true} {
			m := resize(m, minWidth, minHeight-1)
			m.guide.open = open
			before, state := fingerprint(m), m.guide
			for y := range m.height {
				for x := range m.width {
					next := click(m, place{y, x})
					if fingerprint(next) != before || next.guide != state ||
						next.cursor != m.cursor {
						t.Fatalf("%s: a click on %d, %d does something", name, x, y)
					}
				}
			}
			next, _ := sendMouse(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
			if next.guide != state {
				t.Errorf("%s: the wheel moves the guide", name)
			}
		}
	}
}

func TestTheScreenAsksForTheMouse(t *testing.T) {
	m, _ := newTable(t)
	if got := m.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Errorf("the mouse mode is %v", got)
	}
}

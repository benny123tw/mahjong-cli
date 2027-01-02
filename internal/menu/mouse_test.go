package menu

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
)

// clickOn returns a click on the last text like this on the screen.
func clickOn(t *testing.T, m Model, text string) tea.MouseClickMsg {
	t.Helper()
	for y, row := range slices.Backward(strings.Split(plain(m), "\n")) {
		if left, _, ok := strings.Cut(row, text); ok {
			return tea.MouseClickMsg{X: lipgloss.Width(left), Y: y, Button: tea.MouseLeft}
		}
	}
	t.Fatalf("%q is not on the screen:\n%s", text, plain(m))
	return tea.MouseClickMsg{}
}

// click clicks on each text, long after the click before it, and returns the command of the
// last click.
func click(t *testing.T, m Model, texts ...string) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, text := range texts {
		m.clicks = paint.ClickGuard{}
		var updated tea.Model
		updated, cmd = m.Update(clickOn(t, m, text))
		m = updated.(Model)
	}
	return m, cmd
}

func TestClicksOnThePages(t *testing.T) {
	tests := []struct {
		name   string
		clicks []string
		keys   string // the same with the keys
	}{
		{"new game", []string{"New game"}, "enter"},
		{"settings", []string{"Settings"}, "down enter"},
		{"back from settings", []string{"Settings", "Esc Back"}, "down enter esc"},
		{"tiles", []string{"Settings", "Tiles"}, "down enter enter"},
		{"tiles twice", []string{"Settings", "Tiles", "Tiles"}, "down enter enter enter"},
		{"the value of the tiles", []string{"Settings", "‹"}, "down enter down enter"},
		{"seed", []string{"New game", "Seed"}, "enter down"},
		{"length", []string{"New game", "Length"}, "enter down down enter"},
		{"red fives", []string{"New game", "Red fives"}, "enter down down down enter"},
		{"enter", []string{"Enter Select"}, "enter"},
		{"start", []string{"New game", "Start"}, "enter enter"},
		{"a move in the match", []string{"New game", "Start", "Y Yaku"}, "enter enter y"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := click(t, newMenu(t), tc.clicks...)
			want, _ := press(t, newMenu(t), tc.keys)
			if plain(got) != plain(want) {
				t.Errorf("the clicks lead to\n%s\nwant\n%s", plain(got), plain(want))
			}
		})
	}
}

func TestASeedCanBeTypedAfterAClick(t *testing.T) {
	m, _ := click(t, newMenu(t), "New game", "Seed")
	m = typeText(t, m, "273")
	m, _ = click(t, m, "Start")
	checkMatch(t, m, 273, game.MatchOptions{Akadora: true})
}

func TestClickToQuit(t *testing.T) {
	for _, text := range []string{"Quit", "Q Quit"} {
		m := newMenu(t)
		at := clickOn(t, m, text)
		if text == "Quit" {
			at = clickOn(t, m, "Settings") // the row above it
			at.Y++
		}
		if _, cmd := m.Update(at); !isQuit(cmd) {
			t.Errorf("a click on %q does not quit", text)
		}
	}
}

// TestOnlyTheRowsAndTheKeysAreClickable clicks on every cell of the main menu without a
// saved match, so that Continue is grey.
func TestOnlyTheRowsAndTheKeysAreClickable(t *testing.T) {
	m := newMenu(t)
	m.note = "note"
	list := clickOn(t, m, "New game")
	rows := map[int]bool{list.Y: true, list.Y + 1: true, list.Y + 2: true}
	quit, enter := clickOn(t, m, "Q Quit"), clickOn(t, m, "Enter Select")
	within := func(x, left int, text string) bool {
		return x >= left && x < left+len(text)
	}
	for y := range m.height {
		for x := range m.width {
			updated, cmd := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			acts := cmd != nil || updated.(Model).screen != m.screen || updated.(Model).note == ""
			left := (m.width - listWidth) / 2
			want := rows[y] && x >= left && x < left+listWidth ||
				y == quit.Y && (within(x, quit.X, "Q Quit") || within(x, enter.X, "Enter Select"))
			if acts != want {
				t.Fatalf("a click on %d, %d does something = %v, want %v", x, y, acts, want)
			}
		}
	}
}

// point moves the mouse to the last text like this on the screen.
func point(t *testing.T, m Model, text string) Model {
	t.Helper()
	return send(t, m, tea.MouseMotionMsg(clickOn(t, m, text)))
}

// litRows returns the rows of the screen that the mouse changes.
func litRows(m Model) []string {
	rows := strings.Split(m.View().Content, "\n")
	m.mouse = paint.Mouse{}
	var lit []string
	for y, row := range strings.Split(m.View().Content, "\n") {
		if rows[y] != row {
			lit = append(lit, strings.TrimSpace(ansiStyle.ReplaceAllString(row, "")))
		}
	}
	return lit
}

func TestTheMouseLightsUpARow(t *testing.T) {
	m := newMenu(t)
	m.note = "note"
	for _, tc := range []struct{ text, want string }{
		{"New game", paint.Mark.Bar + "  New game"},
		{"Settings", "Settings"},
		{"Continue", ""}, // grey
		{"note", ""},
	} {
		next := point(t, m, tc.text)
		if got := strings.Join(litRows(next), "\n"); got != tc.want {
			t.Errorf("the mouse on %q lights up %q, want %q", tc.text, got, tc.want)
		}
		if next.screen != m.screen || next.note != m.note || plain(next) != plain(m) {
			t.Errorf("the mouse on %q does more than that", tc.text)
		}
	}
	m, _ = press(t, point(t, m, "Settings"), "up")
	if lit := litRows(m); lit != nil {
		t.Errorf("after a key, the mouse lights up %q", lit)
	}
}

// TestTheMouseDoesNotStopTheSeed moves over the other rows while the player types.
func TestTheMouseDoesNotStopTheSeed(t *testing.T) {
	m, _ := click(t, newMenu(t), "New game", "Seed")
	m = typeText(t, m, "27")
	m = typeText(t, point(t, point(t, m, "Length"), "Start"), "3")
	m, _ = click(t, m, "Start")
	checkMatch(t, m, 273, game.MatchOptions{Akadora: true})
}

// TestTheMouseStaysWhereItIs goes to a match and back without a movement.
func TestTheMouseStaysWhereItIs(t *testing.T) {
	m, _ := click(t, newMenu(t), "New game")
	m = point(t, m, "Back") // the match has the key to quit there
	m, _ = click(t, m, "Start")
	if _, ok := m.screen.(matchScreen); !ok || len(litRows(m)) != 1 {
		t.Fatalf("%T has the light on %q", m.screen, litRows(m))
	}
	m = point(t, m, "Q Quit")
	m = send(t, m, play.LeaveMsg{})
	if lit := litRows(m); len(lit) != 1 || !strings.Contains(lit[0], "Q Quit") {
		t.Errorf("after the match, the light is on %q", lit)
	}
}

// TestAKeyBehindTheSizeNoticeHidesTheLight makes the terminal too small and large again.
func TestAKeyBehindTheSizeNoticeHidesTheLight(t *testing.T) {
	for name, m := range map[string]Model{
		"menu":  newMenu(t),
		"match": func() Model { m, _ := press(t, newMenu(t), "enter enter"); return m }(),
	} {
		m = point(t, m, "Q Quit")
		for _, key := range []string{"", "left"} {
			m = send(t, m, tea.WindowSizeMsg{Width: 64, Height: 23})
			m, _ = press(t, m, key)
			m = send(t, m, tea.WindowSizeMsg{Width: 64, Height: 24})
			if lit := litRows(m); (lit != nil) != (key == "") {
				t.Errorf("%s: after the key %q, the light is on %q", name, key, lit)
			}
		}
	}
}

// TestTheMouseWritesNoFile moves after a write that failed. Each key press tries it again,
// but a movement is a message for each cell.
func TestTheMouseWritesNoFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	m := newMenuWith(t, store.New(dir))
	block(t, dir)
	m, _ = press(t, m, start273)
	unblock(t, dir)
	for range 2 {
		if m = point(t, m, "Q Quit"); m.SaveError() == nil || exists(dir) {
			t.Fatal("the movement writes the match")
		}
		m.screen = openMainMenu(m)
	}
}

func TestOnlyALeftClickCounts(t *testing.T) {
	m := newMenu(t)
	at := clickOn(t, m, "New game")
	right := at
	right.Button = tea.MouseRight
	for _, msg := range []tea.Msg{
		right, tea.MouseReleaseMsg(at),
		tea.MouseWheelMsg{X: at.X, Y: at.Y, Button: tea.MouseWheelLeft},
	} {
		if next := send(t, m, msg); next.screen != m.screen {
			t.Errorf("%T %s does something", msg, msg)
		}
	}
}

func TestTheWheelMovesTheCursor(t *testing.T) {
	m := newMenu(t)
	for _, tc := range []struct {
		wheel tea.MouseButton
		want  int
	}{
		{tea.MouseWheelUp, mainNewGame}, // Continue is grey
		{tea.MouseWheelDown, mainSettings},
		{tea.MouseWheelDown, mainQuit},
		{tea.MouseWheelDown, mainQuit},
		{tea.MouseWheelUp, mainSettings},
	} {
		m = send(t, m, tea.MouseWheelMsg{Button: tc.wheel})
		if m.screen != (mainMenu{cursor: tc.want}) {
			t.Fatalf("after %v the menu is %+v, want the row %d", tc.wheel, m.screen, tc.want)
		}
	}
	small := send(t, m, tea.WindowSizeMsg{Width: 64, Height: 23})
	if small = send(
		t,
		small,
		tea.MouseWheelMsg{Button: tea.MouseWheelUp},
	); small.screen != m.screen {
		t.Error("the wheel moves the cursor behind the size notice")
	}
}

func TestContinueAndReplaceWithClicks(t *testing.T) {
	saved := newSave(unchanged)
	m, _ := click(t, menuWithSave(t, saved), "Continue")
	want, _ := press(t, menuWithSave(t, saved), "enter")
	if m.Seed() != saved.Seed || plain(m) != plain(want) {
		t.Errorf("Continue leads to seed %d and\n%s\nwant\n%s", m.Seed(), plain(m), plain(want))
	}

	m, _ = click(t, menuWithSave(t, saved), "New game", "Start", "No")
	if _, ok := m.screen.(newGame); !ok {
		t.Errorf("No leads to %T", m.screen)
	}
	m, _ = click(t, menuWithSave(t, saved), "New game", "Start", "Yes")
	checkMatch(t, m, randomTestSeed, game.MatchOptions{Akadora: true})
}

// TestADoubleClickIsOneClick clicks twice where the next screen has another button.
func TestADoubleClickIsOneClick(t *testing.T) {
	files := store.New(t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		m := newMenuWith(t, files)
		at := clickOn(t, m, "New game") // the seed is there on the next page
		m = send(t, m, at)
		time.Sleep(200 * time.Millisecond)
		if m = send(t, m, at); m.screen != openNewGame() {
			t.Fatalf("the second click leads to %+v", m.screen)
		}

		time.Sleep(time.Second)
		m = send(t, m, clickOn(t, m, "Start"))
		time.Sleep(time.Second)
		at = clickOn(t, m, "Q Quit")
		updated, cmd := m.Update(at)
		if cmd == nil || cmd() != (play.LeaveMsg{}) {
			t.Fatal("the click does not leave the match")
		}
		m = send(t, updated.(Model), cmd())
		time.Sleep(200 * time.Millisecond)
		if _, cmd := m.Update(clickOn(t, m, "Q Quit")); cmd != nil {
			t.Error("the second click quits the program")
		}
		time.Sleep(time.Second)
		if _, cmd := m.Update(clickOn(t, m, "Q Quit")); !isQuit(cmd) {
			t.Error("a later click does not quit")
		}
	})
}

func TestClicksDoNothingBehindTheSizeNotice(t *testing.T) {
	m := newMenu(t)
	at := clickOn(t, m, "New game")
	small := send(t, m, tea.WindowSizeMsg{Width: 64, Height: 23})
	for at.Y = range small.height {
		if next := send(t, small, at); next.screen != m.screen {
			t.Errorf("a click on row %d does something", at.Y)
		}
	}
}

func TestEveryScreenAsksForTheMouse(t *testing.T) {
	for name, m := range everyScreen(t) {
		if got := m.View().MouseMode; got != tea.MouseModeAllMotion {
			t.Errorf("%s has the mouse mode %v", name, got)
		}
	}
}

package menu

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/store"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

const (
	start273 = "enter down 2 7 3 up enter"
	goneBack = "[cannot restore the position — the hand starts again]"
)

// newSave returns the save of a new match with seed 4, after the changes.
func newSave(change func(*play.SavedMatch)) play.SavedMatch {
	saved, _ := play.NewWithMatch(play.HanziRenderer{}, game.NewMatch(4)).Saved()
	change(&saved)
	return saved
}

func unchanged(*play.SavedMatch) {}

// longestSave has the longest numbers that a saved match can have.
func longestSave() play.SavedMatch {
	return newSave(func(s *play.SavedMatch) {
		s.HandIndex, s.HandsPlayed, s.Honba = 7, 1000, 1000
		s.Scores = [4]int{play.HumanSeat: 100000}
	})
}

func toJSON(t *testing.T, saved play.SavedMatch) string {
	t.Helper()
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// writeMatch returns a directory with this file for the saved match, and its
// path.
func writeMatch(t *testing.T, content string) (dir, path string) {
	t.Helper()
	dir = t.TempDir()
	path = filepath.Join(dir, "match.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func menuWithSave(t *testing.T, saved play.SavedMatch) Model {
	t.Helper()
	dir, _ := writeMatch(t, toJSON(t, saved))
	return newMenuWith(t, store.New(dir))
}

// checkSaved checks that the file holds the match that Continue goes on with.
func checkSaved(t *testing.T, m Model, path string) {
	t.Helper()
	var got play.SavedMatch
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &got)
	}
	if err != nil || got != m.saved || got.Version == 0 {
		t.Errorf("the file holds %+v, %v, want %+v", got, err, m.saved)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// moveBots sends the tick of cmd again and again, without the pauses, until the
// player has to decide.
func moveBots(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	for tick := cmd(); cmd != nil; {
		var updated tea.Model
		updated, cmd = m.Update(tick)
		m = updated.(Model)
	}
	return m
}

// decide discards the selected tile, or passes when a tile is open for claims.
func decide(t *testing.T, m Model) (Model, tea.Cmd) {
	t.Helper()
	before := m.saved
	m, cmd := press(t, m, "d")
	if m.saved == before {
		m, cmd = press(t, m, "space")
	}
	if m.saved == before {
		t.Fatalf("there is no decision:\n%s", shown(m))
	}
	return m, cmd
}

func leave(t *testing.T, m Model) Model {
	t.Helper()
	m, cmd := press(t, m, "q")
	if cmd == nil {
		t.Fatalf("q does not leave the match:\n%s", shown(m))
	}
	return send(t, m, cmd())
}

// openWinningHand opens a match in which the player can win with T.
func openWinningHand(t *testing.T, m Model, handIndex int) Model {
	t.Helper()
	match := game.NewMatch(4)
	match.SetTestHandIndex(handIndex)
	tiles, err := tile.ParseTiles("234m88m34678p234s5p")
	if err != nil {
		t.Fatal(err)
	}
	match.CurrentGame().SetTestHand(play.HumanSeat, tiles)
	match.CurrentGame().SetTestState(game.StateAwaitingDiscard{Player: play.HumanSeat})
	m.screen, _ = m.showMatch(play.NewWithMatch(play.HanziRenderer{}, match), 4)
	return m
}

func TestContinueShowsTheSamePosition(t *testing.T) {
	for name, stop := range map[string]func(*testing.T, Model, string) Model{
		"q": func(t *testing.T, m Model, _ string) Model {
			t.Helper()
			return leave(t, m)
		},
		"q and a restart": func(t *testing.T, m Model, dir string) Model {
			t.Helper()
			if _, cmd := press(t, leave(t, m), "q"); !isQuit(cmd) {
				t.Error("q does not end the program")
			}
			return newMenuWith(t, store.New(dir))
		},
		"ctrl+c": func(t *testing.T, m Model, dir string) Model {
			t.Helper()
			if _, cmd := press(t, m, "ctrl+c"); !isQuit(cmd) {
				t.Error("ctrl+c does not end the program")
			}
			return newMenuWith(t, store.New(dir))
		},
		"closed terminal": func(t *testing.T, _ Model, dir string) Model {
			t.Helper()
			return newMenuWith(t, store.New(dir))
		},
	} {
		for _, botsMove := range []bool{false, true} {
			t.Run(name+map[bool]string{true: " while the bots move"}[botsMove], func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				m, cmd := press(t, newMenuWith(t, store.New(dir)), start273)
				for range 4 { // one of them is a pass
					m, cmd = decide(t, moveBots(t, m, cmd))
				}
				if !botsMove {
					m, cmd = moveBots(t, m, cmd), nil
				}

				left, before := m, plain(m)
				m = stop(t, m, dir)
				got := line(t, m, "▸")
				if want := "▸ Continue     East 1, 0 honba, 25000 points"; got != want {
					t.Errorf("%q is selected, want %q", got, want)
				}
				m, _ = press(t, m, "enter")

				// The restored match is another one, so the match from before can go on
				// to its next decision.
				want := moveBots(t, left, cmd)
				if moved := plain(want) != before; moved != botsMove {
					t.Fatalf("the bots move: %v", moved)
				}
				if m.View().Content != want.View().Content {
					t.Errorf("got:\n%s\nwant:\n%s", shown(m), shown(want))
				}
				if m.Seed() != 273 {
					t.Errorf("Seed() = %d, want 273", m.Seed())
				}
			})
		}
	}
}

func TestTheMatchIsSavedAfterEachDecision(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "match.json")
	m, cmd := press(t, newMenuWith(t, store.New(dir)), start273)
	checkSaved(t, m, path)
	for n := range 3 {
		moves := 0
		for tick := cmd(); cmd != nil; moves++ {
			os.Remove(path) // a write brings it back
			var updated tea.Model
			updated, cmd = m.Update(tick)
			m = updated.(Model)
			if cmd != nil && exists(path) {
				t.Error("the move of a bot writes the save")
			}
		}
		if moves < 2 {
			t.Errorf("only %d moves of the bots", moves)
		}
		checkSaved(t, m, path)

		m, cmd = decide(t, m)
		checkSaved(t, m, path)
		if got := len(strings.Fields(m.saved.Decisions)); got != n+1 {
			t.Errorf("the save has %d decisions, want %d", got, n+1)
		}
	}
}

func TestTheNextHandIsSavedAtItsStart(t *testing.T) {
	dir := t.TempDir()
	m := openWinningHand(t, newMenuWith(t, store.New(dir)), 0)
	m, _ = press(t, m, "t")
	line(t, m, "Enter Continue   Y Yaku   Q Quit")
	checkSaved(t, m, filepath.Join(dir, "match.json"))
	points := m.saved.Points()

	next, _ := press(t, m, "enter")
	for name, m := range map[string]Model{
		"same program": leave(t, m), "restart": newMenuWith(t, store.New(dir)),
	} {
		if got := line(t, m, "▸"); !strings.HasPrefix(got, "▸ Continue     East 2, 0 honba, ") ||
			points <= 25000 {
			t.Errorf("%s: %q is selected", name, got)
		}
		m, _ = press(t, m, "enter")
		if got, want := shown(m), shown(next); got != want {
			t.Errorf("%s: got:\n%s\nwant:\n%s", name, got, want)
		}
	}
}

func TestAFinishedMatchHasNoSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "match.json")
	m := openWinningHand(t, newMenuWith(t, store.New(dir)), 7)
	checkSaved(t, m, path)
	m, _ = press(t, m, "t")
	if exists(path) {
		t.Error("the save is still there after the last hand")
	}
	m, _ = press(t, m, "enter")
	line(t, m, "Hanchan complete")
	for name, m := range map[string]Model{
		"same program": leave(t, m), "restart": newMenuWith(t, store.New(dir)),
	} {
		if got, want := shown(m), shown(newMenu(t)); got != want {
			t.Errorf("%s:\n%s\nwant the menu without a save:\n%s", name, got, want)
		}
		m, _ = press(t, m, "enter enter")
		checkMatch(t, m, randomTestSeed, defaultRules)
	}
}

func TestTheQuestionBeforeANewMatch(t *testing.T) {
	const options = "down enter down 5 down right up up enter "
	for name, tt := range map[string]struct {
		keys   string
		starts bool
	}{
		"no": {"enter", false}, "esc": {"esc", false}, "esc on yes": {"down esc", false},
		"no after yes": {"down up enter", false}, "yes": {"down enter", true},
	} {
		t.Run(name, func(t *testing.T) {
			saved := toJSON(t, newSave(unchanged))
			dir, path := writeMatch(t, saved)
			m, cmd := press(t, newMenuWith(t, store.New(dir)), options+tt.keys)
			if tt.starts {
				checkMatch(t, m, 5, game.MatchOptions{Akadora: true, EastOnly: true})
				checkSaved(t, m, path)
				if cmd == nil || m.saved.Seed != 5 {
					t.Errorf("cmd = %p, and the save is %+v", cmd, m.saved)
				}
				return
			}
			want, _ := press(t, newMenu(t), strings.TrimPrefix(options, "down "))
			want.screen = newGame{
				seed:  "5",
				rules: game.MatchOptions{Akadora: true, EastOnly: true},
			}
			if got, want := shown(m), shown(want); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			checkFile(t, path, saved)
		})
	}

	t.Run("random seed", func(t *testing.T) {
		m, _ := press(t, menuWithSave(t, newSave(unchanged)), "down enter enter down enter")
		checkMatch(t, m, randomTestSeed, defaultRules)
	})
	t.Run("seed that is not valid", func(t *testing.T) {
		m, _ := press(t, menuWithSave(t, newSave(unchanged)), "down enter down - up enter")
		if _, ok := m.screen.(newGame); !ok {
			t.Errorf("start works:\n%s", shown(m))
		}
	})
}

func TestAnUnusableSaveStaysUntilANewMatch(t *testing.T) {
	for name, content := range map[string]string{
		"empty":     "",
		"cut off":   `{"version": 1`,
		"null":      "null",
		"no values": "{}",
		"list":      "[]",
		"wrong type": strings.Replace(
			toJSON(t, newSave(unchanged)), `"honba":0`, `"honba":"0"`, 1,
		),
		"another version": toJSON(t, newSave(func(s *play.SavedMatch) { s.Version++ })),
		"no such hand":    toJSON(t, newSave(func(s *play.SavedMatch) { s.HandIndex = 8 })),
		"no such points":  toJSON(t, newSave(func(s *play.SavedMatch) { s.Scores[0] = -100 })),
		"not readable":    "", // root can read it, so it is also empty
	} {
		t.Run(name, func(t *testing.T) {
			dir, path := writeMatch(t, content)
			if name == "not readable" {
				if err := os.Chmod(path, 0); err != nil {
					t.Fatal(err)
				}
			}
			m := newMenuWith(t, store.New(dir))
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatal(err)
			}
			if got, want := line(
				t,
				m,
				text.English.Continue,
			), "Continue     cannot be read"; got != want {
				t.Errorf("the row is %q, want %q", got, want)
			}
			m, _ = press(t, m, "up")
			if got := line(t, m, "▸"); got != "▸ New game" {
				t.Errorf("%q is selected", got)
			}

			m, _ = press(t, m, "down enter right right esc up enter enter")
			line(t, m, text.English.Replace)
			m, _ = press(t, m, "enter")
			checkFile(t, path, content)

			m, _ = press(t, m, "enter down enter")
			checkMatch(t, m, randomTestSeed, defaultRules)
			checkSaved(t, m, path)
			if got := line(t, leave(t, m), "▸"); !strings.HasPrefix(got, "▸ Continue     East 1") {
				t.Errorf("after the match, %q is selected", got)
			}
		})
	}
}

// block puts a file in the place of the directory, so that no write works.
func block(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func unblock(t *testing.T, dir string) {
	t.Helper()
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
}

func TestTheMatchGoesOnWhenItCannotBeSaved(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	for name, files := range map[string]store.Store{
		"no config directory": {}, "no directory at the path": store.New(dir),
	} {
		t.Run(name, func(t *testing.T) {
			started := newMenuWith(t, files)
			if files != (store.Store{}) {
				block(t, dir)
			}
			m, cmd := press(t, started, start273)
			m, _ = decide(t, moveBots(t, m, cmd))
			if started.SaveError() == nil {
				t.Error("the caller does not know that the match is not saved")
			}

			m = leave(t, m)
			want := `
                       麻雀  MAHJONG

              ▸ Continue     East 1, 0 honba, 25000 points
                New game
                Settings
                Quit

              ↑/↓ Move   Enter Select   Q Quit

              Not saved. Your progress is lost when you quit.`
			if got, want := shown(m), strings.TrimPrefix(want, "\n"); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if w, h := lipgloss.Size(m.View().Content); w > 64 || h != 24 {
				t.Errorf("the screen is %dx%d, want at most 64x24", w, h)
			}
			saved := m.saved
			m, _ = press(t, m, "down enter enter")
			line(t, m, text.English.Replace)
			m, _ = press(t, m, "esc esc")
			if got := line(t, m, "▸"); got != "▸ New game" {
				t.Errorf("after esc, %q is selected", got)
			}
			m, _ = press(t, m, "up enter")
			if m.saved == saved || m.saved.Decisions != saved.Decisions {
				t.Errorf("Continue leads to %+v, want the next decision of %+v", m.saved, saved)
			}
		})
	}
}

func TestAFailedWriteIsTriedAgain(t *testing.T) {
	inMatch := func(t *testing.T, m Model) Model { t.Helper(); return m }
	for name, tt := range map[string]struct {
		where func(*testing.T, Model) Model
		msg   tea.Msg
	}{
		"in the match": {inMatch, tea.WindowSizeMsg{Width: 80, Height: 24}},
		"in the menu":  {leave, tea.KeyPressMsg{Code: tea.KeyDown}},
		"with no key":  {leave, tea.WindowSizeMsg{Width: 80, Height: 24}},
		"with q":       {inMatch, play.LeaveMsg{}},
		"with ctrl+c":  {inMatch, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "mahjong-cli")
			m := newMenuWith(t, store.New(dir))
			block(t, dir)
			m, _ = press(t, m, start273)
			m = tt.where(t, m)
			unblock(t, dir)
			m = send(t, m, tt.msg)
			checkSaved(t, m, filepath.Join(dir, "match.json"))
			if m.SaveError() != nil || strings.Contains(shown(m), text.English.MatchNotSaved) {
				t.Errorf("SaveError() = %v on the screen\n%s", m.SaveError(), shown(m))
			}
		})
	}
}

func TestAFinishedMatchThatCannotBeDeleted(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "match.json")
	m := openWinningHand(t, newMenuWith(t, store.New(dir)), 7)
	os.Remove(path)
	if err := os.MkdirAll(filepath.Join(path, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	m, _ = press(t, m, "t x")
	m = leave(t, m)
	line(t, m, text.English.MatchNotSaved)
	if got := line(t, m, "▸"); got != "▸ New game" {
		t.Errorf("%q is selected", got)
	}
	if err := os.RemoveAll(filepath.Join(path, "child")); err != nil {
		t.Fatal(err)
	}
	if m, _ = press(t, m, "down"); m.SaveError() != nil || exists(path) {
		t.Errorf("the next key does not delete the save: %v", m.SaveError())
	}
}

func TestContinueAtTheStartOfTheHand(t *testing.T) {
	dir, path := writeMatch(t, toJSON(t, newSave(func(s *play.SavedMatch) {
		s.Decisions, s.Checksum = "discard:3", "1"
	})))
	m, _ := press(t, newMenuWith(t, store.New(dir)), "enter")
	line(t, m, goneBack)
	checkSaved(t, m, path)
	if m.saved.Decisions != "" {
		t.Errorf("the match has the decisions %q", m.saved.Decisions)
	}
	if m, _ = press(t, m, "left"); strings.Contains(shown(m), goneBack) {
		t.Error("the message stays after the next key")
	}
	m, _ = press(t, newMenuWith(t, store.New(dir)), "enter")
	if strings.Contains(shown(m), goneBack) {
		t.Error("the message comes again after a restart")
	}
}

func TestContinueUsesTheTilesOfTheSettings(t *testing.T) {
	saved := newSave(unchanged)
	m, _ := press(t, menuWithSave(t, saved), "down down enter right esc up up enter")
	table, _, err := play.Restore(play.ASCIIRenderer{}, &text.English, saved)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := table.Update(tea.WindowSizeMsg{Width: 64, Height: 24})
	if got := m.screen.(matchScreen).table; !reflect.DeepEqual(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", shown(m), want.View().Content)
	}
}

package menu

import (
	"math"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// randomTestSeed is what the menu gets when it asks for a random seed.
const randomTestSeed = 777

func newMenu(t *testing.T) Model {
	t.Helper()
	return newMenuWith(t, store.New(t.TempDir()))
}

func newMenuWith(t *testing.T, files store.Store) Model {
	t.Helper()
	return send(
		t,
		New(func() int64 { return randomTestSeed }, files),
		tea.WindowSizeMsg{Width: 64, Height: 24},
	)
}

func send(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	updated, _ := m.Update(msg)
	return updated.(Model)
}

var keyCodes = map[string]rune{
	"up":        tea.KeyUp,
	"down":      tea.KeyDown,
	"left":      tea.KeyLeft,
	"right":     tea.KeyRight,
	"enter":     tea.KeyEnter,
	"esc":       tea.KeyEscape,
	"backspace": tea.KeyBackspace,
	"space":     tea.KeySpace,
}

// press sends the keys, separated by spaces, and returns the command of the last
// one.
func press(t *testing.T, m Model, keys string) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for key := range strings.FieldsSeq(keys) {
		msg := tea.KeyPressMsg{Code: keyCodes[key]}
		switch {
		case key == "ctrl+c":
			msg = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
		case msg.Code == 0:
			msg = tea.KeyPressMsg{Code: rune(key[0]), Text: key}
		}
		if msg.String() != key {
			t.Fatalf("the test sends %q for %q", msg, key)
		}
		var updated tea.Model
		updated, cmd = m.Update(msg)
		m = updated.(Model)
	}
	return m, cmd
}

func typeText(t *testing.T, m Model, text string) Model {
	t.Helper()
	m, _ = press(t, m, strings.Join(strings.Split(text, ""), " "))
	return m
}

var ansiStyle = regexp.MustCompile("\x1b\\[[0-9;]*m")

func plain(m Model) string { return ansiStyle.ReplaceAllString(m.View().Content, "") }

// shown returns the screen without the styles and the empty space around it.
func shown(m Model) string {
	lines := strings.Split(plain(m), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// line returns the only line of the screen that contains the text.
func line(t *testing.T, m Model, part string) string {
	t.Helper()
	var found []string
	for l := range strings.SplitSeq(shown(m), "\n") {
		if strings.Contains(l, part) {
			found = append(found, strings.TrimSpace(l))
		}
	}
	if len(found) != 1 {
		t.Fatalf("%q is on %d lines, want 1:\n%s", part, len(found), shown(m))
	}
	return found[0]
}

func isQuit(cmd tea.Cmd) bool { return cmd != nil && cmd() == tea.Quit() }

// checkMatch compares the match on the screen with a new one from the seed and
// the rules, with the default settings.
func checkMatch(t *testing.T, m Model, seed int64, rules game.MatchOptions) {
	t.Helper()
	checkMatchLooks(t, m, seed, rules, play.HanziRenderer{}, &text.English)
}

func checkMatchLooks(
	t *testing.T, m Model, seed int64, rules game.MatchOptions,
	tiles play.Renderer, language *text.Texts,
) {
	t.Helper()
	s, ok := m.screen.(matchScreen)
	if !ok {
		t.Fatalf("no match is showing:\n%s", shown(m))
	}
	want, _ := play.NewWithMatch(tiles, game.NewMatchWithOptions(seed, rules)).
		WithLanguage(language).
		Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	if !reflect.DeepEqual(s.table, want) {
		t.Errorf("the match is not a new one with seed %d, %+v, %T, and the language %s",
			seed, rules, tiles, language.Code)
	}
	if m.Seed() != seed {
		t.Errorf("Seed() = %d, want %d", m.Seed(), seed)
	}
}

var defaultRules = game.MatchOptions{Akadora: true}

func inChinese(m Model) Model {
	m.settings.Language = text.TraditionalChinese.Code
	return m
}

func TestScreens(t *testing.T) {
	mainMenu := newMenu(t)
	newGame, _ := press(t, mainMenu, "enter")
	settings, _ := press(t, mainMenu, "down enter")
	savedMatch := menuWithSave(t, newSave(func(s *play.SavedMatch) {
		s.HandIndex, s.HandsPlayed, s.Honba = 5, 7, 1
		s.Scores = [4]int{20000, 31400, 24300, 24300}
	}))
	replace, _ := press(t, savedMatch, "down enter enter")
	longest := menuWithSave(t, longestSave())
	unusable := menuWithSave(t, play.SavedMatch{})
	for name, screen := range map[string]struct {
		m    Model
		want string
	}{
		"main menu": {mainMenu, `
                       麻雀  MAHJONG

                Continue
              ▸ New game
                Settings
                Quit

              ↑/↓ Move   Enter Select   Q Quit`},
		"saved match": {savedMatch, `
                       麻雀  MAHJONG

              ▸ Continue     South 2, 1 honba, 31400 points
                New game
                Settings
                Quit

              ↑/↓ Move   Enter Select   Q Quit`},
		"longest saved match": {longest, `
                       麻雀  MAHJONG

              ▸ Continue     South 4, 1000 honba, 100000 points
                New game
                Settings
                Quit

              ↑/↓ Move   Enter Select   Q Quit`},
		"unusable save": {unusable, `
                       麻雀  MAHJONG

                Continue     cannot be read
              ▸ New game
                Settings
                Quit

              ↑/↓ Move   Enter Select   Q Quit`},
		"question": {replace, `
                Replace the saved match?

              ▸ No
                Yes

              ↑/↓ Move   Enter Select   Esc Back`},
		"new game": {newGame, `
                New game

              ▸ Start
                Seed         random
                Length       ‹ Hanchan ›
                Red fives    ‹ On ›

              ↑/↓ Move   ←/→ Change   Enter Select   Esc Back`},
		"settings": {settings, `
                Settings

              ▸ Tiles        ‹ Chinese ›
                Language     ‹ English ›

              ↑/↓ Move   ←/→ Change   Esc Back`},
		"Chinese main menu": {inChinese(longest), `
                      麻雀  MAHJONG

              ▸ 繼續         南四局，1000 本場，100000 點
                新對局
                設定
                離開

              ↑/↓ 移動   Enter 確定   Q 離開`},
		"Chinese question": {inChinese(replace), `
                要取代已存的對局嗎？

              ▸ 否
                是

              ↑/↓ 移動   Enter 確定   Esc 返回`},
		"Chinese new game": {inChinese(newGame), `
                新對局

              ▸ 開始
                種子碼       隨機
                對局長度     ‹ 半莊 ›
                赤寶牌       ‹ 開 ›

              ↑/↓ 移動   ←/→ 變更   Enter 確定   Esc 返回`},
		"Chinese settings": {inChinese(settings), `
                設定

              ▸ 牌面         ‹ 中文 ›
                語言         ‹ 繁體中文 ›

              ↑/↓ 移動   ←/→ 變更   Esc 返回`},
	} {
		t.Run(name, func(t *testing.T) {
			if got, want := shown(screen.m), strings.TrimPrefix(screen.want, "\n"); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestCursorSkipsTheGreyRows(t *testing.T) {
	m := newMenu(t)
	for _, step := range []struct{ key, want string }{
		{"up", "▸ New game"}, // Continue is above
		{"down", "▸ Settings"},
		{"down", "▸ Quit"},
		{"down", "▸ Quit"},
		{"up", "▸ Settings"},
		{"up", "▸ New game"},
	} {
		m, _ = press(t, m, step.key)
		if got := line(t, m, "▸"); got != step.want {
			t.Errorf("after %s, %q is selected, want %q", step.key, got, step.want)
		}
	}
}

func TestQuit(t *testing.T) {
	for _, keys := range []string{"q", "down down enter"} {
		if _, cmd := press(t, newMenu(t), keys); !isQuit(cmd) {
			t.Errorf("%s does not end the program", keys)
		}
	}
}

func TestCtrlCQuitsOnEveryScreen(t *testing.T) {
	for name, keys := range map[string]string{
		"main menu": "", "new game": "enter", "seed": "enter down", "match": "enter enter",
		"settings": "down enter",
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := press(t, newMenu(t), keys)
			if _, cmd := press(t, m, "ctrl+c"); !isQuit(cmd) {
				t.Error("ctrl+c does not end the program")
			}
			m = send(t, m, tea.WindowSizeMsg{Width: 20, Height: 5})
			if _, cmd := press(t, m, "ctrl+c"); !isQuit(cmd) {
				t.Error("ctrl+c does not end the program in a small terminal")
			}
		})
	}
}

func TestStartUsesTheOptions(t *testing.T) {
	for keys, want := range map[string]struct {
		seed  int64
		rules game.MatchOptions
	}{
		"enter":                                     {randomTestSeed, defaultRules},
		"down down right up up enter":               {randomTestSeed, game.MatchOptions{Akadora: true, EastOnly: true}},
		"down down enter up up enter":               {randomTestSeed, game.MatchOptions{Akadora: true, EastOnly: true}},
		"down down right left up up enter":          {randomTestSeed, defaultRules},
		"down down down left up up up enter":        {randomTestSeed, game.MatchOptions{}},
		"down 2 7 3 up enter":                       {273, defaultRules},
		"down 2 7 3 enter enter":                    {273, defaultRules},
		"down - 4 down right down left k k k enter": {-4, game.MatchOptions{EastOnly: true}},
	} {
		t.Run(keys, func(t *testing.T) {
			m, _ := press(t, newMenu(t), "enter "+keys)
			checkMatch(t, m, want.seed, want.rules)
		})
	}
}

func TestSeedInput(t *testing.T) {
	for name, tt := range map[string]struct {
		typed string
		row   string // what the row shows
		seed  int64  // 0 when the match must not start
	}{
		"number":            {"273", "273", 273},
		"negative":          {"-273", "-273", -273},
		"zero":              {"0", "random", randomTestSeed},
		"zero in front":     {"007", "7", 7},
		"zeros inside":      {"1001", "1001", 1001},
		"other characters":  {"a1.x2-3+", "123", 123},
		"largest":           {"9223372036854775807", "9223372036854775807", math.MaxInt64},
		"smallest":          {"-9223372036854775808", "-9223372036854775808", math.MinInt64},
		"too large":         {"9223372036854775808", "9223372036854775808  not valid", 0},
		"too small":         {"-9223372036854775809", "-9223372036854775809  not valid", 0},
		"more digits":       {"123456789012345678901234", "12345678901234567890  not valid", 0},
		"more digits below": {"-123456789012345678901234", "-12345678901234567890  not valid", 0},
		"only the sign":     {"-", "-  not valid", 0},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := press(t, newMenu(t), "enter down")
			m = typeText(t, m, tt.typed)
			if got, want := line(t, m, text.English.Seed), "▸ Seed         "+tt.row; got != want {
				t.Errorf("the row is %q, want %q", got, want)
			}
			m, cmd := press(t, m, "up enter")
			if tt.seed != 0 {
				checkMatch(t, m, tt.seed, defaultRules)
				return
			}
			if _, ok := m.screen.(newGame); !ok || cmd != nil || m.Seed() != 0 {
				t.Error("the match starts")
			}
		})
	}
}

func TestBackspace(t *testing.T) {
	m, _ := press(t, newMenu(t), "enter down - 1 2 backspace")
	if got, want := line(t, m, text.English.Seed), "▸ Seed         -1"; got != want {
		t.Errorf("the row is %q, want %q", got, want)
	}
	m, _ = press(t, m, "up backspace down backspace backspace backspace")
	if got, want := line(t, m, text.English.Seed), "▸ Seed         random"; got != want {
		t.Errorf("the row is %q, want %q", got, want)
	}
}

func TestPasteASeed(t *testing.T) {
	for pasted, want := range map[string]string{
		"273":                  "1273",
		"\t273\n":              "1273",
		"9223372036854775807":  "19223372036854775807  not valid",
		"99999999999999999999": "1", // the seed would lose a digit
		"-5":                   "1",
		"2.5":                  "1",
		"1e5":                  "1",
		"":                     "1",
	} {
		t.Run(pasted, func(t *testing.T) {
			m, _ := press(t, newMenu(t), "enter down 1")
			m = send(t, m, tea.PasteMsg{Content: pasted})
			if got, want := line(t, m, text.English.Seed), "▸ Seed         "+want; got != want {
				t.Errorf("the row is %q, want %q", got, want)
			}
		})
	}
	m, _ := press(t, newMenu(t), "enter")
	m = send(t, m, tea.PasteMsg{Content: "273"})
	if got, want := line(t, m, text.English.Seed), "Seed         random"; got != want {
		t.Errorf("a paste on another row changes the seed row to %q", got)
	}
}

func TestEscGoesBackAndForgetsTheOptions(t *testing.T) {
	m, _ := press(t, newMenu(t), "enter down 5 down right esc")
	if got := line(t, m, "▸"); got != "▸ New game" {
		t.Fatalf("after esc, %q is selected", got)
	}
	m, _ = press(t, m, "enter enter")
	checkMatch(t, m, randomTestSeed, defaultRules)
}

func TestLeaveAMatchAndStartAnother(t *testing.T) {
	t.Parallel()
	started := newMenu(t)
	m, tick := press(t, started, "enter down 7 up enter")
	if tick == nil {
		t.Fatal("the first turn belongs to a bot, but Init of the match was not called")
	}
	m = leave(t, m)
	if got := line(t, m, "▸"); !strings.HasPrefix(got, "▸ Continue") {
		t.Fatalf("after the match, %q is selected", got)
	}

	// The tick of the first match is still on its way. It must not start a
	// second chain of ticks in the next match, even with the same seed.
	m, next := press(t, m, "down enter down 7 up enter down enter")
	updated, cmd := m.Update(tick())
	if cmd != nil {
		t.Error("the tick of the left match makes the next one faster")
	}
	checkMatch(t, updated.(Model), 7, defaultRules)
	if _, cmd = m.Update(next()); cmd == nil {
		t.Error("the bots of the next match stop after their own tick")
	}
	if started.Seed() != 7 {
		t.Errorf("Seed() of the first model = %d, want 7", started.Seed())
	}
}

func TestMatchFollowsTheTerminalSize(t *testing.T) {
	m, _ := press(t, newMenu(t), "enter enter")
	m = send(t, m, tea.WindowSizeMsg{Width: 120, Height: 36})
	checkMatch(t, m, randomTestSeed, defaultRules)
}

// TestMatchFollowsTheColorsOfTheTerminal covers the message before the match, which Bubble
// Tea sends only once, and a change during the match.
func TestMatchFollowsTheColorsOfTheTerminal(t *testing.T) {
	gray := tea.ColorProfileMsg{Profile: colorprofile.ASCII}
	color := regexp.MustCompile(`\x1b\[[0-9;]*[34]8;`)
	m, _ := press(t, send(t, newMenu(t), gray), "enter enter")
	if got := m.View().Content; color.MatchString(got) {
		t.Errorf("a terminal without colors gets %q", color.FindString(got))
	}
	m = send(t, m, tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	if got := m.View().Content; !color.MatchString(got) {
		t.Error("the table has no colors")
	}
}

// everyScreen returns a menu on each of its screens.
func everyScreen(t *testing.T) map[string]Model {
	t.Helper()
	screens := map[string]Model{"unusable save": menuWithSave(t, play.SavedMatch{})}
	for name, keys := range map[string]string{
		"main menu":    "",
		"new game":     "enter",
		"longest seed": "enter down - " + strings.Repeat("9 ", 20) + "down right",
		"match":        "enter enter",
		"ascii match":  "down enter right esc up enter enter",
		"settings":     "down enter",
	} {
		screens[name], _ = press(t, newMenu(t), keys)
	}
	for name, keys := range map[string]string{
		"longest saved match": "",
		"question":            "down enter enter",
		"continued":           "enter",
		"ascii continued":     "down down enter right esc up up enter",
	} {
		saved := longestSave()
		saved.Checksum = "1" // the play screen shows a message
		screens[name], _ = press(t, menuWithSave(t, saved), keys)
	}
	return screens
}

func TestSmallestTerminal(t *testing.T) {
	for name, m := range everyScreen(t) {
		t.Run(name, func(t *testing.T) {
			if w, h := lipgloss.Size(m.View().Content); w > 64 || h != 24 {
				t.Errorf("the screen is %dx%d, want at most 64x24:\n%s", w, h, plain(m))
			}
			for _, size := range []tea.WindowSizeMsg{{Width: 63, Height: 24}, {Width: 64, Height: 23}} {
				m = send(t, m, size)
				table, _ := play.NewWithMatch(play.HanziRenderer{}, game.NewMatch(1)).Update(size)
				if got, want := m.View().Content, table.View().Content; got != want {
					t.Errorf("at %v the menu says %q, the play screen %q", size, got, want)
				}
			}
			if !m.View().AltScreen {
				t.Error("the notice is not on the alternate screen")
			}
		})
	}
}

func TestKeysDoNothingBehindTheSizeNotice(t *testing.T) {
	for name, m := range everyScreen(t) {
		t.Run(name, func(t *testing.T) {
			before := plain(m)
			m = send(t, m, tea.WindowSizeMsg{Width: 64, Height: 23})
			for key := range strings.FieldsSeq("enter down 5 esc q") {
				var cmd tea.Cmd
				if m, cmd = press(t, m, key); cmd != nil {
					t.Errorf("%s does something", key)
				}
			}
			m = send(t, m, tea.PasteMsg{Content: "5"})
			m = send(t, m, tea.WindowSizeMsg{Width: 64, Height: 24})
			if got := plain(m); got != before {
				t.Errorf("got:\n%s\nwant the screen from before:\n%s", got, before)
			}
		})
	}
}

// TestScreensFitWithWideArrows runs the test above in a new process, because
// lipgloss reads the setting only when the program starts.
func TestScreensFitWithWideArrows(t *testing.T) {
	cmd := exec.CommandContext(
		t.Context(),
		os.Args[0],
		"-test.v",
		"-test.run=^TestSmallestTerminal$",
	)
	cmd.Env = append(os.Environ(), "RUNEWIDTH_EASTASIAN=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--- PASS: TestSmallestTerminal/new_game") {
		t.Error("the test did not run")
	}
}

func TestEveryScreenIsOnTheAlternateScreen(t *testing.T) {
	for name, m := range everyScreen(t) {
		if !m.View().AltScreen {
			t.Errorf("%s is not on the alternate screen", name)
		}
	}
}

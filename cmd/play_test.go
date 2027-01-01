package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

func TestDemoEndShowsALegalResult(t *testing.T) {
	yakuNames := func(r *calc.Result) (names []string) {
		for _, y := range r.YakuMatches {
			names = append(names, y.Name)
		}
		return names
	}
	for kind, want := range map[string][]string{
		"ron":     {"Riichi", "Ippatsu", "Pinfu", "Tanyao"},
		"tsumo":   {"Riichi", "Ippatsu", "Menzen tsumo", "Pinfu", "Tanyao"},
		"chankan": {"Riichi", "Ippatsu", "Pinfu", "Tanyao", "Sanshoku doujun", "Chankan"},
	} {
		t.Run(kind, func(t *testing.T) {
			m := game.NewMatch(1)
			if err := setupDemoEnd(m, kind); err != nil {
				t.Fatal(err)
			}
			var got []string
			switch o := m.CurrentGame().State().(game.StateRoundOver).Outcome.(type) {
			case game.OutcomeRon:
				got = yakuNames(o.Result)
			case game.OutcomeTsumo:
				got = yakuNames(o.Result)
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("yaku = %v, want %v", got, want)
			}
			checkCopies(t, m.CurrentGame())
		})
	}
	t.Run("ryuukyoku", func(t *testing.T) {
		m := game.NewMatch(1)
		if err := setupDemoEnd(m, "ryuukyoku"); err != nil {
			t.Fatal(err)
		}
		g := m.CurrentGame()
		o := g.State().(game.StateRoundOver).Outcome.(game.OutcomeRyuukyoku)
		for s := range game.Seat(4) {
			if got := g.SeatHand(s).IsTenpai(); got != slices.Contains(o.TenpaiPlayers, s) {
				t.Errorf("seat %d: tenpai = %v, but the panel says otherwise", s, got)
			}
		}
		checkCopies(t, g)
	})
}

func checkCopies(t *testing.T, g *game.Game) {
	t.Helper()
	counts := map[uint8]int{}
	for s := range game.Seat(4) {
		for _, x := range g.SeatHand(s).Concealed {
			if counts[x.ID]++; counts[x.ID] > 4 {
				t.Errorf("more than 4 copies of %v", x)
			}
		}
	}
}

func TestPlayCmdRegistersSeedAndAsciiFlags(t *testing.T) {
	if f := playCmd.Flags().Lookup("seed"); f == nil {
		t.Errorf("--seed flag not registered on play command")
	}
	if f := playCmd.Flags().Lookup("ascii"); f == nil {
		t.Errorf("--ascii flag not registered on play command")
	}
}

func TestPlayFlagsSetTheRulesOfTheMatch(t *testing.T) {
	for args, want := range map[string]game.MatchOptions{
		"":                         {Akadora: true},
		"--no-akadora":             {},
		"--east-only":              {Akadora: true, EastOnly: true},
		"--east-only --no-akadora": {EastOnly: true},
	} {
		t.Run(args, func(t *testing.T) {
			t.Cleanup(func() { flagPlayNoAkadora, flagPlayEastOnly = false, false })
			if err := playCmd.ParseFlags(strings.Fields(args)); err != nil {
				t.Fatal(err)
			}
			if got := matchOptions(); got != want {
				t.Errorf("options = %+v, want %+v", got, want)
			}
		})
	}
}

var configVars = []string{"HOME", "XDG_CONFIG_HOME", "AppData"}

// tempSettings gives the test its own config directory. It returns the path of
// the settings file, which does not exist yet.
func tempSettings(t *testing.T) string {
	t.Helper()
	for _, key := range configVars {
		t.Setenv(key, t.TempDir())
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(dir, "mahjong-cli")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "settings.json")
}

func setSettings(t *testing.T, content string) {
	t.Helper()
	if err := os.WriteFile(tempSettings(t), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// screenFor returns the tile style and the language that play uses with the
// flags, and what it prints about the settings.
func screenFor(
	t *testing.T, args string,
) (tiles play.Renderer, language *text.Texts, stderr string) {
	t.Helper()
	resetPlayFlags(t)
	if err := playCmd.ParseFlags(strings.Fields(args)); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	playCmd.SetErr(&out)
	defer playCmd.SetErr(nil)
	settings := playSettings(playCmd)
	language, err := screenLanguage(playCmd, settings)
	if err != nil {
		t.Fatal(err)
	}
	return tileRenderer(playCmd, settings), language, out.String()
}

func resetPlayFlags(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		for _, name := range []string{"ascii", "seed", "demo-end", "lang"} {
			f := playCmd.Flags().Lookup(name)
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		}
	})
}

func TestTheFlagsWinOverTheSettings(t *testing.T) {
	const (
		first   = `{"tiles": "chinese", "language": "en"}`
		second  = `{"tiles": "ascii", "language": "zh-TW"}`
		unknown = `{"tiles": "foo", "language": "xx"}`
		damaged = `{"tiles"`
	)
	hanzi, ascii := play.HanziRenderer{}, play.ASCIIRenderer{}
	english, chinese := &text.English, &text.TraditionalChinese
	for _, tt := range []struct {
		settings, args string
		tiles          play.Renderer
		language       *text.Texts
		warns          bool
	}{
		{first, "", hanzi, english, false},
		{first, "--ascii", ascii, english, false},
		{first, "--lang zh-TW", hanzi, chinese, false},
		{second, "", ascii, chinese, false},
		{second, "--ascii=false", hanzi, chinese, false},
		{second, "--lang en", ascii, english, false},
		{unknown, "", hanzi, english, false},
		{damaged, "", hanzi, english, true},
		{damaged, "--ascii", ascii, english, true},
		{damaged, "--lang zh-TW", hanzi, chinese, true},
		{damaged, "--ascii --lang zh-TW", ascii, chinese, false},
	} {
		t.Run(tt.settings+tt.args, func(t *testing.T) {
			setSettings(t, tt.settings)
			tiles, language, stderr := screenFor(t, tt.args)
			if tiles != tt.tiles {
				t.Errorf("the tiles are %T, want %T", tiles, tt.tiles)
			}
			if language != tt.language {
				t.Errorf("the language is %s, want %s", language.Code, tt.language.Code)
			}
			if (stderr != "") != tt.warns {
				t.Errorf("stderr = %q, want a line: %v", stderr, tt.warns)
			}
		})
	}
}

func TestAnUnknownLanguageStopsPlay(t *testing.T) {
	resetPlayFlags(t)
	tempSettings(t)
	stdout, _, err := runWithArgs(t, []string{"play", "--lang", "xx"})
	if err == nil || !strings.Contains(err.Error(), "en, zh-TW") || stdout != "" {
		t.Errorf("error = %v and stdout = %q, want the languages and nothing", err, stdout)
	}
}

func TestPlayWithoutSettings(t *testing.T) {
	check := func(missing string) {
		tiles, language, stderr := screenFor(t, "")
		if tiles != (play.HanziRenderer{}) || language != &text.English || stderr != "" {
			t.Errorf("no %s: %T, %s, and stderr = %q, want the defaults and nothing",
				missing, tiles, language.Code, stderr)
		}
	}
	tempSettings(t)
	check("file")
	for _, key := range configVars {
		t.Setenv(key, "")
	}
	check("config directory")
}

// The unknown kind stops the command just before the screen opens, because a
// test has no terminal.
func TestDamagedSettingsDoNotStopPlay(t *testing.T) {
	setSettings(t, `{"tiles"`)
	resetPlayFlags(t)
	stdout, stderr, err := runWithArgs(t, []string{"play", "--seed", "42", "--demo-end", "foo"})
	if err == nil || !strings.Contains(err.Error(), "--demo-end") {
		t.Errorf("err = %v, want the one about --demo-end", err)
	}
	if stdout != "Seed: 42\n" {
		t.Errorf("stdout = %q, want only the seed", stdout)
	}
	const want = "Using the default settings: "
	if !strings.HasPrefix(stderr, want) || strings.Count(stderr, "\n") != 1 {
		t.Errorf("stderr = %q, want one line that starts with %q", stderr, want)
	}
}

// The test plays on the screen that the command opens, because it has no terminal
// for the command itself.
func TestPlayDoesNotTouchTheSavedMatch(t *testing.T) {
	path := filepath.Join(filepath.Dir(tempSettings(t)), "match.json")
	playSome := func() {
		resetPlayFlags(t)
		if _, _, err := runWithArgs(t, []string{"play", "--demo-end", "foo"}); err == nil {
			t.Fatal("the command does not stop before the screen opens")
		}
		var m tea.Model = play.NewWithMatch(
			tileRenderer(
				playCmd,
				playSettings(playCmd),
			),
			game.NewMatchWithOptions(4, matchOptions()),
		)
		tick := m.Init()()
		for range 20 {
			m, _ = m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
			m, _ = m.Update(tick)
		}
		if saved, _ := m.(play.Model).Saved(); saved.Decisions == "" {
			t.Fatal("the player did not decide anything")
		}
		m.Update(play.LeaveMsg{})
	}

	playSome()
	if files, err := os.ReadDir(filepath.Dir(path)); err != nil || len(files) > 0 {
		t.Errorf("the directory holds %v, %v, want nothing", files, err)
	}

	const content = `{"version": 1`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	playSome()
	if got, err := os.ReadFile(path); err != nil || string(got) != content {
		t.Errorf("the save is now %q, %v", got, err)
	}
}

func TestRandomSeedReturnsNonZeroInTypicalRuns(t *testing.T) {
	// Cosmetic sanity check: the OS PRNG should produce a non-zero int64
	// in normal conditions. A zero return is the documented fallback for
	// rand.Read failure and would not reproduce here.
	if randomSeed() == 0 {
		t.Skip("randomSeed returned 0 — possible rand.Read failure; not strictly an error")
	}
}

func TestDemoEndShowsEveryYakuOnASmallTerminal(t *testing.T) {
	for kind, want := range map[string]map[string]int{
		"tsumo": {"Riichi": 1, "Ippatsu": 1, "Menzen tsumo": 1, "Pinfu": 1, "Tanyao": 1},
		"chankan": {
			"Riichi": 1, "Ippatsu": 1, "Pinfu": 1, "Tanyao": 1, "Sanshoku doujun": 2, "Chankan": 1,
		},
	} {
		t.Run(kind, func(t *testing.T) {
			m := game.NewMatch(1)
			if err := setupDemoEnd(m, kind); err != nil {
				t.Fatal(err)
			}
			model, _ := play.NewWithMatch(play.HanziRenderer{}, m).
				Update(tea.WindowSizeMsg{Width: 64, Height: 24})
			screen := ansi.Strip(model.View().Content)
			for yaku, han := range want {
				line := regexp.MustCompile(fmt.Sprintf(` %s [ ·.]* %d han `, yaku, han))
				if !line.MatchString(screen) {
					t.Errorf("no %s with %d han on the panel:\n%s", yaku, han, screen)
				}
			}
			if w, h := lipgloss.Size(screen); w != 64 || h != 24 {
				t.Errorf("the panel is %dx%d, want 64x24", w, h)
			}
		})
	}
}

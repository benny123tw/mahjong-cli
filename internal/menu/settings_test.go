package menu

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

const (
	rowChinese = "▌ Tiles ‹ Chinese ›"
	rowASCII   = "▌ Tiles ‹ ASCII ›"

	rowLanguageEnglish = "▌ Language ‹ English ›"
	rowLanguageChinese = "▌ 語言 ‹ 繁體中文 ›"
)

// settingsJSON is the file after a change.
func settingsJSON(tiles, language string) string {
	return fmt.Sprintf("{\n  \"tiles\": %q,\n  \"language\": %q\n}", tiles, language)
}

// writeSettings returns a directory with this settings file, and its path.
func writeSettings(t *testing.T, content string) (dir, path string) {
	t.Helper()
	dir = t.TempDir()
	path = filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func checkFile(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("the file holds %q, %v, want %q", got, err, want)
	}
}

func checkRow(t *testing.T, m Model, want string) {
	t.Helper()
	if got := line(t, m, "▌"); got != want {
		t.Errorf("the selected row is %q, want %q", got, want)
	}
}

func TestEveryKeyChangesTheTiles(t *testing.T) {
	for _, key := range []string{"left", "right", "h", "l", "enter"} {
		m, _ := press(t, newMenu(t), "down enter "+key)
		checkRow(t, m, rowASCII)
		m, _ = press(t, m, key)
		checkRow(t, m, rowChinese)
	}
}

func TestTheNextMatchUsesTheTiles(t *testing.T) {
	m, _ := press(t, newMenu(t), "down enter right esc up enter enter")
	checkMatchLooks(t, m, randomTestSeed, defaultRules, play.ASCIIRenderer{}, &text.English)

	m, _ = press(t, leave(t, m), "down down enter right esc up enter enter down enter")
	checkMatchLooks(t, m, randomTestSeed, defaultRules, play.HanziRenderer{}, &text.English)
}

func TestTheTilesAreKeptAfterARestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	path := filepath.Join(dir, "settings.json")

	m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the menu writes a file before the player changes something: %v", err)
	}
	press(t, m, "right")
	checkFile(t, path, settingsJSON("ascii", "en"))

	m, _ = press(t, newMenuWith(t, store.New(dir)), "down enter")
	checkRow(t, m, rowASCII)
	press(t, m, "right")
	checkFile(t, path, settingsJSON("chinese", "en"))
}

func TestSettingsFiles(t *testing.T) {
	hanzi, ascii := play.HanziRenderer{}, play.ASCIIRenderer{}
	english, chinese := &text.English, &text.TraditionalChinese
	for name, tt := range map[string]struct {
		content  string
		tiles    play.Renderer
		language *text.Texts
		damaged  bool
	}{
		"chinese tiles":      {`{"tiles": "chinese"}`, hanzi, english, false},
		"ascii":              {`{"tiles": "ascii"}`, ascii, english, false},
		"no settings":        {`{}`, hanzi, english, false},
		"unknown tiles":      {`{"tiles": "foo", "language": "zh-TW"}`, hanzi, chinese, false},
		"tiles are a number": {`{"tiles": 1, "language": "zh-TW"}`, hanzi, english, true},
		"english":            {`{"language": "en"}`, hanzi, english, false},
		"chinese":            {`{"language": "zh-TW"}`, hanzi, chinese, false},
		"unknown language":   {`{"tiles": "ascii", "language": "xx"}`, ascii, english, false},
		"empty language":     {`{"language": ""}`, hanzi, english, false},
		"cut off":            {`{"tiles": "ascii"`, hanzi, english, true},
		"empty":              {"", hanzi, english, true},
	} {
		t.Run(name, func(t *testing.T) {
			dir, path := writeSettings(t, tt.content)
			settings, err := LoadSettings(store.New(dir))
			if (err != nil) != tt.damaged {
				t.Errorf("error = %v, want one: %v", err, tt.damaged)
			}
			if got := settings.Renderer(); got != tt.tiles {
				t.Errorf("the tiles are %T, want %T", got, tt.tiles)
			}
			if got := settings.Texts(); got != tt.language {
				t.Errorf("the language is %s, want %s", got.Code, tt.language.Code)
			}

			// Looking at the settings changes nothing.
			m, _ := press(
				t,
				newMenuWith(t, store.New(dir)),
				"down enter down up esc up enter enter",
			)
			checkMatchLooks(t, m, randomTestSeed, defaultRules, tt.tiles, tt.language)
			checkFile(t, path, tt.content)
		})
	}
}

func TestEveryKeyChangesTheLanguage(t *testing.T) {
	for _, key := range []string{"left", "right", "h", "l", "enter"} {
		m, _ := press(t, newMenu(t), "down enter down")
		checkRow(t, m, rowLanguageEnglish)
		m, _ = press(t, m, key)
		checkRow(t, m, rowLanguageChinese)
		m, _ = press(t, m, key)
		checkRow(t, m, rowLanguageEnglish)
	}
}

func TestTheLanguageIsKeptAfterARestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	path := filepath.Join(dir, "settings.json")
	press(t, newMenuWith(t, store.New(dir)), "down enter down right")
	checkFile(t, path, settingsJSON("chinese", "zh-TW"))

	m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter down")
	checkRow(t, m, rowLanguageChinese)
	press(t, m, "right")
	checkFile(t, path, settingsJSON("chinese", "en"))
}

func TestAChangeKeepsTheOtherSettingAsItIsInTheFile(t *testing.T) {
	for _, tt := range []struct{ content, keys, want string }{
		{`{"tiles": "foo", "language": "en"}`, "down right", settingsJSON("foo", "zh-TW")},
		{`{"tiles": "ascii", "language": "xx"}`, "right", settingsJSON("chinese", "xx")},
		{`{"tiles": "ascii", "language": "xx"}`, "down right", settingsJSON("ascii", "zh-TW")},
	} {
		dir, path := writeSettings(t, tt.content)
		press(t, newMenuWith(t, store.New(dir)), "down enter "+tt.keys)
		checkFile(t, path, tt.want)
	}
}

func TestTheNextMatchUsesTheLanguage(t *testing.T) {
	m, _ := press(t, newMenu(t), "down enter down right esc up enter enter")
	checkMatchLooks(t, m, randomTestSeed, defaultRules,
		play.HanziRenderer{}, &text.TraditionalChinese)
}

// A saved match must not depend on the language.
func TestContinueInAnotherLanguage(t *testing.T) {
	for _, languages := range [][2]*text.Texts{
		{&text.English, &text.TraditionalChinese},
		{&text.TraditionalChinese, &text.English},
	} {
		first, second := languages[0], languages[1]
		t.Run(first.Code, func(t *testing.T) {
			dir, _ := writeSettings(t, settingsJSON("chinese", first.Code))
			m, cmd := press(t, newMenuWith(t, store.New(dir)), "enter enter")
			for range 4 {
				m = moveBots(t, m, cmd)
				m, cmd = decide(t, m)
			}
			m = moveBots(t, m, cmd)
			saved := m.saved
			if saved.Decisions == "" {
				t.Fatal("the player did not decide anything")
			}

			m, _ = press(t, newMenuWith(t, store.New(dir)), "down down enter down right esc up up")
			if got := line(t, m, "▌"); !strings.Contains(got, second.Continue) {
				t.Fatalf("%q is selected, want %s", got, second.Continue)
			}
			m, _ = press(t, m, "enter")
			if strings.Contains(shown(m), second.CannotRestore) {
				t.Errorf("the match went back to the start of the hand:\n%s", shown(m))
			}
			line(t, m, second.KeyYaku)
			got, _ := m.screen.(matchScreen).table.Saved()
			if got != saved {
				t.Errorf("the match is %+v, want %+v", got, saved)
			}
		})
	}
}

func TestTheNoteIsInTheNewLanguage(t *testing.T) {
	m, _ := press(t, newMenuWith(t, store.Store{}), "down enter down right")
	line(t, m, text.TraditionalChinese.NotSaved)
}

func TestAChangeReplacesAFileThatDoesNotCount(t *testing.T) {
	for _, content := range []string{`{"tiles": "foo"}`, `{"tiles"`} {
		dir, path := writeSettings(t, content)
		m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter")
		checkRow(t, m, rowChinese)
		m, _ = press(t, m, "right")
		checkRow(t, m, rowASCII)
		checkFile(t, path, settingsJSON("ascii", "en"))
	}
}

func TestFailedWrite(t *testing.T) {
	needBlocks(t)
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	for name, files := range map[string]store.Store{
		"no config directory":      {},
		"no directory at the path": store.New(dir),
	} {
		t.Run(name, func(t *testing.T) {
			before, _ := press(t, newMenuWith(t, files), "down enter")
			if files != (store.Store{}) {
				block(t, dir)
			}
			m, _ := press(t, before, "right")
			lines := strings.Split(belowTheName(t, before), "\n")
			lines[3] = strings.Replace(lines[3], "‹ Chinese ›", "  ‹ ASCII ›", 1)
			lines[8] = "          Not saved. The change is lost when you quit."
			want := strings.Join(lines, "\n")
			if got := belowTheName(t, m); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if w, h := lipgloss.Size(m.View().Content); w > 64 || h != 24 {
				t.Errorf("the screen is %dx%d, want at most 64x24", w, h)
			}
			linesAbove := func(m Model) int {
				above, _, _ := strings.Cut(plain(m), text.English.Settings)
				return strings.Count(above, "\n")
			}
			if got, want := linesAbove(m), linesAbove(before); got != want {
				t.Errorf("the note moves the title from line %d to %d", want, got)
			}

			m, _ = press(t, m, "esc")
			if strings.Contains(shown(m), text.English.NotSaved) {
				t.Error("the note stays after the next key")
			}
			m, _ = press(t, m, "up enter enter")
			checkMatchLooks(t, m, randomTestSeed, defaultRules, play.ASCIIRenderer{}, &text.English)
		})
	}
}

func TestTheNoteGoesWhenAWriteWorksAgain(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	if err := os.WriteFile(dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter right right")
	line(t, m, text.English.NotSaved)
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	m, _ = press(t, m, "right")
	if strings.Contains(shown(m), text.English.NotSaved) {
		t.Error("the note is still there")
	}
	checkFile(t, filepath.Join(dir, "settings.json"), settingsJSON("ascii", "en"))
}

func TestEscSelectsSettings(t *testing.T) {
	m, _ := press(t, newMenu(t), "down enter esc")
	if got := line(t, m, "▌"); got != "▌ Settings" {
		t.Errorf("after esc, %q is selected", got)
	}
}

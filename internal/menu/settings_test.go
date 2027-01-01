package menu

import (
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
	rowChinese = "▸ Tiles        ‹ Chinese ›"
	rowASCII   = "▸ Tiles        ‹ ASCII ›"
)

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
	if got := line(t, m, text.English.Tiles); got != want {
		t.Errorf("the row is %q, want %q", got, want)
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
	checkMatchTiles(t, m, randomTestSeed, defaultRules, play.ASCIIRenderer{})

	m, _ = press(t, leave(t, m), "down down enter right esc up enter enter down enter")
	checkMatchTiles(t, m, randomTestSeed, defaultRules, play.HanziRenderer{})
}

func TestTheTilesAreKeptAfterARestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	path := filepath.Join(dir, "settings.json")

	m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the menu writes a file before the player changes something: %v", err)
	}
	press(t, m, "right")
	checkFile(t, path, "{\n  \"tiles\": \"ascii\"\n}")

	m, _ = press(t, newMenuWith(t, store.New(dir)), "down enter")
	checkRow(t, m, rowASCII)
	press(t, m, "right")
	checkFile(t, path, "{\n  \"tiles\": \"chinese\"\n}")
}

func TestSettingsFiles(t *testing.T) {
	for name, tt := range map[string]struct {
		content string
		tiles   play.Renderer
		damaged bool
	}{
		"chinese":            {`{"tiles": "chinese"}`, play.HanziRenderer{}, false},
		"ascii":              {`{"tiles": "ascii"}`, play.ASCIIRenderer{}, false},
		"no tiles":           {`{"language": "en"}`, play.HanziRenderer{}, false},
		"unknown tiles":      {`{"tiles": "foo"}`, play.HanziRenderer{}, false},
		"tiles are a number": {`{"tiles": 1}`, play.HanziRenderer{}, true},
		"cut off":            {`{"tiles": "ascii"`, play.HanziRenderer{}, true},
		"empty":              {"", play.HanziRenderer{}, true},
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

			// Looking at the settings changes nothing.
			m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter esc up enter enter")
			checkMatchTiles(t, m, randomTestSeed, defaultRules, tt.tiles)
			checkFile(t, path, tt.content)
		})
	}
}

func TestAChangeReplacesAFileThatDoesNotCount(t *testing.T) {
	for _, content := range []string{`{"tiles": "foo"}`, `{"tiles"`} {
		dir, path := writeSettings(t, content)
		m, _ := press(t, newMenuWith(t, store.New(dir)), "down enter")
		checkRow(t, m, rowChinese)
		m, _ = press(t, m, "right")
		checkRow(t, m, rowASCII)
		checkFile(t, path, "{\n  \"tiles\": \"ascii\"\n}")
	}
}

func TestFailedWrite(t *testing.T) {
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
			want := strings.Replace(shown(before), text.English.Chinese, text.English.ASCII, 1) +
				"\n\n              Not saved. The change is lost when you quit."
			if got := shown(m); got != want {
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
			checkMatchTiles(t, m, randomTestSeed, defaultRules, play.ASCIIRenderer{})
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
	checkFile(t, filepath.Join(dir, "settings.json"), "{\n  \"tiles\": \"ascii\"\n}")
}

func TestEscSelectsSettings(t *testing.T) {
	m, _ := press(t, newMenu(t), "down enter esc")
	if got := line(t, m, "▸"); got != "▸ Settings" {
		t.Errorf("after esc, %q is selected", got)
	}
}

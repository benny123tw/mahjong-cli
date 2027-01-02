package menu

import (
	"errors"
	"io/fs"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

const (
	tilesChinese = "chinese"
	tilesASCII   = "ascii"
)

const (
	settingsTiles = iota
	settingsLanguage
)

// Settings is what the settings file holds.
type Settings struct {
	// Tiles is the tile style. A style that this version does not know is drawn
	// as Chinese characters. It stays in the file until the player changes it.
	Tiles string `json:"tiles"`

	// Language is the code of a language. A code that this version does not know
	// is shown as English, and stays in the file like an unknown tile style.
	Language string `json:"language"`
}

// LoadSettings reads the settings. They are the defaults when there is no file,
// and also after an error.
func LoadSettings(files store.Store) (Settings, error) {
	s := Settings{Tiles: tilesChinese, Language: text.English.Code}
	err := files.LoadSettings(&s)
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return s, err
}

// Renderer returns the renderer for the tile style.
func (s Settings) Renderer() play.Renderer {
	if s.Tiles == tilesASCII {
		return play.ASCIIRenderer{}
	}
	return play.HanziRenderer{}
}

// Texts returns all texts of the screens in the language.
func (s Settings) Texts() *text.Texts {
	if language := text.ByCode(s.Language); language != nil {
		return language
	}
	return &text.English
}

// settingsScreen changes the settings of the Model.
type settingsScreen struct{ cursor int }

func (s settingsScreen) rows(m Model) []row {
	t := m.texts()
	tiles := t.Chinese
	if m.settings.Tiles == tilesASCII {
		tiles = t.ASCII
	}
	return []row{
		settingsTiles:    {label: t.Tiles, value: choice(tiles)},
		settingsLanguage: {label: t.Language, value: choice(t.Name)},
	}
}

func (s settingsScreen) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	key, ok := pressedKey(msg)
	if !ok {
		return s, nil
	}
	s.cursor = moveCursor(s.rows(*m), s.cursor, key)
	switch key {
	case "esc":
		return mainMenu{cursor: mainSettings}, nil
	case "enter", "left", "h", "right", "l":
		m.settings = s.change(m.settings)
		// Not in a tea.Cmd, because two of them can run in the wrong order.
		if err := m.files.SaveSettings(m.settings); err != nil {
			m.note = m.texts().NotSaved
		}
	}
	return s, nil
}

// change gives the selected setting its next value. Every setting has two values,
// so both directions do the same.
func (s settingsScreen) change(settings Settings) Settings {
	switch s.cursor {
	case settingsTiles:
		if settings.Tiles == tilesASCII {
			settings.Tiles = tilesChinese
		} else {
			settings.Tiles = tilesASCII
		}
	case settingsLanguage:
		i := slices.Index(text.Languages, settings.Texts())
		settings.Language = text.Languages[(i+1)%len(text.Languages)].Code
	}
	return settings
}

func (s settingsScreen) selectRow(row int) screen {
	s.cursor = row
	return s
}

func (s settingsScreen) page(m Model) page {
	return page{
		heading: m.texts().Settings, rows: s.rows(m), cursor: s.cursor,
		keys: []paint.Key{m.moveKey(), m.changeKey(), m.backKey()},
	}
}

func (s settingsScreen) view(m Model) string { return m.draw(s.page(m)).String() }

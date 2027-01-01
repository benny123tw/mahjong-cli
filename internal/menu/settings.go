package menu

import (
	"errors"
	"io/fs"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
)

const (
	tilesChinese = "chinese"
	tilesASCII   = "ascii"
)

// Settings is what the settings file holds.
type Settings struct {
	// Tiles is the tile style. A style that this version does not know is drawn
	// as Chinese characters. It stays in the file until the player changes it.
	Tiles string `json:"tiles"`
}

// LoadSettings reads the settings. They are the defaults when there is no file,
// and also after an error.
func LoadSettings(files store.Store) (Settings, error) {
	s := Settings{Tiles: tilesChinese}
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

// settingsScreen changes the settings of the Model.
type settingsScreen struct{}

func (s settingsScreen) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch press.String() {
	case "esc":
		return mainMenu{cursor: mainSettings}, nil
	case "enter", "left", "h", "right", "l":
		if m.settings.Tiles == tilesASCII {
			m.settings.Tiles = tilesChinese
		} else {
			m.settings.Tiles = tilesASCII
		}
		// Not in a tea.Cmd, because two of them can run in the wrong order.
		if err := m.files.SaveSettings(m.settings); err != nil {
			m.note = m.texts().NotSaved
		}
	}
	return s, nil
}

func (s settingsScreen) view(m Model) string {
	tiles := m.texts().Chinese
	if m.settings.Tiles == tilesASCII {
		tiles = m.texts().ASCII
	}
	rows := []row{{label: m.texts().Tiles, value: choice(tiles)}}
	return m.page(indent+m.texts().Settings, rows, 0, m.texts().SettingsKeys)
}

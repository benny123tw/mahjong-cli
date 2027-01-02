package menu

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/play"
)

const (
	mainContinue = iota
	mainNewGame
	mainSettings
	mainQuit
)

type mainMenu struct{ cursor int }

// openMainMenu selects the saved match, if there is one.
func openMainMenu(m Model) mainMenu {
	if m.saved == (play.SavedMatch{}) {
		return mainMenu{cursor: mainNewGame}
	}
	return mainMenu{cursor: mainContinue}
}

func (s mainMenu) rows(m Model) []row {
	t := m.texts()
	saved := row{label: t.Continue, value: t.NoSave, off: true}
	switch {
	case m.unusable:
		saved.value = t.CannotRead
	case m.saved != play.SavedMatch{}:
		saved.off = false
		saved.value = fmt.Sprintf(
			t.SavedMatch, t.Hands[m.saved.HandIndex], m.saved.Honba, m.saved.Points(),
		)
	}
	return []row{
		mainContinue: saved,
		mainNewGame:  {label: t.NewGame},
		mainSettings: {label: t.Settings},
		mainQuit:     {label: t.KeyQuit},
	}
}

func (s mainMenu) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	key, ok := pressedKey(msg)
	if !ok {
		return s, nil
	}
	s.cursor = moveCursor(s.rows(*m), s.cursor, key)
	switch key {
	case "q":
		return s, tea.Quit
	case "enter":
		switch s.cursor {
		case mainContinue:
			return m.continueMatch()
		case mainNewGame:
			return openNewGame(), nil
		case mainSettings:
			return settingsScreen{}, nil
		case mainQuit:
			return s, tea.Quit
		}
	}
	return s, nil
}

func (s mainMenu) selectRow(row int) screen {
	s.cursor = row
	return s
}

func (s mainMenu) page(m Model) page {
	return page{
		rows: s.rows(m), cursor: s.cursor,
		keys: []paint.Key{
			m.moveKey(), m.confirmKey(), {Name: "Q", Label: m.texts().KeyQuit},
		},
	}
}

func (s mainMenu) view(m Model) string { return m.draw(s.page(m)).String() }

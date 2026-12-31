package menu

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
	saved := row{label: textContinue, off: true}
	switch {
	case m.unusable:
		saved.value = textCannotRead
	case m.saved != play.SavedMatch{}:
		saved.off = false
		saved.value = fmt.Sprintf(
			textSavedMatch, m.saved.HandLabel(), m.saved.Honba, m.saved.Points(),
		)
	}
	return []row{
		mainContinue: saved,
		mainNewGame:  {label: textNewGame},
		mainSettings: {label: textSettings},
		mainQuit:     {label: textQuit},
	}
}

func (s mainMenu) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	key := press.String()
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

func (s mainMenu) view(m Model) string {
	title := lipgloss.PlaceHorizontal(lipgloss.Width(textMainKeys), lipgloss.Center, textTitle)
	return m.page(title, s.rows(m), s.cursor, textMainKeys)
}

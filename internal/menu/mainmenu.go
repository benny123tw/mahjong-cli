package menu

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	mainContinue = iota
	mainNewGame
	mainSettings
	mainQuit
)

type mainMenu struct{ cursor int }

func newMainMenu() mainMenu { return mainMenu{cursor: mainNewGame} }

func (s mainMenu) rows() []row {
	return []row{
		mainContinue: {label: textContinue, off: true},
		mainNewGame:  {label: textNewGame},
		mainSettings: {label: textSettings},
		mainQuit:     {label: textQuit},
	}
}

func (s mainMenu) update(_ *Model, msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	key := press.String()
	s.cursor = moveCursor(s.rows(), s.cursor, key)
	switch key {
	case "q":
		return s, tea.Quit
	case "enter":
		switch s.cursor {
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
	return m.page(title, s.rows(), s.cursor, textMainKeys)
}

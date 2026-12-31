package menu

import tea "charm.land/bubbletea/v2"

const (
	replaceNo = iota
	replaceYes
)

// replaceSave asks before a new match takes the place of the saved one.
type replaceSave struct {
	cursor  int
	options newGame
	seed    int64
}

func (s replaceSave) rows() []row {
	return []row{replaceNo: {label: textNo}, replaceYes: {label: textYes}}
}

func (s replaceSave) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	key := press.String()
	s.cursor = moveCursor(s.rows(), s.cursor, key)
	switch {
	case key == "enter" && s.cursor == replaceYes:
		return m.startMatch(s.seed, s.options.rules)
	case key == "enter", key == "esc":
		return s.options, nil
	}
	return s, nil
}

func (s replaceSave) view(m Model) string {
	return m.page(indent+textReplace, s.rows(), s.cursor, textReplaceKeys)
}

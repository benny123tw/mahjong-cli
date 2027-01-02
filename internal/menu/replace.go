package menu

import (
	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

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

func (s replaceSave) rows(t *text.Texts) []row {
	return []row{replaceNo: {label: t.No}, replaceYes: {label: t.Yes}}
}

func (s replaceSave) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	key, ok := pressedKey(msg)
	if !ok {
		return s, nil
	}
	s.cursor = moveCursor(s.rows(m.texts()), s.cursor, key)
	switch {
	case key == "enter" && s.cursor == replaceYes:
		return m.startMatch(s.seed, s.options.rules)
	case key == "enter", key == "esc":
		return s.options, nil
	}
	return s, nil
}

func (s replaceSave) selectRow(row int) screen {
	s.cursor = row
	return s
}

func (s replaceSave) page(m Model) page {
	return page{
		heading: m.texts().Replace, rows: s.rows(m.texts()), cursor: s.cursor,
		keys: []paint.Key{m.moveKey(), m.confirmKey(), m.backKey()},
	}
}

func (s replaceSave) view(m Model) string { return m.draw(s.page(m)).String() }

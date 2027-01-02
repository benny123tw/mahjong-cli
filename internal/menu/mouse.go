package menu

import (
	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/paint"
)

// clickedRow is a click on a row of a page.
type clickedRow int

// click does what the part of the page under the mouse stands for. A button is the same as
// its key. A click on a row selects it and presses Enter, but a value that the player types
// is only selected.
func (m Model) click(s pageScreen, mouse tea.Mouse) (tea.Model, tea.Cmd) {
	if mouse.Button != tea.MouseLeft {
		return m, nil
	}
	p := s.page(m)
	hit := m.draw(p).TargetAt(mouse.X, mouse.Y)
	if hit == nil {
		return m, nil
	}
	m.note = ""
	m.clicks.Start()
	if row, ok := hit.(clickedRow); ok {
		m.screen = s.selectRow(int(row))
		if p.rows[row].typed {
			return m, nil
		}
		hit = paint.Press("enter")
	}
	var cmd tea.Cmd
	m.screen, cmd = m.screen.update(&m, hit)
	return m, cmd
}

// pressedKey returns the key of a key press, or of a click on a button. The wheel stands for
// the arrow keys.
func pressedKey(msg tea.Msg) (key string, ok bool) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return msg.String(), true
	case paint.Press:
		return string(msg), true
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			return "up", true
		case tea.MouseWheelDown:
			return "down", true
		}
	}
	return "", false
}

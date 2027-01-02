package play

import (
	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/paint"
)

// What a click can hit, besides a button.
type (
	clickedTile int // an index of the human's hand
	clickedTab  int // a tab of the guide
	clickedYaku int // a row of the guide
)

// handleClick does what the part of the screen under the mouse stands for. A button is the
// same as its key.
func (m Model) handleClick(mouse tea.Mouse) (tea.Model, tea.Cmd) {
	if mouse.Button != tea.MouseLeft || m.hidden() {
		return m, nil
	}
	hit := m.draw().TargetAt(mouse.X, mouse.Y)
	if tile, ok := hit.(clickedTile); ok {
		return m.clickTile(int(tile))
	}
	if hit == nil || m.clicks.Active() {
		return m, nil
	}
	m.clicks.Start()
	switch hit := hit.(type) {
	case clickedTab:
		m.guide = m.guide.toTab(int(hit))
	case clickedYaku:
		m.guide = m.guide.toRow(int(hit)) // the list can scroll
	case paint.Press:
		return m.handleKeyPress(string(hit))
	}
	return m, nil
}

// clickTile selects a tile, or discards the selected one. The two clicks can be a double
// click, so they also count while other clicks do not.
func (m Model) clickTile(i int) (tea.Model, tea.Cmd) {
	if i == m.cursor {
		return m.handleKeyPress("d")
	}
	m.cursor, m.ackText = i, ""
	return m, nil
}

// handleWheel moves through the yaku while the guide is open.
func (m Model) handleWheel(wheel tea.MouseButton) Model {
	if !m.guide.open || m.hidden() {
		return m
	}
	switch wheel {
	case tea.MouseWheelUp:
		m.guide = m.guide.toRow(m.guide.row - 1)
	case tea.MouseWheelDown:
		m.guide = m.guide.toRow(m.guide.row + 1)
	}
	return m
}

// hidden reports whether the notice for a small terminal covers the screen.
func (m Model) hidden() bool { return SizeNotice(m.texts(), m.width, m.height) != "" }

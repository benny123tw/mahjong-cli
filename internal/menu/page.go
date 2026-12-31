package menu

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	cursorMark = "▸ "
	labelWidth = 13

	// pageWidth sets the left edge, which is the same for every screen. A line
	// can be longer than this.
	pageWidth = 36
)

// indent keeps the labels of the other rows in one column with the selected one.
var indent = strings.Repeat(" ", lipgloss.Width(cursorMark))

var (
	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	rowStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	offStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	keysStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	noteStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

type row struct {
	label string
	value string
	off   bool // grey, and the cursor skips it
}

// choice marks a value that ← and → change.
func choice(value string) string { return "‹ " + value + " ›" }

// moveCursor returns the row to select after the key.
func moveCursor(rows []row, cursor int, key string) int {
	var step int
	switch key {
	case "up", "k":
		step = -1
	case "down", "j":
		step = 1
	default:
		return cursor
	}
	for i := cursor + step; i >= 0 && i < len(rows); i += step {
		if !rows[i].off {
			return i
		}
	}
	return cursor
}

// page draws a screen: the title, the rows, the keys that work, and the note.
func (m Model) page(title string, rows []row, cursor int, keys string) string {
	lines := []string{titleStyle.Render(title), ""}
	for i, r := range rows {
		mark, style := indent, rowStyle
		switch {
		case i == cursor:
			mark, style = cursorMark, selectedStyle
		case r.off:
			style = offStyle
		}
		label := lipgloss.PlaceHorizontal(labelWidth, lipgloss.Left, r.label)
		lines = append(lines, style.Render(mark+label+r.value))
	}
	// An empty note has a line too, so that the rows do not jump when it comes.
	lines = append(lines, "", keysStyle.Render(keys), "", noteStyle.Render(m.note))
	block := strings.Join(lines, "\n")

	left := max(0, min((m.width-pageWidth)/2, m.width-lipgloss.Width(block)))
	block = lipgloss.NewStyle().MarginLeft(left).Render(block)
	return lipgloss.PlaceVertical(m.height, lipgloss.Center, block)
}

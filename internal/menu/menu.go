// Package menu hosts the Bubble Tea program of the main menu, and the matches
// that start from it.
//
// Layout split:
//   - menu.go     — Model, which shows one screen at a time
//   - mainmenu.go — the first screen
//   - newgame.go  — the options of a new match
//   - match.go    — the play screen, hosted by the menu
//   - page.go     — drawing and moving, shared by the screens with rows
//   - text.go     — all texts
package menu

import (
	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/play"
)

// screen is what the menu shows at one time. Its update returns the screen that
// shows next, which is often a changed copy of itself.
type screen interface {
	update(m *Model, msg tea.Msg) (screen, tea.Cmd)
	view(m Model) string
}

// Model is the menu program.
type Model struct {
	screen        screen
	width, height int
	randomSeed    func() int64

	// seed is a pointer, so that the model that the caller keeps knows it too.
	// Bubble Tea returns no model after a crash.
	seed *int64
}

// New returns the main menu. It calls randomSeed for a match without a seed.
func New(randomSeed func() int64) Model {
	return Model{screen: newMainMenu(), randomSeed: randomSeed, seed: new(int64)}
}

// Seed returns the seed of the last match, or 0 when no match was started.
func (m Model) Seed() int64 { return *m.seed }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.hidden() {
			return m, nil
		}
	case tea.PasteMsg:
		if m.hidden() {
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.screen, cmd = m.screen.update(&m, msg)
	return m, cmd
}

// hidden reports whether the notice for a small terminal covers the screen. The
// player must not change what they cannot see.
func (m Model) hidden() bool { return play.SizeNotice(m.width, m.height) != "" }

func (m Model) View() tea.View {
	content := play.SizeNotice(m.width, m.height)
	if content == "" {
		content = m.screen.view(m)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

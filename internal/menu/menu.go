// Package menu hosts the Bubble Tea program of the main menu, and the matches
// that start from it.
//
// Layout split:
//   - menu.go     — Model, which shows one screen at a time
//   - mainmenu.go — the first screen
//   - newgame.go  — the options of a new match
//   - settings.go — the settings, and the screen that changes them
//   - replace.go  — the question before a new match replaces the save
//   - match.go    — the play screen, hosted by the menu, and its save
//   - page.go     — the name of the game and the rows below it, for all screens but a match
//   - mouse.go    — the clicks on a page
package menu

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// screen is what the menu shows at one time. Its update returns the screen that
// shows next, which is often a changed copy of itself.
type screen interface {
	update(m *Model, msg tea.Msg) (screen, tea.Cmd)
	view(m Model) string
}

// pageScreen is a screen that is a page, which is every one but a match.
type pageScreen interface {
	screen
	page(m Model) page
	selectRow(row int) screen
}

// Model is the menu program.
type Model struct {
	screen        screen
	width, height int
	colors        colorprofile.Profile // what the terminal can show
	version       string
	randomSeed    func() int64
	files         store.Store
	settings      Settings

	// saved is the match that Continue goes on with. The zero value means that
	// there is none. The menu reads the file only when it starts, so Continue also
	// works after a write that failed.
	saved play.SavedMatch

	// unusable says that a file is there, but does not hold a match that this
	// version can restore. It stays as it is until a new match replaces it.
	unusable bool

	// note is one line for the player, such as a write that failed. The next key
	// press removes it.
	note string

	// clicks ignores the second half of a double click.
	clicks paint.ClickGuard

	// mouse is where the mouse is, until the next key press. A match shows it too.
	mouse paint.Mouse

	// seed and saveErr are pointers, so that the model that the caller keeps knows
	// them too. Bubble Tea returns no model after a crash.
	seed    *int64
	saveErr *error // of the last write of the saved match
}

// New returns the main menu. It calls randomSeed for a match without a seed, and
// keeps the settings and the saved match in files.
func New(randomSeed func() int64, files store.Store) Model {
	// After an error the Settings screen shows the defaults, and the next change
	// replaces the damaged file.
	settings, _ := LoadSettings(files)
	saved, err := loadMatch(files)
	m := Model{
		randomSeed: randomSeed,
		files:      files,
		settings:   settings,
		saved:      saved,
		unusable:   err != nil,
		seed:       new(int64),
		saveErr:    new(error),
	}
	m.screen = openMainMenu(m)
	return m
}

// WithVersion returns the menu with the version of the program in a corner.
func (m Model) WithVersion(version string) Model {
	m.version = version
	return m
}

// Seed returns the seed of the last match, or 0 when no match was started.
func (m Model) Seed() int64 { return *m.seed }

// SaveError returns the error of the last write of the saved match, or nil when
// the file is up to date.
func (m Model) SaveError() error { return *m.saveErr }

// texts returns all texts of the menu.
func (m Model) texts() *text.Texts { return m.settings.Texts() }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.MouseMotionMsg); ok {
		// Not another try to save, because the terminal sends this for each cell on the way.
		m.mouse = paint.MouseAt(msg.X, msg.Y)
		return m, nil
	}
	m.saveMatch(m.saved) // tries again after a write that failed
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ColorProfileMsg:
		m.colors = msg.Profile
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		m.mouse = paint.Mouse{}
		if m.hidden() {
			return m, nil
		}
		m.note = ""
	case tea.PasteMsg, tea.MouseWheelMsg:
		if m.hidden() {
			return m, nil
		}
	case tea.MouseClickMsg:
		if m.hidden() || m.clicks.Active() {
			return m, nil
		}
		if s, ok := m.screen.(pageScreen); ok {
			return m.click(s, msg.Mouse())
		}
	}
	var cmd tea.Cmd
	m.screen, cmd = m.screen.update(&m, msg)
	return m, cmd
}

// hidden reports whether the notice for a small terminal covers the screen. The
// player must not change what they cannot see.
func (m Model) hidden() bool { return play.SizeNotice(m.texts(), m.width, m.height) != "" }

func (m Model) View() tea.View {
	content := play.SizeNotice(m.texts(), m.width, m.height)
	if content == "" {
		content = m.screen.view(m)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	return view
}

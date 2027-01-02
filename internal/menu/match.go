package menu

import (
	"errors"
	"io/fs"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/store"
)

// matchScreen is the play screen of a running match.
type matchScreen struct{ table play.Model }

// startMatch opens a new match. The seed 0 is random.
func (m *Model) startMatch(seed int64, rules game.MatchOptions) (screen, tea.Cmd) {
	if seed == 0 {
		seed = m.randomSeed()
	}
	match := game.NewMatchWithOptions(seed, rules)
	table := play.NewWithMatch(m.settings.Renderer(), match).WithLanguage(m.texts())
	return m.showMatch(table, seed)
}

// continueMatch opens the saved match.
func (m *Model) continueMatch() (screen, tea.Cmd) {
	table, _, err := play.Restore(m.settings.Renderer(), m.texts(), m.saved)
	if err != nil {
		return openMainMenu(*m), nil // not possible, because loadMatch checks the save
	}
	return m.showMatch(table, m.saved.Seed)
}

// showMatch opens the play screen. Bubble Tea sends the size and the colors of the terminal
// only when they change, so the table gets the last ones here.
func (m *Model) showMatch(p play.Model, seed int64) (screen, tea.Cmd) {
	*m.seed = seed
	s, _ := matchScreen{p}.update(m, tea.ColorProfileMsg{Profile: m.colors})
	s, _ = s.update(m, tea.WindowSizeMsg{Width: m.width, Height: m.height})
	return s, p.Init()
}

func (s matchScreen) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	if _, ok := msg.(play.LeaveMsg); ok {
		if m.SaveError() != nil {
			m.note = m.texts().MatchNotSaved
		}
		m.clicks.Start() // both screens have the button to quit in the same place
		return openMainMenu(*m), nil
	}
	table, cmd := s.table.Update(msg)
	s.table = table.(play.Model)
	saved, _ := s.table.Saved()
	m.saveMatch(saved)
	return s, cmd
}

// view draws the table with the mouse of the menu, which knows where it is on every screen.
func (s matchScreen) view(m Model) string { return s.table.WithMouse(m.mouse).View().Content }

// loadMatch reads the saved match. It is the zero value when there is no file,
// and also after an error.
func loadMatch(files store.Store) (play.SavedMatch, error) {
	var saved play.SavedMatch
	err := files.LoadMatch(&saved)
	if errors.Is(err, fs.ErrNotExist) {
		return play.SavedMatch{}, nil
	}
	if err == nil {
		err = saved.Validate()
	}
	if err != nil {
		return play.SavedMatch{}, err
	}
	return saved, nil
}

// saveMatch writes the match when it differs from the last one, or when the last
// write failed. A finished match has the zero value, which deletes the file.
//
// Not in a tea.Cmd, because two of them can run in the wrong order.
func (m *Model) saveMatch(saved play.SavedMatch) {
	if saved == m.saved && m.SaveError() == nil {
		return
	}
	m.saved, m.unusable = saved, false
	if saved == (play.SavedMatch{}) {
		*m.saveErr = m.files.DeleteMatch()
	} else {
		*m.saveErr = m.files.SaveMatch(saved)
	}
	if m.SaveError() == nil && m.note == m.texts().MatchNotSaved {
		m.note = "" // no longer true
	}
}

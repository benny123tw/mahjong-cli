package menu

import (
	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/play"
)

// matchScreen is the play screen of a running match.
type matchScreen struct{ table tea.Model }

// showMatch opens the play screen. Bubble Tea sends the size only when it
// changes, so the table gets the last one here.
func (m *Model) showMatch(p play.Model, seed int64) (screen, tea.Cmd) {
	*m.seed = seed
	table, _ := p.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	return matchScreen{table}, table.Init()
}

func (s matchScreen) update(_ *Model, msg tea.Msg) (screen, tea.Cmd) {
	if _, ok := msg.(play.LeaveMsg); ok {
		return newMainMenu(), nil
	}
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s matchScreen) view(Model) string { return s.table.View().Content }

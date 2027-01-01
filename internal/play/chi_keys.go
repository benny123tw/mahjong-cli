package play

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// handleChi dispatches the C key. It claims the only legal chi, or opens the
// menu when there are more.
func (m Model) handleChi() Model {
	options := m.game.LegalClaims(HumanSeat).Chi
	switch len(options) {
	case 0:
		m.ackText = m.texts().NoChi
		return m
	case 1:
		return m.claimChi(options[0])
	}
	m.choosingChi = true
	return m
}

func (m Model) claimChi(option [2]uint8) Model {
	return m.claim(game.Claim{Kind: game.ClaimChi, ChiTiles: option})
}

// chiMenu returns the chis to choose from, or nil when the menu is closed.
func (m Model) chiMenu() [][2]uint8 {
	if !m.choosingChi {
		return nil
	}
	return m.game.LegalClaims(HumanSeat).Chi
}

// handleChiMenuKey takes every key while the menu is open. The keys that the
// menu does not show do nothing, so that a slip cannot make another call.
func (m Model) handleChiMenuKey(key string, options [][2]uint8) Model {
	switch key {
	case " ", "space", "esc", "c":
		m.choosingChi = false
		return m
	}
	if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= len(options) {
		return m.claimChi(options[n-1])
	}
	return m
}

// renderChiMenu lists the two tiles from the hand that each chi uses. Three
// chis fit in the 64 columns of the smallest terminal.
func (m Model) renderChiMenu(options [][2]uint8) string {
	held := m.Hand()
	parts := []string{m.texts().ChooseChi}
	for i, option := range options {
		var pair [2]string
		for j, id := range option {
			// The engine takes the first match too, which matters for a red five.
			first := slices.IndexFunc(held, func(t tile.Tile) bool { return t.ID == id })
			pair[j] = m.renderer.SmallTile(held[first])
		}
		parts = append(parts, fmt.Sprintf("[%d] %s%s", i+1, pair[0], pair[1]))
	}
	parts = append(parts, m.texts().ChooseChiBack)
	return strings.Join(parts, "  ")
}

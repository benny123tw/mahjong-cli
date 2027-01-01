package play

import "github.com/benny123tw/mahjong-cli/internal/game"

// handleKan dispatches the K key: an ankan or shouminkan on the human's own
// turn, a minkan while a discard is open for claims. When several kans are
// possible, the engine's first one is declared; there is no menu.
func (m Model) handleKan() Model {
	if !m.isHumanDiscard() {
		if !m.game.LegalClaims(HumanSeat).Kan {
			m.ackText = m.texts().NoKan
			return m
		}
		return m.claim(game.Claim{Kind: game.ClaimKan}).focusDrawnTile()
	}

	kans := m.game.SelfKans(HumanSeat)
	if len(kans) == 0 {
		m.ackText = m.texts().NoSelfKan
		if m.game.IsRiichiDeclared(HumanSeat) {
			m.ackText = m.texts().NoKanInRiichi
		}
		return m
	}
	m, err := m.decide(decision{input: kans[0]})
	if err != nil {
		m.ackText = err.Error()
		return m
	}
	m.ackText = m.texts().AnkanDeclared
	if _, ok := kans[0].(game.InputDeclareShouminkan); ok {
		m.ackText = m.texts().ShouminkanDeclared
	}
	m.peekVisible = false
	return m.focusDrawnTile()
}

// humanKanLegal reports whether the human can declare an ankan or shouminkan.
func humanKanLegal(m Model) bool {
	return m.game != nil && len(m.game.SelfKans(HumanSeat)) > 0
}

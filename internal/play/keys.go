package play

// KeyBinding pairs a key with the label of the action it triggers.
type KeyBinding struct {
	Key   string
	Label string
}

// footerKeys returns the action footer, in display order. Keys that would do
// nothing now are greyed. Pon, chi, and pass only work in the call window, which
// has its own footer.
func (m Model) footerKeys() []KeyBinding {
	t := m.texts()
	return []KeyBinding{
		{Key: "←/→", Label: t.KeyMove},
		{Key: "1-9", Label: t.KeyJump},
		{Key: "D", Label: t.KeyDiscard},
		{Key: "R", Label: t.KeyRiichi},
		{Key: "T", Label: t.KeyTsumo},
		{Key: "K", Label: t.KeyKan},
		{Key: "?", Label: t.KeyPeek},
		{Key: "Y", Label: t.KeyYaku},
		{Key: "Q", Label: t.KeyQuit},
	}
}

// shortFooterKeys replaces footerKeys on a line that is too narrow for them.
// The keys it leaves out still work.
func (m Model) shortFooterKeys() []KeyBinding {
	t := m.texts()
	return []KeyBinding{
		{Key: "D", Label: t.KeyDiscardShort},
		{Key: "R", Label: t.KeyRiichiShort},
		{Key: "T", Label: t.KeyTsumoShort},
		{Key: "K", Label: t.KeyKan},
		{Key: "?", Label: t.KeyPeek},
		{Key: "Y", Label: t.KeyYaku},
		{Key: "Q", Label: t.KeyQuit},
	}
}

// endPanelKeys returns the footer of the end-of-hand panel, which has all keys that
// work there.
func (m Model) endPanelKeys() []KeyBinding {
	t := m.texts()
	return []KeyBinding{
		{Key: "Enter", Label: t.KeyContinue},
		{Key: "Y", Label: t.KeyYaku},
		{Key: "Q", Label: t.KeyQuit},
	}
}

// isKeyLive reports whether the key does something while its footer is showing.
func (m Model) isKeyLive(key string) bool {
	switch key {
	case "D":
		return m.isHumanDiscard()
	case "R":
		return m.game != nil && m.game.CanRiichi(HumanSeat)
	case "T":
		return m.game != nil && m.game.CheckTsumo(HumanSeat) == nil
	case "K":
		return humanKanLegal(m)
	}
	return true
}

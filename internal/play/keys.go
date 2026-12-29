package play

// KeyBinding pairs a key with the label of the action it triggers.
type KeyBinding struct {
	Key   string
	Label string
}

// FooterKeys is the keymap rendered in the action footer at Default tier
// and above, in display order. Keys that would do nothing now are greyed.
var FooterKeys = []KeyBinding{
	{Key: "←/→", Label: "Move"},
	{Key: "1-9", Label: "Jump"},
	{Key: "D", Label: "Discard"},
	{Key: "R", Label: "Riichi"},
	{Key: "T", Label: "Tsumo"},
	{Key: "P", Label: "Pon"},
	{Key: "C", Label: "Chi"},
	{Key: "K", Label: "Kan"},
	{Key: "Spc", Label: "Pass"},
	{Key: "?", Label: "Peek"},
	{Key: "Q", Label: "Quit"},
}

// floorFooterKeys is the abbreviated keymap rendered at the Floor tier where
// the full FooterKeys layout would overflow a 60-column terminal. Less
// critical keys (Move/Jump arrows, Pon/Chi/Pass) are dropped — arrow keys
// remain functional, the player just doesn't see them advertised.
var floorFooterKeys = []KeyBinding{
	{Key: "D", Label: "Disc"},
	{Key: "R", Label: "Rii"},
	{Key: "T", Label: "Tsu"},
	{Key: "K", Label: "Kan"},
	{Key: "?", Label: "Peek"},
	{Key: "Q", Label: "Quit"},
}

// isKeyLive reports whether the key does something while the action footer is
// showing. Pon, chi, and pass only work in the call window, which has its own
// footer.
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
	case "P", "C", "Spc":
		return false
	}
	return true
}

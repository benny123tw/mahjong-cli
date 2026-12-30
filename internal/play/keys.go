package play

// KeyBinding pairs a key with the label of the action it triggers.
type KeyBinding struct {
	Key   string
	Label string
}

// footerKeys is the action footer, in display order. Keys that would do nothing
// now are greyed. Pon, chi, and pass only work in the call window, which has its
// own footer.
var footerKeys = []KeyBinding{
	{Key: "←/→", Label: "Move"},
	{Key: "1-9", Label: "Jump"},
	{Key: "D", Label: "Discard"},
	{Key: "R", Label: "Riichi"},
	{Key: "T", Label: "Tsumo"},
	{Key: "K", Label: "Kan"},
	{Key: "?", Label: "Peek"},
	{Key: "Q", Label: "Quit"},
}

// shortFooterKeys replaces footerKeys on a line that is too narrow for them.
// The keys it leaves out still work.
var shortFooterKeys = []KeyBinding{
	{Key: "D", Label: "Disc"},
	{Key: "R", Label: "Rii"},
	{Key: "T", Label: "Tsu"},
	{Key: "K", Label: "Kan"},
	{Key: "?", Label: "Peek"},
	{Key: "Q", Label: "Quit"},
}

// isKeyLive reports whether the key does something while the action footer is
// showing.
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

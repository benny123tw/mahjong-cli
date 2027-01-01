package paint

import "charm.land/lipgloss/v2"

// Blocks reports whether block characters, such as ▀, are one column wide. A terminal can
// also be set to draw them two columns wide, and RUNEWIDTH_EASTASIAN=1 tells lipgloss so.
// The screens then use ASCII characters in place of them.
var Blocks = lipgloss.Width("▀") == 1

// Marks are the characters that are not letters. Each one has the same width in every
// terminal.
type Marks struct {
	Edge   string // the left edge of a tile
	Bar    string // the left edge of something that stands out
	Back   string // a face-down tile, seen from above
	Empty  string // the place of a tile that is not there
	Dot    string // a small sign for a riichi
	Stick  string // a riichi stick
	Leader string // leads the eye from a name to its value

	// The names of the arrow keys.

	LeftRight, UpDown string
}

// Mark has the characters for this terminal.
var Mark = func() Marks {
	if Blocks {
		return Marks{
			Edge: "▏", Bar: "▌", Back: "▐█", Empty: "▐██", Dot: "●", Stick: "━━●━━", Leader: "·",
			LeftRight: "←→", UpDown: "↑↓",
		}
	}
	return Marks{
		Edge: "|", Bar: ">", Back: "##", Empty: " --", Dot: "o", Stick: "==o==", Leader: ".",
		LeftRight: "<>", UpDown: "^v",
	}
}()

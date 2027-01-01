package play

import (
	"fmt"

	"github.com/benny123tw/mahjong-cli/internal/text"
)

const (
	// minWidth and minHeight are the smallest terminal that has room for a table.
	minWidth, minHeight = 64, 24

	// A tall terminal has room for the front edges of the tiles in the ponds.
	tallHeight = 36

	// A wide terminal has a panel beside the table.
	sidebarWidth    = 34
	sidebarMinWidth = 118

	pondTiles = 6 // in a row
	pondRows  = 3
	pondWidth = pondTiles * tileWidth

	consoleRows = 7
)

// layout says where the parts of the table are. A part starts at its first row.
type layout struct {
	width, height int
	table         int  // columns of the table, without the panel beside it
	tall          bool // tiles in the ponds have a front edge
	pitch         int  // rows from one row of a pond to the next one

	console, consoleWidth int // columns
	pond                  int // the first column of the upper and the lower pond
	sideHands             int // columns of the hands at the sides, 0 without room

	backsRow, topRow, consoleRow, ownRow, handRow, railRow int
}

// newLayout returns the layout for a terminal of at least the smallest size.
func newLayout(width, height int) layout {
	l := layout{width: width, height: height, table: width, pitch: 1, consoleWidth: 25}
	if width >= sidebarMinWidth {
		l.table -= sidebarWidth
	}
	if height >= tallHeight {
		l.tall, l.pitch = true, 2
	}
	sides := 2*(pondWidth+1) + l.consoleWidth
	switch {
	case l.table >= sides+6:
		l.sideHands = 2
	case l.table >= sides+4:
		l.sideHands = 1
	case l.table < sides:
		l.consoleWidth = 14
	}
	l.console = (l.table - l.consoleWidth) / 2
	l.pond = l.console
	if l.consoleWidth < pondWidth {
		l.pond = (l.table - pondWidth) / 2
	}
	l.placeRows()
	return l
}

// placeRows puts the parts below each other. Spare rows first go between the parts, and
// then above and below all of them.
func (l *layout) placeRows() {
	backs, rail := 1, 3
	gaps := [...]int{0, 1, 0, 0, 0, 1} // below the header, the backs, and so on
	if l.tall {
		backs, rail = 2, 4
		gaps = [...]int{1, 1, 1, 1, 1, 1}
	}
	pond := pondRows * l.pitch
	hand := 1 + handRows + 1 // the selected tile is one row higher, and the front edge
	spare := l.height - 1 - backs - pond - consoleRows - pond - hand - rail
	for _, gap := range gaps {
		spare -= gap
	}
	for _, gap := range []int{4, 2, 3, 1} {
		if spare > 0 {
			gaps[gap]++
			spare--
		}
	}
	gaps[0] += spare / 2

	l.backsRow = 1 + gaps[0]
	l.topRow = l.backsRow + backs + gaps[1]
	l.consoleRow = l.topRow + pond + gaps[2]
	l.ownRow = l.consoleRow + consoleRows + gaps[3]
	l.handRow = l.ownRow + pond + gaps[4] + 1
	l.railRow = l.height - rail
}

// sideZone is how a seat beside the console shares the rows there between its pond and the
// melds below it.
type sideZone struct {
	rows, pitch        int // of the pond
	meldRow, meldPitch int
}

func (l layout) sideZone(discards, melds int) sideZone {
	end := l.consoleRow + consoleRows
	switch {
	case l.tall && l.pond == l.console:
		end = l.ownRow + (pondRows-1)*l.pitch // only the long last row comes near
	case l.tall:
		end = l.ownRow
	}
	var zone sideZone
	for rows := max(1, min(pondRows+1, (discards+pondTiles-1)/pondTiles)); rows > 0; rows-- {
		for pitch := l.pitch; pitch > 0; pitch-- {
			for _, zone = range []sideZone{
				// The melds stay where they are while the pond grows to three rows.
				{rows, pitch, max(rows, pondRows)*pitch + 1, pitch},
				{rows, pitch, rows*pitch + 1, 1},
				{rows, pitch, rows * pitch, 1},
			} {
				zone.meldRow += l.consoleRow
				if zone.meldRow+melds*zone.meldPitch <= end {
					return zone
				}
			}
		}
	}
	return zone
}

// size returns the size of the terminal, or of the usual one before its first message.
func (m Model) size() (width, height int) {
	if m.width == 0 {
		return 80, 24
	}
	return m.width, m.height
}

// SizeNotice returns the text that replaces a screen when the terminal is too
// small, and "" when it is large enough or when its size is not known yet.
func SizeNotice(t *text.Texts, width, height int) string {
	if width == 0 || (width >= minWidth && height >= minHeight) {
		return ""
	}
	return fmt.Sprintf(t.TooSmall, minWidth, minHeight, width, height)
}

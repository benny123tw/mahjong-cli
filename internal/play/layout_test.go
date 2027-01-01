package play

import (
	"fmt"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// eachTerminal calls f for many sizes of a terminal, also for those between the ones that
// change the layout.
func eachTerminal(f func(width, height int)) {
	for width := minWidth; width <= 210; width++ {
		for height := minHeight; height <= 60; height++ {
			f(width, height)
		}
	}
}

func TestPartsOfTheTableDoNotOverlap(t *testing.T) {
	eachTerminal(func(width, height int) {
		l := newLayout(width, height)
		pond := pondRows * l.pitch
		backs, edge := 1, 0
		if l.tall {
			backs, edge = 2, 1 // the front edges of the last row
		}
		for _, parts := range []struct {
			name       string
			end, start int
		}{
			{"the header and the far hand", 1, l.backsRow},
			{"the far hand and the upper pond", l.backsRow + backs, l.topRow},
			{"the upper pond and the console", l.topRow + pond, l.consoleRow},
			{"the console and the lower pond", l.consoleRow + consoleRows, l.ownRow},
			{"the lower pond and the hand", l.ownRow + pond - edge, l.handRow - 1},
			{"the hand and the rail", l.handRow + handRows + 1, l.railRow},
			{"the rail and the end", l.railRow + 3, height},
			{"the left pond and the console", l.sideHands + 1 + pondWidth, l.console},
			{"the console and the right pond", l.console + l.consoleWidth, l.table - pondWidth - l.sideHands - 1},
			{"the upper pond and the edge", l.pond + pondWidth, l.table},
			{"the table and the panel", l.table, width - sidebarWidth},
		} {
			if parts.name == "the table and the panel" && l.table == width {
				continue
			}
			if parts.end > parts.start {
				t.Errorf("%dx%d: %s overlap: %d and %d",
					width, height, parts.name, parts.end, parts.start)
			}
		}
	})
}

// TestPondsAndMeldsAtTheSidesShareTheirRows covers every number of discards and melds.
func TestPondsAndMeldsAtTheSidesShareTheirRows(t *testing.T) {
	eachTerminal(func(width, height int) {
		if width > 120 {
			return // only the spare columns change
		}
		l := newLayout(width, height)
		end := l.ownRow
		if l.tall && l.pond == l.console {
			end = l.ownRow + (pondRows-1)*l.pitch
		}
		for discards := range 25 {
			for melds := range 5 {
				zone := l.sideZone(discards, melds)
				name := fmt.Sprintf("%dx%d, %d discards, %d melds: %+v",
					width, height, discards, melds, zone)
				if last := l.consoleRow + (zone.rows-1)*zone.pitch; melds > 0 &&
					zone.meldRow <= last {
					t.Fatalf("%s: the melds are on the pond, which ends in row %d", name, last)
				}
				if bottom := zone.meldRow + melds*zone.meldPitch; bottom > end {
					t.Fatalf(
						"%s: the melds end in row %d, there is room until %d",
						name,
						bottom,
						end,
					)
				}
				if room := (zone.rows-1)*pondTiles + pondTiles; discards <= 18 && discards > room {
					t.Fatalf("%s: room for only %d discards", name, room)
				}
			}
		}
	})
}

func TestTheSmallestTerminal(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		fits          bool
	}{
		{64, 24, true},
		{80, 24, true},
		{200, 24, true},
		{64, 60, true},
		{63, 24, false},
		{64, 23, false},
		{50, 10, false},
		{0, 0, true}, // before the first message
	} {
		got := SizeNotice(&text.English, tc.width, tc.height)
		want := ""
		if !tc.fits {
			want = fmt.Sprintf(text.English.TooSmall, 64, 24, tc.width, tc.height)
		}
		if got != want {
			t.Errorf("SizeNotice(%d, %d) = %q, want %q", tc.width, tc.height, got, want)
		}
		m := NewWithGame(HanziRenderer{}, game.New(7))
		updated, _ := m.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
		if m = updated.(Model); m.width != tc.width || m.height != tc.height {
			t.Errorf("the model has the size %dx%d, want %dx%d",
				m.width, m.height, tc.width, tc.height)
		}
		if screen := m.View().Content; (screen == want) == tc.fits {
			t.Errorf("%dx%d: the screen is %q", tc.width, tc.height, screen)
		}
	}
}

// TestScreensFitEveryTerminal draws every screen in every size, because a part that does
// not fit would be cut off without an error.
func TestScreensFitEveryTerminal(t *testing.T) {
	size := screenSize{renderer: HanziRenderer{}, language: &text.TraditionalChinese}
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, tenpai+"9m"))
	g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
	eachTerminal(func(width, height int) {
		// Every width with some heights, and every height with some widths.
		someHeight, someWidth := height == minHeight || height == tallHeight, width%40 == 0
		if !someHeight && !someWidth {
			return
		}
		size.width, size.height = width, height
		m := size.show(m)
		wantHand(t, wantFit(t, m, size), size.renderer, tiles(t, tenpai+"9m"))
		guide := wantFit(t, pressKey(t, m, "y"), size)
		wantShown(t, guide, size.language.KeyClose, 1)
		if t.Failed() {
			t.Fatalf("%dx%d:\n%s\n%s", width, height, plain(m.View().Content), guide)
		}
	})
}

func TestRowsOfAPondStartInOneColumn(t *testing.T) {
	starts := tiles(t, "123456789m123p") // a tile of its own for each row of each pond
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m := tableInHand(t, size.renderer, 0)
			for s := range game.Seat(4) {
				pond := slices.Repeat(tiles(t, "9s"), pondRows*pondTiles)
				for row := range pondRows {
					pond[row*pondTiles] = starts[int(s)*pondRows+row]
				}
				m.game.SetTestPond(s, pond)
				m.game.SetTestHand(s, tiles(t, "1111222233334s"))
			}
			m = size.show(m)
			screen := wantFit(t, m, size)
			for s := range game.Seat(4) {
				var want place
				for row := range pondRows {
					x := starts[int(s)*pondRows+row]
					at := theOnly(t, x, smallTiles(screen, size.renderer, x))
					if row == 0 {
						want = at
					}
					if at != want {
						t.Errorf("row %d of the pond of %s starts at %v, want %v",
							row+1, m.windName(s), at, want)
					}
					want.row += m.draw().pitch
				}
			}
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

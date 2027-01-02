package play

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// guide is the state of the window that explains the yaku. The bots wait while it
// is open.
type guide struct {
	open bool
	tab  int // index of text.Texts.GuideTabs
	row  int // index of guideTab(tab)
}

// yakumanHan is the value that the engine gives a yakuman.
const yakumanHan = 13

// guideEntry is a yaku in the guide. The package text has its name and its rule. A
// test checks the numbers and the example against the engine.
type guideEntry struct {
	name    string // the name that the engine gives it
	han     int
	openHan int // 0 when the hand has to be closed

	// example is a winning hand, one slice for each group. It is nil when the tiles
	// do not matter, such as for riichi.
	example [][]tile.Tile
}

// guideEntries has every yaku, in the order of the guide.
var guideEntries = []guideEntry{
	{"Riichi", 1, 0, nil},
	{"Ippatsu", 1, 0, nil},
	{"Menzen tsumo", 1, 0, nil},
	{"Pinfu", 1, 0, groups("123m 567m 345s 678s 55p")},
	{"Tanyao", 1, 1, groups("234m 678m 345p 666s 88s")},
	{"Iipeikou", 1, 0, groups("234p 234p 678s 999m 44z")},
	{"Yakuhai (round wind)", 1, 1, groups("111z 345m 678p 234s 99p")},
	{"Yakuhai (seat wind)", 1, 1, groups("222z 345m 678p 234s 99p")},
	{"Yakuhai (Haku)", 1, 1, groups("555z 345m 678p 234s 99p")},
	{"Yakuhai (Hatsu)", 1, 1, groups("666z 345m 678p 234s 99p")},
	{"Yakuhai (Chun)", 1, 1, groups("777z 345m 678p 234s 99p")},
	{"Haitei raoyue", 1, 1, nil},
	{"Houtei raoyui", 1, 1, nil},
	{"Rinshan kaihou", 1, 1, nil},
	{"Chankan", 1, 1, nil},

	{"Double riichi", 2, 0, nil},
	{"Chiitoitsu", 2, 0, groups("1199m 2255p 4488s 77z")}, // seven groups need a second line
	{"Toitoi", 2, 2, groups("222m 555p 888p 333s 99s")},
	{"Sanankou", 2, 2, groups("222m 555p 999s 678s 33p")},
	{"Sankantsu", 2, 2, groups("1111m 4444p 8888s 678p 33z")},
	{"Sanshoku doujun", 2, 1, groups("234m 234p 234s 789p 55m")},
	{"Sanshoku doukou", 2, 2, groups("555m 555p 555s 789m 22p")},
	{"Ittsuu", 2, 1, groups("123s 456s 789s 345m 77p")},
	{"Chanta", 2, 1, groups("123m 789p 123s 999s 44z")},
	{"Honroutou", 2, 2, groups("111m 999p 999s 333z 11s")},
	{"Shousangen", 2, 2, groups("555z 666z 234m 678p 77z")},

	{"Ryanpeikou", 3, 0, groups("234m 234m 678p 678p 99s")},
	{"Junchan", 3, 2, groups("123m 789p 789s 111s 99m")},
	{"Honitsu", 3, 2, groups("123p 567p 999p 333z 44z")},
	{"Chinitsu", 6, 5, groups("123s 345s 678s 999s 55s")},

	{"Kokushi musou", yakumanHan, 0, groups("19m 19p 19s 12345677z")},
	{"Suuankou", yakumanHan, 0, groups("222m 444p 777p 333s 88s")},
	{"Suukantsu", yakumanHan, yakumanHan, groups("2222m 6666m 3333p 7777s 99s")},
	{"Daisangen", yakumanHan, yakumanHan, groups("555z 666z 777z 345p 22m")},
	{"Shousuushii", yakumanHan, yakumanHan, groups("111z 222z 333z 678s 44z")},
	{"Daisuushii", yakumanHan, yakumanHan, groups("111z 222z 333z 444z 55m")},
	{"Tsuuiisou", yakumanHan, yakumanHan, groups("222z 333z 555z 666z 11z")},
	{"Ryuuiisou", yakumanHan, yakumanHan, groups("234s 234s 666s 888s 66z")},
	{"Chinroutou", yakumanHan, yakumanHan, groups("111m 999m 111p 999s 11s")},
	{"Chuuren poutou", yakumanHan, 0, groups("1112345678999m 5m")},
	{"Tenhou", yakumanHan, 0, nil},
	{"Chiihou", yakumanHan, 0, nil},
}

// groups parses the groups of an example, which have a space between them.
func groups(example string) [][]tile.Tile {
	var out [][]tile.Tile
	for group := range strings.FieldsSeq(example) {
		tiles, err := tile.ParseTiles(group)
		if err != nil {
			panic("play: example of a yaku: " + err.Error())
		}
		out = append(out, tiles)
	}
	return out
}

// tab returns the tab of the entry.
func (e guideEntry) tab() int {
	if e.han == yakumanHan {
		return 3
	}
	return min(e.han, 3) - 1
}

// value is what the yaku is worth, and what it is worth in an open hand when that is
// different.
func (e guideEntry) value(t *text.Texts) (closed, open string) {
	closed = fmt.Sprintf(t.Han, e.han)
	if e.han == yakumanHan {
		closed = t.Limits[len(t.Limits)-1]
	}
	switch e.openHan {
	case 0:
		open = t.GuideClosedOnly
	case e.han:
	default:
		open = fmt.Sprintf(t.GuideOpen, e.openHan)
	}
	return closed, open
}

// guideTab returns the yaku of a tab.
func guideTab(tab int) []guideEntry {
	var entries []guideEntry
	for _, e := range guideEntries {
		if e.tab() == tab {
			entries = append(entries, e)
		}
	}
	return entries
}

// handleGuideKey takes every key while the guide is open. The keys that it does not
// show do nothing, so that a slip cannot change the game or leave it.
func (m Model) handleGuideKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "esc":
		m.guide.open = false
		return m.startBotTicks()
	case "left", "h":
		m.guide = m.guide.toTab(m.guide.tab - 1)
	case "right", "l":
		m.guide = m.guide.toTab(m.guide.tab + 1)
	case "up", "k":
		m.guide = m.guide.toRow(m.guide.row - 1)
	case "down", "j":
		m.guide = m.guide.toRow(m.guide.row + 1)
	}
	return m, nil
}

// toTab selects the first yaku of a tab. Nothing changes when there is no such tab.
func (g guide) toTab(tab int) guide {
	if tab < 0 || tab >= len(text.Texts{}.GuideTabs) {
		return g
	}
	g.tab, g.row = tab, 0
	return g
}

// toRow selects a yaku of the tab, or the nearest one.
func (g guide) toRow(row int) guide {
	g.row = max(0, min(row, len(guideTab(g.tab))-1))
	return g
}

const (
	// guideWidth is the width of the window where there is room for it.
	guideWidth = 76

	// guideChrome is the number of rows around the list: the tabs, the example, and the
	// empty rows between them.
	guideChrome = 6
)

// guideRows is the length of the longest tab. All tabs have a list of the same height, so
// that the window does not change its size.
var guideRows = func() int {
	rows := 0
	for tab := range (text.Texts{}).GuideTabs {
		rows = max(rows, len(guideTab(tab)))
	}
	return rows
}()

// drawGuide draws the window above the screen that is there already. The hand of the human
// stays visible below it.
func (s screen) drawGuide() {
	s.Dim(0, 0, s.width, s.height, s.Palette)
	top, bottom := 1, s.handRow-1 // the selected tile is one row higher than the hand
	s.Fill(0, bottom, s.table, handRows+2, s.Felt)
	if s.m.pendingTransition == nil {
		s.drawPlayerHand()
	} else {
		tiles, won := s.m.finalHand(HumanSeat)
		last := -1
		if won {
			last = len(tiles) - 1
		}
		form := s.handForm(HumanSeat, s.table)
		s.drawHand((s.table-form.width)/2, s.handRow, form, tiles, last, last)
	}
	s.ClearTargets() // the window is in front of everything so far
	s.rail(s.table)
	s.keys(s.table, nil, []paint.Key{
		{Name: paint.Mark.UpDown, Label: s.t.KeySelect},
		{Name: paint.Mark.LeftRight, Label: s.t.KeyHan},
		{Name: "Y", Label: s.t.KeyClose},
	})

	width := min(guideWidth, s.table)
	height := min(guideRows+guideChrome, bottom-top-1)
	s.drawGuideWindow((s.table-width)/2, top+(bottom-top-height+1)/2, width, height)
}

func (s screen) drawGuideWindow(x, y, width, height int) {
	s.Fill(x, y, width, height, s.Rail)
	for row := range height {
		s.Text(x, y+row, paint.Mark.Bar, pen(s.Gold))
	}
	entries := guideTab(s.m.guide.tab)
	s.drawGuideTabs(x+2, y, x+width-2, len(entries))

	names := 0
	for _, e := range guideEntries {
		names = max(names, lipgloss.Width(s.t.YakuName(e.name)))
	}
	rows := height - guideChrome
	first := max(0, min(s.m.guide.row-rows/2, len(entries)-rows))
	for i := first; i < min(len(entries), first+rows); i++ {
		row, name := y+2+i-first, s.t.YakuName(entries[i].name)
		s.Target(x+2, row, names+4, 1, clickedYaku(i))
		if i != s.m.guide.row {
			s.Text(x+4, row, name, pen(s.Mid))
			continue
		}
		s.Fill(x+2, row, names+4, 1, s.RailLight)
		s.Text(x+2, row, paint.Mark.Bar, pen(s.Gold))
		s.Text(x+4, row, name, bold(s.High))
	}
	left := x + names + 8
	s.drawGuideEntry(left, y+2, x+width-2-left, entries[s.m.guide.row])
	s.drawGuideExample(x+3, y+height-handRows-1, width-4, entries[s.m.guide.row].example)
}

// drawGuideTabs draws the tabs, and the place in the list, which says that there can be
// more yaku than the list shows.
func (s screen) drawGuideTabs(x, y, right, entries int) {
	for i, tab := range s.t.GuideTabs {
		p := pen(s.Mid)
		if i == s.m.guide.tab {
			p = paint.Pen{Ink: s.OnGold, Paper: s.Gold, Bold: true}
		}
		end := s.Text(x, y, " "+tab+" ", p)
		s.Target(x, y, end-x, 1, clickedTab(i))
		x = end + 1
	}
	s.TextRight(right, y, fmt.Sprintf("%d / %d", s.m.guide.row+1, entries), pen(s.Low))
}

// drawGuideEntry draws the value and the rule of a yaku.
func (s screen) drawGuideEntry(x, y, width int, e guideEntry) {
	closed, open := e.value(s.t)
	end := s.Text(x, y, closed, bold(s.Gold))
	s.Text(end+2, y, open, pen(s.Low))
	for i, line := range wrap(s.t.YakuRules[e.name], width) {
		s.Text(x, y+2+i, line, pen(s.High))
	}
}

// drawGuideExample draws a winning hand with tiles as in a hand. The hands with kans are
// too long for that.
func (s screen) drawGuideExample(x, y, width int, example [][]tile.Tile) {
	if len(example) == 0 {
		return
	}
	tiles := 0
	for _, group := range example {
		tiles += len(group) * tileWidth
	}
	gap := min(2, (width-tiles)/max(1, len(example)-1))
	if tiles > width || gap < 1 {
		s.drawGuideKans(x, y, width, example)
		return
	}
	for _, group := range example {
		for _, t := range group {
			s.handTile(x, y, t)
			x += tileWidth
		}
		x += gap
	}
}

// drawGuideKans draws a hand with small tiles, in lines that are as long as the width
// allows.
func (s screen) drawGuideKans(x, y, width int, example [][]tile.Tile) {
	left := x
	for _, group := range example {
		if x > left && x+len(group)*tileWidth > left+width {
			x, y = left, y+1
		}
		x = s.smallTiles(x, y, group) + 1
	}
}

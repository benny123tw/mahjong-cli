package play

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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

// value is what the yaku is worth, such as 2 han · open 1.
func (e guideEntry) value(t *text.Texts) string {
	value := fmt.Sprintf(t.GuideHan, e.han)
	switch {
	case e.han == yakumanHan:
		value = t.GuideYakuman
	case e.openHan != 0 && e.openHan != e.han:
		value = fmt.Sprintf(t.GuideOpenHan, e.han, e.openHan)
	}
	if e.openHan == 0 {
		value += t.GuideClosedOnly
	}
	return value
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
		m.guide.row = max(0, m.guide.row-1)
	case "down", "j":
		m.guide.row = min(len(guideTab(m.guide.tab))-1, m.guide.row+1)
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

const (
	// guideWidth is the width of the window, which fits the smallest terminal. All
	// terminals use it, so that a rule has the same lines everywhere.
	guideWidth = 64
	guideInner = guideWidth - 4 // without the border and a space on each side

	guideRuleRows    = 2
	guideExampleRows = 2 // for the hands with kans

	// guideChrome is the number of rows around the list: the border, the tabs, the
	// line below the list, the rule, and the example.
	guideChrome = 2 + 1 + 1 + guideRuleRows + guideExampleRows

	// guideMinRows is the shortest list before the screen takes its tight form.
	guideMinRows = 8
)

// guideMaxRows is the length of the longest tab. All tabs have a list of the same
// height, so that the window does not change its size.
var guideMaxRows = func() int {
	rows := 0
	for tab := range (text.Texts{}).GuideTabs {
		rows = max(rows, len(guideTab(tab)))
	}
	return rows
}()

var guideWindowStyle = lipgloss.NewStyle().
	BorderForeground(lipgloss.Color("245")).
	Padding(0, 1).
	Width(guideWidth)

// guideBorder returns the border of the window. Like the edge of a card, it has
// ASCII characters when the terminal draws the other ones two columns wide.
func guideBorder() lipgloss.Border {
	if border := lipgloss.NormalBorder(); lipgloss.Width(border.Left) == 1 {
		return border
	}
	return lipgloss.ASCIIBorder()
}

// renderGuide draws the window in place of the table, above the human's hand.
func (m Model) renderGuide() string {
	return m.fit(func(m Model) string {
		hand, keys := m.renderGuideHand(), liveKeyStyle.Render(m.texts().GuideKeys)
		height := m.height
		if m.width == 0 { // before the first WindowSizeMsg
			_, height = tierMinSize(TierDefault)
		}
		room := height - lipgloss.Height(hand) - lipgloss.Height(keys)
		if !m.tight {
			room -= 2 // the empty rows that stack adds
		}
		rows := min(guideMaxRows, max(guideMinRows, room-guideChrome))
		return m.stack(m.renderGuideWindow(rows), hand, keys)
	})
}

// renderGuideHand draws the human's hand, which has the winning tile after a win.
func (m Model) renderGuideHand() string {
	if m.pendingTransition == nil {
		return m.renderHand()
	}
	return m.addHumanMelds(m.renderSeatHand(m.finalHand(HumanSeat)))
}

// renderGuideWindow draws the tabs, the list of yaku, and the selected yaku. The
// list shows the given number of rows.
func (m Model) renderGuideWindow(rows int) string {
	entries := guideTab(m.guide.tab)
	border := guideBorder()
	lines := []string{m.renderGuideTabs(len(entries))}
	lines = append(lines, m.renderGuideList(entries, rows)...)
	lines = append(lines,
		labelStyle.Render(strings.Repeat(border.Top, guideInner)),
		m.renderGuideEntry(entries[m.guide.row]),
	)
	return guideWindowStyle.Border(border).Render(strings.Join(lines, "\n"))
}

// renderGuideTabs draws the title, the tabs, and the place in the list, which says
// that there can be more yaku than the list shows.
func (m Model) renderGuideTabs(entries int) string {
	t := m.texts()
	parts := []string{statusStyle.Render(t.GuideTitle), " "}
	edge := strings.Repeat(" ", lipgloss.Width("‹ "))
	for i, tab := range t.GuideTabs {
		part := labelStyle.Render(edge + tab + edge)
		if i == m.guide.tab {
			part = cursorMarkStyle.Render("‹ " + tab + " ›")
		}
		parts = append(parts, part)
	}
	tabs := strings.Join(parts, "")
	place := labelStyle.Render(fmt.Sprintf("%d/%d", m.guide.row+1, entries))
	return tabs + lipgloss.PlaceHorizontal(
		guideInner-lipgloss.Width(tabs), lipgloss.Right, place,
	)
}

// renderGuideList draws the part of the list around the selected yaku. A short list
// has empty rows at its end.
func (m Model) renderGuideList(entries []guideEntry, rows int) []string {
	const mark = "▸ "
	t := m.texts()
	nameWidth := 0
	for _, e := range guideEntries {
		nameWidth = max(nameWidth, lipgloss.Width(t.YakuName(e.name)))
	}
	first := max(0, min(m.guide.row-rows/2, len(entries)-rows))
	lines := make([]string, rows)
	for i := range min(rows, len(entries)) {
		e := entries[first+i]
		prefix, style := strings.Repeat(" ", lipgloss.Width(mark)), liveKeyStyle
		if first+i == m.guide.row {
			prefix, style = mark, cursorMarkStyle
		}
		name := lipgloss.PlaceHorizontal(nameWidth+2, lipgloss.Left, t.YakuName(e.name))
		lines[i] = style.Render(prefix + name + e.value(t))
	}
	return lines
}

// renderGuideEntry draws the rule of a yaku and its example, in a fixed number of
// rows.
func (m Model) renderGuideEntry(e guideEntry) string {
	rule := liveKeyStyle.Width(guideInner).Height(guideRuleRows).
		Render(m.texts().YakuRules[e.name])
	blocks := make([]string, len(e.example))
	for i, group := range e.example {
		for _, t := range group {
			blocks[i] += m.renderer.SmallTile(t)
		}
	}
	example := strings.Join(pack(blocks, " ", guideInner), "\n")
	return rule + "\n" + lipgloss.PlaceVertical(guideExampleRows, lipgloss.Top, example)
}

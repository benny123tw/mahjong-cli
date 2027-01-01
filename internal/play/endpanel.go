package play

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// handleEndPanelKey takes every key while the panel is showing. The panel can come up
// while the player presses a key for the table, such as L to move the cursor, so only
// the keys that it shows do something.
func (m Model) handleEndPanelKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		m.pendingTransition = nil
		if m.match.IsFinished() {
			return m, nil
		}
		m.game = m.match.CurrentGame()
		m.ackText = ""
		m.peekVisible = false
		return m.settle().startBotTicks()
	case "y":
		m.guide.open = true
	case "q":
		return m, leave
	}
	return m, nil
}

// renderEndPanel renders the end-of-hand reveal panel for each outcome: ron,
// tsumo, and ryuukyoku. Returns "" when the hand is not over, or when there is no
// pending transition.
func (m Model) renderEndPanel() string {
	return m.fit(Model.drawEndPanel)
}

func (m Model) drawEndPanel() string {
	if m.game == nil || m.pendingTransition == nil {
		return ""
	}
	st, ok := m.game.State().(game.StateRoundOver)
	if !ok {
		return ""
	}
	switch o := st.Outcome.(type) {
	case game.OutcomeRon:
		return m.renderWinPanel(o.Winner, &o.Loser, o.Tile, o.Result)
	case game.OutcomeTsumo:
		return m.renderWinPanel(o.Winner, nil, o.Tile, o.Result)
	case game.OutcomeRyuukyoku:
		return m.renderRyuukyokuPanel(o)
	}
	return ""
}

// renderWinPanel formats the four-row reveal + yaku/han/fu/deltas
// breakdown for a ron or tsumo outcome. When `loser` is non-nil the
// outcome is a ron and the discarder seat is named in the header;
// otherwise the outcome is a tsumo and the header omits the from-seat
// clause.
func (m Model) renderWinPanel(
	winner game.Seat,
	loser *game.Seat,
	winTile tile.Tile,
	result *calc.Result,
) string {
	header := m.formatWinHeader(winner, loser, winTile)
	hands := make([]string, 0, 4)
	for s := range game.Seat(4) {
		hands = append(hands, m.renderSeatRow(s, ""))
	}
	rows := []string{labelStyle.Render(formatYakuList(m.texts(), result, m.screenWidth()))}
	if ura := m.game.UradoraIndicators(winner); len(ura) > 0 {
		rows = append(rows, labelStyle.Render(fmt.Sprintf(m.texts().UraDora, m.tileNames(ura))))
	}
	rows = append(rows, labelStyle.Render(formatTotals(m.texts(), result)))
	rows = append(rows, labelStyle.Render(m.deltasRow(
		m.pendingTransition.Deltas, m.pendingTransition.NewTotals,
	)))
	return m.stackPanel(header, hands, strings.Join(rows, "\n"))
}

// renderRyuukyokuPanel formats the four-row reveal + tenpai/noten labels
// + deltas for an exhaustive draw. The tag of a seat says whether it appears in
// TenpaiPlayers.
func (m Model) renderRyuukyokuPanel(o game.OutcomeRyuukyoku) string {
	tenpai := tenpaiSet(o.TenpaiPlayers)
	hands := make([]string, 0, 4)
	for s := range game.Seat(4) {
		tag := m.texts().Noten
		if tenpai[s] {
			tag = m.texts().Tenpai
		}
		hands = append(hands, m.renderSeatRow(s, tag))
	}
	return m.stackPanel(m.texts().Ryuukyoku, hands, labelStyle.Render(m.deltasRow(
		m.pendingTransition.Deltas, m.pendingTransition.NewTotals,
	)))
}

// stackPanel joins the parts of the reveal panel. Hands without boxes also get
// empty rows between them. All hands get the same width, because View centres
// each row on its own.
func (m Model) stackPanel(header string, hands []string, result string) string {
	block := lipgloss.JoinVertical(lipgloss.Left, hands...)
	if m.renderer.Boxed() {
		hands = []string{block}
	}
	for i, hand := range hands {
		hands[i] = lipgloss.PlaceHorizontal(lipgloss.Width(block), lipgloss.Left, hand)
	}
	parts := append([]string{statusStyle.Render(header)}, hands...)
	return m.stack(append(parts, result, m.renderKeys(m.endPanelKeys(), "   "))...)
}

func tenpaiSet(seats []game.Seat) [4]bool {
	var set [4]bool
	for _, s := range seats {
		if int(s) < 4 {
			set[s] = true
		}
	}
	return set
}

func (m Model) formatWinHeader(
	winner game.Seat,
	loser *game.Seat,
	winTile tile.Tile,
) string {
	t, name, tileName := m.texts(), m.playerName(winner), m.tileName(winTile)
	switch {
	case loser == nil:
		return fmt.Sprintf(t.Tsumo, name, tileName)
	case m.isChankan():
		return fmt.Sprintf(t.Chankan, name, tileName, m.playerName(*loser))
	}
	return fmt.Sprintf(t.Ron, name, tileName, m.playerName(*loser))
}

// isChankan reports whether the hand ended with a ron on the tile of a kan.
func (m Model) isChankan() bool {
	st, _ := m.game.State().(game.StateRoundOver)
	ron, _ := st.Outcome.(game.OutcomeRon)
	return ron.Chankan
}

// finalHand returns the concealed tiles of a seat at the end of the hand, and the
// winning tile, which is nil unless the seat won. After a ron, the engine does not have
// the winning tile in the hand of the winner. After a chankan, it still has it in the
// hand of the seat that declared the kan.
func (m Model) finalHand(s game.Seat) ([]tile.Tile, *tile.Tile) {
	tiles := slices.Clone(m.game.Hand(s))
	st, _ := m.game.State().(game.StateRoundOver)
	switch o := st.Outcome.(type) {
	case game.OutcomeTsumo:
		if s == o.Winner {
			return tiles, &o.Tile
		}
	case game.OutcomeRon:
		if s == o.Winner {
			return append(tiles, o.Tile), &o.Tile
		}
		if o.Chankan && s == o.Loser {
			if i := slices.Index(tiles, o.Tile); i >= 0 {
				tiles = slices.Delete(tiles, i, i+1)
			}
		}
	}
	return tiles, nil
}

// renderSeatRow renders one row of the reveal panel: label, face-up hand, and
// open melds, then the tag, if any. It marks the row of the winner and highlights the
// winning tile.
//
// A hand of 14 tiles leaves 8 of 64 columns, so the tight form puts the label and
// the tag under each other, beside the tiles.
func (m Model) renderSeatRow(s game.Seat, tag string) string {
	t := m.texts()
	tiles, winTile := m.finalHand(s)
	win := t.Win + " " // without brackets, because [W] on a meld means a tile from West
	prefix, style := strings.Repeat(" ", lipgloss.Width(win)), lipgloss.NewStyle()
	if winTile != nil {
		prefix, style = win, style.Bold(true)
	}
	var label string
	if m.tight {
		switch { // only a win has a prefix and only a draw has tags
		case s != HumanSeat:
		case tag == "":
			tag = t.You
		default:
			prefix = t.You
		}
		width := lipgloss.Width(widest(append(t.Winds[:], t.Win, t.You, t.Tenpai, t.Noten)...)) + 1
		label = style.Width(width).Render(prefix + "\n" + m.windName(s) + "\n" + tag)
		tag = ""
	} else {
		label = style.Render(prefix) + style.Render(m.playerColumn(s)) + "  "
	}
	if tag != "" {
		tag = "  " + labelStyle.Render(tag)
	}
	room := m.screenWidth() - lipgloss.Width(label) - lipgloss.Width(tag)
	hand := m.addMelds(s, m.renderSeatHand(tiles, winTile), "  ", room)
	return lipgloss.JoinHorizontal(lipgloss.Top, label, hand, tag)
}

// renderSeatHand renders the tiles face-up, sorted by ID. It highlights one
// tile that equals winTile.
func (m Model) renderSeatHand(tiles []tile.Tile, winTile *tile.Tile) string {
	tiles = slices.Clone(tiles)
	slices.SortStableFunc(tiles, func(a, b tile.Tile) int { return cmp.Compare(a.ID, b.ID) })
	winIdx := -1
	if winTile != nil {
		winIdx = slices.Index(tiles, *winTile)
	}
	cells := make([]string, 0, len(tiles))
	for i, t := range tiles {
		cells = append(cells, m.renderer.Tile(t, i == winIdx))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

// formatYakuList lists the yaku, the dora, and their han, in lines of at most
// width columns. A yakuman has a fixed value, so its han are left out.
func formatYakuList(t *text.Texts, r *calc.Result, width int) string {
	if r == nil || len(r.YakuMatches) == 0 {
		return t.NoYaku
	}
	var parts []string
	for _, y := range r.YakuMatches {
		name := t.YakuName(y.Name)
		if r.Award.Tier == score.TierYakuman {
			parts = append(parts, name)
		} else {
			parts = append(parts, fmt.Sprintf("%s %d", name, y.Han))
		}
	}
	if r.DoraHan > 0 {
		parts = append(parts, fmt.Sprintf(t.Dora, r.DoraHan))
	}
	parts[0] = fmt.Sprintf(t.Yaku, parts[0])
	return strings.Join(pack(parts, " · ", width), "\n")
}

// formatTotals renders the numbers that lead to the points.
func formatTotals(t *text.Texts, r *calc.Result) string {
	switch {
	case r == nil:
		return fmt.Sprintf(t.Totals, 0, 0, 0)
	case r.Award.Tier == score.TierYakuman:
		return fmt.Sprintf(t.Yakuman, r.Award.Base)
	}
	return fmt.Sprintf(t.Totals, r.Han, r.Fu, r.Award.Base)
}

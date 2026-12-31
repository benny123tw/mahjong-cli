package play

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// endPanelFooter is the single-key terminator hint shown in place of the
// action footer while the end-of-hand reveal panel is active. Pressing any
// key advances to the next hand (or to the standings screen on hanchan-end
// or tobi).
const endPanelFooter = "[Any key — Continue]"

// winnerRowPrefix marks the winning seat in the reveal panel. The prefix
// is rendered before the seat label and bold-styled together with the
// label so the winner row is visually distinct from the others. It has no
// brackets, because [W] on a meld means a tile from West.
const winnerRowPrefix = "WIN "

// nonWinnerRowPrefix is whitespace of the same width as winnerRowPrefix so
// non-winner rows stay vertically aligned with the winner row's label.
const nonWinnerRowPrefix = "    "

// renderEndPanel renders the enriched end-of-hand reveal panel for the
// supported outcome variants (ron, tsumo, ryuukyoku). Returns "" when the
// model is not in a hand-end state, when the underlying state is not a
// supported outcome variant, or when there is no pending transition — the
// caller falls back to its existing minimal rendering in those cases.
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
	hands := m.renderRevealRows(winner, loser, winTile, m.isChankan())
	rows := []string{labelStyle.Render(formatYakuList(result, m.screenWidth()))}
	if ura := m.game.UradoraIndicators(winner); len(ura) > 0 {
		rows = append(rows, labelStyle.Render("Ura-dora: "+tileNames(ura)))
	}
	rows = append(rows, labelStyle.Render(formatTotals(result)))
	rows = append(rows, labelStyle.Render(m.deltasRow(
		m.pendingTransition.Deltas, m.pendingTransition.NewTotals,
	)))
	return m.stackPanel(header, hands, strings.Join(rows, "\n"))
}

// renderRyuukyokuPanel formats the four-row reveal + tenpai/noten labels
// + deltas for an exhaustive draw. Each seat's row gets a `tenpai` or
// `noten` tag based on whether the seat appears in TenpaiPlayers.
func (m Model) renderRyuukyokuPanel(o game.OutcomeRyuukyoku) string {
	tenpai := tenpaiSet(o.TenpaiPlayers)
	hands := make([]string, 0, 4)
	for s := range game.Seat(4) {
		tag := "noten"
		if tenpai[s] {
			tag = "tenpai"
		}
		hands = append(hands, m.renderSeatRow(s, m.game.Hand(s), nil, tag))
	}
	return m.stackPanel("RYUUKYOKU", hands, labelStyle.Render(m.deltasRow(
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
	return m.stack(append(parts, result, liveKeyStyle.Render(endPanelFooter))...)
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
	kind := "RON"
	if loser == nil {
		kind = "TSUMO"
	}
	if m.isChankan() {
		kind = "CHANKAN RON"
	}
	tileStr := winTile.String()
	if loser != nil {
		return fmt.Sprintf(
			"%s — %s wins on %s from %s",
			kind, m.playerName(winner), tileStr, m.playerName(*loser),
		)
	}
	return fmt.Sprintf("%s — %s wins on %s", kind, m.playerName(winner), tileStr)
}

// isChankan reports whether the hand ended with a ron on the tile of a kan.
func (m Model) isChankan() bool {
	st, _ := m.game.State().(game.StateRoundOver)
	ron, _ := st.Outcome.(game.OutcomeRon)
	return ron.Chankan
}

// renderRevealRows builds the four seat-rows of the win panel. After a ron, the
// winning tile is not in the winner's hand yet. After a chankan, it is still in
// the hand of the seat that declared the kan.
func (m Model) renderRevealRows(
	winner game.Seat,
	loser *game.Seat,
	winTile tile.Tile,
	chankan bool,
) []string {
	rows := make([]string, 0, 4)
	for s := range game.Seat(4) {
		tiles := slices.Clone(m.game.Hand(s))
		if s == winner {
			if loser != nil {
				tiles = append(tiles, winTile)
			}
			rows = append(rows, m.renderSeatRow(s, tiles, &winTile, ""))
			continue
		}
		if chankan && s == *loser {
			if i := slices.Index(tiles, winTile); i >= 0 {
				tiles = slices.Delete(tiles, i, i+1)
			}
		}
		rows = append(rows, m.renderSeatRow(s, tiles, nil, ""))
	}
	return rows
}

// renderSeatRow renders one row of the reveal panel: label, face-up hand, and
// open melds, then the tag, if any. winTile is nil unless the seat won. It marks
// the row and highlights that tile.
//
// A hand of 14 tiles leaves 8 of 64 columns, so the tight form puts the label and
// the tag under each other, beside the tiles.
func (m Model) renderSeatRow(
	s game.Seat,
	tiles []tile.Tile,
	winTile *tile.Tile,
	tag string,
) string {
	prefix, style := nonWinnerRowPrefix, lipgloss.NewStyle()
	if winTile != nil {
		prefix, style = winnerRowPrefix, style.Bold(true)
	}
	var label string
	if m.tight {
		switch { // only a win has a prefix and only a draw has tags
		case s != HumanSeat:
		case tag == "":
			tag = humanMark
		default:
			prefix = humanMark
		}
		label = style.Width(len("tenpai ")).Render(prefix + "\n" + m.windName(s) + "\n" + tag)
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
func formatYakuList(r *calc.Result, width int) string {
	if r == nil || len(r.YakuMatches) == 0 {
		return "Yaku: (none)"
	}
	var parts []string
	for _, y := range r.YakuMatches {
		if r.Award.Tier == score.TierYakuman {
			parts = append(parts, y.Name)
		} else {
			parts = append(parts, fmt.Sprintf("%s %d", y.Name, y.Han))
		}
	}
	if r.DoraHan > 0 {
		parts = append(parts, fmt.Sprintf("Dora %d", r.DoraHan))
	}
	parts[0] = "Yaku: " + parts[0]
	return strings.Join(pack(parts, " · ", width), "\n")
}

// formatTotals renders the numbers that lead to the points.
func formatTotals(r *calc.Result) string {
	switch {
	case r == nil:
		return "Han 0 · Fu 0 · Base 0"
	case r.Award.Tier == score.TierYakuman:
		return fmt.Sprintf("Yakuman · Base %d", r.Award.Base)
	}
	return fmt.Sprintf("Han %d · Fu %d · Base %d", r.Han, r.Fu, r.Award.Base)
}

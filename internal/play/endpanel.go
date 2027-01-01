package play

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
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
		m.showHands = false
		if m.match.IsFinished() {
			return m, nil
		}
		m.game = m.match.CurrentGame()
		m.ackText = ""
		m.peekVisible = false
		return m.settle().startBotTicks()
	case "v":
		m.showHands = !m.showHands
	case "y":
		m.guide.open = true
	case "q":
		return m, leave
	}
	return m, nil
}

// panelWidth is the widest that the end-of-hand panel and the standings get.
const panelWidth = 76

// panel returns the first column and the width of a panel in the middle of the screen.
func (s screen) panel() (x, width int) {
	width = min(panelWidth, s.width-2)
	return (s.width - width) / 2, width
}

func (s screen) drawEndPanel() {
	st, _ := s.m.game.State().(game.StateRoundOver)
	s.Fill(0, 0, s.width, 1, s.Rail)
	s.headerDora(s.Text(1, 0, s.m.handName(), bold(s.Gold)))
	s.rail(s.width)

	folded := false
	switch o := st.Outcome.(type) {
	case game.OutcomeRon:
		word := s.t.Ron
		if o.Chankan {
			word = s.t.Chankan
		}
		how := fmt.Sprintf(s.t.WinFrom, s.m.tileName(o.Tile), s.m.placeName(o.Loser))
		folded = s.drawWin(word, how, o.Winner, o.Result)
	case game.OutcomeTsumo:
		how := fmt.Sprintf(s.t.WinOn, s.m.tileName(o.Tile))
		folded = s.drawWin(s.t.Tsumo, how, o.Winner, o.Result)
	case game.OutcomeRyuukyoku:
		s.drawDraw(o)
	}

	next := paint.Key{Name: enterKey, Label: s.t.KeyNextHand, Hot: true}
	if s.m.match.IsFinished() {
		next.Label = s.t.KeyStandings
	}
	hints := []paint.Key{{Name: "Y", Label: s.t.KeyYaku}, {Name: "Q", Label: s.t.KeyQuit}}
	if folded {
		hints = slices.Insert(hints, 0, paint.Key{Name: "V", Label: s.t.KeyHands})
	}
	s.keys(s.width, []paint.Key{next}, hints)
}

const stampRows = 3

// drawWin draws the result of a hand that somebody won: how, the hand, its yaku, and the
// points of all seats. It reports whether the hands of the others need a key of their own,
// because there is no room for them.
func (s screen) drawWin(word, how string, winner game.Seat, result *calc.Result) (folded bool) {
	x, width := s.panel()
	tableWidth := min(width/2+8, width-pondWidth-4)
	listWidth := width - tableWidth - 2

	room := s.railRow - 1                      // without the header
	const fixed = stampRows + 1 + handRows + 1 // the winning tile is one row higher
	list := s.m.yakuList(result, listWidth, room-fixed-1)
	body := max(len(list)+2, 2*4-1)

	var others []game.Seat
	for seat := range game.Seat(4) {
		if seat != winner {
			others = append(others, seat)
		}
	}
	hands, pitch := 0, 2
	for _, seat := range others {
		hands += len(s.seatTiles(seat, width-nameWidth))
	}
	if fixed+body+1+hands*pitch > room {
		pitch = 1
	}
	folded = fixed+body+1+hands*pitch > room
	content, gap := fixed+body, 1
	if !folded {
		content += 1 + hands*pitch
	}
	if content < room { // the winning tile does not touch the points
		content, gap = content+1, 2
	}

	y := 1 + (room-content)/2
	s.drawWinHead(x, y, width, word, how, winner, result)
	y += stampRows + gap
	tiles, _ := s.m.finalHand(winner)
	last := len(tiles) - 1
	form := s.handForm(winner, s.width)
	s.drawHand(max(0, min(x, s.width-form.width)), y, form, tiles, last, last)
	y += handRows + 1

	if folded && s.m.showHands {
		s.drawOthers(x, y+1, width, 1, others)
		return folded
	}
	s.drawYaku(x, y, listWidth, body, list, result)
	s.drawScores(x+width-tableWidth, y, tableWidth, 2, s.m.byWind(), func(seat game.Seat) bool {
		return seat == winner
	})
	if !folded {
		s.drawOthers(x, y+body+1, width, pitch, others)
	}
	return folded
}

// drawWinHead draws the seal, who won, and the points.
func (s screen) drawWinHead(
	x, y, width int, word, how string, winner game.Seat, result *calc.Result,
) {
	left := s.stamp(x, y, word) + 2
	end := s.Text(left, y, s.m.playerName(winner), bold(s.High))
	end = max(end, s.Text(left, y+1, how, pen(s.Mid)))
	if ura := s.m.game.UradoraIndicators(winner); len(ura) > 0 {
		column := s.Text(left, y+2, s.t.UraDora+" ", pen(s.Mid))
		s.smallTiles(column, y+2, ura)
		end = max(end, column+len(ura)*tileWidth)
	}
	if result == nil {
		return
	}
	points := strconv.Itoa(result.Award.Total)
	right := x + width
	s.TextRight(right, y+stampRows-1, s.t.Points, bold(s.Gold))
	right -= lipgloss.Width(s.t.Points) + 1
	if right-paint.PixelWidth(points) <= end { // five indicators in a narrow terminal
		s.TextRight(right, y+stampRows-1, points, bold(s.Gold))
		return
	}
	s.Pixels(right-paint.PixelWidth(points), y, points, s.Gold)
}

// yakuLine is a yaku or the dora, and its han.
type yakuLine struct{ name, value string }

// yakuList lists the yaku, and the dora. In a list with more than the given number of rows,
// short lines share a row. A yakuman has a fixed value, so its han are left out.
func (m Model) yakuList(r *calc.Result, width, rows int) []yakuLine {
	t := m.texts()
	if r == nil || len(r.YakuMatches) == 0 {
		return []yakuLine{{name: t.NoYaku}}
	}
	var lines []yakuLine
	for _, y := range r.YakuMatches {
		line := yakuLine{name: t.YakuName(y.Name)}
		if r.Award.Tier != score.TierYakuman {
			line.value = fmt.Sprintf(t.Han, y.Han)
		}
		lines = append(lines, line)
	}
	if r.DoraHan > 0 {
		lines = append(lines, yakuLine{t.Dora, fmt.Sprintf(t.Han, r.DoraHan)})
	}
	if len(lines)+2 <= rows {
		return lines
	}
	parts := make([]string, len(lines))
	for i, line := range lines {
		parts[i] = line.name + " " + line.value
	}
	lines = nil
	for _, part := range pack(parts, "  ", width) {
		lines = append(lines, yakuLine{name: part})
	}
	return lines
}

// drawYaku draws the list of the yaku, and their sum in the last of the rows.
func (s screen) drawYaku(x, y, width, rows int, list []yakuLine, result *calc.Result) {
	for i, line := range list {
		end := s.Text(x, y+i, line.name, pen(s.High)) + 1
		if line.value == "" {
			continue
		}
		right := x + width
		s.TextRight(right, y+i, line.value, pen(s.Mid))
		right -= lipgloss.Width(line.value) + 1
		for column := end + (end-x)%2; column < right; column += 2 {
			s.Text(column, y+i, paint.Mark.Leader, pen(s.FeltLight))
		}
	}
	if result == nil {
		return
	}
	last := y + rows - 1
	if result.Award.Tier != score.TierYakuman {
		s.Text(x, last, fmt.Sprintf(s.t.HanFu, result.Han, result.Fu), pen(s.Mid))
	}
	if limit := limitName(s.t, result.Award.Tier); limit != "" {
		s.TextRight(x+width, last, limit, bold(s.Gold))
	}
}

// limitName returns the name of a limit, or "" for a hand below mangan.
func limitName(t *text.Texts, tier score.Tier) string {
	if tier == score.TierNormal {
		return ""
	}
	return t.Limits[min(int(tier-score.TierMangan), len(t.Limits)-1)]
}

// byWind returns the seats from East to North.
func (m Model) byWind() []game.Seat {
	seats := make([]game.Seat, 4)
	for seat := range game.Seat(4) {
		seats[m.windIndex(seat)] = seat
	}
	return seats
}

// drawScores draws a row for each seat: what the hand changed, the points, and the rank.
func (s screen) drawScores(
	x, y, width, pitch int, seats []game.Seat, marked func(game.Seat) bool,
) {
	for _, seat := range seats {
		p := pen(s.Mid)
		if marked(seat) {
			p = bold(s.High)
			s.Fill(x, y, width, 1, s.FeltDark)
			s.Text(x, y, paint.Mark.Bar, pen(s.Gold))
		}
		s.Text(x+2, y, s.m.playerMark(seat), p)
		s.drawScore(x+width-1, y, seat, p)
		y += pitch
	}
}

// drawScore writes the numbers of a seat so that they end before the column right.
func (s screen) drawScore(right, y int, seat game.Seat, p paint.Pen) {
	delta := s.m.pendingTransition.Deltas[seat]
	change, ink := "0", s.Low
	switch {
	case delta > 0:
		change, ink = fmt.Sprintf("%+d", delta), s.Gold
	case delta < 0:
		change, ink = strconv.Itoa(delta), s.Loss
	}
	rank := slices.Index(s.m.ranking(), seat)
	s.TextRight(right, y, s.t.Ranks[rank], pen(s.Low))
	s.TextRight(right-5, y, strconv.Itoa(s.m.score(seat)), p)
	s.TextRight(right-12, y, change, pen(ink))
}

// nameWidth is the room for the name of a seat before its tiles.
const nameWidth = 11

// seatTiles returns the lines with the tiles of a seat: its hand, and then each meld after
// an empty column.
func (s screen) seatTiles(seat game.Seat, width int) [][][]tile.Tile {
	hand, _ := s.m.finalHand(seat)
	lines := [][][]tile.Tile{{hand}}
	used := len(hand) * tileWidth
	for _, meld := range s.m.game.Melds(seat) {
		need := 1 + len(meld.Tiles)*tileWidth
		if used+need > width {
			lines, used = append(lines, nil), 0
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], meld.Tiles)
		used += need
	}
	return lines
}

// drawOthers draws the hands of seats and returns the row after them.
func (s screen) drawOthers(x, y, width, pitch int, seats []game.Seat) {
	for _, seat := range seats {
		s.Text(x, y, s.m.playerMark(seat), pen(s.Mid))
		y = s.drawSeatTiles(x+nameWidth, y, width-nameWidth, pitch, seat)
	}
}

// drawSeatTiles draws the tiles of a seat at the end of a hand, and returns the row after
// them.
func (s screen) drawSeatTiles(x, y, width, pitch int, seat game.Seat) int {
	for _, line := range s.seatTiles(seat, width) {
		column := x
		for _, group := range line {
			for _, t := range group {
				s.smallTile(column, y, t, s.Ivory)
				if pitch > 1 {
					s.thickness(column, y+1)
				}
				column += tileWidth
			}
			column++
		}
		y += pitch
	}
	return y
}

// drawDraw draws the result of a hand without a winner: each seat with its points and its
// hand.
func (s screen) drawDraw(o game.OutcomeRyuukyoku) {
	x, width := s.panel()
	tiles := 0
	for seat := range game.Seat(4) {
		tiles += len(s.seatTiles(seat, width-2))
	}
	room := s.railRow - 1
	content, pitch := stampRows+1+4+tiles, 1 // and a row with the points for each seat
	if content+tiles+3 <= room {
		content, pitch = content+tiles, 2
	}
	gap := min(2, max(0, room-content)/4)
	content += 4*gap - min(gap, 1)

	y := 1 + max(0, room-content)/2
	left := s.stamp(x, y, s.t.Ryuukyoku) + 2
	s.Text(left, y+1, s.t.WallIsOver, pen(s.Mid))
	y += stampRows + 1
	for _, seat := range s.m.byWind() {
		p, state, ink := pen(s.Mid), s.t.Noten, s.Low
		if slices.Contains(o.TenpaiPlayers, seat) {
			p, state, ink = bold(s.High), s.t.Tenpai, s.Gold
			s.Text(x, y, paint.Mark.Bar, pen(s.Gold))
		}
		s.Text(x+2, y, s.m.playerMark(seat), p)
		s.Text(x+2+nameWidth+2, y, state, pen(ink))
		s.drawScore(x+width, y, seat, p)
		y = s.drawSeatTiles(x+2, y+1, width-2, pitch, seat) + gap
	}
}

// finalHand returns the concealed tiles of a seat at the end of the hand, and whether the
// seat won. The winning tile is then the last one. After a ron, the engine does not have it
// in the hand of the winner. After a chankan, it still has it in the hand of the seat that
// declared the kan.
func (m Model) finalHand(s game.Seat) (tiles []tile.Tile, won bool) {
	tiles = slices.Clone(m.game.Hand(s))
	slices.SortStableFunc(tiles, func(a, b tile.Tile) int { return cmp.Compare(a.ID, b.ID) })
	without := func(t tile.Tile) []tile.Tile {
		if i := slices.Index(tiles, t); i >= 0 {
			return slices.Delete(tiles, i, i+1)
		}
		return tiles
	}
	st, _ := m.game.State().(game.StateRoundOver)
	switch o := st.Outcome.(type) {
	case game.OutcomeTsumo:
		if s == o.Winner {
			return append(without(o.Tile), o.Tile), true
		}
	case game.OutcomeRon:
		if s == o.Winner {
			return append(tiles, o.Tile), true
		}
		if o.Chankan && s == o.Loser {
			return without(o.Tile), false
		}
	}
	return tiles, false
}

// drawStandings draws the end of a match: the seats by their points, and why it is over.
func (s screen) drawStandings() {
	t := s.t
	title, reason := t.HanchanOver, t.ReasonHanchan
	if s.m.match.Options().EastOnly {
		title, reason = t.EastOnlyOver, t.ReasonEastOnly
	}
	if o := s.m.match.FinalOutcome(); o.Reason == "tobi" {
		reason = fmt.Sprintf(t.ReasonTobi, s.m.playerName(o.BustSeat))
	}

	width := min(52, s.width-4)
	x := (s.width - width) / 2
	y := max(1, (s.railRow-stampRows-2-4*2)/2)
	left := s.stamp(x, y, t.Final) + 2
	s.Text(left, y, title, bold(s.High))
	s.Text(left, y+2, reason, pen(s.Mid))
	y += stampRows + 2
	for rank, seat := range s.m.ranking() {
		p := pen(s.Mid)
		if seat == HumanSeat {
			p = bold(s.High)
			s.Fill(x, y, width, 1, s.FeltDark)
			s.Text(x, y, paint.Mark.Bar, pen(s.Gold))
		}
		s.Text(x+3, y, t.Ranks[rank], bold(s.Gold))
		s.Text(x+10, y, s.m.playerMark(seat), p)
		s.TextRight(x+width-3, y, strconv.Itoa(s.m.score(seat)), p)
		y += 2
	}
	s.rail(s.width)
	s.keys(s.width, []paint.Key{{Name: "Q", Label: t.KeyQuit, Hot: true}}, nil)
}

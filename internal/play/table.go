package play

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strconv"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func (s screen) drawTable() {
	t, g := s.t, s.m.game
	var honba, sticks int
	if s.m.match != nil {
		honba, sticks = s.m.match.Honba(), s.m.match.RiichiSticks()
	}
	s.header(
		s.m.handName(),
		fmt.Sprintf(t.Honba, honba),
		fmt.Sprintf(t.Sticks, sticks),
		fmt.Sprintf(t.Wall, g.Wall().LiveRemaining()),
	)

	marks := s.m.pondMarks()
	wide := (s.table - 1 - s.pond) / tileWidth // the last row goes on to the right
	s.drawToimen()
	s.drawPond(game.SeatNorth, marks, pondPlace{s.pond, s.topRow, pondRows, wide, s.pitch})
	s.drawSide(game.SeatEast, marks, s.console-pondWidth-1, s.console-pondWidth-2-s.sideHands)
	right := s.console + s.consoleWidth + 1
	s.drawSide(game.SeatWest, marks, right, right+pondWidth+1)
	s.drawConsole()
	s.drawPond(HumanSeat, marks, pondPlace{s.pond, s.ownRow, pondRows, wide, s.pitch})
	s.drawPlayerHand()
	s.drawActions()
	if s.table < s.width {
		s.drawSidebar()
	}
}

// drawToimen draws the hand of the seat on the far side, and its melds beside it.
func (s screen) drawToimen() {
	const gap = 2
	width := len(s.m.game.Hand(game.SeatNorth)) * lipgloss.Width(paint.Mark.Back)
	melds := s.m.game.Melds(game.SeatNorth)
	x := (s.table - width) / 2
	lines := [][]game.Meld{melds}
	if room := s.table - 1 - width - gap; len(melds) > 0 {
		if meldsWidth(melds) > room {
			lines = [][]game.Meld{melds[:len(melds)/2], melds[len(melds)/2:]}
		}
		x = max(0, min(x, room-max(meldsWidth(lines[0]), meldsWidth(lines[len(lines)-1]))))
	}
	s.drawBacks(x, s.backsRow, len(s.m.game.Hand(game.SeatNorth)))
	for i, line := range lines {
		s.drawMelds(x+width+gap, s.backsRow+i, line, s.tall && i == len(lines)-1)
	}
}

// drawBacks draws tiles that stand in a row with their backs to the human.
func (s screen) drawBacks(x, y, count int) {
	width := lipgloss.Width(paint.Mark.Back)
	for i := range count {
		ink := s.Back
		if i%2 == 1 {
			ink = s.BackAlt
		}
		s.Text(x+i*width, y, paint.Mark.Back, pen(ink))
		if s.tall {
			for column := range width {
				s.Half(x+i*width+column, 2*(y+1), s.BackDark)
			}
		}
	}
}

// drawSide draws a seat beside the console: its pond, its melds below that, and its hand
// at the edge of the table.
func (s screen) drawSide(seat game.Seat, marks pondMarks, x, handX int) {
	melds := s.m.game.Melds(seat)
	zone := s.sideZone(len(s.m.Pond(seat)), len(melds))
	s.drawPond(seat, marks, pondPlace{x, s.consoleRow, zone.rows, pondTiles, zone.pitch})
	for i, meld := range melds {
		s.drawMelds(x, zone.meldRow+i*zone.meldPitch, []game.Meld{meld}, zone.meldPitch > 1)
	}

	half := 1 // the length of a tile in half rows
	if s.tall {
		half = 2
	}
	held := len(s.m.game.Hand(seat))
	first := 2*s.consoleRow + consoleRows - held*half/2
	apart := true // the tiles have two shades
	if !paint.Blocks {
		first -= first % 2
		apart = s.tall // or two tiles share a cell
	}
	for row := range held * half {
		ink := s.Back
		if apart && row/half%2 == 1 {
			ink = s.BackAlt
		}
		for column := range s.sideHands {
			s.block(handX+column, first+row, ink)
		}
	}
}

// block paints half a cell, or the whole one in a terminal without block characters.
func (s screen) block(x, row int, ink color.Color) {
	if paint.Blocks {
		s.Half(x, row, ink)
		return
	}
	s.Fill(x, row/2, 1, 1, ink)
}

// pondMarks says which discards stand out.
type pondMarks struct {
	riichi [4]int // index in the pond of each seat, -1 for none
	newest game.Seat
	isNew  bool // the last thing that happened was a discard
}

func (m Model) pondMarks() pondMarks {
	marks := pondMarks{riichi: [4]int{-1, -1, -1, -1}}
	var size [4]int
	for _, move := range m.game.Moves() {
		marks.isNew = false
		switch move.Kind {
		case game.MoveDiscard, game.MoveRiichi:
			if move.Kind == game.MoveRiichi {
				marks.riichi[move.Seat] = size[move.Seat]
			}
			size[move.Seat]++
			marks.newest, marks.isNew = move.Seat, true
		case game.MoveChi, game.MovePon, game.MoveMinkan:
			// When this is the riichi tile, the next discard takes its place in the
			// pond, and it is turned in its stead.
			size[move.From]--
		}
	}
	if st, ok := m.game.State().(game.StateAwaitingClaims); ok {
		marks.newest, marks.isNew = st.Discarder, true
	}
	return marks
}

// pondPlace is the room for a pond. A row has pondTiles tiles, and the last one can have
// more.
type pondPlace struct {
	x, y, rows, last, pitch int
}

// drawPond draws the discards of a seat. Without room for all of them, the oldest ones
// become a number.
func (s screen) drawPond(seat game.Seat, marks pondMarks, place pondPlace) {
	tiles := s.m.Pond(seat)
	hidden := 0
	if room := (place.rows-1)*pondTiles + place.last; len(tiles) > room {
		hidden = len(tiles) - room + 1
		s.Text(place.x, place.y, fmt.Sprintf("+%d", hidden), pen(s.Mid))
	}
	for i := hidden; i < len(tiles); i++ {
		slot := i
		if hidden > 0 {
			slot = i - hidden + 1
		}
		row := min(slot/pondTiles, place.rows-1)
		x, y := place.x+(slot-row*pondTiles)*tileWidth, place.y+row*place.pitch
		paper := s.Ivory
		switch {
		case marks.isNew && marks.newest == seat && i == len(tiles)-1:
			paper = s.Gold
		case place.pitch == 1 && row%2 == 1:
			paper = s.IvoryAlt // sets the rows apart
		}
		s.smallTile(x, y, tiles[i], paper)
		if i == marks.riichi[seat] {
			s.Text(x, y, paint.Mark.Bar, bold(s.Alert))
		}
		if place.pitch > 1 {
			s.thickness(x, y+1)
		}
	}
}

// meldMark is the width of the mark in a meld that says where a tile came from.
const meldMark = 2

// meldsWidth is the width of melds in one line.
func meldsWidth(melds []game.Meld) int {
	width := -1
	for _, meld := range melds {
		width += meldMark + len(meld.Tiles)*tileWidth + 1
	}
	return max(0, width)
}

// drawMelds draws melds in one line. The wind of the seat that a tile came from is in
// front of it.
func (s screen) drawMelds(x, y int, melds []game.Meld, thick bool) {
	for _, meld := range melds {
		called := calledTileIndex(meld)
		if called < 0 {
			s.TextRight(x+meldMark, y, s.t.AnkanMark, pen(s.Mid))
			x += meldMark
		}
		for i, t := range meld.Tiles {
			paper := s.Ivory
			if i == called {
				paper = s.IvoryAlt
				s.TextRight(x+meldMark, y, s.m.windMark(meld.From), pen(s.Mid))
				x += meldMark
			}
			s.smallTile(x, y, t, paper)
			if thick {
				s.thickness(x, y+1)
			}
			x += tileWidth
		}
		x++
	}
}

// calledTileIndex returns the index within meld.Tiles of the tile that the seat grabbed
// last, which has the mark of its source in front of it. It is -1 for an ankan.
//
// Tile positions follow how the engine constructs each meld kind:
//   - Pon         [d, d, d]              → called at idx 0
//   - Chi         [c1, c2, d]            → called at idx 2 (last)
//   - Minkan      [d, c1, c2, c3]        → called at idx 0
//   - Shouminkan  [d, d, d, upgrade]     → newest grab at idx 3 (upgrade)
//   - Ankan       (concealed)            → -1
func calledTileIndex(meld game.Meld) int {
	switch meld.Kind {
	case game.MeldPon:
		return 0
	case game.MeldChi:
		return len(meld.Tiles) - 1
	case game.MeldKan:
		switch meld.KanKind {
		case game.KanMinkan:
			return 0
		case game.KanShouminkan:
			return len(meld.Tiles) - 1
		}
	}
	return -1
}

// drawConsole draws the box in the middle of the table. Its frame is the wall.
func (s screen) drawConsole() {
	x, y, width := s.console, s.consoleRow, s.consoleWidth
	s.Fill(x+1, y+1, width-2, consoleRows-2, s.Screen)
	s.drawWall(x, y, width)
	s.TextCenter(x, width, y+3, s.m.handName(), bold(s.Gold))

	active := s.m.activeSeat()
	lamp := func(seat game.Seat) (string, paint.Pen) {
		switch {
		case seat == active:
			return s.m.windMark(seat), paint.Pen{Ink: s.OnGold, Paper: s.Gold, Bold: true}
		case s.m.windIndex(seat) == 0:
			return s.m.windMark(seat), bold(s.Alert)
		}
		return s.m.windMark(seat), bold(s.Mid)
	}
	score := func(seat game.Seat) string { return strconv.Itoa(s.m.score(seat)) }
	// inRow writes the wind and the points of a seat in one row.
	inRow := func(seat game.Seat, shift, row int) (end int) {
		mark, p := lamp(seat)
		text := " " + score(seat)
		left := x + shift + (width-lipgloss.Width(mark+text))/2
		return s.Text(s.Text(left, row, mark, p), row, text, bold(s.High))
	}

	if width < pondWidth {
		for _, side := range []struct {
			seat       game.Seat
			shift, row int
		}{
			{game.SeatNorth, 0, 1},
			{game.SeatEast, -1, 2},
			{game.SeatWest, 1, 4},
			{HumanSeat, 0, 5},
		} {
			end := inRow(side.seat, side.shift, y+side.row)
			if s.m.game.IsRiichiDeclared(side.seat) {
				s.Text(end, y+side.row, paint.Mark.Dot, bold(s.Alert))
			}
		}
		return
	}

	inRow(game.SeatNorth, 0, y+1)
	inRow(HumanSeat, 0, y+5)
	s.drawStick(game.SeatNorth, x, width, y+2)
	s.drawStick(HumanSeat, x, width, y+4)
	const side = 7
	for seat, left := range map[game.Seat]int{
		game.SeatEast: x + 1, game.SeatWest: x + width - 1 - side,
	} {
		mark, p := lamp(seat)
		s.TextCenter(left, side, y+2, mark, p)
		s.TextCenter(left, side, y+3, score(seat), bold(s.High))
		s.drawStick(seat, left, side, y+4)
	}
}

// drawStick draws the stick of a seat that declared riichi.
func (s screen) drawStick(seat game.Seat, x, width, y int) {
	if !s.m.game.IsRiichiDeclared(seat) {
		return
	}
	length := lipgloss.Width(paint.Mark.Stick)
	x += (width - length) / 2
	s.Text(x, y, paint.Mark.Stick, bold(s.High))
	s.Text(x+length/2, y, paint.Mark.Dot, bold(s.Alert))
}

// fullWall is the number of tiles that the players can draw in a hand.
const fullWall = 70

// drawWall draws the tiles that are left as the frame of the console. They go away
// clockwise, from the top left corner.
func (s screen) drawWall(x, y, width int) {
	type place struct{ x, row int } // in half rows
	var places []place
	right, top, bottom, step := x+width-1, 2*y+1, 2*(y+consoleRows-1), 1
	if !paint.Blocks {
		top, step = 2*y, 2
	}
	for column := x; column <= right; column++ {
		places = append(places, place{column, top})
	}
	for row := 2*y + 2; row < bottom; row += step {
		places = append(places, place{right, row})
	}
	for column := right; column >= x; column-- {
		places = append(places, place{column, bottom})
	}
	for row := bottom - step; row > top; row -= step {
		places = append(places, place{x, row})
	}

	left := min(fullWall, s.m.game.Wall().LiveRemaining())
	used := len(places) - (left*len(places)+fullWall-1)/fullWall
	for i, at := range places {
		ink := s.Back
		switch {
		case i < used:
			ink = s.FeltLight
		case i%2 == 1:
			ink = s.BackAlt
		}
		s.block(at.x, at.row, ink)
	}
}

// activeSeat is the seat that the table waits for. While a tile is open for claims, that
// is the human when a claim is possible.
func (m Model) activeSeat() game.Seat {
	switch st := m.game.State().(type) {
	case game.StateAwaitingDraw:
		return st.Player
	case game.StateAwaitingDiscard:
		return st.Player
	case game.StateAwaitingClaims:
		if !m.isHumanClaim() {
			return st.Discarder
		}
	case game.StateAwaitingChankan:
		if !m.isHumanClaim() {
			return st.Declarer
		}
	}
	return HumanSeat
}

// isHumanClaim reports whether the human can claim the tile that is open for claims.
func (m Model) isHumanClaim() bool { return m.game.LegalClaims(HumanSeat).Any() }

// drawPlayerHand draws the hand of the human. The selected tile is raised while the human
// has to discard.
func (s screen) drawPlayerHand() {
	tiles, drawn, raised := s.m.Hand(), s.m.drawnTileIndex(), -1
	if s.m.isHumanDiscard() {
		raised = s.m.cursor
	}
	form := s.handForm(HumanSeat, s.table)
	x := (s.table - form.width) / 2
	s.drawHand(x, s.handRow, form, tiles, drawn, raised)
	if raised < 0 {
		return
	}
	for i := range tiles {
		// A click also counts where the tile rises, and on its front edge.
		above := 1
		if i == raised {
			above = 0
		}
		s.TargetAround(
			x+form.tileAt(i, drawn), s.handRow-1+above, tileWidth, handRows,
			above, 2-above, clickedTile(i),
		)
	}
}

// handForm is how a hand and its melds share a row of the screen.
type handForm struct {
	width            int
	drawnGap         int // before the last tile of a full hand
	meldGap, meldsAt int // the column of the melds after the hand
	lines            [][]game.Meld
}

// tileAt returns the column of a tile in the hand. The tile apart has a gap before it, and
// can be -1.
func (f handForm) tileAt(i, apart int) int {
	if apart >= 0 && i >= apart {
		return i*tileWidth + f.drawnGap
	}
	return i * tileWidth
}

// handForm returns the widest form that fits. It has room for the drawn tile also when
// there is none, so that the hand does not move with each turn.
func (s screen) handForm(seat game.Seat, width int) handForm {
	melds := s.m.game.Melds(seat)
	tiles := (14 - 3*len(melds)) * tileWidth
	if len(melds) == 0 {
		return handForm{width: tiles + 2, drawnGap: 2}
	}
	half := (len(melds) + 1) / 2
	var form handForm
	for _, lines := range [][][]game.Meld{{melds}, {melds[:half], melds[half:]}} {
		for _, gaps := range [][2]int{{2, 3}, {1, 1}} {
			form = handForm{drawnGap: gaps[0], meldGap: gaps[1], lines: lines}
			form.meldsAt = tiles + form.drawnGap + form.meldGap
			for _, line := range lines {
				form.width = max(form.width, form.meldsAt+meldsWidth(line))
			}
			if form.width <= width {
				return form
			}
		}
	}
	return form
}

// drawHand draws the tiles of a hand and its melds. The tile apart has a gap before it,
// and the tile raised is one row higher than the others. Both can be -1.
func (s screen) drawHand(x, y int, form handForm, tiles []tile.Tile, apart, raised int) {
	for i, t := range tiles {
		left := x + form.tileAt(i, apart)
		if i != raised {
			s.handTile(left, y, t)
			continue
		}
		s.handTile(left, y-1, t)
		for column := range tileWidth {
			if !paint.Blocks {
				s.block(left+column, 2*(y+1), s.Gold)
				continue
			}
			s.Half(left+column, 2*(y+1), s.Gold)
			s.Half(left+column, 2*(y+1)+1, s.FeltDark)
			s.Half(left+column, 2*(y+2), s.FeltDark)
		}
	}
	for i, line := range form.lines {
		row := y + 1
		if len(form.lines) > 1 {
			row = y - 1 + 2*i
		}
		s.drawMelds(x+form.meldsAt, row, line, true)
	}
}

// drawnTileIndex returns the index of the tile that the human just drew, or -1
// when there is none, such as after a pon or chi.
func (m Model) drawnTileIndex() int {
	st, ok := m.game.State().(game.StateAwaitingDiscard)
	if !ok || st.Player != HumanSeat || st.AfterCall ||
		len(m.game.SeatHand(HumanSeat).Concealed) != 14 {
		return -1
	}
	return len(m.game.Hand(HumanSeat)) - 1
}

// drawActions draws the rail below the table: what happened, the waits or the answer to a
// key press, and the keys.
func (s screen) drawActions() {
	first := s.rail(s.table)
	right := s.table - 1
	if s.m.isFuriten() {
		badge := " " + s.t.Furiten + " "
		right -= lipgloss.Width(badge)
		s.Text(right, first, badge, paint.Pen{Ink: s.OnAlert, Paper: s.Alert, Bold: true})
		right -= 2
	}
	switch {
	case s.m.isHumanClaim():
		s.drawOffer(first)
	case s.table == s.width: // without the log in the panel beside the table
		s.drawLastMoves(first, right)
	}

	if s.m.ackText != "" {
		s.Text(1, first+1, s.m.ackText, bold(s.Gold))
	} else if s.m.peekVisible {
		s.drawWaits(first + 1)
	}

	if options := s.m.chiMenu(); options != nil {
		s.drawChiMenu(options)
		return
	}
	s.keys(s.table, s.m.actionKeys(), s.m.hintKeys())
}

// isFuriten reports whether the human cannot win with a discard. Right after a call, the
// hand has one tile too many, and the answer depends on the discard.
func (m Model) isFuriten() bool {
	st, _ := m.game.State().(game.StateAwaitingDiscard)
	return m.game.IsFuriten(HumanSeat) && (st.Player != HumanSeat || !st.AfterCall)
}

// drawOffer shows the tile that the human can claim.
func (s screen) drawOffer(y int) {
	if s.m.chiMenu() != nil {
		s.Text(1, y, s.t.ChooseChi, pen(s.High))
		return
	}
	switch st := s.m.game.State().(type) {
	case game.StateAwaitingClaims:
		x := s.Text(1, y, fmt.Sprintf(s.t.Offer, s.m.playerMark(st.Discarder)), pen(s.High))
		s.smallTile(x+1, y, st.Discard, s.Gold)
	case game.StateAwaitingChankan:
		x := s.Text(1, y, fmt.Sprintf(s.t.OfferKan, s.m.playerMark(st.Declarer)), pen(s.High))
		s.smallTile(x+1, y, st.UpgradeTile, s.Gold)
	}
}

// drawLastMoves writes as many of the last moves as fit between the edge and the column
// right.
func (s screen) drawLastMoves(y, right int) {
	const gap = 3
	moves := s.m.game.Moves()
	first, width := len(moves), 1-gap
	for first > 0 {
		width += gap + lipgloss.Width(s.m.moveLine(moves[first-1]))
		if width > right {
			break
		}
		first--
	}
	x := 1
	for i := first; i < len(moves); i++ {
		ink := s.Low
		if i == len(moves)-1 {
			ink = s.High
		}
		x = s.Text(x, y, s.m.moveLine(moves[i]), pen(ink)) + gap
	}
}

// moveLine says who did what, such as E pon 5p (S).
func (m Model) moveLine(move game.Move) string {
	return m.windMark(move.Seat) + " " + m.moveText(move)
}

func (m Model) moveText(move game.Move) string {
	t, name := m.texts(), m.tileName(move.Tile)
	switch move.Kind {
	case game.MoveRiichi:
		return fmt.Sprintf(t.MoveRiichi, name)
	case game.MoveChi:
		return fmt.Sprintf(t.MoveChi, name, m.windMark(move.From))
	case game.MovePon:
		return fmt.Sprintf(t.MovePon, name, m.windMark(move.From))
	case game.MoveMinkan:
		return fmt.Sprintf(t.MoveMinkan, name, m.windMark(move.From))
	case game.MoveAnkan:
		return fmt.Sprintf(t.MoveAnkan, name)
	case game.MoveShouminkan:
		return fmt.Sprintf(t.MoveShouminkan, name)
	}
	return fmt.Sprintf(t.MoveDiscard, name)
}

// drawWaits shows the waits of the human. On the own turn, they are the ones after the
// discard of the selected tile.
func (s screen) drawWaits(y int) {
	waits, shanten, discard := s.m.waits()
	after := ""
	if discard != nil {
		after = fmt.Sprintf(s.t.After, s.m.tileName(*discard))
	}
	var x int
	if len(waits) == 0 {
		x = s.Text(1, y, fmt.Sprintf(s.t.NotTenpai, shanten), pen(s.Mid))
	} else {
		x = s.Text(1, y, s.t.Waits, bold(s.Gold))
		x = s.smallTiles(x+1, y, waits)
	}
	if x+2+lipgloss.Width(after) < s.table {
		s.Text(x+2, y, after, pen(s.Low))
	}
}

// drawChiMenu lists the two tiles from the hand that each chi uses.
func (s screen) drawChiMenu(options [][2]uint8) {
	held := s.m.Hand()
	x, y := 1, s.height-1
	for i, option := range options {
		left := x
		x = s.Text(
			x,
			y,
			fmt.Sprintf(" %d ", i+1),
			paint.Pen{Ink: s.OnGold, Paper: s.Gold, Bold: true},
		)
		for _, id := range option {
			// The engine takes the first match too, which matters for a red five.
			first := slices.IndexFunc(held, func(t tile.Tile) bool { return t.ID == id })
			x = s.smallTiles(x, y, held[first:first+1])
		}
		s.Target(left, y, x-left, 1, paint.Press(strconv.Itoa(i+1)))
		x += 2
	}
	s.Buttons(x, y, []paint.Key{{Name: spaceKey, Label: s.t.KeyBack}}, s.Palette)
}

const (
	spaceKey = "Space"
	enterKey = "Enter"
)

// actionKeys returns what the human can do now. Nothing else has a button, so that a
// button always works.
func (m Model) actionKeys() []paint.Key {
	t, g := m.texts(), m.game
	var keys []paint.Key
	add := func(legal bool, name, label string) {
		if legal {
			keys = append(keys, paint.Key{Name: name, Label: label, Hot: true})
		}
	}
	if m.isHumanClaim() {
		legal := g.LegalClaims(HumanSeat)
		add(legal.Ron, "R", t.KeyRon)
		add(legal.Pon, "P", t.KeyPon)
		add(len(legal.Chi) > 0, "C", t.KeyChi)
		add(legal.Kan, "K", t.KeyKan)
		return append(keys, paint.Key{Name: spaceKey, Label: t.KeyPass})
	}
	if m.isHumanDiscard() {
		keys = append(keys, paint.Key{Name: "D", Label: t.KeyDiscard})
		add(g.CheckTsumo(HumanSeat) == nil, "T", t.KeyTsumo)
		add(g.CanRiichi(HumanSeat), "R", t.KeyRiichi)
		add(len(g.SelfKans(HumanSeat)) > 0, "K", t.KeyKan)
	}
	return keys
}

// hintKeys returns the keys that do not change the game, the most important one last.
func (m Model) hintKeys() []paint.Key {
	t := m.texts()
	var keys []paint.Key
	if m.isHumanDiscard() {
		keys = append(keys, paint.Key{Name: paint.Mark.LeftRight, Label: t.KeyMove})
	}
	return append(
		keys,
		paint.Key{Name: "?", Label: t.KeyPeek},
		paint.Key{Name: "Y", Label: t.KeyYaku},
		paint.Key{Name: "Q", Label: t.KeyQuit},
	)
}

// drawSidebar draws the panel beside the table: the dora, the points, and the moves.
func (s screen) drawSidebar() {
	x, right := s.table+3, s.width-3
	s.Fill(s.table, 0, sidebarWidth, s.height, s.Rail)
	s.Text(x, 1, s.t.Dora, pen(s.Low))
	s.doraStrip(x, 2, s.m.game.DoraIndicators())

	y := 4
	s.Text(x, y, s.t.Scores, pen(s.Low))
	for _, seat := range s.m.ranking() {
		y++
		p := pen(s.Mid)
		if seat == HumanSeat {
			p = bold(s.High)
			s.Fill(s.table+1, y, sidebarWidth-2, 1, s.RailLight)
		}
		if seat == s.m.activeSeat() {
			s.Text(s.table+1, y, paint.Mark.Bar, pen(s.Gold))
		}
		end := s.Text(x, y, s.m.playerMark(seat), p)
		if s.m.game.IsRiichiDeclared(seat) {
			s.Text(end+2, y, s.t.Riichi, bold(s.Alert))
		}
		s.TextRight(right, y, strconv.Itoa(s.m.score(seat)), p)
	}

	y += 2
	s.Text(x, y, s.t.Log, pen(s.Low))
	y++
	moves := s.m.game.Moves()
	moves = moves[max(0, len(moves)-(s.height-1-y)):]
	for i, move := range moves {
		p := pen(s.Mid)
		switch {
		case move.Kind == game.MoveRiichi:
			p = bold(s.Alert)
		case i == len(moves)-1:
			p = pen(s.High)
		}
		s.Text(x, y+i, s.m.windMark(move.Seat), p)
		s.Text(x+4, y+i, s.m.moveText(move), p)
	}
}

// ranking returns the seats from the most points to the fewest. The seat that is earlier
// in the order of the match wins a tie.
func (m Model) ranking() []game.Seat {
	seats := []game.Seat{game.SeatEast, game.SeatSouth, game.SeatWest, game.SeatNorth}
	slices.SortStableFunc(
		seats,
		func(a, b game.Seat) int { return cmp.Compare(m.score(b), m.score(a)) },
	)
	return seats
}

// score returns the points of a seat. After the hand, the match has the new ones.
func (m Model) score(s game.Seat) int {
	if m.match != nil {
		return m.match.Scores()[s]
	}
	return m.game.Score(s)
}

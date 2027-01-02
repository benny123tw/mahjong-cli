package play

import (
	"fmt"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// screen is a canvas, and everything that its parts need to draw themselves.
type screen struct {
	*paint.Canvas
	*paint.Palette
	layout
	m Model
	t *text.Texts
}

func (m Model) newScreen() screen {
	width, height := m.size()
	p := paint.For(m.colors)
	return screen{
		Canvas: paint.New(width, height, p.Felt), Palette: p,
		layout: newLayout(width, height), m: m, t: m.texts(),
	}
}

// View draws the screen that is showing.
func (m Model) View() tea.View {
	content := SizeNotice(m.texts(), m.width, m.height)
	if content == "" {
		content = m.draw().String()
	}
	view := tea.NewView(content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	return view
}

func (m Model) draw() screen {
	s := m.newScreen()
	switch {
	case m.pendingTransition != nil:
		s.table = s.width // nothing is beside the end-of-hand panel
		s.drawEndPanel()
	case m.match != nil && m.match.IsFinished():
		s.drawStandings()
	default:
		s.drawTable()
	}
	if m.guide.open {
		s.drawGuide()
	}
	s.Hover(m.mouse, s.Palette)
	return s
}

// pen returns a pen for text that needs no paper.
func pen(ink color.Color) paint.Pen { return paint.Pen{Ink: ink} }

func bold(ink color.Color) paint.Pen { return paint.Pen{Ink: ink, Bold: true} }

// header fills the first row: the hand on the left, and the dora indicators on the right
// when there is no panel for them beside the table.
func (s screen) header(hand string, facts ...string) {
	s.Fill(0, 0, s.table, 1, s.Rail)
	x := s.Text(1, 0, hand, bold(s.Gold))
	for _, fact := range facts {
		x = s.Text(x+2, 0, fact, pen(s.Mid))
	}
	if s.table == s.width {
		s.headerDora(x)
	}
}

// headerDora draws the dora indicators at the right end of the first row, after the
// column left.
func (s screen) headerDora(left int) {
	label := s.t.Dora + " "
	dora := s.m.game.DoraIndicators()
	if x := s.width - 1 - maxDora*tileWidth; x-lipgloss.Width(label) > left {
		s.TextRight(x, 0, label, pen(s.Mid))
		s.doraStrip(x, 0, dora)
		return
	}
	// Without the places of the missing ones.
	x := s.width - 1 - len(dora)*tileWidth
	s.TextRight(x, 0, label, pen(s.Mid))
	s.smallTiles(x, 0, dora)
}

// maxDora is the number of dora indicators after four kans.
const maxDora = 5

// doraStrip draws the indicators and the places of those that are not there yet.
func (s screen) doraStrip(x, y int, dora []tile.Tile) {
	s.smallTiles(x, y, dora)
	if s.RailLight == nil {
		return // without colors, they would stand out more than the tiles
	}
	for i := len(dora); i < maxDora; i++ {
		s.Text(x+i*tileWidth, y, paint.Mark.Empty, pen(s.RailLight))
	}
}

func (s screen) smallTiles(x, y int, tiles []tile.Tile) int {
	for _, t := range tiles {
		s.smallTile(x, y, t, s.Ivory)
		x += tileWidth
	}
	return x
}

// rail fills the last rows of the table and returns the first one for text.
func (s screen) rail(width int) (first int) {
	s.Fill(0, s.railRow, width, s.height-s.railRow, s.Rail)
	return s.height - 3
}

// keys draws the buttons and the hints in the last row.
func (s screen) keys(width int, buttons, hints []paint.Key) {
	x := 1
	if len(buttons) > 0 {
		x = s.Buttons(x, s.height-1, buttons, s.Palette) + 2
	}
	s.Hints(x, width-1, s.height-1, hints, s.Palette)
}

// stamp draws a red seal, like the one on a document, and returns the column after it.
func (s screen) stamp(x, y int, word string) int {
	width := max(8, lipgloss.Width(word)+4)
	s.Fill(x, y, width, 3, s.Alert)
	s.TextCenter(x, width, y+1, word, paint.Pen{Ink: s.OnAlert, Paper: s.Alert, Bold: true})
	return x + width
}

// windIndex returns the wind of a seat in the hand on the screen, from 0 for
// East. A seat keeps its place for the whole match, but its wind changes with the
// dealer.
func (m Model) windIndex(s game.Seat) int { return int(m.game.SeatWindFor(s) - tile.EastWind) }

func (m Model) windName(s game.Seat) string { return m.texts().Winds[m.windIndex(s)] }

func (m Model) windMark(s game.Seat) string { return m.texts().WindMarks[m.windIndex(s)] }

// placeName says where a player sits, as seen by the human.
func (m Model) placeName(s game.Seat) string {
	t := m.texts()
	return [...]string{
		game.SeatEast: t.Kamicha, HumanSeat: t.You, game.SeatWest: t.Shimocha,
		game.SeatNorth: t.Toimen,
	}[s]
}

// playerName is the name of a player in a sentence, such as Kamicha (East).
func (m Model) playerName(s game.Seat) string {
	return fmt.Sprintf(m.texts().Player, m.placeName(s), m.windName(s))
}

// playerMark is the name of a player in a list, such as E Kamicha.
func (m Model) playerMark(s game.Seat) string { return m.windMark(s) + " " + m.placeName(s) }

// tileName is the name of a tile in a sentence. A Chinese name needs the cards
// next to it, because the other tile style shows only codes.
func (m Model) tileName(t tile.Tile) string {
	if _, cards := m.renderer.(HanziRenderer); cards && m.texts().CardNames {
		return hanziName(t)
	}
	return t.String()
}

// handName returns the name of the hand on the screen, such as East 1.
func (m Model) handName() string {
	index := int(m.game.Dealer())
	if m.game.RoundWind() == tile.SouthWind {
		index += 4
	}
	return m.texts().Hands[index]
}

// pack joins texts into lines of at most width columns, with sep between the texts of a
// line. A text that is wider than that gets a line of its own.
func pack(texts []string, sep string, width int) []string {
	var lines []string
	for _, text := range texts {
		if last := len(lines) - 1; last >= 0 {
			if line := lines[last] + sep + text; lipgloss.Width(line) <= width {
				lines[last] = line
				continue
			}
		}
		lines = append(lines, text)
	}
	return lines
}

// wrap breaks a text into lines of at most width columns. Chinese has no spaces, so it
// breaks between any two characters, but no line starts with a punctuation mark.
func wrap(text string, width int) []string {
	var words []string
	for word := range strings.FieldsSeq(text) {
		part := ""
		for _, r := range word {
			wide := lipgloss.Width(string(r)) == 2
			if wide && part != "" && !strings.ContainsRune("，。、：；？！）", r) {
				words = append(words, part)
				part = ""
			}
			part += string(r)
		}
		words = append(words, part+" ")
	}
	var lines []string
	line := ""
	for _, word := range words {
		if lipgloss.Width(strings.TrimRight(line+word, " ")) > width && line != "" {
			lines = append(lines, strings.TrimRight(line, " "))
			line = ""
		}
		line += word
	}
	return append(lines, strings.TrimRight(line, " "))
}

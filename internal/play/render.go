package play

import (
	"image/color"
	"strconv"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// tileWidth is the width in columns of a face-up tile, in every style and form.
const tileWidth = 4

// Renderer draws tiles. It is selected once at startup.
type Renderer interface {
	// Tile is the form for hands, which has more than one row.
	Tile(t tile.Tile, selected bool) string
	// SmallTile is the one-row form for ponds and melds.
	SmallTile(t tile.Tile) string
	// Boxed reports whether Tile has a border. Without one, a row of tiles runs
	// into the tiles above and below it.
	Boxed() bool
	// Back is a face-down tile.
	Back() string
}

// HanziRenderer draws tiles as ivory cards with Chinese characters, such as 五
// over 萬.
type HanziRenderer struct{}

var (
	inkBlack = lipgloss.Color("#22252b")
	inkRed   = lipgloss.Color("#c1121f")
	inkBlue  = lipgloss.Color("#1d4e9e")
	inkGreen = lipgloss.Color("#1b7a3d")

	cardStyle         = lipgloss.NewStyle().Background(lipgloss.Color("#f3ecd8"))
	selectedCardStyle = lipgloss.NewStyle().Background(lipgloss.Color("#ffd166"))
	cardEdgeColor     = lipgloss.Color("#a89f86")
	cardBackStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#3f8f6b"))
)

var hanziNumbers = [...]string{"一", "二", "三", "四", "五", "六", "七", "八", "九"}

var hanziSuits = [...]struct {
	name               string
	numberInk, nameInk color.Color
}{
	tile.SuitMan: {"萬", inkBlack, inkRed},
	tile.SuitPin: {"筒", inkBlue, inkBlue},
	tile.SuitSou: {"索", inkGreen, inkGreen},
}

var hanziHonors = [...]struct {
	name string
	ink  color.Color
}{
	{"東", inkBlack},
	{"南", inkBlack},
	{"西", inkBlack},
	{"北", inkBlack},
	{"白", inkBlack},
	{"發", inkGreen},
	{"中", inkRed},
}

// hanziFace returns the two rows of the hand form and the row of the small form,
// all without the edge. A red five is also underlined, because color alone does
// not show on every terminal.
func hanziFace(t tile.Tile, card lipgloss.Style) (top, bottom, small string) {
	blank, bold := card.Render(" "), card.Bold(true)
	if t.IsHonor() {
		honor := hanziHonors[t.Rank()-1]
		name := bold.Foreground(honor.ink).Render(honor.name) + blank
		return name, card.Render("   "), name
	}
	suit := hanziSuits[t.Suit()]
	number, name := bold.Foreground(suit.numberInk), bold.Foreground(suit.nameInk)
	if t.Red {
		number = bold.Foreground(inkRed).Underline(true)
		name = number
	}
	suitName := name.Render(suit.name)
	return number.Render(hanziNumbers[t.Rank()-1]) + blank,
		suitName + blank,
		number.Render(string('0'+rune(t.Rank()))) + suitName
}

// hanziName returns the name of a tile with the characters of its card, such as
// 5筒, 赤5筒, or 東.
func hanziName(t tile.Tile) string {
	if t.IsHonor() {
		return hanziHonors[t.Rank()-1].name
	}
	name := strconv.Itoa(int(t.Rank())) + hanziSuits[t.Suit()].name
	if t.Red {
		return "赤" + name
	}
	return name
}

// cardMarks returns the left edges of a card and the face-down tile. Terminals
// can draw the block characters two columns wide, and RUNEWIDTH_EASTASIAN=1 tells
// lipgloss so. ASCII characters keep the tiles at their width there.
func cardMarks() (edge, selectedEdge, back string) {
	if lipgloss.Width("▏") > 1 {
		return "|", ">", "## "
	}
	return "▏", "▌", "██ "
}

func (HanziRenderer) Tile(t tile.Tile, selected bool) string {
	card := cardStyle
	edge, selectedEdge, _ := cardMarks()
	if selected {
		card, edge = selectedCardStyle, selectedEdge
	}
	edge = card.Foreground(cardEdgeColor).Render(edge)
	top, bottom, _ := hanziFace(t, card)
	return edge + top + "\n" + edge + bottom
}

func (HanziRenderer) SmallTile(t tile.Tile) string {
	edge, _, _ := cardMarks()
	_, _, small := hanziFace(t, cardStyle)
	return cardStyle.Foreground(cardEdgeColor).Render(edge) + small
}

func (HanziRenderer) Boxed() bool { return false }

func (HanziRenderer) Back() string {
	_, _, back := cardMarks()
	return cardBackStyle.Render(back)
}

// ASCIIRenderer draws tiles as boxes with the codes of the tiles, such as 5p.
type ASCIIRenderer struct{}

func (ASCIIRenderer) Tile(t tile.Tile, selected bool) string {
	box := "┌──┐\n│" + t.String() + "│\n└──┘"
	if selected {
		return focusedTileStyle.Render(box)
	}
	return box
}

func (ASCIIRenderer) SmallTile(t tile.Tile) string { return "[" + t.String() + "]" }

func (ASCIIRenderer) Boxed() bool { return true }

func (ASCIIRenderer) Back() string { return "┌──┐\n│▓▓│\n└──┘" }

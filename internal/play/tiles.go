package play

import (
	"image/color"
	"strconv"

	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

const (
	// tileWidth is the width of a tile in columns, in every style and form.
	tileWidth = 4
	// handRows is the height of a tile in a hand. Its front edge needs half a row more.
	handRows = 2
)

// Renderer decides what is on the front of the tiles. It is selected once at startup.
type Renderer interface {
	face(t tile.Tile) face
}

// face is what is on a tile, without its left edge. A tile in a hand has two rows, and all
// others have one.
type face struct {
	top, bottom, small []sign
	underline          bool // a red five, because color alone does not show everywhere
}

// sign is a part of a face that has one color.
type sign struct {
	text string
	ink  ink
}

type ink int

const (
	inkBlack ink = iota
	inkRed
	inkBlue
	inkGreen
)

func (i ink) on(p *paint.Palette) color.Color {
	return [...]color.Color{
		inkBlack: p.Black, inkRed: p.Red, inkBlue: p.Blue, inkGreen: p.Green,
	}[i]
}

// HanziRenderer writes Chinese characters on the tiles, such as 五 over 萬.
type HanziRenderer struct{}

var hanziNumbers = [...]string{"一", "二", "三", "四", "五", "六", "七", "八", "九"}

var suits = [...]struct {
	name               string
	numberInk, nameInk ink
}{
	tile.SuitMan: {"萬", inkBlack, inkRed},
	tile.SuitPin: {"筒", inkBlue, inkBlue},
	tile.SuitSou: {"索", inkGreen, inkGreen},
}

var honors = [...]sign{
	{"東", inkBlack},
	{"南", inkBlack},
	{"西", inkBlack},
	{"北", inkBlack},
	{"白", inkBlack},
	{"發", inkGreen},
	{"中", inkRed},
}

// inks returns the colors of the number and the suit. A red five is all red.
func inks(t tile.Tile) (number, suit ink) {
	if t.Red {
		return inkRed, inkRed
	}
	return suits[t.Suit()].numberInk, suits[t.Suit()].nameInk
}

func (HanziRenderer) face(t tile.Tile) face {
	if t.IsHonor() {
		name := []sign{honors[t.Rank()-1]}
		return face{top: name, small: name}
	}
	number, name := inks(t)
	suit := sign{suits[t.Suit()].name, name}
	return face{
		top:       []sign{{hanziNumbers[t.Rank()-1], number}},
		bottom:    []sign{suit},
		small:     []sign{{strconv.Itoa(int(t.Rank())), number}, suit},
		underline: t.Red,
	}
}

// ASCIIRenderer writes the codes of the tiles, such as 5p.
type ASCIIRenderer struct{}

func (ASCIIRenderer) face(t tile.Tile) face {
	code := t.String()
	signs := []sign{{code, inkBlack}}
	if t.IsHonor() {
		signs[0].ink = honors[t.Rank()-1].ink
	} else {
		number, name := inks(t)
		signs = []sign{{code[:1], number}, {code[1:], name}}
	}
	return face{top: signs, small: signs, underline: t.Red}
}

// hanziName returns the name of a tile with the characters of its card, such as
// 5筒, 赤5筒, or 東.
func hanziName(t tile.Tile) string {
	if t.IsHonor() {
		return honors[t.Rank()-1].text
	}
	name := strconv.Itoa(int(t.Rank())) + suits[t.Suit()].name
	if t.Red {
		return "赤" + name
	}
	return name
}

// handTile draws a tile of a hand.
func (s screen) handTile(x, y int, t tile.Tile) {
	f := s.m.renderer.face(t)
	for row, signs := range [handRows][]sign{f.top, f.bottom} {
		s.tileRow(x, y+row, signs, f.underline, s.Ivory)
	}
	s.thickness(x, y+handRows)
}

// smallTile draws a tile of a pond or of a meld.
func (s screen) smallTile(x, y int, t tile.Tile, paper color.Color) {
	f := s.m.renderer.face(t)
	s.tileRow(x, y, f.small, f.underline, paper)
}

func (s screen) tileRow(x, y int, signs []sign, underline bool, paper color.Color) {
	s.Fill(x, y, tileWidth, 1, paper)
	x = s.Text(x, y, paint.Mark.Edge, paint.Pen{Ink: s.Edge})
	for _, sign := range signs {
		x = s.Text(x, y, sign.text, paint.Pen{
			Ink: sign.ink.on(s.Palette), Bold: true, Underline: underline,
		})
	}
}

// thickness draws the front edge of a tile in the upper half of the row below it.
func (s screen) thickness(x, y int) {
	s.Half(x, 2*y, s.BackDark)
	for i := 1; i < tileWidth; i++ {
		s.Half(x+i, 2*y, s.BackAlt)
	}
}

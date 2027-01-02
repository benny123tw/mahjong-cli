package paint

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Inverse is a color for terminals without colors. As a paper, it swaps the two colors of
// the terminal. As an ink, it is the color of the text.
var Inverse color.Color = inverse{}

type inverse struct{}

func (inverse) RGBA() (r, g, b, a uint32) { return 0xffff, 0xffff, 0xffff, 0xffff }

// Palette has the colors of the screens. A nil color keeps the one of the terminal, and a
// half that is painted with it does not show.
type Palette struct {
	// The surfaces: the table with a light and a dark place on it, the rails around it
	// with a button on them, and the console in the middle.
	Felt, FeltLight, FeltDark, Rail, RailLight, Screen color.Color

	// Text on all surfaces, from strong to weak.
	High, Mid, Low color.Color

	// The front of a tile with a second one for every other row, its left edge, and
	// its inks.
	Ivory, IvoryAlt, Edge   color.Color
	Black, Red, Blue, Green color.Color

	// The back of a tile, with a second one for every other tile, and its shadow.
	Back, BackAlt, BackDark color.Color

	// Gold is what the player can do now, and Alert is a warning. Loss is a text on
	// the table, where Alert is too dark.
	Gold, OnGold, Alert, OnAlert, Loss color.Color

	// Hovered is the surface of what the mouse is on, and IvoryHovered is the front of a tile
	// there.
	Hovered, OnHovered, IvoryHovered color.Color

	dim func(Pen) Pen
}

// For returns the palette for a terminal. An unknown one gets all colors, and Bubble Tea
// converts them.
func For(profile colorprofile.Profile) *Palette {
	switch profile {
	case colorprofile.NoTTY, colorprofile.ASCII:
		return &plain
	case colorprofile.ANSI:
		return &colors16
	case colorprofile.ANSI256:
		return &colors256
	}
	return &fullColor
}

var fullColor = Palette{
	Felt:      lipgloss.Color("#12453a"),
	FeltLight: lipgloss.Color("#1d5a4c"),
	FeltDark:  lipgloss.Color("#0d352c"),
	Rail:      lipgloss.Color("#101a17"),
	RailLight: lipgloss.Color("#1f2d28"),
	Screen:    lipgloss.Color("#0a1512"),

	High: lipgloss.Color("#f2efe2"),
	Mid:  lipgloss.Color("#b4d0c3"),
	Low:  lipgloss.Color("#8ab3a2"),

	Ivory:    lipgloss.Color("#f4eddb"),
	IvoryAlt: lipgloss.Color("#e7dec6"),
	Edge:     lipgloss.Color("#b3a685"),
	Black:    lipgloss.Color("#22252b"),
	Red:      lipgloss.Color("#c1121f"),
	Blue:     lipgloss.Color("#1d4e9e"),
	Green:    lipgloss.Color("#1b7a3d"),

	Back:     lipgloss.Color("#e3a23c"),
	BackAlt:  lipgloss.Color("#cb8a2a"),
	BackDark: lipgloss.Color("#8f5d17"),

	Gold:    lipgloss.Color("#ffd166"),
	OnGold:  lipgloss.Color("#2a1e05"),
	Alert:   lipgloss.Color("#e2513a"),
	OnAlert: lipgloss.Color("#fff3ea"),
	Loss:    lipgloss.Color("#ff9a80"),

	Hovered:      lipgloss.Color("#2f7564"),
	OnHovered:    lipgloss.Color("#f2efe2"),
	IvoryHovered: lipgloss.Color("#ffe08a"),

	dim: func(p Pen) Pen {
		p.Ink, p.Paper = shade(p.Ink), shade(p.Paper)
		return p
	},
}

// colors256 is chosen by hand. The nearest color to the felt would be a grey or a blue.
var colors256 = Palette{
	Felt:      lipgloss.Color("22"),
	FeltLight: lipgloss.Color("28"),
	FeltDark:  lipgloss.Color("235"),
	Rail:      lipgloss.Color("234"),
	RailLight: lipgloss.Color("238"),
	Screen:    lipgloss.Color("233"),

	High: lipgloss.Color("230"),
	Mid:  lipgloss.Color("194"),
	Low:  lipgloss.Color("151"),

	Ivory:    lipgloss.Color("230"),
	IvoryAlt: lipgloss.Color("187"),
	Edge:     lipgloss.Color("144"),
	Black:    lipgloss.Color("234"),
	Red:      lipgloss.Color("160"),
	Blue:     lipgloss.Color("25"),
	Green:    lipgloss.Color("28"),

	Back:     lipgloss.Color("179"),
	BackAlt:  lipgloss.Color("172"),
	BackDark: lipgloss.Color("94"),

	Gold:    lipgloss.Color("221"),
	OnGold:  lipgloss.Color("234"),
	Alert:   lipgloss.Color("203"),
	OnAlert: lipgloss.Color("234"),
	Loss:    lipgloss.Color("216"),

	Hovered:      lipgloss.Color("29"),
	OnHovered:    lipgloss.Color("231"),
	IvoryHovered: lipgloss.Color("228"),

	dim: func(p Pen) Pen {
		p.Ink, p.Paper = convert(shade(p.Ink)), convert(shade(p.Paper))
		return p
	},
}

// colors16 has a black table, because no text is easy to read on the green of every
// terminal.
var colors16 = Palette{
	Felt:      lipgloss.Black,
	FeltLight: lipgloss.Green,
	FeltDark:  lipgloss.BrightBlack,
	Rail:      lipgloss.Black,
	RailLight: lipgloss.BrightBlack,
	Screen:    lipgloss.Black,

	High: lipgloss.BrightWhite,
	Mid:  lipgloss.BrightWhite, // white is hard to read on a light surface
	Low:  lipgloss.White,

	Ivory:    lipgloss.BrightWhite,
	IvoryAlt: lipgloss.White,
	Edge:     lipgloss.BrightBlack,
	Black:    lipgloss.Black,
	Red:      lipgloss.Red,
	Blue:     lipgloss.Blue,
	Green:    lipgloss.Green,

	Back:     lipgloss.BrightYellow,
	BackAlt:  lipgloss.Yellow,
	BackDark: lipgloss.Yellow,

	Gold:    lipgloss.BrightYellow,
	OnGold:  lipgloss.Black,
	Alert:   lipgloss.Red,
	OnAlert: lipgloss.BrightWhite,
	Loss:    lipgloss.BrightRed,

	Hovered:      lipgloss.White,
	OnHovered:    lipgloss.Black,
	IvoryHovered: lipgloss.BrightYellow,

	dim: func(p Pen) Pen { return Pen{Ink: lipgloss.BrightBlack, Paper: lipgloss.Black} },
}

// plain has no colors at all. What stands out is swapped.
var plain = Palette{
	Back:  Inverse,
	Gold:  Inverse,
	Alert: Inverse,

	Hovered:      Inverse,
	IvoryHovered: Inverse,

	dim: func(p Pen) Pen {
		p.Faint = true
		return p
	},
}

// hover returns the pen of a cell that the mouse is on. Gold stays gold.
func (p *Palette) hover(pen Pen) Pen {
	switch pen.Paper {
	case p.Gold:
	case p.Ivory:
		pen.Paper = p.IvoryHovered
	default:
		pen.Paper = p.Hovered
		if pen.Ink != p.Gold {
			pen.Ink = p.OnHovered
		}
	}
	return pen
}

// shade returns the color behind a window.
func shade(c color.Color) color.Color {
	if c == nil {
		return nil
	}
	const share = 45 // percent of the color that is left
	r, g, b, _ := c.RGBA()
	mix := func(from uint32, to uint8) uint8 {
		return uint8((from>>8*share + uint32(to)*(100-share)) / 100) //nolint:gosec // at most 255
	}
	return color.RGBA{R: mix(r, 0x06), G: mix(g, 0x10), B: mix(b, 0x0d), A: 0xff}
}

// convert returns the nearest of the 256 colors.
func convert(c color.Color) color.Color {
	if c == nil {
		return nil
	}
	return colorprofile.ANSI256.Convert(c)
}

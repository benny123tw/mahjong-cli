package paint

import (
	"image/color"
	"math"
	"regexp"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

func palettes() map[string]*Palette {
	return map[string]*Palette{
		"all colors": For(colorprofile.TrueColor),
		"256 colors": For(colorprofile.ANSI256),
		"16 colors":  For(colorprofile.ANSI),
		"no colors":  For(colorprofile.ASCII),
	}
}

func TestEveryProfileHasAPalette(t *testing.T) {
	for profile, want := range map[colorprofile.Profile]*Palette{
		colorprofile.Unknown:   &fullColor,
		colorprofile.TrueColor: &fullColor,
		colorprofile.ANSI256:   &colors256,
		colorprofile.ANSI:      &colors16,
		colorprofile.ASCII:     &plain,
		colorprofile.NoTTY:     &plain,
	} {
		if got := For(profile); got != want {
			t.Errorf("%v has the wrong palette", profile)
		}
	}
}

// TestColorsOfAPaletteNeedNoConversion checks that Bubble Tea sends the colors as they
// were chosen. It would convert the ones that the terminal does not know.
func TestColorsOfAPaletteNeedNoConversion(t *testing.T) {
	for name, profile := range map[string]colorprofile.Profile{
		"256 colors": colorprofile.ANSI256,
		"16 colors":  colorprofile.ANSI,
	} {
		p := palettes()[name]
		for _, c := range []color.Color{
			p.Felt, p.FeltLight, p.FeltDark, p.Rail, p.RailLight, p.Screen, p.High, p.Mid, p.Low,
			p.Ivory, p.IvoryAlt, p.Edge, p.Black, p.Red, p.Blue, p.Green, p.Back, p.BackAlt,
			p.BackDark, p.Gold, p.OnGold, p.Alert, p.OnAlert, p.Loss, p.dim(Pen{Ink: p.Gold}).Ink,
			p.Hovered, p.OnHovered, p.IvoryHovered,
		} {
			if got := profile.Convert(c); got != c {
				t.Errorf("%s: %v becomes %v", name, c, got)
			}
		}
	}
}

// TestTextsAreEasyToRead checks the contrast of each ink with the surfaces that it lies on.
// 4.5 is the minimum of WCAG AA for text, and 3 for large text and signs. The 16 colors are
// the ones of the terminal, so they have no values to check.
func TestTextsAreEasyToRead(t *testing.T) {
	const textContrast, signContrast = 4.5, 3
	for _, name := range []string{"all colors", "256 colors"} {
		p := palettes()[name]
		for _, pair := range []struct {
			name       string
			ink, paper color.Color
			want       float64
		}{
			{"high on felt", p.High, p.Felt, textContrast},
			{"mid on felt", p.Mid, p.Felt, textContrast},
			{"low on felt", p.Low, p.Felt, textContrast},
			{"high on rail", p.High, p.Rail, textContrast},
			{"mid on rail", p.Mid, p.Rail, textContrast},
			{"low on rail", p.Low, p.Rail, textContrast},
			{"mid on a button", p.Mid, p.RailLight, textContrast},
			{"high on the console", p.High, p.Screen, textContrast},
			{"low on the console", p.Low, p.Screen, textContrast},
			{"gold on felt", p.Gold, p.Felt, textContrast},
			{"gold on rail", p.Gold, p.Rail, textContrast},
			{"on gold", p.OnGold, p.Gold, textContrast},
			{"on alert", p.OnAlert, p.Alert, signContrast},
			{"loss on felt", p.Loss, p.Felt, signContrast},
			{"black on ivory", p.Black, p.Ivory, textContrast},
			{"red on ivory", p.Red, p.Ivory, textContrast},
			{"blue on ivory", p.Blue, p.Ivory, textContrast},
			{"green on ivory", p.Green, p.Ivory, signContrast},
			{"on a hovered part", p.OnHovered, p.Hovered, textContrast},
			{"black on a hovered tile", p.Black, p.IvoryHovered, textContrast},
			{"red on a hovered tile", p.Red, p.IvoryHovered, textContrast},
			{"blue on a hovered tile", p.Blue, p.IvoryHovered, textContrast},
			{"green on a hovered tile", p.Green, p.IvoryHovered, signContrast},
		} {
			if got := contrast(pair.ink, pair.paper); got < pair.want {
				t.Errorf(
					"%s: %s has the contrast %.1f, want at least %.1f",
					name,
					pair.name,
					got,
					pair.want,
				)
			}
		}
	}
}

// contrast is the ratio of WCAG, from 1 to 21.
func contrast(a, b color.Color) float64 {
	light, dark := luminance(a), luminance(b)
	if light < dark {
		light, dark = dark, light
	}
	return (light + 0.05) / (dark + 0.05)
}

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(v uint32) float64 {
		s := float64(v) / 0xffff
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

// TestNoColorsWithoutColors checks that the plain palette only uses styles.
func TestNoColorsWithoutColors(t *testing.T) {
	p := For(colorprofile.ASCII)
	c := New(12, 3, p.Felt)
	c.Text(0, 0, "a", Pen{Ink: p.Gold})
	c.Text(1, 0, "b", Pen{Ink: p.OnGold, Paper: p.Gold})
	c.Text(2, 0, "c", Pen{Ink: p.Red, Paper: p.Ivory, Bold: true, Underline: true})
	c.Half(3, 0, p.Back)
	c.Pixels(4, 0, "1", p.Gold)
	c.Dim(0, 0, 2, 1, p)
	c.Target(2, 0, 1, 1, "c")
	c.Hover(MouseAt(2, 0), p)
	if got := regexp.MustCompile(`\x1b\[[0-9;]*[34]8;`).FindString(c.String()); got != "" {
		t.Errorf("the canvas has the color %q", got)
	}
	if text, pen := c.at(1, 0).look(); text != "b" || pen.Paper != Inverse {
		t.Errorf("a button is %q with %+v, want it inverse", text, pen)
	}
}

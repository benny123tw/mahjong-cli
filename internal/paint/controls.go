package paint

import "charm.land/lipgloss/v2"

// Key is a key and what it does.
type Key struct {
	Name, Label string
	Hot         bool // a button that the player should not miss
}

const (
	buttonGap = 2
	hintGap   = 3
)

// Buttons draws keys on a rail and returns the column after them.
func (c *Canvas) Buttons(x, y int, keys []Key, p *Palette) int {
	for i, key := range keys {
		if i > 0 {
			x += buttonGap
		}
		name := Pen{Ink: p.High, Paper: p.RailLight, Bold: true}
		label := Pen{Ink: p.Mid, Paper: p.RailLight}
		if key.Hot {
			name = Pen{Ink: p.OnGold, Paper: p.Gold, Bold: true}
			label = Pen{Ink: p.High, Paper: p.RailLight, Bold: true}
		}
		left := x
		x = c.Text(x, y, " "+key.Name+" ", name)
		x = c.Text(x, y, " "+key.Label+" ", label)
		c.keyTarget(left, x, y, key)
	}
	return x
}

// Hints writes keys that are always there, at the right end of a row between the columns
// left and right. When there is no room for all of them, the first ones are left out.
func (c *Canvas) Hints(left, right, y int, keys []Key, p *Palette) {
	width := -hintGap
	for _, key := range keys {
		width += hintWidth(key) + hintGap
	}
	for len(keys) > 0 && width > right-left {
		width -= hintWidth(keys[0]) + hintGap
		keys = keys[1:]
	}
	x := right - width
	for _, key := range keys {
		left := x
		x = c.Text(x, y, key.Name, Pen{Ink: p.High, Bold: true}) + 1
		x = c.Text(x, y, key.Label, Pen{Ink: p.Low})
		c.keyTarget(left, x, y, key)
		x += hintGap
	}
}

func hintWidth(key Key) int { return lipgloss.Width(key.Name) + 1 + lipgloss.Width(key.Label) }

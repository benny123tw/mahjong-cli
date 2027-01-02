package paint

import (
	"strings"
	"time"
)

// Press is a click on a button. It is the name of the key that the button stands for, as
// Bubble Tea writes it.
type Press string

// target is a part of the canvas that a click can hit, also in the rows above and below it.
type target struct {
	x, y, width, height int
	above, below        int
	hit                 any
}

// Target makes a part of the canvas clickable. TargetAt returns hit for it.
func (c *Canvas) Target(x, y, width, height int, hit any) {
	c.TargetAround(x, y, width, height, 0, 0, hit)
}

// TargetAround is a Target that a click also hits in some rows above and below it. They do
// not light up under the mouse.
func (c *Canvas) TargetAround(x, y, width, height, above, below int, hit any) {
	c.targets = append(c.targets, target{x, y, width, height, above, below, hit})
}

// ClearTargets makes everything unclickable that is on the canvas now.
func (c *Canvas) ClearTargets() { c.targets = nil }

// TargetAt returns what a click on a cell hits, or nil when nothing is there. Targets must
// not overlap.
func (c *Canvas) TargetAt(x, y int) any {
	if t := c.targetAt(x, y); t != nil {
		return t.hit
	}
	return nil
}

func (c *Canvas) targetAt(x, y int) *target {
	for i, t := range c.targets {
		if x >= t.x && x < t.x+t.width && y >= t.y-t.above && y < t.y+t.height+t.below {
			return &c.targets[i]
		}
	}
	return nil
}

// Mouse is the cell that the mouse is on. The zero value is nowhere, because the terminal
// does not say where the mouse is before it moves.
type Mouse struct {
	x, y int
	here bool
}

// MouseAt returns the mouse on a cell.
func MouseAt(x, y int) Mouse { return Mouse{x, y, true} }

// Hover lights up what a click would hit. Everything has to be on the canvas already.
func (c *Canvas) Hover(mouse Mouse, p *Palette) {
	t := c.targetAt(mouse.x, mouse.y)
	if t == nil || !mouse.here {
		return
	}
	for y := t.y; y < t.y+t.height; y++ {
		for x := t.x; x < t.x+t.width; x++ {
			if at := c.at(x, y); at != nil {
				at.pen = p.hover(at.pen)
			}
		}
	}
}

// press returns what a click on the key does, or "" when the name stands for more than one
// key, such as the arrows.
func (k Key) press() Press {
	switch k.Name {
	case "Enter", "Space", "Esc":
	default:
		if len(k.Name) != 1 {
			return ""
		}
	}
	return Press(strings.ToLower(k.Name))
}

// keyTarget makes a key clickable between two columns.
func (c *Canvas) keyTarget(x, end, y int, key Key) {
	if press := key.press(); press != "" {
		c.Target(x, y, end-x, 1, press)
	}
}

// doubleClick is longer than the time between the two halves of a double click.
const doubleClick = 400 * time.Millisecond

// ClickGuard ignores clicks for a moment after the screen changed. The buttons of two
// screens have the same places, so a click that was on its way, or the second half of a
// double click, would otherwise press a button that the player has not seen yet.
type ClickGuard struct{ until time.Time }

// Start starts the moment.
func (g *ClickGuard) Start() { g.until = time.Now().Add(doubleClick) }

// Active reports whether a click does not count now.
func (g ClickGuard) Active() bool { return time.Now().Before(g.until) }

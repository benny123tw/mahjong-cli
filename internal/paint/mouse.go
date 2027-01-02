package paint

import (
	"strings"
	"time"
)

// Press is a click on a button. It is the name of the key that the button stands for, as
// Bubble Tea writes it.
type Press string

// target is a part of the canvas that a click can hit.
type target struct {
	x, y, width, height int
	hit                 any
}

// Target makes a part of the canvas clickable. TargetAt returns hit for it.
func (c *Canvas) Target(x, y, width, height int, hit any) {
	c.targets = append(c.targets, target{x, y, width, height, hit})
}

// ClearTargets makes everything unclickable that is on the canvas now.
func (c *Canvas) ClearTargets() { c.targets = nil }

// TargetAt returns what a click on a cell hits, or nil when nothing is there. Targets must
// not overlap.
func (c *Canvas) TargetAt(x, y int) any {
	for _, t := range c.targets {
		if x >= t.x && x < t.x+t.width && y >= t.y && y < t.y+t.height {
			return t.hit
		}
	}
	return nil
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

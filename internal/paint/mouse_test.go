package paint

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestTargets(t *testing.T) {
	c := New(10, 4, nil)
	c.Target(2, 1, 3, 2, "a")
	c.Target(5, 1, 1, 1, "b")
	for y, want := range []string{"..........", "..aaab....", "..aaa.....", ".........."} {
		got := []byte("..........")
		for x := range got {
			if name, ok := c.TargetAt(x, y).(string); ok {
				got[x] = name[0]
			}
		}
		if string(got) != want {
			t.Errorf("row %d has the targets %q, want %q", y, got, want)
		}
	}
	if got := c.TargetAt(-1, 1); got != nil {
		t.Errorf("outside of the canvas is %v", got)
	}
	c.ClearTargets()
	if got := c.TargetAt(2, 1); got != nil {
		t.Errorf("%v is still there", got)
	}
}

// pressesAt returns the key that a click on each column of the first row presses.
func pressesAt(c *Canvas) []Press {
	width, _ := c.Size()
	presses := make([]Press, width)
	for x := range presses {
		presses[x], _ = c.TargetAt(x, 0).(Press)
	}
	return presses
}

func wantPresses(t *testing.T, c *Canvas, want map[int]Press) {
	t.Helper()
	var last Press
	for x, got := range pressesAt(c) {
		if next, ok := want[x]; ok {
			last = next
		}
		if got != last {
			t.Errorf("column %d presses %q, want %q", x, got, last)
		}
	}
}

func TestButtonsAndHintsAreClickable(t *testing.T) {
	c := New(40, 1, nil)
	c.Buttons(1, 0, []Key{{Name: "R", Label: "立直"}, {Name: "Space", Label: "Pass"}}, &fullColor)
	wantPresses(t, c, map[int]Press{1: "r", 10: "", 12: "space", 25: ""})

	c = New(40, 1, nil)
	c.Hints(0, 40, 0, []Key{
		{Name: Mark.UpDown, Label: "Move"},
		{Name: "0-9", Label: "Type"},
		{Name: "?", Label: "聽牌"},
		{Name: "Esc", Label: "Back"},
	}, &fullColor)
	wantPresses(t, c, map[int]Press{23: "?", 29: "", 32: "esc"})
}

// TestHintsWithoutRoomAreNotClickable checks the hints that are left out.
func TestHintsWithoutRoomAreNotClickable(t *testing.T) {
	c := New(8, 1, nil)
	c.Hints(0, 8, 0, []Key{{Name: "Y", Label: "Yaku"}, {Name: "Q", Label: "Quit"}}, &fullColor)
	wantPresses(t, c, map[int]Press{2: "q"})
}

// TestHover puts the mouse on every cell. Only the target that a click hits lights up.
func TestHover(t *testing.T) {
	for name, p := range palettes() {
		t.Run(name, func(t *testing.T) {
			draw := func() *Canvas {
				c := New(12, 3, p.Felt)
				c.Text(1, 1, "東 ab", Pen{Ink: p.Mid})
				c.Target(1, 1, 5, 1, "text")
				c.Fill(7, 1, 2, 1, p.Ivory)
				c.Text(7, 1, "1", Pen{Ink: p.Red})
				c.Half(7, 4, p.Gold)
				c.Target(7, 0, 2, 3, "tile")
				return c
			}
			before := draw()
			for y := range 3 {
				for x := range 12 {
					c := draw()
					c.Hover(MouseAt(x, y), p)
					hit := c.TargetAt(x, y)
					for i, now := range c.cells {
						old := before.cells[i]
						shape := old.half[0] != nil
						lit := hit != nil && c.TargetAt(i%12, i/12) == hit && !shape
						if changed := now != old; changed != lit {
							t.Fatalf("the mouse on %d, %d lights up %d, %d = %v, want %v",
								x, y, i%12, i/12, changed, lit)
						}
						if now.text != old.text {
							t.Fatalf("%q becomes %q", old.text, now.text)
						}
					}
				}
			}
		})
	}
}

func TestHoverKeepsATileAndGold(t *testing.T) {
	p := &fullColor
	for name, tc := range map[string]struct{ pen, want Pen }{
		"text": {Pen{p.Mid, p.Felt, true, true, false}, Pen{p.OnHovered, p.Hovered, true, true, false}},
		"tile": {Pen{Ink: p.Red, Paper: p.Ivory}, Pen{Ink: p.Red, Paper: p.IvoryHovered}},
		"gold": {Pen{Ink: p.OnGold, Paper: p.Gold}, Pen{Ink: p.OnGold, Paper: p.Gold}},
		"mark": {Pen{Ink: p.Gold, Paper: p.FeltDark}, Pen{Ink: p.Gold, Paper: p.Hovered}},
	} {
		if got := p.hover(tc.pen); got != tc.want {
			t.Errorf("%s: %+v becomes %+v, want %+v", name, tc.pen, got, tc.want)
		}
	}
}

// TestTheMouseIsNowhereAtFirst checks that the zero value is not the first cell.
func TestTheMouseIsNowhereAtFirst(t *testing.T) {
	c := New(1, 1, fullColor.Felt)
	c.Target(0, 0, 1, 1, "a")
	before := c.String()
	if c.Hover(Mouse{}, &fullColor); c.String() != before {
		t.Error("the first cell lights up")
	}
	if c.Hover(MouseAt(0, 0), &fullColor); c.String() == before {
		t.Error("the first cell does not light up")
	}
}

func TestClickGuard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g ClickGuard
		if g.Active() {
			t.Error("the guard is active before it starts")
		}
		g.Start()
		time.Sleep(doubleClick - time.Nanosecond)
		if !g.Active() {
			t.Error("the guard is over too early")
		}
		time.Sleep(time.Nanosecond)
		if g.Active() {
			t.Error("the guard does not end")
		}
	})
}

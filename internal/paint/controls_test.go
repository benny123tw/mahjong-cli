package paint

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestHintsLeaveOutTheFirstOnes(t *testing.T) {
	keys := []Key{{Name: "Y", Label: "Yaku"}, {Name: "Q", Label: "離開"}}
	for width, want := range map[int]string{
		20: "    Y Yaku   Q 離開 ",
		16: "Y Yaku   Q 離開 ",
		14: "        Q 離開",
		7:  "Q 離開 ",
		5:  "     ",
	} {
		c := New(width, 1, nil)
		right := width
		if want[len(want)-1] == ' ' {
			right--
		}
		c.Hints(0, right, 0, keys, &fullColor)
		if got := plainText(c); got != want {
			t.Errorf("with %d columns the hints are %q, want %q", width, got, want)
		}
	}
}

func TestButtons(t *testing.T) {
	c := New(30, 1, nil)
	keys := []Key{{Name: "R", Label: "Ron", Hot: true}, {Name: "Space", Label: "Pass"}}
	end := c.Buttons(1, 0, keys, &fullColor)
	if got, want := plainText(c), "  R  Ron    Space  Pass       "; got != want {
		t.Errorf("the row is %q, want %q", got, want)
	}
	if end != 24 {
		t.Errorf("the next column is %d, want 24", end)
	}
	if got := c.at(2, 0).pen.Paper; got != fullColor.Gold {
		t.Errorf("the hot key is on %v, want gold", got)
	}
}

// TestLettersAreAsLargeAsTheirSlots checks the shape of each glyph, and the width that
// PixelWidth gives for it.
func TestLettersAreAsLargeAsTheirSlots(t *testing.T) {
	for r, glyph := range glyphs {
		for _, line := range glyph {
			if len(line) != len(glyph[0]) || strings.Trim(line, " #") != "" {
				t.Errorf("%c has the line %q", r, line)
			}
		}
		text := strings.Repeat(string(r), 2)
		width := PixelWidth(text)
		c := New(width+1, PixelRows, nil)
		c.Pixels(0, 0, text, red)
		for row := range strings.SplitSeq(plainText(c), "\n") {
			if !strings.HasSuffix(row, " ") {
				t.Errorf("%q is wider than %d:\n%s", text, width, plainText(c))
			}
		}
	}
	if got := PixelWidth(""); got != 0 {
		t.Errorf("no text has the width %d", got)
	}
}

func TestMarksHaveTheirWidth(t *testing.T) {
	for name, tc := range map[string]struct {
		mark string
		want int
	}{
		"edge": {Mark.Edge, 1}, "bar": {Mark.Bar, 1}, "back": {Mark.Back, 2}, "empty": {Mark.Empty, 3},
		"dot": {Mark.Dot, 1}, "stick": {Mark.Stick, 5}, "leader": {Mark.Leader, 1},
		"left and right": {Mark.LeftRight, 2}, "up and down": {Mark.UpDown, 2},
	} {
		if got := lipgloss.Width(tc.mark); got != tc.want {
			t.Errorf("the %s is %q with %d columns, want %d", name, tc.mark, got, tc.want)
		}
	}
	if wide := os.Getenv("RUNEWIDTH_EASTASIAN") == "1"; Blocks == wide {
		t.Errorf("block characters are in use: %v", Blocks)
	}
}

// TestWithWideBlocks runs tests in a new process, because lipgloss reads the setting only
// when the program starts.
func TestWithWideBlocks(t *testing.T) {
	cmd := exec.CommandContext(
		t.Context(), os.Args[0], "-test.v",
		"-test.run=^(TestMarksHaveTheirWidth|TestHalvesDoNotShowWithWideBlocks)$",
	)
	cmd.Env = append(os.Environ(), "RUNEWIDTH_EASTASIAN=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, name := range []string{"TestMarksHaveTheirWidth", "TestHalvesDoNotShowWithWideBlocks"} {
		if !strings.Contains(string(out), "--- PASS: "+name) {
			t.Errorf("%s did not run", name)
		}
	}
}

func TestHalvesDoNotShowWithWideBlocks(t *testing.T) {
	if Blocks {
		t.Skip("TestWithWideBlocks runs it")
	}
	c := New(5, 3, nil)
	c.Half(0, 0, red)
	c.Pixels(1, 0, "12", red)
	if got, want := plainText(c), "     \n     \n 12  "; got != want {
		t.Errorf("the canvas is %q, want %q", got, want)
	}
}

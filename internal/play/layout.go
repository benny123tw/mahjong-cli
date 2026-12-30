package play

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Tier identifies one of four breakpoint-derived layout sizes for the play
// screen. Higher tiers correspond to wider/taller terminals and unlock denser
// pond rows and wider zones.
type Tier int

const (
	TierFloor Tier = iota
	TierDefault
	TierExpanded
	TierMax
)

// tierConfig is the per-tier sizing record. minWidth is the column threshold
// that selects this tier; minHeight is the row threshold for Unicode mode;
// minHeightASCII is the row threshold for `--ascii` mode (which carries the
// 3-row boxed hand renderer and so needs more vertical headroom at the
// floor).
type tierConfig struct {
	minWidth       int
	minHeight      int
	minHeightASCII int
	tilesPerRow    int
	kami           int
	centre         int
	shimo          int
}

// tiers indexes by Tier and is consulted by every helper below. The Floor
// tier in --ascii mode also raises the minimum width to 64 (handled by
// minSize); tiers above Floor share width and height minimums across modes.
var tiers = [4]tierConfig{
	TierFloor: {
		minWidth:       60,
		minHeight:      20,
		minHeightASCII: 24,
		tilesPerRow:    6,
		kami:           23, // "Shimocha · West · 25000"; sideHeading shortens longer ones
		centre:         16,
		shimo:          23,
	},
	TierDefault: {
		minWidth:       80,
		minHeight:      24,
		minHeightASCII: 24,
		tilesPerRow:    6,
		kami:           20,
		centre:         36,
		shimo:          20,
	},
	TierExpanded: {
		minWidth:       100,
		minHeight:      30,
		minHeightASCII: 30,
		tilesPerRow:    8,
		kami:           28,
		centre:         40,
		shimo:          28,
	},
	TierMax: {
		minWidth:       120,
		minHeight:      36,
		minHeightASCII: 36,
		tilesPerRow:    10,
		kami:           32,
		centre:         48,
		shimo:          32,
	},
}

// asciiFloorWidth is the width minimum for the Floor tier when --ascii is on.
// Above Floor, ascii mode shares width minimums with Unicode.
const asciiFloorWidth = 64

// tierFor selects the highest tier whose width AND height minimums are both
// satisfied. Width and height tiers are computed independently and the
// selection is the minimum of the two ("height clamp"), so a 200×24 terminal
// renders at Default rather than Max.
//
// Returns (TierFloor, false) when no tier's minimums are satisfied — the
// caller renders the "Terminal too small" notice instead of the play layout.
func tierFor(width, height int, ascii bool) (Tier, bool) {
	wTier := -1
	hTier := -1
	for i := len(tiers) - 1; i >= 0; i-- {
		w := tiers[i].minWidth
		if Tier(i) == TierFloor && ascii {
			w = asciiFloorWidth
		}
		if width >= w && wTier == -1 {
			wTier = i
		}
		h := tiers[i].minHeight
		if ascii {
			h = tiers[i].minHeightASCII
		}
		if height >= h && hTier == -1 {
			hTier = i
		}
	}
	if wTier == -1 || hTier == -1 {
		return TierFloor, false
	}
	if wTier < hTier {
		return Tier(wTier), true
	}
	return Tier(hTier), true
}

// zoneWidths returns the (kamicha, centre, shimocha) column budgets for the
// given tier. The sum is at most the tier's minimum width; remaining columns
// absorb lipgloss padding.
//
// An ASCII tile is wider than a glyph, so in ASCII mode the side zones grow to
// hold a full pond row, and the centre gives up the columns.
func zoneWidths(tier Tier, ascii bool) (kami, centre, shimo int) {
	c := tiers[tier]
	kami, shimo = c.kami, c.shimo
	if ascii {
		pondRow := c.tilesPerRow * ASCIIPondRenderer{}.Width()
		kami, shimo = max(kami, pondRow), max(shimo, pondRow)
	}
	width, _ := tierMinSize(tier, ascii)
	return kami, min(c.centre, width-kami-shimo), shimo
}

// pondTilesPerRow returns the per-pond-row tile count for the given tier
// (6 / 6 / 8 / 10 for Floor / Default / Expanded / Max).
func pondTilesPerRow(tier Tier) int {
	return tiers[tier].tilesPerRow
}

// minSize returns the absolute floor — the smallest terminal that can render
// the play layout in the given mode. Used by the "too small" notice to tell
// the user what dimensions to resize to. Unicode: 60×20; --ascii: 64×24.
func minSize(ascii bool) (w, h int) {
	return tierMinSize(TierFloor, ascii)
}

// tierMinSize returns the (minWidth, minHeight) thresholds for a tier in the
// given mode. View consults this to decide whether to invoke `lipgloss.Place`
// centering on a larger terminal (centering only fires when the terminal
// equals or exceeds the active tier's minimum).
func tierMinSize(tier Tier, ascii bool) (w, h int) {
	c := tiers[tier]
	w = c.minWidth
	if tier == TierFloor && ascii {
		w = asciiFloorWidth
	}
	h = c.minHeight
	if ascii {
		h = c.minHeightASCII
	}
	return w, h
}

// fit draws a screen, and draws it again in the tight form when it is too large
// for the terminal. See Model.tight.
func (m Model) fit(draw func(Model) string) string {
	screen := draw(m)
	if m.width == 0 ||
		(lipgloss.Width(screen) <= m.width && lipgloss.Height(screen) <= m.height) {
		return screen
	}
	tight := m
	tight.tight = true
	return draw(tight)
}

// stack joins the parts of a screen with an empty row between them. The tight
// form keeps only the empty rows that the terminal has room for, and drops the
// top ones first.
func (m Model) stack(parts ...string) string {
	gaps := len(parts) - 1
	if m.tight {
		gaps = m.height
		for _, part := range parts {
			gaps -= lipgloss.Height(part)
		}
	}
	rows := make([]string, 0, 2*len(parts))
	for i, part := range parts {
		if i > 0 && len(parts)-i <= gaps {
			rows = append(rows, "")
		}
		rows = append(rows, part)
	}
	return strings.Join(rows, "\n")
}

// pack joins blocks into lines of at most width columns, with sep between the
// blocks of a line. A block that is wider than that gets a line of its own.
func pack(blocks []string, sep string, width int) []string {
	var lines []string
	for _, block := range blocks {
		if last := len(lines) - 1; last >= 0 {
			line := lipgloss.JoinHorizontal(lipgloss.Top, lines[last], sep, block)
			if lipgloss.Width(line) <= width {
				lines[last] = line
				continue
			}
		}
		lines = append(lines, block)
	}
	return lines
}

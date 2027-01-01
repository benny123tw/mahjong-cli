package play

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/text"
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

// tierConfig is the per-tier sizing record. minWidth and minHeight are the
// thresholds that select this tier.
type tierConfig struct {
	minWidth    int
	minHeight   int
	tilesPerRow int
}

// tiers indexes by Tier and is consulted by every helper below.
var tiers = [4]tierConfig{
	TierFloor:    {minWidth: 64, minHeight: 24, tilesPerRow: 6},
	TierDefault:  {minWidth: 80, minHeight: 24, tilesPerRow: 6},
	TierExpanded: {minWidth: 100, minHeight: 30, tilesPerRow: 8},
	TierMax:      {minWidth: 120, minHeight: 36, tilesPerRow: 10},
}

// tierFor selects the highest tier whose width AND height minimums are both
// satisfied. Width and height tiers are computed independently and the
// selection is the minimum of the two ("height clamp"), so a 200×24 terminal
// renders at Default rather than Max.
//
// Returns (TierFloor, false) when no tier's minimums are satisfied — the
// caller renders the "Terminal too small" notice instead of the play layout.
func tierFor(width, height int) (Tier, bool) {
	wTier := -1
	hTier := -1
	for i := len(tiers) - 1; i >= 0; i-- {
		if width >= tiers[i].minWidth && wTier == -1 {
			wTier = i
		}
		if height >= tiers[i].minHeight && hTier == -1 {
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

// zoneWidths returns the column budgets of the middle row for the given tier. A
// side zone holds exactly one full pond row, and the centre has the rest of the
// tier's minimum width.
func zoneWidths(tier Tier) (side, centre int) {
	c := tiers[tier]
	side = c.tilesPerRow * tileWidth
	return side, c.minWidth - 2*side
}

// pondTilesPerRow returns the per-pond-row tile count for the given tier
// (6 / 6 / 8 / 10 for Floor / Default / Expanded / Max).
func pondTilesPerRow(tier Tier) int {
	return tiers[tier].tilesPerRow
}

// minSize returns the absolute floor — the smallest terminal that can render
// the play layout. Used by the "too small" notice to tell the user what
// dimensions to resize to.
func minSize() (w, h int) {
	return tierMinSize(TierFloor)
}

// SizeNotice returns the text that replaces a screen when the terminal is too
// small, and "" when it is large enough or when its size is not known yet.
func SizeNotice(t *text.Texts, width, height int) string {
	if _, ok := tierFor(width, height); ok || width == 0 {
		return ""
	}
	minW, minH := minSize()
	return fmt.Sprintf(t.TooSmall, minW, minH, width, height)
}

// tierMinSize returns the (minWidth, minHeight) thresholds for a tier. View
// consults this to decide whether to invoke `lipgloss.Place` centering on a
// larger terminal (centering only fires when the terminal equals or exceeds the
// active tier's minimum).
func tierMinSize(tier Tier) (w, h int) {
	return tiers[tier].minWidth, tiers[tier].minHeight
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

// widest returns the text that needs the most columns.
func widest(texts ...string) string {
	return slices.MaxFunc(texts, func(a, b string) int {
		return cmp.Compare(lipgloss.Width(a), lipgloss.Width(b))
	})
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

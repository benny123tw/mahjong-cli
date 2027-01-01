package play

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// pondMaxVisibleTiles is the cap on visible discards per pond zone. Older
// discards scroll off with a `+N earlier` indicator. The cap is fixed across
// all layout tiers — pondTilesPerRow scales with the tier (see layout.go),
// but the visible cap stays at 12 by design.
const pondMaxVisibleTiles = 12

// renderPondZone formats a per-seat discard zone: up to pondMaxVisibleTiles
// most-recent discards in `tilesPerRow`-wide sub-rows. Older discards scroll
// off the top with a `+N earlier` indicator, which goes in front of the tiles
// when they all share one row. Returns empty when discards is empty.
//
// The caller derives `tilesPerRow` from the layout tier, so that pond density
// scales with it.
func (m Model) renderPondZone(discards []tile.Tile, tilesPerRow int) string {
	var lines []string

	overflow := 0
	visible := discards
	if len(visible) > pondMaxVisibleTiles {
		overflow = len(visible) - pondMaxVisibleTiles
		visible = visible[len(visible)-pondMaxVisibleTiles:]
	}

	if overflow > 0 {
		lines = append(lines, labelStyle.Render(fmt.Sprintf(m.texts().Earlier, overflow)))
	}

	for start := 0; start < len(visible); start += tilesPerRow {
		end := min(start+tilesPerRow, len(visible))
		row := visible[start:end]
		cells := make([]string, len(row))
		for i, t := range row {
			cells[i] = m.renderer.SmallTile(t)
		}
		lines = append(lines, strings.Join(cells, ""))
	}

	if tilesPerRow >= pondMaxVisibleTiles {
		return strings.Join(lines, " ")
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

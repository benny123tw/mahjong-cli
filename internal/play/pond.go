package play

import (
	"fmt"
	"strings"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// pondMaxVisibleTiles is the cap on visible discards per pond zone. Older
// discards scroll off with a `+N earlier` indicator. The cap is fixed across
// all layout tiers — pondTilesPerRow scales with the tier (see layout.go),
// but the visible cap stays at 12 by design (per the play-screen spec's
// pond-cap scenario).
const pondMaxVisibleTiles = 12

// pondTileRenderer is the subset of Renderer used for pond tiles. Unicode
// renderer's 1-row glyph form is used directly; ASCII boxed renderer is
// substituted with ASCIIPondRenderer for the compact 1-row form.
type pondTileRenderer interface {
	Tile(t tile.Tile) []string
}

// pondRendererFor returns the pond-specific renderer compatible with `r`:
// Unicode passes through (already 1-row); ASCII boxed routes to compact.
func pondRendererFor(r Renderer) pondTileRenderer {
	if _, ok := r.(ASCIIRenderer); ok {
		return ASCIIPondRenderer{}
	}
	return r
}

// renderPondZone formats a per-seat discard zone: up to pondMaxVisibleTiles
// most-recent discards in `tilesPerRow`-wide sub-rows. Older discards scroll
// off the top with a `+N earlier` indicator, which goes in front of the tiles
// when they all share one row. Returns empty when discards is empty.
//
// `tilesPerRow` is supplied by the caller from `pondTilesPerRow(tier)` so
// pond density scales with the active layout tier.
func renderPondZone(discards []tile.Tile, r Renderer, tilesPerRow int) string {
	pr := pondRendererFor(r)

	var lines []string

	overflow := 0
	visible := discards
	if len(visible) > pondMaxVisibleTiles {
		overflow = len(visible) - pondMaxVisibleTiles
		visible = visible[len(visible)-pondMaxVisibleTiles:]
	}

	if overflow > 0 {
		lines = append(lines, labelStyle.Render(fmt.Sprintf("+%d earlier", overflow)))
	}

	for start := 0; start < len(visible); start += tilesPerRow {
		end := min(start+tilesPerRow, len(visible))
		row := visible[start:end]
		cells := make([]string, len(row))
		for i, t := range row {
			cells[i] = pr.Tile(t)[0]
		}
		lines = append(lines, strings.Join(cells, ""))
	}

	if tilesPerRow >= pondMaxVisibleTiles {
		return strings.Join(lines, " ")
	}
	return strings.Join(lines, "\n")
}

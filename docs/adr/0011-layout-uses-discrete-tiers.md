# 11. The layout uses discrete tiers

## Status

Accepted on 2026-05-28. Replaces the fixed 80x24 layout of 2026-04-26. Changed on 2026-12-30: a screen that does not fit is drawn again in a tight form. Changed on 2026-12-31: both tile styles have the same sizes.

## Context

The first screen had one size, 80x24. Smaller terminals got an error, and larger ones got empty space. A row of discards holds a whole number of tiles, so its width cannot grow smoothly.

The first version of the tiers looked at the size of the terminal, but not at the size of the drawn screen. Late in a hand, melds and discards made the screen taller than a small terminal, and the top was cut off.

## Decision

The terminal size selects one of four tiers:

| Tier | Minimum size | Discards per row |
| --- | --- | --- |
| Floor | 64x24 | 6 |
| Default | 80x24 | 6 |
| Expanded | 100x30 | 8 |
| Max | 120x36 | 10 |

- Both the width and the height have to reach the minimum of a tier. A wide but short terminal gets the lower tier.
- These numbers are only in `internal/play/layout.go`. The widths of the zones follow from them, because every tile is four columns wide.
- A screen that is too large for the terminal is drawn a second time in a tight form. It drops empty rows and puts the discards of the top and bottom seats on one row each. It keeps every seat, every score, and the player's hand.
- The Chinese tiles and the ASCII tiles are two implementations of one `Renderer` interface. The settings of the main menu or `--ascii` select one at the start of a match. Both use the same tiers ([0012](0012-tiles-are-chinese-characters.md)).

We rejected smooth scaling, because it needs rounding rules for tiles. We rejected two tiers, because a medium terminal would then look the same as a large one.

## Consequences

- Tests cover the smallest terminal of each tier in both tile styles.
- The screen can switch to the tight form in the middle of a hand.

## Source

- `openspec/changes/archive/2026-04-26-add-tui-skeleton/design.md`
- `openspec/changes/flexible-play-layout/design.md`

Both files are in the tag `spectra-final`.

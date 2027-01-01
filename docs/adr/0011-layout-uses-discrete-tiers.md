# 11. The layout uses discrete tiers

## Status

Accepted on 2026-05-28. Replaces the fixed 80x24 layout of 2026-04-26. Changed on 2026-12-31: both tile styles have the same sizes. Changed on 2027-01-01: the screen is a table that fills the terminal. The four tiers are now three steps that do not depend on each other, and the tight form is gone.

## Context

The first screen had one size, 80x24. Smaller terminals got an error, and larger ones got empty space. A row of discards holds a whole number of tiles, so its width cannot grow smoothly.

The next version had four tiers, and a second, tight form for a screen that was too high. The height of the screen followed from the number of discards and melds, so the parts moved during a hand, and the hand of the player jumped when the form changed.

## Decision

The screen is a table, seen from above. Each part has a fixed place on it that only depends on the size of the terminal:

```
header           hand, honba, riichi sticks, wall, dora
upper row        the hand and the melds of the seat opposite
upper pond
left pond        console with the winds and the points        right pond
lower pond
hand             the tiles and the melds of the player
rail             last moves, message or waits, keys
```

A larger terminal adds parts, in three steps:

| Step | Needs | Adds |
| --- | --- | --- |
| Smallest | 64x24 | everything that the player needs |
| Wide | 75 columns for the wide console, 79 for the hands | a console with a place for each seat, and the hands at the sides |
| Panel | 118 columns | a panel beside the table with the dora, the points, and the last moves |
| Tall | 36 rows | front edges for the tiles in the ponds |

- The width and the height do not depend on each other. A wide but short terminal has the panel.
- A pond is the same in all terminals: three rows of six tiles, as on a real table. The last row can be longer. When there is no room for it, a number such as `+3` stands for the oldest discards.
- Spare rows go between the parts first, and then above and below the table.
- These numbers are only in `internal/play/layout.go`. The widths follow from them, because every tile is four columns wide.
- The Chinese tiles and the ASCII tiles are two implementations of one `Renderer` interface. The settings of the main menu or `--ascii` select one at the start of a match. Both use the same places ([0012](0012-tiles-are-chinese-characters.md)).

We rejected smooth scaling, because it needs rounding rules for tiles. We rejected more discards in a row on a large terminal, because players count the turns by the rows of six.

## Consequences

- The hand of the player never moves during a hand.
- The ponds at the sides share their rows with the melds of the same seat, so they close up when a seat has many melds.
- Tests check every size from 64x24 to 210x60 for parts that overlap. They draw the full screens at 64x24, 80x24, 100x30, and 120x36, in both tile styles and both languages.

## Source

- `openspec/changes/archive/2026-04-26-add-tui-skeleton/design.md`
- `openspec/changes/flexible-play-layout/design.md`

Both files are in the tag `spectra-final`.

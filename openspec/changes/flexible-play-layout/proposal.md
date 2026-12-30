## Summary

Replace the play screen's fixed 80×24 layout with breakpoint-derived sizing so the screen adapts to the user's terminal — wider terminals get denser pond rows and wider zones, smaller terminals (down to a 60×20 floor) still render usefully instead of showing the "too small" notice.

## Motivation

Today the play screen renders at exactly 80 columns × 24 rows. Smaller terminals get a `Terminal too small` notice; larger terminals waste the extra space (the 80×24 block is centered and never reflows). Players running tall terminals (40+ rows) or modern wide terminals (120+ columns) still see the same cramped layout, while users on narrow shells (60–79 columns) cannot play at all even though the data would fit with denser packing. Tools like `lazygit` and `k9s` demonstrate that TUIs benefit from responsive layout: more space → denser content; less space → graceful degradation, not a hard cutoff.

## Proposed Solution

Introduce four width/height breakpoints that drive zone widths, pond density, and reflow rules:

| Tier      | Min size  | Pond tiles/row | Opp zone | Centre zone | Notes                                      |
|-----------|-----------|----------------|----------|-------------|--------------------------------------------|
| Floor     | 60×20     | 4              | ~16      | ~24         | Short footer; forces Unicode hand          |
| Default   | 80×24     | 6              | 20       | 36          | Today's exact layout                       |
| Expanded  | 100×30    | 8              | 28       | 40          | Hand+melds always inline                   |
| Max       | 120×36+   | 10             | 32       | 48          | End-panel reveal becomes fluid             |

Below 60×20 (or when `--ascii` is enabled, below a higher floor that accommodates the 3-row boxed hand), the existing "Terminal too small" notice still fires. Above each tier's threshold the renderer picks denser values without the user opting in. End-panel and standings stay non-fluid below 120w (rendered at intrinsic width and centered) and become fluid only at the Max tier; this scopes the change to live-play rendering while leaving the reveal panels stable.

Implementation replaces the constants `targetWidth`, `targetHeight`, `kamichaZoneWidth`, `centreZoneWidth`, `shimochaZoneWidth`, `toimenZoneWidth`, and `pondTilesPerRow` with functions of the model's `width`/`height`. Lipgloss primitives (`JoinHorizontal`, `JoinVertical`, `Width`, `Place`) are sufficient — no new layout dependency.

## Non-Goals

- **Pond review / drill-in**: navigating into a seat's full pond to see scrolled-off discards is a separate later proposal. This change does not add new keys, modal state, or `Update` routing changes.
- **New tile sizes**: tiles remain atomic (Unicode 3-cell glyphs, ASCII boxed 4×3, ASCII compact 4×1). No new renderer is introduced.
- **Fluid end-panel below 120w**: `renderEndPanel` and `renderStandings` keep intrinsic-width centering until the Max tier. Making them fluid at every tier doubles the test surface for a low-traffic screen.
- **`pondMaxVisibleTiles` growth**: the cap stays at 12. Letting the cap grow with terminal height is properly the pond-review proposal's territory.

## Alternatives Considered

- **Charm/lipgloss flexbox layout helper**: a declarative grow/shrink/min/max system would be more powerful, but the layout has only three horizontal columns and a fixed vertical stack — three sizing functions and a breakpoint table cover every case the current design needs. Adopting a flex helper would be premature.
- **Single fluid mode (no tiers)**: pure linear interpolation between min/max sizes produces awkward intermediate states (5.5 tiles per pond row, fractional zone widths). Discrete tiers map cleanly to discrete pond/row choices.
- **Lower the floor to <60w with full text fallback**: at 50-wide a 14-tile hand barely fits and four pond zones overlap. The complexity of partial layouts at very narrow widths outweighs the small set of users who would benefit.

## Impact

- Affected specs: `play-screen` (Modified — layout requirements rewrite at lines 75, 89–102, 187, 198–201; new breakpoint scenarios)
- Affected code:
  - Modified: `internal/play/play.go` (replace constants with sizing functions; update `View` small/large branches; update `renderMidRow` zone widths; update `renderHand` wrap threshold)
  - Modified: `internal/play/pond.go` (replace `pondTilesPerRow` constant with width-derived value; thread through render call sites)
  - Modified: `internal/play/render.go` (no signature changes expected; possible doc updates)
  - Modified: `internal/play/play_test.go` (update fixture sizes; add breakpoint scenarios)
  - Modified: `internal/play/render_test.go` (extend pond-row coverage)
  - Modified: `openspec/specs/play-screen/spec.md` (delta-applied via this change's spec file)

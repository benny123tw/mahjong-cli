## 1. Layout Helpers (TDD)

- [x] 1.1 Add `internal/play/layout_test.go` with table-driven tests for `tierFor`, `zoneWidths`, `pondTilesPerRow`, and `minSize` covering design.md's **Decision: Breakpoint table** (Floor/Default/Expanded/Max boundaries plus sub-floor cases) — per **Decision: Discrete breakpoint tiers, not linear interpolation** — and include ascii-mode rows so **Decision: `--ascii` mode raises the floor** is exercised
- [x] 1.2 Implement `internal/play/layout.go` exposing the `Tier` enum, `tierFor(width, height, ascii)`, `zoneWidths(tier)`, `pondTilesPerRow(tier)`, and `minSize(ascii)` per **Decision: Sizing functions live in a new `internal/play/layout.go`**
- [x] 1.3 Run `go test ./internal/play/...` and confirm `layout_test.go` passes; iterate until green

## 2. play.go Integration (Play Screen Layout)

- [x] 2.1 Thread the ascii flag from the `play` cobra command through the `Model` constructor (or surface it via a `Renderer.IsASCII()` discriminator) so `View` can call `minSize(ascii)` and `tierFor(width, height, ascii)`
- [x] 2.2 Update `View()` sub-floor branch to use `minSize(ascii)` and rewrite the notice to read `Terminal too small — need <minW>×<minH>, got <w>×<h>`, satisfying the "Play Screen Layout" Sub-floor terminal scenario and the updated "Window Size Captured On Model" requirement
- [x] 2.3 Replace the `kamichaZoneWidth`/`centreZoneWidth`/`shimochaZoneWidth` constants in `renderMidRow` with `zoneWidths(tier)`, and update `renderToimenRow`/`renderOpponentMelds` to use `m.width` as the Toimen budget — implementing the "Play Screen Layout Breakpoints" requirement
- [x] 2.4 Replace the `lipgloss.Width(combined) > targetWidth` reflow threshold in `renderHand` with the active tier's width minimum so hand+melds stay inline at Expanded/Max tiers per "Play Screen Layout"
- [x] 2.5 Update the `lipgloss.Place` centering wrapper to fire on the active tier's minimum (not the legacy 80×24 floor) so larger terminals center the active-tier block within `m.width × m.height`

## 3. pond.go Integration

- [x] 3.1 Add a `tilesPerRow` parameter to `renderPondZone` and thread `pondTilesPerRow(tier)` through every call site; confirm `pondMaxVisibleTiles` stays at 12 across all tiers per the "Play Screen Layout" pond-cap scenario

## 4. End Panel and Standings

- [x] 4.1 Confirm `renderEndPanel` and `renderStandings` continue to render at intrinsic widths below the Max tier with no new per-tier branching, per **Decision: End panel and standings stay non-fluid below Max**
- [x] 4.2 At the Max tier, validate the centered wrapper accommodates a 14-tile face-up hand row in `renderEndPanel` without clipping; add a regression test exercising a Max-tier reveal panel with melds on every seat

## 5. Visual Parity

- [x] 5.1 Run existing Default-tier rendering tests at exactly 80×24 — confirm they pass byte-equivalent with no snapshot updates per **Decision: Visual parity at 80×24**; treat any diff as a regression to fix in the implementation, not the test

## 6. Spec Validation and Open Questions

- [x] 6.1 Update `play_test.go` cases that rely on the "Window Size Captured On Model" example table so dimension-capture assertions match the spec's tier-selection table (e.g., `{120, 24}` → Default, not Max)
- [x] 6.2 Run `spectra validate flexible-play-layout` and confirm the play-screen delta validates against the current spec, per **Decision: Spec-delta strategy**
- [x] 6.3 Resolve the two open questions from design.md: (a) confirm Centre column content at Expanded tier reuses Default-tier content with no new info lines, and (b) exercise `--ascii` mode at 64×24 with a worst-case fixture (14 hand tiles + 2 melds + max ponds); if rendering overflows, raise the ascii floor in `layout.go` and update both the spec delta and design.md to match

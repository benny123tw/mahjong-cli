## MODIFIED Requirements

### Requirement: Play Screen Layout

The system SHALL render a play layout sized according to the breakpoint tier selected by `tierFor(m.width, m.height, ascii)` (see "Play Screen Layout Breakpoints"). The layout SHALL contain the following regions in documented fixed positions: a status line at the top; a toimen (opposite seat) horizontal tile-back row plus seat label; **four per-seat discard zones** — one for each seat (toimen above, your zone below, kamicha on the left, shimocha on the right) — each rendering up to 12 most-recent discards in tier-derived sub-row widths, with older discards scrolling off the top with a `+N earlier` indicator; a centre region showing round wind, honba count, wall-remaining count, and the active dora indicator tile; the player's hand at the bottom, rendered as a sorted 13-tile main row with the just-drawn 14th tile visually separated at the right end by a single tile-slot gap when the state is `AwaitingDiscard{Human}`; and an action button row footer that doubles as the call-window prompt when applicable.

For each opponent seat (Kamicha/East, Toimen/North, Shimocha/West), the system SHALL render that seat's open melds inline within the seat's zone, between the seat-label header and the zone's other content (face-down hand row for Toimen, discard pond for Kamicha and Shimocha). The meld block SHALL be produced by `renderOpenMeldsForSeat(seat)` and SHALL use the same seat-source markers (`[E]`/`[S]`/`[W]`/`[N]` attached to the called tile, `[A]` as a meld-level prefix for ankan) as the human's per-hand meld rendering.

When an opponent has zero open melds, the meld region SHALL contribute nothing to the rendered output for that zone — no extra line, no `(none)` label.

When the meld block's rendered width exceeds the zone's column budget for the active tier (the per-tier widths listed in "Play Screen Layout Breakpoints" — Kamicha and Shimocha use the side-zone width; Toimen uses the full terminal width), the system SHALL re-render the meld block as one meld per line stacked vertically via `lipgloss.JoinVertical`, capped at 2 lines. When even the 2-line stack does not fit (the cumulative width of the first M melds across 2 lines exceeds 2 × zoneWidth), the system SHALL render only the first N melds whose cumulative width fits in 2 × zoneWidth, then append a `+K more` suffix on a third line of the zone where K is the count of unrendered melds.

The human seat's per-zone rendering in the four-quadrant layout SHALL NOT render melds in this opponent-style location. The human's melds continue to render to the right of the concealed-hand row per the existing Open Meld Display For Human Player requirement; double-rendering is forbidden.

The rendered output at exactly 80 columns × 24 rows (the Default tier minimum) SHALL be byte-equivalent to the pre-change rendering for any given game state, including the byte-identical rendering for opponents with zero open melds.

#### Scenario: All regions render at sufficient terminal size

- **WHEN** the play screen is active and `tea.WindowSizeMsg` reports a size at or above the active mode's floor (60×20 in Unicode mode, 64×24 in `--ascii` mode)
- **THEN** the rendered output contains the status line, toimen tile-backs, four per-seat discard zones, centre round/honba/wall/dora region, player's hand with cursor, and action footer in their documented positions for the selected tier
- **AND** no centre pond is rendered (centre region is reserved for round info, not discards)

#### Scenario: Default tier rendering is byte-equivalent to legacy

- **WHEN** `tea.WindowSizeMsg` reports exactly 80 columns × 24 rows in Unicode mode
- **THEN** the rendered output is byte-equivalent to the pre-change rendering for the same game state
- **AND** snapshot tests covering Default-tier rendering pass without modification

#### Scenario: Larger terminal selects a higher tier

- **WHEN** `tea.WindowSizeMsg` reports a size that satisfies a higher tier's width AND height minimums
- **THEN** the layout renders at that higher tier (denser pond rows, wider zones) inside the visible area
- **AND** the layout block is centered within `m.width × m.height` via `lipgloss.Place`
- **AND** zone widths sum to at most `m.width` minus padding, so no region overflows the terminal

##### Example: tier selection by dimension

| WindowSizeMsg | Tier selected | Pond tiles/row | Kami/Centre/Shimo zones |
| ------------- | ------------- | -------------- | ----------------------- |
| {60, 20}      | Floor         | 4              | 16/24/16                |
| {80, 24}      | Default       | 6              | 20/36/20                |
| {100, 30}     | Expanded      | 8              | 28/40/28                |
| {120, 36}     | Max           | 10             | 32/48/32                |
| {200, 24}     | Default       | 6              | 20/36/20                |
| {120, 28}    | Default       | 6              | 20/36/20                |
| {100, 24}    | Default       | 6              | 20/36/20                |

#### Scenario: Sub-floor terminal shows a notice

- **WHEN** `tea.WindowSizeMsg` reports fewer than 60 columns, fewer than 20 rows, or — in `--ascii` mode — fewer than 64 columns or fewer than 24 rows
- **THEN** the screen renders only a `Terminal too small — need <minW>×<minH>, got <w>×<h>` notice in place of the play layout
- **AND** the minimum dimensions in the notice match the active mode's floor (60×20 for Unicode, 64×24 for `--ascii`)

#### Scenario: Discard pond wrap follows the tier's tiles-per-row

- **GIVEN** the human player has discarded 7 tiles and the active tier is Default (6 tiles per row)
- **WHEN** the View renders the player's discard zone
- **THEN** the zone shows 6 tiles in the first sub-row and 1 tile in the second sub-row

##### Example: pond wrap by tier

| Tier      | Tiles per row | 7 discards rendered as     |
| --------- | ------------- | -------------------------- |
| Floor     | 4             | 4 + 3                      |
| Default   | 6             | 6 + 1                      |
| Expanded  | 8             | 7 (single row)             |
| Max       | 10            | 7 (single row)             |

#### Scenario: Pond cap at 12 visible discards with overflow indicator

- **GIVEN** the toimen player has discarded 14 tiles in the round and the active tier is Default
- **WHEN** the View renders the toimen discard zone
- **THEN** the zone shows the 12 most recent discards (2 sub-rows of 6)
- **AND** a `+2 earlier` indicator marks that older discards exist
- **AND** `pondMaxVisibleTiles` remains 12 across all tiers

#### Scenario: Drawn tile is visually separated from the sorted main hand

- **GIVEN** the underlying state is `AwaitingDiscard{Human}` and the human's hand has 14 tiles (13 sorted + the just-drawn tile at index 13)
- **WHEN** the View renders the hand region
- **THEN** the leftmost 13 tiles render densely as one block in canonical sort order
- **AND** a one-tile-slot horizontal gap appears between the 13th rendered tile and the 14th tile
- **AND** the 14th tile renders alone at the rightmost slot

##### Example: gap layout in Unicode mode

- **GIVEN** sorted hand `[1m, 1m, 2m, 3m, 5p, 5p, 6p, 7p, 1s, 1s, 7z, 7z, 7z]` and drawn tile `4m`
- **WHEN** the View renders the hand region
- **THEN** the rendered string is the 13 sorted tiles glued together with no separator (each tile being `<glyph><VS-15> ` per the Tile Rendering Strategy), then a single empty tile-slot of horizontal whitespace, then the rendered drawn tile `4m`

#### Scenario: No gap when not in AwaitingDiscard

- **GIVEN** the underlying state is `AwaitingClaims`, `AwaitingDraw`, or `RoundOver`, with the human's hand at exactly 13 tiles
- **WHEN** the View renders the hand region
- **THEN** all 13 tiles render densely with no gap; the drawn-tile separator only appears in `AwaitingDiscard{Human}`

#### Scenario: Opponent zone renders open melds when present

- **GIVEN** Kamicha (East) has called a single pon of 5p from South
- **WHEN** the play screen renders
- **THEN** Kamicha's zone contains the seat label `Kamicha · East · <score>`, then a meld row containing the pon of 5p with the called-tile marker `[S]` attached to the called tile, then the discard pond
- **AND** the meld row appears between the seat label and the discard pond (above the pond)

#### Scenario: Opponent zone with zero melds is unchanged

- **GIVEN** Toimen (North) has zero open melds
- **WHEN** the play screen renders
- **THEN** the Toimen zone rendering is byte-identical to the pre-change output for that zone (no extra line, no placeholder text)

#### Scenario: Wide meld block wraps to a second line

- **GIVEN** Shimocha (West) has called two pons whose combined width exceeds the active tier's Shimocha zone budget
- **WHEN** the play screen renders
- **THEN** the Shimocha zone renders the two pons stacked vertically (one meld per line) via `lipgloss.JoinVertical`
- **AND** each line's rendered width is at most the active tier's Shimocha zone width

##### Example: meld wrap budget by tier

| Tier      | Shimocha zone width | 2-pon block fits in 1 line? |
| --------- | ------------------- | --------------------------- |
| Floor     | 16                  | No (wraps)                  |
| Default   | 20                  | No (wraps)                  |
| Expanded  | 28                  | Yes (single line)           |
| Max       | 32                  | Yes (single line)           |

#### Scenario: Pathological meld count truncates with +K more

- **GIVEN** Kamicha (East) has called 4 ankans and the active tier is Default
- **WHEN** the play screen renders
- **THEN** the Kamicha zone renders only the first N ankans whose cumulative width fits within 2 × 20 columns
- **AND** a third line in the zone reads `+K more` where K is the count of unrendered melds (4 minus N)

##### Example: zone-width handling cases (Default tier)

| Scenario              | Meld block raw width | Zone width | Rendered shape                        |
| --------------------- | -------------------- | ---------- | ------------------------------------- |
| 1 pon on Kamicha      | ~10 cols             | 20         | one line, fits as-is                  |
| 2 pons on Kamicha     | ~22 cols             | 20         | two lines, one meld each              |
| 3 pons on Kamicha     | ~33 cols             | 20         | two lines fit 2 melds, +1 more        |
| 4 ankans on Kamicha   | ~56 cols             | 20         | two lines fit 2 ankans, +2 more       |
| 3 pons on Toimen      | ~33 cols             | 80         | one line, fits as-is                  |


<!-- @trace
source: flexible-play-layout
updated: 2026-05-07
code:
  - internal/play/play.go
  - internal/play/pond.go
  - internal/play/layout.go
tests:
  - internal/play/play_test.go
  - internal/play/render_test.go
-->

---
### Requirement: Window Size Captured On Model

The system SHALL update the model's width and height fields whenever `tea.WindowSizeMsg` is received, and the View method SHALL consult those values to select a layout tier per "Play Screen Layout Breakpoints".

#### Scenario: WindowSizeMsg updates model

- **WHEN** the program receives `tea.WindowSizeMsg{Width: W, Height: H}`
- **THEN** the next call to View observes model.width = W and model.height = H
- **AND** the rendered output reflects the tier selected by `tierFor(W, H, ascii)`

##### Example: dimension capture and tier selection (Unicode mode)

| WindowSizeMsg | model.width | model.height | View renders                                            |
| ------------- | ----------- | ------------ | ------------------------------------------------------- |
| {80, 24}      | 80          | 24           | Default tier, top-left aligned                          |
| {120, 40}     | 120         | 40           | Max tier, centered                                      |
| {100, 30}     | 100         | 30           | Expanded tier, centered                                 |
| {60, 20}      | 60          | 20           | Floor tier, top-left aligned                            |
| {59, 20}      | 59          | 20           | "Terminal too small — need 60×20, got 59×20" notice     |
| {80, 19}      | 80          | 19           | "Terminal too small — need 60×20, got 80×19" notice     |
| {120, 24}     | 120         | 24           | Default tier (height clamps tier below width's max)     |

## ADDED Requirements

### Requirement: Play Screen Layout Breakpoints

The system SHALL select one of four layout tiers — **Floor**, **Default**, **Expanded**, **Max** — based on the model's `width`, `height`, and the active renderer mode (Unicode vs `--ascii`). The selected tier determines `pondTilesPerRow` and the three side-zone widths (`kamichaZoneWidth`, `centreZoneWidth`, `shimochaZoneWidth`) consumed by `renderMidRow`. The Toimen zone width SHALL equal the model's `width`.

The tier selection function `tierFor(width, height, ascii)` SHALL return the highest tier whose width minimum AND height minimum are both satisfied. Width tier and height tier are computed independently and the selected tier is the minimum of the two. When neither the Unicode-mode floor (60×20) nor the `--ascii`-mode floor (64×24) is satisfied, the View SHALL render the "Terminal too small" notice in place of the play layout.

The breakpoint table is normative:

| Tier      | Min width | Min height | Min height (`--ascii`) | Pond tiles/row | Kamicha zone | Centre zone | Shimocha zone |
| --------- | --------- | ---------- | ---------------------- | -------------- | ------------ | ----------- | ------------- |
| Floor     | 60        | 20         | 24                     | 4              | 16           | 24          | 16            |
| Default   | 80        | 24         | 24                     | 6              | 20           | 36          | 20            |
| Expanded  | 100       | 30         | 30                     | 8              | 28           | 40          | 28            |
| Max       | 120       | 36         | 36                     | 10             | 32           | 48          | 32            |

The Floor tier in `--ascii` mode requires width ≥ 64 (not 60) because the boxed `ASCIIRenderer` hand consumes 3 vertical rows and a 14-tile boxed hand at 4 cells per tile needs 56 columns of horizontal space plus padding.

#### Scenario: Tier selection picks the highest satisfied tier

- **WHEN** `tierFor(width, height, ascii=false)` is called
- **THEN** it returns the highest tier whose `Min width` ≤ width AND `Min height` ≤ height
- **AND** when no tier's minimums are satisfied, the caller renders the "Terminal too small" notice

##### Example: tier selection cases

| width | height | ascii | tierFor result | Why                                      |
| ----- | ------ | ----- | -------------- | ---------------------------------------- |
| 80    | 24     | false | Default        | Default minimums met; Expanded width fails |
| 100   | 30     | false | Expanded       | Expanded minimums met; Max width fails   |
| 100   | 24     | false | Default        | Expanded height fails (24 < 30)          |
| 200   | 24     | false | Default        | Same as above; height clamps             |
| 120   | 36     | false | Max            | All Max minimums met                     |
| 120   | 36     | true  | Max            | ascii mode shares non-Floor minimums     |
| 60    | 20     | false | Floor          | Unicode floor met                        |
| 60    | 20     | true  | (notice)       | ascii floor requires 64×24               |
| 64    | 24     | true  | Floor          | ascii floor met                          |
| 59    | 30     | false | (notice)       | Width below all tier minimums            |

#### Scenario: Zone widths sum to at most width

- **WHEN** the active tier has side-zone widths `(kami, centre, shimo)`
- **THEN** `kami + centre + shimo` ≤ the tier's minimum width
- **AND** the remaining columns absorb lipgloss padding

##### Example: zone width totals

| Tier      | Min width | Kami + Centre + Shimo | Slack |
| --------- | --------- | --------------------- | ----- |
| Floor     | 60        | 16 + 24 + 16 = 56     | 4     |
| Default   | 80        | 20 + 36 + 20 = 76     | 4     |
| Expanded  | 100       | 28 + 40 + 28 = 96     | 4     |
| Max       | 120       | 32 + 48 + 32 = 112    | 8     |

<!-- @trace
source: flexible-play-layout
updated: 2026-05-07
code:
  - internal/play/layout.go
tests:
  - internal/play/layout_test.go
-->

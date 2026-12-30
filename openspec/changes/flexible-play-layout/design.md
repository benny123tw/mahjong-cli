## Context

The play screen at `internal/play/play.go` is the live TUI for `mahjong play`. It renders into a fixed 80-column × 24-row block, hard-coded via `targetWidth = 80` and `targetHeight = 24`. The `View` method has three states:

1. `m.width > 0 && (m.width < targetWidth || m.height < targetHeight)` → render only `"Terminal too small"` notice.
2. Sufficient size → render the full layout. When the terminal is larger than the target, `lipgloss.Place(m.width, m.height, Center, Center, body)` centers the 80×24 block; nothing reflows.
3. `m.width == 0` (no `WindowSizeMsg` received yet) → render at intrinsic width.

The four-quadrant mid-row uses fixed zone widths: `kamichaZoneWidth = 20`, `centreZoneWidth = 36`, `shimochaZoneWidth = 20`, `toimenZoneWidth = 80`. Pond rendering uses `pondTilesPerRow = 6` and `pondMaxVisibleTiles = 12`. The hand wraps to a second line only when the joined `concealed + gap + melds` width exceeds `targetWidth`.

The `Renderer` interface (`internal/play/render.go`) reports `Width()` and `Lines()` per implementation: `UnicodeRenderer` is 3×1, `ASCIIRenderer` is 4×3, `ASCIIPondRenderer` is 4×1. These are atomic — a tile cannot be made fluid.

The play-screen spec (`openspec/specs/play-screen/spec.md`, "Play Screen Layout" requirement and its scenarios at lines 89–102, 187, 198–201) requires the fixed 80×24 behavior. Any code change must be paired with a spec delta.

Pond review (drill-in to see scrolled-off discards) was discussed alongside this change but is explicitly deferred to a separate proposal. This design must produce primitives the later proposal can build on (a fluid viewport that a modal can size against), but must not introduce modal state, new keys, or `Update` routing changes here.

## Goals / Non-Goals

**Goals:**

- Replace fixed sizing constants with breakpoint-derived sizing functions so the play screen adapts to `(m.width, m.height)`.
- Lower the usable floor: terminals between 60×20 and 79×23 render the play screen instead of the "too small" notice.
- Use additional space at 100+ columns and 30+ rows: denser pond rows, wider zones, more breathing room.
- Keep existing 80×24 visual output **byte-equivalent** to today, so users on the canonical size see no change.
- Update the play-screen spec to document the breakpoint table as the new normative requirement.

**Non-Goals:**

- Pond drill-in / modal review is out of scope; deferred to the next proposal.
- New tile renderers (e.g., 6×4 boxed tiles at large sizes) are out of scope.
- Fluid `renderEndPanel` / `renderStandings` below the Max tier (120w) is out of scope; they remain centered at intrinsic width.
- Growing `pondMaxVisibleTiles` with terminal height; the cap stays 12 in this change.
- Below 60w or 20h: the existing "Terminal too small" notice still fires unchanged.

## Decisions

### Decision: Discrete breakpoint tiers, not linear interpolation

Sizing functions are step functions over four tiers (Floor / Default / Expanded / Max) rather than linear interpolation between min and max sizes.

**Rationale**: Pond density is integer-valued (`pondTilesPerRow` ∈ {4, 6, 8, 10}). Linear interpolation produces fractional tiles per row which round messily. Discrete tiers are also easier to spec and test — each tier has named scenarios in the spec delta and matching unit tests. Lazygit and k9s both use breakpoint-style behavior, not linear scaling.

**Alternatives considered**:

- *Linear interpolation*: would require ad-hoc rounding rules; harder to spec.
- *Two tiers (small / large)*: too coarse — a 100×30 user gets the same rendering as a 200×60 user.
- *Five+ tiers*: marginal benefit per added breakpoint; harder to test exhaustively.

### Decision: Breakpoint table

| Tier      | Width  | Height | Pond tiles/row | Kami zone | Centre zone | Shimo zone |
|-----------|--------|--------|----------------|-----------|-------------|------------|
| Floor     | 60–79  | 20–23  | 4              | 16        | 24          | 16         |
| Default   | 80–99  | 24–29  | 6              | 20        | 36          | 20         |
| Expanded  | 100–119| 30–35  | 8              | 28        | 40          | 28         |
| Max       | 120+   | 36+    | 10             | 32        | 48          | 32         |

Width tier is selected by `m.width`; height tier may further suppress higher tiers when `m.height` is below the tier's row floor (i.e., a 120×24 terminal renders at the **Default** tier, not Max, because vertical budget can't accommodate the Max layout's row budget). The selection rule: `tier = min(widthTier, heightTier)`.

The Toimen zone width remains the full terminal width for that row (it spans horizontally across the top, replacing the legacy `toimenZoneWidth = 80` constant).

**Rationale**: Zone widths sum to less than `m.width` at every tier (16+24+16=56 ≤ 60, 20+36+20=76 ≤ 80, 28+40+28=96 ≤ 100, 32+48+32=112 ≤ 120) so lipgloss padding fills the remainder. The height-clamp prevents Max-tier from rendering on very wide / very short terminals where the vertical layout would not fit.

### Decision: `--ascii` mode raises the floor

When `--ascii` is set, the play screen uses `ASCIIRenderer` for the hand which is 3 rows tall (vs 1 row for Unicode). The 60×20 floor is too tight to fit a 3-row hand plus the rest of the layout. In `--ascii` mode, the floor is raised to **64×24**.

**Rationale**: The boxed hand consumes 2 extra rows. Either we (a) introduce a compact hand renderer at floor (new code path, more test surface), or (b) require a slightly larger terminal in `--ascii` mode. (b) is simpler and the user opted into `--ascii` knowing it's verbose. The 64-column figure preserves the 14-tile hand at 4 cells = 56 cells plus padding.

**Alternatives considered**:

- *Compact hand renderer at floor in --ascii mode*: doubles the renderer permutations to test; rejected.
- *Force Unicode hand even in --ascii mode at floor*: violates user's explicit `--ascii` choice; rejected.

### Decision: End panel and standings stay non-fluid below Max

`renderEndPanel` (four face-up hands × 14 tiles + melds + yaku breakdown) and `renderStandings` continue to render at intrinsic widths and rely on a centered wrapper. They become fluid only at the Max tier (120+ width), where the four 14-tile rows of face-up hands have headroom to expand.

**Rationale**: The reveal panels are read-only screens displayed for seconds, not minutes. The player isn't making decisions there. Fluidifying them at every tier multiplies test scenarios for low-traffic code. Confining fluid behavior to live play and the Max tier scopes the change tightly.

**Alternatives considered**:

- *Fluid at every tier*: would require per-tier scenarios for end-panel rendering, adding ~6 spec scenarios with marginal user benefit.
- *Always intrinsic-width*: leaves the Max tier looking sparse for end-of-hand reveals; rejected on aesthetics.

### Decision: Sizing functions live in a new `internal/play/layout.go`

Add a new file `internal/play/layout.go` that exports unexported sizing helpers consumed by `play.go` and `pond.go`:

```go
type Tier int
const (
    TierFloor Tier = iota
    TierDefault
    TierExpanded
    TierMax
)
func tierFor(width, height int, ascii bool) Tier
func zoneWidths(tier Tier) (kami, centre, shimo int)
func pondTilesPerRow(tier Tier) int
func minSize(ascii bool) (w, h int)
```

**Rationale**: Centralizes the breakpoint table in one place. `play.go` is already large (1500+ lines); adding sizing into it would worsen that. `pond.go` and `play.go` both consume the helpers, so a shared package-internal file is the natural home.

**Alternatives considered**:

- *Methods on Model*: ties sizing to Model state when it's a pure function of `(width, height, ascii)`; rejected.
- *In `render.go`*: that file is about tile rendering, not screen layout; rejected on cohesion.

### Decision: Spec-delta strategy

The play-screen spec currently has one large "Play Screen Layout" requirement that hard-codes 80×24 across multiple lines. The delta will:

- **MODIFIED**: rewrite the "Play Screen Layout" requirement text to describe the breakpoint-tiered behavior in the abstract (no specific dimensions in the requirement statement; the breakpoint table is referenced).
- **ADDED**: a new "Play Screen Layout Breakpoints" requirement containing the breakpoint table and tier-selection rule (height-clamp).
- **MODIFIED**: the four resize scenarios at spec.md lines 89–102 are rewritten to cover Floor / Default / Expanded / Max tiers and the sub-floor "too small" cutoff.
- **MODIFIED**: the explicit dimension references at lines 187, 198–201 (the `m.width/m.height` test table) are rewritten to enumerate per-tier rendering decisions.

**Rationale**: Splitting the breakpoint table into its own requirement makes future tweaks (adjusting a tier's dimensions, adding a new tier) a localized spec change rather than a rewrite of the master layout requirement.

### Decision: Visual parity at 80×24

At exactly 80×24, the rendered output is byte-equivalent to the pre-change output. This is a design constraint, not a side effect: the existing snapshot tests for Default-tier rendering must continue to pass without updates.

**Rationale**: The Default tier IS today's layout. Anything that renders differently at 80×24 is a regression. This constraint anchors the implementation: sizing functions at `tier = TierDefault` must return exactly today's constants (`kami=20, centre=36, shimo=20, pondTilesPerRow=6`).

## Risks / Trade-offs

- **[Risk] Snapshot test churn at 80×24** → Mitigation: design parity constraint above; CI failure is the regression detector.
- **[Risk] Lipgloss `Width()` returns wrong cell count for Unicode mahjong glyphs in some terminals (the East-Asian-Wide vs monochrome ambiguity already documented in `render.go:54-65`)** → Mitigation: zone width budgets use the renderer's `Width()` slot count (3 for Unicode, 4 for ASCII), so we measure in the same units the renderer reports. This is what the current code does and the assumption remains valid.
- **[Risk] Players on rare 79-column terminals see a behavior change (today: "too small"; new: Floor tier)** → Mitigation: this is the change's intent. If the new rendering is broken for them, they fall back to a smaller terminal manually.
- **[Trade-off] Height-clamp means a 200×24 terminal renders at Default, not at higher tiers** → Accepted: vertical budget genuinely matters; rendering Max tier in 24 rows would overflow.
- **[Risk] `--ascii` mode floor at 64×24 is undiscoverable; users between 60×20 and 64×23 with `--ascii` get a confusing notice** → Mitigation: the "too small" notice text already includes the required dimensions; update it to read the per-mode minimum.

## Open Questions

- **Centre column content at Expanded tier** — RESOLVED. Default-tier centre content is reused at every tier; no new info lines are added at Expanded or Max. The wider centre column (40 cols at Expanded, 48 at Max) absorbs extra space via `lipgloss.NewStyle().Width(centreW)` padding.
- **Min-size cutoff for `--ascii`** — RESOLVED at 64×24. `TestFloorTierFitsWorstCaseLayout` exercises the boxed hand + 2 open melds + 4 face-down opponent zones at exactly 64×24 and passes. What surfaced separately during implementation: the legacy status line and footer (designed for 80-col terminals) overflow both floors. Resolved without raising the floor — see addendum below.

## Implementation Addendum: Floor-tier Abbreviated Status and Footer

The breakpoint table guarantees per-tier zone widths and pond density, but the **status line** and **action footer** are content-driven strings whose intrinsic width is independent of the zone math. The legacy strings size for 80-col terminals and overflow at the 60-col Unicode floor and the 64-col ascii floor (status ≈ 88 cols, footer ≈ 95 cols).

The implementation adds tier-aware abbreviated forms:

- `renderStatus` returns a compact "E1 · H0 · R0 · W70 · D 5p · S · 25000" string (~37 cols) when `m.tier() == TierFloor`, otherwise the legacy format.
- `renderFooter` consults a separate `floorFooterKeys` slice (Disc / Rii / Tsu / Kan / Peek / Quit) joined with single-space separator when at the Floor tier, otherwise the full `FooterKeys` slice with double-space separator. Movement (←/→) and Jump (1-9) keys remain functional but unadvertised at Floor.

Default-tier output is unchanged byte-for-byte; the visual-parity constraint at 80×24 holds. The spec delta does not need updating because "Play Screen Layout" describes the status and footer regions abstractly without dictating their exact text.

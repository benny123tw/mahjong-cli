// Package play hosts the bubbletea v2 program for the riichi play screen.
//
// Layout split:
//   - play.go      — Model, Init, Update, View
//   - render.go    — Renderer interface plus Unicode and ASCII implementations
//   - pond.go      — per-seat discard zone rendering
//   - keys.go      — Key bindings shown in the action footer
//   - kan_keys.go  — the K key
//   - endpanel.go  — the reveal panel after each hand
//   - layout.go    — sizes for each terminal size
//
// The flow is single-threaded bubbletea: every key press routes through Update.
// The engine in internal/game decides what is legal.
package play

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// botTickInterval is the wall-clock pause between consecutive bot decisions.
// Slow enough to read the previous discard, quick enough to not feel laggy.
const botTickInterval = 250 * time.Millisecond

// BotTickMsg fires periodically while the game is on a bot seat. The Update
// handler consults game state and dispatches one bot decision per tick.
type BotTickMsg struct{}

// Layout sizing is breakpoint-derived (see layout.go: tierFor, zoneWidths,
// pondTilesPerRow, minSize). Per-zone column budgets and pond density scale
// with the active tier; the canonical Default tier reproduces the legacy
// 80×24 layout byte-for-byte.

// HumanSeat is the seat the human player occupies. Hard-coded to South for
// v1; future changes can let users pick.
const HumanSeat = game.SeatSouth

// Model holds play-screen state. When a *game.Game pointer is supplied via
// NewWithGame, hand and pond data flow from there; the legacy New(renderer)
// path keeps the static fixture so old callers continue to render. When a
// *game.Match is supplied via NewWithMatch, the per-hand *Game is read
// through the match (and replaced after each end-of-hand transition).
type Model struct {
	match    *game.Match // nil when running against a single Game directly
	game     *game.Game  // nil for legacy fixture mode
	hand     hand.Hand   // fixture fallback
	cursor   int
	width    int
	height   int
	renderer Renderer

	// peekVisible adds the wait line to the footer. The ? key toggles it, and
	// the end of the human's turn hides it.
	peekVisible bool

	// pendingTransition holds the just-applied AdvanceFromOutcome result
	// when the player is reviewing the end-of-hand summary. While non-nil,
	// View renders an ack panel in place of the normal play layout, and
	// Update treats any keypress as "advance to next hand".
	pendingTransition *game.TransitionResult

	// ackText is the feedback on the last key press, shown in the footer.
	ackText string
}

// New constructs a Model with the chosen renderer in fixture mode (no game
// pointer). Pond zones start empty. Retained for incremental migration; new
// callers SHOULD use NewWithGame.
func New(renderer Renderer) Model {
	return Model{
		hand:     fixtureHand(),
		renderer: renderer,
	}
}

// NewWithGame constructs a Model bound to a live game state machine. All
// hand and pond queries flow through the *game.Game pointer.
func NewWithGame(renderer Renderer, g *game.Game) Model {
	return Model{
		game:     g,
		renderer: renderer,
	}
}

// NewWithMatch constructs a Model bound to a hanchan match. The active
// per-hand *Game is read through the match and is replaced after each
// end-of-hand transition. This is the canonical entry point for `mahjong play`.
func NewWithMatch(renderer Renderer, m *game.Match) Model {
	return Model{
		match:    m,
		game:     m.CurrentGame(),
		renderer: renderer,
	}.maybeAdvanceMatch()
}

// Hand returns the active hand tiles for the human player. When backed by a
// game pointer, this reads through Game.Hand(HumanSeat); otherwise it falls
// back to the fixture.
func (m Model) Hand() []tile.Tile {
	if m.game != nil {
		return m.game.Hand(HumanSeat)
	}
	return append([]tile.Tile{}, m.hand.Concealed...)
}

// Pond returns the discard pond for the named seat. Empty when no game is
// attached.
func (m Model) Pond(s game.Seat) []tile.Tile {
	if m.game != nil {
		return m.game.Discards(s)
	}
	return nil
}

// GameState returns the current state from the underlying game, or nil when
// in fixture mode.
func (m Model) GameState() game.State {
	if m.game == nil {
		return nil
	}
	return m.game.State()
}

// AckText returns the transient footer feedback string (e.g., "no yaku —
// cannot win"). The next key press clears it.
func (m Model) AckText() string { return m.ackText }

// Init returns a bot tick command when the round starts on a bot seat
// (which is always the case in v1 — East draws first and the human is
// South). No-op when running in fixture mode without a game.
//
// autoDrawHuman is called for its side-effect on the underlying *game.Game
// pointer; the returned Model copy is intentionally discarded because Init's
// signature returns a Cmd, not a Model.
func (m Model) Init() tea.Cmd {
	m.autoDrawHuman()
	return m.maybeBotTickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case BotTickMsg:
		if m.pendingTransition != nil {
			return m, nil // the key press on the panel resumes the loop
		}
		return m.handleBotTick()
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg.String())
	}
	return m, nil
}

// handleKeyPress routes a key to the screen that is showing: the end-of-hand
// panel, then the final standings, then the game.
func (m Model) handleKeyPress(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.pendingTransition != nil {
		m.pendingTransition = nil
		if m.match.IsFinished() {
			return m, nil
		}
		m.game = m.match.CurrentGame()
		m.ackText = ""
		m.peekVisible = false
		m = m.settle()
		return m, m.maybeBotTickCmd()
	}
	if key == "q" {
		return m, tea.Quit
	}
	if m.match != nil && m.match.IsFinished() {
		return m, nil
	}
	if m = m.maybeAdvanceMatch(); m.pendingTransition != nil {
		return m, nil
	}

	// On a bot's turn a tick is already on its way. A second one would make the
	// bots play twice as fast.
	tickPending := m.isBotTurn()
	m.ackText = ""
	m = m.handleKey(key).settle()
	if tickPending {
		return m, nil
	}
	return m, m.maybeBotTickCmd()
}

// settle does what needs no decision after an input: the human's draw, or the
// end-of-hand panel.
func (m Model) settle() Model {
	m = m.autoDrawHuman()
	if m.game != nil {
		m.cursor = min(m.cursor, max(0, len(m.game.Hand(HumanSeat))-1))
	}
	m = m.maybeAdvanceMatch()
	return m
}

// maybeAdvanceMatch checks whether the active hand has terminated and, if
// so, applies the outcome to the bound Match. The resulting TransitionResult
// is stored as a pending acknowledgement so the TUI can render the
// end-of-hand summary before the next hand starts.
func (m Model) maybeAdvanceMatch() Model {
	if m.match == nil || m.game == nil || m.pendingTransition != nil {
		return m
	}
	if m.match.IsFinished() {
		return m
	}
	st, ok := m.game.State().(game.StateRoundOver)
	if !ok {
		return m
	}
	tr, err := m.match.AdvanceFromOutcome(st.Outcome)
	if err != nil {
		return m
	}
	m.pendingTransition = &tr
	return m
}

// autoDrawHuman fires a Draw input automatically when state lands on
// `AwaitingDraw{HumanSeat}` — the human never has to press a key to draw.
// Standard riichi UX: drawing is automatic, only the discard is a decision.
// On a successful draw the cursor jumps to the drawn tile (last index)
// so the player can immediately tsumogiri-discard without arrowing over.
func (m Model) autoDrawHuman() Model {
	if m.game == nil {
		return m
	}
	if s, ok := m.game.State().(game.StateAwaitingDraw); ok && s.Player == HumanSeat {
		if _, err := m.game.Step(game.InputDraw{}); err == nil {
			m = m.focusDrawnTile()
		}
	}
	return m
}

func (m Model) focusDrawnTile() Model {
	m.cursor = max(0, len(m.game.Hand(HumanSeat))-1)
	return m
}

// maybeBotTickCmd returns a tea.Tick command when the current game state is
// on a bot seat (anything except South in v1). Returns nil otherwise.
func (m Model) maybeBotTickCmd() tea.Cmd {
	if m.game == nil {
		return nil
	}
	if !m.isBotTurn() {
		return nil
	}
	return tea.Tick(botTickInterval, func(time.Time) tea.Msg { return BotTickMsg{} })
}

// isBotTurn reports whether the game goes on without the human: a bot has to
// act, or a tile is open for claims and the human has no legal claim on it.
func (m Model) isBotTurn() bool {
	if m.game == nil {
		return false
	}
	switch s := m.game.State().(type) {
	case game.StateAwaitingDraw:
		return s.Player != HumanSeat
	case game.StateAwaitingDiscard:
		return s.Player != HumanSeat
	case game.StateAwaitingClaims, game.StateAwaitingChankan:
		return !m.game.LegalClaims(HumanSeat).Any()
	}
	return false
}

// handleBotTick advances exactly one bot action and either schedules another
// tick (still bot's turn) or returns to a human turn (no tick).
func (m Model) handleBotTick() (tea.Model, tea.Cmd) {
	if m.game == nil {
		return m, nil
	}
	// A stale tick can arrive after the state has flipped to a human turn
	// (e.g. tick scheduled before a claim/draw transition). Dispatching bot
	// logic on the human's seat would auto-discard their tile.
	if !m.isBotTurn() {
		return m, nil
	}
	switch s := m.game.State().(type) {
	case game.StateAwaitingDraw:
		_, _ = m.game.Step(game.InputDraw{})
	case game.StateAwaitingDiscard:
		m.dispatchBotDiscard(s.Player)
	case game.StateAwaitingClaims, game.StateAwaitingChankan:
		_ = m.submitClaims(game.Claim{Kind: game.ClaimPass})
	}
	m = m.settle()
	if !m.isBotTurn() {
		m.ackText = ""
	}
	return m, m.maybeBotTickCmd()
}

// dispatchBotDiscard runs the bot's discard-phase decisions in priority
// order: tsumo, riichi if tenpai-after-discard, otherwise the heuristic
// discard. A bot in riichi discards the tile it drew.
func (m Model) dispatchBotDiscard(seat game.Seat) {
	if m.game.CheckTsumo(seat) == nil {
		_, _ = m.game.Step(game.InputDeclareTsumo{})
		return
	}
	hd := m.game.Hand(seat)
	if m.game.IsRiichiDeclared(seat) {
		_, _ = m.game.Step(game.InputDiscard{Index: len(hd) - 1})
		return
	}

	bot := game.Bot{Seat: seat, Rng: m.game.Wall().Rand()}
	// Riichi check: ShouldRiichi returns the first tenpai-leaving index.
	if declare, idx := bot.ShouldRiichi(
		hd,
		m.game.Score(seat),
		m.game.Wall().LiveRemaining(),
		m.game.IsHandOpen(seat),
	); declare {
		_, _ = m.game.Step(game.InputDiscard{Index: idx, Riichi: true})
		return
	}

	idx := bot.DangerAwarePickDiscard(hd, m.assembleDangerMap(seat, hd))
	_, _ = m.game.Step(game.InputDiscard{Index: idx})
}

// assembleDangerMap builds the per-tile-ID danger scores against every
// riichi-declared opponent of `seat`. Genbutsu (tile-ID in opponent's pond)
// scores 0; suji-safe (per the rank pair table — see game.SujiSafe) scores
// 1; tiles absent from the map default to 2 inside DangerAwarePickDiscard.
// Multi-riichi: min across all declarers — the safest classification wins.
//
// Returns an empty map (not nil) when no opponent is in riichi; the bot's
// PickDiscard fallback fires for the empty case in DangerAwarePickDiscard.
func (m Model) assembleDangerMap(seat game.Seat, hand []tile.Tile) map[uint8]int {
	danger := map[uint8]int{}
	setDanger := func(id uint8, level int) {
		if cur, ok := danger[id]; !ok || level < cur {
			danger[id] = level
		}
	}
	for _, opp := range []game.Seat{game.SeatEast, game.SeatSouth, game.SeatWest, game.SeatNorth} {
		if opp == seat {
			continue
		}
		if !m.game.IsRiichiDeclared(opp) {
			continue
		}
		oppPond := m.game.Discarded(opp)
		for _, t := range oppPond {
			setDanger(t.ID, 0)
		}
		for _, c := range hand {
			if game.SujiSafe(oppPond, c) {
				setDanger(c.ID, 1)
			}
		}
	}
	return danger
}

// botClaims collects the claim (ron > pon > chi) of each bot on the tile that is
// open for claims.
func (m Model) botClaims() map[game.Seat]game.Claim {
	claims := map[game.Seat]game.Claim{}
	cs, _ := m.game.State().(game.StateAwaitingClaims) // in a chankan window only ron is legal
	for seat := range game.Seat(4) {
		if seat == HumanSeat {
			continue
		}
		legal := m.game.LegalClaims(seat)
		if legal.Ron {
			claims[seat] = game.Claim{Kind: game.ClaimRon}
			continue
		}
		hd := m.game.Hand(seat)
		bot := game.Bot{Seat: seat, Rng: m.game.Wall().Rand()}
		if legal.Pon {
			yakuhai := game.IsYakuhai(cs.Discard.ID, m.game.RoundWind(), m.game.SeatWindFor(seat))
			shanten := hand.Shanten(m.game.SeatHand(seat))
			if bot.ShouldPon(hd, cs.Discard, yakuhai, shanten) {
				claims[seat] = game.Claim{Kind: game.ClaimPon}
				continue
			}
		}
		if len(legal.Chi) > 0 {
			if option, ok := bot.ShouldChi(hd, cs.Discard, cs.Discarder); ok {
				claims[seat] = game.Claim{Kind: game.ClaimChi, ChiTiles: option}
			}
		}
	}
	return claims
}

// submitClaims closes the claim window with the human's answer and the claims of
// the bots. The engine decides which claim wins.
func (m Model) submitClaims(human game.Claim) error {
	claims := m.botClaims()
	if human.Kind != game.ClaimPass {
		claims[HumanSeat] = human
	}
	_, err := m.game.Step(game.InputResolveClaims{Claims: claims})
	return err
}

// claim submits the human's claim and shows the engine's error, if any.
func (m Model) claim(c game.Claim) Model {
	if err := m.submitClaims(c); err != nil {
		m.ackText = err.Error()
	}
	m.peekVisible = false
	return m
}

func (m Model) handleKey(key string) Model {
	handLen := len(m.Hand())
	switch key {
	case "left", "h":
		if m.cursor > 0 {
			m.cursor--
		}
	case "right", "l":
		if m.cursor < handLen-1 {
			m.cursor++
		}
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		n := min(int(key[0]-'0'), handLen)
		if n >= 1 {
			m.cursor = n - 1
		}
	}
	if m.game == nil {
		return m
	}
	switch key {
	case "?":
		m.peekVisible = !m.peekVisible
		return m
	case "t":
		return m.handleTsumo()
	case "d", "enter":
		return m.handleDiscard(false)
	case " ", "space":
		return m.handlePass()
	case "r":
		return m.handleRiichiOrRon()
	case "p":
		return m.handlePon()
	case "c":
		return m.handleChi()
	case "k":
		return m.handleKan()
	}
	return m
}

// isHumanDiscard reports whether the human has to discard, or declare something
// instead.
func (m Model) isHumanDiscard() bool {
	if m.game == nil {
		return false
	}
	st, ok := m.game.State().(game.StateAwaitingDiscard)
	return ok && st.Player == HumanSeat
}

func (m Model) handleTsumo() Model {
	if !m.isHumanDiscard() {
		m.ackText = "tsumo: not your turn"
		return m
	}
	if _, err := m.game.Step(game.InputDeclareTsumo{}); err != nil {
		m.ackText = "tsumo: only after a draw"
		switch {
		case errors.Is(err, game.ErrYakulessWin):
			m.ackText = "no yaku — cannot win"
		case errors.Is(err, game.ErrNotWinning):
			m.ackText = "tsumo: not a winning hand"
		}
	}
	return m
}

func (m Model) handleDiscard(riichi bool) Model {
	if !m.isHumanDiscard() {
		return m
	}
	_, err := m.game.Step(game.InputDiscard{Index: m.cursor, Riichi: riichi})
	switch {
	case errors.Is(err, game.ErrIllegalDiscard) && m.game.IsRiichiDeclared(HumanSeat):
		m.ackText = "discard: only the drawn tile after riichi"
		return m
	case err != nil:
		m.ackText = err.Error()
		return m
	}
	m.peekVisible = false
	return m
}

func (m Model) handlePass() Model {
	switch m.game.State().(type) {
	case game.StateAwaitingClaims, game.StateAwaitingChankan:
		return m.claim(game.Claim{Kind: game.ClaimPass})
	}
	return m
}

// handleRiichiOrRon dispatches the `r` key: riichi on the human's own turn, ron
// while another seat's tile is open for claims.
func (m Model) handleRiichiOrRon() Model {
	if m.isHumanDiscard() {
		return m.handleDiscard(true)
	}
	switch err := m.game.CheckRon(HumanSeat); {
	case err == nil:
		return m.claim(game.Claim{Kind: game.ClaimRon})
	case errors.Is(err, game.ErrYakulessWin):
		m.ackText = "ron: no yaku"
	case errors.Is(err, game.ErrNotWinning):
		m.ackText = "ron: not a winning hand"
	case errors.Is(err, game.ErrFuritenRon):
		m.ackText = "ron: furiten"
	}
	return m
}

func (m Model) handlePon() Model {
	if !m.game.LegalClaims(HumanSeat).Pon {
		m.ackText = "pon: illegal"
		return m
	}
	return m.claim(game.Claim{Kind: game.ClaimPon})
}

// handleChi claims the first legal chi. There is no menu for the others yet.
func (m Model) handleChi() Model {
	options := m.game.LegalClaims(HumanSeat).Chi
	if len(options) == 0 {
		m.ackText = "chi: illegal"
		return m
	}
	return m.claim(game.Claim{Kind: game.ClaimChi, ChiTiles: options[0]})
}

// RenderCallFooter renders the call-window footer prompt. Greyed entries are
// illegal calls; live entries are legal claims for the human player.
// Returns empty string when no other seat's tile is open for claims.
func (m Model) RenderCallFooter() string {
	if m.game == nil {
		return ""
	}
	ronErr := m.game.CheckRon(HumanSeat)
	if errors.Is(ronErr, game.ErrInvalidInputForState) {
		return ""
	}
	legal := m.game.LegalClaims(HumanSeat)

	render := func(label string, active bool) string {
		if active {
			return liveKeyStyle.Render(label)
		}
		return greyedKeyStyle.Render(label)
	}
	ronLabel := "[R]on"
	if errors.Is(ronErr, game.ErrFuritenRon) {
		ronLabel = "[R]on (furiten)"
	}
	parts := []string{
		render("[P]on", legal.Pon),
		render("[C]hi", len(legal.Chi) > 0),
		render("[K]an", legal.Kan),
		render(ronLabel, legal.Ron),
		liveKeyStyle.Render("[Space] Pass"),
		liveKeyStyle.Render("[?] Peek"),
	}
	return strings.Join(parts, "  ")
}

func (m Model) View() tea.View {
	ascii := m.isASCII()
	if m.width > 0 {
		if _, ok := tierFor(m.width, m.height, ascii); !ok {
			minW, minH := minSize(ascii)
			notice := fmt.Sprintf(
				"Terminal too small — need %d×%d, got %d×%d.\nResize the terminal and try again%s.",
				minW, minH, m.width, m.height,
				asciiSuggestion(ascii),
			)
			return tea.NewView(notice)
		}
	}

	var body string
	switch {
	case m.pendingTransition != nil:
		body = m.renderTransitionAck()
	case m.match != nil && m.match.IsFinished():
		body = m.renderStandings()
	default:
		body = m.renderLayout()
	}

	if m.width > 0 {
		if tier, ok := tierFor(m.width, m.height, ascii); ok {
			tierMinW, tierMinH := tierMinSize(tier, ascii)
			if m.width >= tierMinW && m.height >= tierMinH {
				body = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
			}
		}
	}
	return tea.NewView(body)
}

// asciiSuggestion returns the trailing clause appended to the "too small"
// notice. In Unicode mode it suggests `--ascii` (which actually raises the
// floor, but the user may not know the requirement). In `--ascii` mode there
// is no smaller alternative, so the suggestion is omitted.
func asciiSuggestion(ascii bool) string {
	if ascii {
		return ""
	}
	return ", or run with --ascii"
}

// isASCII reports whether the model's renderer is the ASCII boxed renderer.
// Used by the layout-tier helpers to apply the raised --ascii floor and the
// ascii-specific height minimums.
func (m Model) isASCII() bool {
	_, ok := m.renderer.(ASCIIRenderer)
	return ok
}

// tier returns the active layout tier for the model. Falls back to
// TierDefault when the model has not yet received a `tea.WindowSizeMsg`
// (m.width == 0) so legacy callers (and tests that construct a Model
// without dispatching a size message) get the canonical 80×24 layout.
func (m Model) tier() Tier {
	if m.width == 0 {
		return TierDefault
	}
	tier, ok := tierFor(m.width, m.height, m.isASCII())
	if !ok {
		return TierDefault
	}
	return tier
}

// scoreSuffix returns " · <score>" when a Match is bound, otherwise empty.
func (m Model) scoreSuffix(s game.Seat) string {
	if m.match == nil {
		return ""
	}
	return fmt.Sprintf(" · %d", m.match.Scores()[s])
}

// renderTransitionAck draws the end-of-hand reveal panel. For supported
// outcome variants (ron, tsumo, ryuukyoku) it delegates to the enriched
// `renderEndPanel` (four-row reveal + yaku/han/fu/deltas for wins;
// four-row reveal + tenpai/noten labels + deltas for ryuukyoku). For
// unsupported variants it falls back to the minimal outcome-line +
// deltas + renchan-or-next-hand summary.
func (m Model) renderTransitionAck() string {
	tr := m.pendingTransition
	if tr == nil {
		return ""
	}
	if rich := m.renderEndPanel(); rich != "" {
		return rich
	}
	header := "Hand complete"
	if m.game != nil {
		if st, ok := m.game.State().(game.StateRoundOver); ok {
			header = describeOutcome(st.Outcome)
		}
	}
	rows := []string{
		statusStyle.Render(header),
		"",
		labelStyle.Render(m.deltasRow(tr.Deltas, tr.NewTotals)),
		"",
	}
	if tr.Renchan {
		rows = append(rows, labelStyle.Render(fmt.Sprintf("Renchan — Honba %d", tr.NewHonba)))
	} else if tr.MatchOutcome == nil {
		rows = append(rows, labelStyle.Render(fmt.Sprintf("Next hand: index %d", tr.NewHandIndex)))
	}
	rows = append(rows, "", liveKeyStyle.Render(endPanelFooter))
	return strings.Join(rows, "\n")
}

// renderStandings draws the end-of-match standings: four rows sorted by
// score descending, the match-end reason, and a quit prompt.
func (m Model) renderStandings() string {
	if m.match == nil {
		return ""
	}
	scores := m.match.Scores()
	type entry struct {
		seat   game.Seat
		points int
	}
	rows := []entry{}
	for s := range game.Seat(4) {
		rows = append(rows, entry{seat: s, points: scores[s]})
	}
	for i := range rows {
		for j := i + 1; j < len(rows); j++ {
			if rows[j].points > rows[i].points {
				rows[i], rows[j] = rows[j], rows[i]
			}
		}
	}
	out := []string{statusStyle.Render("Hanchan complete")}
	for _, r := range rows {
		out = append(out, labelStyle.Render(fmt.Sprintf("  %s  %6d", seatLabel(r.seat), r.points)))
	}
	out = append(out, "")
	if oc := m.match.FinalOutcome(); oc != nil {
		reason := oc.Reason
		if oc.Reason == "tobi" {
			reason = "tobi: " + seatLabel(oc.BustSeat)
		}
		out = append(out, labelStyle.Render("Reason: "+reason))
	}
	out = append(out, "", liveKeyStyle.Render("[q] Quit"))
	return strings.Join(out, "\n")
}

func describeOutcome(o game.Outcome) string {
	switch v := o.(type) {
	case game.OutcomeRon:
		amount := 0
		if v.Result != nil {
			amount = v.Result.Award.Total
		}
		return fmt.Sprintf("%s ron from %s — %d", seatLabel(v.Winner), seatLabel(v.Loser), amount)
	case game.OutcomeTsumo:
		amount := 0
		if v.Result != nil {
			amount = v.Result.Award.Total
		}
		return fmt.Sprintf("%s tsumo — %d", seatLabel(v.Winner), amount)
	case game.OutcomeRyuukyoku:
		if len(v.TenpaiPlayers) == 0 {
			return "Ryuukyoku — no tenpai"
		}
		names := make([]string, 0, len(v.TenpaiPlayers))
		for _, s := range v.TenpaiPlayers {
			names = append(names, seatLabel(s))
		}
		return "Ryuukyoku — tenpai: " + strings.Join(names, ", ")
	}
	return "Hand complete"
}

func (m Model) deltasRow(deltas, totals [4]int) string {
	parts := make([]string, 0, 4)
	for s := range game.Seat(4) {
		sign := "+"
		if deltas[s] < 0 {
			sign = ""
		}
		parts = append(
			parts,
			fmt.Sprintf("%s %s%d (→%d)", seatLabel(s), sign, deltas[s], totals[s]),
		)
	}
	return m.widestFit(
		strings.Join(parts, "   "),
		strings.Join(parts[:2], "   ")+"\n"+strings.Join(parts[2:], "   "),
	)
}

func seatLabel(s game.Seat) string {
	switch s {
	case game.SeatEast:
		return "East"
	case game.SeatSouth:
		return "South"
	case game.SeatWest:
		return "West"
	case game.SeatNorth:
		return "North"
	}
	return "?"
}

// fixtureHand is retained for the legacy New(renderer) path that constructs
// a Model without a *game.Game pointer.
func fixtureHand() hand.Hand {
	tiles, err := tile.Parse("1m1m1m4m4m4m7m7m7m9m9m9m5m5m")
	if err != nil {
		panic("play: fixture parse failed: " + err.Error())
	}
	return hand.Hand{
		Concealed: tiles,
		Winning:   tiles[len(tiles)-1],
	}
}

// --- Section renderers below ---

var (
	statusStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Bold(true)
	labelStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	cursorMarkStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	focusedTileStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	greyedKeyStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	liveKeyStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	warningBadgeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)

func (m Model) renderLayout() string {
	parts := []string{
		m.renderStatus(),
		"",
		m.renderToimenRow(),
		"",
		m.renderMidRow(),
		"",
		m.renderPlayerPond(),
		"",
		m.renderHand(),
		"",
		m.renderFooter(),
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderStatus() string {
	wallRemaining := 70
	if m.game != nil {
		wallRemaining = m.game.Wall().LiveRemaining()
	}
	handLabel := "East 1"
	honba := 0
	sticks := 0
	humanScore := 25000
	if m.match != nil {
		handLabel = m.match.HandLabel()
		honba = m.match.Honba()
		sticks = m.match.RiichiSticks()
		humanScore = m.match.Scores()[HumanSeat]
	}
	dora := m.doraIndicators()
	return statusStyle.Render(m.widestFit(
		fmt.Sprintf(
			"%s  ·  Honba %d  ·  Riichi %d  ·  Wall %d  ·  Dora: %s  ·  Seat: South  ·  Score %d",
			handLabel, honba, sticks, wallRemaining, dora, humanScore,
		),
		fmt.Sprintf(
			"%s · H%d · R%d · W%d · D %s · S · %d",
			handLabel, honba, sticks, wallRemaining, dora, humanScore,
		),
	))
}

// widestFit returns the first form that the terminal is wide enough for, or the
// last one.
func (m Model) widestFit(forms ...string) string {
	for _, form := range forms {
		if m.width == 0 || lipgloss.Width(form) <= m.width {
			return form
		}
	}
	return forms[len(forms)-1]
}

// screenWidth is the column budget of the parts that span the whole screen.
// Falls back to the Default tier minimum (80) before any WindowSizeMsg has been
// received so existing callers and tests render exactly as before.
func (m Model) screenWidth() int {
	if m.width <= 0 {
		w, _ := tierMinSize(TierDefault, m.isASCII())
		return w
	}
	return m.width
}

// doraIndicators lists every revealed indicator, since each kan adds one.
func (m Model) doraIndicators() string {
	if m.game == nil {
		return "5p"
	}
	return tileNames(m.game.DoraIndicators())
}

func tileNames(tiles []tile.Tile) string {
	names := make([]string, len(tiles))
	for i, t := range tiles {
		names[i] = t.String()
	}
	return strings.Join(names, " ")
}

func (m Model) renderToimenRow() string {
	score := 25000
	if m.match != nil {
		score = m.match.Scores()[game.SeatNorth]
	}
	label := m.seatHeading(game.SeatNorth, fmt.Sprintf("        Toimen — North · %d", score))
	melds := m.renderOpponentMelds(game.SeatNorth, m.toimenZoneWidth())
	row := m.renderBackRow(13)
	pond := renderPondZone(m.Pond(game.SeatNorth), m.renderer, pondTilesPerRow(m.tier()))
	parts := []string{label}
	if melds != "" {
		parts = append(parts, melds)
	}
	parts = append(parts, row)
	if pond != "" {
		parts = append(parts, pond)
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderBackRow(count int) string {
	cells := make([]string, count)
	back := m.renderer.Back()
	for i := range cells {
		cells[i] = strings.Join(back, "\n")
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func (m Model) renderMidRow() string {
	kami := m.renderKamichaColumn()
	shimo := m.renderShimochaColumn()
	centre := m.renderCentreInfo()

	kamiW, centreW, shimoW := zoneWidths(m.tier())
	kamiStyled := lipgloss.NewStyle().Width(kamiW).Render(kami)
	centreStyled := lipgloss.NewStyle().Width(centreW).Render(centre)
	shimoStyled := lipgloss.NewStyle().Width(shimoW).Render(shimo)
	return lipgloss.JoinHorizontal(lipgloss.Top, kamiStyled, centreStyled, shimoStyled)
}

// toimenZoneWidth is the column budget for the Toimen meld block. Toimen
// spans horizontally across the top of the layout, so its budget is the
// terminal width — not a fixed per-tier number. Falls back to the Default
// tier minimum (80) before any WindowSizeMsg has been received so existing
// callers and tests render exactly as before.
func (m Model) toimenZoneWidth() int {
	if m.width <= 0 {
		w, _ := tierMinSize(TierDefault, m.isASCII())
		return w
	}
	return m.width
}

func (m Model) renderKamichaColumn() string {
	label := m.seatHeading(game.SeatEast, "Kamicha · East"+m.scoreSuffix(game.SeatEast))
	kamiW, _, _ := zoneWidths(m.tier())
	melds := m.renderOpponentMelds(game.SeatEast, kamiW)
	pond := renderPondZone(m.Pond(game.SeatEast), m.renderer, pondTilesPerRow(m.tier()))
	parts := []string{label}
	if melds != "" {
		parts = append(parts, melds)
	}
	if pond != "" {
		parts = append(parts, pond)
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderShimochaColumn() string {
	label := m.seatHeading(game.SeatWest, "Shimocha · West"+m.scoreSuffix(game.SeatWest))
	_, _, shimoW := zoneWidths(m.tier())
	melds := m.renderOpponentMelds(game.SeatWest, shimoW)
	pond := renderPondZone(m.Pond(game.SeatWest), m.renderer, pondTilesPerRow(m.tier()))
	parts := []string{label}
	if melds != "" {
		parts = append(parts, melds)
	}
	if pond != "" {
		parts = append(parts, pond)
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderCentreInfo() string {
	wall := 70
	if m.game != nil {
		wall = m.game.Wall().LiveRemaining()
	}
	handLabel := "East 1"
	honba := 0
	humanScore := 25000
	if m.match != nil {
		handLabel = m.match.HandLabel()
		honba = m.match.Honba()
		humanScore = m.match.Scores()[HumanSeat]
	}
	info := labelStyle.Render(fmt.Sprintf(
		"     Round: %s\n     Honba:  %d\n     Wall:   %d\n     Dora:   %s",
		handLabel,
		honba,
		wall,
		m.doraIndicators(),
	))
	you := m.seatHeading(HumanSeat, fmt.Sprintf("     You:    South · %d", humanScore))
	return info + "\n" + you
}

// seatHeading renders the label of a seat, with a marker after riichi. In a
// narrow zone, the marker wraps to the next row.
func (m Model) seatHeading(s game.Seat, label string) string {
	heading := labelStyle.Render(label)
	if m.game != nil && m.game.IsRiichiDeclared(s) {
		heading += " " + m.badge("riichi")
	}
	return heading
}

// badge renders a short warning: red "[TEXT]" in Unicode mode, plain "(text)" in
// ASCII mode.
func (m Model) badge(text string) string {
	if m.isASCII() {
		return "(" + text + ")"
	}
	return warningBadgeStyle.Render("[" + strings.ToUpper(text) + "]")
}

func (m Model) renderPlayerPond() string {
	label := labelStyle.Render("Your discards:")
	pond := renderPondZone(m.Pond(HumanSeat), m.renderer, pondTilesPerRow(m.tier()))
	if pond == "" {
		return label
	}
	return label + "\n" + pond
}

func (m Model) renderHand() string {
	tiles := m.Hand()
	drawn := m.drawnTileIndex()
	cells := make([]string, 0, len(tiles)+1)
	for i, t := range tiles {
		tileLines := m.renderer.Tile(t)
		tileBlock := strings.Join(tileLines, "\n")
		if i == m.cursor {
			tileBlock = focusedTileStyle.Render(tileBlock)
		}
		// A gap of one tile sets the drawn tile apart from the sorted hand.
		if i == drawn {
			cells = append(cells, m.handGap())
		}
		cells = append(cells, tileBlock)
	}
	concealed := lipgloss.JoinHorizontal(lipgloss.Top, cells...)
	melds := m.renderOpenMeldsForSeat(HumanSeat)
	if melds == "" {
		return concealed
	}
	// Layout: 2-tile-width gap between concealed and melds. When the combined
	// width exceeds the active tier's width budget, stack melds onto a second
	// line below the concealed row. Higher tiers (Expanded, Max) keep them
	// inline because the wider budget accommodates the joined block.
	gap := m.handGap() + m.handGap()
	combined := lipgloss.JoinHorizontal(lipgloss.Top, concealed, gap, melds)
	tierW, _ := tierMinSize(m.tier(), m.isASCII())
	if lipgloss.Width(combined) > tierW {
		return lipgloss.JoinVertical(lipgloss.Top, concealed, melds)
	}
	return combined
}

// renderOpenMeldsForSeat renders `seat`'s called melds (pon, chi, ankan,
// minkan, shouminkan) as a horizontally-joined block. The seat-source
// marker ([E]/[S]/[W]/[N]) is attached immediately to the LEFT of the
// called tile — the tile most recently grabbed for that meld — so the
// reader can see which physical tile came from another seat. Ankan has
// no called tile, so [A] is rendered as a meld-level prefix. Returns ""
// when the seat has no open melds.
//
// Generalized from the original `renderOpenMelds()` (HumanSeat-only) to
// support the end-of-hand reveal panel where every seat's melds render.
func (m Model) renderOpenMeldsForSeat(seat game.Seat) string {
	if m.game == nil {
		return ""
	}
	melds := m.game.Melds(seat)
	if len(melds) == 0 {
		return ""
	}
	blocks := make([]string, 0, len(melds)*2)
	for i, meld := range melds {
		if i > 0 {
			blocks = append(blocks, m.handGap())
		}
		blocks = append(blocks, m.renderSingleMeld(meld))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
}

// renderSingleMeld renders one open meld as a horizontally-joined block:
// seat-source marker attached to the called tile (or as a meld-level
// prefix for ankan), then the meld's tiles. Used by both the multi-meld
// joiner and the per-zone wrap/truncate logic in renderOpponentMelds.
func (m Model) renderSingleMeld(meld game.Meld) string {
	marker := openMeldMarker(meld)
	calledIdx := calledTileIndex(meld)
	parts := make([]string, 0, len(meld.Tiles)+2)
	if calledIdx < 0 {
		parts = append(parts, lipgloss.NewStyle().Render(marker+" "))
	}
	for j, t := range meld.Tiles {
		if j == calledIdx {
			parts = append(parts, lipgloss.NewStyle().Render(marker))
		}
		tileLines := m.renderer.Tile(t)
		parts = append(parts, strings.Join(tileLines, "\n"))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

// renderOpponentMelds renders an opponent seat's open melds inside a
// fixed-width zone. Layout cascade:
//
//  1. Empty meld list → "".
//  2. Single-line block fits in zoneWidth → return it as-is.
//  3. Block exceeds zoneWidth → wrap by greedily packing melds onto
//     up to 2 lines.
//  4. Even 2 lines do not fit all melds → truncate at the first N
//     melds that fit, then append `+K more` on a 3rd line.
//
// Used by the four-quadrant per-opponent zone renderers (Kamicha,
// Toimen, Shimocha) so live play surfaces what each bot has called.
func (m Model) renderOpponentMelds(seat game.Seat, zoneWidth int) string {
	if m.game == nil {
		return ""
	}
	melds := m.game.Melds(seat)
	if len(melds) == 0 {
		return ""
	}
	full := m.renderOpenMeldsForSeat(seat)
	if lipgloss.Width(full) <= zoneWidth {
		return full
	}
	// Greedy fit: pack melds left-to-right onto up to 2 lines, each
	// line bounded by zoneWidth. Inter-meld gap matches handGap() to
	// stay consistent with the single-line meld block.
	gap := m.handGap()
	gapWidth := lipgloss.Width(gap)
	const maxLines = 2
	lines := make([][]string, 0, maxLines)
	current := []string{}
	currentWidth := 0
	consumed := 0
	for _, meld := range melds {
		block := m.renderSingleMeld(meld)
		w := lipgloss.Width(block)
		need := w
		if len(current) > 0 {
			need += gapWidth
		}
		if currentWidth+need <= zoneWidth {
			if len(current) > 0 {
				current = append(current, gap)
			}
			current = append(current, block)
			currentWidth += need
			consumed++
			continue
		}
		// Current line is full. Start a new line if budget allows.
		if len(current) > 0 {
			lines = append(lines, current)
			current = nil
		}
		if len(lines) >= maxLines {
			break
		}
		// Single-meld line: even if it overflows zoneWidth alone, place
		// it on its own line (better than dropping). zoneWidth = 20 fits
		// any 3-tile pon (~10 cols) and any 4-tile kan (~16 cols) under
		// Unicode, so this branch is the typical wrap path.
		current = []string{block}
		currentWidth = w
		consumed++
	}
	if len(current) > 0 && len(lines) < maxLines {
		lines = append(lines, current)
	}
	rendered := make([]string, 0, len(lines)+1)
	for _, lineParts := range lines {
		rendered = append(rendered, lipgloss.JoinHorizontal(lipgloss.Top, lineParts...))
	}
	if remaining := len(melds) - consumed; remaining > 0 {
		rendered = append(rendered,
			labelStyle.Render(fmt.Sprintf("+%d more", remaining)))
	}
	return lipgloss.JoinVertical(lipgloss.Top, rendered...)
}

// openMeldMarker returns the bracketed seat-source marker for an open meld.
// Ankan returns "[A]" (no source seat); every other kind returns the From
// seat letter.
func openMeldMarker(meld game.Meld) string {
	if meld.Kind == game.MeldKan && meld.KanKind == game.KanAnkan {
		return "[A]"
	}
	switch meld.From {
	case game.SeatEast:
		return "[E]"
	case game.SeatSouth:
		return "[S]"
	case game.SeatWest:
		return "[W]"
	case game.SeatNorth:
		return "[N]"
	}
	return "[?]"
}

// calledTileIndex returns the index within meld.Tiles of the tile most
// recently grabbed for that meld — the one whose seat-source marker is
// attached as a pointer. Returns -1 for ankan (no called tile; marker
// renders as a meld-level prefix instead).
//
// Tile positions follow how the engine constructs each meld kind:
//   - Pon         [d, d, d]              → called at idx 0
//   - Chi         [c1, c2, d]            → called at idx 2 (last)
//   - Minkan      [d, c1, c2, c3]        → called at idx 0
//   - Shouminkan  [d, d, d, upgrade]     → newest grab at idx 3 (upgrade)
//   - Ankan       (concealed)            → -1
func calledTileIndex(meld game.Meld) int {
	switch meld.Kind {
	case game.MeldPon:
		return 0
	case game.MeldChi:
		return len(meld.Tiles) - 1
	case game.MeldKan:
		switch meld.KanKind {
		case game.KanMinkan:
			return 0
		case game.KanShouminkan:
			return len(meld.Tiles) - 1
		}
	}
	return -1
}

// drawnTileIndex returns the index of the tile that the human just drew, or -1
// when there is none, such as after a pon or chi.
func (m Model) drawnTileIndex() int {
	if m.game == nil {
		return -1
	}
	st, ok := m.game.State().(game.StateAwaitingDiscard)
	if !ok || st.Player != HumanSeat || st.AfterCall ||
		len(m.game.SeatHand(HumanSeat).Concealed) != 14 {
		return -1
	}
	return len(m.game.Hand(HumanSeat)) - 1
}

// handGap returns a lipgloss block of Width()×Lines() whitespace, used as
// the visual separator between the sorted main hand and the drawn tile.
func (m Model) handGap() string {
	width, lines := m.renderer.Width(), m.renderer.Lines()
	row := strings.Repeat(" ", width)
	if lines <= 1 {
		return row
	}
	rows := make([]string, lines)
	for i := range rows {
		rows[i] = row
	}
	return strings.Join(rows, "\n")
}

func (m Model) renderFooter() string {
	long, short := m.renderKeys(footerKeys, "  "), m.renderKeys(shortFooterKeys, " ")
	if calls := m.RenderCallFooter(); calls != "" {
		long, short = calls, calls
	}
	var notes []string
	if m.ackText != "" {
		notes = append(notes, cursorMarkStyle.Render("["+m.ackText+"]"))
	}
	if badge := m.renderFuritenBadge(); badge != "" {
		notes = append(notes, badge)
	}
	footer := m.widestFit(long, short)
	if len(notes) > 0 {
		note := strings.Join(notes, "    ")
		footer = m.widestFit(long+"    "+note, short+"    "+note, footer+"\n"+note)
	}
	if m.peekVisible {
		footer += "\n" + m.renderPeekLine()
	}
	return footer
}

func (m Model) renderKeys(keys []KeyBinding, sep string) string {
	parts := make([]string, 0, len(keys))
	for _, b := range keys {
		style := greyedKeyStyle
		if m.isKeyLive(b.Key) {
			style = liveKeyStyle
		}
		parts = append(parts, style.Render(b.Key+" "+b.Label))
	}
	return strings.Join(parts, sep)
}

// renderFuritenBadge returns the standalone furiten badge ("[FURITEN]" in
// Unicode mode, "(furiten)" in ASCII mode) when the human is at tenpai AND
// in furiten AND it's the human's own turn cycle. Returns empty string in
// every other case. The call window handles its own furiten indicator via
// the [R]on (furiten) Ron-button suffix.
func (m Model) renderFuritenBadge() string {
	if m.game == nil {
		return ""
	}
	switch s := m.game.State().(type) {
	case game.StateAwaitingDraw:
		if s.Player != HumanSeat {
			return ""
		}
	case game.StateAwaitingDiscard:
		if s.Player != HumanSeat || s.AfterCall {
			return ""
		}
	default:
		return ""
	}
	if !m.game.IsFuriten(HumanSeat) {
		return ""
	}
	return m.badge("furiten")
}

// renderPeekLine shows the waits of the human's hand. On the human's turn, it
// shows the waits that remain after discarding the selected tile.
func (m Model) renderPeekLine() string {
	h := m.game.SeatHand(HumanSeat)
	after := ""
	if len(h.Concealed) == 14 {
		after = fmt.Sprintf("  (after %s)", h.Concealed[m.cursor])
		h.Concealed = slices.Delete(h.Concealed, m.cursor, m.cursor+1)
	}
	waits := hand.Machi(h)
	if len(waits) == 0 {
		return fmt.Sprintf("Wait: (not tenpai)  Shanten: %d%s", hand.Shanten(h), after)
	}
	names := make([]string, len(waits))
	for i, id := range waits {
		names[i] = tile.Tile{ID: id}.String()
	}
	return "Wait: " + strings.Join(names, " ") + after
}

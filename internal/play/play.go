// Package play hosts the bubbletea v2 program for the riichi play screen.
//
// Layout split:
//   - play.go      — Model, Init, Update, View
//   - render.go    — Renderer interface plus the Chinese and ASCII tiles
//   - pond.go      — per-seat discard zone rendering
//   - keys.go      — Key bindings shown in the action footer
//   - kan_keys.go  — the K key
//   - chi_keys.go  — the C key and the menu to choose a chi
//   - yaku_guide.go — the window that explains the yaku
//   - endpanel.go  — the reveal panel after each hand
//   - layout.go    — sizes for each terminal size
//   - save.go      — the saved match and how to restore it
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
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// botTickInterval is the wall-clock pause between consecutive bot decisions.
// Slow enough to read the previous discard, quick enough to not feel laggy.
const botTickInterval = 250 * time.Millisecond

// BotTickMsg fires periodically while the game is on a bot seat. The Update
// handler consults game state and dispatches one bot decision per tick.
//
// Each tick schedules the next one until the human has to act, and a key press
// starts a new chain of ticks. Only the newest chain of the game on the screen
// counts. A tick of an older one can still be on its way after the player leaves
// the match, or after a pass and a quick discard. It would otherwise make the
// bots play twice as fast.
type BotTickMsg struct {
	game  *game.Game
	chain int
}

// LeaveMsg says that the player leaves the match. A model that hosts the play
// screen takes this message for itself. Without a host it comes back to Update,
// which ends the program.
type LeaveMsg struct{}

func leave() tea.Msg { return LeaveMsg{} }

// Layout sizing is breakpoint-derived (see layout.go: tierFor, zoneWidths,
// pondTilesPerRow, minSize). Per-zone column budgets and pond density scale
// with the active tier.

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
	language *text.Texts // nil is English

	// peekVisible adds the wait line to the footer. The ? key toggles it, and
	// the end of the human's turn hides it.
	peekVisible bool

	// pendingTransition holds the just-applied AdvanceFromOutcome result
	// when the player is reviewing the end-of-hand summary. While non-nil,
	// View renders an ack panel in place of the normal play layout, and
	// Update treats any keypress as "advance to next hand".
	pendingTransition *game.TransitionResult

	// saved is the match as Saved returns it. The zero value means that there is
	// nothing to save.
	saved SavedMatch

	// choosingChi replaces the call footer with the menu of chis. The end of the
	// call window closes it.
	choosingChi bool

	// guide is the window that explains the yaku. The Y key opens it in place of the
	// table.
	guide guide

	// ackText is the feedback on the last key press, shown in the footer.
	ackText string

	// tickChain is the number of the newest chain of bot ticks. Init starts
	// chain 0.
	tickChain int

	// tight is set only while fit draws a screen that is too large for the
	// terminal. The human's and the toimen's ponds then take one row each, boxed
	// melds lose their boxes, the labels beside the hands of the end panel are stacked,
	// and empty rows are dropped as needed.
	tight bool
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
	}.settle()
}

// NewWithMatch constructs a Model bound to a match. The active
// per-hand *Game is read through the match and is replaced after each
// end-of-hand transition. This is the canonical entry point for `mahjong play`.
func NewWithMatch(renderer Renderer, m *game.Match) Model {
	return Model{
		match:    m,
		game:     m.CurrentGame(),
		renderer: renderer,
	}.updateSave().settle() // the save starts with the deal, before the human draws
}

// WithLanguage returns the model with its texts in the language.
func (m Model) WithLanguage(language *text.Texts) Model {
	m.language = language
	return m
}

// texts returns all texts of the screen.
func (m Model) texts() *text.Texts {
	if m.language == nil {
		return &text.English
	}
	return m.language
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
// It cannot change the model, so the constructors draw the human's first tile.
func (m Model) Init() tea.Cmd {
	return m.maybeBotTickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case LeaveMsg:
		return m, tea.Quit
	case BotTickMsg:
		if msg != m.botTick() {
			return m, nil
		}
		if m.pendingTransition != nil || m.guide.open {
			return m, nil // the key press that closes the panel or the guide resumes the loop
		}
		return m.handleBotTick()
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg.String())
	}
	return m, nil
}

// handleKeyPress routes a key to the screen that is showing: the guide to the yaku,
// then the end-of-hand panel, then the final standings, then the game.
func (m Model) handleKeyPress(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.guide.open {
		return m.handleGuideKey(key)
	}
	if m.pendingTransition != nil {
		m.pendingTransition = nil
		if m.match.IsFinished() {
			return m, nil
		}
		m.game = m.match.CurrentGame()
		m.ackText = ""
		m.peekVisible = false
		return m.settle().startBotTicks()
	}
	if key == "q" {
		return m, leave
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
	return m.startBotTicks()
}

// settle does what needs no decision after an input: the human's draw, or the
// end-of-hand panel. Then it brings the saved match up to date.
func (m Model) settle() Model {
	m = m.autoDrawHuman()
	if m.game != nil {
		m.cursor = min(m.cursor, max(0, len(m.game.Hand(HumanSeat))-1))
	}
	m = m.maybeAdvanceMatch().updateSave()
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
	return tea.Tick(botTickInterval, func(time.Time) tea.Msg { return m.botTick() })
}

// startBotTicks starts a new chain of ticks when a bot has to act. A tick that
// is still on its way no longer counts.
func (m Model) startBotTicks() (tea.Model, tea.Cmd) {
	m.tickChain++
	return m, m.maybeBotTickCmd()
}

// botTick is a tick of the newest chain, the only one that moves the bots.
func (m Model) botTick() BotTickMsg { return BotTickMsg{game: m.game, chain: m.tickChain} }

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
	m = m.moveBot()
	return m, m.maybeBotTickCmd()
}

// moveBot plays one bot action. It must be a bot's turn.
func (m Model) moveBot() Model {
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
		m.saved.Checksum = "" // the human has to decide in a new position
		m = m.updateSave()
	}
	return m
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
	m, err := m.decide(decision{claim: c})
	if err != nil {
		m.ackText = err.Error()
	}
	m.peekVisible = false
	m.choosingChi = false
	return m
}

func (m Model) handleKey(key string) Model {
	if options := m.chiMenu(); options != nil {
		return m.handleChiMenuKey(key, options)
	}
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
	case "y":
		m.guide.open = true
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
		m.ackText = m.texts().TsumoNotYourTurn
		return m
	}
	m, err := m.decide(decision{input: game.InputDeclareTsumo{}})
	if err != nil {
		m.ackText = m.texts().TsumoOnlyAfterDraw
		switch {
		case errors.Is(err, game.ErrYakulessWin):
			m.ackText = m.texts().TsumoNoYaku
		case errors.Is(err, game.ErrNotWinning):
			m.ackText = m.texts().TsumoNotWinning
		}
	}
	return m
}

func (m Model) handleDiscard(riichi bool) Model {
	if !m.isHumanDiscard() {
		return m
	}
	m, err := m.decide(decision{input: game.InputDiscard{Index: m.cursor, Riichi: riichi}})
	switch {
	case errors.Is(err, game.ErrIllegalDiscard) && m.game.IsRiichiDeclared(HumanSeat):
		m.ackText = m.texts().DiscardOnlyDrawn
		return m
	case err != nil:
		m.ackText = m.explainRiichi(err)
		return m
	}
	m.peekVisible = false
	return m
}

// explainRiichi returns the reason why the engine refused a riichi.
func (m Model) explainRiichi(err error) string {
	t := m.texts()
	switch {
	case errors.Is(err, game.ErrRiichiTwice):
		return t.RiichiTwice
	case errors.Is(err, game.ErrRiichiOpenHand):
		return t.RiichiOpenHand
	case errors.Is(err, game.ErrRiichiShortWall):
		return t.RiichiShortWall
	case errors.Is(err, game.ErrRiichiNotTenpai):
		return t.RiichiNotTenpai
	case errors.Is(err, game.ErrRiichiNoPoints):
		return t.RiichiNoPoints
	}
	return err.Error()
}

func (m Model) handlePass() Model {
	switch m.game.State().(type) {
	case game.StateAwaitingClaims, game.StateAwaitingChankan:
		if m.isBotTurn() {
			// Without a legal claim this is not a decision. The next bot tick would
			// close the window in the same way.
			m.peekVisible = false
			return m.moveBot()
		}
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
		m.ackText = m.texts().RonNoYaku
	case errors.Is(err, game.ErrNotWinning):
		m.ackText = m.texts().RonNotWinning
	case errors.Is(err, game.ErrFuritenRon):
		m.ackText = m.texts().RonFuriten
	}
	return m
}

func (m Model) handlePon() Model {
	if !m.game.LegalClaims(HumanSeat).Pon {
		m.ackText = m.texts().NoPon
		return m
	}
	return m.claim(game.Claim{Kind: game.ClaimPon})
}

// RenderCallFooter renders the call-window footer prompt. Greyed entries are
// illegal calls; live entries are legal claims for the human player. While the
// human chooses a chi, it is the menu of chis instead.
// Returns empty string when no other seat's tile is open for claims.
func (m Model) RenderCallFooter() string {
	if m.game == nil {
		return ""
	}
	if options := m.chiMenu(); options != nil {
		return m.renderChiMenu(options)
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
	t := m.texts()
	ronLabel := t.CallRon
	if errors.Is(ronErr, game.ErrFuritenRon) {
		ronLabel = t.CallRonFuriten
	}
	parts := []string{
		render(t.CallPon, legal.Pon),
		render(t.CallChi, len(legal.Chi) > 0),
		render(t.CallKan, legal.Kan),
		render(ronLabel, legal.Ron),
		liveKeyStyle.Render(t.CallPass),
		liveKeyStyle.Render(t.CallPeek),
	}
	calls := strings.Join(parts, "  ")
	// The Y key also works without its label.
	return m.widestFit(calls+"  "+liveKeyStyle.Render(t.CallYaku), calls)
}

func (m Model) View() tea.View {
	if notice := SizeNotice(m.texts(), m.width, m.height); notice != "" {
		return tea.NewView(notice)
	}

	var body string
	switch {
	case m.pendingTransition != nil:
		body = m.renderEndPanel()
	case m.match != nil && m.match.IsFinished():
		body = m.renderStandings()
	case m.guide.open:
		body = m.renderGuide()
	default:
		body = m.renderLayout()
	}

	if m.width > 0 {
		if tier, ok := tierFor(m.width, m.height); ok {
			tierMinW, tierMinH := tierMinSize(tier)
			if m.width >= tierMinW && m.height >= tierMinH {
				body = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
			}
		}
	}
	return tea.NewView(body)
}

// tier returns the active layout tier for the model. Falls back to
// TierDefault when the model has not yet received a `tea.WindowSizeMsg`
// (m.width == 0) so legacy callers (and tests that construct a Model
// without dispatching a size message) get the canonical 80×24 layout.
func (m Model) tier() Tier {
	if m.width == 0 {
		return TierDefault
	}
	tier, ok := tierFor(m.width, m.height)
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

// renderStandings draws the end-of-match standings: the kind of match, four
// rows sorted by score descending, the match-end reason, and a quit prompt.
func (m Model) renderStandings() string {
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
	t := m.texts()
	header, reason := t.HanchanOver, t.ReasonHanchan
	if m.match.Options().EastOnly {
		header, reason = t.EastOnlyOver, t.ReasonEastOnly
	}
	if oc := m.match.FinalOutcome(); oc.Reason == "tobi" {
		reason = fmt.Sprintf(t.ReasonTobi, m.playerName(oc.BustSeat))
	}
	out := []string{statusStyle.Render(header)}
	for _, r := range rows {
		out = append(
			out,
			labelStyle.Render(fmt.Sprintf("  %s  %6d", m.playerColumn(r.seat), r.points)),
		)
	}
	out = append(out, "", labelStyle.Render(reason), "", liveKeyStyle.Render(t.QuitStandings))
	return strings.Join(out, "\n")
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
			fmt.Sprintf("%s %s%d (→%d)", m.playerName(s), sign, deltas[s], totals[s]),
		)
	}
	return m.widestFit(
		strings.Join(parts, "   "),
		strings.Join(parts[:2], "   ")+"\n"+strings.Join(parts[2:], "   "),
	)
}

// windIndex returns the wind of a seat in the hand on the screen, from 0 for
// East. A seat keeps its place for the whole match, but its wind changes with the
// dealer.
func (m Model) windIndex(s game.Seat) int {
	wind := s.SeatWind()
	if m.game != nil {
		wind = m.game.SeatWindFor(s)
	}
	return int(wind - tile.EastWind)
}

func (m Model) windName(s game.Seat) string { return m.texts().Winds[m.windIndex(s)] }

func (m Model) windMark(s game.Seat) string { return m.texts().WindMarks[m.windIndex(s)] }

// playerName is the wind of a seat, with a mark on the human. The screens that
// list all players need the mark, because the place there does not tell who is
// who.
func (m Model) playerName(s game.Seat) string {
	if s == HumanSeat {
		return m.windName(s) + " " + m.texts().You
	}
	return m.windName(s)
}

// playerColumn pads the name of a player to the longest one, so that what
// follows it lines up.
func (m Model) playerColumn(s game.Seat) string {
	t := m.texts()
	width := lipgloss.Width(widest(t.Winds[:]...) + " " + t.You)
	return lipgloss.PlaceHorizontal(width, lipgloss.Left, m.playerName(s))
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
	return m.fit(func(m Model) string {
		return m.stack(
			m.renderStatus(),
			m.renderToimenRow(),
			m.renderMidRow(),
			m.renderPlayerPond(),
			m.renderHand(),
			m.renderFooter(),
		)
	})
}

func (m Model) renderStatus() string {
	wallRemaining := 70
	if m.game != nil {
		wallRemaining = m.game.Wall().LiveRemaining()
	}
	t := m.texts()
	hand := t.Hands[0]
	honba := 0
	sticks := 0
	humanScore := 25000
	if m.match != nil {
		hand = t.Hands[m.match.HandIndex()]
		honba = m.match.Honba()
		sticks = m.match.RiichiSticks()
		humanScore = m.match.Scores()[HumanSeat]
	}
	dora := m.doraIndicators()
	show := func(format, wind string) string {
		return fmt.Sprintf(format, hand, honba, sticks, wallRemaining, dora, wind, humanScore)
	}
	forms := []string{show(t.Status, m.windName(HumanSeat))}
	for _, short := range t.ShortStatus {
		forms = append(forms, show(short, m.windMark(HumanSeat)))
	}
	return statusStyle.Render(m.widestFit(forms...))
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
// Before the first WindowSizeMsg, it is the minimum width of the Default tier.
func (m Model) screenWidth() int {
	if m.width <= 0 {
		w, _ := tierMinSize(TierDefault)
		return w
	}
	return m.width
}

// doraIndicators lists every revealed indicator, since each kan adds one.
func (m Model) doraIndicators() string {
	if m.game == nil {
		return m.tileName(tile.New(tile.P5))
	}
	return m.tileNames(m.game.DoraIndicators())
}

// tileName is the name of a tile in a sentence. A Chinese name needs the cards
// next to it, because the other tile style shows only codes.
func (m Model) tileName(t tile.Tile) string {
	if _, cards := m.renderer.(HanziRenderer); cards && m.texts().CardNames {
		return hanziName(t)
	}
	return t.String()
}

func (m Model) tileNames(tiles []tile.Tile) string {
	names := make([]string, len(tiles))
	for i, t := range tiles {
		names[i] = m.tileName(t)
	}
	return strings.Join(names, " ")
}

func (m Model) renderToimenRow() string {
	score := 25000
	if m.match != nil {
		score = m.match.Scores()[game.SeatNorth]
	}
	held := 13
	if m.game != nil {
		held = len(m.game.Hand(game.SeatNorth))
	}
	label := m.seatHeading(
		game.SeatNorth,
		fmt.Sprintf(
			"        %s — %s · %d", m.texts().Toimen, m.windName(game.SeatNorth), score,
		),
	)
	melds := m.renderOpponentMelds(game.SeatNorth, m.screenWidth())
	row := m.renderBackRow(held)
	pond := m.renderPondZone(m.Pond(game.SeatNorth), m.widePondTilesPerRow())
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
	for i := range cells {
		cells[i] = m.renderer.Back()
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func (m Model) renderMidRow() string {
	kami := m.renderKamichaColumn()
	shimo := m.renderShimochaColumn()
	centre := m.renderCentreInfo()

	sideW, _ := m.zones()
	side := lipgloss.NewStyle().Width(sideW)
	return lipgloss.JoinHorizontal(lipgloss.Top, side.Render(kami), centre, side.Render(shimo))
}

// zones returns the column budgets of the middle row at the current size.
func (m Model) zones() (side, centre int) {
	return zoneWidths(m.tier())
}

// widePondTilesPerRow is the row length of the human's and the toimen's ponds.
// They have the full width of the screen, so in the tight form one row holds
// them.
func (m Model) widePondTilesPerRow() int {
	if m.tight {
		return pondMaxVisibleTiles
	}
	return pondTilesPerRow(m.tier())
}

func (m Model) renderKamichaColumn() string {
	sideW, _ := m.zones()
	label := m.sideHeading(game.SeatEast, m.texts().Kamicha)
	melds := m.renderOpponentMelds(game.SeatEast, sideW)
	pond := m.renderPondZone(m.Pond(game.SeatEast), pondTilesPerRow(m.tier()))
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
	sideW, _ := m.zones()
	label := m.sideHeading(game.SeatWest, m.texts().Shimocha)
	melds := m.renderOpponentMelds(game.SeatWest, sideW)
	pond := m.renderPondZone(m.Pond(game.SeatWest), pondTilesPerRow(m.tier()))
	parts := []string{label}
	if melds != "" {
		parts = append(parts, melds)
	}
	if pond != "" {
		parts = append(parts, pond)
	}
	return strings.Join(parts, "\n")
}

// sideHeading renders the label of a seat beside the centre.
func (m Model) sideHeading(s game.Seat, place string) string {
	return m.seatHeading(s, place+" · "+m.windName(s)+m.scoreSuffix(s))
}

func (m Model) renderCentreInfo() string {
	wall := 70
	if m.game != nil {
		wall = m.game.Wall().LiveRemaining()
	}
	t := m.texts()
	hand := t.Hands[0]
	honba := 0
	humanScore := 25000
	if m.match != nil {
		hand = t.Hands[m.match.HandIndex()]
		honba = m.match.Honba()
		humanScore = m.match.Scores()[HumanSeat]
	}
	_, centreW := m.zones()
	// The row of the human is the longest one of the usual rows.
	longestYou := func(rows text.Centre) string {
		return fmt.Sprintf(rows.You, widest(t.Winds[:]...), 25000)
	}
	rows := t.Centre
	longest := lipgloss.Width(longestYou(rows) + " " + m.badge(t.Riichi))
	if centreW < longest {
		rows = t.NarrowCentre
		longest = lipgloss.Width(longestYou(rows))
	}
	you := fmt.Sprintf(rows.You, m.windName(HumanSeat), humanScore)
	you, secondRow, hasSecondRow := strings.Cut(you, "\n")
	lines := []string{
		labelStyle.Render(fmt.Sprintf(rows.Round, hand)),
		labelStyle.Render(fmt.Sprintf(rows.Honba, honba)),
		labelStyle.Render(fmt.Sprintf(rows.Wall, wall)),
		labelStyle.Render(fmt.Sprintf(rows.Dora, m.doraIndicators())),
		m.seatHeading(HumanSeat, you),
	}
	if hasSecondRow {
		lines = append(lines, labelStyle.Render(secondRow))
	}
	return lipgloss.NewStyle().
		Width(centreW).
		PaddingLeft(max(0, min(5, centreW-longest-1))).
		PaddingRight(1).
		Render(strings.Join(lines, "\n"))
}

// seatHeading renders the label of a seat, with a marker after riichi. In a
// narrow zone, the marker wraps to the next row.
func (m Model) seatHeading(s game.Seat, label string) string {
	heading := labelStyle.Render(label)
	if m.game != nil && m.game.IsRiichiDeclared(s) {
		heading += " " + m.badge(m.texts().Riichi)
	}
	return heading
}

// badge renders a short warning: red "[TEXT]", or plain "(text)" in ASCII mode.
func (m Model) badge(text string) string {
	if _, ascii := m.renderer.(ASCIIRenderer); ascii {
		return "(" + text + ")"
	}
	return warningBadgeStyle.Render("[" + strings.ToUpper(text) + "]")
}

func (m Model) renderPlayerPond() string {
	label := labelStyle.Render(m.texts().YourDiscards)
	pond := m.renderPondZone(m.Pond(HumanSeat), m.widePondTilesPerRow())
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
		// A gap of one tile sets the drawn tile apart from the sorted hand.
		if i == drawn {
			cells = append(cells, m.handGap())
		}
		cells = append(cells, m.renderer.Tile(t, i == m.cursor))
	}
	concealed := lipgloss.JoinHorizontal(lipgloss.Top, cells...)
	tierW, _ := tierMinSize(m.tier())
	return m.addMelds(HumanSeat, concealed, m.handGap()+m.handGap(), tierW)
}

// addMelds puts the open melds of a seat to the right of its hand, or below it
// when that is wider than width. Small melds can use every row beside the hand.
func (m Model) addMelds(seat game.Seat, hand, gap string, width int) string {
	melds := m.renderMelds(seat)
	if len(melds) == 0 {
		return hand
	}
	room := width - lipgloss.Width(hand) - lipgloss.Width(gap)
	beside := lipgloss.JoinVertical(lipgloss.Left, pack(melds, m.handGap(), room)...)
	if lipgloss.Width(beside) <= room && lipgloss.Height(beside) <= lipgloss.Height(hand) {
		return lipgloss.JoinHorizontal(lipgloss.Top, hand, gap, beside)
	}
	rows := []string{hand}
	if !m.renderer.Boxed() && !m.tight {
		rows = append(rows, "")
	}
	rows = append(rows, pack(melds, m.handGap(), width)...)
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// renderMelds renders each called meld (pon, chi, ankan, minkan, shouminkan) of
// a seat. The seat-source marker ([E]/[S]/[W]/[N]) is attached immediately to
// the LEFT of the called tile — the tile most recently grabbed for that meld —
// so the reader can see which physical tile came from another seat. Ankan has
// no called tile, so [A] is rendered as a meld-level prefix.
func (m Model) renderMelds(seat game.Seat) []string {
	if m.game == nil {
		return nil
	}
	melds := m.game.Melds(seat)
	blocks := make([]string, len(melds))
	for i, meld := range melds {
		blocks[i] = m.renderSingleMeld(meld)
	}
	return blocks
}

// renderSingleMeld renders one open meld as a horizontally-joined block:
// seat-source marker attached to the called tile (or as a meld-level
// prefix for ankan), then the meld's tiles. Only boxed tiles have the hand form
// here, and only when the screen is not tight.
func (m Model) renderSingleMeld(meld game.Meld) string {
	draw := m.renderer.SmallTile
	if m.renderer.Boxed() && !m.tight {
		draw = func(t tile.Tile) string { return m.renderer.Tile(t, false) }
	}
	marker := m.openMeldMarker(meld)
	calledIdx := calledTileIndex(meld)
	parts := make([]string, 0, len(meld.Tiles)+2)
	if calledIdx < 0 {
		parts = append(parts, lipgloss.NewStyle().Render(marker+" "))
	}
	for j, t := range meld.Tiles {
		if j == calledIdx {
			parts = append(parts, lipgloss.NewStyle().Render(marker))
		}
		parts = append(parts, draw(t))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

// renderOpponentMelds renders an opponent seat's open melds inside a
// fixed-width zone, on up to 2 lines. Melds that do not fit there are counted in
// a `+K more` line. Returns "" when the seat has no open melds.
//
// Used by the four-quadrant per-opponent zone renderers (Kamicha,
// Toimen, Shimocha) so live play surfaces what each bot has called.
func (m Model) renderOpponentMelds(seat game.Seat, zoneWidth int) string {
	const maxLines = 2
	melds := m.renderMelds(seat)
	for n := len(melds); n > 0; n-- {
		lines := pack(melds[:n], m.handGap(), zoneWidth)
		if len(lines) > maxLines {
			continue
		}
		if hidden := len(melds) - n; hidden > 0 {
			lines = append(lines, labelStyle.Render(fmt.Sprintf(m.texts().More, hidden)))
		}
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}
	return ""
}

// openMeldMarker returns the bracketed seat-source marker for an open meld.
// Ankan returns "[A]" (no source seat); every other kind returns the mark
// of the wind of the From seat.
func (m Model) openMeldMarker(meld game.Meld) string {
	if meld.Kind == game.MeldKan && meld.KanKind == game.KanAnkan {
		return "[" + m.texts().AnkanMark + "]"
	}
	return "[" + m.windMark(meld.From) + "]"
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

// handGap returns a gap of one tile, the separator between the sorted main hand
// and the drawn tile and between melds.
func (m Model) handGap() string {
	return strings.Repeat(" ", tileWidth)
}

func (m Model) renderFooter() string {
	long, short := m.renderKeys(m.footerKeys(), "  "), m.renderKeys(m.shortFooterKeys(), " ")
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

// renderFuritenBadge returns the standalone furiten badge ("[FURITEN]", or
// "(furiten)" in ASCII mode) when the human is at tenpai AND in furiten AND
// it's the human's own turn cycle. Returns empty string in every other case.
// The call window handles its own furiten indicator via the [R]on (furiten)
// Ron-button suffix.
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
	return m.badge(m.texts().Furiten)
}

// renderPeekLine shows the waits of the human's hand. On the human's turn, it
// shows the waits that remain after discarding the selected tile.
func (m Model) renderPeekLine() string {
	t := m.texts()
	h := m.game.SeatHand(HumanSeat)
	after := ""
	if len(h.Concealed) == 14 {
		after = fmt.Sprintf(t.Afterwards, m.tileName(h.Concealed[m.cursor]))
		h.Concealed = slices.Delete(h.Concealed, m.cursor, m.cursor+1)
	}
	machi := hand.Machi(h)
	if len(machi) == 0 {
		return fmt.Sprintf(t.NotTenpai, hand.Shanten(h)) + after
	}
	waits := make([]tile.Tile, len(machi))
	for i, id := range machi {
		waits[i] = tile.New(id)
	}
	return fmt.Sprintf(t.Waits, m.tileNames(waits)) + after
}

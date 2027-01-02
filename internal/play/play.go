// Package play hosts the bubbletea v2 program for the riichi play screen.
//
// Layout split:
//   - play.go       — Model, Init, Update, and the keys
//   - chi_keys.go   — the C key and the menu to choose a chi
//   - kan_keys.go   — the K key
//   - mouse.go      — the clicks and the mouse wheel
//   - save.go       — the saved match and how to restore it
//   - screen.go     — View, and what all screens share
//   - layout.go     — where the parts of the table are for each terminal size
//   - tiles.go      — Renderer plus the Chinese and ASCII tiles
//   - table.go      — the table
//   - endpanel.go   — the result of a hand, and the final standings
//   - yaku_guide.go — the window that explains the yaku
//
// The flow is single-threaded bubbletea: every key press and every click routes through
// Update.
// The engine in internal/game decides what is legal.
package play

import (
	"errors"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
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

// HumanSeat is the seat the human player occupies. Hard-coded to South for
// v1; future changes can let users pick.
const HumanSeat = game.SeatSouth

// Model holds play-screen state. In a match, the per-hand *Game is read through the match,
// and replaced after each end-of-hand transition.
type Model struct {
	match    *game.Match // nil when running against a single Game directly
	game     *game.Game
	cursor   int
	width    int
	height   int
	colors   colorprofile.Profile // what the terminal can show
	renderer Renderer
	language *text.Texts // nil is English

	// peekVisible adds the waits to the rail. The ? key toggles it, and the end of the
	// human's turn hides it.
	peekVisible bool

	// pendingTransition holds the just-applied AdvanceFromOutcome result
	// when the player is reviewing the end-of-hand summary. While non-nil,
	// View renders an ack panel in place of the normal play layout, and the
	// Enter key goes on to the next hand. See handleEndPanelKey.
	pendingTransition *game.TransitionResult

	// showHands puts the hands of the others in place of the result, on an end-of-hand
	// panel without room for both.
	showHands bool

	// saved is the match as Saved returns it. The zero value means that there is
	// nothing to save.
	saved SavedMatch

	// choosingChi replaces the buttons of the calls with the menu of chis. The end of the
	// call window closes it.
	choosingChi bool

	// guide is the window that explains the yaku. The Y key opens it above the table or
	// the end-of-hand panel.
	guide guide

	// ackText is the feedback on the last key press, shown in the rail.
	ackText string

	// clicks ignores a click for which the player aimed at the screen before. A click on a
	// tile always counts.
	clicks paint.ClickGuard

	// mouse is where the mouse is, until the next key press.
	mouse paint.Mouse

	// tickChain is the number of the newest chain of bot ticks. Init starts
	// chain 0.
	tickChain int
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

// WithMouse returns the model with the mouse on a cell.
func (m Model) WithMouse(mouse paint.Mouse) Model {
	m.mouse = mouse
	return m
}

// texts returns all texts of the screen.
func (m Model) texts() *text.Texts {
	if m.language == nil {
		return &text.English
	}
	return m.language
}

// Hand returns the tiles of the human.
func (m Model) Hand() []tile.Tile { return m.game.Hand(HumanSeat) }

// Pond returns the discards of a seat that are still in its pond.
func (m Model) Pond(s game.Seat) []tile.Tile { return m.game.Discards(s) }

// GameState returns the current state of the game.
func (m Model) GameState() game.State { return m.game.State() }

// AckText returns the transient footer feedback string (e.g., "no yaku —
// cannot win"). The next key press clears it.
func (m Model) AckText() string { return m.ackText }

// Init returns a bot tick command when the round starts on a bot seat
// (which is always the case in v1 — East draws first and the human is
// South).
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
	case tea.ColorProfileMsg:
		m.colors = msg.Profile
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
		m.mouse = paint.Mouse{}
		return m.handleKeyPress(msg.String())
	case tea.MouseMotionMsg:
		return m.WithMouse(paint.MouseAt(msg.X, msg.Y)), nil
	case tea.MouseClickMsg:
		return m.handleClick(msg.Mouse())
	case tea.MouseWheelMsg:
		return m.handleWheel(msg.Button), nil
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
		return m.handleEndPanelKey(key)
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
	m.cursor = min(m.cursor, max(0, len(m.game.Hand(HumanSeat))-1))
	m = m.maybeAdvanceMatch().updateSave()
	return m
}

// maybeAdvanceMatch checks whether the active hand has terminated and, if
// so, applies the outcome to the bound Match. The resulting TransitionResult
// is stored as a pending acknowledgement so the TUI can render the
// end-of-hand summary before the next hand starts.
func (m Model) maybeAdvanceMatch() Model {
	if m.match == nil || m.pendingTransition != nil {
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
	m.clicks.Start() // a click on the table must not skip the result
	return m
}

// autoDrawHuman fires a Draw input automatically when state lands on
// `AwaitingDraw{HumanSeat}` — the human never has to press a key to draw.
// Standard riichi UX: drawing is automatic, only the discard is a decision.
// On a successful draw the cursor jumps to the drawn tile (last index)
// so the player can immediately tsumogiri-discard without arrowing over.
func (m Model) autoDrawHuman() Model {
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
	switch s := m.game.State().(type) {
	case game.StateAwaitingDraw:
		return s.Player != HumanSeat
	case game.StateAwaitingDiscard:
		return s.Player != HumanSeat
	case game.StateAwaitingClaims, game.StateAwaitingChankan:
		return !m.isHumanClaim()
	}
	return false
}

// handleBotTick advances exactly one bot action and either schedules another
// tick (still bot's turn) or returns to a human turn (no tick).
func (m Model) handleBotTick() (tea.Model, tea.Cmd) {
	// A stale tick can arrive after the state has flipped to a human turn
	// (e.g. tick scheduled before a claim/draw transition). Dispatching bot
	// logic on the human's seat would auto-discard their tile.
	if !m.isBotTurn() {
		return m, nil
	}
	m = m.moveBot()
	if !m.isBotTurn() {
		m.clicks.Start() // the new buttons can be where the player was about to click
	}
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

// waits returns the waits of the human, or the shanten without any. On the own turn, they
// are the ones after the discard of the selected tile, which waits returns too.
func (m Model) waits() (waits []tile.Tile, shanten int, discard *tile.Tile) {
	h := m.game.SeatHand(HumanSeat)
	if m.isHumanDiscard() && m.cursor < len(h.Concealed) {
		t := h.Concealed[m.cursor]
		discard = &t
		h.Concealed = slices.Delete(h.Concealed, m.cursor, m.cursor+1)
	}
	for _, id := range hand.Machi(h) {
		waits = append(waits, tile.New(id))
	}
	if len(waits) == 0 {
		shanten = hand.Shanten(h)
	}
	return waits, shanten, discard
}

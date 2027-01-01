package game

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// Game is the round-scoped state machine. All mutations route through Step;
// the State, Hand, and Discards methods are read-only views.
//
// The struct deliberately keeps no reference to anything UI-related. The TUI
// observes state via the public methods and submits Inputs via Step.
type Game struct {
	state          State
	wall           *Wall
	hands          [numSeats][]tile.Tile
	discards       [numSeats][]tile.Tile
	melds          [numSeats][]Meld
	doraIndicators []tile.Tile
	roundWind      uint8

	// dealer is the seat with East-wind for this hand. East 1 has dealer =
	// SeatEast; subsequent hands rotate the dealer per Match.AdvanceFromOutcome.
	// SeatWindFor uses this offset to compute each seat's hand-relative wind.
	dealer Seat

	// callsHappened tracks whether any call interrupted the round, used by
	// Group C yaku detection (ippatsu, double riichi, chiihou).
	callsHappened bool

	// calledAway holds the discards that another seat called out of a pond.
	// They still count for furiten and for the first-turn yaku.
	calledAway [numSeats][]tile.Tile

	// log accumulates a per-transition string trace consumed by
	// golden-game tests. Format: one line per state transition or
	// significant event, e.g. "draw East 3m" / "discard East 1m" /
	// "ron South from East on 5p" / "ryuukyoku tenpai=[South]".
	log []string

	moves []Move // see Moves

	seed int64

	// testOpen is a per-seat open flag set by SetTestOpen for tests that
	// want to plant an "open hand" without going through real call flow.
	testOpen [numSeats]bool

	// Per-seat riichi state. riichiDeclared flips true on successful
	// declaration; ippatsuLive tracks the open ippatsu window (closed by
	// any call from any seat or by the declarer's own next discard);
	// doubleRiichi flips true when the seat declares on its first turn and
	// nobody has called.
	riichiDeclared [numSeats]bool
	ippatsuLive    [numSeats]bool
	doubleRiichi   [numSeats]bool

	// Per-seat point totals: 25000 in New(), the match totals in a match. A
	// riichi deposit deducts 1000. Match applies the payout of the round.
	scores [numSeats]int

	// riichiSticks counts the 1000-point sticks on the table, including the
	// ones left over from earlier hands of the match.
	riichiSticks int

	// Per-seat furiten from a missed win. Armed when the seat passes on a
	// tile that completes its hand. The seat's next draw clears it, unless
	// the seat is in riichi. IsFuriten also looks at the seat's own discards.
	tempFuriten [numSeats]bool

	// Per-seat flag tracking whether the seat's most recent intake was a
	// rinshan replacement tile (drawn after declaring kan). When true,
	// `contextForWin` populates `calc.Context.Rinshan = true` for the
	// rinshan kaihou yaku check. Cleared on the seat's next discard.
	lastDrawWasRinshan [numSeats]bool
}

// Meld is an opened meld (called pon, chi, or kan). For kan-kind melds,
// `KanKind` discriminates between ankan, minkan, and shouminkan; for
// pon/chi it stays at zero (KanNone).
type Meld struct {
	Kind    MeldKind
	KanKind KanKind
	Tiles   []tile.Tile
	From    Seat // discarder whose tile completed the meld
}

// MeldKind is the call type that produced this meld.
type MeldKind uint8

const (
	MeldPon MeldKind = iota
	MeldChi
	MeldKan
)

// KanKind sub-discriminates Meld when Kind == MeldKan. For non-kan melds,
// KanNone (the zero value) is the convention.
type KanKind uint8

const (
	KanNone KanKind = iota
	KanAnkan
	KanMinkan
	KanShouminkan
)

// GameOptions configures per-hand Game construction. Akadora flows through
// to the wall constructor so the per-hand wall picks up red fives (or not)
// in line with the match-level option.
//
//nolint:revive // GameOptions intentionally pairs with MatchOptions; "Options" alone is ambiguous at call sites that thread both through Match → Game.
type GameOptions struct {
	Akadora bool
}

// New starts a fresh round: shuffles a 136-tile wall from `seed`, deals 13
// to each seat, reveals one dora indicator, and sets state to
// StateAwaitingDraw{East} per the dealer-draws-first rule. Single-hand
// shortcut for the East-dealer East-wind setup; multi-hand callers use
// NewWithDealer.
func New(seed int64) *Game {
	return NewWithDealer(seed, SeatEast, tile.EastWind)
}

// NewWithDealer is the dealer-aware constructor. Use this when a hanchan's
// later hands rotate the dealer to a non-East seat or transition the round
// wind to South. The dealer draws first; SeatWindFor computes each seat's
// hand-relative wind by offset from `dealer`. Akadora is on by default;
// callers needing akadora-off should use NewWithDealerOptions.
func NewWithDealer(seed int64, dealer Seat, roundWind uint8) *Game {
	return NewWithDealerOptions(seed, dealer, roundWind, GameOptions{Akadora: true})
}

// NewWithDealerOptions is the dealer-aware constructor with a GameOptions
// passthrough. The akadora setting threads to NewWallWithOptions so per-hand
// walls reflect the match-level rule.
func NewWithDealerOptions(seed int64, dealer Seat, roundWind uint8, opts GameOptions) *Game {
	w := NewWallWithOptions(seed, WallOptions(opts))
	deal := w.Deal()
	g := &Game{
		seed:           seed,
		wall:           w,
		state:          StateAwaitingDraw{Player: dealer},
		doraIndicators: []tile.Tile{deal.DoraIndicator},
		roundWind:      roundWind,
		dealer:         dealer,
	}
	for seat := range numSeats {
		g.hands[seat] = deal.Hands[seat]
		g.scores[seat] = 25000
	}
	sortConcealed(g.hands[HumanSeat])
	g.logf(
		"deal seed=%d dealer=%s round=%d dora=%s",
		seed,
		seatName(dealer),
		roundWind,
		deal.DoraIndicator,
	)
	return g
}

// SeatWindFor returns the seat's hand-relative wind. Dealer is East-wind;
// dealer.Next() is South-wind, etc. For the East-1 default (dealer =
// SeatEast), this matches the legacy `Seat.SeatWind()` exactly.
func (g *Game) SeatWindFor(s Seat) uint8 {
	offset := (uint8(s) + numSeats - uint8(g.dealer)) % numSeats
	return tile.EastWind + offset
}

// Dealer returns the seat that was dealer for this hand.
func (g *Game) Dealer() Seat { return g.dealer }

// sortConcealed sorts a tile slice in-place by ascending tile-ID, which is
// the canonical riichi order: M1..M9, P1..P9, S1..S9, EastWind, SouthWind,
// WestWind, NorthWind, Haku, Hatsu, Chun. The tile package's iota-defined
// IDs are already laid out in this order, so a stable ID sort is canonical.
//
// Stable so tied IDs (e.g., two of the same tile, or a red five vs a normal
// five sharing an ID) keep their relative order — useful when the player
// has just slotted a freshly-drawn tile into an existing pair.
func sortConcealed(tiles []tile.Tile) {
	slices.SortStableFunc(tiles, func(a, b tile.Tile) int {
		return cmp.Compare(a.ID, b.ID)
	})
}

// Seed returns the seed used to construct this game. Useful for printing
// and reproducing in bug reports.
func (g *Game) Seed() int64 { return g.seed }

// EventLog returns the accumulated transition log. The slice is owned by
// the caller; mutating it does not affect future logs.
func (g *Game) EventLog() []string {
	out := make([]string, len(g.log))
	copy(out, g.log)
	return out
}

func (g *Game) logf(format string, args ...any) {
	g.log = append(g.log, fmt.Sprintf(format, args...))
}

// State returns the current state. The returned value is a copy of the union
// type and safe to type-switch.
func (g *Game) State() State { return g.state }

// Hand returns a defensive copy of the seat's concealed tiles.
func (g *Game) Hand(s Seat) []tile.Tile {
	out := make([]tile.Tile, len(g.hands[s]))
	copy(out, g.hands[s])
	return out
}

// Discards returns a defensive copy of the seat's pond.
func (g *Game) Discards(s Seat) []tile.Tile {
	out := make([]tile.Tile, len(g.discards[s]))
	copy(out, g.discards[s])
	return out
}

// Melds returns a defensive copy of the seat's open melds.
func (g *Game) Melds(s Seat) []Meld {
	out := make([]Meld, len(g.melds[s]))
	copy(out, g.melds[s])
	return out
}

// Wall exposes the underlying wall (for shanten/machi queries that need to
// know live-remaining counts; the TUI never mutates).
func (g *Game) Wall() *Wall { return g.wall }

// RoundWind returns the round-wind tile ID.
func (g *Game) RoundWind() uint8 { return g.roundWind }

// DoraIndicators returns the revealed dora indicator tiles.
func (g *Game) DoraIndicators() []tile.Tile {
	out := make([]tile.Tile, len(g.doraIndicators))
	copy(out, g.doraIndicators)
	return out
}

// UradoraIndicators returns the ura-dora indicators that count for the seat if
// it wins: one for each revealed dora indicator after riichi, else none. They
// are hidden from the players until the seat wins.
func (g *Game) UradoraIndicators(s Seat) []tile.Tile {
	if !g.riichiDeclared[s] {
		return nil
	}
	return g.wall.UradoraIndicators(len(g.doraIndicators))
}

// Step advances the state machine in response to an input. Returns
// ErrInvalidInputForState when the input doesn't apply to the current state.
func (g *Game) Step(in Input) (Event, error) {
	switch s := g.state.(type) {
	case StateAwaitingDraw:
		return g.stepFromAwaitingDraw(s, in)
	case StateAwaitingDiscard:
		return g.stepFromAwaitingDiscard(s, in)
	case StateAwaitingClaims:
		return g.stepFromAwaitingClaims(s, in)
	case StateAwaitingChankan:
		return g.stepFromAwaitingChankan(s, in)
	case StateRoundOver:
		return nil, ErrRoundOver
	}
	return nil, fmt.Errorf("game: unhandled state %T", g.state)
}

// ErrInvalidInputForState is returned when an input is submitted to a state
// that does not accept it (e.g., InputDraw while in AwaitingClaims).
var ErrInvalidInputForState = errors.New("game: invalid input for current state")

// ErrRoundOver is returned when any input is submitted after the round has
// already terminated. Callers should restart with New() to begin a new round.
var ErrRoundOver = errors.New("game: round already over")

// ErrIllegalDiscard is returned when InputDiscard.Index is out of range.
var ErrIllegalDiscard = errors.New("game: illegal discard index")

// ErrNotWinning is returned when a seat declares a win without a winning shape.
var ErrNotWinning = errors.New("game: not a winning hand")

// ErrYakulessWin is returned when InputDeclareTsumo / InputDeclareRon would
// award a winning shape with no yaku. The player stays in the current state.
var ErrYakulessWin = errors.New("game: winning shape has no yaku")

// ErrIllegalRiichi is wrapped by every error that rejects
// InputDiscard{Riichi: true}. The error text names the failed condition.
var ErrIllegalRiichi = errors.New("illegal riichi")

// The reasons why a riichi is illegal. Each one wraps ErrIllegalRiichi.
var (
	ErrRiichiTwice     = fmt.Errorf("%w: already declared", ErrIllegalRiichi)
	ErrRiichiOpenHand  = fmt.Errorf("%w: hand is open", ErrIllegalRiichi)
	ErrRiichiShortWall = fmt.Errorf("%w: wall has <4 tiles", ErrIllegalRiichi)
	ErrRiichiNotTenpai = fmt.Errorf("%w: hand not tenpai", ErrIllegalRiichi)
	ErrRiichiNoPoints  = fmt.Errorf("%w: insufficient funds", ErrIllegalRiichi)
)

// ErrFuritenRon is returned when a ron claim is rejected because of furiten.
var ErrFuritenRon = errors.New("game: ron blocked by furiten")

// ErrIllegalClaim is returned when the winning pon or chi claim is not one of
// the claimant's LegalClaims.
var ErrIllegalClaim = errors.New("game: illegal claim")

// ErrIllegalKan is returned when a kan is not one of the seat's SelfKans, or
// when the winning minkan claim is not one of the claimant's LegalClaims.
var ErrIllegalKan = errors.New("game: illegal kan declaration")

func (g *Game) stepFromAwaitingDraw(s StateAwaitingDraw, in Input) (Event, error) {
	if _, ok := in.(InputDraw); !ok {
		return nil, ErrInvalidInputForState
	}
	t, ok := g.wall.Draw()
	if !ok {
		tenpai := g.tenpaiSeats()
		g.logf("ryuukyoku tenpai=%v", seatNames(tenpai))
		g.state = StateRoundOver{Outcome: OutcomeRyuukyoku{TenpaiPlayers: tenpai}}
		return EventNop{}, nil
	}
	g.receive(s.Player, t)
	g.state = StateAwaitingDiscard{Player: s.Player}
	g.logf("draw %s %s", seatName(s.Player), t)
	return EventNop{}, nil
}

// receive adds a drawn tile to the hand. Outside riichi, a draw ends the furiten
// of a missed win.
func (g *Game) receive(s Seat, t tile.Tile) {
	g.hands[s] = append(g.hands[s], t)
	if !g.riichiDeclared[s] {
		g.tempFuriten[s] = false
	}
}

func (g *Game) stepFromAwaitingDiscard(s StateAwaitingDiscard, in Input) (Event, error) {
	switch v := in.(type) {
	case InputDeclareAnkan:
		if !slices.Contains(g.SelfKans(s.Player), in) {
			return nil, ErrIllegalKan
		}
		g.declareAnkan(s.Player, v.TileID)
		return EventNop{}, nil
	case InputDeclareShouminkan:
		if !slices.Contains(g.SelfKans(s.Player), in) {
			return nil, ErrIllegalKan
		}
		g.declareShouminkan(s.Player, v.TileID)
		return EventNop{}, nil
	case InputDiscard:
		if err := g.discard(s.Player, v); err != nil {
			return nil, err
		}
		return EventNop{}, nil
	case InputDeclareTsumo:
		win, err := g.tsumoWin(s.Player)
		if err != nil {
			return nil, err
		}
		g.logf("tsumo %s %s", seatName(win.Winner), win.Tile)
		g.state = StateRoundOver{Outcome: win}
		return EventNop{}, nil
	default:
		return nil, ErrInvalidInputForState
	}
}

func (g *Game) discard(s Seat, in InputDiscard) error {
	last := len(g.hands[s]) - 1
	if in.Index < 0 || in.Index > last {
		return ErrIllegalDiscard
	}
	if in.Riichi {
		if err := g.validateRiichi(s, in.Index); err != nil {
			return err
		}
		g.scores[s] -= 1000
		g.riichiSticks++
		g.riichiDeclared[s] = true
		g.ippatsuLive[s] = true
		g.doubleRiichi[s] = g.isFirstTurn(s)
		g.logf("riichi %s", seatName(s))
	} else if g.riichiDeclared[s] {
		if in.Index != last {
			return ErrIllegalDiscard // only the drawn tile may go after riichi
		}
		g.ippatsuLive[s] = false
	}

	t := g.hands[s][in.Index]
	g.hands[s] = slices.Delete(g.hands[s], in.Index, in.Index+1)
	if s == HumanSeat {
		sortConcealed(g.hands[s])
	}
	g.discards[s] = append(g.discards[s], t)
	g.lastDrawWasRinshan[s] = false
	g.logf("discard %s %s", seatName(s), t)
	kind := MoveDiscard
	if in.Riichi {
		kind = MoveRiichi
	}
	g.record(Move{Kind: kind, Seat: s, Tile: t})
	g.state = StateAwaitingClaims{Discard: t, Discarder: s, Riichi: in.Riichi}
	return nil
}

func (g *Game) stepFromAwaitingClaims(s StateAwaitingClaims, in Input) (Event, error) {
	rc, ok := in.(InputResolveClaims)
	if !ok {
		return nil, ErrInvalidInputForState
	}
	winner, kind, called := ResolveClaims(rc.Claims, s.Discarder)
	if kind == ClaimRon {
		return g.endByRon(winner, "ron")
	}
	if called {
		c := rc.Claims[winner]
		if !g.LegalClaims(winner).allows(c) {
			if kind == ClaimKan {
				return nil, ErrIllegalKan
			}
			return nil, ErrIllegalClaim
		}
		g.armFuriten()
		g.call(winner, c, s)
		return EventNop{}, nil
	}
	g.armFuriten()
	g.state = StateAwaitingDraw{Player: s.Discarder.Next()}
	return EventNop{}, nil
}

// stepFromAwaitingChankan resolves the claim window of a shouminkan. Only ron
// counts here. Without one, the pon becomes a kan.
func (g *Game) stepFromAwaitingChankan(s StateAwaitingChankan, in Input) (Event, error) {
	rc, ok := in.(InputResolveClaims)
	if !ok {
		return nil, ErrInvalidInputForState
	}
	rons := maps.Clone(rc.Claims)
	maps.DeleteFunc(rons, func(seat Seat, c Claim) bool {
		return c.Kind != ClaimRon || seat == s.Declarer
	})
	if winner, _, ok := ResolveClaims(rons, s.Declarer); ok {
		return g.endByRon(winner, "chankan")
	}
	g.armFuriten()
	g.completeShouminkan(s.Declarer, s.UpgradeTile.ID)
	return EventNop{}, nil
}

func (g *Game) endByRon(winner Seat, verb string) (Event, error) {
	win, err := g.ronWin(winner)
	if err != nil {
		return nil, err
	}
	if st, ok := g.state.(StateAwaitingClaims); ok && st.Riichi {
		// A riichi only stands when nobody rons its discard.
		g.scores[win.Loser] += 1000
		g.riichiSticks--
		g.riichiDeclared[win.Loser] = false
	}
	g.logf("%s %s from %s on %s", verb, seatName(winner), seatName(win.Loser), win.Tile)
	g.state = StateRoundOver{Outcome: win}
	return EventNop{}, nil
}

// armFuriten makes the seats that pass on a win furiten. It has to run while the
// tile is still open for claims.
func (g *Game) armFuriten() {
	for _, s := range g.missedWins() {
		g.tempFuriten[s] = true
	}
}

// call forms the meld of a legal pon, chi, or minkan claim. The caller must
// discard next, without a draw except after a kan.
func (g *Game) call(caller Seat, c Claim, s StateAwaitingClaims) {
	id := s.Discard.ID
	m := Meld{From: s.Discarder}
	var fromHand []uint8
	var verb string
	var move MoveKind
	switch c.Kind {
	case ClaimChi:
		m.Kind, move, verb, fromHand = MeldChi, MoveChi, "chi", c.ChiTiles[:]
	case ClaimPon:
		m.Kind, move, verb, fromHand = MeldPon, MovePon, "pon", []uint8{id, id}
	case ClaimKan:
		m.Kind, move, verb, fromHand = MeldKan, MoveMinkan, "minkan", []uint8{id, id, id}
		m.KanKind = KanMinkan
	case ClaimPass, ClaimRon:
	}
	// The TUI marks the called tile by position: last in a chi, else first.
	m.Tiles = g.take(caller, fromHand...)
	if c.Kind == ClaimChi {
		m.Tiles = append(m.Tiles, s.Discard)
	} else {
		m.Tiles = slices.Insert(m.Tiles, 0, s.Discard)
	}
	g.melds[caller] = append(g.melds[caller], m)

	pond := g.discards[s.Discarder]
	g.discards[s.Discarder] = pond[:max(0, len(pond)-1)]
	g.calledAway[s.Discarder] = append(g.calledAway[s.Discarder], s.Discard)

	g.interrupt()
	g.logf("%s %s from %s on %s", verb, seatName(caller), seatName(s.Discarder), s.Discard)
	g.record(Move{Kind: move, Seat: caller, Tile: s.Discard, From: s.Discarder})
	g.state = StateAwaitingDiscard{Player: caller, AfterCall: true}
	if c.Kind == ClaimKan {
		g.afterKan(caller)
	}
}

// take removes one tile for each ID from the seat's concealed hand and returns
// the removed tiles, so that a red five stays red in the meld. The seat must
// hold all of them.
func (g *Game) take(s Seat, ids ...uint8) []tile.Tile {
	taken := make([]tile.Tile, 0, len(ids))
	for _, id := range ids {
		i := slices.IndexFunc(g.hands[s], hasID(id))
		taken = append(taken, g.hands[s][i])
		g.hands[s] = slices.Delete(g.hands[s], i, i+1)
	}
	if s == HumanSeat {
		sortConcealed(g.hands[s])
	}
	return taken
}

func hasID(id uint8) func(tile.Tile) bool {
	return func(t tile.Tile) bool { return t.ID == id }
}

// interrupt records a call of any kind. It ends every ippatsu window and the
// chance of a first-turn yaku.
func (g *Game) interrupt() {
	g.callsHappened = true
	g.ippatsuLive = [numSeats]bool{}
}

// contextForWin builds a calc.Context for the given winning seat. Group C
// flags are populated from game state:
//   - Riichi: seat declared riichi this round.
//   - Ippatsu: seat is in riichi and the ippatsu window is still open
//     (closed by any call or by the seat's own next discard).
//   - DoubleRiichi: seat declared riichi on its first turn, before any call.
//   - Haitei: tsumo on the very last live-wall tile. The replacement tile of a
//     kan is not one, even when the kan emptied the live wall.
//   - Houtei: ron on a discard that left the live wall empty.
//   - Tenhou, Chiihou: the dealer or a non-dealer wins by tsumo on its first
//     turn, before any call.
//   - Rinshan: tsumo on the replacement tile of a kan.
//   - Chankan: ron on the tile that is being added to a shouminkan.
func (g *Game) contextForWin(winner Seat, isTsumo bool) calc.Context {
	ctx := calc.Context{
		SeatWind:     g.SeatWindFor(winner),
		RoundWind:    g.roundWind,
		Dora:         g.doraIndicators,
		Uradora:      g.UradoraIndicators(winner),
		Riichi:       g.riichiDeclared[winner],
		Ippatsu:      g.riichiDeclared[winner] && g.ippatsuLive[winner],
		DoubleRiichi: g.doubleRiichi[winner],
	}
	if isTsumo && g.wall.LiveRemaining() == 0 && !g.lastDrawWasRinshan[winner] {
		ctx.Haitei = true
	}
	if !isTsumo && g.wall.LiveRemaining() == 0 {
		ctx.Houtei = true
	}
	if isTsumo && g.lastDrawWasRinshan[winner] {
		ctx.Rinshan = true
	}
	if !isTsumo {
		if _, inChankan := g.state.(StateAwaitingChankan); inChankan {
			ctx.Chankan = true
		}
	}
	if isTsumo && g.isFirstTurn(winner) {
		if winner == g.dealer {
			ctx.Tenhou = true
		} else {
			ctx.Chiihou = true
		}
	}
	return ctx
}

// isFirstTurn reports whether the seat has not discarded and nobody has called.
func (g *Game) isFirstTurn(s Seat) bool {
	return !g.callsHappened && len(g.discards[s])+len(g.calledAway[s]) == 0
}

// testSetHand replaces a seat's hand wholesale (in-package test helper).
func (g *Game) testSetHand(s Seat, tiles []tile.Tile) {
	g.hands[s] = append(g.hands[s][:0], tiles...)
}

// testSetHandTile sets one tile in a seat's hand at the given index
// (in-package test helper).
func (g *Game) testSetHandTile(s Seat, idx int, id uint8) {
	if idx < len(g.hands[s]) {
		g.hands[s][idx] = tile.Tile{ID: id}
	}
}

// testSetState forces the game state directly (in-package test helper).
func (g *Game) testSetState(s State) { g.state = s }

// seatName returns the canonical seat name for log entries.
func seatName(s Seat) string {
	switch s {
	case SeatEast:
		return "East"
	case SeatSouth:
		return "South"
	case SeatWest:
		return "West"
	case SeatNorth:
		return "North"
	}
	return "?"
}

// seatNames maps a slice of seats to their names for log entries.
func seatNames(ss []Seat) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = seatName(s)
	}
	return out
}

// SetTestHand replaces a seat's hand wholesale. Test-only — provided for
// cross-package tests (e.g., internal/play) that need to plant specific
// hands without driving full deal/draw cycles. Production code SHALL NOT
// call this method.
func (g *Game) SetTestHand(s Seat, tiles []tile.Tile) { g.testSetHand(s, tiles) }

// SetTestState forces the game state. Test-only — see SetTestHand.
func (g *Game) SetTestState(s State) { g.testSetState(s) }

// SetTestOpen marks a seat as having an open hand (called melds). Test-only.
// Used to drive the yakuless-win rejection path in play_test.go.
func (g *Game) SetTestOpen(s Seat, open bool) {
	g.testOpen[s] = open
}

// SetTestPond replaces a seat's discard pond wholesale. Test-only — used
// to plant furiten setups (machi tile in own pond) without driving a
// full round of discards.
func (g *Game) SetTestPond(s Seat, tiles []tile.Tile) {
	g.discards[s] = append(g.discards[s][:0], tiles...)
}

// SetTestRiichiDeclared sets the riichi-declared flag on a seat. Test-only —
// used by danger-aware bot discard tests that need a riichi declarer
// without driving the full declaration flow (which requires a tenpai
// 14-tile hand, score deposit, and wall reservation).
func (g *Game) SetTestRiichiDeclared(s Seat, declared bool) {
	g.riichiDeclared[s] = declared
}

// SetTestMeld appends an open meld to a seat's melds slice. Test-only —
// used by the kan and chankan tests to plant an open MeldPon (or other
// meld) without driving a real call sequence.
func (g *Game) SetTestMeld(s Seat, m Meld) {
	g.melds[s] = append(g.melds[s], m)
}

// Score returns the seat's current point total, after any riichi deposit of
// this round.
func (g *Game) Score(s Seat) int { return g.scores[s] }

// IsRiichiDeclared reports whether the seat has declared riichi in the
// current round. Read by the TUI dispatcher to assemble the danger map
// for danger-aware bot discards (genbutsu / suji safety).
func (g *Game) IsRiichiDeclared(s Seat) bool { return g.riichiDeclared[s] }

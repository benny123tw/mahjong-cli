package game

import (
	"errors"
	"slices"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// The number of hands in a match, without the repeats of a renchan.
const (
	hanchanLength  = 8 // East 1-4 + South 1-4
	eastOnlyLength = 4 // East 1-4
)

// maxHandsPlayed is far more than any match needs. It keeps a damaged file from
// asking for an absurd honba.
const maxHandsPlayed = 1000

// ErrMatchAlreadyFinished is returned by Match.AdvanceFromOutcome when the
// match has already terminated (all hands played or tobi).
var ErrMatchAlreadyFinished = errors.New("game: match already finished")

// MatchOutcome records why a match terminated. Reason is a short string
// ("hanchan-complete", "east-only-complete" or "tobi"); BustSeat is populated
// only for tobi.
type MatchOutcome struct {
	Reason   string
	BustSeat Seat
}

// TransitionResult is the per-hand summary returned by AdvanceFromOutcome
// for the TUI's end-of-hand acknowledgement panel. Deltas includes the riichi
// deposits of the hand.
type TransitionResult struct {
	Deltas       [4]int
	NewTotals    [4]int
	Renchan      bool
	NewHandIndex int
	NewHonba     int
	MatchOutcome *MatchOutcome
}

// MatchOptions configures the rules of a match. Akadora propagates to every
// per-hand *Game. The struct gives room for future toggles (kuitan, atozuke,
// etc.) without further constructor proliferation.
type MatchOptions struct {
	Akadora  bool `json:"akadora"`
	EastOnly bool `json:"east_only"` // ends the match after East 4; the zero value is a hanchan
}

// length returns the number of hands in the match, without the repeats.
func (o MatchOptions) length() int {
	if o.EastOnly {
		return eastOnlyLength
	}
	return hanchanLength
}

// HandStart is everything that a hand takes over from the match. Together with
// the decisions of the player, it reproduces the hand (ADR 0013). The JSON names
// are part of the format of a saved match.
type HandStart struct {
	Seed         int64         `json:"seed"`
	Options      MatchOptions  `json:"options"`
	HandsPlayed  int           `json:"hands_played"`
	HandIndex    int           `json:"hand_index"`
	Honba        int           `json:"honba"`
	Scores       [numSeats]int `json:"scores"`
	RiichiSticks int           `json:"riichi_sticks"`
}

// HandLabel returns the human-readable hand name ("East 1" .. "South 4").
func (h HandStart) HandLabel() string { return handLabel(h.HandIndex) }

// possible reports whether the engine can play a hand with these values. They can
// come from a file that was damaged or edited. This is no protection against a
// player who gives themselves more points.
func (h HandStart) possible() bool {
	points := 1000 * h.RiichiSticks
	for _, p := range h.Scores {
		if p < 0 || p > 100000 || p%100 != 0 {
			return false
		}
		points += p
	}
	return h.RiichiSticks >= 0 && h.RiichiSticks <= 100 && points == 100000 &&
		h.HandIndex >= 0 && h.HandIndex < h.Options.length() &&
		h.HandsPlayed >= h.HandIndex && h.HandsPlayed <= maxHandsPlayed &&
		h.Honba >= 0 && h.Honba <= h.HandsPlayed
}

// Match owns match-level state across multiple per-hand Games. The
// per-hand Game (CurrentGame()) is rebuilt by AdvanceFromOutcome on each
// transition, with seat winds rotated dealer-relative. Points and riichi
// sticks live in the current Game, which takes them over from the last one.
type Match struct {
	dealer      Seat
	roundWind   uint8
	handIndex   int
	honba       int
	seed        int64
	opts        MatchOptions
	currentGame *Game
	outcome     *MatchOutcome

	// handsPlayed counts finished hands, including the repeats of a renchan
	// that handIndex does not count. It gives every deal its own seed.
	handsPlayed int
}

// NewMatch starts a fresh hanchan with akadora enabled (modern default):
// all seats at 25000, dealer = SeatEast, round wind East, hand index 0
// (East 1), honba 0, no riichi sticks. Callers needing akadora-off should
// use NewMatchWithOptions.
func NewMatch(seed int64) *Match {
	return NewMatchWithOptions(seed, MatchOptions{Akadora: true})
}

// NewMatchWithOptions starts a fresh match with the rules in opts. They are
// stored on the Match so subsequent AdvanceFromOutcome rebuilds keep them.
func NewMatchWithOptions(seed int64, opts MatchOptions) *Match {
	m := &Match{
		dealer:    SeatEast,
		roundWind: tile.EastWind,
		seed:      seed,
		opts:      opts,
	}
	m.deal()
	return m
}

// ResumeMatch starts a match at the given hand. It returns an error when no
// running match can have these values.
func ResumeMatch(start HandStart) (*Match, error) {
	if !start.possible() {
		return nil, errors.New("game: no running match has such a hand")
	}
	m := &Match{
		honba:       start.Honba,
		seed:        start.Seed,
		opts:        start.Options,
		handsPlayed: start.HandsPlayed,
	}
	m.goToHand(start.HandIndex)
	m.deal()
	m.currentGame.scores, m.currentGame.riichiSticks = start.Scores, start.RiichiSticks
	return m, nil
}

// goToHand sets the hand index, and the dealer and the round wind that follow
// from it.
func (m *Match) goToHand(index int) {
	m.handIndex = index
	m.dealer = Seat(index % numSeats)
	m.roundWind = tile.EastWind
	if index >= 4 {
		m.roundWind = tile.SouthWind
	}
}

// deal starts the next hand. Points and riichi sticks carry over.
func (m *Match) deal() {
	g := NewWithDealerOptions(
		m.seed+int64(m.handsPlayed),
		m.dealer,
		m.roundWind,
		GameOptions{Akadora: m.opts.Akadora},
	)
	if last := m.currentGame; last != nil {
		g.scores, g.riichiSticks = last.scores, last.riichiSticks
	}
	m.currentGame = g
}

// Scores returns the per-seat point totals, after the riichi deposits of the
// current hand.
func (m *Match) Scores() [numSeats]int { return m.currentGame.scores }

// Dealer returns the seat with East-wind for the current hand.
func (m *Match) Dealer() Seat { return m.dealer }

// RoundWind returns the round wind for the current hand (East 1-4 = East,
// South 1-4 = South).
func (m *Match) RoundWind() uint8 { return m.roundWind }

// HandIndex returns the 0-indexed hand number (0 = East 1, 7 = South 4).
func (m *Match) HandIndex() int { return m.handIndex }

// Honba returns the number of hands in a row that ended in a draw or a win of
// the dealer.
func (m *Match) Honba() int { return m.honba }

// RiichiSticks returns the number of 1000-point sticks on the table. The next
// agari winner takes them.
func (m *Match) RiichiSticks() int { return m.currentGame.riichiSticks }

// HandStart returns the start of the current hand. It stays the same until the
// next hand.
func (m *Match) HandStart() HandStart {
	g := m.currentGame
	start := HandStart{
		Seed:         m.seed,
		Options:      m.opts,
		HandsPlayed:  m.handsPlayed,
		HandIndex:    m.handIndex,
		Honba:        m.honba,
		Scores:       g.scores,
		RiichiSticks: g.riichiSticks,
	}
	for s, declared := range g.riichiDeclared {
		if declared { // the deposit was paid during the hand
			start.Scores[s] += 1000
			start.RiichiSticks--
		}
	}
	return start
}

// CurrentGame returns the per-hand state machine. After IsFinished returns
// true, this points at the just-finished hand for inspection.
func (m *Match) CurrentGame() *Game { return m.currentGame }

// Options returns the rules that the match was started with.
func (m *Match) Options() MatchOptions { return m.opts }

// IsFinished reports whether the match has terminated.
func (m *Match) IsFinished() bool { return m.outcome != nil }

// FinalOutcome returns the match terminator, or nil while the match is live.
func (m *Match) FinalOutcome() *MatchOutcome { return m.outcome }

// HandLabel returns the human-readable hand name ("East 1" .. "South 4").
func (m *Match) HandLabel() string { return handLabel(m.handIndex) }

func handLabel(index int) string {
	round := "East"
	if index >= 4 {
		round = "South"
	}
	hand := (index % 4) + 1
	return round + " " + string(rune('0'+hand))
}

// SetTestScore overrides a seat's score directly. Test-only — used by
// match_test.go fixtures that need a near-tobi score without driving a
// full hand.
func (m *Match) SetTestScore(s Seat, points int) { m.currentGame.scores[s] = points }

// SetTestRiichiSticks overrides the pooled-stick count. Test-only.
func (m *Match) SetTestRiichiSticks(n int) { m.currentGame.riichiSticks = n }

// SetTestHandIndex jumps the match to a specific hand index for test setup.
// The dealer and round wind are recomputed (dealer = (handIndex % 4) East,
// round = East for 0-3, South for 4-7).
func (m *Match) SetTestHandIndex(idx int) {
	m.goToHand(idx)
	m.handsPlayed = idx
	m.deal()
}

// SetTestHonba overrides the honba counter for fixture setup.
func (m *Match) SetTestHonba(n int) { m.honba = n }

// AdvanceFromOutcome consumes the active hand's terminal outcome,
// computes payouts, applies them to scores, and prepares the next hand
// (or finishes the match). The returned TransitionResult is the TUI's
// end-of-hand summary payload.
func (m *Match) AdvanceFromOutcome(o Outcome) (TransitionResult, error) {
	if m.outcome != nil {
		return TransitionResult{}, ErrMatchAlreadyFinished
	}

	g := m.currentGame
	deltas := ComputePayouts(o, PayoutContext{
		Dealer: m.dealer, Honba: m.honba, RiichiSticks: g.riichiSticks,
	})
	for s := range Seat(numSeats) {
		g.scores[s] += deltas[s]
		if g.riichiDeclared[s] {
			deltas[s] -= 1000 // the hand already took this deposit from the score
		}
	}

	// Agari sweeps the pool; ryuukyoku leaves it for the next agari winner.
	switch o.(type) {
	case OutcomeRon, OutcomeTsumo:
		g.riichiSticks = 0
	}

	renchan := m.isRenchan(o)
	_, draw := o.(OutcomeRyuukyoku)

	m.handsPlayed++
	if renchan || draw {
		m.honba++
	} else {
		m.honba = 0
	}
	if !renchan {
		m.handIndex++
		m.dealer = m.dealer.Next()
		if m.handIndex == 4 {
			m.roundWind = tile.SouthWind
		}
	}

	reason := "hanchan-complete"
	if m.opts.EastOnly {
		reason = "east-only-complete"
	}
	// A seat below 0 ends the match at once. After the last hand, tobi is still the
	// reason.
	if s := slices.IndexFunc(g.scores[:], func(p int) bool { return p < 0 }); s >= 0 {
		m.outcome = &MatchOutcome{Reason: "tobi", BustSeat: Seat(s)}
	} else if m.handIndex >= m.opts.length() {
		m.outcome = &MatchOutcome{Reason: reason}
	} else {
		m.deal()
	}
	return TransitionResult{
		Deltas:       deltas,
		NewTotals:    m.Scores(),
		Renchan:      renchan,
		NewHandIndex: m.handIndex,
		NewHonba:     m.honba,
		MatchOutcome: m.outcome,
	}, nil
}

// isRenchan returns true when the outcome implies the dealer keeps the
// dealership: dealer-win on tsumo or ron, OR dealer-tenpai at exhaustive
// ryuukyoku.
func (m *Match) isRenchan(o Outcome) bool {
	switch v := o.(type) {
	case OutcomeRon:
		return v.Winner == m.dealer
	case OutcomeTsumo:
		return v.Winner == m.dealer
	case OutcomeRyuukyoku:
		return slices.Contains(v.TenpaiPlayers, m.dealer)
	}
	return false
}

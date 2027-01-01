package game

import (
	"errors"
	"fmt"
	"math/bits"
	"reflect"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func mockResult(total, base int) *calc.Result {
	return &calc.Result{Award: score.Award{Total: total, Base: base}}
}

func TestNewMatchInitialState(t *testing.T) {
	m := NewMatch(7)

	want := [numSeats]int{25000, 25000, 25000, 25000}
	if got := m.Scores(); got != want {
		t.Errorf("NewMatch.Scores() = %v, want %v", got, want)
	}
	if m.Dealer() != SeatEast {
		t.Errorf("NewMatch.Dealer() = %d, want SeatEast", m.Dealer())
	}
	if m.HandIndex() != 0 {
		t.Errorf("NewMatch.HandIndex() = %d, want 0", m.HandIndex())
	}
	if m.Honba() != 0 {
		t.Errorf("NewMatch.Honba() = %d, want 0", m.Honba())
	}
	if m.RoundWind() != tile.EastWind {
		t.Errorf("NewMatch.RoundWind() = %d, want EastWind", m.RoundWind())
	}
	if m.RiichiSticks() != 0 {
		t.Errorf("NewMatch.RiichiSticks() = %d, want 0", m.RiichiSticks())
	}
	if m.CurrentGame() == nil {
		t.Errorf("NewMatch.CurrentGame() is nil, want non-nil")
	}
	if m.IsFinished() {
		t.Errorf("NewMatch.IsFinished() = true, want false")
	}
}

func TestAdvanceFromOutcomeNonDealerRonRotates(t *testing.T) {
	m := NewMatch(7)
	// 30fu 1han non-dealer ron: base = 30 * 8 = 240; total = roundUp100(240*4) = 1000.
	o := OutcomeRon{Winner: SeatSouth, Loser: SeatEast, Result: mockResult(1000, 240)}

	tr, err := m.AdvanceFromOutcome(o)
	if err != nil {
		t.Fatalf("AdvanceFromOutcome returned err: %v", err)
	}
	if tr.Renchan {
		t.Errorf("non-dealer ron Renchan = true, want false")
	}
	if m.HandIndex() != 1 {
		t.Errorf("HandIndex after non-dealer ron = %d, want 1", m.HandIndex())
	}
	if m.Dealer() != SeatSouth {
		t.Errorf("Dealer after rotation = %d, want SeatSouth", m.Dealer())
	}
	if m.Honba() != 0 {
		t.Errorf("Honba after rotation = %d, want 0", m.Honba())
	}
	if m.Scores()[SeatSouth] != 26000 || m.Scores()[SeatEast] != 24000 {
		t.Errorf("scores after non-dealer ron = %v, want SeatSouth=26000 SeatEast=24000",
			m.Scores())
	}
}

func TestAdvanceFromOutcomeDealerTsumoRenchan(t *testing.T) {
	m := NewMatch(7)
	// Dealer tsumo: any value works. Use 30fu 2han: base = 30*16 = 480; dealer-tsumo each = roundUp100(480*2) = 1000; total = 3000.
	o := OutcomeTsumo{Winner: SeatEast, Result: mockResult(3000, 480)}

	tr, err := m.AdvanceFromOutcome(o)
	if err != nil {
		t.Fatalf("AdvanceFromOutcome returned err: %v", err)
	}
	if !tr.Renchan {
		t.Errorf("dealer tsumo Renchan = false, want true")
	}
	if m.HandIndex() != 0 {
		t.Errorf("HandIndex after dealer tsumo = %d, want 0 (renchan)", m.HandIndex())
	}
	if m.Dealer() != SeatEast {
		t.Errorf("Dealer after renchan = %d, want SeatEast unchanged", m.Dealer())
	}
	if m.Honba() != 1 {
		t.Errorf("Honba after dealer tsumo = %d, want 1", m.Honba())
	}
}

func TestAdvanceFromOutcomeDealerTenpaiRyuukyokuRenchan(t *testing.T) {
	m := NewMatch(7)
	o := OutcomeRyuukyoku{TenpaiPlayers: []Seat{SeatEast, SeatNorth}}

	tr, err := m.AdvanceFromOutcome(o)
	if err != nil {
		t.Fatalf("AdvanceFromOutcome returned err: %v", err)
	}
	if !tr.Renchan {
		t.Errorf("dealer-tenpai ryuukyoku Renchan = false, want true")
	}
	if m.Honba() != 1 {
		t.Errorf("Honba after dealer-tenpai ryuukyoku = %d, want 1", m.Honba())
	}
	if m.Dealer() != SeatEast {
		t.Errorf("Dealer after dealer-tenpai ryuukyoku = %d, want SeatEast unchanged", m.Dealer())
	}
}

func TestHonbaGrowsUntilANonDealerWins(t *testing.T) {
	m := NewMatch(7)
	won := mockResult(1000, 240)
	for _, step := range []struct {
		name       string
		outcome    Outcome
		wantHand   int
		wantHonba  int
		wantDeltas [numSeats]int
	}{
		{"draw, dealer noten", OutcomeRyuukyoku{}, 1, 1, [numSeats]int{}},
		{
			"draw, dealer in tenpai",
			OutcomeRyuukyoku{TenpaiPlayers: []Seat{SeatSouth}},
			1, 2,
			[numSeats]int{-1000, 3000, -1000, -1000},
		},
		{
			"dealer wins",
			OutcomeRon{Winner: SeatSouth, Loser: SeatEast, Result: won},
			1, 3,
			[numSeats]int{-1600, 1600, 0, 0},
		},
		{
			"draw, only a non-dealer in tenpai",
			OutcomeRyuukyoku{TenpaiPlayers: []Seat{SeatEast}},
			2, 4,
			[numSeats]int{3000, -1000, -1000, -1000},
		},
		{
			"non-dealer wins",
			OutcomeRon{Winner: SeatEast, Loser: SeatNorth, Result: won},
			3, 0,
			[numSeats]int{2200, 0, 0, -2200},
		},
	} {
		tr, err := m.AdvanceFromOutcome(step.outcome)
		if err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if m.HandIndex() != step.wantHand || m.Honba() != step.wantHonba {
			t.Errorf("%s: hand %d honba %d, want hand %d honba %d",
				step.name, m.HandIndex(), m.Honba(), step.wantHand, step.wantHonba)
		}
		if tr.Deltas != step.wantDeltas {
			t.Errorf("%s: deltas %v, want %v", step.name, tr.Deltas, step.wantDeltas)
		}
	}
}

func TestAdvanceFromOutcomeRoundWindTransitions(t *testing.T) {
	m := NewMatch(7)
	// Drive 4 non-renchan hands: each is non-dealer ron from the seat to the dealer's right.
	for i := range 4 {
		dealer := m.Dealer()
		nonDealer := dealer.Next()
		o := OutcomeRon{Winner: nonDealer, Loser: dealer, Result: mockResult(1000, 240)}
		if _, err := m.AdvanceFromOutcome(o); err != nil {
			t.Fatalf("AdvanceFromOutcome iter=%d returned err: %v", i, err)
		}
	}
	if m.HandIndex() != 4 {
		t.Errorf("after 4 rotations HandIndex = %d, want 4", m.HandIndex())
	}
	if m.RoundWind() != tile.SouthWind {
		t.Errorf("after East 4 RoundWind = %d, want SouthWind", m.RoundWind())
	}
	if m.Dealer() != SeatEast {
		t.Errorf("after full rotation Dealer = %d, want SeatEast (full circle)", m.Dealer())
	}
}

func TestMatchEndsOnHanchanCompletion(t *testing.T) {
	for name, o := range map[string]Outcome{
		"non-dealer wins":    OutcomeRon{Winner: SeatEast, Loser: SeatNorth, Result: mockResult(1000, 240)},
		"draw, dealer noten": OutcomeRyuukyoku{},
	} {
		t.Run(name, func(t *testing.T) {
			m := NewMatch(7)
			m.SetTestHandIndex(7) // South 4, North is the dealer
			tr, err := m.AdvanceFromOutcome(o)
			if err != nil {
				t.Fatalf("AdvanceFromOutcome at South 4 returned err: %v", err)
			}
			if !m.IsFinished() {
				t.Fatal("IsFinished after South 4 non-renchan = false, want true")
			}
			if m.FinalOutcome().Reason != "hanchan-complete" {
				t.Errorf("FinalOutcome = %+v, want Reason=hanchan-complete", m.FinalOutcome())
			}
			if tr.MatchOutcome == nil {
				t.Errorf("TransitionResult.MatchOutcome is nil, want populated")
			}
		})
	}
}

func TestEastOnlyMatchEndsAfterEast4(t *testing.T) {
	won := mockResult(1000, 240)
	lost := OutcomeRon{Winner: SeatEast, Loser: SeatNorth, Result: won}
	for name, tc := range map[string]struct {
		hand    int
		outcome Outcome
		want    string // the reason, or empty when East 4 comes next
	}{
		"non-dealer wins East 3":   {2, lost, ""},
		"non-dealer wins East 4":   {3, lost, "east-only-complete"},
		"draw, dealer noten":       {3, OutcomeRyuukyoku{}, "east-only-complete"},
		"dealer wins East 4":       {3, OutcomeTsumo{Winner: SeatNorth, Result: won}, ""},
		"draw, dealer in tenpai":   {3, OutcomeRyuukyoku{TenpaiPlayers: []Seat{SeatNorth}}, ""},
		"a seat below 0 in East 2": {1, OutcomeTsumo{Winner: SeatWest, Result: mockResult(48000, 8000)}, "tobi"},
		"a seat below 0 in East 4": {3, OutcomeTsumo{Winner: SeatWest, Result: mockResult(48000, 8000)}, "tobi"},
	} {
		t.Run(name, func(t *testing.T) {
			m := NewMatchWithOptions(7, MatchOptions{EastOnly: true})
			m.SetTestHandIndex(tc.hand)
			m.SetTestScore(SeatEast, 5000)
			if _, err := m.AdvanceFromOutcome(tc.outcome); err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if m.IsFinished() || m.HandIndex() != 3 {
					t.Fatalf(
						"finished = %v in hand %d, want East 4 next",
						m.IsFinished(),
						m.HandIndex(),
					)
				}
				// East 4 is the last hand, also after a repeat.
				if _, err := m.AdvanceFromOutcome(lost); err != nil {
					t.Fatal(err)
				}
				tc.want = "east-only-complete"
			}
			if o := m.FinalOutcome(); o == nil || o.Reason != tc.want {
				t.Errorf("FinalOutcome = %+v, want Reason=%s", o, tc.want)
			}
		})
	}
}

func TestMatchEndsOnTobi(t *testing.T) {
	m := NewMatch(7)
	m.SetTestScore(SeatNorth, 1500)
	// Plant a haneman dealer ron from East against North.
	// Base = 3000, total = roundUp100(3000*6) = 18000. Plus honba=0. North pays 18000, lands at -16500.
	o := OutcomeRon{Winner: SeatEast, Loser: SeatNorth, Result: mockResult(18000, 3000)}

	_, err := m.AdvanceFromOutcome(o)
	if err != nil {
		t.Fatalf("AdvanceFromOutcome returned err: %v", err)
	}
	if !m.IsFinished() {
		t.Errorf("IsFinished after tobi = false, want true")
	}
	if m.FinalOutcome().Reason != "tobi" {
		t.Errorf("FinalOutcome.Reason = %q, want tobi", m.FinalOutcome().Reason)
	}
	if m.FinalOutcome().BustSeat != SeatNorth {
		t.Errorf("FinalOutcome.BustSeat = %d, want SeatNorth", m.FinalOutcome().BustSeat)
	}
}

func TestAdvanceFromOutcomeOnFinishedMatchReturnsError(t *testing.T) {
	m := NewMatch(7)
	m.SetTestScore(SeatNorth, 1500)
	o := OutcomeRon{Winner: SeatEast, Loser: SeatNorth, Result: mockResult(18000, 3000)}
	if _, err := m.AdvanceFromOutcome(o); err != nil {
		t.Fatalf("first AdvanceFromOutcome returned err: %v", err)
	}
	if !m.IsFinished() {
		t.Fatalf("precondition: match should be finished after tobi")
	}

	scoresBefore := m.Scores()
	_, err := m.AdvanceFromOutcome(o)
	if !errors.Is(err, ErrMatchAlreadyFinished) {
		t.Errorf("second AdvanceFromOutcome err = %v, want ErrMatchAlreadyFinished", err)
	}
	if m.Scores() != scoresBefore {
		t.Errorf("scores mutated by AdvanceFromOutcome on finished match")
	}
}

func countRedTiles(g *Game) int {
	n := 0
	for _, t := range g.wall.allTiles() {
		if t.Red {
			n++
		}
	}
	return n
}

func TestNewMatchDefaultsToAkadoraOn(t *testing.T) {
	m := NewMatch(7)
	if got := countRedTiles(m.CurrentGame()); got != 3 {
		t.Errorf("NewMatch wall red-tile count = %d, want 3 (one per five-rank suit)", got)
	}
}

func TestNewMatchWithOptionsAkadoraOffPropagatesToEveryHand(t *testing.T) {
	m := NewMatchWithOptions(7, MatchOptions{Akadora: false})
	if got := countRedTiles(m.CurrentGame()); got != 0 {
		t.Errorf("NewMatchWithOptions(akadora-off) hand 0 red count = %d, want 0", got)
	}

	for i := 1; i <= 3; i++ {
		o := OutcomeRon{Winner: SeatSouth, Loser: SeatEast, Result: mockResult(1000, 240)}
		if _, err := m.AdvanceFromOutcome(o); err != nil {
			t.Fatalf("AdvanceFromOutcome iteration %d returned err: %v", i, err)
		}
		if m.IsFinished() {
			t.Fatalf("match ended unexpectedly at iteration %d", i)
		}
		if got := countRedTiles(m.CurrentGame()); got != 0 {
			t.Errorf("hand %d red count = %d, want 0", i, got)
		}
	}
}

func total(m *Match) int {
	sum := 1000 * m.RiichiSticks()
	for _, points := range m.Scores() {
		sum += points
	}
	return sum
}

func TestRiichiDepositIsPaidFromTheMatchScore(t *testing.T) {
	ron := func(winner, loser Seat) Outcome {
		return OutcomeRon{Winner: winner, Loser: loser, Result: mockResult(1000, 240)}
	}
	tests := []struct {
		name    string
		outcome Outcome
		want    [numSeats]int
		deltas  [4]int
		sticks  int
	}{
		{
			"another seat wins the stick", ron(SeatWest, SeatNorth),
			[numSeats]int{25000, 24000, 27000, 24000},
			[4]int{0, -1000, 2000, -1000},
			0,
		},
		{
			"the declarer wins it back", ron(SeatSouth, SeatNorth),
			[numSeats]int{25000, 26000, 25000, 24000},
			[4]int{0, 1000, 0, -1000},
			0,
		},
		{
			"ryuukyoku leaves it on the table",
			OutcomeRyuukyoku{},
			[numSeats]int{25000, 24000, 25000, 25000},
			[4]int{0, -1000, 0, 0},
			1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMatch(42)
			g := m.CurrentGame()
			g.testSetHand(SeatSouth, append(tenpaiHandReady(), tile.Tile{ID: tile.EastWind}))
			g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			mustStep(t, g, InputDiscard{Index: 13, Riichi: true})
			if got := total(m); got != 100000 {
				t.Errorf("points on the table after the deposit = %d, want 100000", got)
			}

			tr, err := m.AdvanceFromOutcome(tc.outcome)
			if err != nil {
				t.Fatalf("AdvanceFromOutcome: %v", err)
			}
			if m.Scores() != tc.want || tr.Deltas != tc.deltas || m.RiichiSticks() != tc.sticks {
				t.Errorf(
					"scores %v deltas %v sticks %d, want %v %v %d",
					m.Scores(), tr.Deltas, m.RiichiSticks(), tc.want, tc.deltas, tc.sticks,
				)
			}
			if got := total(m); got != 100000 {
				t.Errorf("points on the table = %d, want 100000", got)
			}
		})
	}
}

func TestScoresCarryIntoTheNextHand(t *testing.T) {
	m := NewMatch(42)
	m.SetTestScore(SeatNorth, 1500)
	if _, err := m.AdvanceFromOutcome(OutcomeRon{
		Winner: SeatWest, Loser: SeatNorth, Result: mockResult(1000, 240),
	}); err != nil {
		t.Fatalf("AdvanceFromOutcome: %v", err)
	}
	if got := m.CurrentGame().Score(SeatNorth); got != 500 {
		t.Errorf("North starts the next hand with %d points, want 500", got)
	}
}

func TestRenchanDealsANewWall(t *testing.T) {
	deals := func() (first, second string) {
		m := NewMatch(42)
		first = fmt.Sprint(m.CurrentGame().wall.tiles)
		if _, err := m.AdvanceFromOutcome(OutcomeRyuukyoku{
			TenpaiPlayers: []Seat{SeatEast},
		}); err != nil {
			t.Fatalf("AdvanceFromOutcome: %v", err)
		}
		g := m.CurrentGame()
		if m.HandIndex() != 0 || m.Honba() != 1 {
			t.Fatalf("hand %d honba %d, want a renchan", m.HandIndex(), m.Honba())
		}
		return first, fmt.Sprint(g.wall.tiles)
	}
	first, second := deals()
	if first == second {
		t.Error("the repeated hand has the same wall")
	}
	if _, again := deals(); second != again {
		t.Errorf("the same match seed gave two different second hands")
	}
}

func TestResumeMatchDealsTheSameHand(t *testing.T) {
	m := NewMatchWithOptions(42, MatchOptions{Akadora: true})
	for hand := range 7 {
		start := m.HandStart()
		resumed, err := ResumeMatch(start)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(resumed, m) { // also the wall and its random generator
			t.Fatalf("hand %d: %+v leads to another hand", hand, start)
		}
		if start.HandIndex != m.HandIndex() {
			t.Errorf("hand index = %d, want %d", start.HandIndex, m.HandIndex())
		}

		var draw OutcomeRyuukyoku
		if hand == 0 {
			g := m.CurrentGame()
			g.testSetHand(SeatSouth, append(tenpaiHandReady(), tile.Tile{ID: tile.EastWind}))
			g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			mustStep(t, g, InputDiscard{Index: 13, Riichi: true})
			if got := m.HandStart(); got != start {
				t.Errorf("a riichi changed the start of the hand from %+v to %+v", start, got)
			}
			draw.TenpaiPlayers = []Seat{SeatEast} // the dealer repeats
		}
		if _, err := m.AdvanceFromOutcome(draw); err != nil {
			t.Fatal(err)
		}
	}
	start := m.HandStart()
	if start.HandIndex != 6 || start.Honba != 7 || start.RiichiSticks != 1 {
		t.Errorf("the match went to %+v, want South 3 with 7 honba and a riichi stick", start)
	}
}

func TestResumeMatchRefusesImpossibleHands(t *testing.T) {
	for name, change := range map[string]func(*HandStart){
		"negative hand index":        func(h *HandStart) { h.HandIndex = -1 },
		"hand after South 4":         func(h *HandStart) { h.HandIndex = 8 },
		"South in an East-only game": func(h *HandStart) { h.Options.EastOnly = true },
		"fewer hands than the index": func(h *HandStart) { h.HandsPlayed = 4 },
		"far too many hands":         func(h *HandStart) { h.HandsPlayed = maxHandsPlayed + 1 },
		"negative honba":             func(h *HandStart) { h.Honba = -1 },
		"more honba than hands":      func(h *HandStart) { h.Honba = 10 },
		"no points":                  func(h *HandStart) { h.Scores = [numSeats]int{} },
		"too many points":            func(h *HandStart) { h.Scores[0] += 100 },
		"a seat below 0":             func(h *HandStart) { h.Scores = [numSeats]int{-100, 33000, 33000, 33100} },
		"not a multiple of 100":      func(h *HandStart) { h.Scores[0]++; h.Scores[1]-- },
		"negative sticks":            func(h *HandStart) { h.RiichiSticks = -1; h.Scores[0] += 2000 },
		"sticks that overflow":       func(h *HandStart) { h.RiichiSticks += 1 << (bits.UintSize - 3) },
		"points that overflow": func(h *HandStart) {
			const quarter = 1 << (bits.UintSize - 2)
			h.Scores = [numSeats]int{quarter, quarter, quarter, quarter + 99000}
		},
	} {
		start := HandStart{
			HandsPlayed: 9, HandIndex: 5, Honba: 2, RiichiSticks: 1,
			Scores: [numSeats]int{25000, 25000, 25000, 24000},
		}
		if _, err := ResumeMatch(start); err != nil {
			t.Fatal(err)
		}
		change(&start)
		if _, err := ResumeMatch(start); err == nil {
			t.Errorf("%s: no error for %+v", name, start)
		}
	}
}

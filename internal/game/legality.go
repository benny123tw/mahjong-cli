package game

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// This file answers "may this seat do that now?". Step enforces these answers,
// and the TUI and the bots ask the same methods, so what is offered to a
// player and what the engine accepts cannot drift apart.

// SeatHand returns the seat's hand the way the rules packages read it: the
// concealed tiles in engine order, then three tiles for each declared meld.
func (g *Game) SeatHand(s Seat) hand.Hand {
	h := hand.Hand{Concealed: g.Hand(s), Open: g.IsHandOpen(s)}
	for _, m := range g.melds[s] {
		h.CalledMelds = append(h.CalledMelds, m.called())
		tiles := slices.Clone(m.Tiles)
		if len(tiles) == 4 {
			// Leave out a plain tile, so that a red five still counts as dora.
			plain := slices.IndexFunc(tiles, func(t tile.Tile) bool { return !t.Red })
			tiles = slices.Delete(tiles, plain, plain+1)
		}
		h.Concealed = append(h.Concealed, tiles...)
	}
	return h
}

// called converts the meld to the view of the hand package.
func (m Meld) called() hand.CalledMeld {
	kind := hand.CalledPon
	switch m.Kind {
	case MeldPon:
	case MeldChi:
		kind = hand.CalledChi
	case MeldKan:
		switch m.KanKind {
		case KanAnkan:
			kind = hand.CalledAnkan
		case KanShouminkan:
			kind = hand.CalledShouminkan
		case KanNone, KanMinkan:
			kind = hand.CalledMinkan
		}
	}
	lowest := slices.MinFunc(m.Tiles, func(a, b tile.Tile) int { return cmp.Compare(a.ID, b.ID) })
	return hand.CalledMeld{Kind: kind, BaseID: lowest.ID}
}

// IsHandOpen reports whether the seat has called a meld. An ankan does not
// open the hand.
func (g *Game) IsHandOpen(s Seat) bool {
	return g.testOpen[s] || slices.ContainsFunc(g.melds[s], func(m Meld) bool {
		return m.KanKind != KanAnkan
	})
}

// CheckTsumo returns nil when the seat can win on the tile it just drew.
func (g *Game) CheckTsumo(s Seat) error {
	_, err := g.tsumoWin(s)
	return err
}

func (g *Game) tsumoWin(s Seat) (OutcomeTsumo, error) {
	st, ok := g.state.(StateAwaitingDiscard)
	if !ok || st.Player != s || st.AfterCall {
		return OutcomeTsumo{}, ErrInvalidInputForState
	}
	h := g.SeatHand(s)
	h.IsTsumo = true
	h.Winning = g.hands[s][len(g.hands[s])-1]
	result := calc.Analyze(h, g.contextForWin(s, true))
	if result == nil {
		return OutcomeTsumo{}, whyNoWin(h)
	}
	return OutcomeTsumo{Winner: s, Tile: h.Winning, Hand: h, Result: result}, nil
}

// CheckRon returns nil when the seat can ron the tile that is open for claims:
// the last discard, or the tile that is being added to a shouminkan. It returns
// ErrFuritenRon only for a hand that would win if it were not furiten.
func (g *Game) CheckRon(s Seat) error {
	_, err := g.ronWin(s)
	return err
}

func (g *Game) ronWin(s Seat) (OutcomeRon, error) {
	t, from, ok := g.claimableTile()
	if !ok || s == from {
		return OutcomeRon{}, ErrInvalidInputForState
	}
	h := g.SeatHand(s)
	h.Concealed = append(h.Concealed, t)
	h.Winning = t
	result := calc.Analyze(h, g.contextForWin(s, false))
	if result == nil {
		return OutcomeRon{}, whyNoWin(h)
	}
	if g.IsFuriten(s) {
		return OutcomeRon{}, ErrFuritenRon
	}
	_, chankan := g.state.(StateAwaitingChankan)
	return OutcomeRon{
		Winner: s, Loser: from, Tile: t, Hand: h, Result: result, Chankan: chankan,
	}, nil
}

// whyNoWin explains why a hand has no scoring result.
func whyNoWin(h hand.Hand) error {
	if hand.IsWinning(h) {
		return ErrYakulessWin
	}
	return ErrNotWinning
}

// claimableTile returns the tile that other seats can ron and its owner.
func (g *Game) claimableTile() (t tile.Tile, from Seat, ok bool) {
	switch st := g.state.(type) {
	case StateAwaitingClaims:
		return st.Discard, st.Discarder, true
	case StateAwaitingChankan:
		return st.UpgradeTile, st.Declarer, true
	}
	return tile.Tile{}, 0, false
}

// ClaimOptions lists what a seat may do with the tile that is open for claims.
type ClaimOptions struct {
	Ron bool
	Kan bool
	Pon bool
	Chi [][2]uint8 // the pairs of concealed tiles that complete a sequence
}

// Any reports whether the seat has a decision to make.
func (o ClaimOptions) Any() bool { return o.Ron || o.Kan || o.Pon || len(o.Chi) > 0 }

// allows reports whether the options include the given claim.
func (o ClaimOptions) allows(c Claim) bool {
	switch c.Kind {
	case ClaimRon:
		return o.Ron
	case ClaimKan:
		return o.Kan
	case ClaimPon:
		return o.Pon
	case ClaimChi:
		return slices.Contains(o.Chi, c.ChiTiles)
	case ClaimPass:
		return true
	}
	return false
}

// LegalClaims returns the claims that the seat may submit now. A seat in riichi
// may only ron, and so may every seat on the last discard of the round.
func (g *Game) LegalClaims(s Seat) ClaimOptions {
	opts := ClaimOptions{Ron: g.CheckRon(s) == nil}
	st, ok := g.state.(StateAwaitingClaims)
	if !ok || s == st.Discarder || g.riichiDeclared[s] || g.wall.LiveRemaining() == 0 {
		return opts
	}
	opts.Kan = CanKan(g.hands[s], st.Discard) && g.wall.KanAvailable()
	opts.Pon = CanPon(g.hands[s], st.Discard)
	opts.Chi = CanChi(g.hands[s], st.Discard, st.Discarder, s)
	return opts
}

// SelfKans returns the kans that the seat may declare on its own turn: ankans
// first, then shouminkans, each in tile order.
func (g *Game) SelfKans(s Seat) []Input {
	st, ok := g.state.(StateAwaitingDiscard)
	if !ok || st.Player != s || st.AfterCall || g.riichiDeclared[s] || !g.wall.KanAvailable() {
		return nil
	}
	counts := hand.Hand{Concealed: g.hands[s]}.Counts()
	var ankans, shouminkans []Input
	for id, n := range counts {
		id := uint8(id)
		if n == 4 {
			ankans = append(ankans, InputDeclareAnkan{TileID: id})
		}
		if n > 0 && g.ponIndex(s, id) >= 0 {
			shouminkans = append(shouminkans, InputDeclareShouminkan{TileID: id})
		}
	}
	return append(ankans, shouminkans...)
}

// ponIndex returns the index of the seat's pon of tile `id`, or -1.
func (g *Game) ponIndex(s Seat, id uint8) int {
	return slices.IndexFunc(g.melds[s], func(m Meld) bool {
		return m.Kind == MeldPon && m.Tiles[0].ID == id
	})
}

// validateRiichi reports why the seat cannot declare riichi by discarding the
// tile at `index`. Every error wraps ErrIllegalRiichi.
func (g *Game) validateRiichi(s Seat, index int) error {
	h := g.SeatHand(s)
	h.Concealed = slices.Delete(h.Concealed, index, index+1)
	switch {
	case g.riichiDeclared[s]:
		return fmt.Errorf("%w: already declared", ErrIllegalRiichi)
	case h.Open:
		return fmt.Errorf("%w: hand is open", ErrIllegalRiichi)
	case g.wall.LiveRemaining() < 4:
		return fmt.Errorf("%w: wall has <4 tiles", ErrIllegalRiichi)
	case !h.IsTenpai():
		return fmt.Errorf("%w: hand not tenpai", ErrIllegalRiichi)
	case g.scores[s] < 1000:
		return fmt.Errorf("%w: insufficient funds", ErrIllegalRiichi)
	}
	return nil
}

// CanRiichi reports whether the seat can declare riichi with some discard.
func (g *Game) CanRiichi(s Seat) bool {
	st, ok := g.state.(StateAwaitingDiscard)
	if !ok || st.Player != s {
		return false
	}
	for i := range g.hands[s] {
		if g.validateRiichi(s, i) == nil {
			return true
		}
	}
	return false
}

// tenpaiSeats returns the seats in tenpai, for the noten payment at ryuukyoku.
func (g *Game) tenpaiSeats() []Seat {
	var out []Seat
	for s := range Seat(numSeats) {
		if g.SeatHand(s).IsTenpai() {
			out = append(out, s)
		}
	}
	return out
}

// Discarded returns every tile that the seat has discarded, including the ones
// that another seat called out of its pond.
func (g *Game) Discarded(s Seat) []tile.Tile {
	return slices.Concat(g.discards[s], g.calledAway[s])
}

// IsFuriten reports whether the seat may not ron: it discarded one of its own
// waits, or it passed on a winning tile. The latter lasts until the seat's next
// draw, or for the rest of the round after riichi. False when not in tenpai.
// Between draw and discard, the answer is for the hand without the drawn tile.
func (g *Game) IsFuriten(s Seat) bool {
	h := g.SeatHand(s)
	if len(h.Concealed) == 14 {
		drawn := len(g.hands[s]) - 1
		h.Concealed = slices.Delete(h.Concealed, drawn, drawn+1)
	}
	if len(h.Concealed) != 13 {
		return false
	}
	if g.tempFuriten[s] {
		return true
	}
	waits := hand.Machi(h)
	return slices.ContainsFunc(g.Discarded(s), func(t tile.Tile) bool {
		return slices.Contains(waits, t.ID)
	})
}

// missedWins returns the seats whose hand has a winning shape on the claimable
// tile. They become furiten when the window closes without a ron. The rule
// looks at the shape only, so a hand without yaku counts too.
func (g *Game) missedWins() []Seat {
	t, from, _ := g.claimableTile()
	var out []Seat
	for s := range Seat(numSeats) {
		h := g.SeatHand(s)
		h.Concealed = append(h.Concealed, t)
		if s != from && hand.IsWinning(h) {
			out = append(out, s)
		}
	}
	return out
}

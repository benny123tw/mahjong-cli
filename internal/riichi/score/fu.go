// Package score computes fu and final points for a winning hand. Fu depends
// on the chosen decomposition, so callers pass a single Decomposition along
// with the Hand and Context — the calc orchestrator is responsible for
// enumerating decompositions and picking the highest-scoring one.
package score

import (
	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

type Context struct {
	SeatWind  uint8
	RoundWind uint8
	IsPinfu   bool
}

// Fu returns fu for a winning decomposition. Chiitoitsu is flat 25.
// Kokushi (yakuman) returns 0 since fu is unused at yakuman tier.
// Pinfu is flat 20 by tsumo and flat 30 by ron, whatever other waits the
// winning tile could be read as. All other standard hands round up to the
// nearest 10.
func Fu(d hand.Decomposition, h hand.Hand, ctx Context) int {
	if d.Form == hand.FormChiitoitsu {
		return 25
	}
	if d.Form == hand.FormKokushi {
		return 0
	}
	if ctx.IsPinfu {
		if h.IsTsumo {
			return 20
		}
		return 30
	}

	fu := 20
	switch {
	case h.IsTsumo:
		fu += 2
	case !h.Open:
		fu += 10
	}

	for _, m := range d.Sets() {
		if m.Kind == hand.MeldTriplet {
			fu += tripletFu(m, d, h)
		}
	}

	if isYakuhaiTile(d.Pair().Base, ctx) {
		fu += 2
	}

	fu += waitShapeFu(d, h.Winning)

	if h.Open && fu == 20 {
		fu += 2
	}

	if fu%10 != 0 {
		fu = ((fu / 10) + 1) * 10
	}
	return fu
}

// tripletFu is 2 for an open triplet of simples. Terminals and honors double
// it, concealment doubles it, and a kan quadruples it.
func tripletFu(m hand.Meld, d hand.Decomposition, h hand.Hand) int {
	fu := 2
	if hand.IsYaochuhai(m.Base) {
		fu *= 2
	}
	if d.TripletConcealed(m, h) {
		fu *= 2
	}
	if m.Declared && h.IsKan(m.Base) {
		fu *= 4
	}
	return fu
}

func waitShapeFu(d hand.Decomposition, winning tile.Tile) int {
	bestFu := -1
	consider := func(v int) {
		if bestFu < 0 || v > bestFu {
			bestFu = v
		}
	}

	for _, m := range d.Sets() {
		if m.Kind != hand.MeldSequence || m.Declared {
			continue
		}
		if !m.Contains(winning.ID) {
			continue
		}
		baseRank := (tile.Tile{ID: m.Base}).Rank()
		pos := winning.ID - m.Base
		switch pos {
		case 0:
			if baseRank == 7 {
				consider(2)
			} else {
				consider(0)
			}
		case 1:
			consider(2)
		case 2:
			if baseRank == 1 {
				consider(2)
			} else {
				consider(0)
			}
		}
	}

	if d.Pair().Base == winning.ID {
		consider(2)
	}

	if bestFu < 0 {
		return 0
	}
	return bestFu
}

func isYakuhaiTile(id uint8, ctx Context) bool {
	t := tile.Tile{ID: id}
	if t.IsDragon() {
		return true
	}
	if t.IsWind() && (id == ctx.SeatWind || id == ctx.RoundWind) {
		return true
	}
	return false
}

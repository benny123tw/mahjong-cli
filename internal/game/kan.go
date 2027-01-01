package game

import (
	"slices"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// The functions in this file apply kans that SelfKans or LegalClaims allowed.

func (g *Game) declareAnkan(seat Seat, id uint8) {
	tiles := g.take(seat, id, id, id, id)
	g.melds[seat] = append(g.melds[seat], Meld{Kind: MeldKan, KanKind: KanAnkan, Tiles: tiles})
	g.interrupt()
	g.logf("ankan %s %s", seatName(seat), tile.Tile{ID: id})
	g.record(Move{Kind: MoveAnkan, Seat: seat, Tile: tiles[0]})
	g.afterKan(seat)
}

// declareShouminkan opens the chankan window. The pon becomes a kan in
// completeShouminkan, when nobody wins on the added tile.
func (g *Game) declareShouminkan(seat Seat, id uint8) {
	added := g.hands[seat][slices.IndexFunc(g.hands[seat], hasID(id))]
	g.state = StateAwaitingChankan{UpgradeTile: added, Declarer: seat}
	g.logf("shouminkan-pending %s %s", seatName(seat), added)
	g.record(Move{Kind: MoveShouminkan, Seat: seat, Tile: added})
}

func (g *Game) completeShouminkan(seat Seat, id uint8) {
	m := &g.melds[seat][g.ponIndex(seat, id)]
	m.Kind = MeldKan
	m.KanKind = KanShouminkan
	m.Tiles = append(m.Tiles, g.take(seat, id)...)
	g.interrupt()
	g.logf("shouminkan %s %s", seatName(seat), tile.Tile{ID: id})
	g.afterKan(seat)
}

// afterKan draws the replacement tile, reveals one more dora indicator, and
// leaves the seat to discard.
func (g *Game) afterKan(seat Seat) {
	t, _ := g.wall.RinshanDraw()
	g.receive(seat, t)
	g.lastDrawWasRinshan[seat] = true
	g.doraIndicators = append(g.doraIndicators, g.wall.RevealKanDora())
	g.state = StateAwaitingDiscard{Player: seat}
	g.logf("rinshan %s %s", seatName(seat), t)
}

package game

import (
	"slices"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// MoveKind is what a seat did.
type MoveKind int

const (
	MoveDiscard MoveKind = iota
	MoveRiichi           // a discard that declares riichi
	MoveChi
	MovePon
	MoveMinkan
	MoveAnkan
	MoveShouminkan
)

// Move is one thing that all players saw a seat do.
type Move struct {
	Kind MoveKind
	Seat Seat
	Tile tile.Tile // the discard, the called tile, or the tile that a kan adds
	From Seat      // the seat of a called tile, and only set for one
}

// Moves returns the discards, the calls, and the kans of this hand, oldest first. Unlike
// EventLog, it has no hidden tiles, so a screen can show it to a player.
func (g *Game) Moves() []Move { return slices.Clone(g.moves) }

func (g *Game) record(m Move) { g.moves = append(g.moves, m) }

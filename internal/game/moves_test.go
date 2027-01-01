package game

import (
	"slices"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// TestMovesOfAHand checks what a screen can show of a hand, for each kind of a move.
func TestMovesOfAHand(t *testing.T) {
	five := tile.New(tile.P5)
	red := tile.NewRed(tile.P5)
	pass := InputResolveClaims{}
	claim := func(s Seat, c Claim) InputResolveClaims {
		return InputResolveClaims{Claims: map[Seat]Claim{s: c}}
	}
	pon := Meld{Kind: MeldPon, Tiles: []tile.Tile{five, five, five}, From: SeatNorth}

	for name, tc := range map[string]struct {
		hand  string // of East, which has the turn
		south string
		meld  *Meld // of East
		steps []Input
		want  []Move
	}{
		"discard": {
			hand:  "123789m123789s5p4z",
			steps: []Input{InputDiscard{Index: 12}, pass},
			want:  []Move{{Kind: MoveDiscard, Seat: SeatEast, Tile: five}},
		},
		"riichi": {
			hand:  "123789m123789s5p4z",
			steps: []Input{InputDiscard{Index: 13, Riichi: true}, pass},
			want:  []Move{{Kind: MoveRiichi, Seat: SeatEast, Tile: tile.New(tile.NorthWind)}},
		},
		"chi": {
			hand:  "123789m123789s5p4z",
			south: "46p123789m12345z",
			steps: []Input{
				InputDiscard{Index: 12},
				claim(SeatSouth, Claim{Kind: ClaimChi, ChiTiles: [2]uint8{tile.P4, tile.P6}}),
			},
			want: []Move{
				{Kind: MoveDiscard, Seat: SeatEast, Tile: five},
				{Kind: MoveChi, Seat: SeatSouth, Tile: five, From: SeatEast},
			},
		},
		"pon": {
			hand:  "123789m123789s5p4z",
			south: "55p123789m12345z",
			steps: []Input{InputDiscard{Index: 12}, claim(SeatSouth, Claim{Kind: ClaimPon})},
			want: []Move{
				{Kind: MoveDiscard, Seat: SeatEast, Tile: five},
				{Kind: MovePon, Seat: SeatSouth, Tile: five, From: SeatEast},
			},
		},
		"minkan": {
			hand:  "123789m123789s5p4z",
			south: "555p123789m1234z",
			steps: []Input{InputDiscard{Index: 12}, claim(SeatSouth, Claim{Kind: ClaimKan})},
			want: []Move{
				{Kind: MoveDiscard, Seat: SeatEast, Tile: five},
				{Kind: MoveMinkan, Seat: SeatSouth, Tile: five, From: SeatEast},
			},
		},
		"ankan": {
			hand:  "123789m1237s5555p",
			steps: []Input{InputDeclareAnkan{TileID: tile.P5}},
			want:  []Move{{Kind: MoveAnkan, Seat: SeatEast, Tile: five}},
		},
		"shouminkan": {
			hand:  "123789m1237s0p",
			meld:  &pon,
			steps: []Input{InputDeclareShouminkan{TileID: tile.P5}, pass},
			want:  []Move{{Kind: MoveShouminkan, Seat: SeatEast, Tile: red}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := New(7)
			g.testSetHand(SeatEast, parseTiles(t, tc.hand))
			if tc.south != "" {
				g.testSetHand(SeatSouth, parseTiles(t, tc.south))
			}
			if tc.meld != nil {
				g.SetTestMeld(SeatEast, *tc.meld)
			}
			g.testSetState(StateAwaitingDiscard{Player: SeatEast})
			for _, in := range tc.steps {
				if _, err := g.Step(in); err != nil {
					t.Fatalf("%T: %v", in, err)
				}
			}
			if got := g.Moves(); !slices.Equal(got, tc.want) {
				t.Errorf("the moves are %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestMovesCannotBeChanged checks that a caller gets its own list.
func TestMovesCannotBeChanged(t *testing.T) {
	g := New(7)
	g.testSetState(StateAwaitingDiscard{Player: SeatEast})
	if _, err := g.Step(InputDiscard{}); err != nil {
		t.Fatal(err)
	}
	want := g.Moves()[0]
	g.Moves()[0].Seat = SeatNorth
	if got := g.Moves()[0]; got != want {
		t.Errorf("the move is now %+v, want %+v", got, want)
	}
}

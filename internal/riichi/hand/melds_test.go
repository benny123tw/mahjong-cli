package hand

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func mustTiles(t *testing.T, codes string) []tile.Tile {
	t.Helper()
	out := make([]tile.Tile, 0, len(codes)/2)
	for i := 0; i < len(codes); i += 2 {
		tt, err := tile.ParseOne(codes[i : i+2])
		if err != nil {
			t.Fatalf("parse %q: %v", codes, err)
		}
		out = append(out, tt)
	}
	return out
}

func TestShantenIsZeroWhenHandHasMoreThanFourBlocks(t *testing.T) {
	cases := []struct {
		hand  string
		machi []uint8
	}{
		{"5m7m8m8m8m8m9m2p3p4p6p7p8p", []uint8{tile.M5}},
		{"1m2m2m3m3m3m4m4m5m5p7p8p9p", []uint8{tile.P5}},
	}
	for _, c := range cases {
		h := Hand{Concealed: mustTiles(t, c.hand)}
		if got := Machi(h); !slices.Equal(got, c.machi) {
			t.Errorf("Machi(%s) = %v, want %v", c.hand, got, c.machi)
		}
		if got := Shanten(h); got != 0 {
			t.Errorf("Shanten(%s) = %d, want 0", c.hand, got)
		}
	}
}

// randomHand deals 13 tiles from a full wall. Half of the hands come from only
// 16 kinds of tiles, because dense hands have many overlapping blocks.
func randomHand(r *rand.Rand) Hand {
	var wall []tile.Tile
	dense := r.IntN(2) == 0
	for id := range uint8(tile.TileCount) {
		if dense && id >= tile.P5 && id < tile.Haku {
			continue
		}
		for range 4 {
			wall = append(wall, tile.Tile{ID: id})
		}
	}
	r.Shuffle(len(wall), func(i, j int) { wall[i], wall[j] = wall[j], wall[i] })
	return Hand{Concealed: slices.Clone(wall[:13])}
}

// TestShantenIsExactDistanceToTenpai checks the definition of shanten: it is
// zero exactly for hands that wait on a tile, and one tile exchange can lower
// it by one but never by more.
func TestShantenIsExactDistanceToTenpai(t *testing.T) {
	for seed := range uint64(4) {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(1, seed))
			for range 30 {
				checkShanten(t, randomHand(r))
			}
		})
	}
}

func checkShanten(t *testing.T, h Hand) {
	t.Helper()
	s := Shanten(h)
	if waits := len(Machi(h)) > 0; waits != (s == 0) {
		t.Fatalf("hand %v: shanten %d, machi %v", h.Sorted(), s, Machi(h))
	}
	if s == 0 {
		return
	}
	best := s
	counts := h.Counts()
	for i, discard := range h.Concealed {
		if slices.Index(h.Concealed, discard) < i {
			continue
		}
		for id := range uint8(tile.TileCount) {
			if counts[id] == 4 || id == discard.ID {
				continue
			}
			swapped := slices.Clone(h.Concealed)
			swapped[i] = tile.Tile{ID: id}
			best = min(best, Shanten(Hand{Concealed: swapped}))
		}
	}
	if best != s-1 {
		t.Fatalf("hand %v: shanten %d, best neighbor %d", h.Sorted(), s, best)
	}
}

func TestCalledMeldsAreNotRearranged(t *testing.T) {
	// Pon of 2m, and 1m1m 3m4m + 567p + 789s concealed. The hand waits on 2m
	// and 5m. With 1m, the tiles split as 111m 22m 234m only if the called
	// 2m2m2m is broken up.
	h := Hand{
		Concealed:   mustTiles(t, "1m1m3m4m5p6p7p7s8s9s2m2m2m"),
		Open:        true,
		CalledMelds: []CalledMeld{{Kind: CalledPon, BaseID: tile.M2}},
	}
	if got, want := Machi(h), []uint8{tile.M2, tile.M5}; !slices.Equal(got, want) {
		t.Errorf("Machi = %v, want %v", got, want)
	}
	if got := Shanten(h); got != 0 {
		t.Errorf("Shanten = %d, want 0", got)
	}

	h.Concealed = append(h.Concealed, tile.Tile{ID: tile.M1})
	if IsWinning(h) {
		t.Errorf("1m completes the hand only by breaking the pon: %+v", Decompose(h))
	}
	h.Concealed[13] = tile.Tile{ID: tile.M5}
	if !IsWinning(h) {
		t.Error("5m must complete the hand")
	}
}

func TestShantenOfOpenHand(t *testing.T) {
	called := []CalledMeld{
		{Kind: CalledChi, BaseID: tile.M1},
		{Kind: CalledPon, BaseID: tile.Haku},
		{Kind: CalledPon, BaseID: tile.P9},
		{Kind: CalledAnkan, BaseID: tile.S1},
	}
	melds := "1m2m3m5z5z5z9p9p9p1s1s1s"
	if got := Shanten(
		Hand{Concealed: mustTiles(t, "7m"+melds), Open: true, CalledMelds: called},
	); got != 0 {
		t.Errorf("four melds and a single tile: shanten = %d, want 0", got)
	}
	threeMelds := "1m2m3m5z5z5z9p9p9p"
	if got := Shanten(
		Hand{Concealed: mustTiles(t, "2s5s8s4z"+threeMelds), Open: true, CalledMelds: called[:3]},
	); got != 2 {
		t.Errorf("three melds and four isolated tiles: shanten = %d, want 2", got)
	}
}

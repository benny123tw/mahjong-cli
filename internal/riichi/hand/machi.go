package hand

import "github.com/benny123tw/mahjong-cli/internal/riichi/tile"

// Machi returns the sorted tile IDs that complete a 13-tile hand into any
// valid agari shape. Returns nil for hands of incorrect size. A tile that the
// player already holds four times is not a wait.
func Machi(h Hand) []uint8 {
	if len(h.Concealed) != 13 {
		return nil
	}
	var winners []uint8
	counts := h.Held()
	for id := range uint8(tile.TileCount) {
		if counts[id] >= 4 {
			continue
		}
		test := append([]tile.Tile(nil), h.Concealed...)
		test = append(test, tile.Tile{ID: id})
		if IsWinning(Hand{Concealed: test, CalledMelds: h.CalledMelds}) {
			winners = append(winners, id)
		}
	}
	return winners
}

// IsTenpai reports whether a 13-tile hand is one tile away from winning. A hand
// that waits only on tiles of which it holds all four copies is not tenpai,
// although its shanten is 0.
func (h Hand) IsTenpai() bool {
	return len(Machi(h)) > 0
}

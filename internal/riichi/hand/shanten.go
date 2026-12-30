package hand

import (
	"math"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

// Shanten returns the number of tile exchanges needed to reach tenpai for a
// 13-tile hand. For a 14-tile winning hand it returns -1; for a 13-tile
// tenpai hand it returns 0; otherwise it returns the minimum across the
// three agari forms (standard, chiitoitsu, kokushi).
func Shanten(h Hand) int {
	counts, declared := h.split()
	switch len(h.Concealed) {
	case 13:
		return shanten13(counts, len(declared))
	case 14:
		if IsWinning(h) {
			return -1
		}
		best := math.MaxInt
		for id := range counts {
			if counts[id] == 0 {
				continue
			}
			counts[id]--
			best = min(best, shanten13(counts, len(declared)))
			counts[id]++
		}
		return best
	}
	return -2
}

func shanten13(counts [tile.TileCount]int, declared int) int {
	best := shantenStandard(counts, 4-declared)
	if declared == 0 {
		best = min(best, shantenChiitoitsu(counts), shantenKokushi(counts))
	}
	return best
}

// shantenStandard returns the distance to `need` sets plus a pair.
func shantenStandard(counts [tile.TileCount]int, need int) int {
	best := 2*need - blockValue(&counts, 0, need)
	for id := range uint8(tile.TileCount) {
		if counts[id] >= 2 {
			counts[id] -= 2
			best = min(best, 2*need-1-blockValue(&counts, 0, need))
			counts[id] += 2
		}
	}
	return best
}

// blocks lists the ways to use a tile together with equal or higher tiles, as
// offsets from its ID. A set is worth 2 and a partial set is worth 1.
var blocks = []struct {
	value   int
	offsets []uint8
}{
	{2, []uint8{0, 0, 0}},
	{2, []uint8{0, 1, 2}},
	{1, []uint8{0, 0}},
	{1, []uint8{0, 1}},
	{1, []uint8{0, 2}},
}

// blockValue returns the best value of at most `need` disjoint blocks taken
// from counts. The limit has to apply during the search: a hand can hold more
// than four blocks, and dropping the extra ones afterwards can throw away the
// reading that has the most complete sets.
//
// The search changes counts and restores them before it returns.
func blockValue(counts *[tile.TileCount]int, id uint8, need int) int {
	for id < tile.TileCount && counts[id] == 0 {
		id++
	}
	if need == 0 || id == tile.TileCount {
		return 0
	}
	best := 0
	for _, b := range blocks {
		if best == 2*need {
			return best
		}
		reach := b.offsets[len(b.offsets)-1]
		if reach > 0 && (id >= tile.EastWind || tile.Tile{ID: id}.Rank()+reach > 9) {
			continue
		}
		available := true
		for _, o := range b.offsets {
			counts[id+o]--
			available = available && counts[id+o] >= 0
		}
		if available {
			best = max(best, b.value+blockValue(counts, id, need-1))
		}
		for _, o := range b.offsets {
			counts[id+o]++
		}
	}
	return max(best, blockValue(counts, id+1, need))
}

func shantenChiitoitsu(counts [tile.TileCount]int) int {
	pairs := 0
	distinct := 0
	for id := range uint8(tile.TileCount) {
		if counts[id] >= 1 {
			distinct++
		}
		if counts[id] >= 2 {
			pairs++
		}
	}
	if pairs > 7 {
		pairs = 7
	}
	deficit := 0
	if distinct < 7 {
		deficit = 7 - distinct
	}
	return 6 - pairs + deficit
}

func shantenKokushi(counts [tile.TileCount]int) int {
	yaochu := YaochuhaiTiles()
	distinct := 0
	hasPair := 0
	for _, id := range yaochu {
		if counts[id] >= 1 {
			distinct++
		}
		if counts[id] >= 2 {
			hasPair = 1
		}
	}
	return 13 - distinct - hasPair
}

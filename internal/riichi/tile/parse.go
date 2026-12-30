package tile

import (
	"fmt"
	"slices"
	"strings"
)

// Parse decodes a hand of 13 or 14 tiles. See ParseTiles for the notation.
func Parse(s string) ([]Tile, error) {
	tiles, err := ParseTiles(s)
	if err != nil {
		return nil, err
	}
	if n := len(tiles); n < 13 || n > 14 {
		return nil, fmt.Errorf("hand has %d tiles; expected 13 or 14", n)
	}
	return tiles, nil
}

// ParseOne parses exactly one tile code (used by --dora and --uradora flags).
func ParseOne(s string) (Tile, error) {
	tiles, err := ParseTiles(s)
	if err != nil {
		return Tile{}, err
	}
	if len(tiles) != 1 {
		return Tile{}, fmt.Errorf("%q has %d tiles; expected 1", s, len(tiles))
	}
	return tiles[0], nil
}

// ParseTiles decodes tiles in standard riichi notation. One or more digits
// share the suit letter that follows them, so 234m and 2m3m4m are the same:
//
//	1m..9m — man tiles          0m — red five man (akadora)
//	1p..9p — pin tiles          0p — red five pin
//	1s..9s — sou tiles          0s — red five sou
//	1z..7z — honors: 1z=East, 2z=South, 3z=West, 4z=North,
//	         5z=Haku (white dragon), 6z=Hatsu (green dragon),
//	         7z=Chun (red dragon)
//
// It rejects tile codes outside these ranges, digits without a suit letter, and
// more than 4 copies of a tile. A red five counts as a five, and each suit has
// only one.
func ParseTiles(s string) ([]Tile, error) {
	var tiles []Tile
	var counts [TileCount]int
	start := 0 // first digit of the current group
	for i := range len(s) {
		if s[i] >= '0' && s[i] <= '9' {
			continue
		}
		if start == i {
			return nil, fmt.Errorf("invalid character %q at position %d: expected a digit", s[i], i)
		}
		for _, digit := range []byte(s[start:i]) {
			t, err := newTile(digit, s[i])
			if err != nil {
				return nil, err
			}
			counts[t.ID]++
			if counts[t.ID] > 4 {
				return nil, fmt.Errorf("more than 4 copies of tile %s", Tile{ID: t.ID})
			}
			if t.Red && slices.Contains(tiles, t) {
				return nil, fmt.Errorf("more than 1 red five %s", t)
			}
			tiles = append(tiles, t)
		}
		start = i + 1
	}
	if start < len(s) {
		return nil, fmt.Errorf("%q has no suit letter; expected m, p, s, or z", s[start:])
	}
	return tiles, nil
}

func newTile(digit, suit byte) (Tile, error) {
	n := digit - '0'
	if suit == 'z' {
		if n < 1 || n > 7 {
			return Tile{}, fmt.Errorf("invalid tile %cz: honors are 1z..7z", digit)
		}
		return Tile{ID: EastWind + n - 1}, nil
	}
	base := strings.IndexByte("mps", suit)
	if base < 0 {
		return Tile{}, fmt.Errorf("invalid tile %c%c: the suit must be m, p, s, or z", digit, suit)
	}
	first := uint8(base) * 9
	if n == 0 {
		return Tile{ID: first + 4, Red: true}, nil
	}
	return Tile{ID: first + n - 1}, nil
}

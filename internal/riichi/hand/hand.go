// Package hand models a riichi mahjong hand and its winning-shape
// decomposition.
//
// A Hand carries 13 or 14 tiles plus contextual flags (open vs concealed,
// win-type, the winning tile). Declared melds count as three tiles each and are
// listed in CalledMelds, so the analysis functions never rearrange them.
package hand

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

type Hand struct {
	Concealed []tile.Tile
	Open      bool
	Winning   tile.Tile
	IsTsumo   bool

	// CalledMelds lists the melds that the player has declared, including
	// ankan. Concealed still holds three tiles for each of them (the 4th tile
	// of a kan is dropped), so that yaku that look at every tile need no
	// special case. Nil means that nothing has been declared.
	CalledMelds []CalledMeld
}

// CalledKind discriminates the five player-visible called/declared meld
// shapes. Order is fixed (used in tests and in the engine-side mapping).
type CalledKind uint8

const (
	CalledPon CalledKind = iota
	CalledChi
	CalledMinkan
	CalledAnkan
	CalledShouminkan
)

// CalledMeld is the hand-package view of an engine `game.Meld`. BaseID is
// the meld's first tile ID (for chi, the lowest); for kans it is the
// quadded tile's ID.
type CalledMeld struct {
	Kind   CalledKind
	BaseID uint8
}

// IsKan reports whether the meld is any of the three kinds of kan.
func (c CalledMeld) IsKan() bool {
	return c.Kind == CalledMinkan || c.Kind == CalledAnkan || c.Kind == CalledShouminkan
}

// calledTriplet returns the declared pon or kan of tile `id`.
func (h Hand) calledTriplet(id uint8) (CalledMeld, bool) {
	for _, c := range h.CalledMelds {
		if c.BaseID == id && c.Kind != CalledChi {
			return c, true
		}
	}
	return CalledMeld{}, false
}

// IsKan reports whether the player declared a kan of tile `id`.
func (h Hand) IsKan(id uint8) bool {
	c, ok := h.calledTriplet(id)
	return ok && c.IsKan()
}

// split separates the declared melds from the tiles that can still be
// arranged freely, and returns the counts of the latter.
func (h Hand) split() (counts [tile.TileCount]int, declared []Meld) {
	counts = h.Counts()
	for _, c := range h.CalledMelds {
		m := Meld{Kind: MeldTriplet, Base: c.BaseID, Declared: true}
		if c.Kind == CalledChi {
			m.Kind = MeldSequence
		}
		for _, id := range m.Tiles() {
			counts[id]--
		}
		declared = append(declared, m)
	}
	return counts, declared
}

func (h Hand) Sorted() []tile.Tile {
	out := make([]tile.Tile, len(h.Concealed))
	copy(out, h.Concealed)
	sort.Slice(out, func(i, j int) bool {
		return tile.Compare(out[i], out[j]) < 0
	})
	return out
}

func (h Hand) Counts() [tile.TileCount]int {
	var c [tile.TileCount]int
	for _, t := range h.Concealed {
		c[t.ID]++
	}
	return c
}

// Held counts every tile that the player owns. Unlike Counts, it includes the
// fourth tile of each kan.
func (h Hand) Held() [tile.TileCount]int {
	c := h.Counts()
	for _, m := range h.CalledMelds {
		if m.IsKan() {
			c[m.BaseID]++
		}
	}
	return c
}

type AgariForm uint8

const (
	FormStandard AgariForm = iota
	FormChiitoitsu
	FormKokushi
)

func (f AgariForm) String() string {
	switch f {
	case FormStandard:
		return "standard"
	case FormChiitoitsu:
		return "chiitoitsu"
	case FormKokushi:
		return "kokushi"
	}
	return "?"
}

type MeldKind uint8

const (
	MeldPair MeldKind = iota
	MeldSequence
	MeldTriplet
)

type Meld struct {
	Kind MeldKind
	Base uint8

	// Declared marks a meld from Hand.CalledMelds. The winning tile is never
	// part of a declared meld.
	Declared bool
}

func (m Meld) Tiles() []uint8 {
	switch m.Kind {
	case MeldPair:
		return []uint8{m.Base, m.Base}
	case MeldSequence:
		return []uint8{m.Base, m.Base + 1, m.Base + 2}
	case MeldTriplet:
		return []uint8{m.Base, m.Base, m.Base}
	}
	return nil
}

func (m Meld) Contains(id uint8) bool {
	return slices.Contains(m.Tiles(), id)
}

// Decomposition is one valid reading of a winning hand.
//   - Standard: Melds[0] is the pair, Melds[1..4] are the four sets.
//   - Chiitoitsu: seven pair melds.
//   - Kokushi: a single pair meld indicating which yaochuhai is doubled.
type Decomposition struct {
	Form  AgariForm
	Melds []Meld
}

func (d Decomposition) Pair() Meld {
	if len(d.Melds) == 0 {
		return Meld{}
	}
	return d.Melds[0]
}

func (d Decomposition) Sets() []Meld {
	if d.Form != FormStandard || len(d.Melds) < 5 {
		return nil
	}
	return d.Melds[1:]
}

// TripletConcealed reports whether triplet `m` of this decomposition counts as
// concealed for fu and for sanankou and suuankou. An ankan is concealed. A
// triplet that a ron completes is not, unless the winning tile can be read as
// part of another set or of the pair.
func (d Decomposition) TripletConcealed(m Meld, h Hand) bool {
	if m.Declared {
		c, ok := h.calledTriplet(m.Base)
		return ok && c.Kind == CalledAnkan
	}
	if h.Open && len(h.CalledMelds) == 0 {
		return false
	}
	if h.IsTsumo || h.Winning.ID != m.Base {
		return true
	}
	return slices.ContainsFunc(d.Melds, func(other Meld) bool {
		return other != m && !other.Declared && other.Contains(h.Winning.ID)
	})
}

// CanonicalString is a stable lexicographic representation used for
// a deterministic tie-break when two decompositions score the same.
func (d Decomposition) CanonicalString() string {
	tokens := make([]string, 0, len(d.Melds))
	for _, m := range d.Melds {
		var k byte
		switch m.Kind {
		case MeldPair:
			k = 'P'
		case MeldSequence:
			k = 'C'
		case MeldTriplet:
			k = 'T'
		}
		tokens = append(tokens, fmt.Sprintf("%c%02d", k, m.Base))
	}
	sort.Strings(tokens)
	return fmt.Sprintf("%d:%s", d.Form, joinTokens(tokens))
}

func joinTokens(tokens []string) string {
	var out strings.Builder
	for i, t := range tokens {
		if i > 0 {
			out.WriteString(",")
		}
		out.WriteString(t)
	}
	return out.String()
}

// IsYaochuhai reports whether the tile ID is a terminal (1 or 9 of a numeric
// suit) or any honor — the 13 tiles that participate in kokushi musou.
func IsYaochuhai(id uint8) bool {
	if id >= tile.EastWind {
		return true
	}
	rank := tile.Tile{ID: id}.Rank()
	return rank == 1 || rank == 9
}

// YaochuhaiTiles returns the 13 yaochuhai IDs in canonical order.
func YaochuhaiTiles() [13]uint8 {
	return [13]uint8{
		tile.M1, tile.M9,
		tile.P1, tile.P9,
		tile.S1, tile.S9,
		tile.EastWind, tile.SouthWind, tile.WestWind, tile.NorthWind,
		tile.Haku, tile.Hatsu, tile.Chun,
	}
}

// canStartSequence reports whether a sequence (chii) may begin at this tile.
// Honors cannot form sequences. Numeric tiles can start a sequence only if
// their rank is at most 7 (so 7-8-9 is the highest).
func canStartSequence(id uint8) bool {
	if id >= tile.EastWind {
		return false
	}
	r := tile.Tile{ID: id}.Rank()
	return r <= 7
}

package play

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
)

// chiWindow returns a model in which the human may chi the discard of the left
// seat with the given hand.
func chiWindow(t *testing.T, hand, discard string) (Model, *game.Game) {
	t.Helper()
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, hand))
	openForClaims(t, g, game.SeatEast, discard)
	return m, g
}

func TestChiKeyLetsTheHumanChoose(t *testing.T) {
	tests := []struct {
		name, hand, discard string
		want                []string // the tiles from the hand, for each number
	}{
		{"three shapes", "34667m147p147s12z", "5m", []string{"34m", "46m", "67m"}},
		{"two shapes", "1346m1147p147s12z", "2m", []string{"13m", "34m"}},
		{"plain five first", "23506m147p147s12z", "4m", []string{"23m", "35m", "56m"}},
		{"red five first", "23056m147p147s12z", "4m", []string{"23m", "30m", "06m"}},
	}
	for _, tc := range tests {
		for i, want := range tc.want {
			t.Run(fmt.Sprintf("%s/%d", tc.name, i+1), func(t *testing.T) {
				m, g := chiWindow(t, tc.hand, tc.discard)
				before := fingerprint(m)
				m = pressKey(t, m, "c")
				if fingerprint(m) != before {
					t.Fatalf("c calls %v without a choice", g.Melds(HumanSeat))
				}

				pair := tiles(t, want)
				entry := fmt.Sprintf(
					"[%d] %s%s", i+1, m.renderer.SmallTile(pair[0]), m.renderer.SmallTile(pair[1]),
				)
				if footer := m.renderFooter(); !strings.Contains(plain(footer), plain(entry)) {
					t.Errorf("footer = %q, want %q", plain(footer), plain(entry))
				}

				m = pressKey(t, m, strconv.Itoa(i+1))
				melds := g.Melds(HumanSeat)
				if len(melds) != 1 {
					t.Fatalf("melds = %v, want one chi", melds)
				}
				chi := slices.Concat(pair, tiles(t, tc.discard))
				if !slices.Equal(melds[0].Tiles, chi) {
					t.Errorf("chi = %v, want %v", melds[0].Tiles, chi)
				}
				if !m.isHumanDiscard() {
					t.Errorf("state = %#v, want the human's discard", g.State())
				}
				if footer := plain(m.renderFooter()); !strings.Contains(footer, "D Disc") {
					t.Errorf("footer = %q, want the action keys", footer)
				}
			})
		}
	}
}

func TestChiKeyClaimsTheOnlyChiAtOnce(t *testing.T) {
	m, g := chiWindow(t, "34m11147p147s123z", "5m")
	pressKey(t, m, "c")
	if melds := g.Melds(HumanSeat); len(melds) != 1 {
		t.Errorf("melds = %v, want one chi", melds)
	}
}

func TestChiMenuIgnoresOtherKeys(t *testing.T) {
	// The human could also pon the 5m, but the menu does not offer that.
	m, _ := chiWindow(t, "34556m47p147s123z", "5m")
	before := fingerprint(m)
	m = pressKey(t, m, "c")
	menu := m.renderFooter()
	for _, key := range []string{"3", "9", "0", "p", "k", "r", "d", "t", "?", "h"} {
		m = pressKey(t, m, key)
		if fingerprint(m) != before || m.renderFooter() != menu {
			t.Fatalf("%s acts in the menu: %#v, %q", key, m.game.State(), plain(m.renderFooter()))
		}
	}
}

func TestChiMenuGoesBackToTheCallWindow(t *testing.T) {
	for _, key := range []string{" ", "c"} {
		t.Run("key "+key, func(t *testing.T) {
			m, g := chiWindow(t, "34667m147p147s12z", "5m")
			before, calls := fingerprint(m), m.renderFooter()
			m = pressKey(t, pressKey(t, m, "c"), key)
			if fingerprint(m) != before || m.renderFooter() != calls {
				t.Fatalf("%#v, %q, want the call window", g.State(), plain(m.renderFooter()))
			}
			m = pressKey(t, m, " ")
			if fingerprint(m) == before || len(g.Melds(HumanSeat)) > 0 {
				t.Errorf("state = %#v, want a pass", g.State())
			}
		})
	}
}

func TestChiMenuFitsTheTerminal(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, _ := chiWindow(t, "34667m147p147s12z", "5m")
			m.renderer = size.renderer
			m = pressKey(t, resize(m, size.width, size.height), "c")
			screen := wantFit(t, m.renderLayout(), size)
			wantShown(t, screen, "[3] ", 1)
			wantShown(t, screen, "[Space] Back", 1)
		})
	}
}

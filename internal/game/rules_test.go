package game

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func parseTiles(t *testing.T, s string) []tile.Tile {
	t.Helper()
	tiles, err := tile.ParseTiles(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return tiles
}

// newRound returns a round in which every seat holds a hand far from tenpai.
func newRound(t *testing.T) *Game {
	t.Helper()
	g := New(7)
	for s := range Seat(numSeats) {
		g.testSetHand(s, parseTiles(t, "1m4m7m1p4p7p1s4s7s1z2z3z4z"))
	}
	return g
}

// offer puts the round in the claim window of `discard`.
func offer(t *testing.T, g *Game, from Seat, discard string) {
	t.Helper()
	d := parseTiles(t, discard)[0]
	g.discards[from] = append(g.discards[from], d)
	g.testSetState(StateAwaitingClaims{Discard: d, Discarder: from})
}

// leaveLive draws from the live wall until n tiles are left.
func leaveLive(g *Game, n int) { g.wall.drawIndex += g.wall.LiveRemaining() - n }

func emptyLiveWall(g *Game) { leaveLive(g, 0) }

func snapshot(g *Game) string { return fmt.Sprintf("%+v %+v", *g, *g.wall) }

func claim(s Seat, c Claim) InputResolveClaims {
	return InputResolveClaims{Claims: map[Seat]Claim{s: c}}
}

func hasYaku(o Outcome, name string) bool {
	var got []string
	switch v := o.(type) {
	case OutcomeTsumo:
		for _, y := range v.Result.YakuMatches {
			got = append(got, y.Name)
		}
	case OutcomeRon:
		for _, y := range v.Result.YakuMatches {
			got = append(got, y.Name)
		}
	}
	return slices.Contains(got, name)
}

func outcomeOf(t *testing.T, g *Game) Outcome {
	t.Helper()
	over, ok := g.State().(StateRoundOver)
	if !ok {
		t.Fatalf("state = %#v, want StateRoundOver", g.State())
	}
	return over.Outcome
}

func pon(t *testing.T, tiles string) Meld {
	t.Helper()
	return Meld{Kind: MeldPon, Tiles: parseTiles(t, tiles)}
}

func TestIllegalInputsLeaveTheRoundUnchanged(t *testing.T) {
	const riichiHand = "1m2m3m4p5p6p7s8s5z5z5z2p2p"
	tests := []struct {
		name  string
		setup func(g *Game)
		input Input
		want  error
	}{
		{
			"riichi twice",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand+"5s"))
				g.riichiDeclared[SeatSouth] = true
				g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			},
			InputDiscard{Index: 7, Riichi: true},
			ErrIllegalRiichi,
		},
		{
			"riichi waiting only on a fifth copy",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s9s1z1z1z1z5s"))
				g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			},
			InputDiscard{Index: 13, Riichi: true},
			ErrIllegalRiichi,
		},
		{
			"pon in riichi",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				g.riichiDeclared[SeatSouth] = true
				offer(t, g, SeatEast, "2p")
			},
			claim(SeatSouth, Claim{Kind: ClaimPon}),
			ErrIllegalClaim,
		},
		{
			"minkan in riichi",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				g.riichiDeclared[SeatSouth] = true
				offer(t, g, SeatEast, "5z")
			},
			claim(SeatSouth, Claim{Kind: ClaimKan}),
			ErrIllegalKan,
		},
		{
			"pon with one matching tile while another seat could ron",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				g.testSetHand(SeatWest, parseTiles(t, "9s1m4m7m1p4p7p1s4s1z2z3z4z"))
				offer(t, g, SeatEast, "9s")
			},
			claim(SeatWest, Claim{Kind: ClaimPon}),
			ErrIllegalClaim,
		},
		{
			"pon of the last discard",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				emptyLiveWall(g)
				offer(t, g, SeatEast, "2p")
			},
			claim(SeatSouth, Claim{Kind: ClaimPon}),
			ErrIllegalClaim,
		},
		{
			"pon of the seat's own discard",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				offer(t, g, SeatSouth, "2p")
			},
			claim(SeatSouth, Claim{Kind: ClaimPon}),
			ErrIllegalClaim,
		},
		{
			"chi across the table",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				offer(t, g, SeatNorth, "9s")
			},
			claim(SeatSouth, Claim{Kind: ClaimChi, ChiTiles: [2]uint8{tile.S7, tile.S8}}),
			ErrIllegalClaim,
		},
		{
			"chi with unrelated tiles",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				offer(t, g, SeatEast, "9s")
			},
			claim(SeatSouth, Claim{Kind: ClaimChi, ChiTiles: [2]uint8{tile.M1, tile.P4}}),
			ErrIllegalClaim,
		},
		{
			"fifth ankan",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, "1m1m1m1m4p5p6p7s8s9s5z5z2p2p"))
				g.wall.kansDrawn = maxKansPerRound
				g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			},
			InputDeclareAnkan{TileID: tile.M1},
			ErrIllegalKan,
		},
		{
			"ankan on the last tile",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, "1m1m1m1m4p5p6p7s8s9s5z5z2p2p"))
				emptyLiveWall(g)
				g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			},
			InputDeclareAnkan{TileID: tile.M1},
			ErrIllegalKan,
		},
		{
			"fifth minkan",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, riichiHand))
				g.wall.kansDrawn = maxKansPerRound
				offer(t, g, SeatEast, "5z")
			},
			claim(SeatSouth, Claim{Kind: ClaimKan}),
			ErrIllegalKan,
		},
		{
			"fifth shouminkan",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s9s5z2p"))
				g.SetTestMeld(SeatSouth, pon(t, "5z5z5z"))
				g.wall.kansDrawn = maxKansPerRound
				g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			},
			InputDeclareShouminkan{TileID: tile.Haku},
			ErrIllegalKan,
		},
		{
			"tsumo that needs a called chi broken up",
			func(g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, "2m6m7m4p5p6p6s7s8s2p2p"))
				g.SetTestMeld(SeatSouth, Meld{Kind: MeldChi, Tiles: parseTiles(t, "3m4m5m")})
				g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			},
			InputDeclareTsumo{},
			ErrNotWinning,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newRound(t)
			tc.setup(g)
			before := snapshot(g)
			if _, err := g.Step(tc.input); !errors.Is(err, tc.want) {
				t.Errorf("Step err = %v, want %v", err, tc.want)
			}
			if after := snapshot(g); after != before {
				t.Errorf("rejected input changed the round\nbefore %s\nafter  %s", before, after)
			}
		})
	}
}

func TestOnlyDiscardIsLegalAfterACall(t *testing.T) {
	for _, in := range []Input{InputDeclareTsumo{}, InputDeclareAnkan{TileID: tile.S9}} {
		t.Run(fmt.Sprintf("%T", in), func(t *testing.T) {
			g := newRound(t)
			g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p9s9s9s9s2z5z5z"))
			if _, ok := in.(InputDeclareTsumo); ok {
				g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s9s2p2p5z5z"))
			}
			offer(t, g, SeatEast, "5z")
			mustStep(t, g, claim(SeatSouth, Claim{Kind: ClaimPon}))

			if _, err := g.Step(in); err == nil {
				t.Errorf("%T accepted right after a pon", in)
			}
			mustStep(t, g, InputDiscard{Index: 0})
		})
	}
}

func TestLegalClaims(t *testing.T) {
	const tenpai = "1m2m3m4p5p6p7s8s5z5z5z2p2p"
	tests := []struct {
		name    string
		hand    string
		discard string
		setup   func(g *Game)
		want    string
	}{
		{"every call", "4p4p4p5p6p1m1m9s9s1z2z3z4z", "4p", nil, "{false true true [[13 14]]}"},
		{"ron and chi", tenpai, "9s", nil, "{true false false [[24 25]]}"},
		{
			"riichi leaves only ron", tenpai, "9s",
			func(g *Game) { g.riichiDeclared[SeatSouth] = true },
			"{true false false []}",
		},
		{
			"the last discard leaves only ron", tenpai, "9s",
			emptyLiveWall,
			"{true false false []}",
		},
		{
			"riichi is the only yaku", "1m2m3m4m6m4p5p6p7p8p9p2s2s", "5m",
			func(g *Game) { g.riichiDeclared[SeatSouth] = true },
			"{true false false []}",
		},
		{"no yaku", "1m2m3m4m6m4p5p6p7p8p9p2s2s", "5m", nil, "{false false false [[2 3] [3 5]]}"},
		{
			"no replacement tile for a kan", tenpai, "5z",
			func(g *Game) { g.wall.kansDrawn = maxKansPerRound },
			"{false false true []}",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newRound(t)
			g.testSetHand(SeatSouth, parseTiles(t, tc.hand))
			if tc.setup != nil {
				tc.setup(g)
			}
			offer(t, g, SeatEast, tc.discard)
			if got := fmt.Sprintf("%v", g.LegalClaims(SeatSouth)); got != tc.want {
				t.Errorf("LegalClaims (ron kan pon chi) = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestRinshanTileIsTheWinningTile(t *testing.T) {
	g := newRound(t)
	g.testSetHand(HumanSeat, parseTiles(t, "2m3m4m5m4p5p6p7s8s9s5z5z5z"))
	g.wall.tiles[len(g.wall.tiles)-2] = tile.Tile{ID: tile.M2}
	offer(t, g, SeatEast, "5z")
	mustStep(t, g, claim(HumanSeat, Claim{Kind: ClaimKan}))
	mustStep(t, g, InputDeclareTsumo{})

	o := outcomeOf(t, g).(OutcomeTsumo)
	if o.Tile.ID != tile.M2 {
		t.Errorf("winning tile = %v, want 2m from the dead wall", o.Tile)
	}
	if !hasYaku(o, "Rinshan kaihou") {
		t.Errorf("yaku = %v, want Rinshan kaihou", o.Result.YakuMatches)
	}
}

// A kan with one tile left in the live wall takes that tile, so the discard after
// it is the last one of the hand.
func TestKanNearTheEndOfTheLiveWall(t *testing.T) {
	kan := func(t *testing.T, live int, replacement uint8) *Game {
		g := newRound(t)
		g.testSetHand(SeatSouth, parseTiles(t, "2m3m4m5m4p5p6p7s8s9s5z5z5z"))
		g.testSetHand(SeatWest, parseTiles(t, "1m2m3m4p5p6p7s8s5s5s2p2p2p"))
		g.wall.tiles[len(g.wall.tiles)-2] = tile.Tile{ID: replacement}
		leaveLive(g, live)
		offer(t, g, SeatEast, "5z")
		mustStep(t, g, claim(SeatSouth, Claim{Kind: ClaimKan}))
		return g
	}

	t.Run("a win on the replacement tile is not haitei", func(t *testing.T) {
		g := kan(t, 1, tile.M2)
		mustStep(t, g, InputDeclareTsumo{})
		o := outcomeOf(t, g)
		if !hasYaku(o, "Rinshan kaihou") || hasYaku(o, "Haitei raoyue") {
			t.Errorf("yaku = %v, want rinshan without haitei", o.(OutcomeTsumo).Result.YakuMatches)
		}
	})
	t.Run("a win on the next discard is houtei", func(t *testing.T) {
		g := kan(t, 1, tile.S9)
		mustStep(t, g, InputDiscard{Index: len(g.Hand(SeatSouth)) - 1})
		mustStep(t, g, claim(SeatWest, Claim{Kind: ClaimRon}))
		if o := outcomeOf(t, g); !hasYaku(o, "Houtei raoyui") {
			t.Errorf("yaku = %v, want houtei", o.(OutcomeRon).Result.YakuMatches)
		}
	})
	t.Run("nobody draws after the next discard", func(t *testing.T) {
		g := kan(t, 1, tile.NorthWind)
		mustStep(t, g, InputDiscard{Index: len(g.Hand(SeatSouth)) - 1})
		mustStep(t, g, InputResolveClaims{})
		mustStep(t, g, InputDraw{})
		if o, ok := outcomeOf(t, g).(OutcomeRyuukyoku); !ok {
			t.Errorf("outcome = %#v, want a draw", o)
		}
	})
	t.Run("a win on the last live tile after a kan is haitei", func(t *testing.T) {
		g := kan(t, 2, tile.NorthWind)
		mustStep(t, g, InputDiscard{Index: len(g.Hand(SeatSouth)) - 1})
		mustStep(t, g, InputResolveClaims{})
		g.wall.tiles[g.wall.drawIndex] = tile.Tile{ID: tile.S9}
		mustStep(t, g, InputDraw{})
		mustStep(t, g, InputDeclareTsumo{})
		o := outcomeOf(t, g)
		if !hasYaku(o, "Haitei raoyue") || hasYaku(o, "Rinshan kaihou") {
			t.Errorf("yaku = %v, want haitei without rinshan", o.(OutcomeTsumo).Result.YakuMatches)
		}
	})
}

func TestAnkanKeepsTheHandClosed(t *testing.T) {
	g := newRound(t)
	g.testSetHand(SeatSouth, parseTiles(t, "1m1m1m1m4p5p6p7s8s9s5z5z2p3p"))
	g.wall.tiles[len(g.wall.tiles)-2] = tile.Tile{ID: tile.NorthWind}
	g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
	g.riichiDeclared[SeatWest] = true
	g.ippatsuLive[SeatWest] = true

	mustStep(t, g, InputDeclareAnkan{TileID: tile.M1})
	if g.ippatsuLive[SeatWest] {
		t.Error("ankan did not close the ippatsu window of another seat")
	}
	if g.IsHandOpen(SeatSouth) {
		t.Error("IsHandOpen = true after an ankan")
	}
	last := len(g.Hand(SeatSouth)) - 1
	if _, err := g.Step(InputDiscard{Index: last, Riichi: true}); err != nil {
		t.Errorf("riichi after an ankan: %v", err)
	}
}

func TestOpenHandCountsAsTenpaiAtRyuukyoku(t *testing.T) {
	g := newRound(t)
	g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s2p2p"))
	g.SetTestMeld(SeatSouth, pon(t, "5z5z5z"))
	emptyLiveWall(g)
	g.testSetState(StateAwaitingDraw{Player: SeatSouth})
	mustStep(t, g, InputDraw{})

	got := outcomeOf(t, g).(OutcomeRyuukyoku).TenpaiPlayers
	if !slices.Equal(got, []Seat{SeatSouth}) {
		t.Errorf("tenpai seats = %v, want [South]", got)
	}
}

func TestFuriten(t *testing.T) {
	const closed = "1m2m3m4p5p6p7s8s5z5z5z2p2p" // waits on 6s and 9s
	pass := InputResolveClaims{}
	discardTo := func(t *testing.T, g *Game, s Seat, discard string) {
		t.Helper()
		g.testSetHand(s, append(g.Hand(s), parseTiles(t, discard)...))
		g.testSetState(StateAwaitingDiscard{Player: s})
		mustStep(t, g, InputDiscard{Index: len(g.Hand(s)) - 1})
	}
	tests := []struct {
		name  string
		setup func(t *testing.T, g *Game)
		want  error
	}{
		{"no missed win", func(*testing.T, *Game) {}, nil},
		{
			"open hand with a wait in its own pond",
			func(t *testing.T, g *Game) {
				g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s2p2p"))
				g.SetTestMeld(SeatSouth, pon(t, "5z5z5z"))
				g.SetTestPond(SeatSouth, parseTiles(t, "6s"))
			},
			ErrFuritenRon,
		},
		{
			"another seat called the discarded wait",
			func(t *testing.T, g *Game) {
				g.testSetHand(SeatWest, parseTiles(t, "6s6s1m4m7m1p4p7p1s1z2z3z4z"))
				discardTo(t, g, SeatSouth, "6s")
				mustStep(t, g, claim(SeatWest, Claim{Kind: ClaimPon}))
			},
			ErrFuritenRon,
		},
		{
			"a missed win lasts until the next draw",
			func(t *testing.T, g *Game) {
				offer(t, g, SeatEast, "6s")
				mustStep(t, g, pass)
				mustStep(t, g, InputDraw{})
				mustStep(t, g, InputDiscard{Index: 13})
				mustStep(t, g, pass)
			},
			nil,
		},
		{
			"a missed win after riichi is permanent",
			func(t *testing.T, g *Game) {
				g.riichiDeclared[SeatSouth] = true
				offer(t, g, SeatEast, "6s")
				mustStep(t, g, pass)
				mustStep(t, g, InputDraw{})
				mustStep(t, g, InputDiscard{Index: 13})
				mustStep(t, g, pass)
			},
			ErrFuritenRon,
		},
		{
			"a missed chankan",
			func(t *testing.T, g *Game) {
				g.testSetHand(SeatWest, parseTiles(t, "6s1m4m7m1p4p7p1s1z2z3z"))
				g.SetTestMeld(SeatWest, pon(t, "6s6s6s"))
				g.testSetState(StateAwaitingDiscard{Player: SeatWest})
				mustStep(t, g, InputDeclareShouminkan{TileID: tile.S6})
				mustStep(t, g, pass)
			},
			ErrFuritenRon,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newRound(t)
			for i := range 8 { // the draws of these cases never complete a hand
				g.wall.tiles[g.wall.drawIndex+i] = tile.Tile{ID: tile.NorthWind}
			}
			g.testSetHand(SeatSouth, parseTiles(t, closed))
			tc.setup(t, g)
			offer(t, g, SeatNorth, "9s")
			_, err := g.Step(claim(SeatSouth, Claim{Kind: ClaimRon}))
			if !errors.Is(err, tc.want) {
				t.Errorf("ron err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestMeldsKeepTheActualTiles(t *testing.T) {
	reds := func(m Meld) int {
		n := 0
		for _, x := range m.Tiles {
			if x.Red {
				n++
			}
		}
		return n
	}
	tests := []struct {
		name string
		play func(t *testing.T, g *Game)
	}{
		{"pon of a red five", func(t *testing.T, g *Game) {
			g.testSetHand(SeatSouth, parseTiles(t, "5p5p1m4m7m1p4p7p1s4s1z2z3z"))
			offer(t, g, SeatEast, "0p")
			mustStep(t, g, claim(SeatSouth, Claim{Kind: ClaimPon}))
		}},
		{"pon with a red five", func(t *testing.T, g *Game) {
			g.testSetHand(SeatSouth, parseTiles(t, "0p5p1m4m7m1p4p7p1s4s1z2z3z"))
			offer(t, g, SeatEast, "5p")
			mustStep(t, g, claim(SeatSouth, Claim{Kind: ClaimPon}))
		}},
		{"chi with a red five", func(t *testing.T, g *Game) {
			g.testSetHand(SeatSouth, parseTiles(t, "0p6p1m4m7m1p4p7p1s4s1z2z3z"))
			offer(t, g, SeatEast, "4p")
			mustStep(t, g, claim(SeatSouth, Claim{
				Kind: ClaimChi, ChiTiles: [2]uint8{tile.P5, tile.P6},
			}))
		}},
		{"shouminkan with a red five", func(t *testing.T, g *Game) {
			g.testSetHand(SeatSouth, parseTiles(t, "0p1m4m7m1p4p7p1s4s1z2z"))
			g.SetTestMeld(SeatSouth, pon(t, "5p5p5p"))
			g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
			mustStep(t, g, InputDeclareShouminkan{TileID: tile.P5})
			mustStep(t, g, InputResolveClaims{})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newRound(t)
			tc.play(t, g)
			melds := g.Melds(SeatSouth)
			if len(melds) != 1 || reds(melds[0]) != 1 {
				t.Errorf("melds = %v, want one meld with exactly one red five", melds)
			}
			seen := 0
			for _, x := range g.SeatHand(SeatSouth).Concealed {
				if x.Red {
					seen++
				}
			}
			if seen != 1 {
				t.Errorf("the scored hand shows %d red fives, want 1", seen)
			}
		})
	}
}

func TestFirstTurnYakuAreJudgedPerSeat(t *testing.T) {
	t.Run("tenhou", func(t *testing.T) {
		g := newRound(t)
		g.testSetHand(SeatEast, parseTiles(t, "1m2m3m4p5p6p7s8s5z5z5z2p2p"))
		g.wall.tiles[g.wall.drawIndex] = tile.Tile{ID: tile.S9}
		mustStep(t, g, InputDraw{})
		mustStep(t, g, InputDeclareTsumo{})
		if o := outcomeOf(t, g); !hasYaku(o, "Tenhou") || hasYaku(o, "Chiihou") {
			t.Errorf("outcome = %+v, want Tenhou only", o)
		}
	})
	t.Run("second turn", func(t *testing.T) {
		g := newRound(t)
		for range numSeats {
			mustStep(t, g, InputDraw{})
			mustStep(t, g, InputDiscard{Index: 13})
			mustStep(t, g, InputResolveClaims{})
		}
		g.testSetHand(SeatEast, parseTiles(t, "1m2m3m4p5p6p7s8s5z5z5z2p2p"))
		g.wall.tiles[g.wall.drawIndex] = tile.Tile{ID: tile.S9}
		mustStep(t, g, InputDraw{})
		mustStep(t, g, InputDeclareTsumo{})
		if o := outcomeOf(t, g); hasYaku(o, "Tenhou") {
			t.Errorf("outcome = %+v, want no Tenhou after the first turn", o)
		}
	})
	round := func(t *testing.T) *Game {
		g := newRound(t)
		mustStep(t, g, InputDraw{})
		mustStep(t, g, InputDiscard{Index: 0})
		mustStep(t, g, InputResolveClaims{})
		return g
	}
	t.Run("chiihou", func(t *testing.T) {
		g := round(t)
		g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s5z5z5z2p2p"))
		g.wall.tiles[g.wall.drawIndex] = tile.Tile{ID: tile.S9}
		mustStep(t, g, InputDraw{})
		mustStep(t, g, InputDeclareTsumo{})
		if o := outcomeOf(t, g); !hasYaku(o, "Chiihou") {
			t.Errorf("outcome = %+v, want Chiihou", o)
		}
	})
	t.Run("double riichi", func(t *testing.T) {
		g := round(t)
		g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s5z5z5z2p2p"))
		mustStep(t, g, InputDraw{})
		mustStep(t, g, InputDiscard{Index: 13, Riichi: true})
		if !g.doubleRiichi[SeatSouth] {
			t.Error("doubleRiichi = false for a riichi on South's first turn")
		}
	})
}

func TestRonOnTheRiichiTileReturnsTheDeposit(t *testing.T) {
	m := NewMatch(7)
	m.SetTestScore(SeatSouth, 1500)
	g := m.CurrentGame()
	g.doraIndicators = parseTiles(t, "1z")
	g.testSetHand(SeatSouth, parseTiles(t, "123m456p78s555z22p9m"))
	g.testSetHand(SeatWest, parseTiles(t, "234m78m678p345s22s")) // pinfu, 1000 points
	g.testSetState(StateAwaitingDiscard{Player: SeatSouth})
	mustStep(t, g, InputDiscard{Index: 13, Riichi: true})
	mustStep(t, g, claim(SeatWest, Claim{Kind: ClaimRon}))

	tr, err := m.AdvanceFromOutcome(outcomeOf(t, g))
	if err != nil {
		t.Fatal(err)
	}
	if want := [4]int{25000, 500, 26000, 25000}; tr.NewTotals != want {
		t.Errorf("totals = %v, want %v", tr.NewTotals, want)
	}
	if want := [4]int{0, -1000, 1000, 0}; tr.Deltas != want {
		t.Errorf("deltas = %v, want %v", tr.Deltas, want)
	}
	if m.RiichiSticks() != 0 {
		t.Errorf("%d riichi sticks are left on the table", m.RiichiSticks())
	}
}

func TestReplacementDrawEndsTemporaryFuriten(t *testing.T) {
	g := newRound(t)
	g.testSetHand(SeatSouth, parseTiles(t, "123m456p78s555z22p"))
	g.wall.tiles[len(g.wall.tiles)-2] = tile.Tile{ID: tile.NorthWind} // the rinshan tile
	offer(t, g, SeatWest, "6s")
	mustStep(t, g, InputResolveClaims{})
	offer(t, g, SeatWest, "9s")
	if err := g.CheckRon(SeatSouth); !errors.Is(err, ErrFuritenRon) {
		t.Fatalf("ron right after passing on 6s: %v, want furiten", err)
	}
	offer(t, g, SeatNorth, "5z")
	mustStep(t, g, claim(SeatSouth, Claim{Kind: ClaimKan}))
	mustStep(t, g, InputDiscard{Index: len(g.Hand(SeatSouth)) - 1})
	mustStep(t, g, InputResolveClaims{})
	offer(t, g, SeatWest, "9s")
	if err := g.CheckRon(SeatSouth); err != nil {
		t.Errorf("ron after the replacement draw: %v", err)
	}
}

func TestUradoraCountsOnlyForARiichiWinner(t *testing.T) {
	tests := []struct {
		name        string
		riichi, kan bool
		wantUra     int // indicators
		wantHan     int
	}{
		{"no riichi", false, false, 0, 0},
		{"riichi", true, false, 1, 2},
		{"kan without riichi", false, true, 0, 1}, // the kan-dora
		{"kan and riichi", true, true, 2, 1 + 2 + 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newRound(t)
			// Only the kan-dora (3m, one in the hand) and the first two ura-dora (2p,
			// two in the hand) hit. A tile from any other slot misses.
			g.doraIndicators = parseTiles(t, "1z")
			deadWall := g.wall.tiles[len(g.wall.tiles)-deadWallSize:]
			for i := range deadWall {
				deadWall[i] = tile.Tile{ID: tile.EastWind}
			}
			deadWall[deadWallSize-3] = tile.Tile{ID: tile.M2}
			deadWall[deadWallSize-10] = tile.Tile{ID: tile.P1}
			deadWall[deadWallSize-11] = tile.Tile{ID: tile.P1}
			g.testSetHand(SeatSouth, parseTiles(t, "1m2m3m4p5p6p7s8s5z5z5z2p2p"))
			g.SetTestRiichiDeclared(SeatSouth, tc.riichi)
			if tc.kan {
				g.testSetHand(SeatEast, parseTiles(t, "9s1m4m7m1p4p7p1s4s7z7z7z7z2z"))
				g.testSetState(StateAwaitingDiscard{Player: SeatEast})
				mustStep(t, g, InputDeclareAnkan{TileID: tile.Chun})
				mustStep(t, g, InputDiscard{Index: 0})
			} else {
				offer(t, g, SeatEast, "9s")
			}
			mustStep(t, g, claim(SeatSouth, Claim{Kind: ClaimRon}))

			if got := outcomeOf(t, g).(OutcomeRon).Result.DoraHan; got != tc.wantHan {
				t.Errorf("dora han = %d, want %d", got, tc.wantHan)
			}
			if got := g.UradoraIndicators(SeatSouth); len(got) != tc.wantUra {
				t.Errorf("ura-dora indicators = %v, want %d", got, tc.wantUra)
			}
		})
	}
}

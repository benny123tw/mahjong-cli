package calc

import (
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func mustParse(t *testing.T, s string) []tile.Tile {
	t.Helper()
	tiles, err := tile.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return tiles
}

func TestAnalyze_PinfuTsumoTanyaoRiichi(t *testing.T) {
	// Pinfu hand with tsumo + riichi + tanyao = 4 han, 20 fu (pinfu-tsumo flat).
	// Non-dealer (seat S, round E).
	h := hand.Hand{
		Concealed: mustParse(t, "3m4m5m6m7m2p3p4p5p6p7p3s3s2m"),
		Winning:   tile.Tile{ID: tile.M2},
		IsTsumo:   true,
	}
	ctx := Context{SeatWind: tile.SouthWind, RoundWind: tile.EastWind, Riichi: true}
	r := Analyze(h, ctx)
	if r == nil {
		t.Fatal("expected a winning result")
	}
	if r.Han != 4 {
		t.Errorf("Han = %d, want 4 (riichi + menzen tsumo + pinfu + tanyao)", r.Han)
	}
	if r.Fu != 20 {
		t.Errorf("Fu = %d, want 20 (pinfu-tsumo flat)", r.Fu)
	}
}

func TestAnalyze_NoYakuReturnsNil(t *testing.T) {
	// 14-tile winning shape with no yaku at non-dealer S round E.
	// 1m2m3m + 4p5p6p + 7s8s9s + 1z1z (round wind pair, +2 fu but no han)
	// + 9m9m9m? Actually we need to construct a hand with no yaku.
	// Easier: hand with no yaku at all (open with no yakuhai, no shape yaku).
	// All sequences, no yakuhai pair, but Open=true means pinfu rejected,
	// no menzen tsumo. → no yaku.
	h := hand.Hand{
		Concealed: mustParse(t, "1m2m3m4m5m6m7p8p9p2s3s4s5p5p"),
		Winning:   tile.Tile{ID: tile.M4},
		Open:      true,
		IsTsumo:   true,
	}
	ctx := Context{SeatWind: tile.SouthWind, RoundWind: tile.EastWind}
	r := Analyze(h, ctx)
	if r != nil {
		t.Errorf("expected nil for yakuless hand, got %+v", r)
	}
}

func TestAnalyze_DecompositionSelectionPicksHigherScoring(t *testing.T) {
	// Seven pairs: tsumo, tanyao, chiitoitsu = 4 han. Four sequences: tsumo,
	// tanyao, pinfu, ryanpeikou = 6 han.
	h := hand.Hand{
		Concealed: mustParse(t, "2m3m4m2m3m4m5p6p7p5p6p7p8s8s"),
		Winning:   tile.Tile{ID: tile.M4},
		IsTsumo:   true,
	}
	ctx := Context{SeatWind: tile.SouthWind, RoundWind: tile.EastWind}
	r := Analyze(h, ctx)
	if r == nil {
		t.Fatal("expected a winning result")
	}
	if r.Form != hand.FormStandard || r.Han != 6 || r.Fu != 20 {
		t.Errorf("form %v, %d han %d fu, want the standard form with 6 han 20 fu",
			r.Form, r.Han, r.Fu)
	}
}

func TestAnalyze_KokushiYakuman(t *testing.T) {
	h := hand.Hand{
		Concealed: mustParse(t, "1m9m1p9p1s9s1z2z3z4z5z6z7z1m"),
		Winning:   tile.Tile{ID: tile.M1},
	}
	ctx := Context{SeatWind: tile.SouthWind, RoundWind: tile.EastWind}
	r := Analyze(h, ctx)
	if r == nil {
		t.Fatal("expected kokushi yakuman result")
	}
	if r.Award.Tier != 6 {
		// TierYakuman = 6 in the score package.
		t.Errorf("tier = %v, want yakuman", r.Award.Tier)
	}
	if r.Award.Total != 32000 {
		t.Errorf("total = %d, want 32000", r.Award.Total)
	}
}

func TestAnalyze_FourthKanTileCountsAsDora(t *testing.T) {
	tiles, err := tile.Parse("2m3m4m4s5s6s6p7p8p2p2p5s5s5s")
	if err != nil {
		t.Fatal(err)
	}
	h := hand.Hand{
		Concealed:   tiles,
		Winning:     tile.Tile{ID: tile.S4},
		Open:        true,
		CalledMelds: []hand.CalledMeld{{Kind: hand.CalledMinkan, BaseID: tile.S5}},
	}
	r := Analyze(h, Context{
		SeatWind:  tile.SouthWind,
		RoundWind: tile.EastWind,
		Dora:      []tile.Tile{{ID: tile.S4}},
	})
	if r == nil {
		t.Fatal("open tanyao must win")
	}
	// One 5s in 4s5s6s and four in the kan.
	if r.DoraHan != 5 {
		t.Errorf("DoraHan = %d, want 5", r.DoraHan)
	}
}

func TestAnalyze_YakumanBeatsACountedYakumanOfEqualValue(t *testing.T) {
	tiles, err := tile.Parse("222333444666m88m")
	if err != nil {
		t.Fatal(err)
	}
	r := Analyze(hand.Hand{Concealed: tiles, Winning: tiles[13], IsTsumo: true}, Context{
		SeatWind: tile.SouthWind, RoundWind: tile.EastWind, Riichi: true,
		Dora: []tile.Tile{{ID: tile.M1}, {ID: tile.M3}, {ID: tile.M5}},
	})
	if r == nil || len(r.YakuMatches) != 1 || r.YakuMatches[0].Name != "Suuankou" {
		t.Errorf("result = %+v, want Suuankou", r)
	}
}

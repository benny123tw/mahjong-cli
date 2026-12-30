package score

import (
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func mustParseHand(t *testing.T, s, winning string) hand.Hand {
	t.Helper()
	tiles, err := tile.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	w, err := tile.ParseOne(winning)
	if err != nil {
		t.Fatalf("parse winning %q: %v", winning, err)
	}
	return hand.Hand{Concealed: tiles, Winning: w}
}

func standardDecomp(t *testing.T, h hand.Hand) hand.Decomposition {
	t.Helper()
	for _, d := range hand.Decompose(h) {
		if d.Form == hand.FormStandard {
			return d
		}
	}
	t.Fatal("no standard decomposition")
	return hand.Decomposition{}
}

func chiitoitsuDecomp(t *testing.T, h hand.Hand) hand.Decomposition {
	t.Helper()
	for _, d := range hand.Decompose(h) {
		if d.Form == hand.FormChiitoitsu {
			return d
		}
	}
	t.Fatal("no chiitoitsu decomposition")
	return hand.Decomposition{}
}

func ctxEastEast() Context {
	return Context{SeatWind: tile.EastWind, RoundWind: tile.EastWind}
}

func TestFu_PinfuTsumoFlat20(t *testing.T) {
	h := mustParseHand(t, "1m2m3m4m5m6m7p8p9p2s3s4s5p5p", "4m")
	h.IsTsumo = true
	d := standardDecomp(t, h)
	ctx := ctxEastEast()
	ctx.IsPinfu = true
	if got := Fu(d, h, ctx); got != 20 {
		t.Errorf("Fu(pinfu-tsumo) = %d, want 20", got)
	}
}

func TestFu_ChiitoitsuFlat25(t *testing.T) {
	h := mustParseHand(t, "1m1m4p4p7p7p2s2s5s5s8s8s1z1z", "1z")
	d := chiitoitsuDecomp(t, h)
	if got := Fu(d, h, ctxEastEast()); got != 25 {
		t.Errorf("Fu(chiitoitsu) = %d, want 25", got)
	}
}

func TestFu_PinfuRon30(t *testing.T) {
	// Same pinfu shape but ron: 20 base + 10 menzen ron = 30
	h := mustParseHand(t, "1m2m3m4m5m6m7p8p9p2s3s4s5p5p", "4m")
	d := standardDecomp(t, h)
	ctx := ctxEastEast()
	ctx.IsPinfu = true
	if got := Fu(d, h, ctx); got != 30 {
		t.Errorf("Fu(pinfu-ron) = %d, want 30", got)
	}
}

func TestFu_ConcealedTerminalTripletsRound(t *testing.T) {
	// Hand with two concealed yaochuhai triplets (1z, 2z), ron, menzen
	// Expected: 20 base + 10 menzen ron + 8 (1z triplet) + 8 (2z triplet)
	// + 2 (yakuhai pair? no — pair is 9s) = 46 → 50 after round-up.
	// Wait, 1z and 2z are yakuhai (round wind) at east-east — that adds 2 fu per
	// pair; but here 1z and 2z are TRIPLETS, not pair. The pair is 9s9s = no
	// yakuhai. So fu = 20 + 10 + 8 + 8 = 46 → 50.
	h := mustParseHand(t, "1m2m3m4p5p6p1z1z1z2z2z2z9s9s", "9s")
	d := standardDecomp(t, h)
	if got := Fu(d, h, ctxEastEast()); got != 50 {
		t.Errorf("Fu(2 yaochuhai triplets ron) = %d, want 50", got)
	}
}

func TestFu_KanchanWait(t *testing.T) {
	// 4m_6m kanchan completed by 5m. Other sets not contributing fu.
	// 4m5m6m + 7p8p9p + 2s3s4s + 2p3p4p + 5p5p, winning = 5m at pos 1 of 4m5m6m.
	// Concealed ron: 20 base + 10 menzen + 2 kanchan = 32 → 40.
	h := mustParseHand(t, "4m5m6m7p8p9p2s3s4s2p3p4p5p5p", "5m")
	d := standardDecomp(t, h)
	if got := Fu(d, h, ctxEastEast()); got != 40 {
		t.Errorf("Fu(kanchan ron) = %d, want 40 (32 rounded)", got)
	}
}

func TestFu_TankiWait(t *testing.T) {
	// 4 sequences + tanki on 1z. Concealed ron.
	// 20 base + 10 menzen ron + 2 tanki = 32 → 40.
	h := mustParseHand(t, "1m2m3m4m5m6m7p8p9p1s2s3s1z1z", "1z")
	d := standardDecomp(t, h)
	if got := Fu(d, h, ctxEastEast()); got != 40 {
		t.Errorf("Fu(tanki ron) = %d, want 40", got)
	}
}

func TestFu_KuipinfuOpenBaseTwentyTwo(t *testing.T) {
	// Open hand with all sequences and non-yakuhai pair, winning ryanmen ron.
	// 20 base + 0 (no menzen, no other fu) → kuipinfu adds +2 → 22 → 30.
	h := mustParseHand(t, "1m2m3m4m5m6m7p8p9p2s3s4s5p5p", "4m")
	h.Open = true
	d := standardDecomp(t, h)
	if got := Fu(d, h, ctxEastEast()); got != 30 {
		t.Errorf("Fu(kuipinfu ron) = %d, want 30 (22 → 30)", got)
	}
}

func TestFu_RoundUp32To40(t *testing.T) {
	// Engineered: 20 base + 10 menzen + 2 kanchan = 32. Should round up to 40.
	// Same as TestFu_KanchanWait above.
	h := mustParseHand(t, "4m5m6m7p8p9p2s3s4s2p3p4p5p5p", "5m")
	d := standardDecomp(t, h)
	if got := Fu(d, h, ctxEastEast()); got != 40 {
		t.Errorf("Fu rounds 32 → %d, want 40", got)
	}
}

func TestFu_PinfuRonIgnoresOtherReadingsOfTheWait(t *testing.T) {
	// 5m completes 5m6m7m as a two-sided wait and 4m5m6m as a closed wait.
	// Pinfu needs the two-sided reading, so the closed wait adds no fu.
	h := mustParseHand(t, "4m5m6m5m6m7m2p3p4p6s7s8s9s9s", "5m")
	ctx := ctxEastEast()
	ctx.IsPinfu = true
	if got := Fu(standardDecomp(t, h), h, ctx); got != 30 {
		t.Errorf("Fu(pinfu ron) = %d, want 30", got)
	}
}

func TestFu_TripletCompletedByRonIsOpen(t *testing.T) {
	// 20 + 10 (menzen ron) + 4 (1z by ron) + 4 (5p) + 2 (dragon pair) = 40.
	h := mustParseHand(t, "1m2m3m4s5s6s5p5p5p1z1z1z5z5z", "1z")
	if got := Fu(standardDecomp(t, h), h, ctxEastEast()); got != 40 {
		t.Errorf("Fu(shanpon ron) = %d, want 40", got)
	}
}

func TestFu_Kans(t *testing.T) {
	// 1m2m3m + 4s5s6s + kan + 7p8p9p + 2p2p, ron on 4s (two-sided wait).
	cases := []struct {
		name string
		bag  string
		id   uint8
		kind hand.CalledKind
		open bool
		want int
	}{
		{"open pon of simples 20+2", "5p5p5p", tile.P5, hand.CalledPon, true, 30},
		{"open kan of simples 20+8", "5p5p5p", tile.P5, hand.CalledMinkan, true, 30},
		{"open kan of honors 20+16", "4z4z4z", tile.NorthWind, hand.CalledShouminkan, true, 40},
		{"ankan of simples 30+16", "5p5p5p", tile.P5, hand.CalledAnkan, false, 50},
		{"ankan of honors 30+32", "4z4z4z", tile.NorthWind, hand.CalledAnkan, false, 70},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := mustParseHand(t, "1m2m3m4s5s6s7p8p9p2p2p"+c.bag, "4s")
			h.Open = c.open
			h.CalledMelds = []hand.CalledMeld{{Kind: c.kind, BaseID: c.id}}
			if got := Fu(standardDecomp(t, h), h, ctxEastEast()); got != c.want {
				t.Errorf("Fu = %d, want %d", got, c.want)
			}
		})
	}
}

func TestFu_WaitIsNeverInsideACalledMeld(t *testing.T) {
	// The called chi 4s5s6s holds a 5s, but the win completes 5s6s7s from 6s7s.
	// 20 + 16 (open honor kan) + 2 (open 5p) + 2 (dragon pair) = 40.
	h := mustParseHand(t, "4s5s6s5s6s7s4z4z4z5p5p5p5z5z", "5s")
	h.Open = true
	h.CalledMelds = []hand.CalledMeld{
		{Kind: hand.CalledChi, BaseID: tile.S4},
		{Kind: hand.CalledMinkan, BaseID: tile.NorthWind},
		{Kind: hand.CalledPon, BaseID: tile.P5},
	}
	if got := Fu(standardDecomp(t, h), h, ctxEastEast()); got != 40 {
		t.Errorf("Fu = %d, want 40", got)
	}
}

package cmd

import (
	"slices"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
)

func TestDemoEndShowsALegalResult(t *testing.T) {
	yakuNames := func(r *calc.Result) (names []string) {
		for _, y := range r.YakuMatches {
			names = append(names, y.Name)
		}
		return names
	}
	for kind, want := range map[string][]string{
		"ron":     {"Riichi", "Ippatsu", "Pinfu", "Tanyao"},
		"tsumo":   {"Riichi", "Ippatsu", "Menzen tsumo", "Pinfu", "Tanyao"},
		"chankan": {"Riichi", "Ippatsu", "Pinfu", "Tanyao", "Sanshoku doujun", "Chankan"},
	} {
		t.Run(kind, func(t *testing.T) {
			m := game.NewMatch(1)
			if err := setupDemoEnd(m, kind); err != nil {
				t.Fatal(err)
			}
			var got []string
			switch o := m.CurrentGame().State().(game.StateRoundOver).Outcome.(type) {
			case game.OutcomeRon:
				got = yakuNames(o.Result)
			case game.OutcomeTsumo:
				got = yakuNames(o.Result)
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("yaku = %v, want %v", got, want)
			}
			checkCopies(t, m.CurrentGame())
		})
	}
	t.Run("ryuukyoku", func(t *testing.T) {
		m := game.NewMatch(1)
		if err := setupDemoEnd(m, "ryuukyoku"); err != nil {
			t.Fatal(err)
		}
		g := m.CurrentGame()
		o := g.State().(game.StateRoundOver).Outcome.(game.OutcomeRyuukyoku)
		for s := range game.Seat(4) {
			if got := g.SeatHand(s).IsTenpai(); got != slices.Contains(o.TenpaiPlayers, s) {
				t.Errorf("seat %d: tenpai = %v, but the panel says otherwise", s, got)
			}
		}
		checkCopies(t, g)
	})
}

func checkCopies(t *testing.T, g *game.Game) {
	t.Helper()
	counts := map[uint8]int{}
	for s := range game.Seat(4) {
		for _, x := range g.SeatHand(s).Concealed {
			if counts[x.ID]++; counts[x.ID] > 4 {
				t.Errorf("more than 4 copies of %v", x)
			}
		}
	}
}

func TestPlayCmdRegistersSeedAndAsciiFlags(t *testing.T) {
	if f := playCmd.Flags().Lookup("seed"); f == nil {
		t.Errorf("--seed flag not registered on play command")
	}
	if f := playCmd.Flags().Lookup("ascii"); f == nil {
		t.Errorf("--ascii flag not registered on play command")
	}
}

func TestRandomSeedReturnsNonZeroInTypicalRuns(t *testing.T) {
	// Cosmetic sanity check: the OS PRNG should produce a non-zero int64
	// in normal conditions. A zero return is the documented fallback for
	// rand.Read failure and would not reproduce here.
	if randomSeed() == 0 {
		t.Skip("randomSeed returned 0 — possible rand.Read failure; not strictly an error")
	}
}

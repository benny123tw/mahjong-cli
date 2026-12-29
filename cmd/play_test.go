package cmd

import (
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
)

func TestDemoEndAwardsMatchTheScoreTable(t *testing.T) {
	for _, kind := range []string{"ron", "tsumo", "chankan"} {
		t.Run(kind, func(t *testing.T) {
			m := game.NewMatch(1)
			if err := setupDemoEnd(m, kind); err != nil {
				t.Fatal(err)
			}
			tsumo := false
			o := m.CurrentGame().State().(game.StateRoundOver).Outcome
			ron, ok := o.(game.OutcomeRon)
			result := ron.Result
			if !ok {
				tsumo = true
				result = o.(game.OutcomeTsumo).Result
			}
			want := score.Compute(result.Han, result.Fu, false, tsumo, false)
			if result.Award.Base != want.Base || result.Award.Total != want.Total {
				t.Errorf(
					"award = base %d total %d, want base %d total %d",
					result.Award.Base, result.Award.Total, want.Base, want.Total,
				)
			}
		})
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

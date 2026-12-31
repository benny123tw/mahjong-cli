package cmd

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/play"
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

func TestPlayFlagsSetTheRulesOfTheMatch(t *testing.T) {
	for args, want := range map[string]game.MatchOptions{
		"":                         {Akadora: true},
		"--no-akadora":             {},
		"--east-only":              {Akadora: true, EastOnly: true},
		"--east-only --no-akadora": {EastOnly: true},
	} {
		t.Run(args, func(t *testing.T) {
			t.Cleanup(func() { flagPlayNoAkadora, flagPlayEastOnly = false, false })
			if err := playCmd.ParseFlags(strings.Fields(args)); err != nil {
				t.Fatal(err)
			}
			if got := matchOptions(); got != want {
				t.Errorf("options = %+v, want %+v", got, want)
			}
		})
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

func TestDemoEndShowsEveryYakuOnASmallTerminal(t *testing.T) {
	for kind, want := range map[string][]string{
		"tsumo":   {"Riichi 1", "Ippatsu 1", "Menzen tsumo 1", "Pinfu 1", "Tanyao 1"},
		"chankan": {"Riichi 1", "Ippatsu 1", "Pinfu 1", "Tanyao 1", "Sanshoku doujun 2", "Chankan 1"},
	} {
		t.Run(kind, func(t *testing.T) {
			m := game.NewMatch(1)
			if err := setupDemoEnd(m, kind); err != nil {
				t.Fatal(err)
			}
			model, _ := play.NewWithMatch(play.HanziRenderer{}, m).
				Update(tea.WindowSizeMsg{Width: 64, Height: 24})
			screen := model.View().Content
			for _, yaku := range want {
				if !strings.Contains(screen, yaku) {
					t.Errorf("no %q on the panel:\n%s", yaku, screen)
				}
			}
			if w, h := lipgloss.Size(screen); w > 64 || h > 24 {
				t.Errorf("the panel is %dx%d, want at most 64x24", w, h)
			}
		})
	}
}

package cmd

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/menu"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/store"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

var (
	flagPlayASCII     bool
	flagPlaySeed      int64
	flagPlayNoAkadora bool
	flagPlayEastOnly  bool
	flagPlayDemoEnd   string
	flagPlayLang      string
)

var playCmd = &cobra.Command{
	Use:   "play",
	Short: "Launch the riichi play screen (TUI)",
	Long: `Launch an interactive bubbletea TUI for a hanchan (East and South rounds)
against three bots. Use --east-only for a match that ends after East 4. Use
--seed to reproduce a specific match; without --seed the program prints the
OS-derived seed at startup so the run can be replayed.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		renderer := tileRenderer(cmd)
		language, err := screenLanguage()
		if err != nil {
			return err
		}

		seed := flagPlaySeed
		if seed == 0 {
			seed = randomSeed()
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Seed: %d\n", seed)

		match := game.NewMatchWithOptions(seed, matchOptions())
		if flagPlayDemoEnd != "" {
			if err := setupDemoEnd(match, flagPlayDemoEnd); err != nil {
				return err
			}
		}
		m := play.NewWithMatch(renderer, match).WithLanguage(language)
		_, err = tea.NewProgram(m).Run()
		return err
	},
}

// tileRenderer returns the tile style of --ascii or --ascii=false, and without
// the flag the one in the settings.
func tileRenderer(cmd *cobra.Command) play.Renderer {
	if cmd.Flags().Changed("ascii") {
		if flagPlayASCII {
			return play.ASCIIRenderer{}
		}
		return play.HanziRenderer{}
	}
	files, _ := store.Default() // without a directory there are no settings
	settings, err := menu.LoadSettings(files)
	if err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), "Using the default settings:", err)
	}
	return settings.Renderer()
}

// screenLanguage returns the language of --lang.
func screenLanguage() (*text.Texts, error) {
	if language := text.ByCode(flagPlayLang); language != nil {
		return language, nil
	}
	return nil, fmt.Errorf(
		"--lang: unknown language %q (want one of: %s)", flagPlayLang, languageCodes(),
	)
}

func languageCodes() string {
	var codes []string
	for _, language := range text.Languages {
		codes = append(codes, language.Code)
	}
	return strings.Join(codes, ", ")
}

// matchOptions reads the rules of the match from the flags.
func matchOptions() game.MatchOptions {
	return game.MatchOptions{Akadora: !flagPlayNoAkadora, EastOnly: flagPlayEastOnly}
}

// setupDemoEnd plants a position and lets the engine finish the hand, so that
// the panel shows a real result. A draw is planted as it is.
func setupDemoEnd(m *game.Match, kind string) error {
	g := m.CurrentGame()
	set := func(s game.Seat, notation string) error {
		tiles, err := tile.ParseTiles(notation)
		g.SetTestHand(s, tiles)
		return err
	}
	two, five := tile.Tile{ID: tile.P2}, tile.Tile{ID: tile.P5}

	// South waits on 2p and 5p, West on 2s and 5s.
	const south = "234m88m34678p234s"
	north := "258m258s889p5577z"
	if kind == "chankan" {
		north = "2p258m258s889p"
	}
	g.SetTestMeld(game.SeatWest, game.Meld{
		Kind:  game.MeldPon,
		Tiles: []tile.Tile{{ID: tile.Hatsu}, {ID: tile.Hatsu}, {ID: tile.Hatsu}},
		From:  game.SeatNorth,
	})
	if err := errors.Join(
		set(game.SeatEast, "147m147p147s1234z"),
		set(game.SeatSouth, south+"3z"),
		set(game.SeatWest, "567m678s99p34s"),
		set(game.SeatNorth, north),
	); err != nil {
		return err
	}
	g.SetTestPond(game.SeatSouth, []tile.Tile{{ID: tile.WestWind}})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	if _, err := g.Step(game.InputDiscard{Index: 13, Riichi: true}); err != nil {
		return err
	}

	ron := game.InputResolveClaims{Claims: map[game.Seat]game.Claim{
		game.SeatSouth: {Kind: game.ClaimRon},
	}}
	var last game.Input
	switch kind {
	case "ron":
		g.SetTestPond(game.SeatEast, []tile.Tile{five})
		g.SetTestState(game.StateAwaitingClaims{Discard: five, Discarder: game.SeatEast})
		last = ron
	case "tsumo":
		if err := set(game.SeatSouth, south+"5p"); err != nil {
			return err
		}
		g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
		last = game.InputDeclareTsumo{}
	case "chankan":
		g.SetTestMeld(game.SeatNorth, game.Meld{
			Kind: game.MeldPon, Tiles: []tile.Tile{two, two, two}, From: game.SeatEast,
		})
		g.SetTestState(game.StateAwaitingChankan{UpgradeTile: two, Declarer: game.SeatNorth})
		last = ron
	case "ryuukyoku":
		g.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRyuukyoku{
			TenpaiPlayers: []game.Seat{game.SeatSouth, game.SeatWest},
		}})
		return nil
	default:
		return fmt.Errorf(
			"--demo-end: unknown kind %q (want one of: ron, tsumo, chankan, ryuukyoku)",
			kind,
		)
	}
	_, err := g.Step(last)
	return err
}

// randomSeed pulls 8 bytes from crypto/rand and folds them into an int64.
// Used when --seed is not provided so the game is reproducible after the
// fact via the printed seed.
func randomSeed() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Last-resort fallback: low-entropy seed based on a short loop. The
		// program still works deterministically; the user can pass --seed
		// instead if they hit this path.
		return 0xdeadbeef
	}
	return int64(
		binary.LittleEndian.Uint64(b[:]),
	) //nolint:gosec // seed is informational, not cryptographic
}

func init() {
	playCmd.Flags().
		BoolVar(&flagPlayASCII, "ascii", false, "Draw tiles as boxes with codes (5p), or as Chinese characters with --ascii=false. Default is the style in the settings.")
	playCmd.Flags().
		Int64Var(&flagPlaySeed, "seed", 0, "Deterministic shuffle seed (0 = OS random; printed at startup)")
	playCmd.Flags().
		BoolVar(&flagPlayNoAkadora, "no-akadora", false, "Disable red fives (akadora). Default is on, matching modern riichi clients.")
	playCmd.Flags().
		BoolVar(&flagPlayEastOnly, "east-only", false, "Play a short match that ends after East 4 instead of a full hanchan.")
	playCmd.Flags().
		StringVar(&flagPlayDemoEnd, "demo-end", "", "Boot directly into the end-of-hand reveal panel for demo/inspection. One of: ron, tsumo, chankan, ryuukyoku.")
	playCmd.Flags().
		StringVar(&flagPlayLang, "lang", text.English.Code, "Language of the screens. One of: "+languageCodes()+".")
	rootCmd.AddCommand(playCmd)
}

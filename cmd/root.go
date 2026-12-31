package cmd

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/benny123tw/mahjong-cli/internal/menu"
	"github.com/benny123tw/mahjong-cli/internal/store"
)

var rootCmd = &cobra.Command{
	Use:   "mahjong",
	Short: "Riichi mahjong tools",

	// main prints the error. Usage is available with --help.
	SilenceErrors: true,
	SilenceUsage:  true,

	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, _ []string) error {
		in, out := cmd.InOrStdin(), cmd.OutOrStdout()
		if !isTerminal(in) || !isTerminal(out) {
			return cmd.Help()
		}
		files, _ := store.Default() // the menu says when it cannot save
		m := menu.New(randomSeed, files)
		_, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out)).Run()
		printLastMatch(cmd, m)
		return err
	},
}

// printLastMatch prints what the player has to know after the menu has closed.
func printLastMatch(cmd *cobra.Command, m menu.Model) {
	if seed := m.Seed(); seed != 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "Seed: %d\n", seed)
	}
	if err := m.SaveError(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), "Your progress is not saved:", err)
	}
}

func isTerminal(stream any) bool {
	f, ok := stream.(term.File)
	return ok && term.IsTerminal(f.Fd())
}

func Execute(info BuildInfo) error {
	buildInfo = info
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(calcCmd)
	rootCmd.AddCommand(versionCmd)
}

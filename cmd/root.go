package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "mahjong",
	Short: "Riichi mahjong tools",

	// main prints the error. Usage is available with --help.
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute(info BuildInfo) error {
	buildInfo = info
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(calcCmd)
	rootCmd.AddCommand(versionCmd)
}

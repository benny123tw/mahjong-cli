package cmd

import (
	"os"
	"strings"
	"testing"
)

func TestRootPrintsTheHelpWithoutATerminal(t *testing.T) {
	stdout, stderr, err := runWithArgs(t, []string{})
	if err != nil || stderr != "" {
		t.Fatalf("err = %v, stderr = %q", err, stderr)
	}
	help, _, err := runWithArgs(t, []string{"--help"})
	t.Cleanup(func() { _ = rootCmd.Flags().Set("help", "false") })
	if err != nil {
		t.Fatal(err)
	}
	if stdout != help || !strings.Contains(help, "Available Commands:") {
		t.Errorf("got:\n%s\nwant the help text:\n%s", stdout, help)
	}
}

func TestUnknownCommand(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{"foo"})
	if want := `unknown command "foo" for "mahjong"`; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %s", err, want)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
}

func TestAFileIsNoTerminal(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if isTerminal(f) {
		t.Errorf("%s counts as a terminal", os.DevNull)
	}
}

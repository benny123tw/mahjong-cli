package cmd

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/benny123tw/mahjong-cli/internal/menu"
	"github.com/benny123tw/mahjong-cli/internal/store"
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

func TestTheRootSaysWhenTheMatchIsNotSaved(t *testing.T) {
	for name, tt := range map[string]struct {
		files  store.Store
		stderr string // the start of the line
	}{
		"saved":     {store.New(t.TempDir()), ""},
		"not saved": {store.Store{}, "Your progress is not saved: save match.json: "},
	} {
		t.Run(name, func(t *testing.T) {
			m := menu.New(func() int64 { return 7 }, tt.files)
			var updated tea.Model = m
			for range 2 { // New game, then Start
				updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			var stdout, stderr strings.Builder
			cmd := &cobra.Command{}
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			printLastMatch(cmd, m)
			if stdout.String() != "Seed: 7\n" {
				t.Errorf("stdout = %q, want only the seed", stdout.String())
			}
			got := stderr.String()
			lines := strings.Count(got, "\n")
			if !strings.HasPrefix(got, tt.stderr) || lines != min(1, len(tt.stderr)) {
				t.Errorf("stderr = %q, want one line with %q", got, tt.stderr)
			}
		})
	}
}

func TestTheMenuShowsOnlyTheVersionOfARelease(t *testing.T) {
	for version, want := range map[string]string{
		"0.3.0":                               "v0.3.0",
		"v0.3.0":                              "v0.3.0",
		"12.10.11":                            "v12.10.11",
		"0.3.0+dirty":                         "",
		"0.3.1-0.20270101094255-a48e7d9eb173": "",
		"0.3.1-snapshot":                      "",
		"(devel)":                             "",
		"unknown":                             "",
		"":                                    "",
	} {
		if got := releaseName(version); got != want {
			t.Errorf("releaseName(%q) = %q, want %q", version, got, want)
		}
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

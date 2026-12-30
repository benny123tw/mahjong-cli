package cmd

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "update golden files")

func runWithArgs(t *testing.T, args []string) (stdout, stderr string, err error) {
	t.Helper()
	flagSeat = "S"
	flagRound = "E"
	flagRiichi = false
	flagTsumo = false
	flagDora = nil
	flagUradora = nil

	var outBuf, errBuf bytes.Buffer
	rootCmd.SetOut(&outBuf)
	rootCmd.SetErr(&errBuf)
	rootCmd.SetArgs(args)
	err = rootCmd.Execute()
	return outBuf.String(), errBuf.String(), err
}

func compareGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("..", "testdata", "calc", "golden", name+".txt")
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s (run `go test -update` to create): %v", path, err)
	}
	if got != string(want) {
		t.Errorf(
			"output mismatch for %s\n--- got ---\n%s\n--- want ---\n%s",
			name,
			got,
			string(want),
		)
	}
}

func TestCalc_Golden_WinningHandSeatW(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{
		"calc", "1m2m3m4p5p6p7s8s9s1z1z2z2z2z",
		"--tsumo", "--seat", "W",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	compareGolden(t, "winning_seat_w_tsumo", stdout)
}

func TestCalc_Golden_TenpaiTanki(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{
		"calc", "1m2m3m4m5m6m7p8p9p1s2s3s1z",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	compareGolden(t, "tenpai_tanki", stdout)
}

func TestCalc_Golden_TenpaiNotShanten2(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{
		"calc", "1m2m3m4p5p6p7s8s9s4z5z6z7z",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	compareGolden(t, "shanten2_not_tenpai", stdout)
}

// Smoke-test hand from the discussion that triggered Group A. The hand
// 1m1m1m4m4m4m7m7m7m9m9m9m5m5m is four concealed triplets plus a 5m pair,
// tanki-ron on 5m — by full riichi rules that's Suuankou yakuman (the
// kan-aware Group D detector now fires; pre-Group-D this reported
// chinitsu + toitoi + sanankou as constituent normal-han yaku).
func TestCalc_Golden_SmokeTestChinitsuToitoiSanankou(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{
		"calc", "1m1m1m4m4m4m7m7m7m9m9m9m5m5m",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	compareGolden(t, "smoke_chinitsu_toitoi_sanankou", stdout)
}

func TestCalc_InvalidHand(t *testing.T) {
	_, _, err := runWithArgs(t, []string{
		"calc", "0z" + strings.Repeat("1m", 13),
	})
	if err == nil {
		t.Fatal("expected error for invalid hand")
	}
	if !strings.Contains(err.Error(), "parse hand") {
		t.Errorf("error = %v, want it to mention 'parse hand'", err)
	}
}

func TestCalc_NonWinningHandReportsItsDistance(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{"calc", "123m456p789s111z23z"})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if want := "Shanten: 0\nHand is not a winning shape.\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

// TestReadmeCalcExamples runs every calc example of the README, so that the
// documented commands keep working.
func TestReadmeCalcExamples(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for line := range strings.Lines(string(readme)) {
		command, comment, _ := strings.Cut(line, "#")
		args := strings.Fields(command)
		if len(args) < 3 || args[0] != "mahjong" || args[1] != "calc" {
			continue
		}
		ran++
		stdout, _, err := runWithArgs(t, args[1:])
		if err != nil {
			t.Errorf("%s: %v", command, err)
			continue
		}
		want := "Points:"
		if strings.Contains(comment, "13-tile") {
			want = "Machi: 1p, 3z"
		}
		if !strings.Contains(stdout, want) {
			t.Errorf("%s printed no %q:\n%s", command, want, stdout)
		}
	}
	if ran == 0 {
		t.Error("the README has no calc example")
	}
}

func TestUsageErrorIsReportedOnce(t *testing.T) {
	for _, args := range [][]string{{"calc", "123m"}, {"play", "extra"}} {
		stdout, stderr, err := runWithArgs(t, args)
		if err == nil {
			t.Errorf("%v: no error", args)
		}
		// main prints the returned error.
		if stdout+stderr != "" {
			t.Errorf("%v: cobra also printed %q", args, stdout+stderr)
		}
	}
}

func TestCalc_RejectsImpossibleIndicators(t *testing.T) {
	const h = "234m234p234s33z111p"
	five := strings.Fields(strings.Repeat("--dora 9s --dora 9m ", 2) + "--dora 8m")
	if _, _, err := runWithArgs(t, append([]string{"calc", h}, five...)); err != nil {
		t.Errorf("5 indicators: %v", err)
	}
	for name, flags := range map[string][]string{
		"6 indicators":           append([]string{"--dora", "7m"}, five...),
		"5 copies with the hand": {"--dora", "1p", "--uradora", "1p"},
	} {
		if _, _, err := runWithArgs(t, append([]string{"calc", h}, flags...)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestCalc_UradoraCountOnlyWithRiichi(t *testing.T) {
	args := []string{"calc", "234m234p234s33z111p", "--uradora", "9p"}
	for name, c := range map[string]struct {
		args     []string
		wantDora bool
	}{
		"without riichi": {args, false},
		"with riichi":    {append(args, "--riichi"), true},
	} {
		stdout, _, err := runWithArgs(t, c.args)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := strings.Contains(stdout, "Dora (3)"); got != c.wantDora {
			t.Errorf("%s: three dora shown = %v, want %v:\n%s", name, got, c.wantDora, stdout)
		}
	}
}

func TestCalc_ExplainsAWaitThatTheHandUsesUp(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{"calc", "1111m234p567p789s"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Shanten: 0\nMachi: (none, the hand holds every copy of its wait)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestCalc_YakumanShowsNoHanTotal(t *testing.T) {
	stdout, _, err := runWithArgs(t, []string{
		"calc", "19m19p19s1234567z1z", "--riichi", "--dora", "9m",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "Shanten: -1 (winning)\nYaku: Kokushi musou\n" +
		"Yakuman  Points: 32000 (non-dealer ron: 32000)\n"
	if stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

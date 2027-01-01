package play

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

func TestTileNamesFollowTheLanguageAndTheTiles(t *testing.T) {
	names := tiles(t, "5p0p1z7z")
	for _, tt := range []struct {
		renderer Renderer
		language *text.Texts
		want     string
	}{
		{HanziRenderer{}, &text.English, "5p 0p 1z 7z"},
		{ASCIIRenderer{}, &text.English, "5p 0p 1z 7z"},
		{HanziRenderer{}, &text.TraditionalChinese, "5筒 赤5筒 東 中"},
		{ASCIIRenderer{}, &text.TraditionalChinese, "5p 0p 1z 7z"},
	} {
		m := Model{renderer: tt.renderer}.WithLanguage(tt.language)
		got := make([]string, len(names))
		for i, x := range names {
			got[i] = m.tileName(x)
		}
		if got := strings.Join(got, " "); got != tt.want {
			t.Errorf("%T in %s: %q, want %q", tt.renderer, tt.language.Code, got, tt.want)
		}
	}
}

func TestEveryReasonAgainstARiichiHasAText(t *testing.T) {
	for _, tt := range []struct {
		name, hand, want string
		change           func(*game.Match)
	}{
		{"twice", tenpai + "9m", text.TraditionalChinese.RiichiTwice, func(m *game.Match) {
			m.CurrentGame().SetTestRiichiDeclared(HumanSeat, true)
		}},
		{"open hand", "123m1122p9s9m", text.TraditionalChinese.RiichiOpenHand, func(m *game.Match) {
			m.CurrentGame().SetTestMeld(HumanSeat, game.Meld{
				Kind: game.MeldPon, Tiles: tiles(t, "555s"), From: game.SeatEast,
			})
		}},
		{"not tenpai", noten + "9m", text.TraditionalChinese.RiichiNotTenpai, nil},
		{"no points", tenpai + "9m", text.TraditionalChinese.RiichiNoPoints, func(m *game.Match) {
			m.SetTestScore(HumanSeat, 900)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gm := game.NewMatch(1)
			g := gm.CurrentGame()
			g.SetTestHand(HumanSeat, tiles(t, tt.hand))
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			if tt.change != nil {
				tt.change(gm)
			}
			m := NewWithMatch(HanziRenderer{}, gm)
			m.cursor = len(m.Hand()) - 1
			english := pressKey(t, m, "r").ackText
			_, err := g.Step(game.InputDiscard{Index: m.cursor, Riichi: true})
			if err == nil || english != err.Error() {
				t.Errorf("English message = %q, the engine says %v", english, err)
			}
			if got := pressKey(
				t,
				m.WithLanguage(&text.TraditionalChinese),
				"r",
			).ackText; got != tt.want {
				t.Errorf("Chinese message = %q, want %q", got, tt.want)
			}
		})
	}
	m := Model{}.WithLanguage(&text.TraditionalChinese)
	if got := m.explainRiichi(
		game.ErrRiichiShortWall,
	); got != text.TraditionalChinese.RiichiShortWall {
		t.Errorf("short wall: message = %q", got)
	}
}

// englishWord does not match the codes of tiles and most keys, which have one
// letter.
var englishWord = regexp.MustCompile(`[A-Za-z]{2,}`)

func wantNoEnglish(t *testing.T, screen string) {
	t.Helper()
	for _, word := range englishWord.FindAllString(screen, -1) {
		if word != "Space" && word != "Enter" {
			t.Fatalf("%q is on the screen:\n%s", word, screen)
		}
	}
}

// TestAChineseHandShowsNoEnglish plays with random keys, so that it also sees the
// answers to keys that do nothing.
func TestAChineseHandShowsNoEnglish(t *testing.T) {
	keys := []string{"t", "r", "d", " ", "k", "p", "c", "2", "?", "h", "d"}
	for seed := range uint64(8) {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			t.Parallel()
			size := screenSize{renderers[seed%2], 64, 24, &text.TraditionalChinese}
			rng := rand.New(rand.NewPCG(seed, 1))
			m := size.show(NewWithMatch(size.renderer, game.NewMatch(int64(seed)+1)))
			for range 2000 {
				if m.isBotTurn() && rng.IntN(5) > 0 {
					updated, _ := m.Update(m.botTick())
					m = updated.(Model)
					continue
				}
				wantNoEnglish(t, plain(m.View().Content))
				if m.pendingTransition != nil {
					return
				}
				m = pressKey(t, m, keys[rng.IntN(len(keys))])
			}
			t.Fatal("the hand did not finish")
		})
	}
}

func TestChineseStandingsShowNoEnglish(t *testing.T) {
	chinese := &text.TraditionalChinese
	for want, tt := range map[string]struct {
		eastOnly     bool
		hand, points int
	}{
		chinese.ReasonHanchan:                    {false, 7, 25000},
		chinese.ReasonEastOnly:                   {true, 3, 25000},
		fmt.Sprintf(chinese.ReasonTobi, "下家（西）"): {false, 0, 500},
	} {
		t.Run(want, func(t *testing.T) {
			gm := game.NewMatchWithOptions(1, game.MatchOptions{EastOnly: tt.eastOnly})
			gm.SetTestHandIndex(tt.hand) // the dealer of a last hand is North
			gm.SetTestScore(game.SeatWest, tt.points)
			m := NewWithMatch(HanziRenderer{}, gm).WithLanguage(chinese)
			m = endHand(t, m, game.OutcomeRyuukyoku{
				TenpaiPlayers: []game.Seat{game.SeatEast, HumanSeat},
			})
			screen := plain(resize(pressKey(t, m, "enter"), 64, 24).View().Content)
			wantNoEnglish(t, screen)
			wantShown(t, screen, want, 1)
			wantShown(t, screen, " Q  "+chinese.KeyQuit, 1)
		})
	}
}

func TestAWinNamesTheYakuInTheLanguage(t *testing.T) {
	m, g := newTable(t)
	g.SetTestHand(HumanSeat, tiles(t, tenpai))
	g.SetTestPond(game.SeatEast, tiles(t, "9s"))
	g.SetTestRiichiDeclared(HumanSeat, true)
	g.SetTestState(game.StateAwaitingClaims{
		Discard: tile.New(tile.S9), Discarder: game.SeatEast,
	})
	m = pressKey(t, resize(m.WithLanguage(&text.TraditionalChinese), 80, 24), "r")
	screen := plain(m.View().Content)
	wantShown(t, screen, "立直", 1)
	wantShown(t, screen, "1 翻", 1)
}

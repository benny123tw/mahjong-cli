package play

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
)

type screenSize struct {
	renderer      Renderer
	width, height int
}

func (s screenSize) String() string {
	return fmt.Sprintf("%T/%dx%d", s.renderer, s.width, s.height)
}

// screenSizes has the smallest terminal of each tier.
var screenSizes = []screenSize{
	{UnicodeRenderer{}, 60, 20},
	{ASCIIRenderer{}, 64, 24},
	{UnicodeRenderer{}, 80, 24},
	{ASCIIRenderer{}, 80, 24},
	{UnicodeRenderer{}, 100, 30},
	{ASCIIRenderer{}, 100, 30},
	{UnicodeRenderer{}, 120, 36},
	{ASCIIRenderer{}, 120, 36},
}

// fitCase is a full table on a screen. The names of the seats have different
// lengths in each hand.
type fitCase struct {
	screenSize
	hand  int
	melds string // a key of meldSets
}

func (c fitCase) String() string {
	return fmt.Sprintf("%s/hand %d/%s", c.screenSize, c.hand, c.melds)
}

func fitCases(t *testing.T) []fitCase {
	t.Helper()
	var cases []fitCase
	for _, size := range screenSizes {
		for hand := range 4 {
			for melds := range meldSets(t, game.SeatEast) {
				cases = append(cases, fitCase{size, hand, melds})
			}
		}
	}
	return cases
}

var ansiStyle = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// wantFit checks the size of a screen and returns its text without styles.
func wantFit(t *testing.T, screen string, size screenSize) string {
	t.Helper()
	screen = ansiStyle.ReplaceAllString(screen, "")
	if h := lipgloss.Height(screen); h > size.height {
		t.Errorf("screen is %d rows high, the terminal %d", h, size.height)
	}
	for line := range strings.SplitSeq(screen, "\n") {
		if w := lipgloss.Width(line); w > size.width {
			t.Errorf("line is %d columns wide, the terminal %d: %q", w, size.width, line)
		}
	}
	return screen
}

// wantShown checks that the screen shows the text at least n times.
func wantShown(t *testing.T, screen, text string, n int) {
	t.Helper()
	if got := strings.Count(screen, text); got < n {
		t.Errorf("screen shows %q %d times, want at least %d", text, got, n)
	}
}

// face is how the renderer writes a tile, without the box.
func face(r Renderer, t tile.Tile) string {
	if _, ok := r.(ASCIIRenderer); ok {
		return t.String()
	}
	return strings.TrimSpace(r.Tile(t)[0])
}

// meldSets are examples of the melds that a seat can have.
func meldSets(t *testing.T, from game.Seat) map[string][]game.Meld {
	t.Helper()
	pon := game.Meld{Kind: game.MeldPon, Tiles: tiles(t, "555p"), From: from}
	chi := game.Meld{Kind: game.MeldChi, Tiles: tiles(t, "345p"), From: from}
	ankan := game.Meld{Kind: game.MeldKan, KanKind: game.KanAnkan, Tiles: tiles(t, "5555p")}
	return map[string][]game.Meld{
		"closed":  nil,
		"1 pon":   {pon},
		"1 ankan": {ankan},
		"2 melds": {pon, chi},
		"3 melds": {pon, chi, ankan},
		"4 melds": {pon, chi, pon, ankan},
	}
}

// fives counts the 5p in the melds.
func fives(melds []game.Meld) int {
	n := 0
	for _, meld := range melds {
		for _, x := range meld.Tiles {
			if x.ID == tile.P5 {
				n++
			}
		}
	}
	return n
}

// TestCentreKeepsAGapBeforeTheRightSeat covers the widest text of each row.
func TestCentreKeepsAGapBeforeTheRightSeat(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			gm := game.NewMatch(7)
			gm.SetTestHandIndex(4) // South 1
			g := gm.CurrentGame()
			g.SetTestHand(HumanSeat, tiles(t, "1111m2222m123p777z"))
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			for _, id := range []uint8{tile.M1, tile.M2} { // two more dora indicators
				if _, err := g.Step(game.InputDeclareAnkan{TileID: id}); err != nil {
					t.Fatal(err)
				}
			}
			g.SetTestRiichiDeclared(HumanSeat, true)
			m := NewWithMatch(size.renderer, gm)
			updated, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			m = updated.(Model)
			centre := ansiStyle.ReplaceAllString(m.renderCentreInfo(), "")
			_, width, _ := m.zones()
			for line := range strings.SplitSeq(centre, "\n") {
				if w := lipgloss.Width(line); w != width || !strings.HasSuffix(line, " ") {
					t.Errorf("%d of %d columns, without a gap at the end: %q", w, width, line)
				}
			}
			for _, want := range []string{"South 1", "25000", "Dora"} {
				wantShown(t, centre, want, 1)
			}
		})
	}
}

func TestPlayLayoutFitsLateInAHand(t *testing.T) {
	const discards = "123456789m1234p"
	hand := tiles(t, "1112223334447z6z")
	for _, c := range fitCases(t) {
		t.Run(c.String(), func(t *testing.T) {
			size, name := c.screenSize, c.melds
			m := tableInHand(t, size.renderer, c.hand)
			g := m.game
			var melds []game.Meld
			for s := range game.Seat(4) {
				g.SetTestPond(s, tiles(t, discards))
				g.SetTestRiichiDeclared(s, name == "closed")
				melds = meldSets(t, (s+1)%4)[name]
				for _, meld := range melds {
					g.SetTestMeld(s, meld)
				}
				g.SetTestHand(s, tiles(t, noten)[3*len(melds):])
			}
			held := hand[3*len(melds):]
			g.SetTestHand(HumanSeat, held)
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			updated, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			m = updated.(Model)
			wantFit(t, m.renderLayout(), size)

			// The footer is three rows high with a message and the waits.
			m = pressKey(t, m, "?")
			m.ackText = "discard: only the drawn tile after riichi"
			screen := wantFit(t, m.renderLayout(), size)
			wantShown(t, screen, "25000", 5) // the status line and four seats
			wantShown(t, screen, "+1 earlier", 4)
			wantShown(t, screen, "Quit", 1)
			wantShown(t, screen, "Wait:", 1)
			wantShown(t, screen, m.ackText, 1)
			if name == "closed" {
				wantShown(t, screen, ansiStyle.ReplaceAllString(m.badge("riichi"), ""), 4)
			}
			want := map[string]int{}
			for _, h := range held {
				want[face(size.renderer, h)]++
			}
			for _, d := range tiles(t, discards)[1:] {
				want[face(size.renderer, d)] += 4
			}
			for f, n := range want {
				wantShown(t, screen, f, n)
			}
			seats := 4
			if len(melds) > 2 {
				seats = 1 // the other seats fold some of them
			}
			wantShown(
				t,
				screen,
				face(size.renderer, tile.Tile{ID: tile.P5}),
				seats*fives(melds),
			)
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

func TestEndPanelFitsTheTerminal(t *testing.T) {
	win := tiles(t, "9s")[0]
	result := &calc.Result{
		YakuMatches: []yaku.Match{
			{Name: "Riichi", Han: 1},
			{Name: "Ippatsu", Han: 1},
			{Name: "Pinfu", Han: 1},
			{Name: "Iipeikou", Han: 1},
			{Name: "Sanshoku Doujun", Han: 2},
		},
		DoraHan: 4, Han: 10, Fu: 30,
		Award: score.Compute(10, 30, false, false, false),
	}
	outcomes := map[string]game.Outcome{
		"ron": game.OutcomeRon{
			Winner: game.SeatSouth, Loser: game.SeatEast, Tile: win, Result: result,
		},
		"tsumo": game.OutcomeTsumo{Winner: game.SeatSouth, Tile: win, Result: result},
		"ryuukyoku": game.OutcomeRyuukyoku{
			TenpaiPlayers: []game.Seat{game.SeatSouth, game.SeatWest},
		},
	}
	concealed := tiles(t, "111222333444z9s")
	for _, c := range fitCases(t) {
		for kind, outcome := range outcomes {
			t.Run(c.String()+"/"+kind, func(t *testing.T) {
				size, name := c.screenSize, c.melds
				gm := game.NewMatch(7)
				gm.SetTestHandIndex(c.hand)
				g := gm.CurrentGame()
				var melds []game.Meld
				for s := range game.Seat(4) {
					melds = meldSets(t, (s+1)%4)[name]
					for _, meld := range melds {
						g.SetTestMeld(s, meld)
					}
					g.SetTestHand(s, concealed[3*len(melds):])
				}
				if kind == "tsumo" {
					held := slices.Clone(concealed[3*len(melds):])
					g.SetTestHand(game.SeatSouth, append(held, win))
				}
				g.SetTestRiichiDeclared(game.SeatSouth, true) // for the ura-dora line
				g.SetTestState(game.StateRoundOver{Outcome: outcome})
				m := NewWithMatch(size.renderer, gm)
				updated, _ := m.Update(
					tea.WindowSizeMsg{Width: size.width, Height: size.height},
				)
				screen := wantFit(t, updated.(Model).renderEndPanel(), size)

				wantShown(t, screen, endPanelFooter, 1)
				m = updated.(Model)
				for s := range game.Seat(4) {
					wantShown(t, screen, m.windName(s), 2) // the hand and the points
					points := fmt.Sprintf(
						"%d (→%d)",
						m.pendingTransition.Deltas[s],
						m.pendingTransition.NewTotals[s],
					)
					wantShown(t, screen, points, 1)
				}
				wantShown(t, screen, humanMark, 2)
				want := map[string]int{}
				for _, h := range concealed[3*len(melds):] {
					want[face(size.renderer, h)] += 4
				}
				if kind != "ryuukyoku" {
					want[face(size.renderer, win)]++
				}
				for f, n := range want {
					wantShown(t, screen, f, n)
				}
				wantShown(
					t,
					screen,
					face(size.renderer, tile.Tile{ID: tile.P5}),
					4*fives(melds),
				)
				if kind == "ryuukyoku" {
					wantShown(t, screen, "tenpai", 2)
					wantShown(t, screen, "noten", 2)
				} else {
					wantShown(t, "\n"+screen, "\nWIN ", 1)
					wantShown(t, screen, "Ura-dora: ", 1)
					wantShown(t, screen, "Han 10 · Fu 30 · Base", 1)
					for _, y := range result.YakuMatches {
						wantShown(t, strings.Join(strings.Fields(screen), " "), y.Name, 1)
					}
					wantShown(t, screen, "Dora 4", 1)
				}
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
	}
}

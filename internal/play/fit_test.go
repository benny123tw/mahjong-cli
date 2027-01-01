package play

import (
	"fmt"
	"os"
	"os/exec"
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
	"github.com/benny123tw/mahjong-cli/internal/text"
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
	{HanziRenderer{}, 64, 24},
	{ASCIIRenderer{}, 64, 24},
	{HanziRenderer{}, 80, 24},
	{ASCIIRenderer{}, 80, 24},
	{HanziRenderer{}, 100, 30},
	{ASCIIRenderer{}, 100, 30},
	{HanziRenderer{}, 120, 36},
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

// handForm is the text of a tile in a hand.
func handForm(r Renderer, x tile.Tile) string {
	if _, ok := r.(ASCIIRenderer); ok {
		return "┌──┐\n│" + x.String() + "│\n└──┘"
	}
	edge, _ := cardEdges()
	if x.IsHonor() {
		return edge + honorName(x) + " \n" + edge + "   "
	}
	number := string([]rune("一二三四五六七八九")[x.Rank()-1])
	return edge + number + " \n" + edge + suitName(x) + " "
}

// smallForm is the text of a tile in a pond.
func smallForm(r Renderer, x tile.Tile) string {
	if _, ok := r.(ASCIIRenderer); ok {
		return "[" + x.String() + "]"
	}
	edge, _ := cardEdges()
	if x.IsHonor() {
		return edge + honorName(x) + " "
	}
	return fmt.Sprintf("%s%d%s", edge, x.Rank(), suitName(x))
}

// wideSetting is the variable for terminals that draw ambiguous characters, such
// as ▏, two columns wide.
const wideSetting = "RUNEWIDTH_EASTASIAN"

// cardEdges are the left edges of a card and of a selected card.
func cardEdges() (edge, selected string) {
	if os.Getenv(wideSetting) == "1" {
		return "|", ">"
	}
	return "▏", "▌"
}

func honorName(x tile.Tile) string { return string([]rune("東南西北白發中")[x.Rank()-1]) }
func suitName(x tile.Tile) string  { return string([]rune("萬筒索")[x.Suit()]) }

type place struct{ row, col int }

// places returns where the screen shows the block. Every row of the block has to
// be there, one below the other in the same columns.
func places(screen, block string) []place {
	rows, want := strings.Split(plain(screen), "\n"), strings.Split(block, "\n")
	var found []place
	for y, row := range rows {
		for x := range row {
			if !strings.HasPrefix(row[x:], want[0]) {
				continue
			}
			col := lipgloss.Width(row[:x])
			if showsAt(rows[y:], want, col) {
				found = append(found, place{y, col})
			}
		}
	}
	return found
}

func showsAt(rows, want []string, col int) bool {
	for i, text := range want {
		if i >= len(rows) || !strings.HasPrefix(fromColumn(rows[i], col), text) {
			return false
		}
	}
	return true
}

// fromColumn returns the part of a row that starts in the column, or "" when no
// character starts there.
func fromColumn(row string, col int) string {
	for i, r := range row {
		if col == 0 {
			return row[i:]
		}
		col -= lipgloss.Width(string(r))
	}
	return ""
}

// handTiles returns where the screen shows a tile in the hand form, selected or
// not.
func handTiles(screen string, r Renderer, x tile.Tile) []place {
	edge, selected := cardEdges()
	return places(strings.ReplaceAll(screen, selected, edge), handForm(r, x))
}

// smallTiles returns where the screen shows a tile in the small form. The first
// row of an honor in a hand looks the same and does not count.
func smallTiles(screen string, r Renderer, x tile.Tile) []place {
	inHand := handTiles(screen, r, x)
	return slices.DeleteFunc(places(screen, smallForm(r, x)), func(p place) bool {
		return slices.Contains(inHand, p)
	})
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

// wantFives checks that the melds on the screen show at least n of the 5p, in
// one form or the other.
func wantFives(t *testing.T, screen string, r Renderer, n int) {
	t.Helper()
	five := tile.New(tile.P5)
	got := len(handTiles(screen, r, five)) + len(smallTiles(screen, r, five))
	if got < n {
		t.Errorf("%d 5p in melds, want at least %d", got, n)
	}
}

func countTiles(tiles []tile.Tile) map[tile.Tile]int {
	counts := map[tile.Tile]int{}
	for _, x := range tiles {
		counts[x]++
	}
	return counts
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
			_, width := m.zones()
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
			for x, n := range countTiles(held) {
				if got := len(handTiles(screen, size.renderer, x)); got != n {
					t.Errorf("%d %s in hands, want %d", got, x, n)
				}
			}
			for x, n := range countTiles(tiles(t, discards)[1:]) {
				// The melds have some of these tiles too.
				if got := len(smallTiles(screen, size.renderer, x)); got < 4*n {
					t.Errorf("%d %s in ponds, want at least %d", got, x, 4*n)
				}
			}
			seats := 4
			if len(melds) > 2 {
				seats = 1 // the other seats fold some of them
			}
			wantFives(t, screen, size.renderer, seats*fives(melds))
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

// TestCardsFitWithWideAmbiguousCharacters runs the two tests around it in a new
// process, because lipgloss reads the setting only when the program starts.
func TestCardsFitWithWideAmbiguousCharacters(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.v",
		"-test.run=^(TestPlayLayoutFitsLateInAHand|TestEndPanelFitsTheTerminal)$/HanziRenderer")
	cmd.Env = append(os.Environ(), wideSetting+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, name := range []string{"TestPlayLayoutFitsLateInAHand", "TestEndPanelFitsTheTerminal"} {
		if !strings.Contains(string(out), "--- PASS: "+name+"/play.HanziRenderer/64x24") {
			t.Errorf("%s did not run for the cards", name)
		}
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

				wantShown(t, screen, text.English.AnyKey, 1)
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
				wantShown(t, screen, text.English.You, 2)
				for x, n := range countTiles(concealed[3*len(melds):]) {
					n *= 4
					if x == win && kind != "ryuukyoku" {
						n++
					}
					if got := len(handTiles(screen, size.renderer, x)); got != n {
						t.Errorf("%d %s in hands, want %d", got, x, n)
					}
				}
				wantFives(t, screen, size.renderer, 4*fives(melds))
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

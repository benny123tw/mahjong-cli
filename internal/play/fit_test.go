package play

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/paint"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// screenSize is a terminal and what the screen looks like in it.
type screenSize struct {
	renderer      Renderer
	width, height int
	language      *text.Texts
}

func (s screenSize) String() string {
	return fmt.Sprintf("%T/%dx%d/%s", s.renderer, s.width, s.height, s.language.Code)
}

// show returns the model in this terminal.
func (s screenSize) show(m Model) Model {
	m.renderer = s.renderer
	return resize(m.WithLanguage(s.language), s.width, s.height)
}

// screenSizes has the smallest terminal, the usual one, one with the hands at the sides, and
// one with the panel beside the table. Each one comes in both tile styles and in every
// language.
var screenSizes = func() (sizes []screenSize) {
	for _, size := range [][2]int{{minWidth, minHeight}, {80, 24}, {100, 30}, {120, 36}} {
		for _, renderer := range renderers {
			for _, language := range text.Languages {
				sizes = append(sizes, screenSize{renderer, size[0], size[1], language})
			}
		}
	}
	return sizes
}()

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

// wantFit checks that the screen of the model fills the terminal, and returns its text
// without styles.
func wantFit(t *testing.T, m Model, size screenSize) string {
	t.Helper()
	screen := plain(m.View().Content)
	if h := lipgloss.Height(screen); h != size.height {
		t.Errorf("screen is %d rows high, the terminal %d", h, size.height)
	}
	for line := range strings.SplitSeq(screen, "\n") {
		if w := lipgloss.Width(line); w != size.width {
			t.Errorf("line is %d columns wide, the terminal %d: %q", w, size.width, line)
		}
	}
	return screen
}

// rail returns the text of the rows below the table.
func rail(m Model) string {
	s := m.draw()
	return strings.Join(strings.Split(plain(s.String()), "\n")[s.railRow:], "\n")
}

// keyNames returns the names of the keys, such as "D R T".
func keyNames(keys []paint.Key) string {
	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = key.Name
	}
	return strings.Join(names, " ")
}

// wantShown checks that the screen shows the text at least n times.
func wantShown(t *testing.T, screen, text string, n int) {
	t.Helper()
	if got := strings.Count(screen, text); got < n {
		t.Errorf("screen shows %q %d times, want at least %d", text, got, n)
	}
}

// handText is the text of a tile in a hand.
func handText(r Renderer, x tile.Tile) string {
	edge := paint.Mark.Edge
	if _, ok := r.(ASCIIRenderer); ok {
		return edge + x.String() + " \n" + edge + "   "
	}
	if x.IsHonor() {
		return edge + honorName(x) + " \n" + edge + "   "
	}
	number := string([]rune("一二三四五六七八九")[x.Rank()-1])
	return edge + number + " \n" + edge + suitName(x) + " "
}

// smallText is the text of a tile in a pond.
func smallText(r Renderer, x tile.Tile) string {
	edge := paint.Mark.Edge
	if _, ok := r.(ASCIIRenderer); ok {
		return edge + x.String() + " "
	}
	if x.IsHonor() {
		return edge + honorName(x) + " "
	}
	return fmt.Sprintf("%s%d%s", edge, x.Rank(), suitName(x))
}

// wideSetting is the variable for terminals that draw ambiguous characters, such
// as ▏, two columns wide.
const wideSetting = "RUNEWIDTH_EASTASIAN"

func honorName(x tile.Tile) string { return string([]rune("東南西北白發中")[x.Rank()-1]) }
func suitName(x tile.Tile) string  { return string([]rune("萬筒索")[x.Suit()]) }

type place struct{ row, col int }

// places returns where the screen shows the block. Every row of the block has to
// be there, one below the other in the same columns.
func places(screen, block string) []place {
	rows, want := strings.Split(plain(screen), "\n"), strings.Split(block, "\n")
	var found []place
	for y, row := range rows {
		for x := 0; ; x++ {
			next := strings.Index(row[x:], want[0])
			if next < 0 {
				break
			}
			x += next
			if col := lipgloss.Width(row[:x]); showsAt(rows[y:], want, col) {
				found = append(found, place{y, col})
				x += len(want[0]) - 1 // the next one does not share a column with it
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

// handTiles returns where the screen shows a tile in the form that it has in a hand.
func handTiles(screen string, r Renderer, x tile.Tile) []place {
	return places(screen, handText(r, x))
}

// smallTiles returns where the screen shows a tile in the small form, also one with the
// mark of a riichi. The first row of a tile in a hand can look the same and does not count.
func smallTiles(screen string, r Renderer, x tile.Tile) []place {
	screen = strings.ReplaceAll(screen, paint.Mark.Bar, paint.Mark.Edge)
	inHand := handTiles(screen, r, x)
	return slices.DeleteFunc(places(screen, smallText(r, x)), func(p place) bool {
		return slices.Contains(inHand, p)
	})
}

// wantTiles checks that the screen shows exactly these tiles in the small form.
func wantTiles(t *testing.T, screen string, r Renderer, want []tile.Tile) {
	t.Helper()
	for text, n := range faces(smallText, r, want) {
		if got := len(smallTiles(screen, r, n.tile)); got != n.count {
			t.Errorf("%d small %s, want %d", got, text, n.count)
		}
	}
}

// wantHand checks that the screen shows exactly these tiles in the form of a hand.
func wantHand(t *testing.T, screen string, r Renderer, want []tile.Tile) {
	t.Helper()
	for text, n := range faces(handText, r, want) {
		if got := len(handTiles(screen, r, n.tile)); got != n.count {
			t.Errorf("%d in a hand, want %d of\n%s", got, n.count, text)
		}
	}
}

// faceCount is a tile with a text, and how many of the tiles have this text.
type faceCount struct {
	tile  tile.Tile
	count int
}

// faces counts the tiles by their text, with 0 for the ones that are missing. Only the
// style of a Chinese red five is different from a normal one.
func faces(
	form func(Renderer, tile.Tile) string, r Renderer, tiles []tile.Tile,
) map[string]faceCount {
	counts := map[string]faceCount{}
	for _, x := range allTiles() {
		if _, ok := counts[form(r, x)]; !ok {
			counts[form(r, x)] = faceCount{tile: x}
		}
	}
	for _, x := range tiles {
		n := counts[form(r, x)]
		n.count++
		counts[form(r, x)] = n
	}
	return counts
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

// meldTiles returns all tiles of the melds.
func meldTiles(melds []game.Meld) []tile.Tile {
	var all []tile.Tile
	for _, meld := range melds {
		all = append(all, meld.Tiles...)
	}
	return all
}

func countTiles(tiles []tile.Tile) map[tile.Tile]int {
	counts := map[tile.Tile]int{}
	for _, x := range tiles {
		counts[x]++
	}
	return counts
}

func TestPlayScreenFitsLateInAHand(t *testing.T) {
	const discards = "123456789m1234p"
	hand := tiles(t, "1112223334447z6z")
	for _, c := range fitCases(t) {
		t.Run(c.String(), func(t *testing.T) {
			t.Parallel()
			size, name := c.screenSize, c.melds
			m := tableInHand(t, size.renderer, c.hand)
			g := m.game
			small := g.DoraIndicators()
			var melds []game.Meld
			for s := range game.Seat(4) {
				g.SetTestPond(s, tiles(t, discards))
				g.SetTestRiichiDeclared(s, name == "closed")
				melds = meldSets(t, (s+1)%4)[name]
				for _, meld := range melds {
					g.SetTestMeld(s, meld)
				}
				g.SetTestHand(s, tiles(t, noten)[3*len(melds):])
				small = append(append(small, tiles(t, discards)...), meldTiles(melds)...)
			}
			held := hand[3*len(melds):]
			g.SetTestHand(HumanSeat, held)
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			m = size.show(m)
			m.ackText = size.language.DiscardOnlyDrawn
			screen := wantFit(t, m, size)
			wantShown(t, screen, m.ackText, 1)
			wantTiles(t, screen, size.renderer, small)
			wantHand(t, screen, size.renderer, held)
			wantShown(t, screen, "25000", 4)
			wantShown(t, screen, m.handName(), 2) // above the table and in its middle
			wantShown(t, screen, size.language.KeyQuit, 1)
			if name == "closed" {
				wantShown(t, screen, paint.Mark.Dot, 4) // the sticks
			}

			// The message of a key press is in place of the waits until the next one.
			m = pressKey(t, m, "?")
			screen = wantFit(t, m, size)
			start := notTenpai(size.language)
			if waits, _, _ := m.waits(); len(waits) > 0 {
				start = size.language.Waits + " " + paint.Mark.Edge
			}
			wantShown(t, screen, start, 1)
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

// notTenpai returns the start of the line for a hand without waits.
func notTenpai(language *text.Texts) string {
	start, _, _ := strings.Cut(language.NotTenpai, "%")
	return start
}

// TestALongPondCountsItsOldestDiscards covers a hand in which others called a lot. A pond
// that has no room for all of its tiles shows how many are missing.
func TestALongPondCountsItsOldestDiscards(t *testing.T) {
	discards := tiles(t, "123456789p123456789s123456m") // more than a wall has for one seat
	hidden := regexp.MustCompile(`\+(\d+)`)
	for _, size := range screenSizes {
		for name, melds := range meldSets(t, HumanSeat) {
			t.Run(size.String()+"/"+name, func(t *testing.T) {
				m, g := newTable(t)
				for s := range game.Seat(4) {
					g.SetTestPond(s, discards)
					for _, meld := range melds {
						g.SetTestMeld(s, meld)
					}
				}
				g.SetTestHand(HumanSeat, tiles(t, noten)[3*len(melds):])
				screen := wantFit(t, size.show(m), size)
				missing := 0
				for _, match := range hidden.FindAllStringSubmatch(screen, -1) {
					n, err := strconv.Atoi(match[1])
					if err != nil {
						t.Fatal(err)
					}
					missing += n
				}
				shown := 0
				for _, face := range faces(smallText, size.renderer, nil) {
					shown += len(smallTiles(screen, size.renderer, face.tile))
				}
				shown -= len(g.DoraIndicators()) + 4*len(meldTiles(melds))
				if shown+missing != 4*len(discards) {
					t.Errorf("%d discards and %d more, want %d", shown, missing, 4*len(discards))
				}
				for _, x := range discards[len(discards)-3:] {
					if got := len(smallTiles(screen, size.renderer, x)); got < 4 {
						t.Errorf("%d of the newest %s, want 4", got, x)
					}
				}
				if t.Failed() {
					t.Log("\n" + screen)
				}
			})
		}
	}
}

// TestTableFitsWithFiveDoraIndicators covers the longest first row. One seat has all four
// kans, and the others have open melds.
func TestTableFitsWithFiveDoraIndicators(t *testing.T) {
	sets := meldSets(t, game.SeatEast)
	pon := sets["1 pon"][0]
	others := map[string][]game.Meld{
		"closed": nil, "2 melds": sets["2 melds"], "3 melds": append(sets["2 melds"], pon),
	}
	for _, size := range screenSizes {
		for name, melds := range others {
			for _, owner := range []game.Seat{HumanSeat, game.SeatNorth} {
				t.Run(fmt.Sprintf("%s/%s/%d", size, name, owner), func(t *testing.T) {
					t.Parallel()
					m := size.show(NewWithMatch(size.renderer, fourKans(t, owner, melds)))
					m.peekVisible = true
					screen := wantFit(t, m, size)

					small := m.game.DoraIndicators()
					if len(small) != 5 {
						t.Errorf("%d dora indicators, want 5", len(small))
					}
					rows := strings.Split(screen, "\n")
					for _, want := range []string{
						m.handName(),
						fmt.Sprintf(size.language.Honba, 12), fmt.Sprintf(size.language.Sticks, 4),
						fmt.Sprintf(size.language.Wall, m.game.Wall().LiveRemaining()),
					} {
						wantShown(t, rows[0], want, 1)
					}
					dora := strings.Join(rows[:3], "\n") // the panel has them in the third row
					wantShown(t, dora, size.language.Dora, 1)
					for x, n := range countTiles(small) {
						if got := len(smallTiles(dora, size.renderer, x)); got < n {
							t.Errorf("%d indicators %s, want %d", got, x, n)
						}
					}
					for s := range game.Seat(4) {
						small = append(small, m.Pond(s)...)
						small = append(small, meldTiles(m.game.Melds(s))...)
					}
					waits, _, _ := m.waits()
					small = append(small, waits...)
					wantTiles(t, screen, size.renderer, small)
					if t.Failed() {
						t.Log("\n" + screen)
					}
				})
			}
		}
	}
}

// fourKans returns a match late in South 4. The owner has four kans, and the
// other opponents have the melds.
func fourKans(t *testing.T, owner game.Seat, melds []game.Meld) *game.Match {
	t.Helper()
	gm := game.NewMatch(7)
	gm.SetTestHandIndex(7)
	gm.SetTestHonba(12)
	gm.SetTestRiichiSticks(4)
	g := gm.CurrentGame()
	g.SetTestHand(HumanSeat, tiles(t, "1112223334447z"))
	for s := range game.Seat(4) {
		g.SetTestPond(s, tiles(t, "123456789m1234p"))
		if s == owner || s == HumanSeat {
			continue
		}
		g.SetTestHand(s, tiles(t, noten)[3*len(melds):])
		g.SetTestRiichiDeclared(s, len(melds) == 0)
		for _, meld := range melds {
			g.SetTestMeld(s, meld)
		}
	}
	g.SetTestState(game.StateAwaitingDiscard{Player: owner})
	for _, four := range []string{"6666m", "7777m", "8888m", "9999m"} {
		kan := tiles(t, four)
		g.SetTestHand(owner, append(kan, tile.New(tile.EastWind)))
		if _, err := g.Step(game.InputDeclareAnkan{TileID: kan[0].ID}); err != nil {
			t.Fatal(err)
		}
	}
	return gm
}

// TestThirteenWaitsFit covers the longest line with waits.
func TestThirteenWaitsFit(t *testing.T) {
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(HumanSeat, tiles(t, "19m19p19s1234567z0m"))
			g.SetTestState(game.StateAwaitingDiscard{Player: HumanSeat})
			m = size.show(m)
			m.peekVisible = true
			m.cursor = 13
			wantFit(t, m, size)
			line := rail(m)
			wantShown(t, line, size.language.Waits, 1)
			wantTiles(t, line, size.renderer, tiles(t, "19m19p19s1234567z"))
			after := fmt.Sprintf(size.language.After, m.tileName(tile.NewRed(tile.M5)))
			if got := strings.Contains(line, after); got != (size.width > minWidth) {
				t.Errorf("shows %q = %v, on %d columns:\n%s", after, got, size.width, line)
			}
		})
	}
}

// TestCardsFitWithWideAmbiguousCharacters runs the tests of the screens in a new
// process, because lipgloss reads the setting only when the program starts.
func TestCardsFitWithWideAmbiguousCharacters(t *testing.T) {
	wideTests := []string{
		"TestPlayScreenFitsLateInAHand", "TestEndPanelFitsTheTerminal",
		"TestGuideShowsEveryYakuOnEveryTerminal", "TestSelectedTileIsOneRowHigher",
		"TestUraDoraOfFourKansFits", "TestSideHandsShowInEveryTerminal",
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.v",
		"-test.run=^("+strings.Join(wideTests, "|")+")$/HanziRenderer")
	cmd.Env = append(os.Environ(), wideSetting+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, name := range wideTests {
		if !strings.Contains(string(out), "--- PASS: "+name+"/play.HanziRenderer/64x24/zh-TW") {
			t.Errorf("%s did not run for the cards", name)
		}
	}
}

// TestUraDoraOfFourKansFits covers the longest row below the name of the winner, beside the
// points of every length.
func TestUraDoraOfFourKansFits(t *testing.T) {
	for _, size := range screenSizes {
		for _, total := range []int{1000, 18000, 144000} {
			for _, winner := range []game.Seat{HumanSeat, game.SeatWest} {
				t.Run(fmt.Sprintf("%s/%d/%d", size, total, winner), func(t *testing.T) {
					gm := fourKans(t, winner, nil)
					g := gm.CurrentGame()
					for s := range game.Seat(4) { // only the winner has an ura-dora
						g.SetTestRiichiDeclared(s, s == winner)
					}
					result := &calc.Result{Award: score.Award{Total: total}}
					m := size.show(endHand(t, NewWithMatch(size.renderer, gm), game.OutcomeRon{
						Winner: winner, Loser: game.SeatEast, Tile: tile.New(tile.EastWind),
						Result: result,
					}))
					screen := wantFit(t, m, size)
					at := places(screen, size.language.UraDora)
					if len(at) != 1 {
						t.Fatalf("the ura-dora is %d times on the panel:\n%s", len(at), screen)
					}
					row := strings.Split(screen, "\n")[at[0].row]
					row = fromColumn(row, at[0].col+lipgloss.Width(size.language.UraDora))
					ura := g.UradoraIndicators(winner)
					if len(ura) != 5 {
						t.Fatalf("%d indicators, want 5", len(ura))
					}
					wantTiles(t, row, size.renderer, ura)

					end := lipgloss.Width(size.language.UraDora) + 1 + len(ura)*tileWidth
					rest := fromColumn(row, end-lipgloss.Width(size.language.UraDora))
					if strings.Contains(rest, "▀") {
						return // large digits
					}
					wantShown(t, rest, strconv.Itoa(total)+" "+size.language.Points, 1)
					if size.width > minWidth && paint.Blocks {
						t.Errorf("there is room for large digits:\n%s", screen)
					}
				})
			}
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
			{Name: "Sanshoku doujun", Han: 2},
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
				t.Parallel()
				size, name := c.screenSize, c.melds
				gm := game.NewMatch(7)
				gm.SetTestHandIndex(c.hand)
				g := gm.CurrentGame()
				dora, hands := g.DoraIndicators(), []tile.Tile(nil)
				for s := range game.Seat(4) {
					melds := meldSets(t, (s+1)%4)[name]
					for _, meld := range melds {
						g.SetTestMeld(s, meld)
					}
					held := slices.Clone(concealed[3*len(melds):])
					g.SetTestHand(s, held)
					if s == game.SeatSouth && kind == "tsumo" {
						g.SetTestHand(s, append(held, win))
					}
					if s != game.SeatSouth || kind == "ryuukyoku" {
						hands = append(append(hands, held...), meldTiles(melds)...)
					}
				}
				g.SetTestRiichiDeclared(game.SeatSouth, true) // for the ura-dora
				g.SetTestState(game.StateRoundOver{Outcome: outcome})
				m := size.show(NewWithMatch(size.renderer, gm))
				screen := wantFit(t, m, size)
				t.Cleanup(func() {
					if t.Failed() {
						t.Log("\n" + screen)
					}
				})
				wantShown(t, screen, size.language.KeyNextHand, 1)
				for s := range game.Seat(4) {
					points := strconv.Itoa(m.pendingTransition.NewTotals[s])
					wantShown(t, screen, m.playerMark(s), 1)
					wantShown(t, screen, points, 1)
					if delta := m.pendingTransition.Deltas[s]; delta != 0 {
						wantShown(t, screen, fmt.Sprintf("%+d ", delta), 1)
					}
				}
				if kind == "ryuukyoku" {
					wantTiles(t, screen, size.renderer, append(dora, hands...))
					wantShown(t, screen, size.language.Tenpai, 2)
					wantShown(t, screen, size.language.Noten, 2)
					return
				}

				shown := slices.Concat(
					dora, g.UradoraIndicators(game.SeatSouth), meldTiles(g.Melds(game.SeatSouth)),
				)
				wantShown(t, screen, size.language.UraDora, 1)
				wantHand(t, screen, size.renderer,
					append(slices.Clone(concealed[3*len(g.Melds(game.SeatSouth)):]), win))
				for _, y := range result.YakuMatches {
					wantShown(t, screen, size.language.YakuName(y.Name), 1)
				}
				wantShown(t, screen, size.language.Dora, 2) // the indicators and the han
				wantShown(t, screen, fmt.Sprintf(size.language.HanFu, 10, 30), 1)
				wantShown(t, screen, size.language.Limits[2], 1)
				if !paint.Blocks {
					wantShown(t, screen, "16000 "+size.language.Points, 1)
				}
				if !strings.Contains(screen, "V "+size.language.KeyHands) {
					wantTiles(t, screen, size.renderer, append(shown, hands...))
					return
				}
				wantTiles(t, screen, size.renderer, shown)
				screen = wantFit(t, pressKey(t, m, "v"), size)
				wantTiles(t, screen, size.renderer, append(shown, hands...))
			})
		}
	}
}

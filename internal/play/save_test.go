package play

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// position describes the match on the screen. A restored match must have the
// same one. It leaves out the outcome of a finished hand, which holds a pointer;
// the event log and the points tell the same.
func position(m Model) string {
	var b strings.Builder
	state := m.game.State()
	if _, over := state.(game.StateRoundOver); over {
		state = nil
	}
	fmt.Fprintf(
		&b, "hand %d, honba %d, points %v, %d riichi sticks, finished %v, panel %v\n%T %v\n",
		m.match.HandIndex(), m.match.Honba(), m.match.Scores(), m.match.RiichiSticks(),
		m.match.IsFinished(), m.pendingTransition != nil, state, state,
	)
	g := m.game
	fmt.Fprintf(&b, "wall %d, dora %v\n", g.Wall().LiveRemaining(), g.DoraIndicators())
	for s := range game.Seat(4) {
		fmt.Fprintln(&b, g.Hand(s), g.Discards(s), g.Melds(s), g.Discarded(s))
	}
	return b.String() + strings.Join(g.EventLog(), "\n")
}

// saveAndRestore sends the save through JSON, the way it goes to a file.
func saveAndRestore(t *testing.T, m Model) (Model, SavedMatch) {
	t.Helper()
	saved, ok := m.Saved()
	if !ok {
		t.Fatal("there is nothing to save")
	}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var loaded SavedMatch
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded != saved {
		t.Fatalf("JSON changed the save from %+v to %+v", saved, loaded)
	}
	if m.pendingTransition == nil &&
		(loaded.Points() != m.match.Scores()[HumanSeat] || loaded.Honba != m.match.Honba() ||
			loaded.HandIndex != m.match.HandIndex()) {
		t.Fatalf("the save describes another match than\n%s\n%s", position(m), data)
	}
	restored, exact, err := Restore(HanziRenderer{}, &text.English, loaded)
	if err != nil {
		t.Fatal(err)
	}
	if !exact || restored.ackText != "" {
		t.Fatalf("the replay of %s did not reach the position\n%s", data, position(m))
	}
	if last := len(restored.Hand()) - 1; restored.isHumanDiscard() && restored.cursor != last {
		t.Fatalf("cursor = %d, want %d, the drawn tile", restored.cursor, last)
	}
	return restored, saved
}

// playOn plays one input: a bot tick, or a key of a simulated human who wins,
// declares riichi, and declares a kan when that is legal. With calls it also
// takes every pon, chi, and kan.
func playOn(t *testing.T, m Model, calls bool) Model {
	t.Helper()
	return playOnWith(t, m, calls, pressKey)
}

// playOnWith is playOn with another way to press a key.
func playOnWith(
	t *testing.T, m Model, calls bool, press func(*testing.T, Model, string) Model,
) Model {
	t.Helper()
	saved := m.saved
	if m.isBotTurn() {
		if m = tick(m); m.isBotTurn() && m.saved != saved {
			t.Fatalf("a bot changed the save from %+v to %+v", saved, m.saved)
		}
		return m
	}
	if m.pendingTransition != nil {
		return press(t, m, "enter")
	}
	keys := []string{"r", " "}
	if calls {
		keys = []string{"r", "k", "p", "c", "2", " "}
	}
	if m.isHumanDiscard() {
		keys = []string{"t", "k", "r", "d"}
	}
	if m.isHumanDiscard() && !m.game.IsRiichiDeclared(HumanSeat) {
		held := m.Hand()
		bot := game.Bot{Seat: HumanSeat}
		declare, index := bot.ShouldRiichi(
			held, m.game.Score(HumanSeat), m.game.Wall().LiveRemaining(),
			m.game.IsHandOpen(HumanSeat),
		)
		if !declare {
			index = bot.PickDiscard(held)
		}
		m.cursor = index
	}
	before := fingerprint(m)
	for _, key := range keys {
		m = press(t, m, key)
		if m.pendingTransition != nil || fingerprint(m) != before {
			if m.saved.Checksum == saved.Checksum {
				t.Fatalf("the key %q did not change the checksum of %+v", key, saved)
			}
			return m
		}
	}
	t.Fatalf("no key works in\n%s", position(m))
	return m
}

func TestRestoredMatchesPlayOnToTheSameEnd(t *testing.T) {
	modes := map[string]game.MatchOptions{
		"hanchan":      {Akadora: true},
		"east-only":    {Akadora: true, EastOnly: true},
		"no red fives": {EastOnly: true},
	}
	const seed = 19 // has every kind of decision
	var mu sync.Mutex
	kinds := map[string]int{} // the kinds of decisions that were restored
	t.Run("matches", func(t *testing.T) {
		for mode, opts := range modes {
			for _, calls := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/calls=%v", mode, calls), func(t *testing.T) {
					t.Parallel()
					stops := playWhole(t, game.NewMatchWithOptions(seed, opts), calls)
					match := game.NewMatchWithOptions(seed, opts)
					saves := playWithRestores(t, match, calls, stops)
					mu.Lock()
					defer mu.Unlock()
					for _, s := range saves {
						for word := range strings.FieldsSeq(s.Decisions) {
							kind, _, _ := strings.Cut(word, ":")
							kinds[kind]++
						}
					}
				})
			}
		}
	})
	t.Log(kinds)
	// A win ends the hand, so no save holds a tsumo or a ron.
	for _, kind := range []string{
		"discard", "riichi", "ankan", "shouminkan", "pass", "pon", "kan", "chi",
	} {
		if kinds[kind] == 0 {
			t.Errorf("no restored match had the decision %q, try another seed", kind)
		}
	}
}

// playWhole plays a match without a break. It returns the position of each stop:
// each decision of the human, each end-of-hand panel, and the final standings.
func playWhole(t *testing.T, match *game.Match, calls bool) []string {
	t.Helper()
	var stops []string
	for m := NewWithMatch(HanziRenderer{}, match); ; m = playOn(t, m, calls) {
		if !m.isBotTurn() {
			stops = append(stops, position(m))
		}
		if m.match.IsFinished() && m.pendingTransition == nil {
			return stops
		}
	}
}

// playWithRestores plays the same match again and replaces it many times by a
// restored one. It checks each stop, and returns the saves that it restored.
func playWithRestores(
	t *testing.T, match *game.Match, calls bool, stops []string,
) (saves []SavedMatch) {
	t.Helper()
	m := NewWithMatch(HanziRenderer{}, match)
	next := 0 // the index of the next stop
	arrive := func() {
		t.Helper()
		if m.isBotTurn() {
			return
		}
		if got := position(m); got != stops[next] {
			t.Fatalf("stop %d is\n%s\nwant\n%s", next, got, stops[next])
		}
		next++
	}
	arrive()
	kans := 0 // that the save holds
	for i := 1; !m.match.IsFinished(); i++ {
		// Kans are rare, so do not leave them to chance.
		before := kans
		kans = strings.Count(m.saved.Decisions, "kan")
		_, open := m.game.State().(game.StateAwaitingClaims)
		panel := m.pendingTransition != nil
		switch {
		case i%41 == 0 || kans > before || panel:
			if !m.isBotTurn() && !panel {
				next-- // the restored match is at the same stop again
			}
			restored, s := saveAndRestore(t, m)
			m = restored
			saves = append(saves, s)
		case open && m.isBotTurn() && i%2 == 0:
			m = pressKey(t, m, " ") // closes the window like a bot tick
		default:
			m = playOn(t, m, calls)
		}
		arrive()
	}
	if s, ok := m.Saved(); ok {
		t.Fatalf("the finished match has the save %+v", s)
	}
	return saves
}

func TestRestoreSelectsTheReplacementTileOfAKan(t *testing.T) {
	// The human can call a kan before the first draw, so the cursor was never on
	// a drawn tile.
	m := NewWithMatch(HanziRenderer{}, game.NewMatch(169)).skipBots()
	if m = pressKey(t, m, "k"); m.saved.Decisions != "kan" {
		t.Fatalf("no kan in\n%s", position(m))
	}
	saveAndRestore(t, m)
}

func TestSaveOnTheEndPanelContinuesWithTheNextHand(t *testing.T) {
	m, g := newTable(t)
	g.SetTestState(game.StateRoundOver{
		Outcome: game.OutcomeRyuukyoku{TenpaiPlayers: []game.Seat{HumanSeat}},
	})
	m = m.settle()
	if m.pendingTransition == nil {
		t.Fatal("the end-of-hand panel is not showing")
	}
	restored, saved := saveAndRestore(t, m)
	if saved.HandIndex != 1 || saved.Honba != 1 || saved.Points() != 28000 {
		t.Errorf("the save is %+v, want East 2 with 1 honba and 28000 points", saved)
	}
	// The human is the dealer now. The restore draws the first tile, like the key
	// that closes the panel.
	m = pressKey(t, m, "enter")
	if got, want := position(restored), position(m); got != want || !m.isHumanDiscard() {
		t.Errorf("restored\n%s\nwant\n%s", got, want)
	}
}

// The bots can end the hand before the human has to decide again.
func TestRestoreShowsTheEndOfTheHand(t *testing.T) {
	m := NewWithMatch(HanziRenderer{}, game.NewMatch(4))
	var last SavedMatch // of this hand
	var byBot bool
	for m.pendingTransition == nil {
		last, byBot = m.saved, m.isBotTurn()
		m = playOn(t, m, true)
	}
	if !byBot {
		t.Fatal("the hand did not end with the move of a bot")
	}
	restored, exact, err := Restore(HanziRenderer{}, &text.English, last)
	if !exact || err != nil {
		t.Fatalf("exact = %v, error = %v", exact, err)
	}
	if got, want := position(restored), position(m); got != want {
		t.Errorf("restored\n%s\nwant\n%s", got, want)
	}

	last.Decisions += " pass" // is illegal after the end
	if _, exact, err := Restore(HanziRenderer{}, &text.English, last); exact || err != nil {
		t.Errorf("exact = %v, error = %v, want the start of the hand", exact, err)
	}
}

func TestRestoreGoesBackToTheStartOfTheHand(t *testing.T) {
	m := NewWithMatch(HanziRenderer{}, game.NewMatch(4))
	for strings.Count(m.saved.Decisions, " ") < 6 {
		m = playOn(t, m, true)
	}
	_, saved := saveAndRestore(t, m)

	replace := func(old, word string) func(*SavedMatch) {
		return func(s *SavedMatch) { s.Decisions = strings.Replace(s.Decisions, old, word, 1) }
	}
	add := func(words string) func(*SavedMatch) {
		return func(s *SavedMatch) { s.Decisions += " " + words }
	}
	for name, damage := range map[string]func(*SavedMatch){
		"wrong checksum":        func(s *SavedMatch) { s.Checksum = "1" },
		"no checksum":           func(s *SavedMatch) { s.Checksum = "" },
		"no decisions":          func(s *SavedMatch) { s.Decisions = "" },
		"another deal":          func(s *SavedMatch) { s.Seed++ },
		"another discard":       replace("discard:10", "discard:0"),
		"riichi without tenpai": replace("discard:", "riichi:"),
		"missing pon":           replace(" pon", ""),
		"index out of range":    add("discard:14"),
		"negative index":        add("discard:-1"),
		"no index":              add("discard"),
		"claim on the own turn": add("pon"),
		"kan without the tiles": add("ankan:1z"),
		"pon without the tiles": add("shouminkan:1z"),
		"win without the tiles": add("tsumo"),
		"chi without two tiles": add("chi:1m"),
		"no tile":               add("ankan:9z"),
		"unknown decision":      add("dance"),
	} {
		t.Run(name, func(t *testing.T) {
			s := saved
			if damage(&s); s == saved {
				t.Fatal("nothing is damaged")
			}
			restored, exact, err := Restore(HanziRenderer{}, &text.English, s)
			if err != nil || exact {
				t.Fatalf("exact = %v, error = %v, want the start of the hand", exact, err)
			}
			start := NewWithMatch(HanziRenderer{}, game.NewMatch(s.Seed)).skipBots()
			if got, want := position(restored), position(start); got != want {
				t.Errorf("restored\n%s\nwant\n%s", got, want)
			}
			// The next save must not bring the damage back.
			saveAndRestore(t, restored)
		})
	}
}

func TestTheScreenSaysThatTheHandStartsAgain(t *testing.T) {
	for name, seed := range map[string]int64{"discard": 4, "call": 169} {
		for _, size := range screenSizes {
			t.Run(name+"/"+size.String(), func(t *testing.T) {
				saved := NewWithMatch(size.renderer, game.NewMatch(seed)).saved
				saved.Checksum = "1"
				m, _, err := Restore(size.renderer, size.language, saved)
				if err != nil {
					t.Fatal(err)
				}
				if got := m.isHumanClaim(); got != (name == "call") {
					t.Fatalf("a tile is open for claims: %v", got)
				}
				m = resize(m, size.width, size.height)
				if m.Init() != nil {
					t.Error("the bots move and clear the message")
				}
				wantFit(t, m, size)
				wantShown(t, rail(m), size.language.CannotRestore, 1)
				if m = pressKey(t, m, "left"); m.ackText != "" {
					t.Error("the message stays after the next key")
				}
			})
		}
	}
}

// An update can change the bots. The last decision of the human is then the same,
// but not what the bots did after it.
func TestRestoreNoticesOtherMovesOfTheBots(t *testing.T) {
	m := NewWithMatch(HanziRenderer{}, game.NewMatch(4))
	west := game.StateAwaitingDiscard{Player: game.SeatWest}
	for m.saved.Decisions == "" || m.game.State() != west {
		m = playOn(t, m, false)
	}
	other := (&game.Bot{}).PickDiscard(m.game.Hand(game.SeatWest)) + 1
	if _, err := m.game.Step(game.InputDiscard{Index: other % 14}); err != nil {
		t.Fatal(err)
	}
	m = m.skipBots()
	if _, exact, err := Restore(HanziRenderer{}, &text.English, m.saved); exact || err != nil {
		t.Errorf("exact = %v, error = %v, want the start of the hand", exact, err)
	}
}

// The log does not say which tiles a bot used for a chi, and the hands do not say
// in which order the tiles left them.
func TestChecksumCoversTheHandsAndTheLog(t *testing.T) {
	discard := func(indexes ...int) *game.Game {
		g := game.New(4)
		for _, index := range indexes {
			g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatWest})
			if _, err := g.Step(game.InputDiscard{Index: index}); err != nil {
				t.Fatal(err)
			}
		}
		g.SetTestState(game.StateAwaitingDraw{Player: game.SeatNorth})
		return g
	}
	g := discard(0, 0)
	before := checksum(g)
	if checksum(discard(1, 0)) == before {
		t.Error("two discards in the other order have the same checksum")
	}
	g.SetTestHand(game.SeatWest, g.Hand(game.SeatNorth))
	if checksum(g) == before {
		t.Error("another hand has the same checksum")
	}
}

func TestRestoreRefusesOtherFiles(t *testing.T) {
	valid := NewWithMatch(HanziRenderer{}, game.NewMatch(4)).saved
	newer := valid
	newer.Version++
	noHand := valid
	noHand.HandIndex = -1
	for name, s := range map[string]SavedMatch{
		"empty": {}, "newer version": newer, "no such hand": noHand,
	} {
		if _, _, err := Restore(
			HanziRenderer{},
			&text.English,
			s,
		); err == nil ||
			s.Validate() == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if err := valid.Validate(); err != nil {
		t.Error(err)
	}
}

func TestDecisionsSurviveTheSave(t *testing.T) {
	for word, want := range map[string]decision{
		"discard:0":     {input: game.InputDiscard{}},
		"riichi:13":     {input: game.InputDiscard{Index: 13, Riichi: true}},
		"tsumo":         {input: game.InputDeclareTsumo{}},
		"ankan:1m":      {input: game.InputDeclareAnkan{TileID: tile.M1}},
		"shouminkan:7z": {input: game.InputDeclareShouminkan{TileID: tile.Chun}},
		"pass":          {},
		"ron":           {claim: game.Claim{Kind: game.ClaimRon}},
		"pon":           {claim: game.Claim{Kind: game.ClaimPon}},
		"kan":           {claim: game.Claim{Kind: game.ClaimKan}},
		"chi:4p6p": {claim: game.Claim{
			Kind: game.ClaimChi, ChiTiles: [2]uint8{tile.P4, tile.P6},
		}},
	} {
		if got := want.String(); got != word {
			t.Errorf("%+v is written as %q, want %q", want, got, word)
		}
		if got, err := parseDecision(word); err != nil || got != want {
			t.Errorf("%q is read as %+v, %v, want %+v", word, got, err, want)
		}
	}
}

// FuzzRestore checks that no file can stop the program or lead to an impossible
// table. The normal tests only run the examples.
func FuzzRestore(f *testing.F) {
	m := NewWithMatch(HanziRenderer{}, game.NewMatch(4))
	for range 5 {
		m, _ = m.skipBots().decide(decision{input: game.InputDiscard{Index: 3}})
		m = m.settle()
	}
	data, err := json.Marshal(m.saved)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(data)
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		var s SavedMatch
		if json.Unmarshal(data, &s) != nil {
			return
		}
		s.Options.Akadora = true // checkTiles counts the red fives
		m, _, err := Restore(HanziRenderer{}, &text.English, s)
		if err != nil {
			return
		}
		if m.isBotTurn() {
			t.Error("the bots did not move")
		}
		checkPoints(t, m)
		checkTiles(t, m.game)
		m.View()
	})
}

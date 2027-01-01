package play

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/calc"
	"github.com/benny123tw/mahjong-cli/internal/riichi/hand"
	"github.com/benny123tw/mahjong-cli/internal/riichi/score"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/riichi/yaku"
)

func TestModelReflectsGameHandAndDiscards(t *testing.T) {
	g := game.New(7)
	m := NewWithGame(HanziRenderer{}, g)

	if got, want := len(m.Hand()), 13; got != want {
		t.Errorf("Model.Hand() length = %d, want %d", got, want)
	}
	for seat := range game.Seat(4) {
		if got := len(m.Pond(seat)); got != 0 {
			t.Errorf("Model.Pond(%d) at start = %d, want 0", seat, got)
		}
	}
}

func TestTsumoKeyOnYakulessHandReportsRejection(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, tiles(t, "234m567p789s55m"))
	g.SetTestMeld(game.SeatSouth, game.Meld{
		Kind: game.MeldChi, Tiles: tiles(t, "123s"), From: game.SeatEast,
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(tea.KeyPressMsg{Code: 't'})
	mu, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", updated)
	}
	if !strings.Contains(mu.AckText(), "no yaku") {
		t.Errorf(
			"Tsumo on yakuless hand AckText = %q, want a 'no yaku' rejection message",
			mu.AckText(),
		)
	}
}

func TestCallWindowShowsOnlyLegalKeys(t *testing.T) {
	// Set up a state where the human (South) can pon East's discard.
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.M5},
		{ID: tile.M6},
		{ID: tile.M7},
		{ID: tile.M8},
		{ID: tile.M9},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
	})
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.P5}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	if got := keyNames(m.actionKeys()); got != "P Space" {
		t.Errorf("the buttons are %q, want only pon and pass", got)
	}
}

func TestSpaceInCallWindowRecordsPass(t *testing.T) {
	g := game.New(7)
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.M5}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(tea.KeyPressMsg{Code: ' '})
	mu, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", updated)
	}
	// Pass with no other claims advances to South's draw, which auto-fires
	// the draw and lands the model in AwaitingDiscard{South}.
	if _, ok := mu.GameState().(game.StateAwaitingDiscard); !ok {
		t.Errorf(
			"After Space pass with no claims, state = %T, want StateAwaitingDiscard (auto-drew on entering AwaitingDraw{South})",
			mu.GameState(),
		)
	}
}

// TestDrawnTileHasAGapBeforeIt: the first 13 tiles are next to each other.
func TestDrawnTileHasAGapBeforeIt(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		// 13 sorted tiles
		{ID: tile.M1},
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.S1},
		{ID: tile.S1},
		{ID: tile.Chun},
		{ID: tile.Chun},
		{ID: tile.Chun},
		// drawn 14th
		{ID: tile.M4},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	r := HanziRenderer{}
	m := NewWithGame(r, g)
	screen := plain(m.View().Content)

	column := func(id uint8) int {
		x := tile.New(id)
		return theOnly(t, x, handTiles(screen, r, x)).col
	}
	if got, want := column(tile.M4), column(tile.M2)+11*tileWidth+2; got != want {
		t.Errorf("the drawn tile is in column %d, want %d:\n%s", got, want, screen)
	}
}

// TestHandHasNoGapWithoutADrawnTile looks at the hand while a bot plays.
func TestHandHasNoGapWithoutADrawnTile(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.S1},
		{ID: tile.S1},
		{ID: tile.Chun},
		{ID: tile.Chun},
		{ID: tile.Chun},
	})
	g.SetTestState(game.StateAwaitingDraw{Player: game.SeatEast})

	r := HanziRenderer{}
	m := NewWithGame(r, g)
	screen := plain(m.View().Content)
	chun := handTiles(screen, r, tile.New(tile.Chun))
	first := theOnly(t, tile.New(tile.M2), handTiles(screen, r, tile.New(tile.M2)))
	if got, want := chun[len(chun)-1].col, first.col+10*tileWidth; got != want {
		t.Errorf("the last tile is in column %d, want %d without a gap:\n%s", got, want, screen)
	}
}

// TestCursorAtIndex13SelectsTheDrawnTile moves the cursor across the gap before the drawn
// tile.
func TestCursorAtIndex13SelectsTheDrawnTile(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.S1},
		{ID: tile.S1},
		{ID: tile.Chun},
		{ID: tile.Chun},
		{ID: tile.Chun},
		{ID: tile.M4},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	r := HanziRenderer{}
	m := NewWithGame(r, g)
	// Move cursor to the rightmost (drawn) tile.
	for range 13 {
		updated, _ := m.Update(tea.KeyPressMsg{Code: 'l'})
		m = updated.(Model)
	}
	if m.cursor != 13 {
		t.Fatalf("cursor after 13 right-moves = %d, want 13", m.cursor)
	}

	screen, row := plain(m.View().Content), m.draw().handRow
	for _, x := range m.Hand() {
		for _, at := range handTiles(screen, r, x) {
			if raised := at.row == row-1; raised != (x.ID == tile.M4) {
				t.Errorf("%s is raised = %v:\n%s", x, raised, screen)
			}
		}
	}
}

// TestAutoDrawHumanJumpsCursorToDrawnTile confirms the cursor lands on
// the drawn tile (last index, after the visual gap) when the human auto-
// draws. This is the standard riichi UX: tsumogiri (discard the drawn
// tile) is the most common play, so the cursor should already be there.
func TestAutoDrawHumanJumpsCursorToDrawnTile(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.S1},
		{ID: tile.S1},
		{ID: tile.Chun},
		{ID: tile.Chun},
		{ID: tile.Chun},
	})
	m := NewWithGame(HanziRenderer{}, g)

	g.SetTestState(game.StateAwaitingDraw{Player: game.SeatSouth})
	m.cursor = 5
	m = m.autoDrawHuman()

	if got := len(m.game.Hand(game.SeatSouth)); got != 14 {
		t.Fatalf("hand length after autoDrawHuman = %d, want 14", got)
	}
	if m.cursor != 13 {
		t.Errorf("cursor after autoDrawHuman = %d, want 13 (drawn tile)", m.cursor)
	}
}

// TestBotTickIsNotScheduledWhenHumanHasLegalPon confirms the call-window
// must wait for the human when they have a legal claim. If isBotTurn
// returned true unconditionally for StateAwaitingClaims, the 250ms tick
// would auto-pass before the player could press P or C.
func TestBotTickIsNotScheduledWhenHumanHasLegalPon(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.M5},
		{ID: tile.M6},
		{ID: tile.M7},
		{ID: tile.M8},
		{ID: tile.M9},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
	})
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.P5}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	if cmd := m.Init(); cmd != nil {
		t.Errorf(
			"Init() with human-has-legal-pon scheduled a bot tick (cmd != nil); the human's call window must wait for input",
		)
	}
}

// TestNoCallWindowOnHumansOwnDiscard verifies the human can't pon/chi/kan/ron
// their own just-discarded tile. Even when CanPon would return true (the
// human still has 2 matching tiles after discarding the 3rd), the call
// window MUST NOT prompt because the discarder cannot claim their own
// discard. Real-game bug: discarding from a triplet-in-hand opens a
// nonsensical pon offer.
func TestNoCallWindowOnHumansOwnDiscard(t *testing.T) {
	g := game.New(7)
	// Human keeps 2 P5s in hand after notionally discarding a 3rd P5 —
	// CanPon would return true on this hand against discard P5.
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.M5},
		{ID: tile.M6},
		{ID: tile.M7},
		{ID: tile.M8},
		{ID: tile.M9},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
	})
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.P5}, Discarder: game.SeatSouth},
	)

	m := NewWithGame(HanziRenderer{}, g)
	if cmd := m.Init(); cmd == nil {
		t.Errorf(
			"Init() with human-as-discarder did NOT schedule a bot tick; " +
				"call window should be skipped (you can't claim your own discard)",
		)
	}
	if got := keyNames(m.actionKeys()); got != "" {
		t.Errorf("the buttons on the human's own discard are %q, want none", got)
	}
}

// TestBotTickIsScheduledWhenHumanHasNoLegalClaim confirms the auto-tick
// still fires for claim states the human can't act on, so bot auto-pass
// advances without manual input.
func TestBotTickIsScheduledWhenHumanHasNoLegalClaim(t *testing.T) {
	g := game.New(7)
	// Human's hand has no copy of the discard and no chi-tiles — nothing
	// to claim.
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P1},
		{ID: tile.P1},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.S1},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.Haku},
	})
	// East's discard is Chun; South can't pon (only one copy in hand? actually
	// zero copies) and can't chi (Chun is honor). Discarder is West (kamicha
	// of North, not South), so chi from West would be South's option only
	// if South is shimocha — South.Kamicha() == East, so chi-from-East is
	// the only legal chi for South. Use East as discarder of an honor tile.
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.Chun}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	if cmd := m.Init(); cmd == nil {
		t.Errorf(
			"Init() with no-legal-human-claim returned nil cmd; bot tick should be scheduled to auto-pass",
		)
	}
}

// TestBotTickIsNotScheduledWhenHumanCanRon is the regression guard for the
// "human can never ron" bug. When a non-kamicha bot discards the human's
// winning tile, the human can neither pon nor chi it — ron is their only
// legal claim. If isBotTurn ignored ron (as it once did), a 250ms bot tick
// would auto-pass before the player could press R, advancing the round and
// arming temp-furiten. The call window MUST wait for the human instead.
func TestBotTickIsNotScheduledWhenHumanCanRon(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, ronReadyHand()) // wins on 7s (tanyao)
	// West is NOT South's kamicha (East is), so chi is illegal; the human
	// holds no 7s so pon/kan are impossible. Ron is the only legal claim.
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.S7}, Discarder: game.SeatWest},
	)

	m := NewWithGame(HanziRenderer{}, g)
	if cmd := m.Init(); cmd != nil {
		t.Error(
			"Init() scheduled a bot tick while the human's only legal claim is ron; " +
				"the call window must wait for the player to press R",
		)
	}
}

func TestBotTickAdvancesBotTurn(t *testing.T) {
	g := game.New(7)
	// State is already AwaitingDraw{East} at New; East is a bot.
	m := NewWithGame(HanziRenderer{}, g)

	// Init should schedule a bot tick when starting on a bot's turn.
	cmd := m.Init()
	if cmd == nil {
		t.Fatalf("Init() on bot's turn returned nil cmd, want tea.Tick")
	}

	// Drive the bot tick directly (skipping the wall-clock wait) and verify
	// the bot drew + discarded — state should be on the next player or
	// through to claims.
	updated, _ := m.Update(m.botTick())
	mu, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", updated)
	}
	switch mu.GameState().(type) {
	case game.StateAwaitingDiscard, game.StateAwaitingClaims, game.StateAwaitingDraw:
		// All acceptable — bot may have drawn (next: discard), discarded
		// (next: claims), or claims may have resolved to next draw.
	default:
		t.Errorf(
			"After BotTickMsg on East's turn, state = %T, want one of AwaitingDiscard/AwaitingClaims/AwaitingDraw",
			mu.GameState(),
		)
	}
}

// fourteenTileTenpai14 is the 14-tile fixture used across riichi/ron tests.
// Discarding index 13 leaves a tenpai 13-tile shape with machi {4s, 7s}.
func fourteenTileTenpai14() []tile.Tile {
	return []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P1},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.Haku},
		{ID: tile.Haku},
		{ID: tile.M5}, // unrelated drawn tile to discard
	}
}

func TestRiichiKeyDeclaresRiichiWhenLegal(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, fourteenTileTenpai14())
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	m := NewWithGame(HanziRenderer{}, g)
	m.cursor = 13
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'r'})
	mu := updated.(Model)

	if _, ok := mu.GameState().(game.StateAwaitingClaims); !ok {
		t.Errorf(
			"after R-press in discard state with tenpai hand, state = %T, want StateAwaitingClaims",
			mu.GameState(),
		)
	}
	if mu.AckText() != "" {
		t.Errorf("ackText after legal riichi = %q, want empty", mu.AckText())
	}
}

func TestRiichiKeyRejectedWithDescriptiveAck(t *testing.T) {
	g := game.New(7)
	// 14-tile hand where discarding index 0 leaves a non-tenpai shape.
	noisy := []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M3},
		{ID: tile.M5},
		{ID: tile.M7},
		{ID: tile.M9},
		{ID: tile.P1},
		{ID: tile.P3},
		{ID: tile.P5},
		{ID: tile.P7},
		{ID: tile.P9},
		{ID: tile.S1},
		{ID: tile.S3},
		{ID: tile.S5},
		{ID: tile.S7},
	}
	g.SetTestHand(game.SeatSouth, noisy)
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	m := NewWithGame(HanziRenderer{}, g)
	m.cursor = 0
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'r'})
	mu := updated.(Model)

	if !strings.Contains(mu.AckText(), "tenpai") {
		t.Errorf("ackText after illegal riichi = %q, want substring 'tenpai'", mu.AckText())
	}
}

// ronReadyHand is a 13-tile hand that wins yakufully on 7s (tanyao + pinfu shape).
func ronReadyHand() []tile.Tile {
	return []tile.Tile{
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M4},
		{ID: tile.M4},
		{ID: tile.S5},
		{ID: tile.S6},
	}
}

func TestRonKeyDeclaresRonWhenLegal(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, ronReadyHand())
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.S7}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'r'})
	mu := updated.(Model)

	st, ok := mu.GameState().(game.StateRoundOver)
	if !ok {
		t.Fatalf(
			"after R-press in claims with ron-ready hand, state = %T, want StateRoundOver",
			mu.GameState(),
		)
	}
	if _, ok := st.Outcome.(game.OutcomeRon); !ok {
		t.Errorf("outcome = %T, want OutcomeRon", st.Outcome)
	}
}

func TestRonKeyRejectedWhenFuriten(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, ronReadyHand())
	// Plant 7s in own pond → permanent furiten.
	g.SetTestPond(game.SeatSouth, []tile.Tile{{ID: tile.S7}})
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.S7}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'r'})
	mu := updated.(Model)

	if _, ok := mu.GameState().(game.StateAwaitingClaims); !ok {
		t.Errorf(
			"after R-press with furiten, state = %T, want unchanged StateAwaitingClaims",
			mu.GameState(),
		)
	}
	if !strings.Contains(mu.AckText(), "furiten") {
		t.Errorf("ackText after furiten ron = %q, want substring 'furiten'", mu.AckText())
	}
}

func TestCallWindowOffersRon(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, ronReadyHand())
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.S7}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	if got := keyNames(m.actionKeys()); got != "R C Space" {
		t.Errorf("the buttons are %q, want ron, chi, and pass", got)
	}
}

// fourteenTileWinningHand returns a 14-tile hand that wins yakufully on
// tsumo (tanyao + concealed): 234m 234p 234s 44m 5s6s7s.
func fourteenTileWinningHand() []tile.Tile {
	return []tile.Tile{
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M4},
		{ID: tile.M4},
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.S7},
	}
}

func TestBotDispatchTsumoOnWinningHand(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatEast, fourteenTileWinningHand())
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	st, ok := mu.GameState().(game.StateRoundOver)
	if !ok {
		t.Fatalf(
			"after BotTickMsg with bot at winning hand, state = %T, want StateRoundOver",
			mu.GameState(),
		)
	}
	if _, ok := st.Outcome.(game.OutcomeTsumo); !ok {
		t.Errorf("outcome = %T, want OutcomeTsumo", st.Outcome)
	}
}

func TestBotDispatchRiichiOnTenpaiHand(t *testing.T) {
	g := game.New(7)
	// Plant tenpai-after-discard for SeatEast.
	tenpai := append([]tile.Tile(nil), tenpaiHand13Test()...)
	tenpai = append(tenpai, tile.Tile{ID: tile.M5})
	g.SetTestHand(game.SeatEast, tenpai)
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatEast})

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	cs, ok := mu.GameState().(game.StateAwaitingClaims)
	if !ok {
		t.Fatalf("state after bot riichi = %T, want StateAwaitingClaims", mu.GameState())
	}
	if cs.Discarder != game.SeatEast {
		t.Errorf("claims discarder = %d, want SeatEast", cs.Discarder)
	}
}

// tenpaiHand13Test mirrors riichi_test.go's tenpaiHandReady — duplicated here
// because internal/play can't see internal/game's package-private fixtures.
func tenpaiHand13Test() []tile.Tile {
	return []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P1},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.Haku},
		{ID: tile.Haku},
	}
}

func TestBotDispatchRonOnYakuBearingDiscard(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatNorth, ronReadyHand())
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.S7}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	st, ok := mu.GameState().(game.StateRoundOver)
	if !ok {
		t.Fatalf("state after bot ron = %T, want StateRoundOver", mu.GameState())
	}
	out, ok := st.Outcome.(game.OutcomeRon)
	if !ok {
		t.Fatalf("outcome = %T, want OutcomeRon", st.Outcome)
	}
	if out.Winner != game.SeatNorth {
		t.Errorf("ron winner = %d, want SeatNorth", out.Winner)
	}
	if out.Loser != game.SeatEast {
		t.Errorf("ron loser = %d, want SeatEast", out.Loser)
	}
}

func TestBotDispatchPonOnYakuhaiDiscard(t *testing.T) {
	g := game.New(7)
	// Plant SeatNorth with two East-wind tiles for yakuhai pon.
	g.SetTestHand(game.SeatNorth, []tile.Tile{
		{ID: tile.EastWind},
		{ID: tile.EastWind},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M5},
		{ID: tile.M6},
	})
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.EastWind}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	st, ok := mu.GameState().(game.StateAwaitingDiscard)
	if !ok {
		t.Fatalf("state after bot pon = %T, want StateAwaitingDiscard", mu.GameState())
	}
	if st.Player != game.SeatNorth {
		t.Errorf("post-pon active player = %d, want SeatNorth", st.Player)
	}
}

func TestBotDispatchAvoidsGenbutsuAgainstRiichiDeclarer(t *testing.T) {
	// The human (South) is in riichi with 5p in their pond. SeatNorth is
	// active and holds 5p (genbutsu) plus four isolated honors (East,
	// South, West, Haku) which would each score 1000 isolation — vastly
	// higher than the heavily-connected 5p (~99). Without danger awareness
	// the bot would discard a honor; with the K=2000 penalty on unknown
	// tiles the genbutsu wins.
	g := game.New(7)
	g.SetTestRiichiDeclared(game.SeatSouth, true)
	g.SetTestPond(game.SeatSouth, []tile.Tile{{ID: tile.P5}})
	g.SetTestHand(game.SeatNorth, []tile.Tile{
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P5},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.S6},
		{ID: tile.S7},
		{ID: tile.EastWind},
		{ID: tile.SouthWind},
		{ID: tile.WestWind},
		{ID: tile.Haku},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatNorth})

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	// After dispatch, the discard sits at the back of North's pond.
	northPond := mu.Pond(game.SeatNorth)
	if len(northPond) == 0 {
		t.Fatalf(
			"North's pond is empty after BotTickMsg; bot did not discard. State: %T",
			mu.GameState(),
		)
	}
	got := northPond[len(northPond)-1]
	if got.ID != tile.P5 {
		t.Errorf(
			"bot discarded %s, want 5p (the genbutsu). Without danger awareness an honor would have won on isolation; the 2000K penalty must dominate.",
			got,
		)
	}
}

func TestBotDispatchDoesNotSubmitForHuman(t *testing.T) {
	g := game.New(7)
	// Plant the human at a yaku-bearing winning shape on the East discard.
	// The bot dispatcher MUST NOT auto-submit a ClaimRon for the human —
	// only the human's keypress can declare their claim.
	g.SetTestHand(game.SeatSouth, ronReadyHand())
	g.SetTestState(
		game.StateAwaitingClaims{Discard: tile.Tile{ID: tile.S7}, Discarder: game.SeatEast},
	)

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	if st, ok := mu.GameState().(game.StateRoundOver); ok {
		if out, isRon := st.Outcome.(game.OutcomeRon); isRon && out.Winner == game.SeatSouth {
			t.Errorf(
				"bot dispatcher auto-submitted ron for the human (winner=South); the human's claim must come from their own keypress",
			)
		}
	}
}

func TestHeaderReflectsMatchState(t *testing.T) {
	m := game.NewMatch(7)
	m.SetTestScore(game.SeatSouth, 27300)
	m.SetTestRiichiSticks(2)
	m.SetTestHonba(1)
	m.SetTestHandIndex(1) // East 2

	model := NewWithMatch(HanziRenderer{}, m)
	status, _, _ := strings.Cut(plain(model.View().Content), "\n")

	if !strings.Contains(status, "East 2") {
		t.Errorf("status bar does not contain 'East 2'. View:\n%s", status)
	}
	if !strings.Contains(status, "Honba 1") {
		t.Errorf("status bar does not contain 'Honba 1'. View:\n%s", status)
	}
	if !strings.Contains(status, "Riichi 2") {
		t.Errorf("status bar does not contain 'Riichi 2'. View:\n%s", status)
	}
	wantShown(t, plain(model.View().Content), "E 27300", 1) // in the console
}

func TestEndOfHandAckPanelOnRoundOver(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()
	// Force the current game into StateRoundOver with a non-dealer ron outcome.
	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRon{
		Winner: game.SeatSouth,
		Loser:  game.SeatEast,
		Tile:   tile.Tile{ID: tile.S7},
		Result: &calc.Result{Award: score.Award{Total: 1000, Base: 240}},
	}})

	model := NewWithMatch(HanziRenderer{}, m)
	updated, _ := model.Update(model.botTick())
	mu := updated.(Model)

	if mu.pendingTransition == nil {
		t.Fatalf("pendingTransition is nil after RoundOver tick; expected ack to fire")
	}
	view := mu.View().Content
	if !strings.Contains(view, "RON") {
		t.Errorf("ack panel view does not mention RON. View:\n%s", view)
	}
	wantShown(t, plain(view), "You (South)", 1)
	wantShown(t, plain(view), "on 7s from Kamicha", 1)
}

func TestEnterOnAckAdvancesToNextHand(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()
	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRon{
		Winner: game.SeatSouth,
		Loser:  game.SeatEast,
		Tile:   tile.Tile{ID: tile.S7},
		Result: &calc.Result{Award: score.Award{Total: 1000, Base: 240}},
	}})

	model := NewWithMatch(HanziRenderer{}, m)
	// First Update fires AdvanceFromOutcome and sets pendingTransition.
	model1, _ := model.Update(model.botTick())
	mu1 := model1.(Model)
	if mu1.pendingTransition == nil {
		t.Fatalf("first tick did not set pendingTransition")
	}
	// Second Update with the Enter key clears the pending transition.
	model2, _ := mu1.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	mu2 := model2.(Model)

	if mu2.pendingTransition != nil {
		t.Errorf("pendingTransition not cleared after enter")
	}
	if mu2.GameState() == nil {
		t.Errorf("GameState() is nil after advance; expected the new hand's state")
	}
	// The match should now be at East 2, dealer = SeatSouth.
	if m.HandIndex() != 1 {
		t.Errorf("after non-renchan ron, HandIndex = %d, want 1", m.HandIndex())
	}
	if m.Dealer() != game.SeatSouth {
		t.Errorf("after rotation, Dealer = %d, want SeatSouth", m.Dealer())
	}
}

func TestStandingsScreenOnHanchanCompletion(t *testing.T) {
	m := game.NewMatch(7)
	m.SetTestHandIndex(7) // South 4
	m.SetTestScore(game.SeatEast, 26500)
	m.SetTestScore(game.SeatSouth, 24500)
	m.SetTestScore(game.SeatWest, 27500)
	m.SetTestScore(game.SeatNorth, 21500)
	dealer := m.Dealer()
	nonDealer := dealer.Next()
	o := game.OutcomeRon{
		Winner: nonDealer,
		Loser:  dealer,
		Tile:   tile.Tile{ID: tile.S7},
		Result: &calc.Result{Award: score.Award{Total: 1000, Base: 240}},
	}
	if _, err := m.AdvanceFromOutcome(o); err != nil {
		t.Fatalf("AdvanceFromOutcome err: %v", err)
	}
	if !m.IsFinished() {
		t.Fatalf("precondition: match should be finished at South 4 with non-renchan outcome")
	}

	model := NewWithMatch(HanziRenderer{}, m)
	view := model.View().Content

	if !strings.Contains(view, "Hanchan complete") {
		t.Errorf("standings view missing 'Hanchan complete' header. View:\n%s", view)
	}
	for _, label := range []string{"S Kamicha", "W You", "N Shimocha", "E Toimen"} {
		if !strings.Contains(view, label) {
			t.Errorf("standings view missing seat %q. View:\n%s", label, view)
		}
	}
	if !strings.Contains(view, "South 4 is over.") {
		t.Errorf("standings view missing the reason. View:\n%s", view)
	}

	// Quit key returns tea.Quit.
	_, cmd := model.Update(tea.KeyPressMsg{Code: 'q'})
	if cmd == nil {
		t.Errorf("standings 'q' returned nil cmd, want tea.Quit")
	}
}

func TestStandingsNameTheKindOfMatch(t *testing.T) {
	for name, tc := range map[string]struct {
		eastOnly     bool
		points       int // of the dealer, before the last hand
		header, want string
	}{
		"hanchan":         {false, 25000, "Hanchan complete", "South 4 is over."},
		"hanchan, tobi":   {false, 0, "Hanchan complete", "Toimen (East) has less than 0 points."},
		"east only":       {true, 25000, "East-only match complete", "East 4 is over."},
		"east only, tobi": {true, 0, "East-only match complete", "Toimen (East) has less than 0 points."},
	} {
		t.Run(name, func(t *testing.T) {
			gm := game.NewMatchWithOptions(7, game.MatchOptions{EastOnly: tc.eastOnly})
			gm.SetTestHandIndex(7)
			if tc.eastOnly {
				gm.SetTestHandIndex(3)
			}
			gm.SetTestScore(gm.Dealer(), tc.points)
			m := NewWithMatch(HanziRenderer{}, gm)
			m = endHand(t, m, game.OutcomeRon{
				Winner: game.SeatWest, Loser: gm.Dealer(), Tile: tile.Tile{ID: tile.P5},
				Result: &calc.Result{Award: score.Compute(1, 30, false, false, false)},
			})
			screen := plain(pressKey(t, m, "enter").View().Content)
			wantShown(t, screen, tc.header, 1)
			wantShown(t, screen, tc.want, 1)
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

func TestBotDiscardsGenbutsuFromAHopelessHand(t *testing.T) {
	// 14 disconnected tiles, and the human is in riichi with 5p in the pond.
	// The 5p is safe, although the honors are more isolated.
	g := game.New(7)
	g.SetTestRiichiDeclared(game.SeatSouth, true)
	g.SetTestPond(game.SeatSouth, []tile.Tile{{ID: tile.P5}})
	g.SetTestHand(game.SeatNorth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M3},
		{ID: tile.M5},
		{ID: tile.M7},
		{ID: tile.M9},
		{ID: tile.P5}, // genbutsu
		{ID: tile.S1},
		{ID: tile.S3},
		{ID: tile.S5},
		{ID: tile.S7},
		{ID: tile.S9},
		{ID: tile.EastWind},
		{ID: tile.WestWind},
		{ID: tile.Haku},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatNorth})

	// Far from tenpai, so that the bot does not declare riichi itself.
	if got := hand.Shanten(hand.Hand{Concealed: g.Hand(game.SeatNorth)}); got < 2 {
		t.Fatalf("planted hand shanten = %d, want >= 2", got)
	}

	m := NewWithGame(HanziRenderer{}, g)
	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	northPond := mu.Pond(game.SeatNorth)
	if len(northPond) == 0 {
		t.Fatalf(
			"North's pond is empty after BotTickMsg; bot did not discard. State: %T",
			mu.GameState(),
		)
	}
	got := northPond[len(northPond)-1]
	if got.ID != tile.P5 {
		t.Errorf(
			"bot discarded %s, want 5p (the genbutsu). Fold mode at shanten>=2 with riichi declared MUST pick the safest tile.",
			got,
		)
	}
}

// TestMeldMarkIsBeforeTheCalledTile covers every kind of meld. An ankan has no called tile,
// so its mark is before all of them.
func TestMeldMarkIsBeforeTheCalledTile(t *testing.T) {
	kan := func(kind game.KanKind) game.Meld {
		return game.Meld{
			Kind: game.MeldKan, KanKind: kind, Tiles: tiles(t, "5555p"), From: game.SeatWest,
		}
	}
	for name, tc := range map[string]struct {
		meld   game.Meld
		mark   string
		before int
	}{
		"pon":        {game.Meld{Kind: game.MeldPon, Tiles: tiles(t, "555p"), From: game.SeatWest}, "W", 0},
		"chi":        {game.Meld{Kind: game.MeldChi, Tiles: tiles(t, "465p"), From: game.SeatEast}, "E", 2},
		"minkan":     {kan(game.KanMinkan), "W", 0},
		"shouminkan": {kan(game.KanShouminkan), "W", 3},
		"ankan":      {kan(game.KanAnkan), "A", 0},
	} {
		t.Run(name, func(t *testing.T) {
			m, g := newTable(t)
			g.SetTestHand(HumanSeat, tiles(t, "147m147s1234z"))
			g.SetTestMeld(HumanSeat, tc.meld)
			screen := plain(m.View().Content)
			var want strings.Builder
			for i, x := range tc.meld.Tiles {
				if i == tc.before {
					want.WriteString(" " + tc.mark)
				}
				want.WriteString(smallText(m.renderer, x))
			}
			wantShown(t, screen, want.String()+" ", 1)
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

// TestEndPanelRonRevealsHandsAndYakuBreakdown verifies that on a ron
// outcome the end-of-hand panel reveals all four seats' hands plus the
// yaku, totals, and deltas.
func TestEndPanelRonRevealsHandsAndYakuBreakdown(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()

	// Plant a known concealed hand on each seat; South contains 5p (winning tile).
	cur.SetTestHand(game.SeatEast, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.S7},
	})
	cur.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.P8},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M9},
		{ID: tile.M9},
	})
	cur.SetTestHand(game.SeatWest, []tile.Tile{
		{ID: tile.M4},
		{ID: tile.M5},
		{ID: tile.M6},
		{ID: tile.P1},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.S4},
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.Haku},
		{ID: tile.Haku},
		{ID: tile.Haku},
		{ID: tile.Chun},
	})
	cur.SetTestHand(game.SeatNorth, []tile.Tile{
		{ID: tile.M7},
		{ID: tile.M8},
		{ID: tile.M9},
		{ID: tile.P7},
		{ID: tile.P8},
		{ID: tile.P9},
		{ID: tile.S7},
		{ID: tile.S8},
		{ID: tile.S9},
		{ID: tile.Hatsu},
		{ID: tile.Hatsu},
		{ID: tile.NorthWind},
		{ID: tile.NorthWind},
	})

	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRon{
		Winner: game.SeatSouth,
		Loser:  game.SeatEast,
		Tile:   tile.Tile{ID: tile.P5},
		Result: &calc.Result{
			YakuMatches: []yaku.Match{
				{Name: "Riichi", Han: 1},
				{Name: "Pinfu", Han: 1},
				{Name: "Tanyao", Han: 1},
			},
			Han:   3,
			Fu:    30,
			Award: score.Award{Han: 3, Fu: 30, Base: 480, Total: 3900},
		},
	}})

	model := NewWithMatch(HanziRenderer{}, m)
	updated, _ := model.Update(model.botTick())
	mu := updated.(Model)
	view := mu.View().Content

	// Header: kind, winner, discarder.
	if !strings.Contains(view, "RON") {
		t.Errorf("end panel missing RON header. View:\n%s", view)
	}
	wantShown(t, plain(view), "You (South)", 1)
	wantShown(t, plain(view), "on 5p from Kamicha", 1)
	wantYaku(t, view, "Riichi", "Pinfu", "Tanyao")

	// Deltas (East loses 3900, South gains 3900).
	if !strings.Contains(view, "-3900") || !strings.Contains(view, "+3900") {
		t.Errorf("end panel missing per-seat deltas. View:\n%s", view)
	}

	wantEndPanelKeys(t, view)

	// Every seat's concealed hand should be face-up. Probe one tile per seat.
	probes := []struct {
		seat string
		tile tile.Tile
	}{
		{"East", tile.Tile{ID: tile.S7}},
		{"West", tile.Tile{ID: tile.Chun}},
		{"North", tile.Tile{ID: tile.NorthWind}},
	}
	for _, p := range probes {
		if len(smallTiles(view, mu.renderer, p.tile)) == 0 {
			t.Errorf("end panel does not reveal %s's hand (no %s). View:\n%s",
				p.seat, p.tile, view)
		}
	}
}

// TestEndPanelSortsTheHandOfABot covers the winner whose tiles the engine does not sort.
func TestEndPanelSortsTheHandOfABot(t *testing.T) {
	const shuffled, sorted = "9s5m1z2p3m9s1p4m1z3p6m7m8m", "345678m123p99s11z"
	for name, drawn := range map[string]string{"ron": "", "tsumo": "4m"} {
		t.Run(name, func(t *testing.T) {
			m, g := newTable(t)
			won := tiles(t, "4m")[0]
			hand := append(tiles(t, drawn), tiles(t, shuffled)...)
			g.SetTestHand(game.SeatWest, hand)
			var outcome game.Outcome = game.OutcomeTsumo{Winner: game.SeatWest, Tile: won, Result: &calc.Result{}}
			if name == "ron" {
				outcome = game.OutcomeRon{
					Winner: game.SeatWest,
					Loser:  HumanSeat,
					Tile:   won,
					Result: &calc.Result{},
				}
			}
			m = endHand(t, m, outcome)
			got, _ := m.finalHand(game.SeatWest)
			if want := append(tiles(t, sorted), won); !slices.Equal(got, want) {
				t.Errorf("the hand is %v, want %v", got, want)
			}
			if !slices.Equal(g.Hand(game.SeatWest), hand) {
				t.Error("the panel changes the hand in the game")
			}
		})
	}
}

// TestEndPanelRaisesTheWinningTile: the winning tile is the last one of the hand, apart from
// the others and one row higher.
func TestEndPanelRaisesTheWinningTile(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()
	// Only South has any 5p.
	mTiles := []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.M5},
		{ID: tile.M6},
		{ID: tile.M7},
		{ID: tile.M8},
		{ID: tile.M9},
		{ID: tile.S1},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
	}
	cur.SetTestHand(game.SeatEast, mTiles)
	cur.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.P8},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M9},
		{ID: tile.M9},
	})
	cur.SetTestHand(game.SeatWest, []tile.Tile{
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.S7},
		{ID: tile.S8},
		{ID: tile.S9},
		{ID: tile.Haku},
		{ID: tile.Hatsu},
		{ID: tile.Chun},
		{ID: tile.EastWind},
		{ID: tile.SouthWind},
		{ID: tile.WestWind},
		{ID: tile.NorthWind},
		{ID: tile.M1},
	})
	cur.SetTestHand(game.SeatNorth, mTiles)
	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRon{
		Winner: game.SeatSouth,
		Loser:  game.SeatEast,
		Tile:   tile.Tile{ID: tile.P5},
		Result: &calc.Result{
			YakuMatches: []yaku.Match{{Name: "Riichi", Han: 1}},
			Han:         1,
			Fu:          30,
			Award:       score.Award{Han: 1, Fu: 30, Base: 480, Total: 1500},
		},
	}})

	model := NewWithMatch(HanziRenderer{}, m)
	updated, _ := model.Update(model.botTick())
	mu := updated.(Model)
	view := mu.View().Content

	five := handTiles(view, mu.renderer, tile.New(tile.P5))
	last := theOnly(t, tile.New(tile.S4), handTiles(view, mu.renderer, tile.New(tile.S4)))
	if len(five) != 3 { // two in the hand, and the one from the discard
		t.Fatalf("%d 5p in the hand, want 3:\n%s", len(five), plain(view))
	}
	want := place{last.row - 1, last.col + tileWidth + 2}
	if five[0] != want {
		t.Errorf("the winning tile is at %v, want %v:\n%s", five[0], want, plain(view))
	}
}

// TestEndPanelHasItsOwnKeys asserts that the keys of the table ("Move", "Discard",
// "Riichi", etc.) are absent.
func TestEndPanelHasItsOwnKeys(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()
	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRyuukyoku{
		TenpaiPlayers: []game.Seat{game.SeatSouth},
	}})
	model := NewWithMatch(HanziRenderer{}, m)
	updated, _ := model.Update(model.botTick())
	mu := updated.(Model)
	view := mu.View().Content

	wantEndPanelKeys(t, view)
	for _, banned := range []string{"Move", "Discard", "Riichi", "Tsumo"} {
		if strings.Contains(view, banned) {
			t.Errorf(
				"end panel leaks action-footer label %q "+
					"(action footer should be replaced). View:\n%s",
				banned, view,
			)
		}
	}
}

// TestEndPanelRyuukyokuLabelsAndPayments covers all 5 splits of tenpai and
// noten seats (0/4, 1/3, 2/2, 3/1, 4/0).
func TestEndPanelRyuukyokuLabelsAndPayments(t *testing.T) {
	cases := []struct {
		name         string
		tenpai       []game.Seat
		wantDeltas   string
		expectations [4]string
	}{
		{
			name:   "0 tenpai (0/4)",
			tenpai: []game.Seat{},
			// 0 tenpai → all deltas 0.
			expectations: [4]string{"noten", "noten", "noten", "noten"},
		},
		{
			name:         "1 tenpai (1/3) — South",
			tenpai:       []game.Seat{game.SeatSouth},
			wantDeltas:   "+3000",
			expectations: [4]string{"noten", "tenpai", "noten", "noten"},
		},
		{
			name:         "2 tenpai (2/2) — South+West",
			tenpai:       []game.Seat{game.SeatSouth, game.SeatWest},
			wantDeltas:   "+1500",
			expectations: [4]string{"noten", "tenpai", "tenpai", "noten"},
		},
		{
			name:         "3 tenpai (3/1) — North noten",
			tenpai:       []game.Seat{game.SeatEast, game.SeatSouth, game.SeatWest},
			wantDeltas:   "-3000",
			expectations: [4]string{"tenpai", "tenpai", "tenpai", "noten"},
		},
		{
			name:   "4 tenpai (4/0)",
			tenpai: []game.Seat{game.SeatEast, game.SeatSouth, game.SeatWest, game.SeatNorth},
			// 4 tenpai → all deltas 0.
			expectations: [4]string{"tenpai", "tenpai", "tenpai", "tenpai"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := game.NewMatch(7)
			cur := m.CurrentGame()
			cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRyuukyoku{
				TenpaiPlayers: c.tenpai,
			}})

			model := NewWithMatch(HanziRenderer{}, m)
			updated, _ := model.Update(model.botTick())
			mu := updated.(Model)
			view := mu.View().Content

			if !strings.Contains(view, "RYUUKYOKU") {
				t.Errorf("missing RYUUKYOKU header. View:\n%s", view)
			}
			if strings.Contains(view, "-0") || strings.Contains(view, "+0") {
				t.Errorf("a payment of 0 has a sign. View:\n%s", view)
			}
			view = plain(view)
			// Inline tenpai/noten label per seat row.
			seats := []string{"E Kamicha", "S You", "W Shimocha", "N Toimen"}
			for i, seat := range seats {
				wantTag := c.expectations[i]
				seatIdx := strings.Index(view, seat)
				if seatIdx < 0 {
					t.Errorf("seat %s not in view. View:\n%s", seat, view)
					continue
				}
				// The row's tag appears after the seat label and before the
				// next seat label.
				rowEnd := len(view)
				if i+1 < len(seats) {
					if nextIdx := strings.Index(view[seatIdx:], seats[i+1]); nextIdx >= 0 {
						rowEnd = seatIdx + nextIdx
					}
				}
				rowText := view[seatIdx:rowEnd]
				if !strings.Contains(rowText, wantTag) {
					t.Errorf(
						"seat %s row missing tag %q. row=%q",
						seat, wantTag, rowText,
					)
				}
			}
			// Deltas row signature for non-zero cases.
			if c.wantDeltas != "" && !strings.Contains(view, c.wantDeltas) {
				t.Errorf(
					"missing expected deltas substring %q. View:\n%s",
					c.wantDeltas, view,
				)
			}
			wantEndPanelKeys(t, view)
		})
	}
}

// wantYaku checks the list of a hand with these yaku, 1 han each, and 30 fu.
func wantYaku(t *testing.T, view string, names ...string) {
	t.Helper()
	for _, name := range names {
		if !regexp.MustCompile(" " + name + ` [ ·.]+ 1 han `).MatchString(plain(view)) {
			t.Errorf("end panel missing the yaku %s with its han. View:\n%s", name, view)
		}
	}
	wantShown(t, plain(view), fmt.Sprintf("%d han 30 fu ", len(names)), 1)
}

// TestEndPanelTsumoRevealsHandsAndYakuBreakdown asserts the tsumo outcome
// surfaces the same reveal + yaku/han/fu/deltas content as ron, with a TSUMO
// header (no "from <seat>" clause).
func TestEndPanelTsumoRevealsHandsAndYakuBreakdown(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()
	cur.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P6},
		{ID: tile.P7},
		{ID: tile.P8},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M9},
		{ID: tile.M9},
	})
	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeTsumo{
		Winner: game.SeatSouth,
		Tile:   tile.Tile{ID: tile.P5},
		Result: &calc.Result{
			YakuMatches: []yaku.Match{
				{Name: "Riichi", Han: 1},
				{Name: "Pinfu", Han: 1},
				{Name: "Tanyao", Han: 1},
			},
			Han:   3,
			Fu:    30,
			Award: score.Award{Han: 3, Fu: 30, Base: 480, Total: 4000},
		},
	}})

	model := NewWithMatch(HanziRenderer{}, m)
	updated, _ := model.Update(model.botTick())
	mu := updated.(Model)
	view := mu.View().Content

	if !strings.Contains(view, "TSUMO") {
		t.Errorf("end panel missing TSUMO header. View:\n%s", view)
	}
	// Tsumo header SHALL NOT include a "from <seat>" clause.
	if strings.Contains(view, " from ") {
		t.Errorf("TSUMO header should not contain 'from <seat>'. View:\n%s", view)
	}
	wantShown(t, plain(view), "You (South)", 1)
	wantShown(t, plain(view), "on 5p ", 1)
	wantYaku(t, view, "Riichi", "Pinfu", "Tanyao")
	wantEndPanelKeys(t, view)
}

func TestEndPanelRonChankanLabelsHeader(t *testing.T) {
	m := game.NewMatch(7)
	cur := m.CurrentGame()
	cur.SetTestState(game.StateRoundOver{Outcome: game.OutcomeRon{
		Winner: game.SeatSouth,
		Loser:  game.SeatEast,

		Chankan: true,
		Tile:    tile.Tile{ID: tile.M5},
		Result: &calc.Result{
			YakuMatches: []yaku.Match{
				{Name: "Riichi", Han: 1},
				{Name: "Chankan", Han: 1},
			},
			Han:   2,
			Fu:    30,
			Award: score.Award{Han: 2, Fu: 30, Base: 480, Total: 2000},
		},
	}})

	model := NewWithMatch(HanziRenderer{}, m)
	updated, _ := model.Update(model.botTick())
	mu := updated.(Model)
	view := mu.View().Content

	wantShown(t, view, "CHANKAN", 1)
	if strings.Contains(view, "RON") { // one word says it all
		t.Errorf("RON appears next to CHANKAN. View:\n%s", view)
	}
}

// TestMeldsLieInFrontOfTheirSeat looks at which side of the console each meld is.
func TestMeldsLieInFrontOfTheirSeat(t *testing.T) {
	melds := map[game.Seat]string{
		game.SeatEast:  "999s",
		game.SeatSouth: "888s",
		game.SeatWest:  "666s",
		game.SeatNorth: "222s",
	}
	for _, size := range screenSizes {
		t.Run(size.String(), func(t *testing.T) {
			m, g := newTable(t)
			for seat, meld := range melds {
				g.SetTestHand(seat, tiles(t, "147m147s1234z"))
				g.SetTestMeld(seat, game.Meld{
					Kind: game.MeldPon, Tiles: tiles(t, meld), From: seat.Next(),
				})
			}
			m = size.show(m)
			screen, s := wantFit(t, m, size), m.draw()
			for seat, inPlace := range map[game.Seat]func(place) bool{
				game.SeatEast: func(at place) bool {
					return at.row >= s.consoleRow && at.row < s.handRow && at.col < s.console
				},
				game.SeatWest: func(at place) bool {
					return at.row >= s.consoleRow && at.row < s.handRow &&
						at.col >= s.console+s.consoleWidth
				},
				game.SeatNorth: func(at place) bool { return at.row >= s.backsRow && at.row < s.topRow },
				HumanSeat:      func(at place) bool { return at.row >= s.handRow-1 && at.row < s.railRow },
			} {
				found := smallTiles(screen, size.renderer, tiles(t, melds[seat])[0])
				if len(found) != 3 {
					t.Errorf("%d tiles in the meld of seat %d, want 3", len(found), seat)
				}
				for _, at := range found {
					if !inPlace(at) {
						t.Errorf("a tile of seat %d is at %v", seat, at)
					}
				}
			}
			if t.Failed() {
				t.Log("\n" + screen)
			}
		})
	}
}

// TestHumanKanLegalAcrossStates asserts that K is live for an ankan or a
// shouminkan, and not after riichi, without four of a kind, or outside the
// human's own turn.
func TestHumanKanLegalAcrossStates(t *testing.T) {
	makeFiller := func() []tile.Tile {
		return []tile.Tile{
			{ID: tile.M2},
			{ID: tile.M3},
			{ID: tile.M4},
			{ID: tile.P2},
			{ID: tile.P3},
			{ID: tile.P4},
			{ID: tile.S2},
			{ID: tile.S3},
			{ID: tile.S4},
			{ID: tile.M9},
		}
	}

	cases := []struct {
		name      string
		setup     func() *game.Game
		wantLegal bool
	}{
		{
			name: "ankan eligible no riichi",
			setup: func() *game.Game {
				g := game.New(7)
				h := append([]tile.Tile{
					{ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5},
				}, makeFiller()...)
				h = append(h, tile.Tile{ID: tile.M1})
				g.SetTestHand(game.SeatSouth, h)
				g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
				return g
			},
			wantLegal: true,
		},
		{
			name: "shouminkan eligible no riichi",
			setup: func() *game.Game {
				g := game.New(7)
				h := append([]tile.Tile{{ID: tile.M1}}, makeFiller()...)
				h = append(h, []tile.Tile{{ID: tile.S5}, {ID: tile.S6}, {ID: tile.S7}}...)
				g.SetTestHand(game.SeatSouth, h)
				g.SetTestMeld(game.SeatSouth, game.Meld{
					Kind:  game.MeldPon,
					Tiles: []tile.Tile{{ID: tile.M1}, {ID: tile.M1}, {ID: tile.M1}},
					From:  game.SeatEast,
				})
				g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
				return g
			},
			wantLegal: true,
		},
		{
			name: "ankan eligible but riichi declared",
			setup: func() *game.Game {
				g := game.New(7)
				h := append([]tile.Tile{
					{ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5},
				}, makeFiller()...)
				h = append(h, tile.Tile{ID: tile.M1})
				g.SetTestHand(game.SeatSouth, h)
				g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
				g.SetTestRiichiDeclared(game.SeatSouth, true)
				return g
			},
			wantLegal: false,
		},
		{
			name: "only 3-of-a-kind no matching pon",
			setup: func() *game.Game {
				g := game.New(7)
				h := append([]tile.Tile{
					{ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5},
				}, makeFiller()...)
				h = append(h, []tile.Tile{{ID: tile.M1}, {ID: tile.M5}}...)
				g.SetTestHand(game.SeatSouth, h)
				g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
				return g
			},
			wantLegal: false,
		},
		{
			name: "non-AwaitingDiscard state",
			setup: func() *game.Game {
				g := game.New(7)
				h := append([]tile.Tile{
					{ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5}, {ID: tile.P5},
				}, makeFiller()...)
				g.SetTestHand(game.SeatSouth, h)
				g.SetTestState(game.StateAwaitingDraw{Player: game.SeatEast})
				return g
			},
			wantLegal: false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := c.setup()
			m := NewWithGame(HanziRenderer{}, g)
			if got := strings.Contains(keyNames(m.actionKeys()), "K"); got != c.wantLegal {
				t.Errorf("a button for K = %v, want %v", got, c.wantLegal)
			}
		})
	}
}

// TestHandleKanDeclaresAnkan asserts that pressing K with a 4-of-a-kind in
// hand during AwaitingDiscard{Human} fires the ankan input and the engine
// transitions out of the original state.
func TestHandleKanDeclaresAnkan(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M9},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	m := NewWithGame(HanziRenderer{}, g)
	m = m.handleKan()

	if m.ackText != "ankan declared" {
		t.Errorf("ackText = %q, want %q", m.ackText, "ankan declared")
	}
	melds := m.game.Melds(game.SeatSouth)
	if len(melds) != 1 || melds[0].Kind != game.MeldKan || melds[0].KanKind != game.KanAnkan {
		t.Errorf("south melds after ankan = %+v, want one MeldKan{KanAnkan}", melds)
	}
}

// TestHandleKanDeclaresShouminkan asserts that pressing K with an existing
// open MeldPon plus the 4th matching tile in hand fires the shouminkan input
// and the engine moves to AwaitingChankan{Declarer: Human, UpgradeTile}.
func TestHandleKanDeclaresShouminkan(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.S5},
		{ID: tile.S6},
		{ID: tile.S7},
	})
	g.SetTestMeld(game.SeatSouth, game.Meld{
		Kind:  game.MeldPon,
		Tiles: []tile.Tile{{ID: tile.M1}, {ID: tile.M1}, {ID: tile.M1}},
		From:  game.SeatEast,
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	m := NewWithGame(HanziRenderer{}, g)
	m = m.handleKan()

	if m.ackText != "shouminkan declared" {
		t.Errorf("ackText = %q, want %q", m.ackText, "shouminkan declared")
	}
	st, ok := m.game.State().(game.StateAwaitingChankan)
	if !ok {
		t.Fatalf("state after shouminkan = %T, want StateAwaitingChankan", m.game.State())
	}
	if st.Declarer != game.SeatSouth {
		t.Errorf("AwaitingChankan.Declarer = %v, want SeatSouth", st.Declarer)
	}
	if st.UpgradeTile.ID != tile.M1 {
		t.Errorf("AwaitingChankan.UpgradeTile.ID = %v, want M1", st.UpgradeTile.ID)
	}
}

// TestHandleKanDeclaresMinkan asserts that pressing K from AwaitingClaims
// when the human has 3 matching tiles submits the minkan claim, the engine
// leaves AwaitingClaims, and the human gains a MeldKan with KanMinkan.
func TestHandleKanDeclaresMinkan(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.EastWind},
		{ID: tile.SouthWind},
		{ID: tile.WestWind},
		{ID: tile.NorthWind},
	})
	g.SetTestState(game.StateAwaitingClaims{
		Discard:   tile.Tile{ID: tile.P5},
		Discarder: game.SeatEast,
	})

	m := NewWithGame(HanziRenderer{}, g)
	m = m.handleKan()

	if _, stillClaims := m.game.State().(game.StateAwaitingClaims); stillClaims {
		t.Errorf("state still AwaitingClaims after minkan; want transition")
	}
	melds := m.game.Melds(game.SeatSouth)
	if len(melds) != 1 || melds[0].Kind != game.MeldKan || melds[0].KanKind != game.KanMinkan {
		t.Errorf("south melds after minkan = %+v, want one MeldKan{KanMinkan}", melds)
	}
}

// TestHandleKanGreyedDuringRiichi asserts that pressing K while the human
// has declared riichi surfaces a footer note and leaves state untouched.
func TestHandleKanGreyedDuringRiichi(t *testing.T) {
	g := game.New(7)
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.P5},
		{ID: tile.M2},
		{ID: tile.M3},
		{ID: tile.M4},
		{ID: tile.P2},
		{ID: tile.P3},
		{ID: tile.P4},
		{ID: tile.S2},
		{ID: tile.S3},
		{ID: tile.S4},
		{ID: tile.M9},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})
	g.SetTestRiichiDeclared(game.SeatSouth, true)

	m := NewWithGame(HanziRenderer{}, g)
	m = m.handleKan()

	if m.ackText != "kan: not allowed during riichi" {
		t.Errorf("ackText = %q, want %q", m.ackText, "kan: not allowed during riichi")
	}
	st, ok := m.game.State().(game.StateAwaitingDiscard)
	if !ok || st.Player != game.SeatSouth {
		t.Errorf("state after K-during-riichi = %v, want AwaitingDiscard{South}", m.game.State())
	}
	if len(m.game.Melds(game.SeatSouth)) != 0 {
		t.Errorf("melds appended on K-during-riichi: %+v", m.game.Melds(game.SeatSouth))
	}
}

// TestBotTickDuringHumanDiscardDoesNotAutoDiscard reproduces the user-reported
// "auto-discard while navigating" symptom. If a BotTickMsg ever arrives while
// state is StateAwaitingDiscard{HumanSeat}, handleBotTick must not run the bot
// discard logic on the human's hand.
func TestBotTickDuringHumanDiscardDoesNotAutoDiscard(t *testing.T) {
	g := game.New(7)
	// Non-winning, non-tenpai 14-tile hand so the bot logic falls through
	// past tsumo/riichi and into the regular discard path — matching the
	// user-reported "auto-discard while navigating" symptom.
	g.SetTestHand(game.SeatSouth, []tile.Tile{
		{ID: tile.M1},
		{ID: tile.M3},
		{ID: tile.M5},
		{ID: tile.M9},
		{ID: tile.P2},
		{ID: tile.P4},
		{ID: tile.P7},
		{ID: tile.S1},
		{ID: tile.S6},
		{ID: tile.S9},
		{ID: tile.EastWind},
		{ID: tile.SouthWind},
		{ID: tile.WestWind},
		{ID: tile.NorthWind},
	})
	g.SetTestState(game.StateAwaitingDiscard{Player: game.SeatSouth})

	m := NewWithGame(HanziRenderer{}, g)
	preHandLen := len(m.Hand())
	prePondLen := len(m.Pond(HumanSeat))

	updated, _ := m.Update(m.botTick())
	mu := updated.(Model)

	if got := len(mu.Pond(HumanSeat)); got != prePondLen {
		t.Errorf(
			"BotTickMsg during human's discard turn caused auto-discard: human pond grew %d -> %d",
			prePondLen, got,
		)
	}
	if got := len(mu.Hand()); got != preHandLen {
		t.Errorf(
			"BotTickMsg during human's discard turn shrunk human hand %d -> %d (auto-discard)",
			preHandLen, got,
		)
	}
	if st, ok := mu.GameState().(game.StateAwaitingDiscard); !ok || st.Player != game.SeatSouth {
		t.Errorf(
			"state after stale BotTickMsg = %T (player=%v), want StateAwaitingDiscard{SeatSouth}",
			mu.GameState(), st.Player,
		)
	}
}

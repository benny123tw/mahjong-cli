package play

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

// saveVersion is the format of a SavedMatch. Raise it when an old save would be
// read in a wrong way.
const saveVersion = 1

// SavedMatch is a match that Restore can bring back: the start of the current
// hand, and the decisions of the human since then (ADR 0013). It can be written
// as JSON. Compare two saves with == to see whether there is something to write.
type SavedMatch struct {
	Version int `json:"version"`
	game.HandStart

	// Decisions holds one word for each decision, such as "discard:13".
	Decisions string `json:"decisions"`

	// Checksum describes a position that the replay comes through: the one in which
	// the human has to decide. While the bots move, it is still the one right after
	// the last decision, or the deal.
	Checksum string `json:"checksum"`
}

// Validate returns an error when Restore cannot use the save at all.
func (s SavedMatch) Validate() error {
	_, err := s.startHand()
	return err
}

// Points returns the points of the human, as the play screen shows them.
func (s SavedMatch) Points() int {
	points := s.Scores[HumanSeat]
	if strings.Contains(s.Decisions, "riichi") {
		points -= 1000 // the deposit
	}
	return points
}

func (s SavedMatch) startHand() (*game.Match, error) {
	if s.Version != saveVersion {
		return nil, fmt.Errorf("saved match has version %d, want %d", s.Version, saveVersion)
	}
	return game.ResumeMatch(s.HandStart)
}

// Saved returns the match for Restore. It is false when there is nothing to save,
// for example because the match is finished. A match on the end-of-hand panel is
// saved at the start of the next hand.
//
// The call is cheap. The save changes with a new hand, after a decision, and
// when the human has to decide again, but not with each move of the bots.
func (m Model) Saved() (SavedMatch, bool) {
	return m.saved, m.saved.Version != 0
}

// Restore returns the play screen of a saved match. The bots have moved already,
// so it shows the next decision of the human or the end-of-hand panel.
//
// exact is false when the replay did not come through the saved position. The
// match is then back at the start of the hand, and the footer says so. After an
// error the save cannot be used at all.
func Restore(
	renderer Renderer,
	language *text.Texts,
	s SavedMatch,
) (m Model, exact bool, err error) {
	match, err := s.startHand()
	if err != nil {
		return Model{}, false, err
	}
	m, exact = replay(renderer, match, s)
	if !exact {
		match, _ = s.startHand()
		m = NewWithMatch(renderer, match).skipBots()
		m.ackText = language.CannotRestore
	}
	return m.WithLanguage(language).focusDrawnTile(), exact, nil
}

// replay plays the decisions of s from the start of the hand. It reports whether
// it came through the position of s. The replay makes a save of its own on the
// way, so the two are equal there.
func replay(renderer Renderer, match *game.Match, s SavedMatch) (Model, bool) {
	m := NewWithMatch(renderer, match)
	for word := range strings.FieldsSeq(s.Decisions) {
		d, err := parseDecision(word)
		if err == nil {
			m, err = m.skipBots().decide(d)
		}
		if err != nil {
			return m, false
		}
		m = m.settle()
	}
	reached := m.saved == s
	m = m.skipBots()
	return m, reached || m.saved == s
}

// skipBots plays without pauses until the human has to decide or the hand is over.
func (m Model) skipBots() Model {
	// No hand has so many moves. A loop without an end would freeze the screen if
	// the engine ever refused the move of a bot.
	for range 300 {
		if !m.isBotTurn() {
			break
		}
		m = m.moveBot()
	}
	return m
}

// updateSave starts a new save when a new hand was dealt, and fills in a missing
// checksum.
func (m Model) updateSave() Model {
	if m.match == nil {
		return m
	}
	if m.match.IsFinished() {
		m.saved = SavedMatch{}
		return m
	}
	if start := m.match.HandStart(); m.saved.HandStart != start {
		m.saved = SavedMatch{Version: saveVersion, HandStart: start}
	}
	if m.saved.Checksum == "" {
		m.saved.Checksum = checksum(m.match.CurrentGame())
	}
	return m
}

// checksum identifies the position of a hand that is not over. The event log holds
// every draw, discard, and call.
func checksum(g *game.Game) string {
	h := fnv.New64a()
	log := strings.Join(g.EventLog(), "\n")
	fmt.Fprintf(h, "%T %v %v %s", g.State(), g.State(), g.DoraIndicators(), log)
	for s := range game.Seat(4) {
		fmt.Fprint(h, g.Hand(s))
	}
	return strconv.FormatUint(h.Sum64(), 16)
}

// decision is one choice of the human: an input on the own turn, or the answer
// while a tile is open for claims.
type decision struct {
	input game.Input // nil for an answer
	claim game.Claim
}

// decide applies a decision and adds it to the save. It must not be a bot's turn.
func (m Model) decide(d decision) (Model, error) {
	var err error
	if d.input != nil {
		_, err = m.game.Step(d.input)
	} else {
		err = m.submitClaims(d.claim)
	}
	if err == nil {
		m.saved.Decisions = strings.TrimSpace(m.saved.Decisions + " " + d.String())
		m.saved.Checksum = "" // updateSave fills it in
	}
	return m, err
}

var claimWords = [...]string{
	game.ClaimPass: "pass",
	game.ClaimChi:  "chi",
	game.ClaimPon:  "pon",
	game.ClaimKan:  "kan",
	game.ClaimRon:  "ron",
}

// String returns the word for a decision in a saved match.
func (d decision) String() string {
	switch in := d.input.(type) {
	case game.InputDiscard:
		if in.Riichi {
			return fmt.Sprintf("riichi:%d", in.Index)
		}
		return fmt.Sprintf("discard:%d", in.Index)
	case game.InputDeclareTsumo:
		return "tsumo"
	case game.InputDeclareAnkan:
		return "ankan:" + tile.New(in.TileID).String()
	case game.InputDeclareShouminkan:
		return "shouminkan:" + tile.New(in.TileID).String()
	}
	word := claimWords[d.claim.Kind]
	if d.claim.Kind == game.ClaimChi {
		pair := d.claim.ChiTiles
		word += ":" + tile.New(pair[0]).String() + tile.New(pair[1]).String()
	}
	return word
}

// parseDecision is the inverse of String. The engine checks later whether the
// decision is legal.
func parseDecision(word string) (decision, error) {
	verb, arg, _ := strings.Cut(word, ":")
	switch verb {
	case "discard", "riichi":
		index, err := strconv.Atoi(arg)
		return decision{input: game.InputDiscard{Index: index, Riichi: verb == "riichi"}}, err
	case "tsumo":
		return decision{input: game.InputDeclareTsumo{}}, nil
	case "ankan":
		t, err := tile.ParseOne(arg)
		return decision{input: game.InputDeclareAnkan{TileID: t.ID}}, err
	case "shouminkan":
		t, err := tile.ParseOne(arg)
		return decision{input: game.InputDeclareShouminkan{TileID: t.ID}}, err
	}

	kind := slices.Index(claimWords[:], verb)
	if kind < 0 {
		return decision{}, fmt.Errorf("unknown decision %q", word)
	}
	claim := game.Claim{Kind: game.ClaimKind(kind)}
	if claim.Kind == game.ClaimChi {
		pair, err := tile.ParseTiles(arg)
		if err != nil || len(pair) != 2 {
			return decision{}, fmt.Errorf("chi with %q instead of two tiles", arg)
		}
		claim.ChiTiles = [2]uint8{pair[0].ID, pair[1].ID}
	}
	return decision{claim: claim}, nil
}

package menu

import (
	"regexp"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/benny123tw/mahjong-cli/internal/game"
	"github.com/benny123tw/mahjong-cli/internal/play"
	"github.com/benny123tw/mahjong-cli/internal/text"
)

const (
	newGameStart = iota
	newGameSeed
	newGameLength
	newGameRedFives
)

// newGame is the screen with the options of a new match.
type newGame struct {
	cursor int
	seed   string // as typed; empty is random
	rules  game.MatchOptions
}

func openNewGame() newGame {
	return newGame{rules: game.MatchOptions{Akadora: true}}
}

func (s newGame) rows(t *text.Texts) []row {
	seed := s.seed
	if seed == "" {
		seed = t.Random
	}
	if _, err := s.seedNumber(); err != nil {
		seed += "  " + t.NotValid
	}
	length, redFives := t.Hanchan, t.On
	if s.rules.EastOnly {
		length = t.EastOnly
	}
	if !s.rules.Akadora {
		redFives = t.Off
	}
	return []row{
		newGameStart:    {label: t.Start},
		newGameSeed:     {label: t.Seed, value: seed},
		newGameLength:   {label: t.Length, value: choice(length)},
		newGameRedFives: {label: t.RedFives, value: choice(redFives)},
	}
}

func (s newGame) update(m *Model, msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		s = s.typeSeed(strings.TrimSpace(msg.Content))
	case tea.KeyPressMsg:
		key := msg.String()
		s.cursor = moveCursor(s.rows(m.texts()), s.cursor, key)
		switch key {
		case "esc":
			return mainMenu{cursor: mainNewGame}, nil
		case "enter":
			switch s.cursor {
			case newGameStart:
				return s.start(m)
			case newGameSeed:
				s.cursor = newGameStart
			default:
				s = s.change()
			}
		case "left", "h", "right", "l":
			s = s.change()
		case "backspace":
			if s.cursor == newGameSeed && s.seed != "" {
				s.seed = s.seed[:len(s.seed)-1]
			}
		default:
			s = s.typeSeed(key)
		}
	}
	return s, nil
}

// change flips the selected option. Every option has two values, so both
// directions do the same.
func (s newGame) change() newGame {
	switch s.cursor {
	case newGameLength:
		s.rules.EastOnly = !s.rules.EastOnly
	case newGameRedFives:
		s.rules.Akadora = !s.rules.Akadora
	}
	return s
}

// seedPattern allows one digit more than an int64 has. A number that is too
// large then stays on the screen as it was typed, instead of losing its end and
// becoming another seed.
var seedPattern = regexp.MustCompile(`^(-?)0*([0-9]{0,20})$`)

// typeSeed adds the input to the seed. It ignores an input that does not lead to
// a number as a whole, because the digits alone would be another seed.
func (s newGame) typeSeed(input string) newGame {
	if s.cursor != newGameSeed {
		return s
	}
	if parts := seedPattern.FindStringSubmatch(s.seed + input); parts != nil {
		s.seed = parts[1] + parts[2]
	}
	return s
}

func (s newGame) seedNumber() (int64, error) {
	if s.seed == "" {
		return 0, nil
	}
	return strconv.ParseInt(s.seed, 10, 64)
}

func (s newGame) start(m *Model) (screen, tea.Cmd) {
	seed, err := s.seedNumber()
	switch {
	case err != nil:
		return s, nil // the seed row says so
	case m.unusable || m.saved != play.SavedMatch{}:
		return replaceSave{options: s, seed: seed}, nil
	}
	return m.startMatch(seed, s.rules)
}

func (s newGame) view(m Model) string {
	keys := m.texts().NewGameKeys
	if s.cursor == newGameSeed {
		keys = m.texts().SeedKeys
	}
	return m.page(indent+m.texts().NewGame, s.rows(m.texts()), s.cursor, keys)
}

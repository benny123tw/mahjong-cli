// Package text holds the texts of the menu and the play screen.
//
// Every text is a field of Texts, and a language is one value of it. The engine
// does not know this package: it answers with codes and errors, and the screens
// look up what to show for them.
package text

import "slices"

// Languages has every language, in the order in which the screens offer them.
var Languages = []*Texts{&English, &TraditionalChinese}

// Texts is every text of the screens in one language. A text with verbs is a
// format for fmt.Sprintf. The verbs are the same in all languages.
type Texts struct {
	Code string // names the language in the settings and on the command line
	Name string // in the language itself, for a player who cannot read the others

	// Both the menu and the play screen.

	Hands    [8]string // from East 1 to South 4
	TooSmall string    // the needed and the real width and height of the terminal

	// The first screen of the menu.

	Title         string
	Continue      string
	NewGame       string
	Settings      string
	Quit          string
	MainKeys      string
	SavedMatch    string // hand, honba, points
	CannotRead    string
	MatchNotSaved string

	// The question before a new match replaces the saved one.

	Replace     string
	No          string
	Yes         string
	ReplaceKeys string

	// The options of a new match.

	Start       string
	Seed        string
	Random      string
	NotValid    string
	Length      string
	Hanchan     string
	EastOnly    string
	RedFives    string
	On          string
	Off         string
	NewGameKeys string
	SeedKeys    string

	// The settings.

	Tiles        string
	Language     string
	Chinese      string
	ASCII        string
	SettingsKeys string
	NotSaved     string

	// The names of the players.

	Winds     [4]string // from East to North
	WindMarks [4]string // for places with little room, such as the source of a meld
	AnkanMark string    // takes the place of the wind on a concealed kan
	You       string    // follows the wind of the human
	Kamicha   string
	Toimen    string
	Shimocha  string

	// CardNames says that a sentence calls a tile as its card shows it, such as 5筒.
	// Without cards it is the code, such as 5p.
	CardNames bool

	// The table.

	Status       string   // hand, honba, riichi sticks, wall, dora, wind, points
	ShortStatus  []string // the same with the mark of the wind, and shorter each time
	Centre       Centre
	NarrowCentre Centre
	Riichi       string // the badge of a seat
	Furiten      string // the badge of the human
	YourDiscards string
	Earlier      string // the number of discards that are not shown
	More         string // the number of melds that are not shown

	// The waits of the human.

	Waits      string
	NotTenpai  string // shanten
	Afterwards string // the tile to discard

	// The keys on the human's own turn. The short ones are for a narrow terminal.

	KeyMove         string
	KeyJump         string
	KeyDiscard      string
	KeyRiichi       string
	KeyTsumo        string
	KeyKan          string
	KeyPeek         string
	KeyYaku         string
	KeyQuit         string
	KeyDiscardShort string
	KeyRiichiShort  string
	KeyTsumoShort   string

	// The keys while the tile of another seat is open for claims.

	CallPon        string
	CallChi        string
	CallKan        string
	CallRon        string
	CallRonFuriten string
	CallPass       string
	CallPeek       string
	CallYaku       string
	ChooseChi      string
	ChooseChiBack  string

	// The answers to a key press.

	TsumoNotYourTurn   string
	TsumoOnlyAfterDraw string
	TsumoNoYaku        string
	TsumoNotWinning    string
	RonNoYaku          string
	RonNotWinning      string
	RonFuriten         string
	DiscardOnlyDrawn   string
	NoPon              string
	NoChi              string
	NoKan              string
	NoSelfKan          string
	NoKanInRiichi      string
	AnkanDeclared      string
	ShouminkanDeclared string
	RiichiTwice        string
	RiichiOpenHand     string
	RiichiShortWall    string
	RiichiNotTenpai    string
	RiichiNoPoints     string
	CannotRestore      string

	// The guide to the yaku. A tab has the yaku of one value: 1 han, 2 han, 3 han or
	// more, and yakuman.

	GuideTitle      string
	GuideTabs       [4]string
	GuideHan        string // han
	GuideOpenHan    string // han, and han of an open hand
	GuideYakuman    string
	GuideClosedOnly string // follows the value
	GuideKeys       string

	// The panel at the end of a hand.

	Ron       string // winner, tile, loser
	Chankan   string // the same
	Tsumo     string // winner, tile
	Ryuukyoku string
	Win       string // marks the winner
	Tenpai    string
	Noten     string
	Yaku      string // the first yaku
	NoYaku    string
	Dora      string // han
	UraDora   string // tiles
	Totals    string // han, fu, base points
	Yakuman   string // base points
	// KeyContinue goes on to the next hand, or to the standings after the last one.
	KeyContinue string

	// The standings at the end of a match.

	HanchanOver    string
	EastOnlyOver   string
	ReasonHanchan  string
	ReasonEastOnly string
	ReasonTobi     string // the player below 0
	QuitStandings  string

	// YakuNames has the yaku by the name that the engine gives them. English does
	// not need it, because it uses the same names.
	YakuNames map[string]string

	// YakuRules says what each yaku needs, by the same names. The guide has room for
	// two lines. Chinese needs its own line break, because it has no spaces to break at.
	YakuRules map[string]string
}

// ByCode returns the language with the code, or nil when there is none.
func ByCode(code string) *Texts {
	i := slices.IndexFunc(Languages, func(t *Texts) bool { return t.Code == code })
	if i < 0 {
		return nil
	}
	return Languages[i]
}

// YakuName returns the name of a yaku of the engine.
func (t *Texts) YakuName(name string) string {
	if translated, ok := t.YakuNames[name]; ok {
		return translated
	}
	return name
}

// Centre is the text in the middle of the table, one field for each row.
type Centre struct {
	Round string // hand
	Honba string
	Wall  string
	Dora  string
	You   string // wind, points; a second row is possible
}

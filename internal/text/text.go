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

	// The names of the players. A name says the place at the table first, because that
	// does not change in a match.

	Winds     [4]string // from East to North
	WindMarks [4]string // for places with little room, such as the source of a meld
	AnkanMark string    // takes the place of the wind on a concealed kan
	You       string
	Kamicha   string
	Toimen    string
	Shimocha  string
	Player    string // place, wind

	// CardNames says that a sentence calls a tile as its card shows it, such as 5筒.
	// Without cards it is the code, such as 5p.
	CardNames bool

	// The top of the screen, and the panel beside the table.

	Honba  string // honba
	Sticks string // riichi sticks
	Wall   string // tiles in the wall
	Dora   string
	Scores string
	Log    string
	Riichi string

	// The moves of a hand.

	MoveDiscard    string // tile
	MoveRiichi     string // tile
	MoveChi        string // tile, mark of the wind of its source
	MovePon        string // the same
	MoveMinkan     string // the same
	MoveAnkan      string // tile
	MoveShouminkan string // tile

	// The rail below the table. The offer comes before a tile.

	Offer     string // player
	OfferKan  string // the same, for the tile of a kan
	ChooseChi string
	Furiten   string
	Waits     string // before the tiles
	NotTenpai string // shanten
	After     string // the tile to discard

	// The labels of the keys.

	KeyMove      string
	KeyDiscard   string
	KeyRiichi    string
	KeyTsumo     string
	KeyRon       string
	KeyPon       string
	KeyChi       string
	KeyKan       string
	KeyPass      string
	KeyBack      string
	KeyPeek      string
	KeyYaku      string
	KeyQuit      string
	KeyNextHand  string
	KeyStandings string
	KeyHands     string
	KeySelect    string
	KeyHan       string
	KeyClose     string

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

	GuideTabs       [4]string
	GuideOpen       string // han of an open hand
	GuideClosedOnly string

	// The panel at the end of a hand.

	Ron        string
	Chankan    string
	Tsumo      string
	Ryuukyoku  string
	WinOn      string // tile
	WinFrom    string // tile, loser
	WallIsOver string
	UraDora    string
	NoYaku     string
	Han        string    // han
	HanFu      string    // han, fu
	Limits     [5]string // from mangan to yakuman
	Points     string    // follows a number
	Ranks      [4]string
	Tenpai     string
	Noten      string

	// The standings at the end of a match.

	Final          string
	HanchanOver    string
	EastOnlyOver   string
	ReasonHanchan  string
	ReasonEastOnly string
	ReasonTobi     string // the player below 0

	// YakuNames has the yaku by the name that the engine gives them. English does
	// not need it, because it uses the same names.
	YakuNames map[string]string

	// YakuRules says what each yaku needs, by the same names.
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

# mahjong-cli

A Japanese riichi mahjong CLI: an interactive terminal game (`mahjong`) and a
hand-calculator (`mahjong calc`). Built in Go with Bubble Tea and Lip Gloss.

The play screen is a full hanchan (East and South rounds) or a short East-only
match against three bots; the calculator analyzes a 13- or 14-tile hand and
reports shanten/machi or full yaku/fu/score breakdowns.

## Install

Homebrew (macOS and Linux):

```sh
brew install --cask benny123tw/tap/mahjong
```

Pre-built binary:

```sh
curl -sSfL https://raw.githubusercontent.com/benny123tw/mahjong-cli/main/install.sh \
  | sh -s -- -b /usr/local/bin
```

Pin a specific version by appending the tag:

```sh
curl -sSfL https://raw.githubusercontent.com/benny123tw/mahjong-cli/main/install.sh \
  | sh -s -- -b /usr/local/bin v0.1.0
```

Or use Go (requires Go 1.26+):

```sh
go install github.com/benny123tw/mahjong-cli/cmd/mahjong@latest
```

Or build from source:

```sh
git clone https://github.com/benny123tw/mahjong-cli
cd mahjong-cli
go build -o mahjong ./cmd/mahjong
```

## Usage

### Main menu

```sh
mahjong                      # open the main menu
```

New game sets the seed, the length, and the red fives of a match. The seed is a
whole number, and an empty seed or 0 picks a random one. `Q` leaves the match and
goes back to the menu. When the program ends, it prints the seed of the last match.

Settings sets the tile style, Chinese characters or ASCII, and the language of the
screens, English or Traditional Chinese (繁體中文). You can change the language in
the middle of a saved match. The menu keeps the settings in
`mahjong-cli/settings.json` in your config directory:
`~/Library/Application Support` on macOS, `~/.config` on Linux, or `%AppData%` on
Windows.

Continue goes on with the last match, also after you closed the terminal. The menu
saves the match after every decision, in `match.json` next to the settings. There
is one save, so New game asks before it replaces it. A finished match has no save.
Two menus that are open at the same time overwrite each other's save.
After an update, a match can go back to the start of its hand.

The bottom left corner shows the version of a release. `mahjong version` also names
other builds.

When the input or the output is not a terminal, `mahjong` prints the help text.

### Play

`mahjong play` starts a match at once, without the menu. It neither reads nor writes
the saved match.

```sh
mahjong play                 # play a hanchan against three bots
mahjong play --seed 42       # deterministic shuffle (printed at startup)
mahjong play --ascii         # codes on the tiles (5p), not Chinese characters
mahjong play --no-akadora    # disable red fives
mahjong play --east-only     # short match that ends after East 4
mahjong play --lang zh-TW    # the screens in Traditional Chinese, or in English with en
mahjong play --demo-end ron  # boot directly into the end-of-hand reveal panel
                             # (useful for inspecting the win/draw display)
```

Without `--ascii` and `--lang`, the tile style and the language come from the
settings of the main menu. `--ascii=false` gives you Chinese characters for one match.

`--demo-end` accepts: `ron`, `tsumo`, `chankan`, `ryuukyoku`.

The tiles have Chinese characters, such as 五 over 萬 for the five of man. A red
five is red and underlined. The selected tile lies one row higher than the others.

The terminal needs at least 64 columns and 24 rows. From 80 columns, the table also
shows the hands at the sides, and from 118 columns a panel with the dora, the points,
and the last moves. From 36 rows, the tiles in the ponds have a front edge. The screen
works with all colors, with 256 or 16, and without any (`NO_COLOR=1`).

### Keymap (during play)

| Key       | Action                                                                            |
| --------- | --------------------------------------------------------------------------------- |
| `←` / `→` | Move cursor between tiles in your hand                                            |
| `1` – `9` | Jump cursor to a hand position                                                    |
| `D`       | Discard the tile under the cursor                                                 |
| `R`       | Riichi when on your turn (tenpai + closed hand + ≥ 1000 pts); Ron in call window  |
| `T`       | Tsumo (self-draw win)                                                             |
| `P`       | Pon — call a triplet on an opponent discard                                       |
| `C`       | Chi — call a sequence (kamicha only); `1` – `3` choose when several are possible  |
| `K`       | Kan — ankan or shouminkan on your turn; minkan in the call window                 |
| `Spc`     | Pass the call window                                                              |
| `?`       | Peek — toggle the waits, or the shanten when the hand is not tenpai               |
| `Y`       | Yaku — open or close the guide to the yaku                                        |
| `Q`       | Quit, or go back to the main menu                                                 |
| `Enter`   | Continue after the end of a hand                                                  |
| `V`       | Hands — show the hands of the others at the end, when they do not fit at once     |

The drawn tile lies apart from the sorted hand. The cursor jumps to it after each
draw, so a single `D` press discards it again. Below the table, a button shows each
action that you can do now.

The result of a hand stays on the screen until you press `Enter`. `V`, `Y`, and `Q`
work there too. All other keys do nothing, so that a key for the table cannot skip it.

### Mouse

You can also click, in the menu and during a match. A click on a button or on a key at
the bottom of the screen does the same as the key, and a click on a row of the menu
selects it and presses `Enter`. What a click would hit lights up under the mouse. The
light goes away when you press a key, and comes back when you move the mouse.

To discard a tile, click it, and then click it again. The first click raises the tile,
and the second one discards it. The drawn tile is raised already, so one click discards
it.

In the guide to the yaku, click a value or a yaku. The wheel moves through the guide and
the menu. When new buttons come up, they ignore clicks for a moment, so that a double
click or a late click does not press a button that you have not seen yet.

While the program runs, the terminal sends it the mouse, so you cannot select text in the
usual way. Most terminals select text while you hold `Shift`. In iTerm2, hold `Option`,
and in the Terminal of macOS, hold `Fn`.

### Guide to the yaku

The guide has the value and the rule of every yaku, and an example hand when the
yaku depends on the tiles. `←` / `→` choose a value, `↑` / `↓` choose a yaku, and `Y`
or `Esc` closes the guide. Your hand stays on the screen, and the bots wait until you
close it.

### Calc

```sh
mahjong calc 234m234p234s33z111p --tsumo --riichi    # 14-tile, tsumo win
mahjong calc 234m234p234s33z11p                      # 13-tile, shanten + machi
mahjong calc 234m234p234s33z111p --dora 1m           # add a dora indicator
mahjong calc 234m234p234s33z111p --seat E --round E  # dealer wind context
```

Tile codes: `1m`..`9m`, `1p`..`9p`, `1s`..`9s` for the suits; `1z`..`7z`
for honors (`1z`–`4z` = E/S/W/N winds, `5z`/`6z`/`7z` = Haku/Hatsu/Chun);
`0m`/`0p`/`0s` for red fives. Tiles of one suit can share the letter, so
`234m` is the same as `2m3m4m`. For a 14-tile hand, the last tile is treated
as the winning tile.

## Yaku coverage

All standard riichi yaku, all yakuman (each hand pays one), and the situational
group (ippatsu, haitei, houtei, rinshan, chankan, double riichi, tenhou,
chiihou). Fu calculation includes the kan-aware path. Akadora is on by
default (toggle with `--no-akadora`). Ura-dora count for a winner in riichi.

## Project layout

```
cmd/mahjong/               # binary entrypoint (main package)
cmd/                       # cobra subcommands (play, calc, version, root)
internal/menu/             # Bubble Tea TUI: main menu, new game, settings, saves and hosts a match
internal/play/             # Bubble Tea TUI: the table, its keys, the yaku guide, the end panel
internal/paint/            # canvas, palettes, and large letters for the screens
internal/game/             # state machine, match progression, payouts, kan flow
internal/store/            # settings and the saved match, as JSON files
internal/text/             # all texts of the menu and the play screen, one file per language
internal/riichi/
  ├── tile/                # tile types, parser, sort
  ├── hand/                # decomposition, shanten, machi
  ├── yaku/                # yaku detectors
  ├── score/               # han/fu/base/payout tables
  └── calc/                # top-level Analyze entry point
docs/adr/                  # architecture decision records
```

## Development

```sh
go test ./...           # all tests
go test -race ./...     # with race detector (CI uses this)
golangci-lint run ./...
```

The decisions behind the design, including the house rules of the game, are in
[`docs/adr/`](docs/adr/).

CI runs `go test -race ./...` and `golangci-lint run ./...` on every push and
PR to `main`.

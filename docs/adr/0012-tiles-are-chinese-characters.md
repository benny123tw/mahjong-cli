# 12. Tiles are drawn with Chinese characters

## Status

Accepted on 2026-12-31. Replaces the Unicode mahjong symbols of 2026-04-26. Changed on 2027-01-01: the tiles lie on a table. The ASCII tiles are cards too, and the selected tile is higher than the others.

## Context

The first screen drew each tile with one symbol of the Unicode block for mahjong tiles, from U+1F000 to U+1F02B. Players had three problems with them:

- **The symbols are too small.** One symbol holds a frame and two characters in a little more than one column. On macOS with a font size of 14 points, the character 五 in the symbol for five man is about 5 points high. The same character as normal text is about 11 points high.
- **They look different on each computer.** Fonts for terminals do not contain the symbols, so the system takes them from another font. On macOS, that font is Apple Symbols.
- **The red dragon breaks the columns.** Unicode gives U+1F004 a width of two columns and all other tiles a width of one.

A symbol also has only one colour, and a red five looked the same as a normal five.

## Decision

- A tile is a small card made of ordinary Chinese characters on an ivory background. The number is above the suit: 萬, 筒, or 索.
- Every tile is four columns wide. A tile in a hand has two rows. A discard or a tile in a meld has one row and an Arabic number, such as `5萬`.
- The cards have no border. Each one has a thin left edge. A tile in a hand also has a front edge below it, which is half a row high.
- A red five is red and underlined. The selected tile lies one row higher than the others. Both the underline and the row show without colour.
- `--ascii` writes codes such as `5p` on the same cards. It is for players who do not read the characters, and for fonts without them.

We rejected these alternatives:

- **The Unicode symbols as a third style.** Nobody needs them when the other two styles exist, and they need their own column widths.
- **Pictures in the terminal**, such as with the graphics protocol of kitty. Only some terminals can show them, so the game would still need a text style.
- **A web page in place of the terminal.** The engine could run there, because it does not know the TUI ([0001](0001-engine-does-not-know-the-tui.md)). The game would then no longer run in a terminal, which is the purpose of this project.

## Consequences

- A Chinese character is two columns wide in every terminal, so the columns line up.
- The edges of a card are block characters, which a terminal can also be set to draw two columns wide. With `RUNEWIDTH_EASTASIAN=1`, the left edge is an ASCII character and the front edge is not there, so the cards keep their width.
- Pin and sou tiles show their names, not their circles and bamboo sticks.
- The hand needs more rows, and a discard needs one more column, than with the symbols. The smallest terminal is now 64x24 for both styles. See [0011](0011-layout-uses-discrete-tiers.md).
- The player has to read the numbers, suits, and honors in Chinese, or use `--ascii`.

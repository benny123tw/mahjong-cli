# 14. The screens have languages, the engine does not

## Status

Accepted on 2027-01-01. Changed on 2027-01-01: the play screen has a guide to the yaku. Changed on 2027-01-01: the texts of the table are short enough for every terminal. Changed on 2027-01-01: the name of the game is a picture.

## Context

All texts on the screens were in English. Players asked for Traditional Chinese. Three things make this more than a list of words:

- A Chinese character is two columns wide, and the smallest terminal has 64 columns.
- The checksum of a saved match includes texts of the engine ([0013](0013-a-saved-match-replays-the-hand.md)). If they followed the language, a match could not continue after a change of the language.
- Scripts can read the output of `mahjong calc` and the errors on stderr.

## Decision

- **The screens have a language: English or Traditional Chinese.** English is the default. We do not read `LANG`, because Windows does not have it and macOS does not always set it.
- **The settings of the main menu hold the language**, next to the tile style. `mahjong play` uses it too, and `--lang` wins for one match. A saved match does not hold a language, so it continues in the one that is set now.
- **A language is one value of the struct `text.Texts`**, with one field for each text. A wrong field name does not compile. A test finds a text that is missing, or that has other format verbs than the English one.
- **The engine has no language.** It answers with codes and errors, and the play screen looks up the text. The engine's names of the yaku are codes too: `yaku.Names` lists them, and a test finds a yaku without a translation.
- **Yaku have their Chinese names on the Chinese screens**, such as 斷么九, and their romanized names on the English ones.
- **The rule of a yaku in the guide is a text of the screens**, in `YakuRules`, by the same codes. Its han and its example are in `internal/play`, and a test scores every example with the engine.
- **A tile in a sentence has its Chinese name, such as 5筒, only when the cards are Chinese too.** With `--ascii` the tiles show codes, so the sentences use the same codes.
- **The name of the game on the menu is MAHJONG in every language.** It is a picture made of seven tiles and the name of the program, so it is not a field of `text.Texts`.
- **`mahjong calc`, `--help`, and the errors on stderr stay in English.**

We rejected these alternatives:

- **A translation package, such as `go-i18n`.** Two languages with little more than 100 texts need no plural rules and no files that are loaded at run time.
- **A map from the English text to its translation.** A missing translation would only show at run time, and a small change of an English text would lose its translation.

## Consequences

- A new text needs a value in every language before the tests pass.
- A new language is a new file in `internal/text` and one entry in `text.Languages`. The layout tests then run for it too.
- The layout measures columns, not letters. A test draws every screen at 64x24, so a text that is too long for it does not pass.
- Someone who reads the language has to check its words, because no test can.

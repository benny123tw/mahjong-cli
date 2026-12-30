# 2. A tile is an ID plus a red flag

## Status

Accepted on 2026-04-26.

## Context

Almost every rule counts tiles or looks at neighbours: shanten, waits, and most yaku. A red five behaves as a normal five in all of these rules. It only adds one han.

## Decision

`tile.Tile` has two fields:

- `ID` is a number from 0 to 33. It covers man, pin, sou, and then the honors.
- `Red` marks a red five. It is not part of the ID.

We rejected strings such as `"5p"`, because they are slow to compare and easy to get wrong. We rejected a suit and rank pair, because ID arithmetic is simpler in the search code. We rejected separate IDs for red fives, because every shape rule would then have to convert them back.

## Consequences

- A hand can be counted into an array of 34 numbers.
- `==` on two tiles also compares the red flag. Code that means "the same kind of tile" has to compare `ID`.
- Text input writes a red five as `0m`, `0p`, or `0s`.

## Source

`openspec/changes/archive/2026-04-26-add-hand-calculator/design.md` in the tag `spectra-final`.

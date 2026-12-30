# 5. One seed reproduces a match

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: a repeated hand gets a new wall.

## Context

A bug in a mahjong game often needs one exact deal to show up. Tests need the same deal on every run.

In the first design, the seed of a hand was the match seed plus the hand number. The hand number does not change when the dealer repeats, so the repeated hand had the same wall. A match in which the dealer won could then replay the same hand without end.

## Decision

- `--seed` sets the seed of a match. Without the flag, the program picks one and prints it.
- Each hand uses the match seed plus the number of hands already played, repeats included.
- The random generator that shuffles the wall also makes the random choices of the bots.
- Red fives replace normal fives before the shuffle, so the shuffle stays the only source of randomness in the wall.

We rejected a cryptographic generator, because it cannot be seeded.

## Consequences

- The same seed and the same key presses give the same match.
- A bug report only needs the seed and the key presses.
- One more random choice in a bot changes the rest of that hand for every seed. Golden files may then need an update.
- Hand 2 of seed 7 has the same wall as hand 1 of seed 8. This is harmless.

## Source

- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`
- `openspec/changes/archive/2026-05-02-add-akadora/design.md`
- `openspec/changes/archive/2026-05-02-add-multi-round/design.md`

All files are in the tag `spectra-final`.

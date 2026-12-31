# 5. One seed reproduces a match

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: a repeated hand gets a new wall. Changed on 2027-01-01: a saved match depends on this record.

## Context

A bug in a mahjong game often needs one exact deal to show up. Tests need the same deal on every run.

In the first design, the seed of a hand was the match seed plus the hand number. The hand number does not change when the dealer repeats, so the repeated hand was the same deal again.

## Decision

- `--seed` sets the seed of a match. Without the flag, or with 0, the program picks one. It always prints the seed.
- Each hand uses the match seed plus the number of hands already played, repeats included.
- The random generator that shuffles the wall also makes the random choices of the bots.
- Red fives replace normal fives before the shuffle, so the shuffle stays the only source of randomness in the wall.

We rejected random numbers from the operating system, because a match could then not be repeated.

## Consequences

- The same seed, options, and decisions of the player give the same match. A bug report needs these three.
- A saved match plays its current hand again in this way. See [0013](0013-a-saved-match-replays-the-hand.md).
- One more random choice in a bot shifts all later random choices of that hand. Matches with an old seed can then go differently.
- Hand 2 of seed 7 has the same wall as hand 1 of seed 8. This is harmless.

## Source

- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`
- `openspec/changes/archive/2026-05-02-add-akadora/design.md`
- `openspec/changes/archive/2026-05-02-add-multi-round/design.md`

All files are in the tag `spectra-final`.

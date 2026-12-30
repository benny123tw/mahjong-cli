# 3. Score the best decomposition

## Status

Accepted on 2026-04-26. Changed on 2026-12-30: a real yakuman wins over a counted yakuman of the same value.

## Context

Some winning hands can be read in more than one way, and each reading can have different yaku and fu. The rules give the player the reading that is worth the most.

## Decision

- The hand package lists every way to read a winning hand.
- Each yaku is a function that looks at one reading. It does not know about the other yaku.
- `yaku.Evaluate` applies the rules between yaku afterwards. A stronger yaku replaces the weaker one it contains, and a yakuman removes all normal yaku.
- Fu are computed from the same reading as the yaku.
- `calc.Analyze` scores every reading that has a yaku and keeps the best one.
- Facts about the turn, such as ippatsu or a rinshan draw, come in as flags in the context. The game sets them from its own state. The scoring code never looks at a game.

We rejected a lookup table of all hand shapes, because it needs tens of megabytes to speed up a calculation that is already fast enough.

## Consequences

- A yaku that depends only on the tiles is one function and one entry in the list of detectors. If it replaces another yaku, it also needs a line in the table `supersededBy`.
- A yaku that depends on the turn also needs a flag. The flag passes through three packages: `game`, `calc`, and `yaku`.
- Yaku and fu can never come from two different readings of the hand.
- A hand with several readings is scored several times.

## Source

`openspec/changes/archive/2026-04-26-add-hand-calculator/design.md` in the tag `spectra-final`.

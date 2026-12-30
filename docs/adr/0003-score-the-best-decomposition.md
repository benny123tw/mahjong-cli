# 3. Score the best decomposition

## Status

Accepted on 2026-04-26.

## Context

Some winning hands can be read in more than one way, and each reading can have different yaku and fu. The rules give the player the reading that is worth the most.

## Decision

- The hand package lists every way to read a winning hand.
- Each yaku is a function that looks at one reading. It does not know about the other yaku.
- `yaku.Evaluate` applies the rules between yaku afterwards. A stronger yaku replaces the weaker one it contains, and a yakuman removes all normal yaku.
- Fu are computed from the same reading as the yaku.
- `calc.Analyze` scores every reading and keeps the best one. A real yakuman wins over a counted yakuman of the same value.

We rejected a lookup table of all hand shapes, because it needs tens of megabytes to speed up a calculation that is already fast enough.

## Consequences

- A new yaku is one function and one entry in the list of detectors. If it replaces another yaku, it also needs a line in the table `supersededBy`.
- Yaku and fu can never come from two different readings of the hand.
- A hand is scored several times, once for each reading.

## Source

`openspec/changes/archive/2026-04-26-add-hand-calculator/design.md` in the tag `spectra-final`.

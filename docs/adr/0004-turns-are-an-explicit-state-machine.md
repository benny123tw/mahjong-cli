# 4. Turns are an explicit state machine

## Status

Accepted on 2026-05-02.

## Context

After a discard, up to three other players can interrupt the turn. The human answers through key presses, which arrive as messages. The engine has to stop at each decision and wait.

## Decision

A hand is always in one named state:

| State | Waits for |
| --- | --- |
| `StateAwaitingDraw` | the player to draw |
| `StateAwaitingDiscard` | a discard, a tsumo, or a kan. After a chi or pon, only a discard |
| `StateAwaitingClaims` | the other players to claim the discard or pass |
| `StateAwaitingChankan` | the other players to ron the tile of an added kan or pass |
| `StateRoundOver` | nothing, because the hand has ended |

`Game.Step` takes one input and either moves to the next state or returns an error. An input that is rejected changes nothing.

Three choices need a reason:

- **The chankan window is a state of its own.** Only ron is legal in it. With a flag on the normal claim window, a pon or chi could slip through.
- **Riichi is a flag on the discard input.** The declaration and the discard are one action. Two inputs would need a state for "declared, but not yet discarded".
- **The drawn tile is the last tile of the hand.** The engine finds it by its place, for a tsumo and for the forced discard after riichi. Its value is not enough, because the hand can hold the same tile twice. A drawn tile must therefore stay unsorted until the discard.

The end-of-hand panel reads the outcome in `StateRoundOver`. The engine has no extra state for it.

We rejected a turn loop in a goroutine, because Bubble Tea handles one message at a time and a goroutine is harder to test.

## Consequences

- A test can start in any state and check one step.
- All claims on a tile arrive together in one input. The engine picks the winner, so the caller cannot get the priority wrong.
- A new kind of interruption needs a new state, unless it fits into the normal claim window.

## Source

- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`
- `openspec/changes/archive/2026-05-02-add-human-agari/design.md`
- `openspec/changes/archive/2026-05-02-add-kan-support/design.md`
- `openspec/changes/archive/2026-05-03-add-end-of-hand-view/design.md`

All files are in the tag `spectra-final`.

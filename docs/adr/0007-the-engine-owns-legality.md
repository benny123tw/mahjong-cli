# 7. The engine owns legality

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: the checks for wins, calls, kans, and riichi moved to `legality.go`, and double riichi looks at the player's own first turn.

## Context

Three parts of the program ask whether a player may do something: the engine when it applies an input, the footer when it offers a key, and the bots when they choose. When each part has its own check, the three can disagree. The screen can then offer an action that the engine refuses.

## Decision

- `internal/game/legality.go` answers whether a seat may win, call, declare a kan, or declare riichi. The screen and the bots ask these methods before they offer or choose a win or a call.
- `Game.Step` has the last word. It checks every input again, whoever sends it. The rule that only the drawn tile may be discarded after riichi is in `Step` itself.
- The answers are the same for all four seats. Bots get no exceptions.
- Furiten is part of the engine. A seat is furiten when it discarded one of its waits, or when it passed on a tile that completes its hand. The second kind ends with the next draw, or lasts for the rest of the hand after riichi.
- Passing on a winning shape makes the seat furiten even when the hand has no yaku.
- Double riichi needs the player's own first turn, before any call. The first design looked at the discards of all players, so only the dealer could ever get it.

We rejected furiten checks in the bot code, because the human would then need a second copy of them.

## Consequences

- A rule for wins, calls, or kans changes in one place.
- `Bot.ShouldRiichi` repeats the conditions for riichi, because it also picks the tile. A change to these conditions has to be made in both places.
- The screen offers riichi when it is legal with some tile. The selected tile can still be the wrong one, and the engine then says so.
- Bots may only use the public information and their own hand. Nothing in the engine enforces this.

## Source

- `openspec/changes/archive/2026-05-02-add-human-agari/design.md`
- `openspec/changes/archive/2026-05-02-add-smart-ai/design.md`
- `openspec/changes/archive/2026-05-02-add-bot-defense/design.md`

All files are in the tag `spectra-final`.

# 10. Bots rank discards by danger, then by isolation

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: one discard rule replaces the separate attack and fold rules.

## Context

The bots have to be good enough to practise against and simple enough to understand. A discard has two goals: keep the hand useful, and avoid the wait of a player in riichi.

An earlier version had two rules for this. One mixed danger and isolation, and the other was for bots that give up on their hand. The danger penalty was already larger than any difference in isolation, so both rules always chose the same tile.

## Decision

When a player is in riichi, a bot sorts its tiles by danger:

1. tiles that the player in riichi has already discarded
2. suji tiles from 1 to 3 and from 7 to 9, which are safe against a two-sided wait
3. all other tiles

Among tiles of equal danger, the bot discards the most isolated one. With no riichi on the table, only isolation counts. Ties go to the lowest tile ID.

The other choices of a bot are fixed:

- It wins whenever it can.
- It declares riichi as soon as it can, with the first discard that leaves it in tenpai.
- It always calls pon on a dragon, the round wind, or its own wind. It calls other pons half of the time, when the hand is at most two tiles away from tenpai. When it calls neither ron nor pon, it calls chi 40% of the time.
- It never declares a kan.

We rejected ranking the waits before a riichi, because it needs a count of all visible tiles for a small gain in strength.

## Consequences

- A discard uses no random numbers.
- The middle tiles 4, 5, and 6 always count as dangerous, also when both of their suji tiles were discarded.
- A bot never discards a dangerous tile to keep a good hand. The exception is its own riichi, which ignores danger.
- With two players in riichi, a tile counts as safe when it is safe against one of them. The bot can still deal into the other.
- Bots play a weak riichi when a better wait was available.

## Source

- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`
- `openspec/changes/archive/2026-05-02-add-smart-ai/design.md`
- `openspec/changes/archive/2026-05-02-add-bot-defense/design.md`
- `openspec/changes/archive/2026-05-03-add-bot-fold/proposal.md`

All files are in the tag `spectra-final`.

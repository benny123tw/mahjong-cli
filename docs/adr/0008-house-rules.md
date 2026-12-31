# 8. House rules

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: a riichi whose discard is ronned costs nothing. Changed on 2026-12-31: every exhaustive draw adds a honba. Changed on 2027-01-01: a match can end after East 4.

## Context

Riichi has no single rule set. Clubs and online clients differ on several points, so the game has to pick one answer for each.

## Decision

| Question | This game |
| --- | --- |
| Two players ron the same tile | Only the one closest to the discarder in turn order wins |
| Red fives | One in each suit. `--no-akadora` turns them off |
| Tanyao with an open hand | Allowed |
| Length of a match | East and South rounds. `--east-only` ends it after East 4. No extra round in either match when nobody has enough points |
| The dealer wins the last hand | The dealer repeats, even when the dealer is in the lead |
| Riichi sticks are left when the match ends | Nobody gets them |
| A player falls below 0 points | The match ends at once. Exactly 0 points is still in the game |
| A hand has several yakuman | It pays one yakuman |
| 13 or more han without a yakuman | It pays a yakuman |
| 4 han 30 fu and 3 han 60 fu | They are not rounded up to mangan |
| The dealer is in tenpai at an exhaustive draw | The dealer repeats, and honba goes up by one |
| The dealer is not in tenpai at an exhaustive draw | The dealer changes, and honba goes up by one |
| A player other than the dealer wins | The dealer changes, and honba goes back to 0 |
| A discard that declares riichi is ronned | The riichi does not count, and the player keeps the 1000 points |

The game does not have these rules:

- abortive draws, such as nine terminals or four riichi
- nagashi mangan and renhou
- liability payments for a yakuman (pao)
- a ban on swap-calling. A player may call a tile and then discard the same tile, or the tile at the other end of the sequence
- bonus points for the final ranking

## Consequences

- A single ron winner keeps the payout code simple, because it never has to split honba and riichi sticks.
- `MatchOptions` is the place for a new rule switch. Red fives and the length of a match are the two today.

## Source

- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`
- `openspec/changes/archive/2026-05-02-add-akadora/design.md`
- `openspec/changes/archive/2026-05-02-add-multi-round/design.md`
- `openspec/changes/archive/2026-05-02-add-group-b-yakuman/proposal.md`

All files are in the tag `spectra-final`.

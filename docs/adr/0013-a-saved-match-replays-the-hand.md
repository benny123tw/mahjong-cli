# 13. A saved match replays the hand

## Status

Accepted on 2027-01-01.

## Context

A player can leave a match at any moment and wants to go on later, also after an update of the game.

The state of a hand is large: the wall, the random generator, the hands, the discards, the melds, and many flags for riichi and furiten. But every hand has its own wall and random generator, and both come from the match seed ([0005](0005-one-seed-reproduces-a-match.md)). The bots use the same generator. The start of the hand and the decisions of the player therefore give the same hand again.

## Decision

A saved match holds four things:

- **A version number.** The game does not use a save with another version.
- **The start of the current hand:** the seed, the options, the number of hands played, the hand index, the honba, the points, and the riichi sticks. The dealer and the round wind follow from the hand index.
- **The decisions of the player in this hand.** These are a discard with its place in the hand, a riichi, a kan, and the answer to a tile that the player can claim. The save does not hold keys, because the meaning of `D` depends on the selected tile.
- **A checksum of the position.** It covers the state, the hands, the dora indicators, and the event log.

To restore a match, the game plays the decisions again. The bots choose their moves again, without the pauses. The replay ends when the player has to decide, or when the hand is over.

Some rules need a reason:

- **A pass is a decision only when the player could claim the tile.** Otherwise the game goes on without an answer, and `Space` only saves some time.
- **The checksum describes the deal, then the position after each decision, and then the position in which the player has to decide again.** It does not follow each move of the bots, so a save between two of these moves still has a position that the replay comes through. When the player is the dealer, the deal also stands for their first tile.
- **When the replay does not reach this position, the match goes back to the start of the hand.** The points and the round are kept, and the play screen tells the player. The same happens when a decision is illegal.
- **A match on the end-of-hand panel is saved at the start of the next hand.** A finished match has no save.
- **The values are checked before they are used,** because a player can edit the file. Values that would break the game make the save unusable. The check does not stop a player who gives themselves more points.

We rejected these alternatives:

- **The full state of the engine.** Every new field could break the old saves, and an edited file could hold a position that the rules do not allow.
- **A replay of the whole match.** One change to a bot would then lose all hands, not only the current one.

## Consequences

- A save is small, and a restore takes about 10 ms.
- An update that changes the bots, the deal, or the text of the event log sends saved matches back to the start of their hand. This needs no new version number.
- A new match option must keep the old rules when it is not in the file. Otherwise, the version number has to go up.
- A new kind of decision has to go through `Model.decide` in `internal/play`. If it does not, the replay misses it.
- The restore needs the bots, so it is in `internal/play` ([0001](0001-engine-does-not-know-the-tui.md)). That package does not touch files. `internal/store` does.

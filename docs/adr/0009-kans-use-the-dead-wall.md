# 9. Kans use the dead wall

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: the ura-dora indicators got their places.

## Context

A kan needs a replacement tile and one more dora indicator. At a real table, both come from the dead wall of 14 tiles, and the last tile of the live wall then moves over to keep the dead wall at 14.

## Decision

- The replacement tiles and all dora indicators have fixed places in the last 14 tiles of the wall. The ura-dora indicators use the five places that are left.
- A kan does not take a tile from the live wall. The live wall has 70 tiles after the deal, with or without kans.
- A new dora indicator is shown right after the replacement draw, for every kind of kan.
- One hand can have at most four kans, counted over all players. A kan is not allowed when the live wall is empty.
- A player in riichi cannot declare a kan.

The usual rules allow a concealed kan in riichi under strict conditions. One of them is that the waits stay the same. We left this out, because the case is rare, and forbidding a legal kan is safer than allowing an illegal one.

## Consequences

- Each kan gives the hand one more draw than under the usual rule, because the live wall does not shrink.
- The place of every tile in the dead wall is known from the seed, so a test can plant one.
- Four kans by different players do not end the hand.

## Source

`openspec/changes/archive/2026-05-02-add-kan-support/design.md` in the tag `spectra-final`.

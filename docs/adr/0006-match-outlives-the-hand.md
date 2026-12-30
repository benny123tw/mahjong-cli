# 6. The match outlives the hand

## Status

Accepted on 2026-05-02. Changed on 2026-12-30: points and riichi sticks live in the current hand.

## Context

The wall, the hands, the discards, and the melds start again with every hand. The dealer, the round, the honba, and the points do not.

In the first design, the match held the points, and each hand kept a second count that started at 25,000 again. A player without 1,000 points could then still declare riichi.

## Decision

- `Match` holds the dealer, the round wind, the hand number, and the honba. It creates a new `Game` for each hand.
- `Game` holds everything about one hand. This includes the points and the riichi sticks, because a riichi changes them during the hand.
- `Match` passes the points and the sticks from one `Game` to the next. Only the current `Game` is right about them.
- `ComputePayouts` is a pure function. It takes the outcome, the dealer, the honba, and the sticks, and returns four point changes.
- Players keep their seats for the whole match. The wind of a seat is computed from its distance to the dealer.

We rejected one struct for the whole match, because it would have to reset most of its fields after every hand. We rejected moving the players between seats, because the human would then move around the screen.

## Consequences

- `SeatEast` is a place at the table, not a wind. Rules code must ask `Game.SeatWindFor` for the wind.
- The screen names the seats by their current wind, so the name of a player changes with the dealer. Screens that list all four players mark the human with `(you)`. The event log keeps the fixed names of the places.
- Payouts can be tested without playing a hand.

## Source

`openspec/changes/archive/2026-05-02-add-multi-round/design.md` in the tag `spectra-final`.

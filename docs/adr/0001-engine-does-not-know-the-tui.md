# 1. The engine does not know the TUI

## Status

Accepted on 2026-04-26.

## Context

The project has a rules calculator (`mahjong calc`) and a terminal game (`mahjong play`). A user interface that is built first tends to bend the rules code into a shape that suits the screen. The calculator therefore came first, and the game was built on top of it.

## Decision

Dependencies point one way:

```
cmd -> internal/play -> internal/game -> internal/riichi/{calc,score,yaku,hand,tile}
```

- A package may skip a layer, but it never imports one to its left.
- `internal/riichi` answers questions about one hand. It knows nothing about turns.
- `internal/game` runs a hand and a match. It must not import `internal/play`, `cmd`, Bubble Tea, or Lip Gloss.
- `internal/play` draws the game and turns key presses into engine inputs.
- Everything is under `internal/`, so other modules cannot depend on it.

We rejected game state inside the Bubble Tea model, because the rules could then only be tested through the screen. We rejected a public `pkg/` API, because the API is still changing.

## Consequences

- Rules tests run without a terminal.
- A network server or a replay tool could use the engine as it is.
- The code that runs the turns of the bots lives in `internal/play`, because the pauses between turns belong to the screen. A program without the TUI needs its own bot loop.

## Source

- `openspec/changes/archive/2026-04-26-add-hand-calculator/design.md`
- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`

Both files are in the tag `spectra-final`.

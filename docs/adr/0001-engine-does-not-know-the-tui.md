# 1. The engine does not know the TUI

## Status

Accepted on 2026-04-26. Changed on 2027-01-01: a main menu hosts the play screen, and keeps the settings and the saved match in files. The texts of the screens have a package of their own, and so has the code that paints them.

## Context

The project has a rules calculator (`mahjong calc`) and a terminal game (`mahjong play`). A user interface that is built first tends to bend the rules code into a shape that suits the screen. The calculator therefore came first, and the game was built on top of it.

## Decision

Dependencies point one way:

```
cmd -> internal/menu -> internal/play -> internal/game -> internal/riichi/{calc,score,yaku,hand,tile}
```

- A package may skip a layer, but it never imports one to its left.
- `internal/riichi` answers questions about one hand. It knows nothing about turns.
- `internal/game` runs a hand and a match. It must not import `internal/menu`, `internal/play`, `cmd`, Bubble Tea, or Lip Gloss.
- `internal/play` draws the game and turns key presses into engine inputs. It does not know the menu.
- `internal/menu` starts a match and shows the play screen inside its own program. It also owns the saved match and the settings, and `cmd` reads the settings through it.
- `internal/store` reads and writes files, and does not know what they hold. Only `cmd` and `internal/menu` import it, so the engine and the play screen never touch a file.
- `internal/paint` draws text, tiles, and colors on a grid. It knows neither the game nor the texts, so `internal/menu` can use it as well. See [0015](0015-screens-are-painted-on-a-canvas.md).
- `internal/text` holds the texts of the screens, and imports no other package. `internal/menu` and `internal/play` take their texts from it. The engine does not know it, and answers with codes and errors. See [0014](0014-screens-have-languages.md).
- The engine and the TUI are under `internal/`, so other modules cannot import them.

We rejected game state inside the Bubble Tea model, because the rules would be harder to test and could not run on a server. We rejected a public `pkg/` API, because the API is still changing.

## Consequences

- Rules tests run without a terminal.
- A network server or a replay tool could use the engine as it is.
- The code that runs the turns of the bots lives in `internal/play`, because the pauses between turns belong to the screen. A program without the TUI needs its own bot loop.

## Source

- `openspec/changes/archive/2026-04-26-add-hand-calculator/design.md`
- `openspec/changes/archive/2026-05-02-add-game-loop/design.md`

Both files are in the tag `spectra-final`.

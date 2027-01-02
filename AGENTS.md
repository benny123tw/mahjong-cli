# mahjong-cli

A riichi mahjong game (`mahjong play`) and hand calculator (`mahjong calc`) for the terminal, written in Go. `README.md` has the usage and the project layout.

## Check a change

```sh
go build ./...
go vet ./...
go test -race ./...
golangci-lint run ./...
```

- CI runs the newest golangci-lint, which can be stricter than an older local version.
- Golden files are in `testdata/`. After an intended change, run `go test ./cmd ./internal/game -update` and read the diff.
- To look at the screen, run `go run ./cmd/mahjong play --seed 42`. Add `--demo-end ron` for the end-of-hand panel. The smallest supported terminal is 64x24. Check both tile styles, because `--ascii` draws the tiles in its own way. Check both languages too, with `--lang zh-TW`, because a Chinese character is two columns wide. `NO_COLOR=1` shows the screen without colors.

## Design decisions

`docs/adr/` records the decisions that are hard to reverse, including the house rules of the game. Read the matching record before you change one of these areas. When a decision changes, update its record in the same pull request.

Four of them are easy to break by accident:

- `internal/game` must not import the TUI ([0001](docs/adr/0001-engine-does-not-know-the-tui.md)).
- A seat is a place at the table, not a wind ([0006](docs/adr/0006-match-outlives-the-hand.md)). Use `Game.SeatWindFor` for the wind.
- Only `internal/game/legality.go` answers whether a seat may win, call, or declare a kan. It uses the tile checks in `call.go` ([0007](docs/adr/0007-the-engine-owns-legality.md)).
- Every text on a screen is a field of `text.Texts`, in every language, except the name of the game on the menu ([0014](docs/adr/0014-screens-have-languages.md)). Measure it with `lipgloss.Width`, not with `len`.

To draw on a screen, use the canvas and the palette of `internal/paint` ([0015](docs/adr/0015-screens-are-painted-on-a-canvas.md)). Gold and red have a meaning, and nothing may depend on a color alone. A part that a click can hit says so with `Canvas.Target`, where it is drawn, and then also lights up under the mouse ([0016](docs/adr/0016-a-click-hits-what-is-drawn.md)).

## Commits

Use conventional commit messages, such as `fix(play): ...` or `docs(adr): ...`.

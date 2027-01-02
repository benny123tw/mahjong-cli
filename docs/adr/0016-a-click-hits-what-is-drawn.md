# 16. A click hits what is drawn

## Status

Accepted on 2027-01-02.

## Context

The mouse should work on every screen. The terminal only says in which cell the mouse is, and the parts of a screen move with the size of the terminal, the language, the melds, and the state of the game.

A click is also easier to do by mistake than a key press. Two screens often have different buttons in the same place: the button that closes the guide to the yaku is where the table has the one that leaves the match.

## Decision

- **The code that draws a part also says what a click on it hits**, with `Canvas.Target`. A click draws the screen again and asks the canvas what is there. So there is no second list of places that could differ from the screen.
- **What a click would hit lights up under the mouse.** `Canvas.Hover` asks the same targets, after everything is drawn. So a part that lights up is always one that a click hits, and a new button does both. A tile becomes yellow, but not the rows above and below it, where a click also counts. Everything else gets a lighter surface, except that gold stays gold. Without colours, the part is inverse.
- **The mouse selects nothing when it only moves.** The light is not the selection: `Enter` and `D` still act on what the arrow keys or a click selected. A key press takes the light away until the mouse moves again, so that there are not two marks for a player who uses the keys.
- **A button is its key.** A click on a button goes through the same code as the key that the button names. The mouse adds no decision that the keys do not have, and the rules for the keys hold for the mouse.
- **A discard takes two clicks.** The first one selects a tile, which rises, and the second one discards it. The drawn tile is selected already.
- **After the screen changes, clicks do not count for 0.4 seconds.** That is longer than a double click. The screen changes after a click on a button or in the guide, when a bot has moved and the player has to decide, and when the result of a hand comes up. A click that was on its way would otherwise hit something that the player has not seen, such as the button to pass instead of a hint. A click on a tile always counts, because nothing else is ever in that place.
- **The wheel is the same as the arrow keys** in lists. Without the mouse mode, many terminals send the arrow keys for the wheel.
- **The terminal sends every movement**, which the light needs. That is a message for each cell on the way, so a movement only keeps the new place and draws the screen again. It does not write a file, for example.

We rejected these alternatives:

- **One click to discard.** A discard is final, and a tile is only four columns wide.
- **A tile that rises below the mouse.** The mouse and the arrow keys would compete for the selected tile, and one click would discard.
- **A row of the menu that the mouse selects.** A player who types a seed and moves the mouse out of the way would type into another row.
- **No light at all.** The first version with the mouse asked only for clicks, because more terminals support that. Players could not see what the mouse was on.
- **A question before a discard.** Most turns are a discard, so the game would be slow.
- **Other places for the buttons of each screen.** Then the same key would have to be in a different place on each screen, and the smallest terminal does not have the room.

## Consequences

- A new button works with the mouse as soon as it is drawn.
- The player needs a modifier key to select text in the terminal. `README.md` says which one.
- A test that clicks several times has to wait between the clicks. `testing/synctest` does that without real time.

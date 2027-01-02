# 16. A click hits what is drawn

## Status

Accepted on 2027-01-02.

## Context

The mouse should work on every screen. The terminal only says in which cell the player clicked, and the parts of a screen move with the size of the terminal, the language, the melds, and the state of the game.

A click is also easier to do by mistake than a key press. Two screens often have different buttons in the same place: the button that closes the guide to the yaku is where the table has the one that leaves the match.

## Decision

- **The code that draws a part also says what a click on it hits**, with `Canvas.Target`. A click draws the screen again and asks the canvas what is there. So there is no second list of places that could differ from the screen.
- **A button is its key.** A click on a button goes through the same code as the key that the button names. The mouse adds no decision that the keys do not have, and the rules for the keys hold for the mouse.
- **A discard takes two clicks.** The first one selects a tile, which rises, and the second one discards it. The drawn tile is selected already.
- **After the screen changes, clicks do not count for 0.4 seconds.** That is longer than a double click. The screen changes after a click on a button or in the guide, when a bot has moved and the player has to decide, and when the result of a hand comes up. A click that was on its way would otherwise hit something that the player has not seen, such as the button to pass instead of a hint. A click on a tile always counts, because nothing else is ever in that place.
- **The wheel is the same as the arrow keys** in lists. Without the mouse mode, many terminals send the arrow keys for the wheel.
- **The program asks the terminal only for clicks, drags, and the wheel**, and not for every movement. More terminals support that.

We rejected these alternatives:

- **One click to discard.** A discard is final, and a tile is only four columns wide.
- **A tile that rises below the mouse.** The terminal would have to send every movement, and the mouse and the arrow keys would compete for the selected tile.
- **A question before a discard.** Most turns are a discard, so the game would be slow.
- **Other places for the buttons of each screen.** Then the same key would have to be in a different place on each screen, and the smallest terminal does not have the room.

## Consequences

- A new button works with the mouse as soon as it is drawn.
- The player needs a modifier key to select text in the terminal. `README.md` says which one.
- A test that clicks several times has to wait between the clicks. `testing/synctest` does that without real time.

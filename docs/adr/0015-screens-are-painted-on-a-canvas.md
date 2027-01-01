# 15. Screens are painted on a canvas

## Status

Accepted on 2027-01-01.

## Context

The first screens joined blocks of text with Lip Gloss: a row of blocks, and then the next row. That is enough for lists, but not for a table:

- Nothing can lie on something else. A tile had no shadow and no table under it, and the guide to the yaku had to replace the middle of the screen.
- One block that grew moved all the others.
- The screen had the background of the terminal, so its colours had to work on white and on black.

Lip Gloss can also place layers on each other. It measures and composes styled text, and it cannot paint half a cell.

## Decision

- **A screen is a grid of cells**, `paint.Canvas`. Each part writes its text and its colours at a fixed place, and a later part lies on an earlier one. The canvas becomes text once, at the end.
- **Half a cell is the unit for shapes.** The character `▀` with two colours gives two fields that are nearly square. Front edges, the console, and large numbers are made of them.
- **The screen has its own background and fills the terminal.** Felt is the table, and the rail around it is darker. Ivory is a tile. Gold is what the player can do now, or the newest tile. Red is a warning or the stamp of a win. No other part uses gold or red for decoration.
- **Each kind of terminal has its own palette**: all colours, 256, 16, or none. We chose each one by hand, because the nearest of 256 colours to the felt is a grey or a blue. Bubble Tea says what the terminal can show.
- **Nothing depends on a colour alone.** Without colours, the buttons for a win are inverse, the selected tile is one row higher, and a warning is a word.
- **The characters that are not letters are in one place**, `paint.Mark`. It has ASCII ones for terminals that draw block characters two columns wide.

We rejected these alternatives:

- **The colours of the terminal theme.** A table needs several close greens, which a theme does not have. A tile on a light theme would not stand out.
- **A light and a dark design.** The table has its own background, so both would look the same.
- **Animations.** The pause between two moves already shows who plays. More movement would make the game slower.

## Consequences

- A part can be wrong by being at the wrong place, and the compiler does not see that. Tests therefore check that parts do not overlap, and that each screen has exactly the size of the terminal.
- The screen does not follow the theme of the terminal.
- A new colour needs a value in four palettes. A test checks the contrast of each text with the surface below it.

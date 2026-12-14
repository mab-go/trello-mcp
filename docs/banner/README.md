# The banner

`banner.svg` heads the repository's README, `social.svg` is its social
preview, and `mark.svg` is the mark, the banner in small. The Go program in
this folder draws all three with [Pinax](https://github.com/mab-go/pinax), so
don't edit them by hand: change the program, then run `make banner` from the
repository root. `make banner:check`, which CI runs, fails when any of them is
stale.

The program is a Go module of its own, so trello-mcp's module doesn't depend on
Pinax. Pinax draws the same bytes on every run and every CPU, provided the
program rounds each product before it reaches a sum (`x + float64(y*z)`) and
measures lengths with `math.Sqrt`, never `math.Hypot`; see Pinax's README.

## The drawing

The motto is "Say the word. The board keeps up." The board is drawn as a
print: three lists, TO DO, DOING, and DONE. Over it, in red pencil, is a
request as someone would make it: the card ringed where it sits in DOING, a
swoop to DONE, and "MOVE THE LOGIN BUG TO DONE" scrawled under it. The drawing
is revised: the card's old place is left in hidden line, the card itself sits
in DONE inside a revision cloud with its delta, B, and the move is dimensioned
between their center lines, `trello_move_card`.

The sheet carries a revision table in its top right corner (B: "Fix login bug
to DONE", by agent) and general notes that are true of the server: lists match
by name in any case, due dates are YYYY-MM-DD, boards are limited by
`allowed_boards`, and every answer is a JSON object. The red-pencil marks are
drawn with Pinax's package `hand`, seeded, so they are the same on every run.

## The mark

The mark is the card that moved, with its revision's delta over its top right
corner, outlined in red pencil, B in it. It reads down to 32 pixels.

## The social preview

GitHub takes the social preview as an uploaded image, under Settings, General,
Social preview, at most 1 MB. Render `social.svg` at 1280 by 640 in a browser
and save that, for instance with headless Chrome, run from this folder:

```bash
google-chrome --headless --hide-scrollbars --window-size=1280,640 \
    --screenshot=social.png "file://$PWD/social.svg"
```

A JPEG is far smaller than the PNG and looks the same, for instance with
ImageMagick:

```bash
convert social.png -quality 90 social.jpg
```

## The fonts

The lettering is set in the faces Pinax embeds (Inter Display SemiBold, Inter
Regular, and JetBrains Mono Regular, under the SIL Open Font License 1.1), as
outlines, so the SVGs look the same whatever fonts a viewer has.

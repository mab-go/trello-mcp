package main

import (
	"strings"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/lettering"
)

// mark is the banner in small, on the mark's tile, MarkTile across: the card that
// moved, and over its top right corner its revision's delta, drawn as a drafter draws
// one, outlined, here in red pencil over paper, with B in it in red.
func mark() (string, error) {
	faces, err := lettering.Standard()
	if err != nil {
		return "", err
	}
	id := draw.Frame{S: 1}
	var b strings.Builder
	add := func(s string) {
		b.WriteString(s)
		b.WriteByte('\n')
	}

	add(draw.Polygon(box(12, 38, 98, 100), id, stock, draw.Ink, 3.6, ""))
	add(draw.Polygon(box(24, 51, 56, 60), id, rust, "", 0, ""))
	add(draw.Polyline([]draw.Point{{X: 26, Y: 74}, {X: 80, Y: 74}}, id, rule, 7, ""))
	add(draw.Polyline([]draw.Point{{X: 26, Y: 87}, {X: 60, Y: 87}}, id, rule, 7, ""))

	c := draw.Point{X: 91, Y: 36}
	add(draw.Polygon(triangle(c, 48), id, stock, pencil, 5, ""))
	const size = 21.0
	w, err := faces.Mono.Width("B", size, 0)
	if err != nil {
		return "", err
	}
	t, err := lettering.Text{Face: faces.Mono, S: "B", Size: size, X: c.X - w/2, Y: c.Y + 9, Fill: pencil}.Path()
	if err != nil {
		return "", err
	}
	add(t)
	return b.String(), nil
}

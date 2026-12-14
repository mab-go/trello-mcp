package main

import (
	"math"

	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/hand"
	"github.com/mab-go/pinax/lettering"
)

// The scene's own colors, besides the sheet's ink and paper.
const (
	plate  = "#e6d8b8" // the board, a plate of wood
	lane   = "#efe5cf" // a list, lighter than the board
	stock  = "#fbf7ee" // a card, whiter than the sheet
	edge   = "#ebe0c6" // the board's right edge, in the light
	side   = "#d9c9a4" // the board's bottom edge, in shade
	rule   = "#cdbf9e" // a card's lines of text, drawn as bars
	pencil = "#bf3a2b" // the red pencil of the markup
	rust   = "#b5603a" // label tints, muted
	ochre  = "#c79a3e"
	sage   = "#8b9e78"
	slate  = "#7c8791"
)

// The board, in the drawing's units, y down: three lists across, each colW wide and
// colGap apart, inside a margin of pad. A card is cardW by cardH, the next one pitch
// below it.
const (
	pad    = 25.0
	colW   = 290.0
	colGap = 60.0
	cardW  = 260.0
	cardH  = 74.0
	pitch  = 100.0
	headY  = 54.0 // the baseline of a list's name
	bodyY  = 70.0 // the top of a list
	rowY0  = 86.0 // the top of a list's first card
	boardW = 2*pad + 3*colW + 2*colGap
	boardH = 545.0
	thick  = 14.0        // how far the board's thickness shows, down and across
	dimY   = boardH + 56 // the dimension line, under the board
)

// The hands' seeds: each draws its marks the same way every run.
const (
	markupSeed = 0x3c6ef372
	scrawlSeed = 0x1f83d9ab
)

// flat places lettering as it is set, before a frame places it on the page.
var flat = draw.Affine{A: 1, D: 1}

// drawing is the scene in progress, and the faces it letters with.
type drawing struct {
	d     *draw.Drawing
	faces *lettering.Faces
}

// colX returns the left edge of list i.
func colX(i int) float64 { return pad + float64(float64(i)*(colW+colGap)) }

// cardAt returns the top left corner of the card in list col, row places down.
func cardAt(col, row int) (x, y float64) {
	return colX(col) + (colW-cardW)/2, rowY0 + float64(float64(row)*pitch)
}

// scene draws the board as a print, marked up in red pencil, and revised.
func scene(faces *lettering.Faces) (*draw.Drawing, error) {
	s := drawing{d: &draw.Drawing{}, faces: faces}
	if err := s.board(); err != nil {
		return nil, err
	}

	// The card that moves: where it was, in DOING, and where it is now, in DONE.
	gx, gy := cardAt(1, 2)
	nx, ny := cardAt(2, 2)
	s.d.Polyline(closed(box(gx, gy, gx+cardW, gy+cardH)), draw.Ink, draw.Thin, draw.Hidden)
	if err := s.moved(nx, ny); err != nil {
		return nil, err
	}

	// The revision: a cloud round the card where it is now, and its delta.
	s.d.Polygon(cloud(nx-9, ny-9, nx+cardW+9, ny+cardH+9, 26), "none", draw.Ink, 1.4, "")
	if err := s.delta(draw.Point{X: nx + cardW + 22, Y: ny - 20}, 40, plate); err != nil {
		return nil, err
	}

	gc, nc := gx+cardW/2, nx+cardW/2
	words, err := s.markup(gc, gy, nc)
	if err != nil {
		return nil, err
	}
	if err := s.dimension(gc, nc, gy, words); err != nil {
		return nil, err
	}
	return s.d, nil
}

// board draws the board: a slab, its thickness showing below and to the right of its
// face; its three lists with their names; and the cards that stay put, each with its
// shadow.
func (s drawing) board() error {
	s.d.Polygon([]draw.Point{{X: boardW, Y: 0}, {X: boardW + thick, Y: thick},
		{X: boardW + thick, Y: boardH + thick}, {X: boardW, Y: boardH}}, edge, draw.Ink, draw.Thin, "")
	s.d.Polygon([]draw.Point{{X: 0, Y: boardH}, {X: boardW, Y: boardH},
		{X: boardW + thick, Y: boardH + thick}, {X: thick, Y: boardH + thick}}, side, draw.Ink, draw.Thin, "")
	s.d.Polygon(box(0, 0, boardW, boardH), plate, draw.Ink, draw.Thin, "")
	s.d.Polygon([]draw.Point{{X: 0, Y: 0}, {X: boardW, Y: 0}, {X: boardW + thick, Y: thick},
		{X: boardW + thick, Y: boardH + thick}, {X: thick, Y: boardH + thick}, {X: 0, Y: boardH}},
		"none", draw.Ink, draw.Thick, "")
	for i, name := range []string{"TO DO", "DOING", "DONE"} {
		x := colX(i)
		s.d.Polygon(box(x, bodyY, x+colW, boardH-pad), lane, draw.Ink, draw.Thin, "")
		if err := s.centered(s.faces.Title, name, 22, x+colW/2, headY, 2.5); err != nil {
			return err
		}
	}
	for _, c := range []struct {
		col, row int
		tint     string
		bars     [2]float64
	}{
		{0, 0, ochre, [2]float64{170, 110}},
		{0, 1, sage, [2]float64{140, 160}},
		{0, 2, "", [2]float64{190, 90}},
		{0, 3, slate, [2]float64{120, 70}},
		{1, 0, slate, [2]float64{180, 100}},
		{1, 1, ochre, [2]float64{150, 120}},
		{2, 0, sage, [2]float64{160, 80}},
		{2, 1, "", [2]float64{130, 150}},
	} {
		x, y := cardAt(c.col, c.row)
		s.shadow(x, y)
		s.d.Polygon(box(x, y, x+cardW, y+cardH), stock, draw.Ink, draw.Thin, "")
		if c.tint != "" {
			s.d.Polygon(box(x+16, y+13, x+60, y+21), c.tint, "", 0, "")
		}
		s.d.Polyline([]draw.Point{{X: x + 18, Y: y + 39}, {X: x + 18 + c.bars[0], Y: y + 39}}, rule, 6, "")
		s.d.Polyline([]draw.Point{{X: x + 18, Y: y + 56}, {X: x + 18 + c.bars[1], Y: y + 56}}, rule, 6, "")
	}
	return nil
}

// moved draws the card that moved, at (x, y): its tint, its title set in type, and a
// line of text under it.
func (s drawing) moved(x, y float64) error {
	s.shadow(x, y)
	s.d.Polygon(box(x, y, x+cardW, y+cardH), stock, draw.Ink, draw.Thin, "")
	s.d.Polygon(box(x+16, y+13, x+60, y+21), rust, "", 0, "")
	if err := s.text(s.faces.Mono, "Fix login bug", 17, x+17, y+45, 0); err != nil {
		return err
	}
	s.d.Polyline([]draw.Point{{X: x + 18, Y: y + 60}, {X: x + 108, Y: y + 60}}, rule, 6, "")
	return nil
}

// markup draws the request in red pencil, over the print: the card ringed where it
// was, centered on gc, a swoop under the lists to where it should go, centered on nc,
// and under the swoop the request in plain words, as said. It returns the box the
// words take.
func (s drawing) markup(gc, gy, nc float64) (draw.Rect, error) {
	h := hand.New(markupSeed)

	// The ring: a hand's circle, drawn wide.
	const rx, ry = 190.0, 54.0
	center := draw.Point{X: gc, Y: gy + cardH/2}
	ring := h.Circle(center, ry)
	for i, p := range ring {
		ring[i] = draw.Point{X: center.X + float64((p.X-center.X)*(rx/ry)), Y: p.Y}
	}
	s.d.Polyline(ring, pencil, 2.2, "")

	// The swoop, from under the ring to under the cloud, and its head, pointing up.
	from, to := gc+44, nc-44
	top := gy + cardH + 26
	swoop := bend(h, draw.Point{X: (from + to) / 2, Y: top}, (to-from)/2, 64)
	s.d.Polyline(swoop, pencil, 2.4, "")
	h.Overshoot = 4
	tip := draw.Point{X: to, Y: top - 2}
	for _, dir := range []float64{-1, 1} {
		back := draw.Point{X: tip.X + float64(dir*13), Y: tip.Y + 26}
		s.d.Polyline(h.Line(tip, back), pencil, 2.4, "")
	}

	return s.scrawl("MOVE THE LOGIN BUG TO DONE", (from+to)/2, top+64+42, 20)
}

// scrawl writes s by hand in red pencil, size tall, centered on x, its baseline at y,
// and returns the box it takes.
func (s drawing) scrawl(str string, x, y, size float64) (draw.Rect, error) {
	strokes, err := hand.New(scrawlSeed).Word(str, 0, y, size)
	if err != nil {
		return draw.Rect{}, err
	}
	r := draw.Rect{Min: draw.Point{X: math.Inf(1), Y: math.Inf(1)}, Max: draw.Point{X: math.Inf(-1), Y: math.Inf(-1)}}
	for _, st := range strokes {
		for _, p := range st {
			r.Min.X, r.Max.X = math.Min(r.Min.X, p.X), math.Max(r.Max.X, p.X)
			r.Min.Y, r.Max.Y = math.Min(r.Min.Y, p.Y), math.Max(r.Max.Y, p.Y)
		}
	}
	dx := x - float64((r.Min.X+r.Max.X)/2)
	for _, st := range strokes {
		for i := range st {
			st[i].X += dx
		}
		s.d.Polyline(st, pencil, 2.3, "")
	}
	r.Min.X += dx
	r.Max.X += dx
	return r, nil
}

// shadow draws the shadow a card at (x, y) casts on the board, down and to the right.
func (s drawing) shadow(x, y float64) {
	s.d.Polygon(box(x+5, y+5, x+cardW+5, y+cardH+5), draw.Ink, "", 0, ` fill-opacity="0.12"`)
}

// dimension draws the move as a dimension under the board: center lines down through
// the card where it was, centered on gc, and where it is, on nc, each broken where it
// would cross words; and between them the dimension line, its arrowheads, and the
// tool that made the move.
func (s drawing) dimension(gc, nc, top float64, words draw.Rect) error {
	const gap = 9.0
	for _, x := range []float64{gc, nc} {
		lo, hi := top-12, dimY+14
		if words.Min.X-gap < x && x < words.Max.X+gap {
			s.d.Polyline([]draw.Point{{X: x, Y: lo}, {X: x, Y: words.Min.Y - gap}}, draw.Ink, draw.Hair, draw.CenterLine)
			lo = words.Max.Y + gap
		}
		s.d.Polyline([]draw.Point{{X: x, Y: lo}, {X: x, Y: hi}}, draw.Ink, draw.Hair, draw.CenterLine)
	}
	a, b := draw.Point{X: gc, Y: dimY}, draw.Point{X: nc, Y: dimY}
	s.d.Line(a, b, draw.Ink, draw.Thin)
	s.d.Polygon(draw.Arrowhead(a, b, 15, 5.5), draw.Ink, "", 0, "")
	s.d.Polygon(draw.Arrowhead(b, a, 15, 5.5), draw.Ink, "", 0, "")
	return s.centered(s.faces.Mono, "trello_move_card", 16, (gc+nc)/2, dimY-9, 0)
}

// revisionBlock returns the revision table for a sheet w wide, drawn on the sheet
// itself in its top right corner, against the inner border, as wide as the title
// block and ruled as it is: a row of captions, then a row for each revision, B's
// letter in its delta.
func revisionBlock(faces *lettering.Faces, w float64) (string, error) {
	s := drawing{d: &draw.Drawing{}, faces: faces}
	const capH, rowH = 24.0, 34.0
	x, y := w-pinax.BorderInner-pinax.BlockW, float64(pinax.BorderInner)
	widths := [3]float64{64, 296, pinax.BlockW - 64 - 296}
	h := capH + 2*rowH
	s.d.Polygon(box(x, y, x+pinax.BlockW, y+h), draw.Paper, draw.Ink, 1.6, "")
	for _, ry := range []float64{y + capH, y + capH + rowH} {
		s.d.Line(draw.Point{X: x, Y: ry}, draw.Point{X: x + pinax.BlockW, Y: ry}, draw.Ink, 1)
	}
	cx := [3]float64{x, x + widths[0], x + widths[0] + widths[1]}
	for _, dx := range cx[1:] {
		s.d.Line(draw.Point{X: dx, Y: y}, draw.Point{X: dx, Y: y + h}, draw.Ink, 1)
	}
	for i, c := range []string{"REV", "DESCRIPTION", "BY"} {
		if err := s.caption(c, cx[i]+9, y+16); err != nil {
			return "", err
		}
	}
	rows := [2][3]string{{"A", "Issued", "you"}, {"", "Fix login bug to DONE", "agent"}}
	for r, row := range rows {
		base := y + capH + float64(float64(r)*rowH) + 23
		for i, v := range row {
			if v == "" {
				continue
			}
			if err := s.text(faces.Mono, v, 16, cx[i]+20, base, 0); err != nil {
				return "", err
			}
		}
	}
	if err := s.delta(draw.Point{X: x + widths[0]/2, Y: y + capH + rowH + 19}, 28, "none"); err != nil {
		return "", err
	}
	return s.d.SVG(draw.Frame{S: 1}), nil
}

// notesBlock returns the drawing's general notes for a sheet w wide, drawn on the
// sheet itself under the revision table, in line with the title block: each a rule
// the server keeps, in the capitals notes are lettered in.
func notesBlock(faces *lettering.Faces, w float64) (string, error) {
	s := drawing{d: &draw.Drawing{}, faces: faces}
	x := w - pinax.BorderInner - pinax.BlockW + 9
	y := float64(pinax.BorderInner) + 236
	if err := s.text(faces.Mono, "NOTES:", 15, x, y, 1); err != nil {
		return "", err
	}
	s.d.Line(draw.Point{X: x, Y: y + 5}, draw.Point{X: x + 58, Y: y + 5}, draw.Ink, 1)
	for i, n := range []string{
		"1. LISTS MATCH BY NAME, ANY CASE.",
		"2. DUE DATES AS YYYY-MM-DD.",
		"3. BOARDS LIMITED BY allowed_boards.",
		"4. EVERY ANSWER IS A JSON OBJECT.",
	} {
		if err := s.text(faces.Mono, n, 14, x, y+34+float64(float64(i)*26), 0); err != nil {
			return "", err
		}
	}
	return s.d.SVG(draw.Frame{S: 1}), nil
}

// delta draws a revision's delta, a triangle side wide about c, B in it.
func (s drawing) delta(c draw.Point, side float64, fill string) error {
	s.d.Polygon(triangle(c, side), fill, draw.Ink, 1.3, "")
	size := float64(side * 0.48)
	return s.centered(s.faces.Mono, "B", size, c.X, c.Y+float64(size*0.4), 0)
}

// text sets str in face, in ink, size tall, its baseline starting at (x, y).
func (s drawing) text(face *lettering.Face, str string, size, x, y, tracking float64) error {
	shape, err := lettering.Text{Face: face, S: str, Size: size, X: x, Y: y, Tracking: tracking}.Shape()
	if err != nil {
		return err
	}
	w, err := face.Width(str, size, tracking)
	if err != nil {
		return err
	}
	s.d.Add(func(f draw.Frame) string { return shape.Path(flat.Then(f)) },
		draw.Point{X: x, Y: y - size}, draw.Point{X: x + w, Y: y})
	return nil
}

// centered sets str as text does, centered on x.
func (s drawing) centered(face *lettering.Face, str string, size, x, y, tracking float64) error {
	w, err := face.Width(str, size, tracking)
	if err != nil {
		return err
	}
	return s.text(face, str, size, x-float64((w-tracking)/2), y, tracking)
}

// caption sets a small, faint caption, as the title block's are.
func (s drawing) caption(str string, x, y float64) error {
	shape, err := lettering.Text{Face: s.faces.Mono, S: str, Size: 10, X: x, Y: y, Tracking: 1.3, Faint: true}.Shape()
	if err != nil {
		return err
	}
	s.d.Add(func(f draw.Frame) string { return shape.Path(flat.Then(f)) }, draw.Point{X: x, Y: y - 10})
	return nil
}

// bend lays a hand's straight line along the lower half of the ellipse about c, rx by
// ry, from its left end to its right: the line's run becomes the way round, and its
// waver the way out from the ellipse.
func bend(h *hand.Hand, c draw.Point, rx, ry float64) []draw.Point {
	run := float64(math.Pi*(rx+ry)) / 2
	line := h.Line(draw.Point{}, draw.Point{X: run})
	out := make([]draw.Point, len(line))
	for i, p := range line {
		th := math.Pi - float64(float64(math.Pi*p.X)/run)
		out[i] = draw.Point{
			X: c.X + float64((rx+p.Y)*math.Cos(th)),
			Y: c.Y + float64((ry+p.Y)*math.Sin(th)),
		}
	}
	return out
}

// cloud returns a revision cloud round the rectangle from (x0, y0) to (x1, y1): a run
// of arcs about chord apart, each bulging out.
func cloud(x0, y0, x1, y1, chord float64) []draw.Point {
	corners := []draw.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
	var out []draw.Point
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		dx, dy := b.X-a.X, b.Y-a.Y
		l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
		n := max(1, int(math.Round(l/chord)))
		// Going clockwise on the page, with y down, out is to the left of the way along.
		ox, oy := dy/l, -dx/l
		for j := range n {
			out = append(out, scallop(lerp(a, b, float64(j)/float64(n)), lerp(a, b, float64(j+1)/float64(n)), ox, oy)...)
		}
	}
	return out
}

// scallop returns an arc from p to q bulging toward (ox, oy), a unit vector: half an
// ellipse, its long axis pq and its short one half as long.
func scallop(p, q draw.Point, ox, oy float64) []draw.Point {
	const steps = 10
	m := lerp(p, q, 0.5)
	dx, dy := p.X-m.X, p.Y-m.Y
	r := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	bulge := float64(0.5 * r)
	ux, uy := dx/r, dy/r
	out := make([]draw.Point, 0, steps+1)
	for k := range steps + 1 {
		th := float64(math.Pi*float64(k)) / steps
		c, s := float64(r*math.Cos(th)), float64(bulge*math.Sin(th))
		out = append(out, draw.Point{
			X: m.X + float64(c*ux) + float64(s*ox),
			Y: m.Y + float64(c*uy) + float64(s*oy),
		})
	}
	return out
}

// triangle returns the equilateral triangle side wide about its center c, point up.
func triangle(c draw.Point, side float64) []draw.Point {
	up := float64(float64(side*math.Sqrt(3)) / 3)
	down := float64(float64(side*math.Sqrt(3)) / 6)
	return []draw.Point{{X: c.X, Y: c.Y - up}, {X: c.X + side/2, Y: c.Y + down}, {X: c.X - side/2, Y: c.Y + down}}
}

// lerp returns the point t of the way from a to b.
func lerp(a, b draw.Point, t float64) draw.Point {
	return draw.Point{X: a.X + float64((b.X-a.X)*t), Y: a.Y + float64((b.Y-a.Y)*t)}
}

// box returns the rectangle from (x0, y0) to (x1, y1).
func box(x0, y0, x1, y1 float64) []draw.Point {
	return []draw.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
}

// closed returns ps with its first point again at the end, to stroke it all round.
func closed(ps []draw.Point) []draw.Point {
	return append(ps, ps[0])
}

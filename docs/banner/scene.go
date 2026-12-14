package main

import (
	"errors"
	"math"
	"strings"

	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/hand"
	"github.com/mab-go/pinax/lettering"
)

// The scene's own colors, besides the sheet's ink and paper.
const (
	blue     = "#2a4570" // the blueprint
	wood     = "#e6d8b8" // the tablet's wooden rim
	woodSide = "#d9c9a4" // a board's long side, in shade
	woodEnd  = "#ebe0c6" // a board's end, in the light
	scratch  = "#efe4c9" // a line scratched through the wax
	wax      = "#363c41" // the tablet's wax, darkened with use
)

// The boards, in the scene's units, z up: bw wide, bd deep, and bt thick, three in the
// pile. The lifted board is lift above the pile, forward toward us, and side across.
const (
	bw, bd, bt = 420.0, 300.0, 18.0
	pile       = 3
	pileTop    = pile * bt

	forward, side, lift = 40.0, 210.0, 190.0

	lx, ly  = forward + side, forward - side
	lz      = pileTop + lift
	liftTop = lz + bt
)

// The figure is Euclid's first proposition, an equilateral triangle on AB, found where
// two circles of radius AB meet, in a board face's own units: u along its width, v
// down its depth. The draft's capitals are scrawled letter units tall; the clean
// figure's letters are set smaller, at size set.
const (
	figureX, figureY, figureR = 172.0, 178.0, 66.0

	letter = 21.0
	set    = 15.4
)

// The hands' seeds: each draws its marks the same way every run.
const (
	draftSeed     = 0x2545f491
	signatureSeed = 0x6c8e9cf5
)

// cos30 is the cosine of 30 degrees, the isometric view's slope.
const cos30 = 0.8660254037844386

// iso projects a point in the scene, z up, isometrically.
func iso(x, y, z float64) draw.Point {
	return draw.Point{X: float64((x - y) * cos30), Y: float64((x+y)*0.5) - z}
}

// on places points of a board face, in its own units, on the face at (ox, oy), z up.
func on(ps []draw.Point, ox, oy, z float64) []draw.Point {
	out := make([]draw.Point, len(ps))
	for i, p := range ps {
		out[i] = iso(ox+p.X, oy+p.Y, z)
	}
	return out
}

// onFace is on as one placement, for lettering laid on the lifted board's face.
var onFace = draw.Affine{
	A: cos30, B: 0.5,
	C: -cos30, D: 0.5,
	E: (lx - ly) * cos30, F: (lx+ly)/2 - liftTop,
}

// box returns the rectangle from (x0, y0) to (x1, y1).
func box(x0, y0, x1, y1 float64) []draw.Point {
	return []draw.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
}

// euclid returns the figure's three points: A and B, base apart on one line, and C
// above them.
func euclid(ax, base, r float64) (a, b, c draw.Point) {
	return draw.Point{X: ax, Y: base}, draw.Point{X: ax + r, Y: base},
		draw.Point{X: ax + float64(r/2), Y: base - float64(r*math.Sqrt(3)/2)}
}

// scene draws the pile, its top board a wax tablet with the draft scratched in it and
// the stylus put down beside it, and the board lifted off it, its face a signed
// blueprint of the same figure drawn clean.
func scene(faces *lettering.Faces) (*draw.Drawing, error) {
	var d draw.Drawing
	fa, fb, fc := euclid(figureX, figureY, figureR)
	tablet(&d)
	if err := draft(&d, fa, fb, fc); err != nil {
		return nil, err
	}
	stylus(&d)
	blueprint(&d, fa, fb, fc)
	if err := setLetters(&d, faces, fa, fb, fc); err != nil {
		return nil, err
	}

	// Lines of projection up the lift, from each rough point to its clean one.
	for _, p := range []draw.Point{fa, fb, fc} {
		lo, hi := iso(p.X, p.Y, pileTop), face([]draw.Point{p})[0]
		d.Polyline([]draw.Point{lo, hi}, draw.Ink, draw.Hair, draw.CenterLine)
		d.Polygon(draw.Circle(hi, 2.6, 16), draw.Paper, "", 0, "")
	}
	return &d, arrow(&d, fc)
}

// tablet draws the pile, its top board a tablet: a wooden rim round a field of wax.
func tablet(d *draw.Drawing) {
	for i := range pile {
		fill := draw.Paper
		if i == pile-1 {
			fill = wood
		}
		prism(d, 0, 0, float64(float64(i)*bt), fill)
	}
	silhouette(d, 0, 0, 0, pileTop)
	const rim = 16.0
	d.Polygon(on(box(rim, rim, bw-rim, bd-rim), 0, 0, pileTop), wax, draw.Ink, draw.Thin, "")
}

// draft scratches the figure through the tablet's wax by hand: each straight line
// twice, running past its ends, the circles overrunning where they began, and the
// letters scrawled.
func draft(d *draw.Drawing, fa, fb, fc draw.Point) error {
	h := hand.New(draftSeed)
	var marks [][]draw.Point
	for range 2 {
		marks = append(marks, h.Line(fa, fb), h.Line(fa, fc), h.Line(fb, fc))
	}
	marks = append(marks, h.Circle(fa, figureR), h.Circle(fb, figureR))
	for _, l := range []struct {
		c    rune
		x, y float64
	}{
		{'A', fa.X - 23.4, fa.Y + 23.8},
		{'B', fb.X + 8, fb.Y + 23.8},
		{'C', fc.X - 6.6, fc.Y - 8},
	} {
		strokes, err := h.Letter(l.c, l.x, l.y, letter)
		if err != nil {
			return err
		}
		marks = append(marks, strokes...)
	}
	for _, ps := range marks {
		d.Polyline(on(ps, 0, 0, pileTop), scratch, 1.7, "")
	}
	return nil
}

// face places points of the lifted board's face, in its own units, on it.
func face(ps []draw.Point) []draw.Point { return on(ps, lx, ly, liftTop) }

// blueprint draws the lifted board, kept parallel, with the sheet on its face: a
// double border, a title block of its own size, ruled as the real one is and signed,
// and the figure drawn clean.
func blueprint(d *draw.Drawing, fa, fb, fc draw.Point) {
	prism(d, lx, ly, lz, blue)
	silhouette(d, lx, ly, lz, bt)
	d.Polygon(face(box(14, 14, bw-14, bd-14)), "none", draw.Paper, 1.4, "")
	d.Polygon(face(box(20, 20, bw-20, bd-20)), "none", draw.Paper, 0.7, "")
	const tw, th = 110.0, 48.0
	const tu, tv = bw - 20 - tw, bd - 20 - th
	d.Polygon(face(box(tu, tv, tu+tw, tv+th)), blue, draw.Paper, 1.1, "")
	rows, dividers := pinax.BlockRules(draw.Rect{Min: draw.Point{X: tu, Y: tv}, Max: draw.Point{X: tu + tw, Y: tv + th}})
	for _, y := range rows {
		d.Polyline(face([]draw.Point{{X: tu, Y: y}, {X: tu + tw, Y: y}}), draw.Paper, 0.6, "")
	}
	for _, x := range dividers {
		d.Polyline(face([]draw.Point{{X: x, Y: rows[1]}, {X: x, Y: tv + th}}), draw.Paper, 0.6, "")
	}

	// The signature, the one mark by hand on the finished sheet, across the title
	// block's note row, running a little past it as signatures do.
	signed := hand.New(signatureSeed).Signature(tu+10, rows[0]+float64(0.55*(rows[1]-rows[0])), 94)
	d.Polyline(face(signed[0]), draw.Paper, 1.5, "")
	d.Polyline(face(signed[1]), draw.Paper, 1.2, "")

	// The figure, drawn clean.
	d.Polygon(face(draw.Circle(fa, figureR, 144)), "none", draw.Paper, draw.Hair, "")
	d.Polygon(face(draw.Circle(fb, figureR, 144)), "none", draw.Paper, draw.Hair, "")
	d.Polygon(face([]draw.Point{fa, fb, fc}), "none", draw.Paper, 2.6, "")
}

// setLetters sets the clean figure's letters in the mono face, in paper, laid on the
// lifted board's face.
func setLetters(d *draw.Drawing, faces *lettering.Faces, fa, fb, fc draw.Point) error {
	var shapes []lettering.Shape
	for _, t := range []lettering.Text{
		{S: "A", X: fa.X - 3 - set, Y: fa.Y + 3 + set},
		{S: "B", X: fb.X + 7, Y: fb.Y + 3 + set},
		{S: "C", X: fc.X - float64(3.9*(set/13)), Y: fc.Y - 9},
	} {
		t.Face, t.Size, t.Fill = faces.Mono, set, draw.Paper
		s, err := t.Shape()
		if err != nil {
			return err
		}
		shapes = append(shapes, s)
	}
	d.Add(func(f draw.Frame) string {
		place := onFace.Then(f)
		paths := make([]string, len(shapes))
		for i, s := range shapes {
			paths[i] = s.Path(place)
		}
		return strings.Join(paths, "\n")
	}, face([]draw.Point{{X: fa.X - 16, Y: fa.Y + 16}, {X: fb.X + 16, Y: fb.Y + 16}, {X: fc.X, Y: fc.Y - 20}})...)
	return nil
}

// prism draws a board at (ox, oy, oz): its lit end, its shaded side, and its top,
// filled with top.
func prism(d *draw.Drawing, ox, oy, oz float64, top string) {
	z := oz + bt
	d.Polygon([]draw.Point{iso(ox+bw, oy, oz), iso(ox+bw, oy+bd, oz), iso(ox+bw, oy+bd, z), iso(ox+bw, oy, z)},
		woodEnd, draw.Ink, draw.Thin, "")
	d.Polygon([]draw.Point{iso(ox, oy+bd, oz), iso(ox+bw, oy+bd, oz), iso(ox+bw, oy+bd, z), iso(ox, oy+bd, z)},
		woodSide, draw.Ink, draw.Thin, "")
	d.Polygon([]draw.Point{iso(ox, oy, z), iso(ox+bw, oy, z), iso(ox+bw, oy+bd, z), iso(ox, oy+bd, z)},
		top, draw.Ink, draw.Thin, "")
}

// silhouette outlines a stack t thick at (ox, oy, oz) in the outline's weight.
func silhouette(d *draw.Drawing, ox, oy, oz, t float64) {
	d.Polygon(outline(ox, oy, oz, t), "none", draw.Ink, draw.Thick, "")
}

// outline returns the outline of a stack t thick at (ox, oy, oz), as the view sees it.
func outline(ox, oy, oz, t float64) []draw.Point {
	z := oz + t
	return []draw.Point{iso(ox, oy, z), iso(ox+bw, oy, z), iso(ox+bw, oy, oz), iso(ox+bw, oy+bd, oz),
		iso(ox, oy+bd, oz), iso(ox, oy+bd, z)}
}

// stylus draws the stylus, just put down in front of the draft, and its shadow: its
// point toward the figure, its flat blade, for smoothing the wax, toward us.
func stylus(d *draw.Drawing) {
	s0, s1 := draw.Point{X: 372, Y: 244}, draw.Point{X: 34, Y: 292}
	dx, dy := s1.X-s0.X, s1.Y-s0.Y
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	ux, uy := dx/l, dy/l
	at := func(s, n float64) draw.Point {
		return draw.Point{X: s0.X + float64(ux*s) - float64(uy*n), Y: s0.Y + float64(uy*s) + float64(ux*n)}
	}
	profile := [][2]float64{{0, 0}, {30, 3.4}, {l - 30, 3.4}, {l - 12, 8.5}, {l, 8.5}}
	var body []draw.Point
	for _, p := range profile {
		body = append(body, at(p[0], p[1]))
	}
	for i := len(profile) - 1; i >= 1; i-- {
		body = append(body, at(profile[i][0], -profile[i][1]))
	}
	shadow := make([]draw.Point, len(body))
	for i, p := range body {
		shadow[i] = draw.Point{X: p.X + 4, Y: p.Y + 3}
	}
	d.Polygon(on(shadow, 0, 0, pileTop), draw.Ink, "", 0, ` fill-opacity="0.18"`)
	d.Polygon(on(body, 0, 0, pileTop+4), draw.Paper, draw.Ink, draw.Thin, "")
}

// arrow draws the arrow of the lift on the line of projection from C, halfway across
// the gap between the pile's top and the lifted board, as the view sees them.
func arrow(d *draw.Drawing, c draw.Point) error {
	pileFace := on(box(0, 0, bw, bd), 0, 0, pileTop)
	lifted := outline(lx, ly, lz, bt)
	lo, hi := iso(c.X, c.Y, pileTop), on([]draw.Point{c}, lx, ly, liftTop)[0]
	along := func(t float64) draw.Point {
		return draw.Point{X: lo.X + float64(t*(hi.X-lo.X)), Y: lo.Y + float64(t*(hi.Y-lo.Y))}
	}
	t0, t1 := -1.0, -1.0
	for i := range 501 {
		t := float64(i) / 500
		q := along(t)
		if t0 < 0 && !inside(pileFace, q) {
			t0 = t
		}
		if t0 >= 0 && t1 < 0 && inside(lifted, q) {
			t1 = t
		}
	}
	if t0 < 0 || t1 < 0 {
		return errors.New("the line of projection from C crosses no gap for the lift's arrow")
	}
	m := along((t0 + t1) / 2)
	dx, dy := hi.X-lo.X, hi.Y-lo.Y
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	tip := draw.Point{X: m.X + float64(9*dx/l), Y: m.Y + float64(9*dy/l)}
	d.Polygon(draw.Arrowhead(tip, lo, 18, 12), draw.Ink, "", 0, "")
	return nil
}

// inside reports whether p is inside the polygon ps.
func inside(ps []draw.Point, p draw.Point) bool {
	in := false
	for i, j := 0, len(ps)-1; i < len(ps); j, i = i, i+1 {
		a, b := ps[i], ps[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < a.X+float64((b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)) {
			in = !in
		}
	}
	return in
}

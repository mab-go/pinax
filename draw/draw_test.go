package draw

import (
	"math"
	"strings"
	"testing"
)

func TestFrameAt(t *testing.T) {
	p := Point{X: 1, Y: 3}
	if got, want := (Frame{S: 2, X: 10, Y: 20}).At(p), (Point{X: 12, Y: 26}); got != want {
		t.Errorf("y down: got %v, want %v", got, want)
	}
	if got, want := (Frame{S: 2, X: 10, Y: 20, Up: true}).At(p), (Point{X: 12, Y: 14}); got != want {
		t.Errorf("y up: got %v, want %v", got, want)
	}
}

func TestAffineAt(t *testing.T) {
	p := Point{X: 2, Y: 3}
	for _, c := range []struct {
		name string
		m    Affine
		want Point
	}{
		{"identity", Affine{A: 1, D: 1}, p},
		{"move", Affine{A: 1, D: 1, E: 10, F: -4}, Point{X: 12, Y: -1}},
		{"quarter turn", Affine{B: 1, C: -1}, Point{X: -3, Y: 2}},
		{"shear", Affine{A: 1, C: 0.5, D: 1}, Point{X: 3.5, Y: 3}},
		{"matrix(2 1 -1 2 5 6)", Affine{A: 2, B: 1, C: -1, D: 2, E: 5, F: 6}, Point{X: 6, Y: 14}},
	} {
		if got := c.m.At(p); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAffineThen(t *testing.T) {
	ms := []Affine{
		{A: 1, D: 1},
		{A: 2, B: 1, C: -1, D: 2, E: 5, F: 6},
		{A: 0.8660254037844386, B: 0.5, C: -0.8660254037844386, D: 0.5, E: 31.5, F: -7.25},
	}
	fs := []Frame{
		{S: 1},
		{S: 2.5, X: 100, Y: 40},
		{S: 0.75, X: -3, Y: 600, Up: true},
	}
	ps := []Point{{X: 0, Y: 0}, {X: 2, Y: 3}, {X: -17.5, Y: 4.25}}
	for _, m := range ms {
		for _, f := range fs {
			for _, p := range ps {
				got, want := m.Then(f).At(p), f.At(m.At(p))
				// One matrix rounds differently from two placements, in the last bit
				// at most; a millionth is far below what Points writes.
				if math.Abs(got.X-want.X) > 1e-6 || math.Abs(got.Y-want.Y) > 1e-6 {
					t.Errorf("%v.Then(%v).At(%v): got %v, want %v", m, f, p, got, want)
				}
			}
		}
	}

	// With m leaving points where they are, Then places exactly as f does.
	for _, f := range fs {
		for _, p := range ps {
			if got, want := (Affine{A: 1, D: 1}).Then(f).At(p), f.At(p); got != want {
				t.Errorf("identity, then %v, at %v: got %v, want %v", f, p, got, want)
			}
		}
	}
}

func TestElements(t *testing.T) {
	sq := []Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}}
	f := Frame{S: 10, X: 0.04, Y: 5}
	for _, c := range []struct{ name, got, want string }{
		{"points", Points(sq, f), "0.0,5.0 10.0,5.0 10.0,15.0"},
		{"points, y up", Points(sq, Frame{S: 10, X: 0.04, Y: 5, Up: true}), "0.0,5.0 10.0,5.0 10.0,-5.0"},
		{"polygon", Polygon(sq, f, Paper, "", 0, ""),
			`<polygon points="0.0,5.0 10.0,5.0 10.0,15.0" fill="#f4ecd9"/>`},
		{"polygon stroked", Polygon(sq, f, "none", Ink, Thin, ` stroke-opacity="0.7"`),
			`<polygon points="0.0,5.0 10.0,5.0 10.0,15.0" fill="none" stroke="#23282a"` +
				` stroke-width="1.1" stroke-linejoin="round" stroke-opacity="0.7"/>`},
		{"polyline", Polyline(sq[:2], f, Ink, Hair, ""),
			`<polyline points="0.0,5.0 10.0,5.0" fill="none" stroke="#23282a" stroke-width="0.75"` +
				` stroke-linecap="round" stroke-linejoin="round"/>`},
		{"polyline dashed", Polyline(sq[:2], f, Ink, Hair, CenterLine),
			`<polyline points="0.0,5.0 10.0,5.0" fill="none" stroke="#23282a" stroke-width="0.75"` +
				` stroke-linecap="round" stroke-linejoin="round" stroke-dasharray="26 6 5 6"/>`},
		{"fill", Fill([][]Point{sq, sq[1:]}, f, Ink, 1),
			`<path d="M0.0,5.0L10.0,5.0L10.0,15.0ZM10.0,5.0L10.0,15.0Z" fill="#23282a"/>`},
		{"fill faint", Fill([][]Point{sq}, f, Ink, 0.18),
			`<path d="M0.0,5.0L10.0,5.0L10.0,15.0Z" fill="#23282a" fill-opacity="0.18"/>`},
	} {
		if c.got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, c.got, c.want)
		}
	}
}

func TestDrawingSVG(t *testing.T) {
	var d Drawing
	ps := []Point{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: 2}}
	d.Polygon(ps, Paper, "", 0, "")
	d.Line(Point{X: 0, Y: 0}, Point{X: 2, Y: 2}, Ink, Thick)
	d.Add(func(Frame) string { return "<g/>" }, Point{X: 9, Y: 9})
	ps[0] = Point{X: 100, Y: 100} // the drawing keeps its own copy

	f := Frame{S: 1}
	want := Polygon([]Point{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: 2}}, f, Paper, "", 0, "") + "\n" +
		Polyline([]Point{{X: 0, Y: 0}, {X: 2, Y: 2}}, f, Ink, Thick, "") + "\n" +
		"<g/>\n"
	if got := d.SVG(f); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got, want := len(d.pts), 3+2+1; got != want {
		t.Errorf("points: got %d, want %d", got, want)
	}
	if got, want := len(d.edges), 3+1; got != want {
		t.Errorf("edges: got %d, want %d (a closed triangle and a line; Add has none)", got, want)
	}
}

func TestCrosses(t *testing.T) {
	for _, c := range []struct {
		name string
		p, q Point
		want bool
	}{
		{"through the middle", Point{X: -1, Y: 5}, Point{X: 11, Y: 5}, true},
		{"across a corner", Point{X: 5, Y: -1}, Point{X: 11, Y: 5}, true},
		{"inside", Point{X: 2, Y: 2}, Point{X: 3, Y: 3}, true},
		{"wide of it", Point{X: -1, Y: -1}, Point{X: -1, Y: 11}, false},
		{"along its edge", Point{X: 0, Y: -1}, Point{X: 0, Y: 11}, false},
		{"touching a corner", Point{X: -1, Y: 1}, Point{X: 1, Y: -1}, false},
		{"stopping short", Point{X: -5, Y: 5}, Point{X: -1, Y: 5}, false},
	} {
		if got := crosses(c.p, c.q, 0, 0, 10, 10); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// An edge can cross the area to avoid while both its ends stay clear of it; the
// points alone would call that clear.
func TestClearTestsEdges(t *testing.T) {
	avoid := Rect{Min: Point{X: 60, Y: 60}, Max: Point{X: 100, Y: 100}}
	ends := []Point{{X: 50, Y: 90}, {X: 90, Y: 50}}

	var points Drawing
	points.Add(func(Frame) string { return "" }, ends...)
	if !points.clear(Frame{S: 1}, avoid, 0) {
		t.Fatal("points alone: want clear, since neither end is inside")
	}
	var line Drawing
	line.Polyline(ends, Ink, Thin, "")
	if line.clear(Frame{S: 1}, avoid, 0) {
		t.Error("with its edge: want not clear, since the edge passes (70, 70)")
	}
}

func TestFit(t *testing.T) {
	area := Rect{Min: Point{X: 0, Y: 0}, Max: Point{X: 200, Y: 100}}
	far := Rect{Min: Point{X: 1000, Y: 1000}, Max: Point{X: 1001, Y: 1001}}

	// A square with nothing to avoid goes as large as the area's height allows, in the
	// middle.
	sq := square(10)
	if got, want := sq.Fit(area, far, 0), (Frame{S: 10, X: 50, Y: 0}); got != want {
		t.Errorf("nothing to avoid: got %+v, want %+v", got, want)
	}

	// With a small corner to avoid, it keeps its size and moves left until it is
	// clear: at 0.1 of the room, its right edge is at 110, short of 120 less the
	// margin.
	corner := Rect{Min: Point{X: 120, Y: 60}, Max: Point{X: 200, Y: 100}}
	if got, want := sq.Fit(area, corner, 5), (Frame{S: 10, X: 10, Y: 0}); got != want {
		t.Errorf("a small corner: got %+v, want %+v", got, want)
	}

	// With more to avoid than moving clears, it shrinks too, until every point and
	// edge is clear.
	big := Rect{Min: Point{X: 60, Y: 40}, Max: Point{X: 200, Y: 100}}
	f := sq.Fit(area, big, 5)
	if !sq.clear(f, big, 5) {
		t.Errorf("a large corner: %+v is not clear", f)
	}
	if f.S >= 10 {
		t.Errorf("a large corner: scale %v, want it shrunk below 10", f.S)
	}

	// Fit gives up relative to the scale it starts at, so a drawing in large units
	// is placed clear as one in small units is.
	for _, unit := range []float64{1, 1e6} {
		d := square(10 * unit)
		if f := d.Fit(area, big, 5); !d.clear(f, big, 5) {
			t.Errorf("a square %g units across: %+v is not clear", 10*unit, f)
		}
	}
}

func TestFitNothingToFit(t *testing.T) {
	// A drawing with no extent, or an area with no size, gets a scale of 1 at the
	// area's top left corner.
	inset := Rect{Min: Point{X: 7, Y: 9}, Max: Point{X: 200, Y: 100}}
	far := Rect{Min: Point{X: 1000, Y: 1000}, Max: Point{X: 1001, Y: 1001}}
	var empty Drawing
	if got, want := empty.Fit(inset, far, 0), (Frame{S: 1, X: 7, Y: 9}); got != want {
		t.Errorf("empty: got %+v, want %+v", got, want)
	}
	var dot Drawing
	dot.Add(func(Frame) string { return "" }, Point{X: 3, Y: 3})
	if got, want := dot.Fit(inset, far, 0), (Frame{S: 1, X: 7, Y: 9}); got != want {
		t.Errorf("a single point: got %+v, want %+v", got, want)
	}
	backward := Rect{Min: Point{X: 50, Y: 50}, Max: Point{X: 10, Y: 100}}
	if got, want := square(10).Fit(backward, far, 0), (Frame{S: 1, X: 50, Y: 50}); got != want {
		t.Errorf("an area with no width: got %+v, want %+v", got, want)
	}

	if !strings.HasSuffix(dot.SVG(Frame{S: 1}), "\n") {
		t.Error("SVG: want each item followed by a newline")
	}
}

func TestFitGivesUp(t *testing.T) {
	// When nothing is clear, it gives up below 1% of its first scale, in the center.
	area := Rect{Min: Point{X: 0, Y: 0}, Max: Point{X: 200, Y: 100}}
	everything := Rect{Min: Point{X: -1, Y: -1}, Max: Point{X: 201, Y: 101}}
	f := square(10).Fit(area, everything, 0)
	if f.S >= 0.1 || f.S < 0.099 {
		t.Errorf("nothing clear: scale %v, want it just under 0.1, 1%% of 10", f.S)
	}
	if want := place(area, Rect{Max: Point{X: 10, Y: 10}}, f.S, 0.5, 0.5); f != want {
		t.Errorf("nothing clear: got %+v, want %+v, in the center", f, want)
	}
}

// square returns a drawing of a square side across, its top left corner at the origin.
func square(side float64) *Drawing {
	var d Drawing
	d.Polygon([]Point{{X: 0, Y: 0}, {X: side, Y: 0}, {X: side, Y: side}, {X: 0, Y: side}}, Paper, Ink, Thin, "")
	return &d
}

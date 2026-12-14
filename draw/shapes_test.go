package draw

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

func TestCircle(t *testing.T) {
	c := Point{X: 10, Y: -4}
	ps := Circle(c, 5, 8)
	if len(ps) != 8 {
		t.Fatalf("got %d points, want 8", len(ps))
	}
	if ps[0] != (Point{X: 15, Y: -4}) {
		t.Errorf("first point: got %v, want it on the x axis at (15, -4)", ps[0])
	}
	for i, p := range ps {
		if r := math.Sqrt(float64((p.X-c.X)*(p.X-c.X)) + float64((p.Y-c.Y)*(p.Y-c.Y))); math.Abs(r-5) > 1e-12 {
			t.Errorf("point %d, %v, is %v from the center, want 5", i, p, r)
		}
	}
	// A quarter of the way round, y has grown: the circle turns from x toward y.
	if q := ps[2]; math.Abs(q.X-10) > 1e-12 || math.Abs(q.Y-1) > 1e-12 {
		t.Errorf("point 2: got %v, want (10, 1)", q)
	}
	for _, n := range []int{0, -3} {
		if ps := Circle(c, 5, n); ps != nil {
			t.Errorf("n = %d: got %v, want nil", n, ps)
		}
	}
}

func TestArrowhead(t *testing.T) {
	got := Arrowhead(Point{X: 10, Y: 0}, Point{X: 0, Y: 0}, 4, 6)
	want := []Point{{X: 10, Y: 0}, {X: 6, Y: -3}, {X: 6, Y: 3}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("along x: got %v, want %v", got, want)
	}
	// From below, pointing up the page: the base is below the tip.
	got = Arrowhead(Point{X: 0, Y: 0}, Point{X: 0, Y: 30}, 18, 12)
	want = []Point{{X: 0, Y: 0}, {X: -6, Y: 18}, {X: 6, Y: 18}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("up the page: got %v, want %v", got, want)
	}
	if got := Arrowhead(Point{X: 3, Y: 3}, Point{X: 3, Y: 3}, 4, 6); got != nil {
		t.Errorf("from the tip itself: got %v, want nil", got)
	}
}

// TestShapesGolden pins the shapes as Points writes them, so that a change to their
// arithmetic shows, on every CPU CI runs on. It compares what is written, to a tenth,
// rather than every bit: Go's own sine and cosine may differ in the last bit on arm64,
// which is a difference only where it changes what is written.
func TestShapesGolden(t *testing.T) {
	id := Frame{S: 1}
	var b strings.Builder
	for _, c := range []struct {
		c    Point
		r    float64
		n    int
		name string
	}{
		{Point{X: 0, Y: 0}, 1, 4, "unit, 4"},
		{Point{X: 172.25, Y: 178.5}, 66, 144, "the banner's figure"},
		{Point{X: -3.7, Y: 41.3}, 2.6, 16, "a dot"},
		{Point{X: 812.4, Y: 305.9}, 113.37, 61, "odd sizes"},
	} {
		fmt.Fprintf(&b, "circle, %s: %s\n", c.name, Points(Circle(c.c, c.r, c.n), id))
	}
	for _, a := range []struct {
		tip, from     Point
		length, width float64
	}{
		{Point{X: 523.1, Y: 210.7}, Point{X: 498.6, Y: 402.2}, 18, 12},
		{Point{X: -40, Y: 12.5}, Point{X: 90.25, Y: -60.125}, 9.5, 7},
		{Point{X: 1.1, Y: 2.2}, Point{X: 3.3, Y: 2.2}, 0.7, 0.3},
	} {
		fmt.Fprintf(&b, "arrowhead to %v from %v, %g by %g: %s\n", a.tip, a.from, a.length, a.width,
			Points(Arrowhead(a.tip, a.from, a.length, a.width), id))
	}
	golden(t, "shapes.txt", []byte(b.String()))
}

// golden compares got with testdata/name, or with -update, rewrites it.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs from what the code draws; if the change is meant, run go test -update", path)
	}
}

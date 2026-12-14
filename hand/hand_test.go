package hand

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mab-go/pinax/draw"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// tolerance allows for rounding in the checks' own arithmetic.
const tolerance = 1e-9

func pt(x, y float64) draw.Point { return draw.Point{X: x, Y: y} }

func TestSameSeedSameMarks(t *testing.T) {
	draw := func(h *Hand) string {
		w, err := h.Word("ABC", 10, 50, 21)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(h.Line(pt(0, 0), pt(60, 0)), h.Circle(pt(30, 30), 20), w, h.Signature(0, 90, 94))
	}
	if a, b := draw(New(42)), draw(New(42)); a != b {
		t.Error("two hands seeded 42 drew differently")
	}
	if a, b := draw(New(42)), draw(New(43)); a == b {
		t.Error("hands seeded 42 and 43 drew the same")
	}
}

func TestSeedsDiffer(t *testing.T) {
	// Every seed starts its own sequence, 0 included, from its first number.
	seen := make(map[string]uint64)
	for seed := range uint64(1000) {
		line := fmt.Sprint(New(seed).Line(pt(0, 0), pt(100, 0)))
		if other, ok := seen[line]; ok {
			t.Fatalf("seeds %d and %d drew the same line", other, seed)
		}
		seen[line] = seed
	}
	firsts := make([]float64, 3)
	for seed := range uint64(3) {
		firsts[seed] = (&Hand{state: seed + 1}).next()
	}
	if math.Abs(firsts[0]-firsts[1]) < 0.01 || math.Abs(firsts[1]-firsts[2]) < 0.01 {
		t.Errorf("seeds 1, 2, and 3 start too alike: %v", firsts)
	}
}

func TestNext(t *testing.T) {
	h := New(7)
	lo, hi := 1.0, -1.0
	for range 100000 {
		n := h.next()
		if n < -1 || n >= 1 {
			t.Fatalf("got %v, want -1 up to but not including 1", n)
		}
		lo, hi = min(lo, n), max(hi, n)
	}
	if lo > -0.999 || hi < 0.999 {
		t.Errorf("100,000 numbers ran from %v to %v; want nearly -1 to 1", lo, hi)
	}
}

func TestLine(t *testing.T) {
	for _, c := range []struct{ a, b draw.Point }{
		{pt(0, 0), pt(100, 0)},
		{pt(172, 178), pt(238, 178)},
		{pt(10, 90), pt(-40, -25.5)},
		{pt(3, 3), pt(3, 4)},
	} {
		for seed := range uint64(50) {
			checkLine(t, c.a, c.b, seed)
		}
	}
}

// checkLine checks the line a hand seeded with seed draws from a to b: every point
// within Waver of the true line, Step apart along it, and each end run a third of
// Overshoot to all of it past.
func checkLine(t *testing.T, a, b draw.Point, seed uint64) {
	t.Helper()
	h := New(seed)
	ps := h.Line(a, b)
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Sqrt(dx*dx + dy*dy)
	ux, uy := dx/l, dy/l
	along := func(p draw.Point) float64 { return (p.X-a.X)*ux + (p.Y-a.Y)*uy }
	across := func(p draw.Point) float64 { return -(p.X-a.X)*uy + (p.Y-a.Y)*ux }

	for i, p := range ps {
		if d := math.Abs(across(p)); d > h.Waver+tolerance {
			t.Fatalf("%v to %v, seed %d: point %d is %v from the line, more than Waver", a, b, seed, i, d)
		}
		if i > 0 && i < len(ps)-1 {
			if s := along(p) - along(ps[i-1]); math.Abs(s-h.Step) > tolerance {
				t.Fatalf("%v to %v, seed %d: points %d and %d are %v apart, want Step", a, b, seed, i-1, i, s)
			}
		}
	}
	before, after := -along(ps[0]), along(ps[len(ps)-1])-l
	for _, past := range []float64{before, after} {
		if past < h.Overshoot/3-tolerance || past > h.Overshoot+tolerance {
			t.Fatalf("%v to %v, seed %d: runs %v past an end, want a third of Overshoot to all of it", a, b, seed, past)
		}
	}
}

func TestCircle(t *testing.T) {
	c := pt(172, 178)
	for seed := range uint64(200) {
		h := New(seed)
		ps := h.Circle(c, 66)
		if len(ps) != 111 {
			t.Fatalf("seed %d: %d points, want 111", seed, len(ps))
		}
		for i, p := range ps {
			if d := math.Abs(math.Sqrt((p.X-c.X)*(p.X-c.X)+(p.Y-c.Y)*(p.Y-c.Y)) - 66); d > 2*h.Waver+tolerance {
				t.Fatalf("seed %d: point %d strays %v from true, more than twice Waver", seed, i, d)
			}
		}
		angle := func(p draw.Point) float64 { return math.Atan2(p.Y-c.Y, p.X-c.X) }
		past := math.Mod(angle(ps[110])-angle(ps[0])+4*math.Pi, 2*math.Pi)
		if math.Abs(past-0.18) > 1e-6 {
			t.Fatalf("seed %d: ends %v of a radian past its start, want 0.18", seed, past)
		}
	}
}

func TestLetters(t *testing.T) {
	h := New(1)
	const x, y, size = 100.0, 200.0, 26.0
	wide := 9 * size / 13
	// Inside its box, give or take a hand's overrun.
	lo, hi := pt(x-3, y-size-3), pt(x+1.15*wide+3, y+3)
	for c := 'A'; c <= 'Z'; c++ {
		strokes, err := h.Letter(c, x, y, size)
		if err != nil {
			t.Fatalf("%q: %v", c, err)
		}
		if len(strokes) == 0 {
			t.Errorf("%q has no strokes", c)
		}
		for _, s := range strokes {
			if len(s) < 2 {
				t.Errorf("%q has a stroke of %d points", c, len(s))
			}
			for _, p := range s {
				if !within(p, lo, hi) {
					t.Errorf("%q has a point at %v, outside its box", c, p)
				}
			}
		}
	}
}

// within reports whether p lies in the box from lo to hi, its edge included.
func within(p, lo, hi draw.Point) bool {
	return lo.X <= p.X && p.X <= hi.X && lo.Y <= p.Y && p.Y <= hi.Y
}

func TestLetterUnknown(t *testing.T) {
	h := New(1)
	const x, y, size = 100.0, 200.0, 26.0
	for _, c := range []rune{'a', 'z', '1', ' ', 'É', '?'} {
		if _, err := h.Letter(c, x, y, size); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%q", c)) {
			t.Errorf("%q: got %v, want an error naming it", c, err)
		}
	}
}

func TestWord(t *testing.T) {
	h := New(1)
	strokes, err := h.Word("AB C", 0, 30, 13)
	if err != nil {
		t.Fatal(err)
	}
	if len(strokes) != 6 { // A has two strokes, B three, C one
		t.Errorf("got %d strokes, want 6", len(strokes))
	}
	if c := strokes[5][0].X; c < 2*9 {
		t.Errorf("C starts at x %v, want it after A, B, and a space", c)
	}
	if _, err := h.Word("Ab", 0, 30, 13); err == nil || !strings.Contains(err.Error(), `word "Ab"`) {
		t.Errorf("got %v, want an error naming the word", err)
	}
}

func TestSignature(t *testing.T) {
	strokes := New(3).Signature(50, 100, 188)
	if len(strokes) != 2 || len(strokes[0]) != 91 || len(strokes[1]) != 3 {
		t.Fatalf("got %d strokes, want a flourish of 91 points and a stroke of 3", len(strokes))
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, s := range strokes {
		for _, p := range s {
			lo, hi = min(lo, p.X), max(hi, p.X)
		}
	}
	if lo < 50-12 || hi > 50+188+2 || hi-lo < 0.9*188 {
		t.Errorf("runs from x %v to %v, want about 188 wide from 50", lo, hi)
	}
}

func TestBadInput(t *testing.T) {
	// The zero Hand is steady: its line lies on the true one, from end to end, its
	// points 7 apart.
	var steady Hand
	a, b := pt(0, 0), pt(20, 0)
	if got, want := steady.Line(a, b), []draw.Point{pt(0, 0), pt(7, 0), pt(14, 0), pt(20, 0)}; !reflect.DeepEqual(got, want) {
		t.Errorf("zero Hand: got %v, want %v", got, want)
	}

	h := New(1)
	if got := h.Line(pt(3, 4), pt(3, 4)); !reflect.DeepEqual(got, []draw.Point{pt(3, 4)}) {
		t.Errorf("line of no length: got %v, want the one point", got)
	}
	for _, r := range []float64{0, -5, math.NaN()} {
		if got := h.Circle(pt(3, 4), r); !reflect.DeepEqual(got, []draw.Point{pt(3, 4)}) {
			t.Errorf("circle of radius %v: got %v, want the one point", r, got)
		}
	}
	for _, step := range []float64{-1, math.NaN()} {
		func() {
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "Step") {
					t.Errorf("Step %v: got %v, want a panic naming Step", step, r)
				}
			}()
			h.Step = step
			h.Line(a, b)
		}()
	}
}

// TestGolden pins one seeded line, circle, word, and signature as draw.Points writes
// them, so that any change to the hand shows.
func TestGolden(t *testing.T) {
	h := New(0x50696e6178)
	id := draw.Frame{S: 1}
	var b strings.Builder
	fmt.Fprintf(&b, "line: %s\n", draw.Points(h.Line(pt(172, 178), pt(238, 178)), id))
	fmt.Fprintf(&b, "circle: %s\n", draw.Points(h.Circle(pt(172, 178), 66), id))
	word, err := h.Word("PINAX", 20, 300, 21)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range word {
		fmt.Fprintf(&b, "word: %s\n", draw.Points(s, id))
	}
	for _, s := range h.Signature(400, 300, 94) {
		fmt.Fprintf(&b, "signature: %s\n", draw.Points(s, id))
	}
	golden(t, "hand.txt", []byte(b.String()))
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

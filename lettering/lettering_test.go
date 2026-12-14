package lettering

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/mab-go/pinax/draw"
)

func faces(t *testing.T) *Faces {
	t.Helper()
	fs, err := Standard()
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func TestWidth(t *testing.T) {
	fs := faces(t)
	// JetBrains Mono is monospaced: every glyph advances 0.6 em, which at 16 is 9.6,
	// held in 26.6 fixed point as 614/64, or 9.59375.
	for _, c := range []struct {
		s        string
		tracking float64
		want     float64
	}{
		{"core", 0, 38.375},
		{"core", 1, 42.375},
		{"", 1, 0},
	} {
		got, err := fs.Mono.Width(c.s, 16, c.tracking)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("Width(%q, 16, %v) = %v, want %v", c.s, c.tracking, got, c.want)
		}
	}
}

func TestMissingGlyph(t *testing.T) {
	fs := faces(t)
	// The faces are cut down to printable ASCII.
	if _, err := fs.Note.Outline("café", 25, 0, 0, 0); err == nil ||
		!strings.Contains(err.Error(), `no glyph for 'é'`) {
		t.Errorf("Outline: got %v, want an error naming 'é'", err)
	}
	if _, err := fs.Mono.Width("naïve", 16, 0); err == nil {
		t.Error("Width: want an error for 'ï'")
	}
}

func TestSet(t *testing.T) {
	fs := faces(t)
	got, err := Set([]Text{
		{Face: fs.Mono, S: "NOTE", Size: 10, X: 9, Y: 16, Tracking: 1.3, Faint: true},
		{Face: fs.Note, S: "Sign the sheet.", Size: 25, X: 20, Y: 60},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != 2 || !strings.HasSuffix(got, "\n") {
		t.Fatalf("want two lines, each ending in a newline; got %q", got)
	}
	if !strings.HasPrefix(lines[0], `<path d="M`) || !strings.HasSuffix(lines[0], `" fill="#23282a" fill-opacity="0.7"/>`) {
		t.Errorf("faint text: got %.60s...%s", lines[0], lines[0][len(lines[0])-40:])
	}
	if !strings.HasSuffix(lines[1], `" fill="#23282a"/>`) {
		t.Errorf("text: got ...%s", lines[1][len(lines[1])-40:])
	}
	if _, err := Set([]Text{{Face: fs.Mono, S: "ü", Size: 10}}); err == nil ||
		!strings.Contains(err.Error(), `set "ü"`) {
		t.Errorf("Set: got %v, want an error naming the text", err)
	}
}

func TestFill(t *testing.T) {
	fs := faces(t)
	text := Text{Face: fs.Mono, S: "AB", Size: 13, X: 4, Y: 20}
	ink, err := text.Path()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(ink, `" fill="#23282a"/>`) {
		t.Errorf("no Fill: got ...%s, want ink", ink[len(ink)-30:])
	}
	text.Fill = draw.Paper
	paper, err := text.Path()
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(ink, `fill="#23282a"`, `fill="#f4ecd9"`, 1); paper != want {
		t.Errorf("Fill paper: got ...%s, want ...%s", paper[len(paper)-30:], want[len(want)-30:])
	}
}

func TestShape(t *testing.T) {
	fs := faces(t)
	identity := draw.Affine{A: 1, D: 1}

	// Placed where it is, a shape is the text's own path, byte for byte.
	for _, text := range []Text{
		{Face: fs.Title, S: "Pinax", Size: 52, X: 20.5, Y: 68, Tracking: 10},
		{Face: fs.Note, S: "Speak the idea. Sign the sheet.", Size: 25, X: 1210.33, Y: 610.77},
		{Face: fs.Mono, S: "MEANS", Size: 10, X: -13.3, Y: -0.01, Tracking: 1.3, Faint: true},
		{Face: fs.Mono, S: "A B C", Size: 13, X: 4, Y: 20, Fill: draw.Paper},
		{Face: fs.Mono, S: "", Size: 13},
	} {
		want, err := text.Path()
		if err != nil {
			t.Fatal(err)
		}
		shape, err := text.Shape()
		if err != nil {
			t.Fatal(err)
		}
		if got := shape.Path(identity); got != want {
			t.Errorf("%q placed where it is:\n got %.80s...\nwant %.80s...", text.S, got, want)
		}
	}

}

func TestShapeSheared(t *testing.T) {
	fs := faces(t)
	identity := draw.Affine{A: 1, D: 1}

	// Sheared, every point moves across by half its height, and keeps its height.
	shape, err := Text{Face: fs.Mono, S: "AB", Size: 13, X: 4, Y: 20}.Shape()
	if err != nil {
		t.Fatal(err)
	}
	flat, slanted := numbers(t, shape.Path(identity)), numbers(t, shape.Path(draw.Affine{A: 1, C: 0.5, D: 1}))
	if len(flat) != len(slanted) || len(flat) < 2 {
		t.Fatalf("got %d numbers sheared and %d not, want the same, and some", len(slanted), len(flat))
	}
	for i := 0; i < len(flat); i += 2 {
		x, y := flat[i], flat[i+1]
		// Both are written to two decimals, so the sheared x is within a hundredth.
		if math.Abs(slanted[i]-(x+0.5*y)) > 0.011 || slanted[i+1] != y {
			t.Errorf("point (%v, %v): sheared to (%v, %v), want (%.3f, %v)", x, y, slanted[i], slanted[i+1], x+0.5*y, y)
		}
	}
}

func TestShapeMissingGlyph(t *testing.T) {
	fs := faces(t)
	if _, err := (Text{Face: fs.Mono, S: "ü", Size: 10}).Shape(); err == nil ||
		!strings.Contains(err.Error(), `set "ü"`) {
		t.Errorf("Shape: got %v, want an error naming the text", err)
	}
}

// numbers returns the numbers in a path element's data, in order.
func numbers(t *testing.T, path string) []float64 {
	t.Helper()
	_, d, found := strings.Cut(path, `d="`)
	d, _, closed := strings.Cut(d, `"`)
	if !found || !closed {
		t.Fatalf("no path data in %.40s", path)
	}
	var ns []float64
	for _, s := range regexp.MustCompile(`-?[0-9]+\.[0-9]+`).FindAllString(d, -1) {
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			t.Fatal(err)
		}
		ns = append(ns, n)
	}
	return ns
}

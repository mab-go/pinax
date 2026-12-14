package pinax

import (
	"bytes"
	"flag"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/lettering"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// golden compares got with testdata/name, or with -update, rewrites it.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from what the code draws; if the change is meant, run go test -update", path)
	}
}

var block = TitleBlock{
	Name: "PINAX",
	Note: "Speak the idea. Sign the sheet.",
	Cells: [3]Cell{
		{Caption: "MEANS", Value: "tablet"},
		{Caption: "ALSO", Value: "a register"},
		{Caption: "SAY", Value: "PIN-aks"},
	},
}

// tablet draws a small framed tablet and its center line, and places it on a sheet w
// by h.
func tablet(w, h float64) (string, draw.Frame) {
	var d draw.Drawing
	d.Polygon([]draw.Point{{X: 0, Y: 0}, {X: 60, Y: 0}, {X: 60, Y: 40}, {X: 0, Y: 40}},
		"url(#hatch)", draw.Ink, draw.Thick, "")
	d.Polygon([]draw.Point{{X: 6, Y: 6}, {X: 54, Y: 6}, {X: 54, Y: 34}, {X: 6, Y: 34}},
		draw.Paper, draw.Ink, draw.Thin, "")
	d.Polyline([]draw.Point{{X: 30, Y: -6}, {X: 30, Y: 46}}, draw.Ink, draw.Hair, draw.CenterLine)
	f := Fit(&d, w, h)
	return d.SVG(f), f
}

func TestPage(t *testing.T) {
	faces, err := lettering.Standard()
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 900.0, 520.0
	body, f := tablet(w, h)
	label, err := lettering.Set([]lettering.Text{
		{Face: faces.Mono, S: "A", Size: 18, X: f.X - 30, Y: f.Y + 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	svg, err := Page{
		Width: w, Height: h,
		Title: "Pinax: Speak the idea. Sign the sheet.",
		Faces: faces,
		Defs: `<pattern id="hatch" patternUnits="userSpaceOnUse" width="6" height="6" patternTransform="rotate(45)">` + "\n" +
			`<line x1="0" y1="0" x2="0" y2="6" stroke="#23282a" stroke-width="0.8" stroke-opacity="0.5"/>` + "\n" +
			"</pattern>\n",
		Body:  body,
		Block: block,
		Over:  label,
	}.SVG()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "page.svg", svg)

	// Nil faces load the standard ones, and draw the same.
	again, err := Page{Width: w, Height: h, Title: "Pinax: Speak the idea. Sign the sheet.",
		Defs: `<pattern id="hatch" patternUnits="userSpaceOnUse" width="6" height="6" patternTransform="rotate(45)">` + "\n" +
			`<line x1="0" y1="0" x2="0" y2="6" stroke="#23282a" stroke-width="0.8" stroke-opacity="0.5"/>` + "\n" +
			"</pattern>\n",
		Body: body, Block: block, Over: label}.SVG()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(svg, again) {
		t.Error("nil Faces: the page differs from one with the standard faces")
	}
}

func TestFieldFits(t *testing.T) {
	faces, err := lettering.Standard()
	if err != nil {
		t.Fatal(err)
	}
	// "core" is 4 glyphs of 9.59375 at 16; with tracking 2, its ink is 4*9.59375 + 3*2.
	ink := 4*9.59375 + 3*2.0
	f := field{lettering.Text{Face: faces.Mono, S: "core", Size: 16, X: 100, Tracking: 2}, 100 + ink + blockPad}
	if err := f.fits(); err != nil {
		t.Errorf("exactly blockPad short of its rule: %v", err)
	}
	f.end -= 0.01
	if err := f.fits(); err == nil {
		t.Error("a hair closer: want an error")
	}
}

func TestTitleBlockTooWide(t *testing.T) {
	b := block
	b.Cells[0].Value = "painted tablet"
	_, err := Page{Width: 900, Height: 520, Block: b}.SVG()
	if err == nil || !strings.Contains(err.Error(), `"painted tablet" is 134.3 wide, but its space is 107.3`) {
		t.Errorf("got %v, want the text, its width, and its space", err)
	}
	b = block
	b.Cells[1].Value = "the catalog" // fits, but 1.4 short of its rule
	if _, err := (Page{Width: 900, Height: 520, Block: b}).SVG(); err == nil {
		t.Error("a value crowding its rule: want an error")
	}
	b = block
	b.Note = "Speak the idea, and then sign the sheet for everyone."
	if _, err := (Page{Width: 900, Height: 520, Block: b}).SVG(); err == nil {
		t.Error("a note too long: want an error")
	}
	b = block
	b.Name = "PINAKES"
	if _, err := (Page{Width: 900, Height: 520, Block: b}).SVG(); err != nil {
		t.Errorf("a longer name that fits: %v", err)
	}
	b.Name = "PINAKES PINAKES"
	if _, err := (Page{Width: 900, Height: 520, Block: b}).SVG(); err == nil {
		t.Error("a name too long: want an error")
	}
	b = block
	b.Cells[1].Caption = "A CAPTION FAR TOO LONG FOR ITS CELL"
	if _, err := (Page{Width: 900, Height: 520, Block: b}).SVG(); err == nil {
		t.Error("a caption too long: want an error")
	}
}

func TestTitlesEscaped(t *testing.T) {
	svg, err := Page{Width: 900, Height: 520, Title: `Fish & chips <"hot">`, Block: block}.SVG()
	if err != nil {
		t.Fatal(err)
	}
	if want := "<title>Fish &amp; chips &lt;\"hot\"&gt;</title>\n"; !bytes.Contains(svg, []byte(want)) {
		t.Errorf("page: want %q", want)
	}
	if got := Mark("a<b", ""); !bytes.Contains(got, []byte("<title>a&lt;b</title>\n")) {
		t.Errorf("mark: got %s", got)
	}
}

func TestMark(t *testing.T) {
	body := draw.Fill([][]draw.Point{{{X: 30, Y: 30}, {X: 90, Y: 30}, {X: 90, Y: 90}, {X: 30, Y: 90}}},
		draw.Frame{S: 1}, draw.Ink, 1) + "\n"
	golden(t, "mark.svg", Mark("Pinax", body))
}

func TestBlockAt(t *testing.T) {
	if got, want := BlockAt(1680, 720), (draw.Point{X: 1183, Y: 511}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBlockRules(t *testing.T) {
	// At full size, the rules are where Page draws them, to the bit. The width is a
	// variable, as it is in the title block, so that its products are worked out when
	// the program runs, not folded exactly by the compiler.
	w := BlockW
	for _, at := range []draw.Point{{X: 0, Y: 0}, BlockAt(1680, 720), BlockAt(1280, 640), {X: 17, Y: -3}} {
		r := draw.Rect{Min: at, Max: draw.Point{X: at.X + BlockW, Y: at.Y + BlockH}}
		rows, dividers := BlockRules(r)
		if want := [2]float64{at.Y + 80, at.Y + 80 + 58}; rows != want {
			t.Errorf("block at %v: rows %v, want %v", at, rows, want)
		}
		if want := [2]float64{at.X + float64(w*0.29), at.X + float64(w*0.56)}; dividers != want {
			t.Errorf("block at %v: dividers %v, want %v", at, dividers, want)
		}
	}

	// At any other size, they keep their places in proportion.
	r := draw.Rect{Min: draw.Point{X: 512.5, Y: 220.25}, Max: draw.Point{X: 622.5, Y: 268.25}}
	rows, dividers := BlockRules(r)
	for i, c := range []struct{ got, want float64 }{
		{rows[0], 220.25 + 48*80.0/182},
		{rows[1], 220.25 + 48*138.0/182},
		{dividers[0], 512.5 + 110*0.29},
		{dividers[1], 512.5 + 110*0.56},
	} {
		if math.Abs(c.got-c.want) > 1e-9 {
			t.Errorf("110 by 48, rule %d: got %v, want %v", i, c.got, c.want)
		}
	}
}

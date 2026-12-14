// Package lettering sets text in the three faces a Pinax sheet is lettered in, as
// outlines: lettering drawn as outlines looks the same wherever the SVG is shown,
// whatever fonts the viewer has.
//
// The faces are Inter Display SemiBold and Inter Regular, version 4.000, and
// JetBrains Mono Regular, version 2.304, cut down to printable ASCII, and embedded.
// All three are under the SIL Open Font License 1.1, in fonts/OFL-Inter.txt and
// fonts/OFL-JetBrainsMono.txt.
package lettering

import (
	"embed"
	"fmt"
	"math"
	"strings"

	"github.com/mab-go/pinax/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// fontFiles holds the faces. See the README for where they come from and how they
// were cut.
//
//go:embed fonts/*.otf fonts/*.ttf
var fontFiles embed.FS

// Face is one embedded font, ready to turn text into outlines. It is not safe for
// concurrent use: it keeps one sfnt.Buffer, and x/image allows concurrent calls only
// with a Buffer each.
type Face struct {
	font *sfnt.Font
	buf  sfnt.Buffer
}

// load reads the embedded font file called name.
func load(name string) (*Face, error) {
	data, err := fontFiles.ReadFile("fonts/" + name)
	if err != nil {
		return nil, err
	}
	f, err := sfnt.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	return &Face{font: f}, nil
}

// glyph returns the index of r's glyph. Index 0 is the font's stand-in for a missing
// glyph, which would print as a box, so it is an error.
func (f *Face) glyph(r rune) (sfnt.GlyphIndex, error) {
	idx, err := f.font.GlyphIndex(&f.buf, r)
	if err != nil {
		return 0, fmt.Errorf("glyph for %q: %w", r, err)
	}
	if idx == 0 {
		return 0, fmt.Errorf("no glyph for %q", r)
	}
	return idx, nil
}

// advance returns how far r's glyph, idx, moves the pen at ppem.
func (f *Face) advance(r rune, idx sfnt.GlyphIndex, ppem fixed.Int26_6) (float64, error) {
	adv, err := f.font.GlyphAdvance(&f.buf, idx, ppem, font.HintingNone)
	if err != nil {
		return 0, fmt.Errorf("advance for %q: %w", r, err)
	}
	return float64(adv) / 64, nil
}

// ppem returns size in the font's units, pixels per em in 26.6 fixed point.
func ppem(size float64) fixed.Int26_6 {
	return fixed.Int26_6(math.Round(size * 64))
}

// Width returns how far s set at size moves the pen, with tracking added after each
// glyph, the last one included.
func (f *Face) Width(s string, size, tracking float64) (float64, error) {
	em := ppem(size)
	var w float64
	for _, r := range s {
		idx, err := f.glyph(r)
		if err != nil {
			return 0, err
		}
		adv, err := f.advance(r, idx, em)
		if err != nil {
			return 0, err
		}
		w += adv + tracking
	}
	return w, nil
}

// Outline returns SVG path data for s set at size, its baseline starting at (x, y),
// with tracking added after each glyph.
func (f *Face) Outline(s string, size, x, y, tracking float64) (string, error) {
	o, err := f.layout(s, size, x, y, tracking)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	o.write(&b, nil)
	return b.String(), nil
}

// outline is a piece of lettering laid out: every command of its glyphs' outlines, in
// order, each with its points on the page. Its y runs down the page, as SVG's does.
type outline []command

// command is one command of an outline: M, L, Q, or C, and its one, one, two, or
// three points.
type command struct {
	op  byte
	pts []draw.Point
}

// layout lays s out at size, its baseline starting at (x, y), with tracking added after
// each glyph.
func (f *Face) layout(s string, size, x, y, tracking float64) (outline, error) {
	em := ppem(size)
	var o outline
	for _, r := range s {
		idx, err := f.glyph(r)
		if err != nil {
			return nil, err
		}
		segs, err := f.font.LoadGlyph(&f.buf, idx, em, nil)
		if err != nil {
			return nil, fmt.Errorf("load glyph for %q: %w", r, err)
		}
		for _, seg := range segs {
			o = append(o, segment(seg, x, y))
		}
		adv, err := f.advance(r, idx, em)
		if err != nil {
			return nil, err
		}
		x += adv + tracking
	}
	return o, nil
}

// segment returns seg, a segment of a glyph's outline, as a command, its points moved
// by (x, y).
func segment(seg sfnt.Segment, x, y float64) command {
	var c command
	var args []fixed.Point26_6
	switch seg.Op {
	case sfnt.SegmentOpMoveTo:
		c.op, args = 'M', seg.Args[:1]
	case sfnt.SegmentOpLineTo:
		c.op, args = 'L', seg.Args[:1]
	case sfnt.SegmentOpQuadTo:
		c.op, args = 'Q', seg.Args[:2]
	case sfnt.SegmentOpCubeTo:
		c.op, args = 'C', seg.Args[:3]
	}
	c.pts = make([]draw.Point, len(args))
	for j, a := range args {
		// Dividing by 64 is exact here, but the compiler multiplies by 1/64 instead
		// and may fuse that with the sum; round it first, as package draw explains.
		// The segments' y already runs down the page.
		c.pts[j] = draw.Point{X: x + float64(float64(a.X)/64), Y: y + float64(float64(a.Y)/64)}
	}
	return c
}

// write writes o as SVG path data, each point to two decimals, placed by place unless
// place is nil. Each contour is closed: every glyph's outline starts each of its
// contours with M.
func (o outline) write(b *strings.Builder, place func(draw.Point) draw.Point) {
	for i, c := range o {
		if c.op == 'M' && i > 0 {
			b.WriteString("Z")
		}
		b.WriteByte(c.op)
		for j, p := range c.pts {
			if j > 0 {
				b.WriteString(" ")
			}
			if place != nil {
				p = place(p)
			}
			fmt.Fprintf(b, "%.2f %.2f", p.X, p.Y)
		}
	}
	if len(o) > 0 {
		b.WriteString("Z")
	}
}

// Faces are the three faces a sheet is lettered in: Title for the name in the title
// block, Note for its motto, and Mono for everything else.
type Faces struct {
	Title, Note, Mono *Face
}

// Standard loads the three embedded faces: Inter Display SemiBold, Inter Regular, and
// JetBrains Mono Regular.
func Standard() (*Faces, error) {
	var fs Faces
	for _, f := range []struct {
		dst  **Face
		name string
	}{
		{&fs.Title, "InterDisplay-SemiBold.otf"},
		{&fs.Note, "Inter-Regular.otf"},
		{&fs.Mono, "JetBrainsMono-Regular.ttf"},
	} {
		face, err := load(f.name)
		if err != nil {
			return nil, err
		}
		*f.dst = face
	}
	return &fs, nil
}

// Text is one piece of lettering: its face, size and tracking, where its baseline
// starts, whether it is faint, as a caption is, and its color.
type Text struct {
	Face                 *Face
	S                    string
	Size, X, Y, Tracking float64
	Faint                bool
	// Fill is its color. Empty is ink.
	Fill string
}

// Path returns t as one path element, filled with its Fill, and at 70% opacity when
// faint.
func (t Text) Path() (string, error) {
	d, err := t.Face.Outline(t.S, t.Size, t.X, t.Y, t.Tracking)
	if err != nil {
		return "", fmt.Errorf("set %q: %w", t.S, err)
	}
	return element(d, t.fill(), t.Faint), nil
}

// fill returns t's color: its Fill, or ink.
func (t Text) fill() string {
	if t.Fill == "" {
		return draw.Ink
	}
	return t.Fill
}

// element returns path data d as one path element, filled with fill, and at 70%
// opacity when faint.
func element(d, fill string, faint bool) string {
	opacity := ""
	if faint {
		opacity = ` fill-opacity="0.7"`
	}
	return fmt.Sprintf(`<path d="%s" fill="%s"%s/>`, d, fill, opacity)
}

// Shape is a piece of lettering with its glyphs looked up and laid out, ready to be
// placed. Placing it can't fail, so it can be placed inside a draw.Drawing's Add, once
// Fit has chosen the frame.
type Shape struct {
	outline outline
	fill    string
	faint   bool
}

// Shape looks up t's glyphs and lays them out as Path does. It fails on a character
// t's face doesn't have.
func (t Text) Shape() (Shape, error) {
	o, err := t.Face.layout(t.S, t.Size, t.X, t.Y, t.Tracking)
	if err != nil {
		return Shape{}, fmt.Errorf("set %q: %w", t.S, err)
	}
	return Shape{outline: o, fill: t.fill(), faint: t.Faint}, nil
}

// Path returns s as one path element, as Text.Path writes it, with every point of its
// outline placed by m after Text.Path would place it: lettering laid onto a tilted
// face, say. The outline's y runs down, as SVG's does, so an m that turns y up, as
// Then with an Up frame does, turns the letters upside down.
func (s Shape) Path(m draw.Affine) string {
	var b strings.Builder
	s.outline.write(&b, m.At)
	return element(b.String(), s.fill, s.faint)
}

// Set returns every text in ts as Path writes it, each followed by a newline.
func Set(ts []Text) (string, error) {
	var b strings.Builder
	for _, t := range ts {
		p, err := t.Path()
		if err != nil {
			return "", err
		}
		b.WriteString(p)
		b.WriteString("\n")
	}
	return b.String(), nil
}

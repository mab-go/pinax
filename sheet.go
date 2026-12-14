package pinax

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/lettering"
)

// The sheet's geometry.
const (
	// BorderOuter is how far the double border's outer line sits in from the page's
	// edge.
	BorderOuter = 18.0
	// BorderInner is how far its inner line sits in.
	BorderInner = 27.0

	// BlockW is the title block's width.
	BlockW = 470.0
	// BlockH is its height.
	BlockH = 182.0

	// MarginX is how far Fit keeps a drawing from the page's left and right edges.
	MarginX = 70.0
	// MarginY is how far it keeps it from the top and bottom.
	MarginY = 48.0
	// Clearance is how far Fit keeps a drawing's points and edges from the title
	// block.
	Clearance = 22.0

	// MarkTile is the width and height of the mark's tile, in its own units.
	MarkTile = 120.0
)

// BlockAt returns the title block's top left corner on a sheet w by h: the block sits
// in the inner border's lower right corner.
func BlockAt(w, h float64) draw.Point {
	return draw.Point{X: w - BorderInner - BlockW, Y: h - BorderInner - BlockH}
}

// Fit returns the frame that places d as large as it goes on a sheet w by h: inside
// the margins, and Clearance clear of the title block.
func Fit(d *draw.Drawing, w, h float64) draw.Frame {
	at := BlockAt(w, h)
	return d.Fit(
		draw.Rect{Min: draw.Point{X: MarginX, Y: MarginY}, Max: draw.Point{X: w - MarginX, Y: h - MarginY}},
		draw.Rect{Min: at, Max: draw.Point{X: w - BorderInner, Y: h - BorderInner}},
		Clearance)
}

// Page is one sheet, drawn from the bottom up: paper, Body, the double border, the
// title block, Over, and last the paper's darkened edges and grain over all of it, as
// if printed on it. The ids grain and vignette are the sheet's; Defs and Body must
// not use them.
type Page struct {
	Width, Height float64

	// Title is the SVG's title, which screen readers read.
	Title string
	// Faces letter the title block. Nil loads the standard faces.
	Faces *lettering.Faces
	// Defs are the scene's definitions, such as patterns and clip paths, written
	// before the paper's own inside the sheet's <defs>. Each ends in a newline.
	Defs string
	// Body is the drawing, on the paper and under the border.
	Body string
	// Block is what the title block says.
	Block TitleBlock
	// Over is drawn over the title block and under the paper's effects, such as
	// labels on the drawing.
	Over string
}

// effects are the paper's own definitions: its grain and its darkened edges.
const effects = `<filter id="grain" x="0" y="0" width="100%" height="100%">
<feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves="3" seed="11"/>
<feColorMatrix type="matrix" values="0 0 0 0 0.36  0 0 0 0 0.29  0 0 0 0 0.18  0.13 0 0 0 0"/>
</filter>
<radialGradient id="vignette" cx="50%" cy="45%" r="75%">
<stop offset="60%" stop-color="#b89a62" stop-opacity="0"/>
<stop offset="100%" stop-color="#b89a62" stop-opacity="0.22"/>
</radialGradient>
`

// SVG returns the sheet. It fails if a piece of the title block's lettering is wider
// than its space, which ends 9 units short of the rule or the edge to its right, or
// uses a character the faces don't have.
func (p Page) SVG() ([]byte, error) {
	faces := p.Faces
	if faces == nil {
		var err error
		if faces, err = lettering.Standard(); err != nil {
			return nil, err
		}
	}
	w, h := p.Width, p.Height
	at := BlockAt(w, h)
	block, err := p.Block.svg(faces, at.X, at.Y)
	if err != nil {
		return nil, err
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g"`+
		` viewBox="0 0 %g %g">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, "<title>%s</title>\n", escape(p.Title))
	b.WriteString("<defs>\n")
	b.WriteString(p.Defs)
	b.WriteString(effects)
	b.WriteString("</defs>\n")
	fmt.Fprintf(&b, `<rect width="%g" height="%g" fill="%s"/>`+"\n", w, h, draw.Paper)
	b.WriteString(p.Body)
	for _, r := range []struct{ inset, width float64 }{{BorderOuter, 1.6}, {BorderInner, 0.8}} {
		fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" fill="none" stroke="%s"`+
			` stroke-width="%g"/>`+"\n", r.inset, r.inset, w-float64(2*r.inset), h-float64(2*r.inset), draw.Ink, r.width)
	}
	b.WriteString(block)
	b.WriteString(p.Over)
	fmt.Fprintf(&b, `<rect width="%g" height="%g" fill="url(#vignette)"/>`+"\n", w, h)
	fmt.Fprintf(&b, `<rect width="%g" height="%g" filter="url(#grain)"/>`+"\n", w, h)
	b.WriteString("</svg>\n")
	return b.Bytes(), nil
}

// TitleBlock is what the title block says: the name, large; a note under it, such as
// the motto; and three cells along the bottom, such as what the name means and how
// it is said. The captions TITLE and NOTE are fixed.
type TitleBlock struct {
	Name, Note string
	Cells      [3]Cell
}

// Cell is one cell along the bottom of the title block: a small, faint caption, and
// its value.
type Cell struct {
	Caption, Value string
}

// The title block's rows, from the top; how far across its two lower dividers sit;
// and the clear space its lettering keeps before a rule or its edge, as a caption
// keeps after one.
const (
	titleRow = 80.0
	noteRow  = 58.0
	blockPad = 9.0
)

var cellDividers = [2]float64{0.29, 0.56}

// BlockRules returns where the title block's rules are for a block drawn in r, at any
// size: rows are the y of the rule under the name and of the rule under the note, and
// dividers are the x of the two rules that divide the bottom row into its three cells.
// At BlockW by BlockH they are where Page draws them.
func BlockRules(r draw.Rect) (rows, dividers [2]float64) {
	return blockRules(r.Min.X, r.Min.Y, r.Max.X-r.Min.X, r.Max.Y-r.Min.Y)
}

// blockRules returns BlockRules's rows and dividers for a block w by h, its top left
// corner at (x0, y0). A row's height is worked out multiply-first, which at h = BlockH
// is exact, and added to the row above, so that at full size each rule lies exactly
// titleRow, then noteRow, below the one above it.
func blockRules(x0, y0, w, h float64) (rows, dividers [2]float64) {
	rows[0] = y0 + float64(h*titleRow/BlockH)
	rows[1] = rows[0] + float64(h*noteRow/BlockH)
	dividers[0] = x0 + float64(w*cellDividers[0])
	dividers[1] = x0 + float64(w*cellDividers[1])
	return rows, dividers
}

// svg returns the title block with its top left corner at (x0, y0): its frame and
// rules on one line, then each piece of lettering on a line of its own.
func (t TitleBlock) svg(faces *lettering.Faces, x0, y0 float64) (string, error) {
	w, h := BlockW, BlockH
	rows, dividers := blockRules(x0, y0, w, h)

	// The frame and its rules.
	var b strings.Builder
	rule := `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1"/>`
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"`+
		` stroke="%s" stroke-width="1.6"/>`, x0, y0, w, h, draw.Paper, draw.Ink)
	for _, y := range rows {
		fmt.Fprintf(&b, rule, x0, y, x0+w, y, draw.Ink)
	}
	cells := [3]float64{x0, dividers[0], dividers[1]}
	for _, cx := range cells[1:] {
		fmt.Fprintf(&b, rule, cx, rows[1], cx, y0+h, draw.Ink)
	}
	b.WriteString("\n")

	// The lettering: each field's caption small and faint at its top left, and its
	// value below. Each must end blockPad short of the rule or the edge to its right.
	ends := [3]float64{cells[1], cells[2], x0 + w}
	cellY := rows[1]
	fields := []field{
		{lettering.Text{Face: faces.Mono, S: "TITLE", Size: 10, X: x0 + 9, Y: y0 + 16, Tracking: 1.3, Faint: true}, x0 + w},
		{lettering.Text{Face: faces.Title, S: t.Name, Size: 52, X: x0 + 20, Y: y0 + 68, Tracking: 10}, x0 + w},
		{lettering.Text{Face: faces.Mono, S: "NOTE", Size: 10, X: x0 + 9, Y: y0 + titleRow + 15, Tracking: 1.3, Faint: true}, x0 + w},
		{lettering.Text{Face: faces.Note, S: t.Note, Size: 25, X: x0 + 20, Y: y0 + titleRow + 43}, x0 + w},
	}
	for i, c := range t.Cells {
		fields = append(fields,
			field{lettering.Text{Face: faces.Mono, S: c.Caption, Size: 10, X: cells[i] + 9, Y: cellY + 15, Tracking: 1.3, Faint: true}, ends[i]},
			field{lettering.Text{Face: faces.Mono, S: c.Value, Size: 16, X: cells[i] + 20, Y: y0 + h - 10}, ends[i]})
	}
	ts := make([]lettering.Text, len(fields))
	for i, f := range fields {
		if err := f.fits(); err != nil {
			return "", fmt.Errorf("title block: %w", err)
		}
		ts[i] = f.Text
	}
	set, err := lettering.Set(ts)
	if err != nil {
		return "", err
	}
	return b.String() + set, nil
}

// field is one piece of the title block's lettering, and where its space ends: at the
// rule or the edge to its right.
type field struct {
	lettering.Text
	end float64
}

// fits returns an error unless f's lettering ends blockPad or more short of the end
// of its space. Its width doesn't count the tracking after its last glyph, which
// leaves no ink.
func (f field) fits() error {
	width, err := f.Face.Width(f.S, f.Size, f.Tracking)
	if err != nil {
		return fmt.Errorf("%q: %w", f.S, err)
	}
	if f.S != "" {
		width -= f.Tracking
	}
	if room := f.end - blockPad - f.X; width > room {
		return fmt.Errorf("%q is %.1f wide, but its space is %.1f", f.S, width, room)
	}
	return nil
}

// Mark returns a mark: body drawn on a tile of the sheet's paper, MarkTile across
// with rounded corners, shown at 512 pixels. The title is the SVG's, which screen
// readers read.
func Mark(title, body string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512"`+
		` viewBox="0 0 %g %g">`+"\n", MarkTile, MarkTile)
	fmt.Fprintf(&b, "<title>%s</title>\n", escape(title))
	fmt.Fprintf(&b, `<rect width="%g" height="%g" rx="16" fill="%s"/>`+"\n", MarkTile,
		MarkTile, draw.Paper)
	b.WriteString(body)
	b.WriteString("</svg>\n")
	return b.Bytes()
}

// escape makes s safe as an element's text.
var escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace

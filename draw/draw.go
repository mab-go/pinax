// Package draw is what a Pinax sheet is drawn with: points, frames that place a
// drawing on the page, the SVG elements a drawing is made of, and a Drawing that
// records them until it is known where on the page they go.
//
// Every element is written the same way each time it is given the same input, so a
// program that draws with this package writes the same bytes on every run, on every
// CPU. Go may compile x + y*z as one fused multiply-add, which rounds once instead of
// twice, on CPUs that have one; so this package writes x + float64(y*z), which the Go
// specification says rounds the product first. It may fuse a product with a sum in a
// later statement too, so a product that may reach a sum is rounded where it is
// computed. A program that computes its own coordinates should do the same.
package draw

import (
	"fmt"
	"strings"
)

// The palette and the line weights every sheet uses, and the drafting dashes.
const (
	// Ink is the color of lines and lettering.
	Ink = "#23282a"
	// Paper is the color of the sheet.
	Paper = "#f4ecd9"

	// Thick is the weight of an outline.
	Thick = 2.3
	// Thin is the weight of an edge inside an outline.
	Thin = 1.1
	// Hair is the weight of center lines, hatching, and shading.
	Hair = 0.75

	// CenterLine is the dash of a center line: long dash and short.
	CenterLine = "26 6 5 6"
	// Hidden is the dash of an edge behind a surface.
	Hidden = "7 4"
)

// Point is a point in a drawing's own space, or on the page.
type Point struct{ X, Y float64 }

// Rect is the rectangle from Min to Max.
type Rect struct{ Min, Max Point }

// Frame places a drawing on the page: scaled by S, its origin at (X, Y). With Up, the
// drawing's y runs up the page, as in an elevation; otherwise it runs down, as SVG's
// does.
type Frame struct {
	S, X, Y float64
	Up      bool
}

// At returns where f puts p on the page.
func (f Frame) At(p Point) Point {
	// Each product is rounded before the sum, so that no CPU fuses the two into one
	// multiply-add, which rounds differently; see fused_test.go.
	if f.Up {
		return Point{f.X + float64(f.S*p.X), f.Y - float64(f.S*p.Y)}
	}
	return Point{f.X + float64(f.S*p.X), f.Y + float64(f.S*p.Y)}
}

// Affine places a point by a general linear map and a move, as SVG's
// matrix(a b c d e f) does: p goes to (A*p.X + C*p.Y + E, B*p.X + D*p.Y + F). Unlike
// a Frame it can rotate and shear, as laying a flat thing onto a tilted face in a
// projection needs. Affine{A: 1, D: 1} leaves a point where it is.
type Affine struct{ A, B, C, D, E, F float64 }

// At returns where m puts p.
func (m Affine) At(p Point) Point {
	// Each product is rounded before the sum, as in Frame.At.
	return Point{
		X: float64(m.A*p.X) + float64(m.C*p.Y) + m.E,
		Y: float64(m.B*p.X) + float64(m.D*p.Y) + m.F,
	}
}

// Then returns the placement that applies m, then f.
func (m Affine) Then(f Frame) Affine {
	sy := f.S
	if f.Up {
		sy = -f.S
	}
	return Affine{
		A: f.S * m.A, B: sy * m.B,
		C: f.S * m.C, D: sy * m.D,
		E: f.X + float64(f.S*m.E), F: f.Y + float64(sy*m.F),
	}
}

// Points renders ps, placed by f, as an SVG points list, each coordinate to one
// decimal.
func Points(ps []Point, f Frame) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		q := f.At(p)
		out[i] = fmt.Sprintf("%.1f,%.1f", q.X, q.Y)
	}
	return strings.Join(out, " ")
}

// Polygon returns the outline ps, placed by f, filled with fill, and stroked unless
// stroke is empty. attrs, when it isn't empty, starts with a space and goes last.
func Polygon(ps []Point, f Frame, fill, stroke string, width float64, attrs string) string {
	s := fmt.Sprintf(`<polygon points="%s" fill="%s"`, Points(ps, f), fill)
	if stroke != "" {
		s += fmt.Sprintf(` stroke="%s" stroke-width="%g" stroke-linejoin="round"`, stroke, width)
	}
	return s + attrs + "/>"
}

// Polyline returns the path through ps, placed by f, stroked and unfilled, dashed by
// dash unless it is empty.
func Polyline(ps []Point, f Frame, stroke string, width float64, dash string) string {
	s := fmt.Sprintf(`<polyline points="%s" fill="none" stroke="%s" stroke-width="%g"`+
		` stroke-linecap="round" stroke-linejoin="round"`, Points(ps, f), stroke, width)
	if dash != "" {
		s += fmt.Sprintf(` stroke-dasharray="%s"`, dash)
	}
	return s + "/>"
}

// Fill returns every outline in outlines, placed by f, filled as one path, so that
// where they overlap they aren't filled twice. An opacity under 1 is written out.
func Fill(outlines [][]Point, f Frame, color string, opacity float64) string {
	var b strings.Builder
	for _, ps := range outlines {
		b.WriteString("M")
		b.WriteString(strings.ReplaceAll(Points(ps, f), " ", "L"))
		b.WriteString("Z")
	}
	s := fmt.Sprintf(`<path d="%s" fill="%s"`, b.String(), color)
	if opacity < 1 {
		s += fmt.Sprintf(` fill-opacity="%g"`, opacity)
	}
	return s + "/>"
}

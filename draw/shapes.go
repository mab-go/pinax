package draw

import "math"

// Circle returns n points around c, r from it, starting on the x axis: an outline for
// Polygon, which closes it. With n under 1 it returns nil.
func Circle(c Point, r float64, n int) []Point {
	if n < 1 {
		return nil
	}
	ps := make([]Point, n)
	for i := range ps {
		a := 2 * math.Pi * float64(i) / float64(n)
		ps[i] = Point{X: c.X + float64(r*math.Cos(a)), Y: c.Y + float64(r*math.Sin(a))}
	}
	return ps
}

// Arrowhead returns a triangle pointing at tip along the line from from: its point at
// tip, then the two corners of its base, length back toward from and width across. If
// tip and from are the same point it returns nil.
func Arrowhead(tip, from Point, length, width float64) []Point {
	dx, dy := tip.X-from.X, tip.Y-from.Y
	// math.Hypot would fuse inside Go's own arm64 code; this rounds the same on every
	// CPU.
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	if l == 0 {
		return nil
	}
	ux, uy := dx/l, dy/l
	bx, by := tip.X-float64(length*ux), tip.Y-float64(length*uy)
	half := width / 2
	hx, hy := float64(half*uy), float64(half*ux)
	return []Point{tip, {X: bx + hx, Y: by - hy}, {X: bx - hx, Y: by + hy}}
}

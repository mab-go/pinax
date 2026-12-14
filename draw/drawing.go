package draw

import (
	"math"
	"slices"
	"strings"
)

// Drawing records what is drawn before it is known where on the page it goes. Each
// element renders itself once a Frame places it, and the drawing keeps every point and
// edge it is given, to find the largest place for itself. It copies the points it is
// given. It is not safe for concurrent use.
type Drawing struct {
	items []func(Frame) string
	pts   []Point
	edges [][2]Point
}

// Polygon records the outline ps, filled with fill, and stroked unless stroke is
// empty, as the function Polygon writes it.
func (d *Drawing) Polygon(ps []Point, fill, stroke string, width float64, attrs string) {
	ps = slices.Clone(ps)
	d.extend(ps, true)
	d.items = append(d.items, func(f Frame) string {
		return Polygon(ps, f, fill, stroke, width, attrs)
	})
}

// Polyline records the path through ps, dashed by dash unless it is empty, as the
// function Polyline writes it.
func (d *Drawing) Polyline(ps []Point, stroke string, width float64, dash string) {
	ps = slices.Clone(ps)
	d.extend(ps, false)
	d.items = append(d.items, func(f Frame) string {
		return Polyline(ps, f, stroke, width, dash)
	})
}

// Line records the straight line from a to b.
func (d *Drawing) Line(a, b Point, stroke string, width float64) {
	d.Polyline([]Point{a, b}, stroke, width, "")
}

// Add records any other element: item renders it once a Frame places it, and pts are
// how far it reaches. Fit keeps its points, but not the edges between them, clear of
// what it avoids.
func (d *Drawing) Add(item func(Frame) string, pts ...Point) {
	d.pts = append(d.pts, pts...)
	d.items = append(d.items, item)
}

// extend counts ps in the drawing's extent, with the edges between them, and the edge
// back to the first when closed.
func (d *Drawing) extend(ps []Point, closed bool) {
	d.pts = append(d.pts, ps...)
	for i := 1; i < len(ps); i++ {
		d.edges = append(d.edges, [2]Point{ps[i-1], ps[i]})
	}
	if closed && len(ps) > 2 {
		d.edges = append(d.edges, [2]Point{ps[len(ps)-1], ps[0]})
	}
}

// SVG renders every element, in the order they were recorded, placed by f, each
// followed by a newline.
func (d *Drawing) SVG(f Frame) string {
	var b strings.Builder
	for _, item := range d.items {
		b.WriteString(item(f))
		b.WriteString("\n")
	}
	return b.String()
}

// Fit returns the frame, y down, that places the drawing as large as it goes inside
// area, with no point or edge inside avoid grown by margin on every side; a point on
// that boundary is outside it. It starts at the largest scale that fits area, and
// shrinks it 1% a step; at each scale it tries the center first, then positions
// further left and up, for a sheet whose title block sits at its lower right. Once
// the scale is under 1% of where it started it gives up, and returns the first
// position it tries, in the center. A drawing with no extent, or an area with no
// width or height, gets a scale of 1 at area's top left corner.
func (d *Drawing) Fit(area, avoid Rect, margin float64) Frame {
	reach, ok := d.extent()
	bw, bh := area.Max.X-area.Min.X, area.Max.Y-area.Min.Y
	if !ok || bw <= 0 || bh <= 0 {
		return Frame{S: 1, X: area.Min.X, Y: area.Min.Y}
	}

	// Start at the largest scale that fits area, avoid or not, and shrink it a step at
	// a time until one of the positions keeps the drawing clear.
	s := math.Min(bw/(reach.Max.X-reach.Min.X), bh/(reach.Max.Y-reach.Min.Y))
	least := s / 100
	for s >= least {
		for _, fx := range []float64{0.5, 0.4, 0.3, 0.2, 0.1, 0} {
			for _, fy := range []float64{0.5, 0.3, 0} {
				if f := place(area, reach, s, fx, fy); d.clear(f, avoid, margin) {
					return f
				}
			}
		}
		s *= 0.99
	}
	return place(area, reach, s, 0.5, 0.5)
}

// extent returns the box the drawing's points reach across, and whether they reach
// across any: false if it has no points, or has them all at one place.
func (d *Drawing) extent() (Rect, bool) {
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, p := range d.pts {
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	reach := Rect{Min: Point{X: minX, Y: minY}, Max: Point{X: maxX, Y: maxY}}
	return reach, len(d.pts) > 0 && (maxX != minX || maxY != minY)
}

// place returns the frame that draws a drawing reaching across reach at scale s in
// area, with fx of the room it leaves across area to its left and fy of the room it
// leaves down area above it. Each product is rounded before the sum, as in Frame.At.
func place(area, reach Rect, s, fx, fy float64) Frame {
	bw, bh := area.Max.X-area.Min.X, area.Max.Y-area.Min.Y
	return Frame{S: s,
		X: area.Min.X + float64((bw-float64(s*(reach.Max.X-reach.Min.X)))*fx) - float64(s*reach.Min.X),
		Y: area.Min.Y + float64((bh-float64(s*(reach.Max.Y-reach.Min.Y)))*fy) - float64(s*reach.Min.Y)}
}

// clear reports whether every point and edge of the drawing, placed by f, stays more
// than margin away from avoid.
func (d *Drawing) clear(f Frame, avoid Rect, margin float64) bool {
	x0, y0 := avoid.Min.X-margin, avoid.Min.Y-margin
	x1, y1 := avoid.Max.X+margin, avoid.Max.Y+margin
	for _, p := range d.pts {
		q := f.At(p)
		if x0 < q.X && q.X < x1 && y0 < q.Y && q.Y < y1 {
			return false
		}
	}
	for _, e := range d.edges {
		if crosses(f.At(e[0]), f.At(e[1]), x0, y0, x1, y1) {
			return false
		}
	}
	return true
}

// crosses reports whether the segment from p to q passes through the inside of the
// box from (x0, y0) to (x1, y1). A segment that only touches its edge doesn't. It
// clips the segment to each side of the box in turn (Liang and Barsky's method) and
// reports whether any of it is left.
func crosses(p, q Point, x0, y0, x1, y1 float64) bool {
	t0, t1 := 0.0, 1.0
	dx, dy := q.X-p.X, q.Y-p.Y
	for _, side := range [4][2]float64{{-dx, p.X - x0}, {dx, x1 - p.X}, {-dy, p.Y - y0}, {dy, y1 - p.Y}} {
		toward, room := side[0], side[1]
		if toward == 0 {
			// Parallel to this side: inside its half of the plane, or never.
			if room <= 0 {
				return false
			}
			continue
		}
		t := room / toward
		if toward < 0 {
			if t > t1 {
				return false
			}
			t0 = max(t0, t)
		} else {
			if t < t0 {
				return false
			}
			t1 = min(t1, t)
		}
	}
	return t0 < t1
}

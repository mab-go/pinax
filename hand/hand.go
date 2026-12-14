// Package hand draws marks that look made by hand, from exact geometry: lines that
// waver and run past their ends, circles that overrun where they began, capitals
// scrawled as a quick hand writes them, and a signature. A Hand is seeded, so a
// program draws the same marks every run, on every CPU, as the rest of Pinax does.
// Like SVG's, its y runs down.
//
// Its marks are points, drawn with package draw's Polyline like any other line.
package hand

import (
	"fmt"
	"math"

	"github.com/mab-go/pinax/draw"
)

// Hand is one hand. The same seed draws the same marks, and each call moves its
// sequence on, so the same calls in the same order draw the same. Its fields can be
// changed between calls. The zero Hand is a steady one, seeded 0, that neither
// wavers nor overshoots; New returns one that does both, at a banner's scale. It is
// not safe for concurrent use.
type Hand struct {
	// Waver is how far a line strays from true, at most, in the drawing's units.
	Waver float64
	// Overshoot is how far a line runs past each end, at most.
	Overshoot float64
	// Step is how far apart a line's points are along it. Zero is 7.
	Step float64

	state uint64
}

// New returns a hand seeded by seed, any seed, with Waver 1.75, Overshoot 9, and
// Step 7: quick, sure marks at a banner's scale, a thousand or more units across.
func New(seed uint64) *Hand {
	return &Hand{Waver: 1.75, Overshoot: 9, Step: 7, state: seed}
}

// next returns the next number in the hand's sequence, from -1 up to but not
// including 1. The sequence is splitmix64: integers only, so the same on every CPU,
// any seed, and well mixed from its first number.
func (h *Hand) next() float64 {
	h.state += 0x9e3779b97f4a7c15
	z := h.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z ^= z >> 31
	// The top 53 bits, scaled to [0, 2) and moved down by 1; both steps are exact.
	return float64(float64(z>>11)*0x1p-52) - 1
}

// Line returns a line from a to b as a hand draws it: running past each end by between
// a third of Overshoot and all of it, and straying from true by up to Waver. Drawn
// twice, it looks scratched. From a to a it is the one point a. It panics if Step is
// negative or not a number.
func (h *Hand) Line(a, b draw.Point) []draw.Point {
	step := h.Step
	if step == 0 {
		step = 7
	}
	if !(step > 0) {
		panic(fmt.Sprintf("hand: Step is %v; it must be more than 0, or 0 for 7", h.Step))
	}
	dx, dy := b.X-a.X, b.Y-a.Y
	// math.Hypot would fuse inside Go's own arm64 code; this rounds the same on every
	// CPU.
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	if l == 0 {
		return []draw.Point{a}
	}
	ux, uy := dx/l, dy/l
	from, to := -h.past(), l+h.past()

	// The drift keeps 0.6 of itself and adds up to 0.4 of Waver, so it never strays
	// more than Waver.
	var ps []draw.Point
	drift := 0.0
	for s := from; s < to; s += step {
		drift = float64(0.6*drift) + float64(float64(0.4*h.Waver)*h.next())
		ps = append(ps, draw.Point{
			X: a.X + float64(ux*s) - float64(uy*drift),
			Y: a.Y + float64(uy*s) + float64(ux*drift),
		})
	}
	return append(ps, draw.Point{X: a.X + float64(ux*to), Y: a.Y + float64(uy*to)})
}

// past returns how far a line runs past one of its ends: between a third of Overshoot
// and all of it.
func (h *Hand) past() float64 {
	return float64(h.Overshoot * (2 + h.next()) / 3)
}

// Circle returns a circle about c, r from it, as a hand draws it, in 111 points:
// starting anywhere, and going a little past where it started, where it may cross its
// start, as a hand's does; straying from true by up to twice Waver. With r zero or
// less it is the one point c.
func (h *Hand) Circle(c draw.Point, r float64) []draw.Point {
	if !(r > 0) {
		return []draw.Point{c}
	}
	const (
		steps = 110
		sweep = 2*math.Pi + 0.18 // a whole turn, and a little more
	)
	start := float64(h.next() * math.Pi)
	ps := make([]draw.Point, 0, steps+1)

	// The drift keeps 0.7 of itself and adds up to 0.3 of Waver, so it strays up to
	// Waver; a slow wobble of three lobes adds up to 0.7 of it.
	drift := 0.0
	for i := range steps + 1 {
		a := start + float64(sweep*float64(i)/steps)
		drift = float64(0.7*drift) + float64(float64(0.3*h.Waver)*h.next())
		rr := r + drift + float64(float64(0.7*h.Waver)*math.Sin(float64(3*a)+1))
		ps = append(ps, draw.Point{X: c.X + float64(rr*math.Cos(a)), Y: c.Y + float64(rr*math.Sin(a))})
	}
	return ps
}

// Signature returns a signature width wide, starting at (x, y) on the middle of its
// line, with y running down: a flourish, and the stroke under it. It belongs to no one.
func (h *Hand) Signature(x, y, width float64) [][]draw.Point {
	// The flourish is a loop that rises and falls, 94 units wide at its own scale.
	k := width / 94
	shake := h.Waver / 4
	jitter := func(p draw.Point) draw.Point {
		return draw.Point{X: p.X + float64(shake*h.next()), Y: p.Y + float64(shake*h.next())}
	}
	flourish := make([]draw.Point, 0, 91)
	for i := range 91 {
		t := float64(i) / 90
		loop := math.Sin(float64(2 * math.Pi * 4.2 * t))
		swell := math.Sin(float64(2 * math.Pi * 2.6 * t))
		turn := math.Sin(float64(2*math.Pi*4.2*t) + 1.2)
		flourish = append(flourish, jitter(draw.Point{
			X: x + float64(78*k*t) + float64(5*k*loop),
			Y: y - float64(7*k*swell*(1-float64(0.6*t))) - float64(5*k*turn),
		}))
	}
	under := []draw.Point{
		jitter(draw.Point{X: x + float64(8*k), Y: y + float64(10*k)}),
		jitter(draw.Point{X: x + float64(40*k), Y: y + float64(8.5*k)}),
		jitter(draw.Point{X: x + float64(94*k), Y: y + float64(9.5*k)}),
	}
	return [][]draw.Point{flourish, under}
}

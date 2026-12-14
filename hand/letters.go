package hand

import (
	"fmt"
	"math"

	"github.com/mab-go/pinax/draw"
)

// Letter returns the strokes of the capital c, scrawled size tall, its baseline's left
// end at (x, y), with y running down. It knows A to Z; any other rune is an error.
func (h *Hand) Letter(c rune, x, y, size float64) ([][]draw.Point, error) {
	strokes, _, ok := skeleton(c)
	if !ok {
		return nil, fmt.Errorf("hand: no letter for %q; a hand scrawls A to Z", c)
	}
	// The skeleton's box is one unit wide and one tall, its top at 0; a letter is nine
	// thirteenths of its size wide.
	wide := float64(9*size) / 13
	shake := float64(0.4 * h.Waver)
	out := make([][]draw.Point, len(strokes))
	for i, s := range strokes {
		out[i] = make([]draw.Point, len(s))
		for j, p := range s {
			out[i][j] = draw.Point{
				X: x + float64(p.X*wide) + float64(shake*h.next()),
				Y: y - size + float64(p.Y*size) + float64(shake*h.next()),
			}
		}
	}
	return out, nil
}

// Word returns the strokes of s, a letter at a time from (x, y), a space as a gap.
func (h *Hand) Word(s string, x, y, size float64) ([][]draw.Point, error) {
	wide := float64(9*size) / 13
	var out [][]draw.Point
	for _, c := range s {
		if c == ' ' {
			x += float64(0.8 * wide)
			continue
		}
		strokes, err := h.Letter(c, x, y, size)
		if err != nil {
			return nil, fmt.Errorf("word %q: %w", s, err)
		}
		out = append(out, strokes...)
		_, width, _ := skeleton(c)
		x += float64((width + 0.4) * wide)
	}
	return out, nil
}

// skeleton returns the strokes of the capital c in a box one unit wide and one tall,
// its top at 0, as fresh slices; how wide the letter is in that box; and whether
// there is such a letter. A stroke may run a little past the box, as a hand's does.
func skeleton(c rune) (strokes [][]draw.Point, width float64, ok bool) {
	p := func(xys ...float64) []draw.Point {
		ps := make([]draw.Point, len(xys)/2)
		for i := range ps {
			ps[i] = draw.Point{X: xys[2*i], Y: xys[2*i+1]}
		}
		return ps
	}
	width = 1
	switch c {
	case 'A':
		strokes = [][]draw.Point{
			p(0, 1, 0.27, 0.45, 0.5, -0.04, 0.73, 0.45, 1.04, 1.06),
			p(0.12, 0.64, 0.9, 0.6),
		}
	case 'B':
		strokes = [][]draw.Point{
			p(0, -0.05, 0, 1.05),
			p(0, 0, 0.5, 0, 0.72, 0.1, 0.76, 0.3, 0.58, 0.47, 0, 0.5),
			p(0, 0.5, 0.62, 0.5, 0.86, 0.64, 0.86, 0.86, 0.6, 1, 0, 1),
		}
	case 'C':
		strokes = [][]draw.Point{arc(0.58, 0.52, 0.52, 40, 325)}
	case 'D':
		strokes = [][]draw.Point{
			p(0, -0.03, 0, 1.04),
			p(0, 0, 0.45, 0, 0.8, 0.15, 0.92, 0.5, 0.8, 0.85, 0.45, 1, 0, 1),
		}
	case 'E':
		strokes = [][]draw.Point{
			p(0.9, 0, 0, 0, 0, 1, 0.92, 1.02),
			p(0, 0.5, 0.7, 0.48),
		}
	case 'F':
		strokes = [][]draw.Point{
			p(0.92, 0, 0, 0, 0, 1.05),
			p(0, 0.5, 0.7, 0.48),
		}
	case 'G':
		strokes = [][]draw.Point{
			arc(0.55, 0.5, 0.5, 40, 330),
			p(0.55, 0.56, 1, 0.56, 1, 1),
		}
	case 'H':
		strokes = [][]draw.Point{
			p(0, -0.02, 0, 1.03),
			p(1, -0.03, 1, 1.02),
			p(0, 0.5, 1, 0.48),
		}
	case 'I':
		width = 0.7
		strokes = [][]draw.Point{
			p(0.35, -0.02, 0.35, 1.03),
			p(0, 0, 0.7, 0),
			p(0, 1, 0.7, 1),
		}
	case 'J':
		strokes = [][]draw.Point{
			p(0.25, 0, 0.95, 0),
			p(0.75, 0, 0.75, 0.75, 0.62, 0.95, 0.4, 1, 0.15, 0.92, 0.02, 0.75),
		}
	case 'K':
		strokes = [][]draw.Point{
			p(0, -0.02, 0, 1.03),
			p(0.95, 0, 0, 0.58),
			p(0.3, 0.4, 1, 1.03),
		}
	case 'L':
		strokes = [][]draw.Point{p(0, -0.03, 0, 1, 0.9, 1.02)}
	case 'M':
		width = 1.1
		strokes = [][]draw.Point{p(0, 1.03, 0.02, 0, 0.55, 0.75, 1.08, 0, 1.1, 1.03)}
	case 'N':
		strokes = [][]draw.Point{p(0, 1.03, 0, -0.02, 0.95, 1.02, 0.95, -0.03)}
	case 'O':
		strokes = [][]draw.Point{arc(0.55, 0.55, 0.52, 100, 480)}
	case 'P':
		strokes = [][]draw.Point{p(0, 1.04, 0, 0, 0.55, 0, 0.85, 0.12, 0.88, 0.3, 0.7, 0.48, 0, 0.5)}
	case 'Q':
		strokes = [][]draw.Point{
			arc(0.55, 0.55, 0.52, 100, 480),
			p(0.6, 0.7, 1.05, 1.08),
		}
	case 'R':
		strokes = [][]draw.Point{
			p(0, 1.04, 0, 0, 0.55, 0, 0.85, 0.12, 0.88, 0.3, 0.7, 0.48, 0, 0.5),
			p(0.35, 0.5, 0.95, 1.04),
		}
	case 'S':
		strokes = [][]draw.Point{p(0.92, 0.12, 0.7, 0, 0.3, 0, 0.06, 0.13, 0.08, 0.35, 0.5, 0.5,
			0.9, 0.64, 0.95, 0.86, 0.72, 1, 0.28, 1, 0.02, 0.88)}
	case 'T':
		strokes = [][]draw.Point{
			p(0, 0, 1, -0.02),
			p(0.5, 0, 0.5, 1.04),
		}
	case 'U':
		strokes = [][]draw.Point{p(0, -0.03, 0, 0.7, 0.12, 0.92, 0.45, 1, 0.8, 0.92, 0.95, 0.7, 0.95, -0.03)}
	case 'V':
		strokes = [][]draw.Point{p(0, -0.03, 0.5, 1.03, 1, -0.04)}
	case 'W':
		width = 1.12
		strokes = [][]draw.Point{p(0, -0.03, 0.25, 1.03, 0.55, 0.25, 0.85, 1.03, 1.12, -0.04)}
	case 'X':
		strokes = [][]draw.Point{
			p(0, -0.02, 1, 1.04),
			p(1, -0.03, 0, 1.03),
		}
	case 'Y':
		strokes = [][]draw.Point{
			p(0, -0.03, 0.5, 0.5, 1, -0.04),
			p(0.5, 0.5, 0.5, 1.04),
		}
	case 'Z':
		strokes = [][]draw.Point{p(0.02, 0, 0.95, 0, 0, 1, 1, 1.02)}
	default:
		return nil, 0, false
	}
	return strokes, width, true
}

// arc returns points along the ellipse about (cx, 0.5), halfway down a letter, with
// radii rx and ry, every 25 degrees from the angle from to the angle to,
// counterclockwise as the letter is seen, with y running down.
func arc(cx, rx, ry, from, to float64) []draw.Point {
	var ps []draw.Point
	for a := from; a <= to; a += 25 {
		t := float64(a*math.Pi) / 180
		ps = append(ps, draw.Point{X: cx + float64(rx*math.Cos(t)), Y: 0.5 - float64(ry*math.Sin(t))})
	}
	return ps
}

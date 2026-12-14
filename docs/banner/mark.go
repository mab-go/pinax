package main

import (
	"strings"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/hand"
)

// markSeed is the seed of the mark's hand, which draws its draft the same every run.
const markSeed = 0x51ed270b

// mark is the banner in small, on the mark's tile, MarkTile across: the wax tablet
// with its draft at lower left, and the blueprint lifted off it at upper right, its
// shadow on the tablet.
func mark() string {
	id := draw.Frame{S: 1}
	var b strings.Builder
	add := func(s string) { b.WriteString(s + "\n") }

	// The tablet: a wooden rim round dark wax, and the draft scratched into it, a
	// little smaller than the hand drew it.
	add(draw.Polygon(box(10, 44, 74, 106), id, wood, draw.Ink, 2.6, ""))
	add(draw.Polygon(box(16, 50, 68, 100), id, wax, draw.Ink, 1.1, ""))
	h := hand.New(markSeed)
	a, bb, c := euclid(26, 88, 30)
	for _, ps := range [][]draw.Point{h.Line(a, bb), h.Line(a, c), h.Line(bb, c)} {
		for i, p := range ps {
			ps[i] = draw.Point{X: a.X + float64((p.X-a.X)*0.9), Y: a.Y + float64((p.Y-a.Y)*0.9)}
		}
		add(draw.Polyline(ps, id, scratch, 2.4, ""))
	}

	// The blueprint's shadow, and the blueprint: its border, its title block, and the
	// figure drawn clean.
	add(draw.Polygon(box(48, 18, 112, 76), id, draw.Ink, "", 0, ` fill-opacity="0.22"`))
	add(draw.Polygon(box(44, 14, 108, 72), id, blue, draw.Ink, 2.6, ""))
	add(draw.Polygon(box(48, 18, 104, 68), id, "none", draw.Paper, 1.2, ""))
	add(draw.Polygon(box(80, 56, 101, 65), id, draw.Paper, "", 0, ""))
	a, bb, c = euclid(54, 50, 22)
	add(draw.Polygon([]draw.Point{a, bb, c}, id, "none", draw.Paper, 3, ""))
	return b.String()
}

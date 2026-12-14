package pinax_test

import (
	"bytes"
	"fmt"

	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/draw"
)

// A banner program records its drawing, fits it on the sheet beside the title block,
// and puts both on a page. Its main hands the page to pinax.Main, which writes it, or
// with -check fails if the committed file is stale:
//
//	pinax.Main(pinax.File{Name: "banner.svg", Draw: func() ([]byte, error) { return banner(1680, 720) }})
func Example() {
	banner := func(w, h float64) ([]byte, error) {
		var d draw.Drawing
		d.Polygon([]draw.Point{{X: 0, Y: 0}, {X: 60, Y: 0}, {X: 60, Y: 40}, {X: 0, Y: 40}},
			draw.Paper, draw.Ink, draw.Thick, "")
		d.Polyline([]draw.Point{{X: 30, Y: -6}, {X: 30, Y: 46}}, draw.Ink, draw.Hair, draw.CenterLine)
		return pinax.Page{
			Width:  w,
			Height: h,
			Title:  "Pinax: Speak the idea. Sign the sheet.",
			Body:   d.SVG(pinax.Fit(&d, w, h)),
			Block: pinax.TitleBlock{
				Name: "PINAX",
				Note: "Speak the idea. Sign the sheet.",
				Cells: [3]pinax.Cell{
					{Caption: "MEANS", Value: "tablet"},
					{Caption: "ALSO", Value: "a register"},
					{Caption: "SAY", Value: "PIN-aks"},
				},
			},
		}.SVG()
	}

	svg, err := banner(1680, 720)
	if err != nil {
		fmt.Println(err)
		return
	}
	first, _, _ := bytes.Cut(svg, []byte("\n"))
	fmt.Println(string(first))
	// Output: <svg xmlns="http://www.w3.org/2000/svg" width="1680" height="720" viewBox="0 0 1680 720">
}

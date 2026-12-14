// Command banner draws Pinax's own banner, with Pinax: a figure drafted by hand in a
// wax tablet on a pile of boards, and the same figure lifted off it, up and across,
// drawn clean on a blueprint and signed. Speak the idea. Sign the sheet.
//
// It writes banner.svg, for the top of the repository's README, social.svg, for its
// social preview, and mark.svg, the drawing in small, into the directory -out names.
// With -check it writes nothing, and fails if any file there differs from what it
// would write.
package main

import (
	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/lettering"
)

func main() {
	pinax.Main(
		pinax.File{Name: "banner.svg", Draw: func() ([]byte, error) { return sheet(1680, 720) }},
		pinax.File{Name: "social.svg", Draw: func() ([]byte, error) { return sheet(1280, 640) }},
		pinax.File{Name: "mark.svg", Draw: func() ([]byte, error) { return pinax.Mark("Pinax", mark()), nil }},
	)
}

// block is what the title block says.
var block = pinax.TitleBlock{
	Name: "PINAX",
	Note: "Speak the idea. Sign the sheet.",
	Cells: [3]pinax.Cell{
		{Caption: "MEANS", Value: "tablet"},
		{Caption: "ALSO", Value: "a register"},
		{Caption: "SAY", Value: "PIN-aks"},
	},
}

// sheet returns the scene on a sheet w by h, as large as it goes.
func sheet(w, h float64) ([]byte, error) {
	faces, err := lettering.Standard()
	if err != nil {
		return nil, err
	}
	d, err := scene(faces)
	if err != nil {
		return nil, err
	}
	return pinax.Page{
		Width:  w,
		Height: h,
		Title: "Pinax: Speak the idea. Sign the sheet. A figure drafted by hand in a wax tablet," +
			" lifted off it onto a blueprint, drawn clean, and signed.",
		Faces: faces,
		Body:  d.SVG(pinax.Fit(d, w, h)),
		Block: block,
	}.SVG()
}

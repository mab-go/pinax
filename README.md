![Pinax: Speak the idea. Sign the sheet. A geometric figure scratched by hand in a dark
wax tablet on a pile of boards, and a board lifted off the pile, the same figure drawn
clean on its blueprint face and signed.](docs/banner/banner.svg)

# Pinax

*Speak the idea. Sign the sheet.*

Pinax is a Go library for drawing a repository's banner, social preview, and mark as
SVG, in one look: a drawing on a sheet of paper, with a double border, a title block,
grain, and darkened edges. Each repository draws its own idea; Pinax gives every one of
them the same sheet, so that they read as a set.

A *pinax* (Greek πίναξ, plural *pinakes*) is a board or tablet, often a painted one; it
also came to mean a list or register. Say it PIN-aks.

## Packages

| Package | Holds |
|---|---|
| `github.com/mab-go/pinax` | The harness behind `-out` and `-check`, the sheet (the paper's effects, the double border, the title block), the title block's rules at any size, placing a drawing on the sheet, and the mark's tile |
| `github.com/mab-go/pinax/draw` | Points, frames that place a drawing on the page with y up or down, affine placements that also rotate and shear, circles and arrowheads, the SVG elements a drawing is made of, a `Drawing` that records them until it's placed, the palette, the line weights, and the drafting dashes |
| `github.com/mab-go/pinax/lettering` | The three embedded fonts, set as outlines, in any color, and placed through an affine placement onto a tilted face |
| `github.com/mab-go/pinax/hand` | Marks that look made by hand: lines that waver and run past their ends, circles that overrun where they began, scrawled capitals, and a signature, seeded so that they are the same every run |

Pinax holds the sheet, generic tools for drawing and lettering on it, and a hand for
marks drawn as a hand draws them. It holds no drawing style: a repository's isometric
view or archaeologist's plate is its own.

## A banner program

A banner program is a `main` package of its own, usually in `docs/banner`. It draws its
idea, puts it on a page, and hands its files to `pinax.Main`:

```go
func main() {
	pinax.Main(
		pinax.File{Name: "banner.svg", Draw: func() ([]byte, error) { return sheet(1680, 720) }},
		pinax.File{Name: "social.svg", Draw: func() ([]byte, error) { return sheet(1280, 640) }},
		pinax.File{Name: "mark.svg", Draw: func() ([]byte, error) { return pinax.Mark("Name", mark()), nil }},
	)
}

func sheet(w, h float64) ([]byte, error) {
	var d draw.Drawing
	d.Polygon([]draw.Point{{X: 0, Y: 0}, {X: 60, Y: 0}, {X: 60, Y: 40}, {X: 0, Y: 40}},
		draw.Paper, draw.Ink, draw.Thick, "")
	return pinax.Page{
		Width: w, Height: h,
		Title: "Name: the motto.",
		Body:  d.SVG(pinax.Fit(&d, w, h)),
		Block: pinax.TitleBlock{
			Name: "NAME",
			Note: "The motto.",
			Cells: [3]pinax.Cell{
				{Caption: "ROOT", Value: "meaning"},
				{Caption: "ROOT", Value: "meaning"},
				{Caption: "SAY", Value: "NAYM"},
			},
		},
	}.SVG()
}
```

`go run . -out .` writes the three files. `go run . -out . -check` writes nothing, and
fails if any committed file is missing or differs from what the program would write:
the same input draws the same bytes every time, so the check can run in CI. Change a
drawing only through its code, never by editing the SVG.

The title block fails on lettering that doesn't fit its space, rather than running
into the rule beside it.

The same bytes on every CPU take care in a program's own arithmetic too. Go may compile
`x + y*z` as one fused multiply-add on CPUs that have one (arm64, and amd64 built for
`GOAMD64=v3`), which rounds once instead of twice and can move a coordinate by a tenth.
Pinax writes `x + float64(y*z)`, which the Go specification says rounds the product
first; a banner program should do the same wherever it computes a coordinate. Go may
fuse a product with a sum in a later statement too, so round a product where it is
computed (`p := float64(y*z)`) if it may reach a sum, and measure a length with
`math.Sqrt` rather than `math.Hypot`, which fuses inside Go's arm64 code.
`GOOS=darwin GOARCH=arm64 go build -gcflags=-S` lists the compiled code: any `FMADDD`,
`FMSUBD`, `FNMADDD`, or `FNMSUBD` in it is a fused instruction, with its source line.
Pinax's own `make fused:check` looks for them in all of its code.

## Looking at a drawing

Render it with headless Chrome, from the folder that holds it:

```bash
google-chrome --headless --hide-scrollbars --window-size=1680,720 \
    --screenshot=banner.png "file://$PWD/banner.svg"
```

## The social preview

GitHub takes the social preview only as an uploaded image, under Settings, General,
Social preview, at most 1 MB, and set for each repository: set it again on any copy made
public. Render `social.svg` at 1280 by 640 as above. The paper's grain brings the PNG to
about the cap; a JPEG at quality 90 is about a seventh of the size and looks the same,
for instance with ImageMagick:

```bash
convert social.png -quality 90 social.jpg
```

## The fonts

The lettering is set in Inter Display SemiBold and Inter Regular, version 4.000, and
JetBrains Mono Regular, version 2.304. All three are under the SIL Open Font License
1.1, in `lettering/fonts/OFL-Inter.txt` and `lettering/fonts/OFL-JetBrainsMono.txt`.
Pinax draws lettering as outlines, so an SVG looks the same whatever fonts a viewer has.

The files in `lettering/fonts/` are cut down to printable ASCII, with fontTools 4.46.0:

```bash
python3 -m fontTools.subset <font> --unicodes=U+0020-007E --layout-features= \
    --no-hinting --name-IDs='*' --name-legacy --name-languages='*' \
    --output-file=lettering/fonts/<font>
```

Lettering outside that range fails with the character the faces don't have.

## Developing

`make setup` installs golangci-lint, goimports, and gocyclo into `bin/`. `make check` runs
everything CI runs: `go mod verify`, `go vet`, the lint, gocyclo, govulncheck, the tests,
the fused check, the banner check, and the word check. `make help` lists every target.
The lint runs on the Go that `go.mod` names, and so does CI, since that is the oldest Go a
module using Pinax can build with. `go test ./<package> -update` rewrites that package's
golden files in its `testdata/`.

## License

MIT; see [LICENSE](LICENSE). The fonts are under the SIL Open Font License 1.1.

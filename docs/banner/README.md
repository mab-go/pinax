# The banner

`banner.svg` heads the repository's README, `social.svg` is its social preview, and
`mark.svg` is the mark, the banner in small. The Go program in this folder draws all
three with Pinax, so don't edit them by hand: change the program, then run
`make banner` from the repository root. `make banner:check`, part of `make check` and
so of CI, fails when any of them is stale.

The program is a package of Pinax's own module, rather than a module of its own as a
banner program in another repository would be: it builds against the library as it
is, so a change to Pinax that changes the banner fails `make banner:check` in the
same commit. The tests, `go vet`, the lint, and `make fused:check` all cover it. CI
also runs its check on amd64 built for `GOAMD64=v3` and on arm64, CPUs with fused
multiply-add, so the banner shows that Pinax draws the same bytes on each.

The drawing is the motto, "Speak the idea. Sign the sheet." At lower left, a pile of
boards, the top one a wax tablet, with the idea as first spoken scratched in its dark
wax by hand: Euclid's first proposition, an equilateral triangle found where two
circles meet, its lines scratched twice and running past their ends, its circles
overrunning where they began, its letters scrawled, and the stylus just put down. At
upper right, the same board lifted off the pile, up and across, its face a blueprint:
the same figure drawn clean, its letters set in type, and the sheet signed in its
title block. Lines of projection carry each rough point to its clean one. The rough
marks are drawn with Pinax's package `hand`, so they are the same on every run.

## The mark

The mark is the banner in small: the dark wax tablet with its triangle scratched in
it, and the blue blueprint lifted over its corner, casting a shadow on it. It reads
down to 32 pixels; at 16 it is a blue square over a dark one.

## The social preview

GitHub takes the social preview as an uploaded image, under Settings, General, Social
preview. Render `social.svg` at 1280 by 640 in a browser and save that, for instance
with headless Chrome, run from this folder:

```bash
google-chrome --headless --hide-scrollbars --window-size=1280,640 \
    --screenshot=social.png "file://$PWD/social.svg"
```

GitHub takes an image of at most 1 MB. A JPEG is far smaller than the PNG and looks
the same, for instance with ImageMagick:

```bash
convert social.png -quality 90 social.jpg
```

## The fonts

The title block and the blueprint's letters are set in the faces Pinax's package
`lettering` embeds, as outlines, so the SVGs look the same whatever fonts a viewer
has; see the repository's README for the faces and their license.

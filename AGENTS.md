# Pinax

Pinax is a Go library (`github.com/mab-go/pinax`) for drawing a repository's banner,
social preview, and mark as SVG, on a sheet of paper with a border and a title block.
Its motto is "Speak the idea. Sign the sheet."

The README says what each package holds and how a banner program uses them.
`docs/banner` is Pinax's own banner program, and an example of one. `make help` lists
the targets; `make check` runs everything CI runs.

## Rules

- **Output is exact.** The same input draws the same bytes, every time, on every CPU.
  The golden files in each package's `testdata/` and `make banner:check` hold it there:
  a change that moves a byte of them must mean to.
- **Dependencies:** the standard library and `golang.org/x/image`, nothing else.
- **No fused arithmetic.** Go may compile `x + y*z` as one fused multiply-add, which rounds
  differently, on CPUs that have one, even when the product is in an earlier statement
  than the sum. Round every product or quotient where it is computed, `float64(y*z)`,
  wherever its value may reach a sum or a difference, so the output doesn't depend on
  the CPU; and measure a length with `math.Sqrt`, never `math.Hypot`, which fuses
  inside Go's arm64 code. `make fused:check` fails on any fused instruction in the
  compiler's listing of every package, built for darwin/arm64 (`FMADDD`, `FMSUBD`,
  `FNMADDD`, `FNMSUBD`) and for `GOAMD64=v3` (the `VFMADD`, `VFMSUB`, `VFNMADD`, and
  `VFNMSUB` families). CI runs it, and runs the tests on both CPUs.
- **Versions:** `go.mod` says `go 1.26.11` and requires `golang.org/x/image v0.47.0`.
  Raising either raises it for every module that uses Pinax, so it is the maintainer's
  decision.
- **Spelling:** American, in code and docs, as Go's standard library and SVG are.
- **License:** MIT for the code. The embedded fonts are under the SIL Open Font License,
  and their license files ship next to them.
- **Private word list:** `scripts/check-words.sh` checks the tree, every commit, and every
  commit message against a list kept outside the repository. Report pass or fail only.
  Never copy the list, or any word from it, into anything, including commit messages.
- **Drawings change only through code.** Never edit a generated SVG by hand, and never
  draw with an image model.
- **Git:** commit messages in the Chris Beams style (imperative subject, a body that
  says what and why, ASCII only, no trailers).

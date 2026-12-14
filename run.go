// Package pinax draws a repository's banner, social preview, and mark as SVG, on a
// sheet of paper with a double border, a title block, grain, and darkened edges.
//
// A banner program describes its drawing with package draw, letters it with package
// lettering, puts it on a Page, and hands its files to Main, which writes them, or
// with -check, fails if any committed file differs from what it would write. The
// same input draws the same bytes every time, so the check can run in CI.
//
// Speak the idea. Sign the sheet.
package pinax

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// File is one SVG file a banner program writes, and what draws it.
type File struct {
	Name string
	Draw func() ([]byte, error)
}

// Main writes files into the directory the -out flag names, or with -check writes
// nothing and fails if any of them is missing there or differs from what it would
// write. On an error it prints it after "banner: " and exits with status 1. On a
// mistake in the flags or an argument it doesn't take, it prints how to use it and
// exits with status 2; -h prints that and exits with status 0.
func Main(files ...File) {
	err := Run(os.Args[1:], files...)
	var usage usageError
	switch {
	case err == nil:
	case errors.Is(err, flag.ErrHelp):
		os.Exit(0)
	case errors.As(err, &usage):
		os.Exit(2)
	default:
		fmt.Fprintln(os.Stderr, "banner:", err)
		os.Exit(1)
	}
}

// usageError is a mistake in the flags or the arguments, which Run has already
// reported with the usage.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// Run is Main without the exit: args are the flags, and it returns the error Main
// would report. With -h it returns flag.ErrHelp.
func Run(args []string, files ...File) error {
	set := flag.NewFlagSet("banner", flag.ContinueOnError)
	out := set.String("out", ".", "the directory to write the SVG files into")
	check := set.Bool("check", false, "write nothing; fail if a file in -out is stale")
	if err := set.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError{err}
	}
	if set.NArg() > 0 {
		err := fmt.Errorf("unexpected argument %q", set.Arg(0))
		_, _ = fmt.Fprintln(set.Output(), err)
		set.Usage()
		return usageError{err}
	}

	// Write each file, or with -check, compare it with what's there.
	var stale []string
	for _, f := range files {
		svg, err := f.Draw()
		if err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
		path := filepath.Join(*out, f.Name)
		fresh, err := emit(path, svg, *check)
		if err != nil {
			return err
		}
		if !fresh {
			stale = append(stale, path)
		}
	}
	if len(stale) > 0 {
		return errors.New("missing or stale, so draw them again, without -check: " + strings.Join(stale, ", "))
	}
	return nil
}

// emit writes svg to path, or with check, reports whether path already holds it.
// With check, a missing file is stale, and any other error reading it is returned.
func emit(path string, svg []byte, check bool) (fresh bool, err error) {
	if !check {
		return true, os.WriteFile(path, svg, 0o644)
	}
	old, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return bytes.Equal(old, svg), nil
}

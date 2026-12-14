package pinax

import (
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func files(svg string) []File {
	return []File{
		{Name: "a.svg", Draw: func() ([]byte, error) { return []byte(svg), nil }},
		{Name: "b.svg", Draw: func() ([]byte, error) { return []byte("<svg/>\n"), nil }},
	}
}

func TestRunWritesThenChecks(t *testing.T) {
	dir := t.TempDir()
	if err := Run([]string{"-out", dir}, files("<svg>a</svg>\n")...); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "a.svg"))
	if err != nil || string(got) != "<svg>a</svg>\n" {
		t.Fatalf("a.svg: got %q, %v", got, err)
	}
	if err := Run([]string{"-out", dir, "-check"}, files("<svg>a</svg>\n")...); err != nil {
		t.Errorf("check of fresh files: %v", err)
	}
}

func TestRunCheckStaleAndMissing(t *testing.T) {
	dir := t.TempDir()
	if err := Run([]string{"-out", dir}, files("<svg>a</svg>\n")...); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "b.svg")); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"-out", dir, "-check"}, files("<svg>A</svg>\n")...)
	want := "missing or stale, so draw them again, without -check: " + filepath.Join(dir, "a.svg") + ", " +
		filepath.Join(dir, "b.svg")
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %q", err, want)
	}
	// -check writes nothing.
	if got, _ := os.ReadFile(filepath.Join(dir, "a.svg")); string(got) != "<svg>a</svg>\n" {
		t.Errorf("a.svg changed under -check: %q", got)
	}
}

// A file that can't be read is an error, not a stale file. A directory in the file's
// place can't be read, even by root, which ignores file modes.
func TestRunCheckUnreadable(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a.svg"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"-out", dir, "-check"}, files("<svg/>\n")...)
	if err == nil || strings.Contains(err.Error(), "stale") {
		t.Errorf("got %v, want the read error", err)
	}
}

func TestRunErrors(t *testing.T) {
	quiet(t)
	if err := Run([]string{"-h"}); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h: got %v, want flag.ErrHelp", err)
	}
	var usage usageError
	if err := Run([]string{"-nope"}); !errors.As(err, &usage) {
		t.Errorf("-nope: got %v, want a usage error", err)
	}
	if err := Run([]string{"extra"}); !errors.As(err, &usage) || !strings.Contains(err.Error(), `"extra"`) {
		t.Errorf("extra argument: got %v, want a usage error naming it", err)
	}
	broken := File{Name: "c.svg", Draw: func() ([]byte, error) { return nil, errors.New("no ink") }}
	if err := Run([]string{"-out", t.TempDir()}, broken); err == nil || err.Error() != "c.svg: no ink" {
		t.Errorf("draw error: got %v, want %q", err, "c.svg: no ink")
	}
}

// quiet sends what the flag set prints, its usage, nowhere for the rest of the test.
func quiet(t *testing.T) {
	t.Helper()
	stderr := os.Stderr
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = null
	t.Cleanup(func() {
		os.Stderr = stderr
		_ = null.Close()
	})
}

// TestMainExits runs Main in a child process, the test binary itself, and checks the
// status it exits with.
func TestMainExits(t *testing.T) {
	if args, ok := os.LookupEnv("PINAX_MAIN_ARGS"); ok {
		os.Args = append([]string{"banner"}, strings.Fields(args)...)
		Main(File{Name: "a.svg", Draw: func() ([]byte, error) {
			if os.Getenv("PINAX_MAIN_FAIL") != "" {
				return nil, errors.New("no ink")
			}
			return []byte("<svg/>\n"), nil
		}})
		os.Exit(0)
	}

	dir := t.TempDir()
	for _, c := range []struct {
		name, args string
		fail       bool
		want       int
	}{
		{"write", "-out " + dir, false, 0},
		{"check, fresh", "-out " + dir + " -check", false, 0},
		{"check, missing", "-out " + t.TempDir() + " -check", false, 1},
		{"a draw error", "-out " + dir, true, 1},
		{"-h", "-h", false, 0},
		{"a flag it doesn't take", "-nope", false, 2},
		{"an argument it doesn't take", "-out " + dir + " extra", false, 2},
	} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestMainExits$")
		cmd.Env = append(os.Environ(), "PINAX_MAIN_ARGS="+c.args)
		if c.fail {
			cmd.Env = append(cmd.Env, "PINAX_MAIN_FAIL=1")
		}
		err := cmd.Run()
		got := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			got = exit.ExitCode()
		} else if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: exit status %d, want %d", c.name, got, c.want)
		}
	}
}

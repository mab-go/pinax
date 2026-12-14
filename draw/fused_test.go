package draw

import "testing"

// Go may compile x + y*z as one fused multiply-add, which rounds once instead of
// twice, on CPUs that have one (arm64, and amd64 built with GOAMD64=v3). Pinax's
// output must not depend on the CPU, so its arithmetic rounds each product before the
// sum. These values give different results the two ways: 0.1*3 rounds to
// 0.30000000000000004, so the unfused sum is 2^-54, and the fused one half that. A
// fused build fails these tests.
//
// The inputs are variables, so that the compiler can't work the sums out itself.
var (
	fusedS, fusedP, fusedO, fusedN = 0.1, 3.0, 0.3, -1.0
)

func TestNotFused(t *testing.T) {
	const unfused = 5.551115123125783e-17 // 0.30000000000000004 - 0.3
	p := Point{X: fusedP, Y: fusedP}

	down := Frame{S: fusedS, X: -fusedO, Y: -fusedO}.At(p)
	if down.X != unfused || down.Y != unfused {
		t.Errorf("Frame.At, y down: got %v, want both %v", down, unfused)
	}
	up := Frame{S: fusedS, X: -fusedO, Y: fusedO, Up: true}.At(p)
	if up.X != unfused || up.Y != -unfused {
		t.Errorf("Frame.At, y up: got %v, want %v and %v", up, unfused, -unfused)
	}
}

func TestAffineNotFused(t *testing.T) {
	const unfused = 5.551115123125783e-17

	// At sums two products; either may be the one fused with the sum. 0.1*3 rounds,
	// and -1*0.3 doesn't, so each case puts the rounding product on one side.
	for _, c := range []struct {
		name string
		m    Affine
		p    Point
	}{
		{"first product", Affine{A: fusedS, B: fusedS, C: fusedN, D: fusedN}, Point{X: fusedP, Y: fusedO}},
		{"second product", Affine{A: fusedN, B: fusedN, C: fusedS, D: fusedS}, Point{X: fusedO, Y: fusedP}},
	} {
		if got := c.m.At(c.p); got.X != unfused || got.Y != unfused {
			t.Errorf("Affine.At, %s: got %v, want both %v", c.name, got, unfused)
		}
	}

	// Then moves m's move by f's scale.
	m := Affine{A: 1, D: 1, E: fusedP, F: fusedP}
	down := m.Then(Frame{S: fusedS, X: -fusedO, Y: -fusedO})
	if down.E != unfused || down.F != unfused {
		t.Errorf("Affine.Then, y down: got E %v and F %v, want both %v", down.E, down.F, unfused)
	}
	up := m.Then(Frame{S: fusedS, X: -fusedO, Y: fusedO, Up: true})
	if up.E != unfused || up.F != -unfused {
		t.Errorf("Affine.Then, y up: got E %v and F %v, want %v and %v", up.E, up.F, unfused, -unfused)
	}
}

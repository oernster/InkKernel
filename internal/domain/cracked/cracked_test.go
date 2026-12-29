package cracked

import (
	"math"
	"slices"
	"testing"

	"inkkernel/internal/domain/tools"
)

// 112 g of kernels out of 250 g in the shell are 44.8%. Kernels that weigh more than their nuts give no share, nor
// does a weight that nobody wrote down.
func TestTheShareOfTwoWeights(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		in, kernels string
		percent     float64
		setting     string
		known       bool
	}{
		{"250", "112", 44.8, "", true}, {"80", "80", 100, "", true}, {"80", "0", 0, "", true}, {"12.5", "5", 40, "", true},
		{"112", "250", 0, tools.Kernels, true}, {"0", "0", 0, tools.InShell, true},
		{"", "112", 0, "", false}, {"250", "", 0, "", false}, {"", "", 0, "", false}, {"250", "some", 0, "", false},
	} {
		of, no, known := Share(c.in, c.kernels)
		if math.Abs(of.Percent-c.percent) > 1e-9 || no.Setting != c.setting || no.Is() != (no.Why != "") || known != c.known {
			t.Errorf("%q and %q give %+v, %+v, %v", c.in, c.kernels, of, no, known)
		}
	}
}

// Two marks at one place stand on two levels; those far enough apart share the first.
func TestMarksThatWouldLieOnOneAnother(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at   []float64
		want []int
	}{
		{nil, []int{}}, {[]float64{10, 100, 200}, []int{0, 0, 0}}, {[]float64{50, 50}, []int{0, 1}},
		{[]float64{60, 50, 70, 200}, []int{1, 0, 0, 0}}, {[]float64{50, 51, 52}, []int{0, 1, 2}},
	} {
		if got := Tiers(c.at, 20); !slices.Equal(got, c.want) {
			t.Errorf("%v stand on %v, not %v", c.at, got, c.want)
		}
	}
}

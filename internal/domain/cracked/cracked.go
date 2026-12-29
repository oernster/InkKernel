// Package cracked is the arithmetic of what the reader cracked and weighed: the share of kernel of two weights as they
// were entered, how some nuts came out and how marks that would lie on one another stand apart (REQUIREMENTS.md
// FR-091).
package cracked

import (
	"slices"

	"remarkablepro-common/domain/record"

	"inkkernel/internal/domain/tools"
)

// Weighed is one lot of nuts in grams: in the shell, then the kernels that came out of it. Percent is the share of the
// kernels in a hundred.
type Weighed struct{ InShell, Kernels, Percent float64 }

// Share is what two weights give as they were entered. known is false where either was not written down; no says why
// two that are there give no share.
func Share(inShell, kernels string) (of Weighed, no tools.Refusal, known bool) {
	in, weighed := record.Known(inShell)
	out, shelled := record.Known(kernels)
	if !weighed || !shelled {
		return Weighed{}, no, false
	}
	parted, no := tools.Edible(in, out, 0)
	return Weighed{InShell: in, Kernels: out, Percent: parted.Share}, no, true
}

// Tiers are the levels that marks along one line stand on, from 0, so that none is nearer than least to another of its
// level: marks at one place all show. They are in the order of at.
func Tiers(at []float64, least float64) []int {
	order := make([]int, len(at))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case at[a] < at[b]:
			return -1
		case at[a] > at[b]:
			return 1
		}
		return 0
	})
	out := make([]int, len(at))
	var ends []float64 // the last mark of each level
	for _, i := range order {
		tier := slices.IndexFunc(ends, func(end float64) bool { return at[i]-end >= least })
		if tier < 0 {
			tier = len(ends)
			ends = append(ends, 0)
		}
		ends[tier], out[i] = at[i], tier
	}
	return out
}

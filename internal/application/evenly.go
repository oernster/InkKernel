package application

import (
	"math"
	"unicode/utf8"

	"remarkablepro-common/application/leaves"
)

// What the blocks of a page take of its height, reckoned so that a column is not given more than it holds. The painter
// measures; these only choose the column.
const (
	columnsDeep = 1040.0 // a little less than there is, since words are only reckoned
	columnsWide = 2060.0 // of both together
	wordWide    = 17.5   // a letter
	lineHigh    = 45.0
	blockApart  = 24.0
	wayWide     = 19.0 // a letter of a button
	wayInside   = 102.0
	wayHigh     = 86.0
	nameHigh    = 70.0
	headHigh    = 52.0
	frameHigh   = 116.0
	frameSides  = 60.0
	factHigh    = 58.0
	factShare   = .5 // of the line, for what stands beside the name of a fact
)

// deep is how high some blocks are at the least in a column so wide.
func deep(of []leaves.Block, wide float64) (sum float64) {
	rows := func(words string, wide float64) float64 {
		return math.Ceil(float64(utf8.RuneCountInString(words)) * wordWide / wide)
	}
	for _, one := range of {
		sum += blockApart
		switch b := one.(type) {
		case leaves.Shot:
			sum += float64(b.Low) + 2*lineHigh
		case leaves.Name:
			sum += nameHigh + rows(b.Under, wide)*lineHigh
		case leaves.Facts:
			for _, f := range b.Rows {
				sum += factHigh + (max(1, rows(f[1], wide*factShare))-1)*lineHigh
			}
		case leaves.Warn:
			sum += frameHigh + (rows(b.Words, wide-frameSides)+rows(b.Whose, wide-frameSides))*lineHigh
		case leaves.Say:
			sum += rows(b.Words[0], wide) * lineHigh
		case leaves.Told:
			for _, p := range b.Parts {
				sum += rows(p[0]+": "+p[1], wide)*lineHigh + blockApart/2
			}
		case leaves.See:
			free := 0.0
			sum += headHigh
			for _, way := range b.Ways {
				need := float64(utf8.RuneCountInString(way.Label))*wayWide + wayInside
				if need > free {
					sum, free = sum+wayHigh, wide
				}
				free -= need
			}
		}
	}
	return sum
}

// evenly are the two columns of a page in the landscape layout. The parts that may stand in either stand under the
// second where it has room for them all, else as they come out most even.
func evenly(share float64, first, second []leaves.Block, parts ...[]leaves.Block) []leaves.Column {
	left, right := columnsWide*share/(share+1), columnsWide/(share+1)
	for i, part := range parts {
		var some []leaves.Block
		for _, b := range part {
			if see, is := b.(leaves.See); !is || len(see.Ways) > 0 {
				some = append(some, b)
			}
		}
		parts[i] = some
	}
	var out []leaves.Column
	least := math.Inf(1)
	for under := range 1 << len(parts) { // a part whose bit is set stands under the first
		one, other := flat(first), flat(second)
		for i, part := range parts {
			if under>>i&1 == 1 {
				one = append(one, part...)
			} else {
				other = append(other, part...)
			}
		}
		high := max(deep(one, left), deep(other, right), columnsDeep)
		if high < least {
			least, out = high, []leaves.Column{{Share: share, Blocks: one}, {Share: 1, Blocks: other}}
		}
	}
	return out
}

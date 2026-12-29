package application

import (
	"math"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkkernel/internal/domain/cracked"
)

// tenths is a figure to one place after the point.
func tenths(v float64) float64 { return math.Round(v*tenth) / tenth }

// shareOf is what the two weights of a cracking give; sound is false where one is missing or they give no share.
func shareOf(e record.Entry) (of cracked.Weighed, sound bool) {
	of, no, known := cracked.Share(e.Facts[InShell], e.Facts[Kernels])
	return of, known && !no.Is()
}

// keeping is the button of Edible share that puts its two weights into a cracking of the reader's.
func (b *Book) keeping(in, kernels float64) leaves.Button {
	entered := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return leaves.Button{Label: "Keep this", Act: leaves.Write(func() leaves.Link {
		return b.mine.Page(b.mine.Add(record.Entry{Sort: MyCracking}.With(InShell, entered(in)).With(Kernels, entered(kernels))))
	})}
}

// myCracking is the page of one: what was cracked and weighed, with its share worked out from the two weights alone
// (FR-091).
func (b *Book) myCracking(e record.Entry) leaves.Leaf {
	const low = 210
	sort := b.mine.SortOf(MyCracking)
	lines := these(leaves.Lines{Title: tapLine, Rows: b.mine.Asked(e, sort.Some(OfNut, On, InShell, Kernels, Clean, Broken, With)...)})
	pen := these(b.mine.Pen(e, sort.Some(Noticed)[0], low, 0))
	var foot, see []leaves.Button
	if rows, _ := b.weighedNuts(); len(rows) > 0 {
		see = append(see, b.goes("My shares", MySharesView, ""))
	}
	if see = append(see, b.toNut(e)...); len(see) == 0 {
		see = append(see, way("Edible share", Laboratory, shareView, ""))
	}
	if len(b.mine.All(MyCracking)) > 1 && b.mine.IsKept(e) {
		foot = append(foot, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyCracking, figure(e.No)))})
	}
	share, out1, to := b.shareTold(e), cameOut(e), these(ways("", see...))
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(lines, pen)}, {Share: 1, Blocks: flat(share, out1, to)}}
	if len(out1) > 0 {
		share = these(pair(1, share, out1))
	}
	out.Tall = flat(lines, share, to, pen)
	return out
}

// shareTold is the share of a cracking with where the weight went; else why there is none.
func (b *Book) shareTold(e record.Entry) []leaves.Block {
	const low, most = 270, 380
	of, no, known := cracked.Share(e.Facts[InShell], e.Facts[Kernels])
	head := bar("Edible share", "kernels ÷ nuts in the shell")
	switch {
	case !known:
		return these(head, says("A share needs both weights, in the shell and without it, of the same nuts. One of them alone gives none."))
	case no.Is():
		return these(head, leaves.Warn{Title: no.Setting + ": no share", Words: no.Why + " Were the two weights written the wrong way round?", Whose: "Both stay as you wrote them until you change one."})
	}
	return these(head, leaves.Big{Label: "Kernels are", Value: asPercent(tenths(of.Percent))}, leaves.Draw{What: went(of.InShell, of.Kernels, 0, tenths(of.InShell-of.Kernels)), Low: low, Most: most, Weight: 1},
		says("What was not weighed is shell, skin, dust and loss together."))
}

// mostDrawn is how many nuts are drawn one by one; more are only counted.
const mostDrawn = 150

// cameOut is how the nuts of a cracking came out, each of them drawn: whole or in pieces. There is nothing of it
// where neither was counted.
func cameOut(e record.Entry) []leaves.Block {
	const low, most = 230, 420
	clean, counted := record.Known(e.Facts[Clean])
	broken, both := record.Known(e.Facts[Broken])
	n := int(clean) + int(broken)
	if n == 0 || n > mostDrawn {
		return nil
	}
	said := func(v float64, known bool, what string) string {
		if !known {
			return what + ": " + leaves.NotWritten
		}
		return figure(int(v)) + " " + what
	}
	right := ""
	if counted && both {
		right = count(n, "nuts")
	}
	return these(bar("How they came out", right), leaves.Draw{What: nutByNut(int(clean), int(broken), said(clean, counted, "clean"), said(broken, both, "in pieces")), Low: low, Most: most, Weight: 1})
}

// nutByNut is a kernel for each nut, the clean ones first, over what stands for which.
func nutByNut(clean, broken int, saidClean, saidBroken string) leaves.Drawing {
	const line, px, largest, keyed, gap = 58, 38, 96, 24, 14
	return func(r leaves.Room) (out []leaves.Mark) {
		second := keyed + keyed + gap + r.Width(saidClean, px, leaves.Bold) + line // where the second key begins
		foot := float64(line)
		stacked := second+keyed+keyed+gap+r.Width(saidBroken, px, leaves.Bold) > r.W
		if stacked {
			foot, second = foot+line, 0
		}
		n, across, each := clean+broken, 1, 0.0
		for ; ; across++ {
			each = min(r.W/float64(across), largest)
			if float64((n+across-1)/across)*each <= r.H-foot {
				break
			}
		}
		across = max(across, int(r.W/each))
		for i := range n {
			x, y, draw := each*(float64(i%across)+.5), each*(float64(i/across)+.5), wholeKernel
			if i >= clean {
				draw = inPieces
			}
			out = append(out, draw(x, y, each*.4)...)
		}
		key := func(draw func(x, y, r float64) []leaves.Mark, said string, x, y float64) {
			out = append(out, draw(x+keyed, y, keyed-4)...)
			out = append(out, word(said, x+keyed+keyed+gap, y+gap, px, leaves.Bold, leaves.Start, r.W-x-keyed-keyed-gap))
		}
		y := r.H - foot + line/2
		key(wholeKernel, saidClean, 0, y)
		if stacked {
			y += line
		}
		key(inPieces, saidBroken, second, y)
		return out
	}
}

// wholeKernel is a kernel that came out whole.
func wholeKernel(x, y, r float64) []leaves.Mark {
	return []leaves.Mark{egg(x, y, r*.8, r, yellow, fine), leaves.Poly{At: bent([2]float64{x, y - r*.7}, [2]float64{x + r*.35, y}, [2]float64{x, y + r*.7}), Edge: fine}}
}

// inPieces is what is left of one that did not.
func inPieces(x, y, r float64) []leaves.Mark {
	shard := func(at ...[2]float64) leaves.Mark {
		for i := range at {
			at[i] = [2]float64{x + at[i][0]*r, y + at[i][1]*r}
		}
		return filled(at, cyan, fine)
	}
	return []leaves.Mark{
		shard([2]float64{-.9, -.2}, [2]float64{-.3, -.95}, [2]float64{0, -.3}, [2]float64{-.5, .1}),
		shard([2]float64{.2, -.8}, [2]float64{.9, -.4}, [2]float64{.6, .2}, [2]float64{.2, -.15}),
		shard([2]float64{-.7, .45}, [2]float64{.1, .2}, [2]float64{.8, .6}, [2]float64{.1, .95}, [2]float64{-.5, .9}),
	}
}

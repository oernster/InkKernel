package application

import (
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// compares says that entries of a sort can stand side by side.
func compares(sort string) bool { return sort == MyTasting || sort == MyCracking }

// choosing is the page that entries are chosen on to stand side by side (FR-093).
func (b *Book) choosing(at leaves.Link) (leaves.Leaf, bool) {
	if !compares(at.ID) {
		return leaves.Leaf{}, false
	}
	shows, other, label := Taste, MyCracking, "Crackings"
	if at.ID == MyCracking {
		shows, other, label = Noticed, MyTasting, "Tastings"
	}
	var before []leaves.Button
	if len(b.mine.All(other)) > 1 {
		before = append(before, leaves.Button{Label: label, Act: leaves.To(b.mine.Picking(other, ""))})
	}
	return b.mine.Pick(b.mine.All(at.ID), at.ID, at, shows, func(with string) leaves.Link {
		return leaves.Link{Subject: Mine, Place: leaves.Place{View: SideView, ID: at.ID, With: with}}
	}, before...), true
}

// together is two or three entries of a sort (FR-093).
func (b *Book) together(at leaves.Link) (leaves.Leaf, bool) {
	of := b.mine.Chosen(at.ID, at.With)
	if !compares(at.ID) || len(of) == 0 {
		return leaves.Leaf{}, false
	}
	out := b.mine.Leaf("Side by side", "", leaves.Button{}, leaves.Button{Label: "Choose others", Act: leaves.To(b.mine.Picking(at.ID, at.With))})
	const low, tall, most, tallest = 74, 110, 460, 170
	sort := b.mine.SortOf(at.ID)
	if at.ID == MyTasting {
		side := b.mine.Compare(of, true, sort.Some(OfNut, Form, On, Source, Look, Crunch, Taste)...)
		side.Low, side.Most = low, tallest
		side.Rows = append(side.Rows, worded("Taste words", of, func(e record.Entry) string { return strings.Join(e.Marks, ", ") }))
		return both(out, side, says("What one of them lacks says so. An empty place is never taken for a no.")), true
	}
	side := b.mine.Compare(of, false, sort.Some(On, InShell, Kernels)...)
	side.Low, side.Most = low, tall
	side.Rows = append(side.Rows, worded("Edible share", of, func(e record.Entry) string {
		if w, sound := shareOf(e); sound {
			return asPercent(tenths(w.Percent))
		}
		return ""
	}))
	side.Rows = append(side.Rows, b.mine.Compare(of, false, sort.Some(Clean, Broken, With, Noticed)...).Rows...)
	return both(out, side, bar("What 100 g in the shell came to", ""), leaves.Draw{What: hundredEach(of), Low: underBars + barLeast*len(of), Most: most, Weight: 1}), true
}

// worded is a row of what each of some entries says.
func worded(label string, of []record.Entry, says func(record.Entry) string) leaves.Compared {
	out := leaves.Compared{Label: label}
	for _, e := range of {
		out.Cells = append(out.Cells, leaves.Cell{Words: ink.Words{Typed: says(e)}})
	}
	return out
}

// What the bars of 100 g take: the key under them; the least for one, which holds a name over its day.
const (
	underBars = 64
	barLeast  = 92
)

// hundredEach is a bar of one length for each cracking, one over the other, cut into kernels and the rest. One without
// a share has none, which is said.
func hundredEach(of []record.Entry) leaves.Drawing {
	const left, px, drop, key, deepest = 430, 38, 13, 34, 96
	return func(r leaves.Room) (out []leaves.Mark) {
		each, wide := (r.H-underBars)/float64(len(of)), r.W-left
		for i, e := range of {
			mid := each * (float64(i) + .5)
			name := called(e)
			if name == "" {
				name = "a cracking"
			}
			out = append(out, theirs(name, 0, mid-drop/2, px, left-drop), word(record.Said(e), 0, mid+px-drop/2, smallest+2, leaves.Plain, leaves.Start, left-drop))
			w, sound := shareOf(e)
			if !sound {
				out = append(out, word("no share: its weights give none", left, mid+drop, px, leaves.Slanted, leaves.Start, wide))
				continue
			}
			deep, cut := min(each*.7, deepest), wide*w.Percent/hundred
			out = append(out, leaves.Box(left, mid-deep/2, wide, deep, shellF, inner), leaves.Box(left, mid-deep/2, cut, deep, yellow, inner))
			if said := asPercent(tenths(w.Percent)); r.Width(said, px, leaves.Bold)+key < cut {
				out = append(out, word(said, left+cut/2, mid+drop, px, leaves.Bold, leaves.Middle, cut))
			}
		}
		y := r.H - key - 4
		return append(out, leaves.Box(left, y, key, key, yellow, fine), word("kernels", left+key+14, y+key-6, px-2, leaves.Plain, leaves.Start, wide/2),
			leaves.Box(left+wide/3, y, key, key, shellF, fine), word("shell, skin, dust and loss together", left+wide/3+key+14, y+key-6, px-2, leaves.Plain, leaves.Start, wide*2/3-key-14))
	}
}

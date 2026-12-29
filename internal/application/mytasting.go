package application

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// family is a family of taste words. The list is the app's own.
type family struct {
	name  string
	words []string
}

var families = []family{
	{"Sweet", []string{"milk", "butter", "honey"}}, {"Roasted", []string{"toast", "coffee", "popcorn"}}, {"Green", []string{"grass", "raw pea", "leaf"}}, {"Fruity", []string{"plum", "raisin", "citrus"}},
	{"Bitter", []string{"skin", "pith", "dark cocoa"}}, {"Earthy", []string{"wood", "hay", "mushroom"}}, {"Bite", []string{"crisp", "creamy", "chewy"}}, {"Stale", []string{"cardboard", "old oil", "paint"}},
}

// husks is each family as a husk of three nuts: one nut is filled for each word chosen. A family with any has its name
// in bold with how many.
func husks(chosen []string, px int) leaves.Drawing {
	const (
		across, edge     = 4, 4
		wide, names      = .43, 64  // half a husk of its place; what its name takes under it
		flat, inside     = 1.12, .8 // its width to its height; the hollow in it
		nutWide, nutTall = .23, .7  // half a nut of the hollow
		under, over      = 46, 18   // its name lies so far under it; what is left free above it
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		down := (len(families) + across - 1) / across
		w, h := r.W/across, r.H/float64(down)
		ry := min((h-names-over)/2, w*wide/flat)
		rx := ry * flat
		for i, f := range families {
			cx, cy := w*(float64(i%across)+.5), h*float64(i/across)+(h-names+over)/2
			out = append(out, egg(cx, cy, rx, ry, shellF, edge), egg(cx, cy, rx*inside, ry*inside, white, edge))
			n, side := 0, rx*inside
			for k, name := range f.words {
				fill := white
				if slices.Contains(chosen, name) {
					fill = orange
					n++
				}
				x := cx + side*2*nutWide*1.15*(float64(k)-float64(len(f.words)-1)/2)
				out = append(out, egg(x, cy, side*nutWide, ry*inside*nutTall, fill, edge))
			}
			label, looks := f.name, leaves.Plain
			if n > 0 {
				label, looks = f.name+" "+figure(n), leaves.Bold
			}
			out = append(out, word(label, cx, cy+ry+under, px, looks, leaves.Middle, w))
		}
		return out
	}
}

// marked says that taste words were chosen for an entry.
func marked(e record.Entry) bool { return len(e.Marks) > 0 }

// seen is a button to a page of an entry.
func (b *Book) seen(label string, e record.Entry, view string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, e.No, ""))}
}

// toNut is the way to the page of the nut that an entry is of; none where the reader wrote another.
func (b *Book) toNut(e record.Entry) (out []leaves.Button) {
	if ref := b.nutsBy[e.Facts[OfNut]]; ref != "" {
		out = append(out, leaves.Button{Label: "About the " + low1(e.Facts[OfNut]), Act: b.pages.Act(ref)})
	}
	return out
}

// tasting is the page of one: what the nut is, how it came and how it looked, crunched and tasted (FR-090).
func (b *Book) tasting(e record.Entry) leaves.Leaf {
	const low, most, tall, senseLow, senseMost = 150, 250, 226, 180, 320
	sort := b.mine.SortOf(MyTasting)
	pens := func(low, most int, ids ...string) (out []leaves.Block) {
		for _, f := range sort.Some(ids...) {
			out = append(out, b.mine.Pen(e, f, low, most))
		}
		return out
	}
	names, senses := pens(low, most, diary.Name, Source), pens(senseLow, senseMost, Look, Crunch, Taste)
	lines := these(leaves.Lines{Title: tapLine, Rows: b.mine.Asked(e, sort.Some(OfNut, Form, On)...)}, b.mine.Rating(e))
	words := "No taste words chosen yet."
	if marked(e) {
		words = "Tasted of " + leaves.Joined(e.Marks) + "."
	}
	see := ways("", append([]leaves.Button{b.seen("Choose taste words", e, WordsView)}, b.toNut(e)...)...)
	var foot []leaves.Button
	if len(b.mine.All(MyTasting)) > 1 && b.mine.IsKept(e) {
		foot = append(foot, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyTasting, figure(e.No)))})
	}
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(names, lines, these(says(words), see))}, {Share: 1, Blocks: senses}}
	names = pens(tall, tall, diary.Name, Source)
	out.Tall = flat(these(pair(1, names[:1], names[1:])), lines, senses, these(says(words), see))
	return out
}

// marks chooses some words for the taste of an entry or takes them back. What the pen wrote since the page was drawn
// is kept.
func (b *Book) marks(e record.Entry, words ...string) leaves.Act {
	return leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		for _, w := range words {
			now = now.Marked(w)
		}
		return b.mine.Change(now, b.mine.Link(WordsView, e.No, ""))
	})
}

// tasteWords is the page the words for its taste are chosen on.
func (b *Book) tasteWords(e record.Entry) leaves.Leaf {
	const first, low, most, px = 190, 74, 112, 38
	var rows []leaves.Block
	for _, f := range families {
		of := leaves.Choices{Across: len(f.words), Family: f.name, First: first, Low: low, Most: most}
		for _, w := range f.words {
			of.Of = append(of.Of, leaves.Button{Label: w, On: slices.Contains(e.Marks, w), Act: b.marks(e, w)})
		}
		rows = append(rows, of)
	}
	var foot []leaves.Button
	if marked(e) {
		foot = append(foot, leaves.Button{Label: "Clear them all", Act: b.marks(e, e.Marks...)})
	}
	out := b.mine.Leaf("Taste words", "InkKernel's own list, no standard. Words of your own go under Taste, by hand.", leaves.Button{}, append(foot, b.seen("Done", e, MyTasting))...)
	return beside(out, 1.2, rows, these(leaves.Draw{What: husks(e.Marks, px), Low: 540, Weight: 3}, says("Tap a word to choose it; tap it again to take it back. Each husk has a nut for each of its three words."),
		says("A stale word says how it tasted to you. It is no test of the nut.")))
}

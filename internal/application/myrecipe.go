package application

import (
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// notRead stands on every page about a recipe of the reader's own (FR-092).
const notRead = "Nobody has read it for allergens."

// unread is the statement over a recipe of the reader's own: nothing that the app read of its own recipes holds for
// this one, a copy or not.
func (b *Book) unread(e record.Entry) leaves.Warn {
	words := "This recipe is yours. InkKernel says nothing of what is in it; its silence is not a no."
	if of := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); of != nil {
		words = "This recipe is your copy. What was read of the one held here was not read of yours. InkKernel says nothing of what is in it; its silence is not a no."
	}
	return leaves.Warn{Title: "Nobody has read this for allergens", Words: words}
}

// mostLines is how many ingredients stand on the page of a recipe; more have a page of their own.
const mostLines = 8

// myRecipe is the page of a recipe of the reader's own, a copy of one held here or a new one (FR-092). It has none of
// the ways to allergens that a recipe held here has.
func (b *Book) myRecipe(e record.Entry) leaves.Leaf {
	const low, most, howWide, howTall, howMost = 170, 230, 280, 350, 1000
	sort := b.mine.SortOf(MyRecipe)
	rows := b.mine.Ingredients(e)
	if len(rows) > mostLines {
		rows = []leaves.Asked{{Label: "What goes in", Value: count(len(rows), "things"), Act: leaves.To(b.mine.Link(diary.LinesView, e.No, ""))}}
	}
	name := these(b.mine.Pen(e, sort.Some(diary.Name)[0], low, most))
	goes, inAll := these(leaves.Lines{Title: tapLine, Rows: append(rows, b.mine.Asked(e, sort.Some(diary.Pieces)...)...)}), diary.InAll(e)
	how := func(low int) []leaves.Block { return these(b.mine.Pen(e, sort.Some(diary.How)[0], low, howMost)) }
	var see []leaves.Button
	var begun []leaves.Block
	if of := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); of != nil {
		begun = these(says("Begun from " + of.Name + ", " + of.Book + "."))
		see = append(see, way("The one held here", Kitchen, recipeView, of.ID))
	}
	foot := []leaves.Button{b.mine.Adding(e)}
	if len(e.Lines) > 0 {
		see = append(see, b.seen("What it costs", e, diary.CostView))
		foot = append(foot, leaves.Button{Label: "Make more or less", Act: leaves.To(b.mine.Link(diary.ScaleView, e.No, "0"))})
	}
	if len(e.Lines) == 0 {
		inAll = these(says("Nothing in it yet. Add an ingredient to begin. Those with a weight can be worked out for a larger or a smaller batch."))
	}
	var to []leaves.Block
	if len(see) > 0 {
		to = these(ways("", see...))
	}
	warn := these(b.unread(e))
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, goes, inAll)}, {Share: 1, Blocks: flat(warn, how(howWide), begun, to)}}
	if len(begun) > 0 {
		name = these(pair(1, name, begun))
	}
	if len(inAll) > 1 { // its sum beside what is not in it: the box under them has the room
		inAll = these(pair(1, inAll[:1], inAll[1:]))
	}
	out.Tall = flat(warn, name, goes, inAll, how(howTall), to)
	return out
}

// cooked is the page of the reader's own recipes.
func (b *Book) cooked(from int) leaves.Leaf {
	const each = 7
	all := b.mine.All(MyRecipe)
	out := b.mine.Leaf("My recipes", "", leaves.Button{}, b.begins("New recipe", MyRecipe), b.mine.Copying())
	tell := these(says("A copy is yours to change; the one held here stays as it is. The recipes held here are in Kitchen, never in this list."))
	if len(all) == 0 {
		return both(out, append(these(leaves.Name{Name: "No recipe of yours yet"}), tell...)...)
	}
	rows := b.mine.Kept(all, "", b.mine.Opens)
	for i, e := range all {
		rows[i].Under = "your own from the start"
		if of := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); of != nil {
			rows[i].Under = "begun from " + of.Name
		}
		if len(e.Lines) > 0 {
			rows[i].End = some(len(e.Lines), "thing")
		}
	}
	part := leaves.PartOf(len(all), each, from)
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	return both(out, append(these(leaves.Warn{Title: "Nobody has read these for allergens", Words: "They are yours. InkKernel says nothing of what is in any of them."}, bar("Yours", figure(len(all))), leaves.Entries{Rows: rows[part.From:part.To], Low: rowLow}), tell...)...)
}

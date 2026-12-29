package application

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/tools"
)

// The sorts of what the reader writes down, each of which is the view of one as well.
const (
	MyTasting  = "tasting"
	MyCracking = "cracked"
	MyRecipe   = "myrecipe"
)

// The views of My nuts beside those that every diary has.
const (
	WordsView    = "words"    // the words for a taste
	MySharesView = "myshares" // the shares that the reader weighed, beside those of the tables
	SideView     = "side"     // two or three entries
	CookedView   = "cooked"   // the reader's own recipes
	EachView     = "each"     // all the entries of a sort
)

// The fields of the entries.
const (
	OfNut   = "nut"
	Form    = "form"
	Source  = "source"
	On      = "on"
	Look    = "look"
	Crunch  = "crunch"
	Taste   = "taste"
	InShell = "inshell"
	Kernels = "kernels"
	With    = "with"
	Clean   = "clean"
	Broken  = "broken"
	Noticed = "noticed"
)

// grams is a weight that the reader enters; one of nothing is no weight of nuts.
func grams(id, name string, least float64) record.Field {
	const most = 100_000
	return record.Field{ID: id, Name: name, Kind: record.Figure, Unit: " g", Least: least, Most: most, Outcome: true}
}

// nutsOf is a number of nuts that came out in some way.
func nutsOf(id, name string) record.Field {
	const most = 10_000
	return record.Field{ID: id, Name: name, Kind: record.Figure, Unit: " nuts", Most: most, Outcome: true}
}

// notSure is what a reader chooses who looked and does not know.
const notSure = "not known"

var (
	whichNut = record.Field{ID: OfNut, Name: "Which nut", Kind: record.Choice}

	mySorts = []diary.Sort{
		{ID: MyTasting, One: "tasting", Many: "tastings", Title: "A tasting", View: MyTasting, List: leaves.Place{View: EachView, ID: MyTasting}, Rated: true, Marks: "Its taste words", File: "tastings.csv", Fields: []record.Field{
			{ID: diary.Name, Name: "What it is"}, whichNut,
			{ID: Form, Name: "How it came", Kind: record.Choice, Names: []string{"raw as sold", "roasted", "roasted and salted", "salted", "blanched", "in the shell", "candied", "smoked", notSure}},
			{ID: On, Name: "Tasted on", Kind: record.Day}, {ID: Source, Name: "Where it is from"},
			{ID: Look, Name: "Look", Outcome: true}, {ID: Crunch, Name: "Crunch", Outcome: true}, {ID: Taste, Name: "Taste", Outcome: true},
		}},
		{ID: MyCracking, One: "cracking", Many: "crackings", Title: "A cracking", View: MyCracking, List: leaves.Place{View: EachView, ID: MyCracking}, File: "crackings.csv", Fields: []record.Field{
			whichNut, {ID: On, Name: "Cracked on", Kind: record.Day}, grams(InShell, tools.InShell, .1), grams(Kernels, "The kernels", 0),
			{ID: With, Name: "Cracked with", Kind: record.Choice, Names: []string{"a lever nutcracker", "a screw nutcracker", "a spring nutcracker", "pliers", "a hammer", "a mallet", "a stone", "a vice", "bare hands", "a kitchen knife", "a drill", notSure}},
			nutsOf(Clean, "Cracked clean"), nutsOf(Broken, "Came out in pieces"), {ID: Noticed, Name: "What you noticed", Outcome: true},
		}},
		{ID: MyRecipe, One: "recipe", Many: "recipes", Title: "My recipe", View: MyRecipe, List: leaves.Place{View: CookedView}, File: "recipes.csv", Fields: []record.Field{
			{ID: diary.Name, Name: "Its name"}, {ID: diary.How, Name: "How it is made"}, {ID: diary.Pieces, Name: "Makes", Kind: record.Figure, Unit: " pieces", Least: 1, Most: 10_000},
		}},
	}
)

// chooses are the nuts that are offered for an entry, by name: those of which a food table here has a food. What is
// not eaten is not among them; a reader may write another.
func (b *Book) chooses() (names []string, of map[string]told.Ref) {
	short := map[told.Ref]string{}
	for _, k := range b.Larder.Kernels {
		short[k.Nut] = k.Name
	}
	of = map[string]told.Ref{}
	for _, e := range b.Larder.Eaten {
		if e.Nut == "" {
			continue
		}
		name := short[e.Nut]
		if name == "" {
			name = b.Almanac.One(e.Nut).Name
		}
		if of[name] == "" {
			names = append(names, name)
		}
		of[name] = e.Nut
	}
	slices.Sort(names)
	return names, of
}

// diary is the reader's own pages.
func (b *Book) diary(keeps diary.Deps) *diary.Diary {
	const low, most = 96, 190
	names, of := b.chooses()
	b.nutsBy = of
	return diary.Open(diary.App{
		Name: Name, Called: subjects[Mine-1], Subject: Mine, Sorts: mySorts, Covers: called,
		Place: func(e record.Entry, _ string) leaves.Place { return leaves.Place{View: e.Sort, ID: figure(e.No)} },
		Choosing: map[string]diary.Choosing{
			OfNut: {Title: "Which nut?", Names: names, Wide: 4, Tall: 3, Low: low, Most: most, Other: true, Credit: "The nuts of which a food table held here has a food.",
				Under: these(says("InkKernel does not judge what you have. Some things only look like nuts."), ways("See also", way("Look-alikes", Care, alikesView, ""), way("The cashew's shell", Care, cashewView, "")))},
			Form: {Title: "How it came", Wide: 3, Tall: 2, Low: low, Most: most, Other: true},
			With: {Title: "Cracked with", Wide: 3, Tall: 2, Low: low, Most: most, Other: true, Under: these(ways("See also", way("Nutcrackers", Cracking, crackersView, "")))},
		},
		Recipes: diary.Recipes{Sort: MyRecipe, Batch: MyRecipe, Held: b.heldRecipes(), Credit: "Your copy is a recipe of your own. " + notRead},
	}, keeps)
}

// called is what stands for the name of a cracking, which has none of its own: its nut.
func called(e record.Entry) string {
	if e.Sort != MyCracking {
		return ""
	}
	return e.Facts[OfNut]
}

// heldRecipes are those built in, to copy one of.
func (b *Book) heldRecipes() (out []diary.Held) {
	for _, r := range b.Almanac.Recipes.All() {
		to, _ := b.pages.Link(refer(almanac.RecipeSort, r.ID))
		out = append(out, diary.Held{ID: r.ID, Name: r.Name, Under: r.Book, Lines: r.Amounts, Link: to.Link})
	}
	return out
}

// Unwrites has the notes of an entry that is deleted removed by what else knows of them, as the desk does.
func (b *Book) Unwrites(by func(key string) error) { b.mine.Unwrites(by) }

// Penned, Put and Keep are what the desk asks of pages that are written on.
func (b *Book) Penned(of leaves.Subject) bool { return b.mine.Penned(of) }
func (b *Book) Put(slot string, w ink.Words)  { b.mine.Put(slot, w) }
func (b *Book) Keep() (says bool)             { return b.mine.Keep() }

// ours is a page of the reader's own (FR-089 to FR-096).
func (b *Book) ours(at leaves.Link) (leaves.Leaf, bool) {
	e, has := b.mine.One(at.ID)
	if of, shared := b.mine.Shared(at); shared {
		if has && e.Sort == MyRecipe {
			of.Credit = "Yours, not checked. " + notRead + " " + diary.Stays
		}
		return of, true
	}
	switch at.View {
	case "":
		return b.myNuts(), true
	case EachView:
		return b.each(at)
	case CookedView:
		return b.cooked(at.From), true
	case MySharesView:
		return b.myShares(at.From), true
	case diary.PickView:
		return b.choosing(at)
	case SideView:
		return b.together(at)
	}
	switch {
	case !has:
		return leaves.Leaf{}, false
	case at.View == WordsView && e.Sort == MyTasting:
		return b.tasteWords(e), true
	case at.View != e.Sort:
		return leaves.Leaf{}, false
	case e.Sort == MyTasting:
		return b.tasting(e), true
	case e.Sort == MyCracking:
		return b.myCracking(e), true
	}
	return b.myRecipe(e), true
}

// goes is a button to a page of My nuts.
func (b *Book) goes(label, view, id string) leaves.Button { return way(label, Mine, view, id) }

// begins is a button that begins an entry of a sort.
func (b *Book) begins(label, sort string) leaves.Button {
	return leaves.Button{Label: label, Act: b.mine.Beginning(sort)}
}

// rowLow is the least that a row of entries is high, so that its day keeps clear of the line under it.
const rowLow = 110

// tapLine stands over lines that a tap changes.
const tapLine = "Tap a line to change it"

// myNuts is the page My nuts opens on: the latest of each sort with the ways to all else.
func (b *Book) myNuts() leaves.Leaf {
	if b.mine.Empty() {
		return b.mine.First(allOf, []leaves.Item{
			{Name: "A tasting", Under: "one nut: how it came, how it looked, crunched and tasted", Act: b.mine.Beginning(MyTasting)},
			{Name: "A cracking", Under: "what you cracked and weighed, with its share of kernel worked out", Act: b.mine.Beginning(MyCracking)},
			{Name: "A recipe", Under: "a copy of one held here or one of your own", Act: leaves.To(leaves.At(Mine, CookedView, ""))},
		}, b.begins("New tasting", MyTasting), b.begins("New cracking", MyCracking), b.mine.Bringing())
	}
	const tasted, weighed, low, most = 4, 3, rowLow, 150
	list := func(sort string, each int) []leaves.Block {
		all := b.mine.All(sort)
		title := capital(b.mine.SortOf(sort).Many)
		if len(all) == 0 {
			return these(bar(title, ""), says("None yet."))
		}
		right := figure(len(all))
		if len(all) > each {
			right = "the latest " + figure(each) + " of " + right
		}
		return these(bar(title, right), leaves.Entries{Rows: b.asRows(all[:min(len(all), each)]), Low: low, Most: most})
	}
	lists := flat(list(MyTasting, tasted), list(MyCracking, weighed))
	if b.mine.Lost() {
		lists = append(these(diary.Loud(diary.NotRead)), lists...)
	}
	more := b.moreOfMine()
	cut := (len(more) + 1) / 2 // there are two at the least: the recipes and a copy
	out := b.mine.Leaf(subjects[Mine-1], "", allOf, b.begins("New tasting", MyTasting), b.begins("New cracking", MyCracking), b.begins("New recipe", MyRecipe))
	out.Wide = []leaves.Column{{Share: 1.9, Blocks: lists}, {Share: 1, Blocks: these(bar("More of yours", ""), leaves.Items{Rows: more, Low: 100, Most: 160})}}
	out.Tall = append(lists[:len(lists):len(lists)], bar("More of yours", ""), pair(1, these(leaves.Items{Rows: more[:cut], Low: 88}), these(leaves.Items{Rows: more[cut:], Low: 88})))
	return out
}

// asRows are entries as rows: a tasting with its rating and its taste, a cracking with its two weights
// and its share.
func (b *Book) asRows(all []record.Entry) []leaves.Kept {
	shows := Taste
	if all[0].Sort == MyCracking {
		shows = ""
	}
	rows := b.mine.Kept(all, shows, b.mine.Opens)
	for i, e := range all {
		if of, sound := shareOf(e); sound {
			rows[i].Under += "; " + asGrams(of.Kernels) + " of kernels out of " + asGrams(of.InShell)
			rows[i].End = asPercent(tenths(of.Percent))
		} else if e.Sort == MyCracking {
			rows[i].Under += "; no share: it needs two weights that agree"
		}
	}
	return rows
}

// moreOfMine are the ways from the page My nuts opens on; only those that lead somewhere.
func (b *Book) moreOfMine() (out []leaves.Item) {
	to := func(name, under, view, id string) {
		out = append(out, leaves.Item{Name: name, Under: under, Act: leaves.To(leaves.At(Mine, view, id))})
	}
	tastings, crackings, recipes := len(b.mine.All(MyTasting)), len(b.mine.All(MyCracking)), len(b.mine.All(MyRecipe))
	if rows, _ := b.weighedNuts(); len(rows) > 0 {
		to("My shares", "beside those of the food tables", MySharesView, "")
	}
	if recipes > 0 {
		to("My recipes", count(recipes, "of your own"), CookedView, "")
	} else {
		to("My recipes", "copy one or begin one", CookedView, "")
	}
	switch {
	case tastings > 1:
		to("Side by side", "two or three entries", diary.PickView, MyTasting)
	case crackings > 1:
		to("Side by side", "two or three entries", diary.PickView, MyCracking)
	}
	if tastings > 0 {
		to("All tastings", "by day or by rating", EachView, MyTasting)
	}
	if crackings > 0 {
		to("All crackings", "each with its share", EachView, MyCracking)
	}
	to("A copy", "out to files or in from them", diary.CopyView, "")
	return out
}

// byRating has the best of the tastings first.
const byRating = "rating"

// each is all the entries of a sort.
func (b *Book) each(at leaves.Link) (leaves.Leaf, bool) {
	const each = 8
	sort := b.mine.SortOf(at.ID)
	if sort.ID != MyTasting && sort.ID != MyCracking {
		return leaves.Leaf{}, false
	}
	all, order := b.mine.All(sort.ID), "latest first"
	out := b.mine.Leaf("All "+sort.Many, "", leaves.Button{}, b.begins("New "+sort.One, sort.ID))
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "Nothing written down yet"}), true
	}
	if len(all) > 1 {
		out.Foot = append(out.Foot, b.goes("Side by side", diary.PickView, sort.ID))
		if sort.Rated {
			next, label := leaves.At(Mine, EachView, sort.ID), "Sort by day"
			if at.With != byRating {
				next.With, label = byRating, "Sort by rating"
			} else {
				all, order = diary.ByRating(all), "best first"
			}
			out.Foot = append(out.Foot, leaves.Button{Label: label, Act: leaves.To(next)})
		}
	}
	part := leaves.PartOf(len(all), each, at.From)
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	return both(out, bar(capital(sort.Many), figure(len(all))+", "+order), leaves.Entries{Rows: b.asRows(all[part.From:part.To]), Low: rowLow}), true
}

package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Is it a nut?
const (
	contentsView = "contents"
	shellsView   = "shells"
	quarrelView  = "quarrel"
	classView    = "class"
	partView     = "part"
	partsView    = "parts"
)

// quarrelled is the class that is argued over.
const quarrelled = "walnut"

func (b *Book) isNut(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.fiveOfThem(), true
	case contentsView:
		return b.contents(), true
	case shellsView:
		return b.shells(), true
	case quarrelView:
		return b.quarrel(), true
	case classView:
		return b.class(at.ID, at.From)
	case partView:
		return b.thing(part, at.ID, b.all(part), nil)
	case partsView:
		return b.list("Parts and words", part, b.all(part), at.From, back(IsNut)), true
	}
	return leaves.Leaf{}, false
}

// classed are the nuts of a class, by name.
func (b *Book) classed(id string) []*almanac.Thing {
	out := b.Almanac.Group(nut, id)
	slices.SortFunc(out, func(x, y *almanac.Thing) int { return cmp.Compare(x.Name, y.Name) })
	return out
}

// classes are the ten, the largest first (FR-024).
func (b *Book) classes() []*almanac.Thing {
	out := b.all(kind)
	slices.SortStableFunc(out, func(x, y *almanac.Thing) int { return cmp.Compare(len(b.classed(y.ID)), len(b.classed(x.ID))) })
	return out
}

// five are the nuts that the subject opens on, each with whether it is one (FR-022).
var five = [][2]string{{"hazelnut", "yes: a true nut"}, {"persian-walnut", "argued over"}, {"almond", "no: inside a stone"}, {"peanut", "no: a seed of a pod"}, {"coconut", "no: a stone fruit"}}

// fiveOfThem is five familiar nuts with a bar for each class (FR-022).
func (b *Book) fiveOfThem() leaves.Leaf {
	const gap, low, first = 12, 300, 2
	var cards []leaves.Card
	var shots []string
	for _, f := range five {
		t := b.one(nut, f[0])
		shots = append(shots, t.Photographs[0])
		name := t.Name
		if t.Group == quarrelled {
			name = "Walnut"
		}
		cards = append(cards, leaves.Card{Name: name, Under: []string{f[1]}, Picture: b.pages.Face(t), Act: b.pages.Act(refer(nut, f[0]))})
	}
	var of []across
	most := 0
	for _, k := range b.classes() {
		n := len(b.classed(k.ID))
		most = max(most, n)
		fill := white
		if k.ID == nut {
			fill = yellow
		}
		of = append(of, across{name: k.Name, under: k.Under, said: figure(n), value: float64(n), fill: &fill, act: b.pages.Act(refer(kind, k.ID))})
	}
	words := b.one(kind, nut)
	head := bar("Five from one studio", "one of them a true nut")
	below := []leaves.Block{leaves.Say{Words: words.Says()[1:3]}, bar("The nuts of this app, by class", figure(len(b.all(nut)))), barred{left: 560, right: 130, top: float64(most), low: 78, most: 104, weight: 1}.of(of)}
	out := leaves.Leaf{
		Title: subjects[IsNut-1], Kind: compendium.Sourced, Credit: b.pages.Credit(words.Words[:1], shots...),
		Foot: []leaves.Button{way("Shells cut across", IsNut, shellsView, ""), way("The walnut quarrel", IsNut, quarrelView, ""), way("Look-alikes", Care, alikesView, "")},
	}
	out.Wide = []leaves.Column{
		{Share: 1.15, Blocks: these(head, leaves.Grid{Cards: cards[:first], Across: first, Gap: gap, Low: 360}, leaves.Grid{Cards: cards[first:], Across: len(cards) - first, Gap: gap, Px: 36, Low: low})}, {Share: 1.1, Blocks: below},
	}
	out.Tall = flat(these(head, leaves.Grid{Cards: cards, Across: len(cards), Gap: gap, Px: 36, Low: low}), below)
	return out
}

// contents are the thirteen subjects in four groups, each with what is in it (FR-001).
func (b *Book) contents() leaves.Leaf {
	in := []string{
		"cut across; class by class; walnuts", "each with its words, figures and Kew's name", "force, walls, nutcrackers, shaken nuts", "drying, water, fats, rancid oil, roasting", "from harvest to butter, flour, oil and sweets",
		"places, harvests, protected names, customs", "flowers, mast years, helpers, pests", "soups to sweets, sorted by nut", "fat, protein, water; two foods side by side", "allergy by country, look-alikes, mould",
		fmt.Sprintf("six regions, %d people", len(b.Almanac.People.All())), "each says when it cannot answer",
		"tastings, crackings with their shares, recipes",
	}
	many := []string{
		b.many(kind, "classes"), figure(len(b.all(nut))), count(len(b.Sets.Cracked), "nuts"), count(len(sciencePages), "pages"), b.many(product, "products"), b.many(place, "places"), b.many(orchard, "pages"), figure(len(b.Almanac.Recipes.All())),
		figure(len(b.Almanac.Foods.All())), count(len(b.Laws.Lists), "lists"), figure(len(b.Almanac.Moments.All())), count(len(toolCards), "tools"), "",
	}
	group := func(title string, from, to leaves.Subject) []leaves.Block {
		rows := leaves.Items{Low: 92, Most: 125}
		for s := from; s <= to; s++ {
			rows.Rows = append(rows.Rows, row(subjects[s-1], in[s-1], many[s-1], opened(s)))
		}
		return these(bar(title, some(len(rows.Rows), "subject")), rows)
	}
	first, second, third := group("The nut itself", IsNut, Science), group("From tree to table", Making, Inside), group("Care, time and tools", Care, Laboratory)
	yours := group("Yours to write", Mine, Mine)
	return leaves.Leaf{
		Title: "Contents", Kind: compendium.Sourced, Credit: "Words: " + wiki + ", papers under CC BY 4.0, public bodies. Each page names its own.",
		Wide: []leaves.Column{{Share: 1, Blocks: flat(first, third)}, {Share: 1, Blocks: flat(second, yours)}}, Tall: flat(first, second, third, yours),
	}
}

// class is the page of one: some of its nuts as cards, all of them where it takes more than a page (FR-024).
func (b *Book) class(id string, from int) (leaves.Leaf, bool) {
	k := b.one(kind, id)
	if k == nil {
		return leaves.Leaf{}, false
	}
	const each, across, gap = 9, 3, 12
	of := b.classed(id)
	part := leaves.PartOf(len(of), each, from)
	head := bar("In this class", count(len(of), "nuts"))
	if part.Pages > 1 {
		head.Right = fmt.Sprintf("%d to %d of %d", part.From+1, part.To, len(of))
	}
	name := leaves.Name{Name: k.Name, Under: k.Under}
	var told []leaves.Block
	credit := "Names: " + kew + ". " + eachOwn
	if words := k.Says(); len(words) > 0 {
		told = append(told, leaves.Say{Words: words})
		credit = "Words: " + compendium.Tellers(k.Words) + ". " + credit
	}
	if id == quarrelled {
		told = append(told, leaves.See{Ways: []leaves.Button{way("The walnut quarrel", IsNut, quarrelView, "")}})
	}
	told = append(told, leaves.Note{Words: "The maker of this app sorted the nuts by the words of their own pages."})
	see := b.pages.See("See also", append(slices.Clone(k.See), "page/shells")...)
	out := leaves.Leaf{Title: k.Name, Kind: compendium.Sourced, Credit: credit, Middle: b.pages.Homes[kind].Back, Matter: b.matter(refer(kind, id)), Listing: leaves.Listing{Rows: len(of), Wide: each, Tall: each}}
	cards := b.cards(nut, of[part.From:part.To], func(t *almanac.Thing) string { return t.Under })
	grid := leaves.Grid{Cards: cards, Across: min(across, max(len(cards), 2)), Gap: gap, Px: 38, Low: 290}
	out.Wide = []leaves.Column{{Share: 1.9, Blocks: these(head, grid)}, {Share: 1, Blocks: flat(these(name), told, see)}}
	out.Tall = flat(these(name), told, these(head, grid), see)
	all := b.classes()
	next := all[(slices.IndexFunc(all, func(t *almanac.Thing) bool { return t.ID == id })+1)%len(all)]
	out.Foot = []leaves.Button{{Label: "Next: " + strings.ToLower(next.Name), Act: b.pages.Act(refer(kind, next.ID))}}
	return out, true
}

// matter is what a page about a thing is about, for its notes.
func (b *Book) matter(ref told.Ref) atlas.Thing {
	return atlas.Thing{Key: string(ref), Name: b.Almanac.One(ref).Name}
}

// quarrel is why nobody can say whether a walnut is a nut (FR-025).
func (b *Book) quarrel() leaves.Leaf {
	words := flat(these(leaves.Name{Name: "Nut or drupe?", Under: "walnuts, hickories and pecans"}, leaves.Say{Words: b.of(quarrelView), Plus: 2}), b.asides(quarrelView),
		these(leaves.Note{Words: "InkKernel takes no side: they have a class of their own."}), b.named("See also", "nut/black-walnut", "nut/pecan"))
	pictures := func(low int) (one, two, three []leaves.Block) {
		return b.shot(quarrelView, 0, 420, 0), b.shot(quarrelView, 1, low, 0), b.shot(quarrelView, 2, low, 0)
	}
	out := leaves.Leaf{Title: "The walnut quarrel", Kind: compendium.Sourced, Credit: b.credited(quarrelView), Middle: back(IsNut), Foot: []leaves.Button{{Label: b.one(kind, quarrelled).Name, Act: b.pages.Act(refer(kind, quarrelled))}}}
	one, two, three := pictures(330)
	under := pair(1, two, three)
	under.Weight = 1
	out.Wide = []leaves.Column{{Share: 1.1, Blocks: append(one, under)}, {Share: 1, Blocks: words}}
	one, two, three = pictures(260)
	over := pair(1.25, one, flat(two, three))
	over.Weight = 1
	out.Tall = append(these(over), words...)
	return b.about(quarrelView, out)
}

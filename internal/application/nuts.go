package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// The views of Nuts.
const (
	nutView     = "nut"
	namesView   = "names"
	orderView   = "order" // every nut in a list, by the name or the family in the ID
	compareView = "compare"
	chooseView  = "choose" // one of the two nuts side by side
	figuresView = "figures"
)

// The dials of Nuts: how the list is sorted, which class it shows and which two stand side by side.
const (
	sortDial  = "nuts.sort"
	showDial  = "nuts.show"
	leftDial  = "nuts.left"
	rightDial = "nuts.right"
)

// What the nuts are sorted by.
const (
	byName = iota
	byClass
	byPlace
	byFat
)

var sorted = []string{"By name", "By class", "By place", "By fat"}

// The facts of a nut that the app reads by their names.
const (
	classFact  = "Class"
	kewFact    = "Name at Kew"
	familyFact = "Family"
	homeFact   = "Home"
	foodFact   = "Food"
	nameFact   = "About the name"
	paperFact  = "In the papers"
	lawFact    = "In British law"
)

func (b *Book) nutsRack(r dials.Rack) {
	const walnut, hazelnut = 4, 5
	r[sortDial], r[showDial] = upTo(byFat), upTo(len(b.all(kind)))
	last := len(b.Larder.Kernels) - 1
	r[leftDial] = dials.Dial{Most: last, First: min(walnut, last), Per: 1}
	r[rightDial] = dials.Dial{Most: last, First: min(hazelnut, last), Per: 1}
}

func (b *Book) nuts(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.nutList(at.From, d), true
	case nutView:
		return b.nut(at.ID)
	case namesView:
		return b.names(), true
	case orderView:
		return b.ordered(at.ID, at.From)
	case compareView:
		return b.compare(d), true
	case chooseView:
		return b.choose(at.ID)
	case figuresView:
		return b.foodsOf(at.ID, at.From)
	}
	return leaves.Leaf{}, false
}

// fat is what 100 g of a nut's kernel hold of it, as the first table that prints it says.
func (b *Book) fat(id string) (float64, bool) {
	var of []string
	for _, k := range b.Larder.Kernels {
		if k.Nut == refer(nut, id) {
			of = append(of, k.Food)
		}
	}
	for _, f := range b.Larder.Of(refer(nut, id)) {
		if b.Larder.One(f).Form == kernelForm {
			of = append(of, f)
		}
	}
	for _, f := range of {
		if v, has := b.Almanac.Foods.One(f).Holds["fat"]; has {
			return v, true
		}
	}
	return 0, false
}

// kernelForm is the form of a food that is the nut itself.
const kernelForm = "kernel"

// listed are the nuts of one class or of all, in one of the orders, with what a card says of each.
func (b *Book) listed(order, show int) ([]*almanac.Thing, func(*almanac.Thing) string) {
	of := b.all(nut)
	if show > 0 {
		of = b.classed(b.all(kind)[show-1].ID)
	}
	name := func(x, y *almanac.Thing) int { return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)) }
	by := func(fact string) func(*almanac.Thing) string {
		return func(t *almanac.Thing) string { return factOf(t, fact) }
	}
	under := by(classFact)
	key := func(x, y *almanac.Thing) int {
		return cmp.Compare(strings.ToLower(under(x)), strings.ToLower(under(y)))
	}
	switch order {
	case byName:
		key = name
	case byPlace:
		under = by(homeFact)
	case byFat:
		key = func(x, y *almanac.Thing) int {
			a, hasA := b.fat(x.ID)
			c, hasC := b.fat(y.ID)
			if hasA != hasC {
				return map[bool]int{true: -1, false: 1}[hasA]
			}
			return cmp.Compare(c, a)
		}
		under = func(t *almanac.Thing) string {
			if v, has := b.fat(t.ID); has {
				return "fat: " + leaves.Num(v) + " g in 100 g"
			}
			return "fat: " + notKnown
		}
	}
	slices.SortFunc(of, func(x, y *almanac.Thing) int { return cmp.Or(key(x, y), name(x, y)) })
	return of, under
}

// nutList is every nut as a card, sorted and chosen by the reader (FR-026).
func (b *Book) nutList(from int, d leaves.Reckoner) leaves.Leaf {
	const each, wide, tall, gap = 12, 4, 3, 12
	of, under := b.listed(d.At(sortDial), d.At(showDial))
	part := leaves.PartOf(len(of), each, from)
	cards := b.cards(nut, of[part.From:part.To], under)
	first, last := cards[0].Name, cards[len(cards)-1].Name
	letters := leaves.Setting{Label: "Letters", Value: first[:1] + " to " + last[:1], Limits: count(len(of), "nuts")}
	if d.At(sortDial) != byName {
		letters.Label, letters.Value = "Page", fmt.Sprintf("%d of %d", part.Page+1, part.Pages)
	}
	page := func(p int) leaves.Act {
		to := opened(Nuts)
		to.From = p * each
		return leaves.To(to)
	}
	if part.Page > 0 {
		letters.Less = page(part.Page - 1)
	}
	if part.Page < part.Pages-1 {
		letters.More = page(part.Page + 1)
	}
	dial := func(name, label, limits string, said func(int) string) leaves.Setting {
		s := d.Setting(name, label, func(v float64) string { return said(int(v)) })
		s.Limits = limits
		return s
	}
	order := dial(sortDial, "Sort", "name, class, place, fat", func(v int) string { return sorted[v] })
	show := dial(showDial, "Show", b.many(kind, "classes"), func(v int) string {
		if v == 0 {
			return "Every class"
		}
		return b.all(kind)[v-1].Name
	})
	out := leaves.Leaf{
		Title: subjects[Nuts-1], Kind: compendium.Sourced, Credit: "Names and homes: " + kew + ". " + eachOwn, Listing: leaves.Listing{Rows: len(of), Wide: each, Tall: each},
		Foot: []leaves.Button{way("Compare two", Nuts, compareView, ""), way("Whose name is it?", Nuts, namesView, "")},
	}
	if d.At(sortDial) == byFat {
		out.Credit = "Fat: " + usda + ", else the table that the nut's own figures name first. " + eachOwn
	}
	grid := func(across, px int) leaves.Grid {
		return leaves.Grid{Cards: cards, Across: across, Gap: gap, Px: px, Low: 240}
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: these(leaves.Settings{Rows: [][]leaves.Setting{{order, show, letters}}}, grid(wide, 38))}}
	out.Tall = these(leaves.Settings{Rows: [][]leaves.Setting{{order, show}}}, grid(tall, 36))
	return out
}

// synonyms are the nuts that are often printed under a name that is not Kew's (FR-028).
var synonyms = []string{"almond", "argan", "paradise-nut", "heartnut"}

// printed is another name of a nut, as its page has it from Kew.
func printed(t *almanac.Thing) string {
	if name := factOf(t, paperFact); name != "" {
		return name
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(factOf(t, nameFact), "Kew treats "), " as a synonym")
	return name
}

// chestnuts are six seeds with one name (FR-028).
var chestnuts = []told.Ref{"nut/sweet-chestnut", "nut/water-chestnut", "nut/tahitian-chestnut", "nut/chinese-chestnut", "alike/horse-chestnut", "alike/moreton-bay-chestnut"}

const poisonous = "POISONOUS"

// names are the nuts under the wrong name and the six that are called chestnut (FR-028).
func (b *Book) names() leaves.Leaf {
	table := leaves.Table{Heads: []string{"In the app", "Kew's name", "Also printed as"}, Shares: []float64{.9, 1.35, 1.1}, Px: 36, Low: 70}
	for _, id := range synonyms {
		t := b.one(nut, id)
		table.Rows, table.Acts = append(table.Rows, []string{t.Name, t.Under, printed(t)}), append(table.Acts, b.pages.Act(refer(nut, id)))
	}
	var cards []leaves.Card
	families := map[string]bool{}
	for _, ref := range chestnuts {
		t := b.Almanac.One(ref)
		family, class := factOf(t, familyFact), factOf(t, classFact)
		if factOf(t, foodFact) != "" {
			class = poisonous
		}
		families[family] = true
		cards = append(cards, leaves.Card{Name: t.Name, Under: []string{family + ": " + class}, Picture: b.pages.Face(t), Act: b.pages.Act(ref)})
	}
	head := bar(fmt.Sprintf("Six called chestnut, %d families", len(families)), "")
	first := these(bar("The name a cook or a paper uses, beside Kew's", ""), table, says("InkKernel files each nut under Kew's name and finds it by either."))
	see := ways("See also", way("Look-alikes", Care, alikesView, ""), way("Sweet or horse chestnut?", Care, horseView, ""))
	grid := leaves.Grid{Cards: cards, Across: 3, Gap: 12, Px: 38, Low: 330}
	return leaves.Leaf{
		Title: "Whose name is it?", Kind: compendium.Sourced, Credit: "Names: " + kew + ". " + eachOwn, Middle: back(Nuts),
		Foot: []leaves.Button{way("By Kew's name", Nuts, orderView, orderKew), way("By family", Nuts, orderView, orderFamily)},
		Wide: []leaves.Column{
			{Share: 1, Blocks: flat(first, these(leaves.Told{Parts: [][2]string{{"Of the sweet chestnut", "Its tree and the horse chestnut's stand in two families. The two poisonous seeds here are never foods."}}}, see))},
			{Share: 1.2, Blocks: these(head, grid)},
		},
		Tall: flat(first, these(head, grid, see)),
	}
}

// The two orders of the list of names.
const (
	orderKew    = "kew"
	orderFamily = "family"
)

// ordered is every nut by its name at Kew or by its family.
func (b *Book) ordered(id string, from int) (leaves.Leaf, bool) {
	fact := map[string]string{orderKew: kewFact, orderFamily: familyFact}[id]
	if fact == "" {
		return leaves.Leaf{}, false
	}
	of := b.all(nut)
	slices.SortStableFunc(of, func(x, y *almanac.Thing) int {
		return cmp.Or(cmp.Compare(factOf(x, fact), factOf(y, fact)), cmp.Compare(x.Name, y.Name))
	})
	l := compendium.List{Title: "Nuts by Kew's name", Credit: "Names: " + kewWhole + ".", Wide: listWide, Tall: listTall, Middle: way("Whose name?", Nuts, namesView, "")}
	if id == orderFamily {
		l.Title = "Nuts by family"
	}
	for _, t := range of {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Under, Under: t.Name, End: factOf(t, familyFact), Act: b.pages.Act(refer(nut, t.ID))})
	}
	return l.Leaf(from), true
}

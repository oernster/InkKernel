package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/told"
)

// The views of History that are this app's own.
const (
	butterView   = "butter"
	disputesView = "disputes"
	tombsView    = "tombs"
)

// told is the line of time with the pages behind it (FR-076 to FR-079).
func (b *Book) told() compendium.History {
	return compendium.History{
		Pages: b.pages, Subject: History, Credit: "Words: " + wiki + "; papers, " + byTheCC + ". Each has its own credit.",
		Pace:    dates.Pace{{From: -800000, To: -10000, Step: 200000, Share: 25}, {From: -10000, To: 1000, Step: 1000, Share: 30}, {From: 1000, To: 1700, Step: 100, Share: 15}, {From: 1700, To: 2010, Step: 50, Share: 30}},
		Regions: []compendium.Region{{Name: "Europe", Of: "Europe"}, {Name: "Asia", Of: "Asia"}, {Name: "Africa", Of: "Africa"}, {Name: "Oceania", Of: "Oceania"}, {Name: "South America", Of: "South America"}, {Name: "North America", Of: "North and Central America"}},
		Dates:   datesWide,
		Ways:    []told.Ref{"page/butter", "page/disputes", "page/customs", "page/two-walnuts"},
	}
}

// grafted is the moment whose page has the drawing of a graft on it.
const grafted = "antoine-grafts-the-paper-shell-pecan"

func (b *Book) past(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case butterView:
		return b.whose(), true
	case disputesView:
		return b.disputes(at.From), true
	case tombsView:
		return b.walnutsPainted(), true
	}
	out, has := b.history.Leaf(at)
	if at.View == compendium.MomentView && has {
		out.Title = out.Called
		if at.ID == grafted {
			return withGraft(out), has
		}
		out = nearBelow(out)
	}
	return out, has
}

// datesWide is the room of a date such as "Nearly 31,000 years ago".
const datesWide = 450

// listed is where a page names those of the same kind, after their heading.
func listed(of []leaves.Block) int {
	return slices.IndexFunc(of, func(b leaves.Block) bool { _, is := b.(leaves.Items); return is })
}

// withGraft is the page of a moment with a graft drawn on it in place of those of its kind. The landscape layout has it
// under the photographs, which stand side by side there.
func withGraft(of leaves.Leaf) leaves.Leaf {
	drawing := these(bar("A graft, drawn to explain", ""), leaves.Draw{What: graft, Low: 300, Most: 560, Weight: 1})
	put := func(blocks []leaves.Block, instead ...leaves.Block) []leaves.Block {
		at := listed(blocks)
		return slices.Concat(blocks[:at-1], instead, blocks[at+1:])
	}
	shots := of.Wide[0].Blocks
	half := len(shots) / 2
	of.Wide = []leaves.Column{{Share: of.Wide[0].Share, Blocks: append(these(pair(1, shots[:half], shots[half:])), drawing...)}, {Share: of.Wide[1].Share, Blocks: put(of.Wide[1].Blocks)}}
	of.Tall = put(of.Tall, drawing...)
	return of
}

// nearBelow is the page of a moment with those of its kind under its photograph in the landscape layout, since what is
// told of it needs the room beside. Its date stands under the name there, for want of width.
func nearBelow(of leaves.Leaf) leaves.Leaf {
	const most, low = 2, 84
	right := of.Wide[len(of.Wide)-1].Blocks
	at := listed(right)
	if at < 1 {
		return of
	}
	rows := right[at].(leaves.Items)
	below := leaves.Items{Low: low}
	for _, r := range rows.Rows[:min(most, len(rows.Rows))] {
		below.Rows = append(below.Rows, leaves.Item{Name: r.Name, Under: r.Before + ", " + r.Under, Act: r.Act})
	}
	near := these(right[at-1], below)
	of.Wide = slices.Clone(of.Wide)
	of.Wide[0].Blocks = append(slices.Clone(of.Wide[0].Blocks), near...)
	of.Wide[len(of.Wide)-1].Blocks = append(slices.Clone(right[:at-1]), right[at+1:]...)
	return of
}

// whose is what each of those did who are said to have invented peanut butter (FR-078).
func (b *Book) whose() leaves.Leaf {
	words := these(says("Nobody alone. The Aztec and the Inca ground peanuts to a paste long before; the names below are of patents, machines and books."), leaves.Say{Words: b.of(butterView)})
	see := b.named("Look at one", "person/edson", "person/kellogg", "person/carver", "moment/edsons-peanut-paste-patent", "moment/kelloggs-nut-patent", "moment/straubs-peanut-butter-machine", "moment/carvers-105-ways-with-the-peanut", "product/peanut-butter")
	return b.noted(butterView, beside(leaves.Leaf{Title: "Peanut butter: whose?", Kind: compendium.Sourced, Credit: b.credited(butterView), Middle: back(History)}, .8, b.shot(butterView, 0, 620, 0), append(words, see...)))
}

// disputes are the moments that the sources do not agree on, each with why (FR-076).
func (b *Book) disputes(from int) leaves.Leaf {
	const wide, tall = 8, 10
	of := b.Almanac.Moments.Where(func(m *almanac.Moment) bool { return m.Contested != "" })
	page := func(each int) []leaves.Block {
		p := leaves.PartOf(len(of), each, from)
		table := leaves.Table{Heads: []string{"When", "What", "Why it is doubted"}, Shares: []float64{.9, 1.2, 1.9}, Px: 32, Low: 96, Most: 170}
		for _, m := range of[p.From:p.To] {
			table.Rows, table.Acts = append(table.Rows, []string{m.Date, m.Name, m.Contested}), append(table.Acts, b.pages.Act(told.Ref(almanac.MomentSort+"/"+m.ID)))
		}
		return these(bar(fmt.Sprintf("%d of the %d moments", len(of), len(b.Almanac.Moments.All())), fmt.Sprintf("%d to %d", p.From+1, p.To)), table)
	}
	return leaves.Leaf{
		Title: "Dates in dispute", Kind: compendium.Sourced, Credit: "Each moment is credited on its own page.", Middle: back(History), Listing: leaves.Listing{Rows: len(of), Wide: wide, Tall: tall}, Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}
}

// walnutsPainted is one old picture of two nuts.
func (b *Book) walnutsPainted() leaves.Leaf {
	words := append(these(leaves.Name{Name: "Two walnuts", Under: "Adriaen Coorte, 1702"}, says("A painter gave two nuts a picture to themselves.")), b.named("See also", "nut/persian-walnut", "moment/persian-nut-in-macedonia", "moment/walnuts-spread-through-europe")...)
	return b.noted(tombsView, beside(leaves.Leaf{Title: "Two walnuts, painted", Kind: compendium.Sourced, Credit: b.credited(tombsView), Middle: back(History)}, 1.4, b.shot(tombsView, 0, 700, 0), words))
}

// graft is a twig of one tree set into the wood of another, drawn to explain.
func graft(r leaves.Room) (out []leaves.Mark) {
	const whole, px, line = 600.0, 36, 42
	size, middle := r.H/whole, r.W*.32
	at := func(x, y float64) [2]float64 { return [2]float64{middle + x*size, y * size} }
	wood, twig := leaves.Fill{Hue: leaves.Orange, Pattern: "level"}, leaves.Fill{Hue: leaves.Green, Pattern: "up"}
	out = append(out, filled([][2]float64{at(-90, 590), at(-90, 300), at(90, 300), at(90, 590), at(-90, 590)}, wood, 7), filled([][2]float64{at(-34, 296), at(6, 480), at(46, 296)}, white, inner),
		filled([][2]float64{at(-28, 30), at(40, 30), at(40, 296), at(6, 466), at(-28, 296), at(-28, 30)}, twig, outline))
	for _, leaf := range [][3]float64{{40, 90, 1}, {-28, 160, -1}, {40, 230, 1}} {
		x, y, d := leaf[0], leaf[1], leaf[2]
		out = append(out, filled(joined(bent(at(x, y), at(x+d*40, y-10), at(x+d*44, y-54)), bent(at(x+d*44, y-54), at(x+d*4, y-48), at(x, y))), green, fine))
	}
	for i := range 3 {
		p := at(-98, 330+50*float64(i))
		out = append(out, leaves.Box(p[0], p[1], 196*size, 20*size, white, fine))
	}
	for _, l := range []struct {
		y, to float64
		words string
	}{{130, 40, "a twig of the tree one wants"}, {340, 98, "tied, so that they grow together"}, {540, 90, "the tree that carries it"}} {
		from, to := at(l.to, l.y), at(150, l.y)
		out = append(out, leaves.Line(from[0], from[1], to[0], to[1], 3, leaves.Black))
		x := to[0] + 10
		rows := r.Broken(l.words, px, leaves.Bold, r.W-x)
		for k, words := range rows {
			out = append(out, word(words, x, to[1]+13+line*(float64(k)-float64(len(rows)-1)/2), px, leaves.Bold, leaves.Start, r.W-x))
		}
	}
	return out
}

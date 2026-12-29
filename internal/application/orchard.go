package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"
)

// The views of Orchard.
const (
	orchardView  = "page"
	orchardsView = "pages"
	flowersView  = "flowers"
	beastsView   = "beasts"
)

// orchardShown are the photographs that the subject opens on, each with the page it leads to.
var orchardShown = []struct{ name, says, id, of string }{
	{"Almond shaker", "one tree, before and after", "almond-california", orchard}, {"Chestnut blight", "in the wood of a cut tree", "blight", orchard}, {"Gall wasp", "galls on sweet chestnut", "gall-wasp", orchard}, {"Hazel catkins", "the male flowers", flowersView, topic},
}

// theTree and theTroubles are the pages that the subject opens on lists, each in a few words.
var (
	theTree     = [][2]string{{"grafting", "two plants made one"}, {"coppicing", "cut to a stump, sprouting again"}, {"pollination", "crops that need managed bees"}, {"biennial-bearing", "a heavy year, then a light one"}, {"chilling", "cold before blossom"}}
	theTroubles = [][2]string{{"blight", "American chestnut"}, {"nut-weevil", "hazelnut"}, {"rosette", "peanut"}, {"lethal-yellowing", "coconut"}, {"pecan-scab", "pecan"}}
)

// troubled are the groups of the orchard's pages that are of what harms the tree or its nuts.
var troubled = []string{"Who takes them", "Blight and fungus"}

func (b *Book) orchard(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.inTheOrchard(), true
	case orchardsView:
		return b.list("All about the orchard", orchard, b.all(orchard), at.From, back(Orchard)), true
	case orchardView:
		return b.thing(orchard, at.ID, b.all(orchard), nil)
	case flowersView:
		return b.flowers(), true
	case beastsView:
		return b.beasts(), true
	}
	return leaves.Leaf{}, false
}

// inTheOrchard is the page the subject opens on (FR-054).
func (b *Book) inTheOrchard() leaves.Leaf {
	all := b.all(orchard)
	troubles := 0
	for _, t := range all {
		if slices.Contains(troubled, t.Group) {
			troubles++
		}
	}
	var cards []leaves.Card
	for _, s := range orchardShown {
		c := leaves.Card{Name: s.name, Under: []string{s.says}, Picture: b.pages.Face(b.one(s.of, s.id)), Act: leaves.To(leaves.At(Orchard, flowersView, ""))}
		if s.of == orchard {
			c.Act = b.pages.Act(refer(orchard, s.id))
		}
		cards = append(cards, c)
	}
	items := func(of [][2]string) leaves.Items {
		out := leaves.Items{Low: 88, Most: 124}
		for _, r := range of {
			out.Rows = append(out.Rows, leaves.Item{Name: b.one(orchard, r[0]).Name, Under: r[1], Act: b.pages.Act(refer(orchard, r[0]))})
		}
		return out
	}
	head := bar("In the orchard", fmt.Sprintf("%d of %d pages", len(cards), len(all)))
	words := leaves.Say{Words: b.of("blight")}
	lists := func(n int) []leaves.Block {
		return these(bar("The tree", ""), items(theTree), bar("Its troubles", fmt.Sprintf("%d of %d", n, troubles)), items(theTroubles[:n]))
	}
	return leaves.Leaf{
		Title: subjects[Orchard-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1.35, Blocks: these(head, leaves.Grid{Cards: cards, Across: 2, Gap: 14, Px: 40, Low: 380}, words)}, {Share: 1, Blocks: lists(len(theTroubles) - 1)}},
		Tall: flat(these(head, leaves.Grid{Cards: cards, Across: len(cards), Gap: 10, Px: 34, Low: 310}, words), lists(len(theTroubles))),
		Foot: []leaves.Button{way("From catkin to nut", Orchard, flowersView, ""), way("Who takes them", Orchard, beastsView, ""), way(fmt.Sprintf("All %d pages", len(all)), Orchard, orchardsView, "")},
	}
}

// flowers is the way from two sorts of flower to the nut, with how long it takes (FR-055).
func (b *Book) flowers() leaves.Leaf {
	name := leaves.Name{Name: "Two sorts of flower", Under: "on one hazel"}
	shots := pair(1.2, b.shot(flowersView, 0, 360, 560), b.shot(flowersView, 1, 360, 560))
	words := leaves.Say{Words: b.of(flowersView, "A catkin", "In many of these plants")}
	long := these(bar("How long it takes", ""), leaves.Draw{What: b.ripening, Low: 400, Most: 560, Weight: 1})
	bees := leaves.Say{Words: b.of(flowersView, "Brazil nut trees")}
	see := b.named("See also", "nut/hazelnut", "nut/beech-nut", "nut/korean-pine", "nut/brazil-nut")
	return b.noted(flowersView, leaves.Leaf{
		Title: "From catkin to nut", Kind: compendium.Sourced, Credit: b.credited(flowersView), Middle: back(Orchard),
		Wide: []leaves.Column{{Share: 1.25, Blocks: flat(these(shots), long)}, {Share: 1, Blocks: flat(these(name, words, bees), see)}}, Tall: flat(these(name, shots, words), long, these(bees), see),
		Foot: []leaves.Button{{Label: "On years and off years", Act: b.pages.Act("orchard/biennial-bearing")}},
	})
}

// ripening is how many months three nuts take from pollination to ripe seed.
func (b *Book) ripening(r leaves.Room) (out []leaves.Mark) {
	const left, foot, right, every, px, drop = 400, 90, 130, 3, 38, 13
	of := b.Sets.Ripe
	last := 0
	for _, n := range of {
		last = max(last, n.To)
	}
	base := r.H - foot
	at := func(month int) float64 { return left + float64(month)/float64(last)*(r.W-left-right) }
	for m := 0; m <= last; m += every {
		hue, wide := leaves.Grey, 2.0
		if m == 0 {
			hue, wide = leaves.Black, 5
		}
		out = append(out, leaves.Line(at(m), 0, at(m), base, wide, hue), word(figure(m), at(m), base+40, 32, leaves.Plain, leaves.Middle, foot))
	}
	each := base / float64(len(of))
	for i, n := range of {
		y, deep := each*(float64(i)+.24), each*.52
		out = append(out, word(n.Name, 0, y+deep/2+drop, px, leaves.Bold, leaves.Start, left-20), leaves.Box(at(0), y, at(n.From)-at(0), deep, green, 4))
		said := figure(n.From)
		if n.To > n.From {
			out = append(out, leaves.Box(at(n.From), y, at(n.To)-at(n.From), deep, leaves.Fill{Hue: leaves.Green, Pattern: "up"}, 4))
			said = fmt.Sprintf("%d to %d", n.From, n.To)
		}
		out = append(out, word(said, at(n.To)+14, y+deep/2+drop, px, leaves.Bold, leaves.Start, right-14))
	}
	return append(out, word("months from pollination to ripe seed", r.W, base+82, px-4, leaves.Plain, leaves.End, r.W))
}

// beasts are the animals that take nuts and how much of their food these are (FR-056).
func (b *Book) beasts() leaves.Leaf {
	under := []string{"at pine cones", "at its store", "asleep in the hand", "one egg in a nut"}
	names := []string{"Clark's nutcracker", "Acorn woodpecker", "Hazel dormouse", "Nut weevil"}
	of := b.one(topic, beastsView) // the last of its photographs is credited on the page of the weevil
	var cards []leaves.Card
	for i, id := range of.Photographs {
		c := leaves.Card{Name: names[i], Picture: b.pages.Picture(id)}
		if under[i] != "" {
			c.Under = []string{under[i]}
		}
		if strings.HasPrefix(names[i], "Nut") {
			c.Act = b.pages.Act("orchard/nut-weevil")
		}
		cards = append(cards, c)
	}
	grid := func(low int) []leaves.Block {
		return these(bar("Birds, a mouse, a beetle", ""), leaves.Grid{Cards: cards, Across: 2, Gap: 14, Px: 40, Low: low})
	}
	share := these(bar("Part of what they eat", "of 100 parts"), leaves.Draw{What: b.meals, Low: 400, Most: 620, Weight: .5}, leaves.Note{Words: "The Kellogg oak's acorns and the licuri palm have pages of their own under Nuts."})
	return b.noted(beastsView, leaves.Leaf{
		Title: "Who takes them", Kind: compendium.Sourced, Credit: b.pages.Credit([]cited.Words{of.Asides[0].Words}, of.Photographs[:3]...), Middle: back(Orchard),
		Wide: []leaves.Column{{Share: 1.2, Blocks: grid(370)}, {Share: 1, Blocks: flat(share, b.asides(beastsView))}}, Tall: flat(grid(300), share, b.asides(beastsView)),
		Foot: []leaves.Button{{Label: "On years and off years", Act: b.pages.Act("orchard/biennial-bearing")}, {Label: "Nut weevil", Act: b.pages.Act("orchard/nut-weevil")}},
	})
}

// meals is what part of an animal's food one nut is, a whole box for all of it.
func (b *Book) meals(r leaves.Room) (out []leaves.Mark) {
	const px, small, head, rest, edge = 38, 34, 52, 116, 4
	each := r.H / float64(len(b.Sets.Eaten))
	for i, e := range b.Sets.Eaten {
		y := each * float64(i)
		out = append(out, word(e.Who, 0, y+px, px, leaves.Bold, leaves.Start, r.W*.62), word(e.How+" "+leaves.Num(e.Percent)+"%", r.W, y+px, px, leaves.Bold, leaves.End, r.W*.36), leaves.Box(0, y+head, r.W, each-rest, white, edge),
			leaves.Box(0, y+head, r.W*e.Percent/hundred, each-rest, leaves.Fill{Hue: leaves.Orange, Pattern: "up"}, edge), word(e.What, 0, y+each-24, small, leaves.Plain, leaves.Start, r.W))
	}
	return out
}

// hundred is the whole that a share is of.
const hundred = 100

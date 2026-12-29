package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
)

// inThisApp is over the ways that an app's own pages add to those of the data.
const inThisApp = "In this app"

// warned is what some sources warn of, in one red frame.
func warned(said []string, from []cited.Words) leaves.Warn {
	return leaves.Warn{Title: caution, Words: strings.Join(said, " "), Whose: strings.TrimSuffix(whose(from, nil), ".")}
}

// portrait is the page of a thing. A nut and a look-alike have one photograph over their facts, beside their words, with
// every way on together; the page of any other thing is that of every almanac.
func (b *Book) portrait(p compendium.Page) leaves.Leaf {
	const share, low, most, small = .89, 360, 820, 360
	sort, _ := p.Ref.Of()
	t := p.Thing
	if sort != nut && sort != alike || len(t.Photographs) == 0 {
		return b.pages.Leaf(p)
	}
	p.Shots = 1
	out := b.pages.Leaf(p)
	var on []leaves.Button
	var more []leaves.Block
	for _, m := range p.More {
		if see, is := m.(leaves.See); is {
			on = append(on, see.Ways...)
			continue
		}
		more = append(more, m)
	}
	for _, ref := range t.See {
		if to, has := b.pages.Link(ref); has {
			on = append(on, leaves.Button{Label: to.Name, Act: leaves.To(to.Link)})
		}
	}
	facts := make([][2]string, len(t.Facts))
	for i, f := range t.Facts {
		facts[i] = [2]string{f.Name, f.Value}
	}
	shot := func(low, most int) []leaves.Block { return b.pages.Shot(t.Photographs[0], low, most, 1) }
	name, about := these(leaves.Name{Name: t.Name, Under: t.Under}), these(leaves.Facts{Rows: facts})
	told := slices.Clone(p.First)
	if words := t.Says(); len(words) > 0 {
		told = append(told, leaves.Say{Words: words, Plus: 2})
	}
	asides := asided(t)
	own, like := on[:len(on)-len(t.See)], on[len(on)-len(t.See):]
	out.Wide = evenly(share, flat(shot(low, 0), about), flat(name, told), asides, flat(more, these(ways("See also", own...))), these(ways("Like it", like...)))
	told = append(append(told, asides...), more...)
	if len(on) > 0 {
		told = append(told, ways("See also", on...))
	}
	if len(p.First) > 0 {
		out.Tall = flat(these(pair(share, shot(small, 0), flat(name, about))), told)
	} else {
		out.Tall = flat(shot(low, most), name, about, told)
	}
	return out
}

// nut is the page of one, with the ways to all that the app knows of it (FR-027).
func (b *Book) nut(id string) (leaves.Leaf, bool) {
	return b.thing(nut, id, b.all(nut), func(t *almanac.Thing, p *compendium.Page) {
		ref := refer(nut, id)
		p.Facts = [][2]string{}
		var to []leaves.Button
		if c, has := b.Sets.CrackedAs(ref); has {
			to = append(to, way("Force: "+leaves.Num(c.Force)+" N", Cracking, forceView, ""))
		}
		if n := len(b.Almanac.Group(protected, id)); n > 0 {
			to = append(to, way(fmt.Sprintf("Protected names: %d", n), World, protectedsView, byNutID+id))
		}
		if n := len(b.Almanac.Making(ref)); n > 0 {
			to = append(to, way(fmt.Sprintf("Recipes: %d", n), Kitchen, ofView, id))
		}
		for i, c := range b.Crops {
			if slices.Contains(c.See, ref) {
				to = append(to, leaves.Button{Label: "Harvest: " + strings.ToLower(c.Name), Act: leaves.To(leaves.At(World, harvestView, ""), leaves.Preset{Dial: cropDial, To: i})})
			}
		}
		if l := b.lawOf(ref); l != nil {
			to = append(to, way("Named for allergy", Care, namedView, id))
		}
		to = append(to, beyond[id]...)
		p.More = append(p.More, ways(inThisApp, to...))
		if len(b.Larder.Of(ref)) > 0 {
			p.Foot = append(p.Foot, way("In figures", Nuts, figuresView, id))
		}
		if to, has := atFoot[id]; has {
			p.Foot = append(p.Foot, to)
		}
	})
}

// atFoot are the ways from a nut to the one page that nobody should miss who reads of it.
var atFoot = map[string]leaves.Button{
	"almond": way("Bitter almond", Care, kernelsView, ""), "cashew": way("Its shell", Care, cashewView, ""), "sweet-chestnut": way("Which chestnut?", Care, horseView, ""), "hazelnut": way("Its flowers", Orchard, flowersView, ""),
}

// beyond are the ways from a nut to the pages that tell more of it.
var beyond = map[string][]leaves.Button{
	"almond":           {way("Marzipan", Making, marzipanView, "")},
	"apricot-kernel":   {way("What the authorities say", Care, kernelsView, "")},
	"bunya-nut":        {way("The bunya gatherings", World, bunyaView, "")},
	"monkey-puzzle":    {way("The pehuén forest", World, pehuenView, "")},
	"peanut":           {way("Peanut butter: whose?", History, butterView, ""), way("Why the big ones rise", Cracking, shakenView, "")},
	"brazil-nut":       {way("Gathered, not grown", World, gatheredView, ""), way("Nut by nut", Science, seleniumView, ""), way("Why the big ones rise", Cracking, shakenView, "")},
	"macadamia":        {way("Inside a macadamia's shell", Cracking, wallView, "")},
	"persian-walnut":   {way("The walnut quarrel", IsNut, quarrelView, ""), way("A jigsaw of stone cells", Cracking, puzzleView, "")},
	"pistachio":        {way("A jigsaw of stone cells", Cracking, puzzleView, "")},
	"pecan":            {way("The walnut quarrel", IsNut, quarrelView, ""), way("Dry enough to open", Science, dryView, "")},
	"stone-pine":       {way("Who takes them", Orchard, beastsView, "")},
	"beaked-hazelnut":  {way("From catkin to nut", Orchard, flowersView, "")},
	"coconut":          {way("Opening a coconut", Cracking, openingView, "")},
	"shagbark-hickory": {way("The walnut quarrel", IsNut, quarrelView, "")},
	"black-walnut":     {way("The walnut quarrel", IsNut, quarrelView, "")},
}

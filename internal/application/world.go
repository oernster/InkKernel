package application

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/crops"
)

// The views of World.
const (
	placeView      = "place"
	placesView     = "places"
	aroundView     = "around"
	protectedView  = "protected"
	protectedsView = "protected-names"
	customView     = "custom"
	customsView    = "customs"
	harvestView    = "harvest"
	landsView      = "lands"
	cropsView      = "crops"
	bunyaView      = "bunya"
	pehuenView     = "pehuen"
	gatheredView   = "gathered"
)

// The orders of the lists of World; byNutID begins the ID of a list of one nut alone.
const (
	byTheNut  = "nut"
	byTheLand = "land"
	byState   = "state"
	byNutID   = "nut-"
)

// The parts of the world that the maps show.
var (
	worldOf  = geography.Extent{West: -130, South: -45, East: 180, North: 60, Squeeze: 1, MostZoom: 1}
	aroundOf = geography.Extent{West: -10, South: 30, East: 46, North: 48, Squeeze: .8, MostZoom: 1}
	bunyaOf  = geography.Extent{West: 138, South: -39, East: 155.5, North: -15, Squeeze: .9, MostZoom: 1}
	pehuenOf = geography.Extent{West: -82, South: -56, East: -58, North: -28, Squeeze: .8, MostZoom: 1}
)

// kindred are nuts that have one mark on the map.
type kindred struct {
	words string
	of    []told.Ref
	shape leaves.Shape
	hue   string
}

var marks = []kindred{
	{"almond, pistachio", []told.Ref{"nut/almond", "nut/pistachio"}, leaves.Round, leaves.Green}, {"walnuts, pecan", []told.Ref{"nut/persian-walnut", "nut/black-walnut", "nut/pecan"}, leaves.Square, leaves.Orange},
	{"hazelnut, chestnut", []told.Ref{"nut/hazelnut", "nut/sweet-chestnut"}, leaves.Up, leaves.Red}, {"peanut", []told.Ref{"nut/peanut"}, leaves.Down, leaves.Yellow},
	{"cashew, Brazil nut", []told.Ref{"nut/cashew", "nut/brazil-nut"}, leaves.Diamond, leaves.Cyan}, {"coconut, areca, pili", []told.Ref{"nut/coconut", "alike/areca-nut", "nut/pili-nut"}, leaves.Round, leaves.Blue},
	{"macadamia, bunya", []told.Ref{"nut/macadamia", "nut/bunya-nut"}, leaves.Square, leaves.Purple}, {"cone seeds, argan, kola, shea", nil, leaves.Up, leaves.White},
}

// markOf is the mark of a place: that of the first nut its words name.
func markOf(t *almanac.Thing) int {
	i := slices.IndexFunc(marks, func(m kindred) bool { return slices.Contains(m.of, t.See[0]) })
	if i < 0 {
		return len(marks) - 1
	}
	return i
}

func (b *Book) worldRack(r dials.Rack) {
	c := upTo(len(b.Crops) - 1)
	c.First = max(0, slices.IndexFunc(b.Crops, func(o *crops.Crop) bool { return o.ID == firstCrop }))
	r[cropDial] = c
	first, last := b.span()
	r[yearDial] = dials.Dial{Least: first, First: last, Most: last, Per: 1, Taps: [][2]int{{last, 1}}}
}

func (b *Book) world(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.known(), true
	case placesView:
		return b.places(at.ID, at.From), true
	case aroundView:
		return b.around(), true
	case placeView:
		return b.place(at.ID)
	case protectedsView:
		return b.protecteds(at.ID, at.From)
	case protectedView:
		return b.thing(protected, at.ID, b.all(protected), func(t *almanac.Thing, p *compendium.Page) {
			p.Foot = []leaves.Button{{Label: "All for this nut", Act: leaves.To(leaves.At(World, protectedsView, byNutID+t.Group))}}
		})
	case customsView:
		return b.customs(at.ID, at.From)
	case customView:
		return b.thing(custom, at.ID, b.all(custom), func(_ *almanac.Thing, p *compendium.Page) {
			switch at.ID {
			case "bunya-gathering":
				p.Foot = []leaves.Button{way("The gatherings, told whole", World, bunyaView, "")}
			case "ngillatun":
				p.Foot = []leaves.Button{way("The pehuén forest", World, pehuenView, "")}
			}
		})
	case harvestView:
		return b.harvest(d), true
	case landsView:
		return b.lands(at.From, d), true
	case cropsView:
		return b.choice(at.From), true
	case bunyaView:
		return b.bunya(), true
	case pehuenView:
		return b.pehuen(), true
	case gatheredView:
		return b.gathered(), true
	}
	return leaves.Leaf{}, false
}

// marked is a map with the mark of every place in it.
func (b *Book) marked(of geography.Extent, size, edge float64) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		view := of.Whole()
		on := of.On(view, int(r.W), int(r.H))
		out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Edge: edge}}
		for _, dot := range b.Dots {
			at := geography.Place{Lon: dot.Lon, Lat: dot.Lat}
			x, y := on.Pixel(at)
			if x < size || y < size || x > r.W-size || y > r.H-size {
				continue
			}
			m := marks[markOf(b.one(place, dot.ID))]
			out = append(out, leaves.Dot(x, y, m.shape, m.hue, size)...)
		}
		return append(out, leaves.Poly{At: [][2]float64{{0, 0}, {r.W, 0}, {r.W, r.H}, {0, r.H}, {0, 0}}, Edge: inner})
	}
}

// keyed is the key of a map: the marks that are on it, each with how many places there have it.
func (b *Book) keyed(of geography.Extent, across int) leaves.Draw {
	const line, size, px = 50, 14, 34
	many := make([]int, len(marks))
	for _, dot := range b.Dots {
		if of.Has(geography.Place{Lon: dot.Lon, Lat: dot.Lat}) {
			many[markOf(b.one(place, dot.ID))]++
		}
	}
	var on []int
	for i, n := range many {
		if n > 0 {
			on = append(on, i)
		}
	}
	high := line * ((len(on) + across - 1) / across)
	return leaves.Draw{Low: high, Most: high, What: func(r leaves.Room) (out []leaves.Mark) {
		each := r.W / float64(across)
		for i, kind := range on {
			m, x, y := marks[kind], each*float64(i%across), float64(line*(i/across))
			out = append(append(out, leaves.Dot(x+20, y+24, m.shape, m.hue, size)...), word(m.words+": "+figure(many[kind]), x+48, y+36, px, leaves.Plain, leaves.Start, each-60))
		}
		return out
	}}
}

// known is the page World opens on: the places that are known for a nut (FR-048).
func (b *Book) known() leaves.Leaf {
	all := b.all(place)
	head := bar("Places known for a nut", figure(len(all)))
	note := leaves.Note{Words: fmt.Sprintf("A place stands under the first nut its words name. Khost, Afghanistan, has no position in the source: %d of %d are on the map.", len(b.Dots), len(all))}
	pages := these(bar("Go to", ""), leaves.Items{Low: 88, Most: 130, Rows: []leaves.Item{
		row("Harvests, year by year", count(len(b.Crops), "crops, FAO"), "", leaves.At(World, harvestView, "")), row("Protected names", "two registers", "", leaves.At(World, protectedsView, "")), row("Customs", figure(len(b.all(custom)))+", each with its country", "", leaves.At(World, customsView, "")),
		row("The bunya gatherings", "Queensland", "", leaves.At(World, bunyaView, "")), row("The pehuén forest", "Chile and Argentina", "", leaves.At(World, pehuenView, "")),
	}})
	see := b.named("Look at a place", "place/rafsanjan", "place/giresun", "place/vinay-isere", "place/kaolack")
	draw := func(low, most int) leaves.Draw {
		return leaves.Draw{What: b.marked(worldOf, 13, 2), Low: low, Most: most, Weight: 1}
	}
	return leaves.Leaf{
		Title: subjects[World-1], Kind: compendium.Sourced, Credit: "Places: " + wiki + ". " + outlines + " Dots, not regions.",
		Wide: []leaves.Column{{Share: 2.1, Blocks: these(head, draw(620, 0), b.keyed(worldOf, 2), note)}, {Share: 1, Blocks: flat(pages, see)}}, Tall: flat(these(head, draw(540, 660), b.keyed(worldOf, 2), note), pages),
		Foot: []leaves.Button{way("Places by nut", World, placesView, byTheNut), way("Places by land", World, placesView, ""), way("The Mediterranean", World, aroundView, "")},
	}
}

// places are all of them by land or by nut.
func (b *Book) places(id string, from int) leaves.Leaf {
	of := b.all(place)
	nuts := func(t *almanac.Thing) string { return factOf(t, "Nuts") }
	key := func(t *almanac.Thing) string { return t.Under }
	l := compendium.List{Title: "Places by land", Credit: "Words: " + wiki + ".", Wide: 16, Tall: 16, Middle: back(World)}
	if id == byTheNut {
		l.Title, key = "Places by nut", nuts
	}
	slices.SortStableFunc(of, func(x, y *almanac.Thing) int { return cmp.Or(cmp.Compare(key(x), key(y)), cmp.Compare(x.Name, y.Name)) })
	for _, t := range of {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Under: t.Under + ": " + nuts(t), Act: b.pages.Act(refer(place, t.ID))})
	}
	return l.Leaf(from)
}

// around is the part of the map where the marks stand close (FR-048).
func (b *Book) around() leaves.Leaf {
	const across = 3
	items := func(across, most int) leaves.Items {
		out := leaves.Items{Across: across, Low: 62, Most: most}
		for _, dot := range b.Dots {
			if aroundOf.Has(geography.Place{Lon: dot.Lon, Lat: dot.Lat}) {
				out.Rows = append(out.Rows, leaves.Item{Name: b.one(place, dot.ID).Name, Act: b.pages.Act(refer(place, dot.ID))})
			}
		}
		return out
	}
	head := bar("Around the Mediterranean", count(len(items(1, 0).Rows), "places"))
	draw := func(low int) leaves.Draw {
		return leaves.Draw{What: b.marked(aroundOf, 16, 3), Low: low, Weight: 1}
	}
	return leaves.Leaf{
		Title: "Around the Mediterranean", Kind: compendium.Sourced, Credit: "Places: " + wiki + ". " + outlines, Middle: back(World),
		Wide: []leaves.Column{{Share: 1.6, Blocks: these(head, draw(700), b.keyed(aroundOf, 2))}, {Share: 1, Blocks: these(items(2, 90))}}, Tall: these(head, draw(600), b.keyed(aroundOf, 2), items(across, 90)),
	}
}

// place is the page of one with a map of the land round it.
func (b *Book) place(id string) (leaves.Leaf, bool) {
	return b.thing(place, id, b.all(place), func(t *almanac.Thing, p *compendium.Page) {
		const wide, tall = 14.0, 8.0
		for _, dot := range b.Dots {
			if dot.ID == id {
				of := geography.Extent{West: dot.Lon - wide, East: dot.Lon + wide, South: dot.Lat - tall, North: dot.Lat + tall, Squeeze: 1, MostZoom: 1}
				p.More = append(p.More, leaves.Draw{What: b.spotted(of, dot, t.Name, false), Low: 360, Most: 760, Weight: 1}, leaves.Note{Words: "The red dot stands where the source puts the place."})
			}
		}
		p.Credit = outlines
	})
}

// spotted is a map with one place on it by its name.
func (b *Book) spotted(of geography.Extent, dot crops.Dot, name string, left bool) leaves.Drawing {
	const size, gap, px = 20, 34, 36
	return func(r leaves.Room) []leaves.Mark {
		view := of.Whole()
		x, y := of.On(view, int(r.W), int(r.H)).Pixel(geography.Place{Lon: dot.Lon, Lat: dot.Lat})
		said := word(name, x+gap, y+13, px, leaves.Bold, leaves.Start, r.W-x-gap-size)
		if left || x > r.W*.6 {
			said = word(name, x-gap, y+13, px, leaves.Bold, leaves.End, x-gap-size)
		}
		said.Halo = true
		fills := map[string]leaves.Fill{dot.Code: {Hue: leaves.White, Pattern: "dots"}}
		return []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Fills: fills, Edge: fine}, leaves.Disc{X: x, Y: y, R: size, Fill: red, Edge: outline}, said,
			leaves.Poly{At: [][2]float64{{0, 0}, {r.W, 0}, {r.W, r.H}, {0, r.H}, {0, 0}}, Edge: inner}}
	}
}

package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"inkkernel/internal/domain/crops"
)

// registers are whose the lists of protected names are.
const registers = "Names: European Commission, CC BY 4.0. United Kingdom: Crown copyright, OGL v3.0."

// What the Also of a protected name holds, in its order: the register, the kind and the state.
const (
	registerAt = iota
	kindAt
	stateAt
)

const (
	union      = "EU"
	registered = "registered"
)

// states are how far a name has come, each with its fill.
var states = []struct {
	id, words string
	fill      leaves.Fill
}{{registered, registered, green}, {"applied", "applied for", leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}}, {"published", "published", leaves.Fill{Hue: leaves.Cyan, Pattern: "dots"}}}

func stateOf(t *almanac.Thing) int {
	return slices.IndexFunc(states, func(s struct {
		id, words string
		fill      leaves.Fill
	}) bool {
		return s.id == t.Also[stateAt]
	})
}

// protectedNuts are the nuts that have a protected name, the most first.
var protectedNuts = []string{"sweet-chestnut", "almond", "pistachio", "hazelnut", "persian-walnut", "tiger-nut", "peanut", "stone-pine"}

// inUnion are the entries of the Union's register for a nut (for all of them without one) by how far they have come.
func (b *Book) inUnion(id string) []*almanac.Thing {
	of := b.Almanac.Of(protected).Where(func(t *almanac.Thing) bool { return t.Also[registerAt] == union && (id == "" || t.Group == id) })
	slices.SortStableFunc(of, func(x, y *almanac.Thing) int {
		return cmp.Or(cmp.Compare(stateOf(x), stateOf(y)), cmp.Compare(x.Name, y.Name))
	})
	return of
}

// protectedRows are entries of the registers as rows.
func (b *Book) protectedRows(of []*almanac.Thing, low, most int) leaves.Items {
	out := leaves.Items{Low: low, Most: most}
	for _, t := range of {
		under := fmt.Sprintf("%s, %s, %s", t.Also[kindAt], t.Under, states[stateOf(t)].words)
		for _, name := range []string{"Protected from", "Applied for on", "Note in the register"} {
			if said := factOf(t, name); said != "" {
				under += ", " + said
			}
		}
		out.Rows = append(out.Rows, leaves.Item{Name: t.Name, Under: under, End: t.Also[registerAt], Act: b.pages.Act(refer(protected, t.ID))})
	}
	return out
}

// protecteds are the names that only one place may use (FR-050): the chart of them, else a list.
func (b *Book) protecteds(id string, from int) (leaves.Leaf, bool) {
	all := b.all(protected)
	nutOf := func(t *almanac.Thing) string { return b.one(nut, t.Group).Name }
	l := compendium.List{Credit: registers, Wide: listWide, Tall: listTall, Middle: way("Names", World, protectedsView, "")}
	var key func(*almanac.Thing) string
	switch {
	case id == "":
		return b.squared(), true
	case id == byTheNut:
		l.Title, key = "Protected names by nut", nutOf
	case id == byTheLand:
		l.Title, key = "Protected names by land", func(t *almanac.Thing) string { return t.Under }
	case id == byState:
		l.Title, key = "Protected names by state", func(t *almanac.Thing) string { return figure(stateOf(t)) }
	default:
		all = b.Almanac.Group(protected, strings.TrimPrefix(id, byNutID))
		if len(all) == 0 {
			return leaves.Leaf{}, false
		}
		l.Title, key = "Protected names: "+low1(nutOf(all[0])), func(*almanac.Thing) string { return "" }
	}
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Or(cmp.Compare(key(x), key(y)), cmp.Compare(x.Name, y.Name)) })
	l.Rows = b.protectedRows(all, 0, 0).Rows
	if id == byTheNut {
		for i, t := range all {
			l.Rows[i].Name = nutOf(t) + ": " + t.Name
		}
	}
	return l.Leaf(from), true
}

// squared is a square for each entry of the Union's register.
func (b *Book) squared() leaves.Leaf {
	const shown = "pistachio"
	eu := b.inUnion("")
	many := make([]int, len(states))
	for _, t := range eu {
		many[stateOf(t)]++
	}
	key := leaves.Key{Across: len(states)}
	for i, s := range states {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: s.fill, Words: s.words + ": " + figure(many[i])})
	}
	rows := b.inUnion(shown)
	head := bar("One square, one entry", "European Union: "+figure(len(eu)))
	note := says(fmt.Sprintf("Only a registered name is protected. The United Kingdom keeps a register of its own: %d names here, all registered.", len(b.all(protected))-len(eu)))
	left := func(low int) []leaves.Block {
		return these(head, leaves.Draw{What: b.squares(), Low: low, Weight: 1}, key, note)
	}
	right := func(low, most int) []leaves.Block {
		listed := b.protectedRows(rows, low, most)
		for i := range listed.Rows { // the heading says whose register it is
			listed.Rows[i].End = ""
		}
		return these(bar("Pistachio, European Union", count(len(rows), "entries")), listed)
	}
	return leaves.Leaf{
		Title: "Protected names", Kind: compendium.Sourced, Credit: registers, Middle: back(World), Wide: []leaves.Column{{Share: 1.15, Blocks: left(540)}, {Share: 1, Blocks: right(86, 120)}}, Tall: flat(left(420), right(80, 110)),
		Foot: []leaves.Button{way("By nut", World, protectedsView, byTheNut), way("By land", World, protectedsView, byTheLand), way("By state", World, protectedsView, byState)},
	}
}

func (b *Book) squares() leaves.Drawing {
	const left, px, share, room = 210, 38, .68, 60
	most := 0
	for _, id := range protectedNuts {
		most = max(most, len(b.inUnion(id)))
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(protectedNuts))
		size := min((r.W-left-room)/float64(most), each*share)
		for i, id := range protectedNuts {
			y := each*float64(i) + (each-size)/2
			some := b.inUnion(id)
			name := b.one(nut, id).Name
			if id == "sweet-chestnut" || id == "persian-walnut" || id == "stone-pine" {
				name = map[string]string{"sweet-chestnut": "Chestnut", "persian-walnut": "Walnut", "stone-pine": "Pine nut"}[id]
			}
			out = append(out, word(name, 0, y+size/2+13, px, leaves.Bold, leaves.Start, left-10))
			for k, t := range some {
				out = append(out, leaves.Box(left+size*float64(k), y, size-5, size-5, states[stateOf(t)].fill, fine))
			}
			out = append(out, word(figure(len(some)), left+size*float64(len(some))+12, y+size/2+12, 36, leaves.Bold, leaves.Start, room), leaves.Tap{Y: each * float64(i), W: r.W, H: each, Act: leaves.To(leaves.At(World, protectedsView, byNutID+id))})
		}
		return out
	}
}

// customsFirst stand as cards on the page of the customs; customsNext as rows under them.
var (
	customsFirst = []string{"conkers", "baklava", "churchkhela", "dotori-muk"}
	customsNext  = []string{"magosto", "kola-igbo", "pinyon-harvest", "chikki", "coconut-shy", "bunya-gathering"}
)

// customs are what peoples do with nuts, each with its land (FR-051).
func (b *Book) customs(id string, from int) (leaves.Leaf, bool) {
	all := b.all(custom)
	rows := func(of []*almanac.Thing) (out []leaves.Item) {
		for _, t := range of {
			out = append(out, leaves.Item{Name: t.Name, Under: t.Group, Act: b.pages.Act(refer(custom, t.ID))})
		}
		return out
	}
	if id != "" {
		l := compendium.List{Title: "Customs by name", Credit: "Words: " + wiki + ".", Wide: listWide + 2, Tall: listTall, Middle: way("Customs", World, customsView, "")}
		slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Compare(x.Name, y.Name) })
		if id == byTheLand {
			l.Title = "Customs by land"
			slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Compare(x.Group, y.Group) })
		}
		l.Rows = rows(all)
		return l.Leaf(from), id == byTheLand || id == byTheNut
	}
	pick := func(ids []string) (out []*almanac.Thing) {
		for _, id := range ids {
			out = append(out, b.one(custom, id))
		}
		return out
	}
	first, next := pick(customsFirst), pick(customsNext)
	head := bar("Games, sweets and feasts", figure(len(all)))
	cards := b.cards(custom, first, func(t *almanac.Thing) string { return t.Group })
	items := func(most int) leaves.Items { return leaves.Items{Low: 88, Most: most, Rows: rows(next)} }
	told := leaves.Told{Parts: [][2]string{{first[0].Name, first[0].Says()[1]}, {next[1].Name, next[1].Says()[0]}}}
	return leaves.Leaf{
		Title: "Customs", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(World),
		Wide: []leaves.Column{{Share: 1.3, Blocks: these(head, leaves.Grid{Cards: cards, Across: 2, Gap: 14, Px: 42, Low: 400})}, {Share: 1, Blocks: these(bar("More of them", ""), items(120), told)}},
		Tall: these(head, leaves.Grid{Cards: cards, Across: 2, Gap: 14, Px: 42, Low: 400}, bar("More of them", ""), items(92)),
		Foot: []leaves.Button{way("All, by land", World, customsView, byTheLand), way("All, by name", World, customsView, byTheNut)},
	}, true
}

// dotOf is a place on the map by its ID.
func (b *Book) dotOf(id string) crops.Dot {
	return b.Dots[slices.IndexFunc(b.Dots, func(d crops.Dot) bool { return d.ID == id })]
}

// bunya is the gatherings, the proclamation and the driving out on one page (FR-052).
func (b *Book) bunya() leaves.Leaf {
	name := leaves.Name{Name: "When the cones fell", Under: "Bunya Mountains, Queensland"}
	asides := b.one(topic, bunyaView).Asides
	words := func(i int) []string { return asides[i].Words.Sentences }
	first := says(b.of(bunyaView)...)
	law := these(bar("Protected, then not", ""), leaves.Draw{What: b.proclaimed, Low: 180, Most: 230}, says(slices.Concat(words(0), words(1), words(2))...), leaves.Note{Words: "Told in the past tense. No free words by Aboriginal people were found."})
	land := func(low int) []leaves.Block {
		return these(leaves.Draw{What: b.spotted(bunyaOf, b.dotOf("bunya-mountains-national-park"), "Bunya Mountains", true), Low: low, Most: 620, Weight: 1})
	}
	shot := func() []leaves.Block { return b.shot(bunyaView, 0, 330, 0) }
	over := pair(1.2, shot(), land(400))
	over.Weight = 1
	return b.noted(bunyaView, leaves.Leaf{
		Title: "The bunya gatherings", Kind: compendium.Sourced, Credit: b.credited(bunyaView) + " " + outlines, Middle: back(World),
		Wide: []leaves.Column{{Share: .8, Blocks: flat(shot(), land(400))}, {Share: 1.25, Blocks: flat(these(name, first), law)}}, Tall: flat(these(name, over, first), law),
		Foot: []leaves.Button{{Label: b.one(nut, "bunya-nut").Name, Act: b.pages.Act("nut/bunya-nut")}},
	})
}

// proclaimed is the years for which the settlers were kept out, from the two moments of History.
func (b *Book) proclaimed(r leaves.Room) (out []leaves.Mark) {
	const before, after, margin, half, px = 2, 2, 60, 26, 38
	from, to := b.Almanac.Moments.One("bunya-district-closed-to-settlers").Year, b.Almanac.Moments.One("bunya-protection-repealed").Year
	at := func(year int) float64 {
		return margin + float64(year-from+before)/float64(to-from+before+after)*(r.W-2*margin)
	}
	y := r.H * .54
	out = append(out, leaves.Box(at(from), y-half, at(to)-at(from), 2*half, leaves.Fill{Hue: leaves.Green, Pattern: "up"}, inner), leaves.Line(0, y+half, r.W, y+half, outline, leaves.Black))
	for _, m := range []struct {
		year   int
		words  string
		anchor leaves.Anchor
	}{{from, "settlers kept out", leaves.Start}, {to, "repealed", leaves.End}} {
		out = append(out, leaves.Line(at(m.year), y-40, at(m.year), y+40, 7, leaves.Black), word(figure(m.year), at(m.year), y+80, px, leaves.Bold, m.anchor, r.W/3), word(m.words, at(m.year), y-54, px-2, leaves.Plain, m.anchor, r.W/3))
	}
	return out
}

// pehuen is the people that is named for a tree (FR-052).
func (b *Book) pehuen() leaves.Leaf {
	name := leaves.Name{Name: "A people named for a tree", Under: "monkey puzzle, " + b.one(nut, "monkey-puzzle").Under}
	first := says(b.of(pehuenView)...)
	second := leaves.Say{Words: slices.Concat(b.one(nut, "monkey-puzzle").Says()[1:3], b.one(topic, pehuenView).Asides[0].Words.Sentences)}
	see := b.named("See also", "nut/monkey-puzzle", "place/araucania-region", "moment/logging-of-the-monkey-puzzle-banned")
	land := func(low int) []leaves.Block {
		return these(leaves.Draw{What: b.spotted(pehuenOf, b.dotOf("araucania-region"), "Araucanía", false), Low: low, Most: 640, Weight: 1})
	}
	inside := pair(1.15, b.shot(pehuenView, 1, 280, 0), land(320))
	inside.Weight = 1
	over := pair(1, b.shot(pehuenView, 0, 600, 0), flat(b.shot(pehuenView, 1, 260, 0), land(360)))
	over.Weight = 1
	return b.noted(pehuenView, leaves.Leaf{
		Title: "The pehuén forest", Kind: compendium.Sourced, Credit: b.credited(pehuenView) + " " + outlines, Middle: back(World),
		Wide: []leaves.Column{{Share: 1, Blocks: b.shot(pehuenView, 0, 600, 0)}, {Share: 1.25, Blocks: flat(these(name, first, inside, second), see)}}, Tall: flat(these(name, over, first, second), see),
	})
}

// gathered is how the Brazil nut is brought out of the forest.
func (b *Book) gathered() leaves.Leaf {
	facts := leaves.Facts{Rows: [][2]string{{"Nut", b.one(nut, "brazil-nut").Name}, {"Family", factOf(b.one(nut, "brazil-nut"), familyFact)}}}
	return b.noted(gatheredView, beside(leaves.Leaf{Title: "Gathered, not grown", Kind: compendium.Sourced, Credit: b.credited(gatheredView, flowersView), Middle: back(World)}, 1.2, b.shot(gatheredView, 0, 560, 0),
		flat(these(leaves.Say{Words: slices.Concat(b.of(gatheredView), b.of(flowersView, "Brazil nut trees produce")), Plus: 1}, facts), b.shot(gatheredView, 1, 360, 0), b.named("See also", "nut/brazil-nut", "orchard/extractive", "person/mendes", "moment/extractive-reserves-written-into-law"))))
}

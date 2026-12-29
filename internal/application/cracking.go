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

	"inkkernel/internal/domain/measured"
)

// The views of Cracking.
const (
	crackerView  = "cracker"
	crackersView = "crackers"
	forceView    = "force"
	wallView     = "wall"
	puzzleView   = "puzzle"
	shakenView   = "shaken"
	openingView  = "opening"
)

// wallDial sorts the six nuts by their walls where it is 1.
const wallDial = "force.sort"

func crackRack(r dials.Rack) { r[wallDial] = upTo(1) }

// The papers behind the pages of Cracking.
const (
	forcePaper  = "PMC4125148, " + byTheCC
	puzzlePaper = "PMC8355673, " + byTheCC
	shakenPaper = "PMC8055975, " + byTheCC
)

// toForce, toWall, toPuzzle and toShaken are the four pages of what was measured.
var (
	toForce   = way("What it took to crack them", Cracking, forceView, "")
	toWall    = way("Inside a macadamia's shell", Cracking, wallView, "")
	toPuzzle  = way("A jigsaw of stone cells", Cracking, puzzleView, "")
	toLever   = way("Lever tool", Laboratory, leverView, "")
	toBuying  = way("Edible share", Laboratory, shareView, "")
	toPressed = way("Point and plate", Laboratory, pointView, "")
)

func (b *Book) cracking(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.nutcrackers(), true
	case crackersView:
		return b.list("Nutcrackers", cracker, b.all(cracker), at.From, back(Cracking)), true
	case crackerView:
		return b.thing(cracker, at.ID, b.all(cracker), func(t *almanac.Thing, p *compendium.Page) {
			p.More = these(ways("See also", toForce, toLever))
		})
	case forceView:
		return b.force(d), true
	case wallView:
		return b.wall(), true
	case puzzleView:
		return b.puzzle(), true
	case shakenView:
		return b.shaken(), true
	case openingView:
		return b.opening(), true
	}
	return leaves.Leaf{}, false
}

// shownCrackers are how many nutcrackers stand on the page the subject opens on, the rest in their list.
const shownCrackers = 9

// nutcrackers is the page Cracking opens on.
func (b *Book) nutcrackers() leaves.Leaf {
	all := b.all(cracker)
	cards := b.cards(cracker, all[:shownCrackers], func(t *almanac.Thing) string { return t.Under })
	tools := these(bar("Nutcrackers", fmt.Sprintf("%d of %d", len(cards), len(all))), leaves.Grid{Cards: cards, Across: 3, Gap: 12, Px: 36, Low: 260})
	pages := these(bar("Measured and drawn", ""), leaves.Items{Low: 96, Most: 130, Rows: []leaves.Item{
		row("What it took to crack them", "six nuts in one laboratory", "", leaves.At(Cracking, forceView, "")), row("Inside a macadamia's shell", "seven layers", "", leaves.At(Cracking, wallView, "")),
		row("A jigsaw of stone cells", "walnut and pistachio", "", leaves.At(Cracking, puzzleView, "")), row("Why the big ones rise", "Brazil nuts among peanuts", "", leaves.At(Cracking, shakenView, "")),
	}})
	words := leaves.Say{Words: b.of("nutcrackers"), Plus: 1}
	return leaves.Leaf{
		Title: subjects[Cracking-1], Kind: compendium.Sourced, Credit: b.credited("nutcrackers") + " " + eachOwn,
		Wide: []leaves.Column{{Share: 1.7, Blocks: tools}, {Share: 1, Blocks: append(slices.Clone(pages), words)}}, Tall: flat(pages, tools, these(words)),
		Foot: []leaves.Button{way("All nutcrackers", Cracking, crackersView, ""), toLever, toPressed, toBuying},
	}
}

// forceFills tell the six nuts apart, by name.
var forceFills = map[string]leaves.Fill{
	"Peanut": {Hue: leaves.Yellow, Pattern: "dots"}, "Pecan": {Hue: leaves.Orange, Pattern: "up"}, "Walnut": {Hue: leaves.Green, Pattern: "grid"}, "Hazelnut": cyan, "Almond": {Hue: leaves.Yellow, Pattern: "level"}, "Macadamia": red,
}

// force is what it took to crack six nuts, beside how thick their walls are (FR-032).
func (b *Book) force(d leaves.Reckoner) leaves.Leaf {
	of := slices.Clone(b.Sets.Cracked)
	by := leaves.Button{Label: "Sort by wall", Act: leaves.Put(leaves.Preset{Dial: wallDial, To: 1})}
	if d.At(wallDial) > 0 {
		slices.SortStableFunc(of, func(x, y measured.Cracked) int { return cmp.Compare(x.Wall, y.Wall) })
		by = leaves.Button{Label: "Sort by force", Act: leaves.Put(leaves.Preset{Dial: wallDial})}
	}
	weakest := func(x, y measured.Cracked) int { return cmp.Compare(x.Force, y.Force) }
	least, most := slices.MinFunc(of, weakest), slices.MaxFunc(of, weakest)
	const tens = 10
	apart := map[int]string{3: "Thirty times apart"}[int(most.Force/least.Force)/tens]
	name := leaves.Name{Name: apart, Under: "from the peanut to the macadamia"}
	chart := these(bar("Six nuts pressed until they broke", ""), leaves.Draw{What: pressed(of), Low: 720, Weight: 1})
	told := these(leaves.Say{Words: []string{"The almond's wall is the thickest of the six; the macadamia's is thinner and took more than twice the force. Force alone does not tell how strong a shell is."}, Plus: 1, Whole: true},
		leaves.Facts{Rows: [][2]string{{"Tried", fmt.Sprintf("%d of each; %d macadamias", least.Tried, most.Tried)}, {"Pressed", "5 mm a minute"}, {"Seam", "upright"}, {"Walnut's greatest force", notKnown}}},
		says("The walnut's greatest force is printed below its own mean: a slip, so it is left out. No other laboratory's forces stand here."), ways("See also", toWall, toLever))
	return leaves.Leaf{
		Title: "What it took to crack them", Kind: compendium.Measured, Credit: forcePaper + ", Table 1. One laboratory, one speed, one direction.", Middle: back(Cracking),
		Wide: []leaves.Column{{Share: 1.9, Blocks: chart}, {Share: 1, Blocks: flat(these(name), told)}}, Tall: flat(these(name), chart, told),
		Foot: []leaves.Button{by, theStudy("shell-forces")},
	}
}

// theStudy is the way to a paper.
func theStudy(id string) leaves.Button { return way("The study", Science, studyView, id) }

// pressed is a bar for each nut with its spread and its wall beside it.
func pressed(of []measured.Cracked) leaves.Drawing {
	const (
		left, wall, foot, head = 276, 230, 96, 50
		most, step, tick       = 3000, 500, 1000
		px, small, drop        = 40, 32, 14
		perMillimetre          = 42
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		base := r.H - foot
		each, room := (base-head)/float64(len(of)), r.W-left-wall-60
		at := func(v float64) float64 { return left + v/(most+step/2)*room }
		out = append(out, word("force to break it, newtons", left, 32, 34, leaves.Bold, leaves.Start, room), word("wall, mm", r.W, 32, 34, leaves.Bold, leaves.End, wall))
		for v := 0; v <= most; v += step {
			wide, ink := 2.0, leaves.Grey
			if v == 0 {
				wide, ink = outline, leaves.Black
			}
			out = append(out, leaves.Line(at(float64(v)), head, at(float64(v)), base, wide, ink))
			if v%tick == 0 {
				out = append(out, word(leaves.Num(float64(v)), at(float64(v)), base+42, small, leaves.Plain, leaves.Middle, tick))
			}
		}
		for i, c := range of {
			mid := head + each*(float64(i)+.5)
			deep, from, to := each*.52, at(c.Force-c.Spread), at(c.Force+c.Spread)
			out = append(out, word(c.Name, 0, mid+drop, px, leaves.Bold, leaves.Start, left-drop), leaves.Box(left, mid-deep/2, at(c.Force)-left, deep, forceFills[c.Name], inner), leaves.Line(from, mid, to, mid, 6, leaves.Black))
			for _, x := range []float64{from, to} {
				out = append(out, leaves.Line(x, mid-16, x, mid+16, 6, leaves.Black))
			}
			said := word(leaves.Num(c.Force), to+16, mid+drop, px, leaves.Bold, leaves.Start, wall)
			said.Halo = true
			thick := c.Wall * perMillimetre
			out = append(out, said, leaves.Box(r.W-90-thick, mid-each/2+8, thick, each-16, shellF, inner), word(leaves.Num(c.Wall), r.W, mid+drop, 38, leaves.Bold, leaves.End, 84))
		}
		return append(out, word("the line through the end of a bar: standard deviation", left, r.H-8, small, leaves.Plain, leaves.Start, r.W-left))
	}
}

// wall is the shell of a macadamia, layer by layer and to scale (FR-033).
func (b *Book) wall() leaves.Leaf {
	table := leaves.Table{Heads: []string{"Layer", "µm", "spread"}, Shares: []float64{2.2, .9, .8}, Px: 34, Low: 52, Most: 70}
	for _, l := range b.Sets.Layers {
		table.Rows = append(table.Rows, []string{l.Code + ": " + l.Name, l.Says, l.Spread})
	}
	whole, _ := b.Sets.CrackedAs(refer(nut, "macadamia"))
	return b.noted(wallView, beside(leaves.Leaf{
		Title: toWall.Label, Kind: compendium.Measured, Credit: forcePaper + ", Table 2: mean and standard deviation. Layers named in our words.", Middle: back(Cracking),
		Foot: []leaves.Button{{Label: "The other five shells", Act: leaves.To(leaves.At(Cracking, forceView, ""), leaves.Preset{Dial: wallDial, To: 1})}, theStudy("macadamia-shell-layers")},
	}, 1.5, these(bar("The wall from outside to inside, to scale", ""), leaves.Draw{What: layered(b.Sets.Layers), Low: 735, Weight: 1}),
		these(leaves.Name{Name: "Seven layers in " + leaves.Num(whole.Wall) + " mm", Under: "macadamia, " + b.one(nut, "macadamia").Under}, table, says("Two layers make nearly nine tenths of it: stone cells outside, bundles of fibres within."), ways("See also", toForce))))
}

// layerFills tell the layers of the wall apart, from the outside in.
var layerFills = []leaves.Fill{
	black, {Hue: leaves.Orange, Pattern: "waves"}, {Hue: leaves.Yellow, Pattern: "level"}, {Hue: leaves.Orange, Pattern: "waves"}, white, {Hue: leaves.Red, Pattern: "up"}, black,
}

// largeFrom is the first of the inner layers, which are too thin to be seen at the scale of the whole.
const largeFrom = 3

// layered is the wall at one scale with its inner layers drawn again beside it, larger.
func layered(of []measured.Layer) leaves.Drawing {
	const top, ends, least, roomy, px, small = 40, 70, 12, 60, 36, 32
	return func(r leaves.Room) (out []leaves.Mark) {
		whole, thin, last := 0.0, 0.0, 0.0
		for i, l := range of {
			whole += l.Deep
			if i >= largeFrom {
				thin += max(l.Deep, least)
				last += l.Deep
			}
		}
		one, big, wide, high := r.W*.16, r.W*.49, r.W*.23, r.H-ends
		out = append(out, word("outside", one+wide/2, 28, small, leaves.Slanted, leaves.Middle, wide), word("inside, towards the kernel", one+wide/2, r.H-6, small, leaves.Slanted, leaves.Middle, wide*1.5),
			word("the last "+leaves.Digits(last, 3)+" µm, larger", big+wide/2, 28, small, leaves.Slanted, leaves.Middle, wide*1.7), word("outer skin", one-14, top+least, small, leaves.Plain, leaves.End, one-14))
		y, from := float64(top), 0.0
		for i, l := range of {
			deep := l.Deep / whole * high
			if i == largeFrom {
				from = y
			}
			edge := 4.0
			if l.Deep < roomy {
				edge = 2
			}
			out = append(out, leaves.Box(one, y, wide, max(deep, fine), layerFills[i], edge))
			if i > 0 && i < largeFrom {
				mid := y + deep/2
				out = append(out, leaves.Box(one+14, mid-50, wide-28, 96, white, 0), word(shortLayer(l.Name), one+wide/2, mid-6, px, leaves.Bold, leaves.Middle, wide-34), word(l.Says+" µm", one+wide/2, mid+34, 34, leaves.Plain, leaves.Middle, wide-34))
			}
			y += deep
		}
		out = append(out, leaves.Line(one+wide, from, big, top, fine, leaves.Black), leaves.Line(one+wide, y, big, top+high, fine, leaves.Black))
		p, side := float64(top), big+wide+16
		for i, l := range of[largeFrom:] {
			deep := max(l.Deep, least) / thin * high
			out = append(out, leaves.Box(big, p, wide, deep, layerFills[largeFrom+i], inner))
			drop := deep/2 + least
			if deep > roomy {
				drop = deep/2 - 6
				out = append(out, word(l.Says+" µm", side, p+deep/2+34, 34, leaves.Plain, leaves.Start, r.W-side))
			}
			out = append(out, word(l.Name, side, p+drop, px, leaves.Bold, leaves.Start, r.W-side))
			p += deep
		}
		return out
	}
}

// shortLayer is what stands within a layer of the drawing, where the table beside it has the name whole.
func shortLayer(name string) string { return strings.TrimPrefix(name, "bundles of ") }

// opening is a coconut whole and opened, with the figures of its layers a tap away.
func (b *Book) opening() leaves.Leaf {
	return b.about(openingView, both(leaves.Leaf{
		Title: "Opening a coconut", Kind: compendium.Sourced, Credit: b.credited(openingView), Middle: back(Cracking), Foot: []leaves.Button{{Label: "Its layers, measured", Act: leaves.To(leaves.At(Science, studyView, "coconut-shell"))}},
	}, flat(b.shot(openingView, 0, 700, 0), these(says("The page shows a coconut before and after. No source kept here says how best to open one, so this page does not.")), b.named("See also", "nut/coconut", "part/endocarp"))...))
}

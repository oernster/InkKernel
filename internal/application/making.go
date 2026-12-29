package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
)

// The views of Making.
const (
	stepView     = "step"
	productView  = "product"
	productsView = "products"
	leftView     = "left"
	leftsView    = "lefts"
	toolView     = "tool"
	toolsView    = "tools"
	faultView    = "fault"
	faultsView   = "faults"
	millView     = "mill"
	marzipanView = "marzipan"
)

// stepSays is a step in a few words, by its ID.
var stepSays = map[string]string{
	"harvest": "raked up by hand or by machine", "sorting-and-cleaning": "air takes the light parts", "husking-and-hulling": "what lies outside the shell", "drying": "seven batches of pecans", "shelling": "six nuts, six forces", "blanching": "hot water and the skin",
	"roasting": "heat in, water out", "grinding": "from cells to a paste", "pressing-oil": "a screw in a cage", "refining": "coconut oil with no taste of coconut",
}

// madeFirst are the products that stand on the page the subject opens on, each in a few words.
var madeFirst = [][2]string{{"peanut-butter", "ground, dry-roasted"}, {"marzipan", "sugar and almonds"}, {"nougat", "soft or hard"}, {"almond-milk", "ground in water"}, {"walnut-oil", "two presses"}, {"copra", "dried in a kiln"}}

// stepTo are the ways from a step to the pages that measure or draw it.
var stepTo = map[string][]leaves.Button{
	"drying": {way("Dry enough to open", Science, dryView, "")}, "shelling": {way("Breaking forces, drawn", Cracking, forceView, ""), toLever}, "roasting": {way("What the oven does", Science, roastView, "")}, "grinding": {way("From nut to butter", Making, millView, ""), way("Oil shut in its cell", Science, oilcellView, "")},
}

func (b *Book) making(at leaves.Link) (leaves.Leaf, bool) {
	middle := back(Making)
	switch at.View {
	case "":
		return b.tenSteps(), true
	case stepView:
		return b.thing(step, at.ID, b.all(step), func(_ *almanac.Thing, p *compendium.Page) {
			if to := stepTo[at.ID]; len(to) > 0 {
				p.More = these(ways(inThisApp, to...))
			}
		})
	case productView:
		return b.thing(product, at.ID, b.all(product), func(_ *almanac.Thing, p *compendium.Page) {
			switch at.ID {
			case "marzipan":
				p.Foot = []leaves.Button{way("Four phases, drawn", Making, marzipanView, "")}
			case "peanut-butter", "nut-butters", "almond-butter":
				p.Foot = []leaves.Button{way("From nut to butter", Making, millView, "")}
			}
		})
	case productsView:
		return b.list("Products", product, b.all(product), at.From, middle), true
	case leftView:
		return b.thing(byproduct, at.ID, b.all(byproduct), nil)
	case leftsView:
		return b.list("What is left over", byproduct, b.all(byproduct), at.From, middle), true
	case toolView:
		return b.thing(tool, at.ID, b.all(tool), nil)
	case toolsView:
		return b.list("Tools", tool, b.all(tool), at.From, middle), true
	case faultView:
		return b.thing(fault, at.ID, b.all(fault), func(_ *almanac.Thing, p *compendium.Page) {
			if at.ID == "mould" {
				p.Foot = []leaves.Button{way("In an authority's words", Care, mouldView, "")}
			}
		})
	case faultsView:
		return b.list("Faults", fault, b.all(fault), at.From, middle), true
	case millView:
		return b.mill(), true
	case marzipanView:
		return b.marzipan(), true
	}
	return leaves.Leaf{}, false
}

// tenSteps is the page Making opens on (FR-044).
func (b *Book) tenSteps() leaves.Leaf {
	steps := leaves.Items{First: 64, Low: 72, Most: 140}
	for i, t := range b.all(step) {
		steps.Rows = append(steps.Rows, leaves.Item{Before: figure(i + 1), Name: t.Name, Under: stepSays[t.ID], Act: b.pages.Act(refer(step, t.ID))})
	}
	var some []*almanac.Thing
	under := map[string]string{}
	for _, m := range madeFirst {
		some = append(some, b.one(product, m[0]))
		under[m[0]] = m[1]
	}
	cards := b.cards(product, some, func(t *almanac.Thing) string { return under[t.ID] })
	all := b.many(product, "products")
	first := these(bar("Ten steps", "in order"), steps)
	made := these(bar("What is made", figure(len(cards))+" of "+all), leaves.Grid{Cards: cards, Across: 3, Gap: 12, Px: 38, Low: 245})
	left := leaves.Say{Words: b.one(byproduct, "shells").Says()}
	return leaves.Leaf{
		Title: subjects[Making-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: first}, {Share: 1.35, Blocks: flat(made, these(left))}}, Tall: flat(first, made),
		Foot: []leaves.Button{way("All "+all, Making, productsView, ""), way("Nut to butter", Making, millView, ""), way("Left over", Making, leftsView, ""), way("Tools", Making, toolsView, ""), way("Faults", Making, faultsView, "")},
	}
}

// mill is a mill cut open with what the nut looks like before it, in it and after it (FR-045).
func (b *Book) mill() leaves.Leaf {
	const px = 40
	cards := []leaves.Card{{Name: "Whole", Under: []string{"oil shut in"}, Draw: glass(0)}, {Name: "Cut", Under: []string{"oil comes out"}, Draw: glass(1)}, {Name: "Butter", Under: []string{"scraps in oil"}, Draw: glass(2)}}
	draw := these(bar("A mill, cut open", ""), leaves.Draw{What: milled, Low: 620, Weight: 1})
	under := these(bar("Under a glass", ""), leaves.Grid{Cards: cards, Across: len(cards), Gap: 12, Low: 300, Most: 400, Px: px}, leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: yellow, Words: "oil"}, {Fill: browned, Words: "scraps of cell"}}},
		leaves.Say{Words: b.of(millView)}, says("The cells and the gap are drawn to explain."), ways("See also", toPage(oilcellView), toPage(oiltopView)))
	return b.noted(millView, beside(leaves.Leaf{Title: "From nut to butter", Kind: compendium.Schematic, Credit: drawn + " Not to scale; no one maker's mill. Words: " + wiki + ".", Middle: back(Making)}, 1.5, draw, under))
}

// milled is a mill cut open: hopper, two stones, spout.
func milled(r leaves.Room) (out []leaves.Mark) {
	const whole, middle, wide = 900.0, 450.0, 240
	size := min(r.H/whole, (r.W-2*wide)/(whole-300))
	left, top := (r.W-whole*size)/2, (r.H-whole*size)/2
	at := func(x, y float64) [2]float64 { return [2]float64{left + x*size, top + y*size} }
	shape := func(points ...float64) (of [][2]float64) {
		for i := 0; i < len(points); i += 2 {
			of = append(of, at(points[i], points[i+1]))
		}
		return of
	}
	out = append(out, leaves.Poly{At: shape(230, 60, 370, 330, 530, 330, 670, 60), Edge: 9})
	for i, p := range [][2]float64{{300, 90}, {380, 80}, {460, 92}, {540, 80}, {610, 92}, {340, 160}, {420, 150}, {500, 162}, {570, 152}, {380, 232}, {460, 226}, {530, 234}, {420, 296}, {490, 298}} {
		c := at(p[0], p[1])
		out = append(out, filled(oval(c[0], c[1], 34*size, 23*size, float64(i*47%90-45)*math.Pi/180), yellow, inner))
	}
	for _, s := range []float64{-1, 1} {
		x := func(off float64) float64 { return middle + s*off }
		out = append(out, filled(shape(x(70), 340, x(250), 340, x(250), 440, x(150), 540, x(70), 440), shellF, 7), filled(shape(x(58), 440, x(140), 556, x(236), 470, x(262), 470, x(262), 640, x(236), 640, x(58), 640), white, 0))
	}
	out = append(out, filled(shape(450, 380, 570, 566, 570, 640, 330, 640, 330, 566), leaves.Fill{Hue: leaves.Red, Pattern: "level"}, 7), filled(shape(425, 640, 475, 640, 475, 810, 425, 810), shellF, 6))
	for _, s := range []float64{-1, 1} {
		x := func(off float64) float64 { return middle + s*off }
		out = append(out, filled(shape(x(150), 556, x(186), 590, x(186), 700, x(126), 760, x(40), 760, x(40), 690, x(126), 650, x(126), 578), orange, outline))
	}
	out = append(out, filled(shape(410, 760, 200, 860, 250, 890, 520, 760), orange, outline))
	out = append(out, arrow(bent(at(358, 842), at(450, 900), at(545, 838)), "", 7)...)
	labels := []leaves.Label{
		{Words: "whole kernels go in", To: at(300, 100)}, {Words: "a stone that stands still", To: at(260, 400)}, {Words: "paste gathers", To: at(290, 700)}, {Words: "butter runs out", To: at(230, 868)},
		{Words: "a stone that turns", Right: true, To: at(500, 560)}, {Words: "the gap, drawn too wide", Right: true, To: at(605, 560)}, {Words: "shaft", Right: true, To: at(462, 730)},
	}
	return append(out, leaves.Named(r, labels, 30, r.H-20, wide)...)
}

// glass is what lies under a glass at a stage: whole cells, cut cells, a paste.
func glass(stage int) leaves.Drawing {
	const rows, corners, whole, cut, paste = 2, 6, 0, 1, 2
	return func(r leaves.Room) (out []leaves.Mark) {
		x, y, size := r.W/2, r.H/2, min(r.W, r.H)/2-6
		ground := white
		if stage == paste {
			ground = yellow
		}
		out = append(out, leaves.Disc{X: x, Y: y, R: size, Fill: ground, Edge: 7})
		step := size * .5
		for i := -rows; i <= rows; i++ {
			for j := -rows; j <= rows; j++ {
				a, b := x+step*(float64(j)+.5*float64(i&1)), y+step*float64(i)*.88
				if math.Hypot(a-x, b-y)+step*.6 > size {
					continue
				}
				if stage == paste {
					out = append(out, scrap(a, b, size*(.09+.03*float64((i*3+j*5)&3)), float64(i)))
					continue
				}
				torn := stage == cut && (i+j)%2 == 0
				cell := make([][2]float64, 0, corners+1)
				for t := range corners + 1 {
					turn := math.Pi/6 + float64(t)*math.Pi/3
					cell = append(cell, [2]float64{a + step*.56*math.Cos(turn), b + step*.56*math.Sin(turn)})
				}
				if torn {
					out = append(out, leaves.Poly{At: cell, Edge: outline, Dash: [2]float64{12, 10}})
				} else {
					out = append(out, filled(cell, white, outline), leaves.Disc{X: a, Y: b, R: step * .13, Fill: orange, Edge: 2})
				}
				for t := range corners {
					turn := float64(t) * math.Pi / 3
					dx, dy := step*.3*math.Cos(turn), step*.3*math.Sin(turn)
					if torn {
						dx, dy = dx+step*.16*math.Cos(turn+1), dy+step*.2*math.Sin(turn+1)
					}
					out = append(out, leaves.Disc{X: a + dx, Y: b + dy, R: step * .1, Fill: yellow, Edge: 2})
				}
			}
		}
		return out
	}
}

// scrap is a jagged piece of a cell.
func scrap(x, y, size, turn float64) leaves.Mark {
	const corners = 8
	var at [][2]float64
	for t := range corners + 1 {
		out := size
		if t%2 == 0 {
			out *= .72
		}
		a := float64(t)*math.Pi/4 + turn
		at = append(at, [2]float64{x + out*math.Cos(a), y + out*math.Sin(a)})
	}
	return filled(at, browned, fine)
}

// marzipan is what it is, its four phases and its protected name (FR-044).
func (b *Book) marzipan() leaves.Leaf {
	words := b.of(marzipanView)
	name := leaves.Name{Name: "Marzipan", Under: "sugar and ground almonds"}
	phases := these(bar("Four phases, drawn to explain", ""), leaves.Draw{What: fourPhases, Low: 260, Most: 460, Weight: .5}, leaves.Key{Across: 2, Rows: []leaves.Keyed{
		{Fill: browned, Words: "jagged: almond"}, {Fill: white, Words: "square: sugar"}, {Fill: yellow, Words: "round: oil"}, {Fill: cyan, Words: "water"}, {Fill: white, Words: "ring: air"},
	}})
	parts := leaves.Told{Parts: [][2]string{{"Four phases", words[2]}, {"The almonds first", words[3]}}}
	own := b.Almanac.Of(protected).Where(func(t *almanac.Thing) bool { return strings.Contains(t.Name, "Marzipan") })
	names := these(bar("Protected name", "in two registers"), b.protectedRows(own[:1], 80, 110))
	return b.noted(marzipanView, leaves.Leaf{
		Title: "Marzipan", Kind: compendium.Sourced, Credit: b.credited(marzipanView) + " EU register: CC BY 4.0.", Middle: back(Making),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(b.shot(marzipanView, 0, 300, 0), phases, names)}, {Share: 1.1, Blocks: these(name, leaves.Say{Words: words[:2], Whole: true}, parts)}},
		Tall: flat(these(pair(1, b.shot(marzipanView, 0, 300, 380), these(name, says(words[0]))), says(words[1])), phases, these(parts), names),
		Foot: []leaves.Button{way("Recipes with marzipan", Kitchen, recipesView, marzipanView)},
	})
}

// fourPhases are almond, sugar, oil, water and air in one paste.
func fourPhases(r leaves.Room) (out []leaves.Mark) {
	const each, sway, sorts = 92, 14, 4
	out = append(out, leaves.Box(0, 0, r.W, r.H, cyan, 6))
	across, down := int(r.W/each), int(r.H/each)
	stepX, stepY := r.W/float64(across), r.H/float64(down)
	for i := range across * down {
		col, line := i%across, i/across
		x := stepX*(float64(col)+.5) + sway*math.Sin(float64(i*7))
		y := stepY*(float64(line)+.5) + sway*math.Cos(float64(i*5))
		switch (col + line*3 + line/2) % sorts {
		case 0:
			out = append(out, scrap(x, y, 40, float64(i)))
		case 1:
			out = append(out, leaves.Box(x-24, y-24, 48, 48, white, inner))
		case 2:
			out = append(out, leaves.Disc{X: x, Y: y, R: 32, Fill: yellow, Edge: inner})
		default:
			out = append(out, leaves.Disc{X: x, Y: y, R: 26, Fill: white, Edge: inner}, leaves.Disc{X: x, Y: y, R: 14, Fill: white, Edge: 2})
		}
	}
	return out
}

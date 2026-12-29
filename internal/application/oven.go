package application

import (
	"fmt"
	"math"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

// rancid is how air takes hold of a fat, in three steps drawn to explain (FR-040).
func (b *Book) rancid() leaves.Leaf {
	cards := []leaves.Card{
		{Name: "It starts", Under: []string{"a tail loses a hydrogen"}, Draw: starting}, {Name: "It goes on", Under: []string{"oxygen joins, the next tail loses one"}, Draw: going}, {Name: "It stops", Under: []string{"two of them meet"}, Draw: stopping},
	}
	key := leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: orange, Words: "carbon of a tail"}, {Fill: white, Words: "red ring: lost its hydrogen"}, {Fill: red, Words: "oxygen"}}}
	grid := func(low, most, px int) leaves.Grid {
		return leaves.Grid{Cards: cards, Across: len(cards), Gap: 14, Low: low, Most: most, Px: px}
	}
	topic := b.one(topic, rancidView)
	words := leaves.Say{Words: append(b.of(rancidView, "The double bonds"), append(append([]string(nil), topic.Asides[0].Words.Sentences...), b.of(rancidView, "Because of the nature")...)...)}
	whole := words
	whole.Whole = true
	bent := leaves.Say{Words: b.of(rancidView, "The greater the degree")}
	adds := leaves.Told{Parts: [][2]string{{"The Department of Agriculture adds", strings.Join(b.of(rancidView, "Whole nuts become", "Nuts in the shell"), " ")}}}
	not := says("Rancid is not mouldy: mould has a page of its own.")
	see := ways("See also", toPage(tailsView), way("Mould", Care, mouldView, ""))
	return b.noted(rancidView, leaves.Leaf{
		Title: sciencePages[4].name, Kind: compendium.Schematic, Credit: drawn + " Words: " + wiki + "; USDA, public domain.", Middle: back(Science),
		Wide: []leaves.Column{{Share: 1, Blocks: these(grid(520, 0, 46), key, pair(1, these(whole, not), these(bent, adds, see)))}}, Tall: these(words, grid(520, 640, 42), key, bent, adds, not, see),
	})
}

// The drawing of a chain that air takes hold of: how many carbons a tail shows and which of them is taken hold of.
const (
	chainOf  = 11
	middleOf = 5
	nextOf   = 8
)

// chain is a tail from one side of the room to the other with one of its carbons ringed.
func chain(r leaves.Room, y float64, ringed int) (out []leaves.Mark, at [2]float64) {
	const margin, swing, size = 40, 11.0, 11
	step := (r.W - 2*margin) / (chainOf - 1)
	var line [][2]float64
	for i := range chainOf {
		line = append(line, [2]float64{margin + step*float64(i), y + swing*float64(i%2*2-1)})
	}
	out = append(out, leaves.Poly{At: line, Edge: 7})
	for i, p := range line {
		if i == ringed {
			out = append(out, leaves.Disc{X: p[0], Y: p[1], R: size + 5, Fill: red}, leaves.Disc{X: p[0], Y: p[1], R: size - 2, Fill: white})
			continue
		}
		out = append(out, leaves.Disc{X: p[0], Y: p[1], R: size, Fill: orange, Edge: fine})
	}
	return out, line[ringed]
}

// ball is an atom by its sign.
func ball(x, y float64, sign string, fill leaves.Fill) []leaves.Mark {
	const size = 30
	return []leaves.Mark{leaves.Disc{X: x, Y: y, R: size, Fill: fill, Edge: inner}, word(sign, x, y+13, 36, leaves.Bold, leaves.Middle, 2*size)}
}

func starting(r leaves.Room) []leaves.Mark {
	out, at := chain(r, r.H*.64, middleOf)
	x, y := r.W*.74, r.H*.26
	out = append(out, ball(x, y, "H", white)...)
	return append(out, arrow(bent([2]float64{at[0], at[1] - 24}, [2]float64{(at[0] + x) / 2, y - 70}, [2]float64{x - 36, y - 6}), "", 6)...)
}

func going(r leaves.Room) []leaves.Mark {
	const stem = 60
	out, at := chain(r, r.H*.4, middleOf)
	out = append(out, leaves.Line(at[0], at[1], at[0], at[1]-stem, 7, leaves.Black))
	out = append(out, ball(at[0], at[1]-stem-20, "O", red)...)
	out = append(out, ball(at[0]+58, at[1]-stem-32, "O", red)...)
	low, next := chain(r, r.H*.82, nextOf)
	out = append(out, low...)
	x, y := next[0]-r.W*.16, r.H*.6
	out = append(out, ball(x, y, "H", white)...)
	return append(out, arrow(bent([2]float64{next[0], next[1] - 22}, [2]float64{next[0] + 10, r.H * .56}, [2]float64{x + 44, y}), "", 6)...)
}

func stopping(r leaves.Room) (out []leaves.Mark) {
	const off = 32
	for _, s := range []float64{-1, 1} {
		tail, at := chain(r, r.H*(.5+s*.26), middleOf)
		out = append(append(out, tail...), leaves.Line(at[0], at[1], at[0], r.H/2+s*off, 7, leaves.Black))
		out = append(out, ball(at[0], r.H/2+s*off, "O", red)...)
	}
	return out
}

// browned is the fill of what the oven has browned.
var browned = leaves.Fill{Hue: leaves.Orange, Pattern: "waves"}

// roast is what the oven does to a kernel, with the figures of two studies (FR-041).
func (b *Book) roast() leaves.Leaf {
	drawnTo := func(low int, weight float64) []leaves.Block {
		return these(bar("Drawn to explain", ""), leaves.Draw{What: heated, Low: low, Weight: weight})
	}
	key := func(across int) leaves.Key {
		return leaves.Key{Across: across, Rows: []leaves.Keyed{{Fill: red, Words: "heat goes in"}, {Fill: leaves.Fill{Hue: leaves.Blue}, Words: "water goes out"}, {Fill: browned, Words: "browned outside"}}}
	}
	figures := these(bar("Before and after, two studies", ""), leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: white, Words: "raw"}, {Fill: browned, Words: "roasted"}}}, leaves.Draw{What: b.ovened(), Low: 440, Most: 620})
	words := leaves.Say{Words: b.of(roastView, "Caramelization is an entirely")}
	adds := leaves.Told{Parts: [][2]string{{"The Department of Agriculture says", strings.Join(b.of(roastView, "Roasting or toasting", "Nuts continue"), " ")}}}
	see := ways("See also", toPage(waterView), way("Oven temperature", Laboratory, tempsView, ""))
	return b.noted(roastView, leaves.Leaf{
		Title: sciencePages[5].name, Kind: compendium.Schematic, Credit: b.papers("roast-almond", "roast-macadamia") + ". Words: " + wiki + "; USDA, public domain.", Middle: back(Science),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(drawnTo(420, 1), these(key(1), words))}, {Share: 1.2, Blocks: flat(figures, these(adds, see))}}, Tall: flat(drawnTo(400, .6), these(key(3)), figures, these(words, adds)),
		Foot: []leaves.Button{way("The studies", Science, aboutView, "Roasting")},
	})
}

// heated is a kernel cut across with heat going in and water going out.
func heated(r leaves.Room) (out []leaves.Mark) {
	const wide = 13
	x, y, of := r.W/2, r.H/2, min(r.W*.3, r.H*.272)
	kernel := func(left, bulge, right, high float64) [][2]float64 {
		at := func(dx, dy float64) [2]float64 { return [2]float64{x + of*dx, y + of*dy} }
		return joined(swung(at(-left, 0), at(-left*.8, -high), at(bulge, -high), at(right, 0)), swung(at(right, 0), at(bulge, high), at(-left*.8, high), at(-left, 0)))
	}
	out = append(out, filled(kernel(1.5, .7, 1.6, 1.1), browned, 7), filled(kernel(1.1, .5, 1.12, .7), yellow, inner))
	for _, s := range []float64{-1, 1} {
		for _, a := range []float64{-.7, .1} {
			out = append(out, arrow([][2]float64{{x + of*a, y + s*of*1.75}, {x + of*a, y + s*of*.95}}, leaves.Red, wide)...)
		}
		var wave [][2]float64
		const steps, ripple = 12, 14
		for i := range steps + 1 {
			t := float64(i) / steps
			wave = append(wave, [2]float64{x + of*.85 + ripple*math.Sin(2*math.Pi*t), y + s*of*(.5+1.2*t)})
		}
		out = append(out, arrow(wave, leaves.Blue, wide-2)...)
	}
	return append(out, word("pale inside", x, y+13, 36, leaves.Bold, leaves.Middle, of*2))
}

// ovened are the figures before and after the oven, each pair on a scale of its own.
func (b *Book) ovened() leaves.Drawing {
	const left, right, deepest, px, drop = 420, 130, 46, 38, 13
	return func(r leaves.Room) (out []leaves.Mark) {
		each, room := r.H/float64(len(b.Sets.Oven)), r.W-left-right
		for i, o := range b.Sets.Oven {
			y, deep := each*(float64(i)+.5), min(deepest, each*.36)
			out = append(out, word(o.Name, 0, y+drop, px, leaves.Plain, leaves.Start, left-20))
			for k, v := range []float64{o.Before, o.After} {
				long, top := room*v/max(o.Before, o.After), y-deep+deep*float64(k)
				out = append(out, leaves.Box(left, top, long, deep, []leaves.Fill{white, browned}[k], inner), word(leaves.Digits(v, 4)+o.Unit, left+long+14, top+deep/2+drop, 36, leaves.Bold, leaves.Start, right-14))
			}
			out = append(out, leaves.Line(0, y+each/2, r.W, y+each/2, 2, leaves.Grey))
		}
		return out
	}
}

// selenium is one element nut by nut (FR-042).
func (b *Book) selenium() leaves.Leaf {
	least, most, all := math.Inf(1), 0.0, 0
	for _, o := range b.Sets.Selenium {
		least, most, all = min(least, o.Least()), max(most, o.Most()), all+len(o.Values)
	}
	chart := these(bar("Selenium in "+figure(all)+" Brazil nuts", ""), leaves.Draw{What: spanned(b.Sets.Selenium, []leaves.Fill{yellow, {Hue: leaves.Cyan, Pattern: "level"}}), Low: 800, Weight: 1})
	first := says("The richest nut held nearly eight times as much selenium as the poorest. They lay in one and the same batch.")
	first.Plus = 1
	unit := " mg/kg"
	out := beside(leaves.Leaf{
		Title: sciencePages[7].name, Kind: compendium.Measured, Credit: b.paper("brazil-nut-by-nut") + ", Tables 1 and 2.", Middle: back(Science), Foot: []leaves.Button{theStudy("brazil-nut-by-nut"), way("Study by study", Science, studyView, "brazil-nut-selenium")},
	}, 1.6, chart, these(leaves.Name{Name: "No two alike", Under: "Brazil nuts on sale, each nut measured alone"}, first, leaves.Facts{Rows: [][2]string{{"Most", leaves.Digits(most, 3) + unit}, {"Least", fmt.Sprintf("%.1f", least) + unit}, {"Nuts measured", figure(all)}}},
		says("These "+figure(all)+" nuts gave "+figure(all)+" figures; a food table prints one."), says("The page says what was in these nuts. It says nothing of what is good to eat."), ways("See also", way("Brazil nut", Nuts, nutView, "brazil-nut"), way("What is in it", Inside, "", ""))))
	return b.of1(seleniumView, out.Title, out)
}

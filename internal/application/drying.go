package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkkernel/internal/domain/measured"
)

// dashes are a line that joins measured points and says nothing of what is between them.
var dashes = [2]float64{14, 10}

// said4 is a figure to four digits, as the papers of these pages print theirs.
func said4(v float64) string { return leaves.Digits(v, 4) }

// tag is a figure beside a point of a chart.
type tag struct {
	words  string
	at     [2]float64
	dx, dy float64
	anchor leaves.Anchor
}

func (t tag) mark() leaves.Mark {
	const px, room = 36, 540
	return leaves.Text{Words: t.words, X: t.at[0] + t.dx, Y: t.at[1] + t.dy, Px: px, Least: smallest, Looks: leaves.Bold, Anchor: t.anchor, Room: room, Halo: true}
}

// dry is how many pecans came out whole by the hours that they were dried (FR-037).
func (b *Book) dry() leaves.Leaf {
	best, first, last := b.Sets.Best(), b.Sets.Dried[0], b.Sets.Dried[len(b.Sets.Dried)-1]
	table := leaves.Table{Heads: []string{"Hours", "water", "whole", "crumbs"}, Shares: []float64{.8, 1, 1, 1}, Mark: leaves.Num(best.Hours), Px: 34, Low: 50, Most: 66}
	for _, d := range b.Sets.Dried {
		table.Rows = append(table.Rows, []string{leaves.Num(d.Hours), said4(d.Water) + "%", said4(d.Whole) + "%", said4(d.Crumbs) + "%"})
	}
	name := leaves.Name{Name: leaves.Num(best.Hours) + " hours was the best of seven", Under: "pecans shelled by machine"}
	words := leaves.Say{Words: []string{"Shelled fresh, a third came out whole. After a day of drying nine in ten did. After two days, drier still, more of them broke again."}, Plus: 1, Whole: true}
	chart := these(bar("Seven batches of pecans, dried and then shelled", ""), leaves.Draw{What: b.dried(), Low: 640, Weight: 1})
	key := leaves.Key{Rows: []leaves.Keyed{{Fill: green, Words: "round: halves that came out whole"}, {Fill: orange, Words: "square: crumbs"}, {Fill: cyan, Words: "triangle: water in the nut"}}}
	rest := these(key, says(joinedOnly), says("The water in a fresh pecan of this study was "+said4(first.Water)+"% of its weight; after two days, "+said4(last.Water)+"%."),
		ways("See also", toPage(waterView), way("Weight after drying", Laboratory, dryingView, "")))
	return b.of1(dryView, sciencePages[0].name, leaves.Leaf{
		Title: sciencePages[0].name, Kind: compendium.Measured, Credit: b.paper("pecan-shelling") + ", Table 1. Whole halves and crumbs in 100 parts of what came out.", Middle: back(Science),
		Wide: []leaves.Column{{Share: 1.7, Blocks: chart}, {Share: 1, Blocks: flat(these(name, words), rest)}}, Tall: flat(these(name, words), chart, rest),
		Foot: []leaves.Button{way("Every figure", Science, tableView, "pecan-shelling-1-1"), theStudy("pecan-shelling")},
	})
}

// dried is the chart of it: three rows of points, the best batch in a yellow band.
func (b *Book) dried() leaves.Drawing {
	const half, dot = 40, 15
	of := b.Sets.Dried
	best := b.Sets.Best()
	axes := leaves.Axes{X: [2]float64{0, 50}, Y: [2]float64{0, 100}, XTicks: []float64{0, 4, 8, 12, 24, 36, 48}, YTicks: []float64{0, 20, 40, 60, 80, 100}, XName: "hours of drying at 32 °C", YName: "of 100 parts", Left: 90}
	return leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		top, foot := c.At(best.Hours, axes.Y[1]), c.At(best.Hours, 0)
		out = append(out, leaves.Box(top[0]-half, top[1], 2*half, foot[1]-top[1], yellow, 2))
		for _, l := range []struct {
			shape leaves.Shape
			hue   string
			of    func(measured.Dried) float64
		}{
			{leaves.Down, leaves.Cyan, func(d measured.Dried) float64 { return d.Water }}, {leaves.Round, leaves.Green, func(d measured.Dried) float64 { return d.Whole }}, {leaves.Square, leaves.Orange, func(d measured.Dried) float64 { return d.Crumbs }},
		} {
			var line [][2]float64
			var dots []leaves.Mark
			for _, d := range of {
				p := c.At(d.Hours, l.of(d))
				line, dots = append(line, p), append(dots, leaves.Dot(p[0], p[1], l.shape, l.hue, dot)...)
			}
			out = append(append(out, leaves.Poly{At: line, Edge: inner, Dash: dashes}), dots...)
		}
		n := len(of)
		one := func(d measured.Dried, v float64, words string, dx, dy float64, anchor leaves.Anchor) {
			out = append(out, tag{leaves.Digits(v, 3) + words, c.At(d.Hours, v), dx, dy, anchor}.mark())
		}
		one(of[n-2], of[n-2].Whole, " whole", 52, -6, leaves.Start)
		one(of[n-1], of[n-1].Whole, "", 26, -34, leaves.End)
		one(of[n-2], of[n-2].Water, " water", 52, -8, leaves.Start)
		one(of[n-2], of[n-2].Crumbs, " crumbs", 52, -14, leaves.Start)
		one(of[n-1], of[n-1].Crumbs, "", 24, -26, leaves.End)
		one(of[n-3], of[n-3].Whole, "", -24, -18, leaves.End)
		one(of[n-4], of[n-4].Whole, "", -14, -26, leaves.End)
		return out
	})
}

// water is how much water a kernel holds beside how free that water is (FR-038).
func (b *Book) water() leaves.Leaf {
	raw, oven := b.rawAndOven()
	name := leaves.Name{Name: "Less water, yet freer", Under: "two scales that do not agree"}
	first := says("The red line joins a raw macadamia with " + leaves.Num(raw.Water) + "% of water and an oven roasted almond with " + leaves.Num(oven.Water) + "%. The drier kernel has the freer water.")
	first.Plus = 1
	chart := these(bar("Eight samples of two nuts", ""), leaves.Draw{What: b.freed(raw, oven), Low: 760, Weight: 1})
	rest := these(leaves.Key{Rows: []leaves.Keyed{{Fill: orange, Words: "round: almond, one study"}, {Fill: cyan, Words: "square: macadamia, another study"}}}, leaves.Say{Words: b.of(waterView)},
		says("No line on this chart says what keeps and what does not: the two papers did not ask that."), ways("See also", toPage(dryView), toPage(roastView), way("Mould", Care, mouldView, "")))
	return b.noted(waterView, leaves.Leaf{
		Title: sciencePages[1].name, Kind: compendium.Measured, Credit: b.papers("roast-almond", "roast-macadamia") + ". Words: " + wiki + ".", Middle: back(Science),
		Wide: []leaves.Column{{Share: 1.7, Blocks: chart}, {Share: 1, Blocks: flat(these(name, first), rest)}}, Tall: flat(these(name, first), chart, rest),
		Foot: []leaves.Button{way("The almonds", Science, studyView, "roast-almond"), way("The macadamias", Science, studyView, "roast-macadamia")},
	})
}

// rawAndOven are the two samples that show the two scales apart: the raw macadamia with the most water and the
// almond from the oven.
func (b *Book) rawAndOven() (raw, oven measured.Sample) {
	of := slices.Clone(b.Sets.Samples)
	slices.SortStableFunc(of, func(x, y measured.Sample) int { return cmp.Compare(y.Water, x.Water) })
	for _, s := range of {
		if s.Name == "Macadamia, raw" && raw.Name == "" {
			raw = s
		}
		if s.Name == "Almond, oven" {
			oven = s
		}
	}
	return raw, oven
}

func (b *Book) freed(raw, oven measured.Sample) leaves.Drawing {
	const dot, near, drop, highest = 16, 28, 12, 8
	axes := leaves.Axes{X: [2]float64{0, 9}, Y: [2]float64{.2, .8}, XTicks: leaves.Ticks(9, 9), YTicks: []float64{.2, .3, .4, .5, .6, .7, .8}, XName: "water in the kernel, % of its weight", YName: "how free the water is (water activity)", Left: 90}
	return leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		out = append(out, leaves.Poly{At: [][2]float64{c.At(raw.Water, raw.Free), c.At(oven.Water, oven.Free)}, Edge: 8, Ink: leaves.Red})
		named := map[string]bool{}
		for _, s := range b.Sets.Samples {
			p, shape, hue := c.At(s.Water, s.Free), leaves.Round, leaves.Orange
			if s.Nut == "nut/macadamia" {
				shape, hue = leaves.Square, leaves.Cyan
			}
			out = append(out, leaves.Dot(p[0], p[1], shape, hue, dot)...)
			if named[s.Name] {
				continue
			}
			named[s.Name] = true
			t := tag{words: s.Name, at: p, dx: near, dy: drop}
			switch {
			case s.Water > highest:
				t.dx, t.anchor = -near, leaves.End
			case s.Name == "Almond, radio waves":
				t.dy = 2 * drop
			case s.Nut == "nut/macadamia":
				t.dy = -drop / 2
			}
			out = append(out, t.mark())
		}
		return out
	})
}

// oiltop is how the oil rises on two spreads that stand (FR-040).
func (b *Book) oiltop() leaves.Leaf {
	const usda = "The Department of Agriculture says"
	grown := says("At every reading the layer had grown. The spread with pumpkin seed in it let out less at every reading.")
	grown.Plus = 1
	chart := these(bar("Two spreads, ninety days", ""), leaves.Draw{What: b.risen(), Low: 540, Weight: 1})
	jar := these(bar("A jar left standing, drawn to explain", ""), leaves.Draw{What: standing, Low: 260, Most: 420, Weight: .4})
	key := these(grown, leaves.Key{Rows: []leaves.Keyed{{Fill: green, Words: "round: pistachio spread"}, {Fill: orange, Words: "square: with pumpkin seed"}}}, says(joinedOnly))
	stable := [2]string{usda, b.of(oiltopView, "Stabilizers")[0]}
	smooth := [2]string{"Of a smooth peanut butter", b.of(oiltopView, "In 1922")[0]}
	return b.noted(oiltopView, leaves.Leaf{
		Title: sciencePages[6].name, Kind: compendium.Measured, Credit: b.paper("spread-oil-separation") + ", Table 9. Words: " + wiki + "; USDA, public domain.", Middle: back(Science),
		Wide: []leaves.Column{{Share: 1.4, Blocks: chart}, {Share: 1, Blocks: flat(jar, key, these(leaves.Told{Parts: [][2]string{stable}}))}}, Tall: flat(chart, key, jar, these(leaves.Told{Parts: [][2]string{stable, smooth}})),
		Foot: []leaves.Button{theStudy("spread-oil-separation"), way("In the mill", Making, millView, "")},
	})
}

func (b *Book) risen() leaves.Drawing {
	const dot, up = 17, 34
	o := b.Sets.OilTop
	var days []float64
	for _, d := range o.Days {
		days = append(days, float64(d))
	}
	axes := leaves.Axes{X: [2]float64{0, 95}, Y: [2]float64{0, 5}, XTicks: days, YTicks: leaves.Ticks(5, 5), XName: "days at 25 °C", YName: "oil on top, mL from 200 g of spread", Left: 70}
	return leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for k, of := range [][]float64{o.Plain, o.Seeds} {
			var line [][2]float64
			var over []leaves.Mark
			for i, v := range of {
				p := c.At(days[i], v)
				line = append(line, p)
				over = append(over, leaves.Dot(p[0], p[1], []leaves.Shape{leaves.Round, leaves.Square}[k], []string{leaves.Green, leaves.Orange}[k], dot)...)
				over = append(over, tag{words: leaves.Exact(v), at: p, dy: -up, anchor: leaves.Middle}.mark())
			}
			out = append(append(out, leaves.Poly{At: line, Edge: outline, Dash: dashes}), over...)
		}
		return out
	})
}

// standing is a jar with the oil that rose in it.
func standing(r leaves.Room) (out []leaves.Mark) {
	const lid, top, foot, px = 50, 60, 10, 38
	wide := min(r.W*.4, r.H*.8)
	x, high := r.W*.3-wide/2, r.H-foot-top
	oil, ground := top+high*.16, top+high*.3
	out = append(out, leaves.Box(x+14, 6, wide-28, lid, white, outline), leaves.Box(x, top, wide, high, white, 6), leaves.Box(x, oil, wide, ground-oil, yellow, inner), leaves.Box(x, ground, wide, r.H-foot-ground, leaves.Fill{Hue: leaves.Orange, Pattern: "waves"}, inner))
	for words, y := range map[string]float64{"oil on top": (oil + ground) / 2, "ground nut": (ground + r.H - foot) / 2} {
		out = append(out, leaves.Line(x+wide, y, x+wide+top, y, inner, leaves.Black), word(words, x+wide+72, y+13, px, leaves.Bold, leaves.Start, r.W-x-wide-72))
	}
	return out
}

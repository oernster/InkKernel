package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkkernel/internal/domain/foods"
)

// versus is one line of two things side by side: what is compared, each figure as it is said and as it is drawn. One
// that is not known is said so and has no bar.
type versus struct {
	name        string
	left, right string
	a, b        float64
}

// leftFill and rightFill are the bars of the two that stand side by side.
var (
	leftFill  = yellow
	rightFill = leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}
)

// facing are the lines of two things, each pair of bars on a scale of its own.
func facing(rows []versus) leaves.Drawing {
	const middle, inner, said, px, drop, deepest, edge = 350, 185, 205, 38, 13, 60, 4
	return func(r leaves.Room) (out []leaves.Mark) {
		each, mid := r.H/float64(len(rows)), r.W/2
		room := r.W/2 - inner - said
		for i, v := range rows {
			y := each * float64(i)
			deep, top := min(deepest, each*.6), max(v.a, v.b)
			out = append(out, word(v.name, mid, y+each/2+drop, px, leaves.Plain, leaves.Middle, middle))
			for _, s := range []struct {
				side   float64
				value  float64
				said   string
				fill   leaves.Fill
				anchor leaves.Anchor
			}{{-1, v.a, v.left, leftFill, leaves.End}, {1, v.b, v.right, rightFill, leaves.Start}} {
				long := 0.0
				if top > 0 && s.value > 0 {
					long = room * s.value / top
					x := mid + s.side*inner
					out = append(out, leaves.Box(min(x, x+s.side*long), y+(each-deep)/2, long, deep, s.fill, edge))
				}
				out = append(out, word(s.said, mid+s.side*(inner+long+14), y+each/2+drop, px-2, leaves.Bold, s.anchor, said-14))
			}
			out = append(out, leaves.Line(0, y+each, r.W, y+each, 2, leaves.Grey))
		}
		return out
	}
}

// shelled is the share of kernel in a nut that the British table prints; false where it prints none.
func (b *Book) shelled(name string) (float64, bool) {
	for _, s := range b.Larder.Shelled(britishTable) {
		if strings.HasPrefix(s.Name, name) {
			return s.Percent, true
		}
	}
	return 0, false
}

// britishTable is the table whose shares the app opens with.
const britishTable = "UK CoFID 2021"

// inKernel are the figures of a kernel that two nuts are compared by.
var inKernel = []string{"fat", "protein", "carbohydrate", "water"}

// sideBySide are the lines of two nuts (FR-029).
func (b *Book) sideBySide(l, r foods.Kernel) (out []versus) {
	line := func(name string, of func(foods.Kernel) (float64, bool), said func(float64) string) {
		v := versus{name: name, left: notKnown, right: notKnown}
		if a, has := of(l); has {
			v.a, v.left = a, said(a)
		}
		if a, has := of(r); has {
			v.b, v.right = a, said(a)
		}
		out = append(out, v)
	}
	line("force to crack", func(k foods.Kernel) (float64, bool) { c, has := b.Sets.CrackedAs(k.Nut); return c.Force, has }, leaves.With("N"))
	line("shell wall", func(k foods.Kernel) (float64, bool) { c, has := b.Sets.CrackedAs(k.Nut); return c.Wall, has }, leaves.With("mm"))
	line("edible share", func(k foods.Kernel) (float64, bool) { return b.shelled(k.Name) }, func(v float64) string { return leaves.Num(v) + "%" })
	for _, what := range inKernel {
		line(what, func(k foods.Kernel) (float64, bool) { v, has := b.Almanac.Foods.One(k.Food).Holds[what]; return v, has }, leaves.With("g"))
	}
	return out
}

// compare is two nuts side by side: what they are and their figures (FR-029).
func (b *Book) compare(d leaves.Reckoner) leaves.Leaf {
	l, r := b.Larder.Kernels[d.At(leftDial)], b.Larder.Kernels[d.At(rightDial)]
	one, two := b.Almanac.One(l.Nut), b.Almanac.One(r.Nut)
	cards := []leaves.Card{{Name: l.Name, Under: []string{one.Under}, Picture: b.pages.Face(one), Act: b.pages.Act(l.Nut)}, {Name: r.Name, Under: []string{two.Under}, Picture: b.pages.Face(two), Act: b.pages.Act(r.Nut)}}
	table := leaves.Table{Heads: []string{"", l.Name, r.Name}, Shares: []float64{.8, 1.3, 1.3}, Px: 34, Low: 58, Most: 96}
	for _, f := range []struct{ name, fact string }{{"Class", classFact}, {"Kew's name", kewFact}, {"Family", familyFact}} {
		table.Rows = append(table.Rows, []string{f.name, factOf(one, f.fact), factOf(two, f.fact)})
	}
	first := these(leaves.Grid{Cards: cards, Across: len(cards), Gap: 16, Px: 44, Low: 330, Most: 700}, table)
	second := func(low int) []leaves.Block {
		return these(bar("Each pair on its own scale", ""), leaves.Draw{What: facing(b.sideBySide(l, r)), Low: low, Weight: 1},
			leaves.Note{Words: "Force and wall: one laboratory. Edible share: what is left without the shell, British table. The four below: grams in 100 g of kernel, American table."})
	}
	return leaves.Leaf{
		Title: "Two nuts side by side", Kind: compendium.Measured, Credit: "Force and wall: PMC4125148, " + byTheCC + ". Share: " + cofid + ". Rest: USDA.", Middle: back(Nuts), Wide: []leaves.Column{{Share: 1, Blocks: first}, {Share: 1.35, Blocks: second(700)}}, Tall: flat(first, second(640)),
		Foot: []leaves.Button{way("Change the left nut", Nuts, chooseView, leftSide), way("Change the right nut", Nuts, chooseView, rightSide)},
	}
}

// The two sides of a page that compares.
const (
	leftSide  = "left"
	rightSide = "right"
)

// choose is one of the two nuts to choose; the page before shows it once it is tapped.
func (b *Book) choose(side string) (leaves.Leaf, bool) {
	dial := map[string]string{leftSide: leftDial, rightSide: rightDial}[side]
	if dial == "" {
		return leaves.Leaf{}, false
	}
	var cards []leaves.Card
	for i, k := range b.Larder.Kernels {
		t := b.Almanac.One(k.Nut)
		cards = append(cards, leaves.Card{Name: k.Name, Under: []string{t.Under}, Picture: b.pages.Face(t), Act: leaves.To(leaves.At(Nuts, compareView, ""), leaves.Preset{Dial: dial, To: i})})
	}
	grid := func(across int) []leaves.Block {
		return these(bar("Tap the one to stand there", count(len(cards), "kernels of one American table")), leaves.Grid{Cards: cards, Across: across, Gap: 12, Px: 40, Low: 290})
	}
	return leaves.Leaf{Title: "Change the " + side + " nut", Kind: compendium.Measured, Credit: usda + ". " + eachOwn, Middle: way("Side by side", Nuts, compareView, ""), Wide: []leaves.Column{{Share: 1, Blocks: grid(4)}}, Tall: grid(3)}, true
}

// spreadOf are what a nut's raw or dried kernels hold of something, table by table.
func (b *Book) spreadOf(ids []string, what string) (of []float64) {
	for _, id := range ids {
		e := b.Larder.One(id)
		if v, has := b.Almanac.Foods.One(id).Holds[what]; has && e.Form == kernelForm && !slices.Contains(e.State, inShellState) {
			of = append(of, v)
		}
	}
	return of
}

// inShellState is the state of a food whose figures count its shell.
const inShellState = "weighed with the shell"

// foodsOf are all the foods of a nut in all the tables, with how far these are apart (FR-027).
func (b *Book) foodsOf(id string, from int) (leaves.Leaf, bool) {
	const wide, tall = 9, 12
	t := b.one(nut, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	ids := b.Larder.Of(refer(nut, id))
	if len(ids) == 0 {
		return leaves.Leaf{}, false
	}
	var spread []string
	for _, what := range inKernel {
		if least, most, has := foods.Range(b.spreadOf(ids, what)); has && least < most {
			spread = append(spread, fmt.Sprintf("%s %s to %s g", what, leaves.Num(least), leaves.Num(most)))
		}
	}
	page := func(each int) []leaves.Block {
		p := leaves.PartOf(len(ids), each, from)
		table := leaves.Table{Heads: []string{"Food", "Table", "Fat", "Protein", "Carbo.", "Water"}, Shares: []float64{2.3, 1.15, .5, .55, .6, .55}, Px: 32, Low: 62, Most: 92}
		for _, id := range ids[p.From:p.To] {
			f := b.Almanac.Foods.One(id)
			row := []string{f.Name, f.Table}
			for _, what := range inKernel {
				row = append(row, gramsOf(f.Holds, what))
			}
			table.Rows, table.Acts = append(table.Rows, row), append(table.Acts, leaves.To(leaves.At(Inside, foodView, id)))
		}
		out := these(bar(count(len(ids), "foods")+", grams in 100 g", fmt.Sprintf("%d to %d", p.From+1, p.To)), table)
		if len(spread) > 0 {
			out = append(out, says("Kernels alone, raw or cooked, from the least figure to the most: "+strings.Join(spread, "; ")+". No mean is made of them: each table measured nuts of its own."))
		}
		return out
	}
	return leaves.Leaf{
		Title: t.Name + ", in figures", Kind: compendium.Measured, Credit: "Each table by its name; a dash is a figure that it does not print.", Middle: leaves.Button{Label: "The nut", Act: b.pages.Act(refer(nut, id))},
		Listing: leaves.Listing{Rows: len(ids), Wide: wide, Tall: tall}, Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}, true
}

// noFigure stands in a table for one that its source does not print.
const noFigure = "-"

func gramsOf(holds map[string]float64, what string) string {
	v, has := holds[what]
	if !has {
		return noFigure
	}
	return leaves.Num(v)
}

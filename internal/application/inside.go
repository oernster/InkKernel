package application

import (
	"cmp"
	"slices"
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"

	"inkkernel/internal/domain/foods"
)

// The views of What is in it.
const (
	foodView   = "food"
	tablesView = "tables"
	foodsView  = "foods" // the foods of one, by its place among them
	pairView   = "pair"
	pickView   = "pick" // a food for one side of the pair
)

// The dials of What is in it: what the kernels are sorted by, the table of the pair and its two foods.
const (
	insideDial = "inside.sort"
	tableDial  = "inside.table"
	pairLeft   = "inside.left"
	pairRight  = "inside.right"
)

// parted are what the bars of a kernel are made of, in their order.
var parted = []struct {
	holds string
	fill  leaves.Fill
}{{"fat", fatFill}, {"protein", proteinFill}, {"carbohydrate", carbFill}, {"water", waterFill}}

// tableSources are the food tables' names as they stand in the credits, where these are longer.
const tables = "Ten food tables of nine countries, each named with its figures."

func (b *Book) insideRack(r dials.Rack) {
	r[insideDial] = upTo(len(parted) - 1)
	r[tableDial] = upTo(len(b.foodTables()) - 1)
	most := 0
	for _, t := range b.foodTables() {
		most = max(most, len(b.inTable(t)))
	}
	r[pairLeft] = upTo(most - 1)
	second := upTo(most - 1)
	second.First = 1
	r[pairRight] = second
}

func (b *Book) inside(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.kernels(d), true
	case tablesView:
		return b.tenTables(), true
	case foodsView:
		return b.table(at.ID, at.From)
	case foodView:
		return b.oneFood(at.ID)
	case pairView:
		return b.pair(d), true
	case pickView:
		return b.pick(at.ID, at.From, d)
	}
	return leaves.Leaf{}, false
}

// foodTables are the tables in the order of the data.
func (b *Book) foodTables() (out []string) {
	for _, f := range b.Almanac.Foods.All() {
		if !slices.Contains(out, f.Table) {
			out = append(out, f.Table)
		}
	}
	return out
}

func (b *Book) inTable(name string) []*almanac.Food {
	return b.Almanac.Foods.Where(func(f *almanac.Food) bool { return f.Table == name })
}

// kernels are eleven of them out of one table, sorted by one of their parts (FR-066).
func (b *Book) kernels(d leaves.Reckoner) leaves.Leaf {
	by := parted[d.At(insideDial)].holds
	of := slices.Clone(b.Larder.Kernels)
	slices.SortStableFunc(of, func(x, y foods.Kernel) int {
		return cmp.Compare(b.Almanac.Foods.One(y.Food).Holds[by], b.Almanac.Foods.One(x.Food).Holds[by])
	})
	key := leaves.Key{Across: 3}
	for _, p := range parted {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: p.fill, Words: p.holds})
	}
	key.Rows = append(key.Rows, leaves.Keyed{Fill: white, Words: "minerals"})
	draw := func(low int) []leaves.Block {
		return these(bar("Eleven kernels", "in 100 g, sorted by "+by), leaves.Draw{What: b.within(of), Low: low, Weight: 1}, key)
	}
	words := says("All eleven stand in one American table. Another country's figure for the same nut is another figure: InkKernel never mixes two tables in one drawing.")
	all := b.foodTables()
	list := func(across int) []leaves.Block {
		rows := leaves.Items{Low: 66, Most: 100, Across: across}
		for i, t := range all {
			rows.Rows = append(rows.Rows, row(t, "", figure(len(b.inTable(t))), leaves.At(Inside, foodsView, figure(i))))
		}
		return these(bar("Foods", count(len(b.Almanac.Foods.All()), "in ")+count(len(all), "tables")), rows)
	}
	next := (d.At(insideDial) + 1) % len(parted)
	return leaves.Leaf{
		Title: subjects[Inside-1], Kind: compendium.Measured, Credit: usda + ": grams in 100 g of kernel, carbohydrate by difference, fibre in it.",
		Wide: []leaves.Column{{Share: 1.6, Blocks: draw(780)}, {Share: 1, Blocks: append(list(1), words)}}, Tall: flat(draw(720), these(words), list(2)),
		Foot: []leaves.Button{{Label: "Sort by " + parted[next].holds, Act: leaves.Put(leaves.Preset{Dial: insideDial, To: next})}, way("Two side by side", Inside, pairView, ""), way("Ten tables", Inside, tablesView, "")},
	}
}

// within is a bar of 100 g for each kernel, its parts side by side.
func (b *Book) within(of []foods.Kernel) leaves.Drawing {
	const left, foot, px, drop, edge, quarter = 250, 60, 40, 13, 3, 25
	return func(r leaves.Room) (out []leaves.Mark) {
		each := (r.H - foot) / float64(len(of))
		at := func(v float64) float64 { return left + v/hundred*(r.W-left) }
		for i, k := range of {
			y, sum := each*float64(i), 0.0
			out = append(out, word(k.Name, 0, y+each/2+drop, px, leaves.Bold, leaves.Start, left-14))
			holds := b.Almanac.Foods.One(k.Food).Holds
			for _, p := range parted {
				v := holds[p.holds]
				out = append(out, leaves.Box(at(sum), y+each*.1, at(sum+v)-at(sum), each*.8, p.fill, edge))
				sum += v
			}
			if sum < hundred {
				out = append(out, leaves.Box(at(sum), y+each*.1, at(hundred)-at(sum), each*.8, white, edge))
			}
			out = append(out, leaves.Tap{Y: y, W: r.W, H: each, Act: b.pages.Act(k.Nut)})
		}
		for v := 0; v <= hundred; v += quarter {
			anchor := leaves.Middle
			if v == hundred {
				anchor = leaves.End
			}
			out = append(out, word(figure(v)+" g", at(float64(v)), r.H-14, smallest, leaves.Plain, anchor, 2*foot))
		}
		return out
	}
}

// tenTables are the tables that the foods come from.
func (b *Book) tenTables() leaves.Leaf {
	rows := leaves.Items{Low: 88, Most: 124}
	for i, t := range b.foodTables() {
		rows.Rows = append(rows.Rows, row(t, "", count(len(b.inTable(t)), "foods"), leaves.At(Inside, foodsView, figure(i))))
	}
	return both(leaves.Leaf{Title: "Ten food tables", Kind: compendium.Measured, Credit: tables + " Their terms stand under every source.", Middle: back(Inside)}, rows, says("Each was made in its own country by its own way of measuring. Two tables never stand in one drawing here."))
}

// tableAt is a table by its place as the ID of a page has it.
func (b *Book) tableAt(id string) (int, bool) {
	i, err := strconv.Atoi(id)
	return i, err == nil && i >= 0 && i < len(b.foodTables())
}

// table is every food of one table.
func (b *Book) table(id string, from int) (leaves.Leaf, bool) {
	i, has := b.tableAt(id)
	if !has {
		return leaves.Leaf{}, false
	}
	name := b.foodTables()[i]
	l := compendium.List{Title: name, Kind: compendium.Measured, Credit: name + ".", Middle: way("Ten tables", Inside, tablesView, ""),
		Foot: []leaves.Button{{Label: "Two of these", Act: leaves.To(leaves.At(Inside, pairView, ""), leaves.Preset{Dial: tableDial, To: i}, leaves.Preset{Dial: pairLeft}, leaves.Preset{Dial: pairRight, To: 1})}}}
	for _, f := range b.inTable(name) {
		l.Rows = append(l.Rows, leaves.Item{Name: f.Name, Act: leaves.To(leaves.At(Inside, foodView, f.ID))})
	}
	return l.Leaf(from), true
}

// Units of the figures of a food.
const (
	inGrams      = "g"
	inMilligrams = "mg"
	inMicrograms = "µg"
	inKilojoules = "kJ"
)

// held are the figures of a food in the order of its page, each with its unit.
var held = []struct{ holds, unit string }{
	{"energy", inKilojoules}, {"water", inGrams}, {"fat", inGrams}, {"saturated", inGrams}, {"monounsaturated", inGrams}, {"polyunsaturated", inGrams}, {"protein", inGrams}, {"carbohydrate", inGrams}, {"sugars", inGrams}, {"starch", inGrams}, {"fibre", inGrams}, {"ash", inGrams},
	{"calcium", inMilligrams}, {"iron", inMilligrams}, {"magnesium", inMilligrams}, {"phosphorus", inMilligrams}, {"potassium", inMilligrams}, {"sodium", inMilligrams}, {"zinc", inMilligrams}, {"copper", inMilligrams}, {"manganese", inMilligrams}, {"selenium", inMicrograms}, {"vitamin E", inMilligrams},
}

// parts of a fat are named so, since the word alone tells nothing.
var fats3 = map[string]string{"saturated": "Saturated fat", "monounsaturated": "Monounsaturated fat", "polyunsaturated": "Polyunsaturated fat"}

func heldAs(holds string) string {
	if name := fats3[holds]; name != "" {
		return name
	}
	return capital(holds)
}

// figures are what a table prints of a food, in two halves.
func figures(f *almanac.Food) (first, second [][2]string) {
	for _, h := range held {
		v, has := f.Holds[h.holds]
		if !has {
			continue
		}
		line := [2]string{heldAs(h.holds), leaves.Num(v) + " " + h.unit}
		if h.unit == inGrams || h.unit == inKilojoules {
			first = append(first, line)
		} else {
			second = append(second, line)
		}
	}
	return first, second
}

// oneFood is the page of one, with all that its table prints of it (FR-066).
func (b *Book) oneFood(id string) (leaves.Leaf, bool) {
	f := b.Almanac.Foods.One(id)
	if f == nil {
		return leaves.Leaf{}, false
	}
	e := b.Larder.One(id)
	table := slices.Index(b.foodTables(), f.Table)
	place := slices.IndexFunc(b.inTable(f.Table), func(x *almanac.Food) bool { return x.ID == id })
	name := leaves.Name{Name: f.Name, Under: f.Table}
	first, second := figures(f)
	left := these(name, bar("In 100 g", ""), leaves.Facts{Rows: first})
	var right []leaves.Block
	if len(second) > 0 {
		right = these(bar("Minerals and vitamin E", "in 100 g"), leaves.Facts{Rows: second})
	}
	right = append(right, says("What the table does not print is not shown. Its figures are of the samples it measured, not of the nut in your hand."))
	if e.Nut != "" {
		right = append(right, b.named("The nut", e.Nut)...)
	}
	out := beside(leaves.Leaf{
		Title: "One food", Kind: compendium.Measured, Credit: f.Table + ".", Middle: way("The table", Inside, foodsView, figure(table)),
		Foot: []leaves.Button{{Label: "Beside another", Act: leaves.To(leaves.At(Inside, pairView, ""), leaves.Preset{Dial: tableDial, To: table}, leaves.Preset{Dial: pairLeft, To: place}, leaves.Preset{Dial: pairRight})}},
	}, 1, left, right)
	if len(second) > 0 {
		out.Tall = flat(these(name, pair(1, left[1:], right[:2])), right[2:])
	}
	return out, true
}

// foodEntries are the foods as Find finds them.
func (b *Book) foodEntries() (out []leaves.Entry) {
	for _, f := range b.Almanac.Foods.All() {
		out = append(out, leaves.Entry{Name: f.Name, Under: "food, " + f.Table, Link: leaves.At(Inside, foodView, f.ID)})
	}
	return out
}

// paired are the two foods that stand side by side, both of one table.
func (b *Book) paired(d leaves.Reckoner) (table string, l, r *almanac.Food) {
	table = b.foodTables()[d.At(tableDial)]
	of := b.inTable(table)
	return table, of[min(d.At(pairLeft), len(of)-1)], of[min(d.At(pairRight), len(of)-1)]
}

// pair is two foods of one table side by side (FR-066, FR-067).
func (b *Book) pair(d leaves.Reckoner) leaves.Leaf {
	table, l, r := b.paired(d)
	var rows []versus
	for _, h := range held {
		a, hasA := l.Holds[h.holds]
		c, hasC := r.Holds[h.holds]
		if h.unit != inGrams || !hasA && !hasC {
			continue
		}
		v := versus{name: heldAs(h.holds), a: a, b: c, left: notKnown, right: notKnown}
		if hasA {
			v.left = leaves.Num(a) + " g"
		}
		if hasC {
			v.right = leaves.Num(c) + " g"
		}
		rows = append(rows, v)
	}
	names := leaves.Split{Gap: 30, Parts: []leaves.Column{{Share: 1, Blocks: these(leaves.Name{Name: l.Name, Under: "left", Px: 44})}, {Share: 1, Blocks: these(leaves.Name{Name: r.Name, Under: "right", Px: 44})}}}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leftFill, Words: "the left food"}, {Fill: rightFill, Words: "the right food"}}}
	return both(leaves.Leaf{
		Title: "Two foods side by side", Kind: compendium.Measured, Credit: table + ": grams in 100 g. Each pair on its own scale.", Middle: back(Inside),
		Foot: []leaves.Button{way("Change the left", Inside, pickView, leftSide), way("Change the right", Inside, pickView, rightSide), way("Another table", Inside, tablesView, "")},
	}, names, key, leaves.Draw{What: facing(rows), Low: 640, Weight: 1})
}

// pick are the foods of the pair's table to choose one side from.
func (b *Book) pick(side string, from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	dial := map[string]string{leftSide: pairLeft, rightSide: pairRight}[side]
	if dial == "" {
		return leaves.Leaf{}, false
	}
	table, _, _ := b.paired(d)
	l := compendium.List{Title: "Change the " + side + " food", Kind: compendium.Measured, Credit: table + ".", Middle: way("Side by side", Inside, pairView, "")}
	for i, f := range b.inTable(table) {
		l.Rows = append(l.Rows, leaves.Item{Name: f.Name, Act: leaves.To(leaves.At(Inside, pairView, ""), leaves.Preset{Dial: dial, To: i})})
	}
	return l.Leaf(from), true
}

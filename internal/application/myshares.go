package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkkernel/internal/domain/cracked"
	"inkkernel/internal/domain/foods"
)

// signed is the mark of a series on the chart of the shares.
type signed struct {
	shape leaves.Shape
	hue   string
	said  string
}

// oneOfYours is the mark of a cracking, tableSigns those of the tables by their names.
var (
	oneOfYours = signed{leaves.Round, leaves.Yellow, "one cracking of yours"}
	tableSigns = map[string]signed{
		british:       {leaves.Square, leaves.Cyan, british},
		"Norway 2026": {leaves.Diamond, leaves.Red, "Norway 2026"},
		"USDA Home and Garden Bulletin 176, 1970 (reprint of 1978)": {leaves.Up, leaves.Orange, "USDA Bulletin 176, 1970"},
	}
)

// weighedNut is a nut of which the reader has a share: every one of them, the latest first, beside those that the
// tables print. Last is the latest cracking.
type weighedNut struct {
	name   string
	yours  []float64
	tables []foods.Shelled
	last   record.Entry
}

// weighedNuts are they, by name. without is how many crackings are not on the chart: one of no nut, with a weight
// missing or with weights that give no share.
func (b *Book) weighedNuts() (out []weighedNut, without int) {
	for _, e := range b.mine.All(MyCracking) {
		of, sound := shareOf(e)
		name := e.Facts[OfNut]
		if !sound || name == "" {
			without++
			continue
		}
		i := slices.IndexFunc(out, func(w weighedNut) bool { return w.name == name })
		if i < 0 {
			i = len(out)
			out = append(out, weighedNut{name: name, last: e, tables: b.Larder.Without(b.nutsBy[name])})
		}
		out[i].yours = append(out[i].yours, tenths(of.Percent))
	}
	slices.SortFunc(out, func(x, y weighedNut) int { return cmp.Compare(x.name, y.name) })
	return out, without
}

// myShares is the chart of what the reader weighed beside what the tables print, a mark for each cracking (FR-091).
func (b *Book) myShares(from int) leaves.Leaf {
	const wide, tall, low, most, foot, keyWide, keyTall = 5, 6, 150, 230, 62, 56, 116
	rows, without := b.weighedNuts()
	of := []leaves.Button{b.begins("New cracking", MyCracking)}
	if len(b.mine.All(MyCracking)) > 1 {
		of = append(of, b.goes("Side by side", diary.PickView, MyCracking))
	}
	out := b.mine.Leaf("My shares and the tables", cofid+"; Norway 2026, "+byTheCC+"; USDA, public domain.", leaves.Button{}, append(of, way("Shares in tables", Laboratory, sharesView, ""))...)
	if len(rows) == 0 {
		return both(out, leaves.Name{Name: "No share yet"}, says("A cracking with its nut and both its weights has one."))
	}
	out.Listing = leaves.Listing{Rows: len(rows), Wide: wide, Tall: tall}
	page := func(each, across, key int) []leaves.Block {
		part := leaves.PartOf(len(rows), each, from)
		show := rows[part.From:part.To]
		blocks := these(bar("Kernel in 100 g in the shell", count(len(rows), "nuts")), leaves.Draw{What: signsKey(show, across), Low: key, Most: key}, leaves.Draw{What: b.sharesDrawn(show), Low: low*len(show) + foot, Most: most*len(show) + foot, Weight: 1})
		words := []string{"Each mark is one lot of nuts, never a mean. A table's nuts were not yours: kind, size and dryness differ."}
		if without > 0 {
			words = append(words, "Not on the chart: "+some(without, "cracking")+" without a nut or without two weights that give a share.")
		}
		return append(blocks, says(words...))
	}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wide, 4, keyWide)}}, page(tall, 2, keyTall)
	return out
}

// some is so many of a thing.
func some(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return count(n, one+"s")
}

// signsKey says what each mark of the chart is.
func signsKey(show []weighedNut, across int) leaves.Drawing {
	const r0, px, drop, inside = 14, 36, 13, 24
	signs := []signed{oneOfYours}
	for _, w := range show {
		for _, t := range w.tables {
			if of := tableSigns[t.Table]; !slices.Contains(signs, of) {
				signs = append(signs, of)
			}
		}
	}
	slices.SortStableFunc(signs[1:], func(x, y signed) int { return cmp.Compare(x.said, y.said) })
	return func(r leaves.Room) (out []leaves.Mark) {
		w, h := r.W/float64(across), r.H/float64((len(signs)+across-1)/across)
		for i, s := range signs {
			x, y := w*float64(i%across)+inside, h*(float64(i/across)+.5)
			out = append(out, leaves.Dot(x, y, s.shape, s.hue, r0)...)
			out = append(out, word(s.said, x+inside+8, y+drop, px, leaves.Plain, leaves.Start, w-inside*3))
		}
		return out
	}
}

// sharesSaid are some shares in words, the least first as they stand on the chart; of many only the ends.
func sharesSaid(of []float64) string {
	const most = 3
	least, greatest := asPercent(slices.Min(of)), asPercent(slices.Max(of))
	switch {
	case len(of) > 1 && least == greatest:
		return least + " each"
	case len(of) > most:
		return least + " to " + greatest
	}
	var out []string
	for _, v := range slices.Sorted(slices.Values(of)) {
		out = append(out, asPercent(v))
	}
	return strings.Join(out, ", ")
}

// sharesDrawn is a row for each nut along one scale: the marks of the reader over those of the tables, with the figures
// of both at the end.
func (b *Book) sharesDrawn(show []weighedNut) leaves.Drawing {
	const (
		left, figures   = .17, 560 // a share of the width; what the figures take, at most a part of it
		largest         = .31
		foot, px, small = 62, 40, 34
		radius, apart   = 13, 6
		drop, by        = 13, 44
		tick, named     = 10, 20 // of a hundred
		inside, arrow   = 24, 34
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		right := min(largest, figures/r.W)
		x0, wide, base := r.W*left, r.W*(1-left-right), r.H-foot
		at := func(v float64) float64 { return x0 + wide*v/hundred }
		for v := 0; v <= hundred; v += tick {
			out = append(out, leaves.Line(at(float64(v)), 0, at(float64(v)), base, 2, leaves.Grey))
			if v%named == 0 {
				out = append(out, word(asPercent(float64(v)), at(float64(v)), base+by, small, leaves.Plain, leaves.Middle, by*3))
			}
		}
		each := base / float64(len(show))
		for i, w := range show {
			y := each * float64(i)
			out = append(out, leaves.Line(0, y+each, r.W, y+each, fine, ""), theirs(w.name, 0, y+each/2+drop, px, x0-inside))
			lanes := func(of []float64) (xs []float64, tiers []int, n int) {
				for _, v := range of {
					xs = append(xs, at(v))
				}
				tiers = cracked.Tiers(xs, radius+radius+apart)
				return xs, tiers, slices.Max(append(tiers, -1)) + 1
			}
			printed := make([]float64, len(w.tables))
			for k, t := range w.tables {
				printed[k] = t.Percent
			}
			ours, tiers, n := lanes(w.yours)
			theirs, under, m := lanes(printed)
			lane := min((each-apart*2)/float64(n+max(m, 1)), radius*2.9)
			mid := y + each/2 + lane*float64(n-max(m, 1))/2 // between the two
			size := min(radius, lane/2.3)
			for k, x := range ours {
				out = append(out, leaves.Dot(x, mid-lane*(float64(tiers[k])+.5), oneOfYours.shape, oneOfYours.hue, size)...)
			}
			for k, x := range theirs {
				of := tableSigns[w.tables[k].Table]
				out = append(out, leaves.Dot(x, mid+lane*(float64(under[k])+.5), of.shape, of.hue, size)...)
			}
			said, looks := "in no table here", leaves.Slanted
			if m > 0 {
				said, looks = "tables "+sharesSaid(printed), leaves.Plain
			}
			end, room := r.W*(1-right)+inside, r.W*right-inside-arrow
			out = append(out, word("yours "+sharesSaid(w.yours), end, y+each/2+drop-by/2, px-2, leaves.Bold, leaves.Start, room), word(said, end, y+each/2+drop+by/2+4, small, looks, leaves.Start, room))
			tip := y + each/2
			out = append(out, leaves.Poly{At: [][2]float64{{r.W - arrow/2, tip - drop}, {r.W - fine, tip}, {r.W - arrow/2, tip + drop}}, Edge: outline}, leaves.Tap{Y: y, W: r.W, H: each, Act: b.mine.Opens(w.last)})
		}
		return append(out, leaves.Line(x0, 0, x0, base, inner, ""), leaves.Line(x0, base, x0+wide, base, inner, ""))
	}
}

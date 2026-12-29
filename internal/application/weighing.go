package application

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/kitchen"

	"inkkernel/internal/domain/foods"
	"inkkernel/internal/domain/tools"
)

var (
	asGrams = leaves.With("g")
	// weighs is a weight that was worked out, to a tenth of a gram.
	weighs    = func(v float64) string { return asGrams(math.Round(v*tenth) / tenth) }
	asPercent = func(v float64) string { return leaves.Num(v) + "%" }
)

// share is Edible share: where the weight of some nuts went (FR-081 to FR-083).
func (b *Book) share(w *worked) {
	w.title, w.credit = "Edible share", "Share = kernels ÷ nuts in the shell × 100."
	w.set = [][]leaves.Setting{{w.dial(inShellDial, tools.InShell, "1 to 100,000 g", asGrams)}, {w.dial(kernelsDial, tools.Kernels, "0 g to all of it", asGrams)}, {w.dial(shellDial, tools.Shell, "0 g to what is left", asGrams)}}
	in, kernels, shell := w.v(inShellDial), w.v(kernelsDial), w.v(shellDial)
	of, _ := tools.Edible(in, kernels, shell)
	w.results = these(leaves.Big{Label: "Kernels are", Value: asPercent(of.Share)}, leaves.Big{Label: "Not weighed", Value: asGrams(of.Rest), Fill: leaves.Cyan})
	w.head, w.draw = "Where the weight went", went(in, kernels, shell, of.Rest)
	w.below = these(says("The rest is skin, dust, water and loss: it is never called shell. Weigh both from the same nuts at one moment. 'Keep this' puts the two weights into a cracking of yours."))
	w.foot = []leaves.Button{way("Nuts needed", Laboratory, buyView, ""), way("Shares in tables", Laboratory, sharesView, "")}
	if !tried[shareView].try(w.d.In).Is() { // what is refused cannot be kept
		w.foot = append([]leaves.Button{b.keeping(in, kernels)}, w.foot...)
	}
}

// went is one bar cut into kernels, shell and what was not weighed.
func went(in, kernels, shell, rest float64) leaves.Drawing {
	const px, least, boxed, air = 44, 190, 172, 8
	return func(r leaves.Room) (out []leaves.Mark) {
		top, deep, x := r.H*.2, r.H*.42, 0.0
		out = append(out, word(asGrams(in)+" of nuts in the shell", 0, top-24, 40, leaves.Bold, leaves.Start, r.W))
		foot := top + deep + 48
		for _, p := range []struct {
			of   float64
			fill leaves.Fill
			name string
		}{{kernels, yellow, "kernels"}, {shell, shellF, "shell"}, {rest, cyan, "not weighed"}} {
			long := r.W * p.of / in
			if p.of <= 0 {
				continue
			}
			mid := x + long/2
			out = append(out, leaves.Box(x, top, long, deep, p.fill, inner))
			wide := max(boxed, r.Width(asGrams(p.of), px, leaves.Bold)+air)
			if long > max(least, wide) {
				out = append(out, leaves.Box(mid-wide/2, top+deep/2-34, wide, 62, white, 0), word(asGrams(p.of), mid, top+deep/2+15, px, leaves.Bold, leaves.Middle, wide-air), word(p.name, mid, top+deep+48, 38, leaves.Plain, leaves.Middle, long))
			} else {
				foot += 50
				out = append(out, leaves.Line(mid, top+deep, mid, foot-10, 4, leaves.Black))
				at, anchor := mid-12, leaves.End
				if mid < r.W/2 {
					at, anchor = mid+12, leaves.Start
				}
				out = append(out, word(p.name+": "+asGrams(p.of), at, foot, 38, leaves.Bold, anchor, r.W/2-20))
			}
			x += long
		}
		return out
	}
}

// buy is How much to crack: the nuts for the kernels that are wanted (FR-081 to FR-083).
func (b *Book) buy(w *worked) {
	row := b.Larder.Shares[w.d.At(sharesDial)]
	w.title, w.credit = "How much to crack", "Nuts = kernels ÷ share. Shares: "+cmp.Or(tableTerms[row.Table], row.Table)+"."
	w.set = [][]leaves.Setting{{w.dial(wantedDial, tools.Wanted, "1 to 10,000 g", asGrams)}, {w.dial(percentDial, tools.Share, "yours or a table's", asPercent)}}
	mine, _ := tools.ToCrack(w.v(wantedDial), w.v(percentDial))
	theirs, _ := tools.ToCrack(w.v(wantedDial), row.Percent)
	w.results = these(leaves.Big{Label: "Crack", Value: asGrams(mine)}, leaves.Big{Label: "At the table's " + asPercent(row.Percent), Value: asGrams(theirs), Fill: leaves.Cyan}, leaves.Note{Words: "The table's: " + row.Name + "."})
	of := b.Larder.Shelled(row.Table)
	w.head, w.draw, w.low, w.resets = "Kernel in 100 g in the shell", inAShell(of), 560, []string{sharesDial}
	w.below = these(says("Rounded up, never down. Two tables differ: almonds are 37% in the British one and 39.6% in the American one."), leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: yellow, Words: "kernel"}, {Fill: shellF, Words: "shell and the rest"}}})
	w.foot = []leaves.Button{way("Edible share", Laboratory, shareView, ""), way("Choose a table", Laboratory, sharesView, "")}
}

// nutAlone is a row of a table without what it says of the shell.
func nutAlone(name string) string {
	for _, cut := range []string{", kernel only", ", weighed with shells", ", flesh only", ", fresh"} {
		name = strings.ReplaceAll(name, cut, "")
	}
	return name
}

func inAShell(of []foods.Shelled) leaves.Drawing {
	const left, right, px, drop, edge, by = 520, 110, 32, 12, 4, 35
	return func(r leaves.Room) (out []leaves.Mark) {
		each, full := r.H/float64(len(of)), r.W-left-right
		for i, s := range of {
			y := each * float64(i)
			rows := r.Broken(nutAlone(s.Name), px, leaves.Bold, left-14)
			for k, words := range rows {
				out = append(out, word(words, 0, y+each/2+drop+by*(float64(k)-float64(len(rows)-1)/2), px, leaves.Bold, leaves.Start, left-14))
			}
			out = append(out, leaves.Box(left, y+each*.14, full, each*.7, shellF, edge), leaves.Box(left, y+each*.14, full*s.Percent/hundred, each*.7, yellow, edge),
				word(asPercent(s.Percent), r.W, y+each/2+drop, px, leaves.Bold, leaves.End, right-8))
		}
		return out
	}
}

// tablesShort are the tables whose whole name has no room in a row.
var tablesShort = map[string]string{"USDA Home and Garden Bulletin 176, 1970 (reprint of 1978)": "USDA Home and Garden Bulletin 176, 1970"}

// tableTerms are the tables with their terms.
var tableTerms = map[string]string{british: cofid}

// The row that How much to crack opens with.
const (
	british    = "UK CoFID 2021"
	firstShare = "Almonds"
)

// openShare is the place of that row among the shares.
func (b *Book) openShare() int {
	return max(0, slices.IndexFunc(b.Larder.Shares, func(s foods.Shelled) bool { return s.Table == british && strings.HasPrefix(s.Name, firstShare) }))
}

// shares are what the tables print of a nut without its shell; a tap takes one to the tool (FR-064).
func (b *Book) shares(from int) leaves.Leaf {
	l := compendium.List{Title: "Shares in food tables", Kind: compendium.Measured, Credit: "Kernel in 100 g in the shell, each table by its name. " + cofid + ".", Middle: way("The tool", Laboratory, buyView, "")}
	for i, s := range b.Larder.Shares {
		l.Rows = append(l.Rows, leaves.Item{Name: nutAlone(s.Name), Under: cmp.Or(tablesShort[s.Table], s.Table), End: asPercent(s.Percent), Act: leaves.To(leaves.At(Laboratory, buyView, ""), leaves.Preset{Dial: sharesDial, To: i}, leaves.Preset{Dial: percentDial, To: int(s.Percent*tenth + .5)})})
	}
	return l.Leaf(from)
}

// drying is Weight after drying: water leaves and all else stays (FR-081 to FR-083).
func (b *Book) drying(w *worked) {
	w.title, w.credit = "Weight after drying", "End = start × (100 - water before) ÷ (100 - water after)."
	w.set = [][]leaves.Setting{{w.dial(startDial, tools.Start, "1 to 100,000 g", asGrams)}, {w.dial(beforeDial, tools.WaterBefore, "0 to 99%", asPercent)}, {w.dial(afterDial, tools.WaterAfter, "0% to what it was", asPercent)}}
	start, before, after := w.v(startDial), w.v(beforeDial), w.v(afterDial)
	of, _ := tools.Drying(start, before, after)
	w.results = these(leaves.Big{Label: "It will weigh", Value: weighs(of.Left)}, leaves.Big{Label: "Water gone", Value: weighs(of.Gone), Fill: leaves.Cyan})
	w.head, w.draw = "Only water leaves", twoMasses(start, before, of.Left, after)
	w.below = these(says("Water is counted on the wet weight. No figure here is called safe or dry enough: the pecans of one study have their own page."))
	w.foot = []leaves.Button{way("Dry enough to open", Science, dryView, "")}
}

// twoMasses are the nuts before and after, the water over what stays.
func twoMasses(start, before, left, after float64) leaves.Drawing {
	const head, foot, px = 70, 70, 40
	return func(r leaves.Room) (out []leaves.Mark) {
		base := r.H - foot
		top := max(start, 1)
		for i, m := range []struct {
			when       string
			all, water float64
		}{{"before: ", start, before}, {"after: ", left, after}} {
			x, wide := r.W*(.1+.46*float64(i)), r.W*.34
			water := m.all * m.water / hundred
			dry, wet, mid := (base-head)*(m.all-water)/top, (base-head)*water/top, x+wide/2
			out = append(out, leaves.Box(x, base-dry, wide, dry, leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}, inner), leaves.Box(x, base-dry-wet, wide, wet, cyan, inner))
			if dry > head {
				out = append(out, leaves.Box(mid-100, base-dry/2-34, 200, 62, white, 0), word(weighs(m.all-water), mid, base-dry/2+14, px+2, leaves.Bold, leaves.Middle, 190))
			}
			y := base - dry - wet/2 + 15
			if wet < head+10 {
				y = base - dry - wet - 16
			}
			out = append(out, word(weighs(water)+" of water", mid, y, px, leaves.Bold, leaves.Middle, r.W*.44), word(m.when+asPercent(m.water)+" water", mid, base+48, 38, leaves.Plain, leaves.Middle, r.W*.44))
		}
		return out
	}
}

// scaled is the recipe that Another number opens with.
const scaled = "ghraiba-bil-loz-libyan-almond-ghraiba"

func (b *Book) firstRecipe() dials.Dial {
	of := b.pages.Scales()
	d := upTo(max(len(of)-1, 0))
	d.First = max(0, slices.IndexFunc(of, func(r *almanac.Recipe) bool { return r.ID == scaled }))
	return d
}

// mostScaled is how many amounts have room for what was written beside what is wanted; of more only the last is shown.
const mostScaled = 8

// crowded is how many amounts have room under each other; more stand in two columns.
const crowded = 16

// scale is Another number: a recipe made for more or for fewer (FR-081 to FR-084).
func (b *Book) scale(w *worked) {
	of := b.pages.Scales()[w.d.At(scaleDial)]
	w.title, w.credit = "Another number", "New amount = amount × wanted ÷ written. "+of.Book+", "+of.From.Licence+"."
	whole := func(v float64) string { return leaves.Num(v) }
	w.set = [][]leaves.Setting{{w.dial(writtenDial, tools.Written, "yours to set", whole), w.dial(wantDial, tools.YouWant, "1 to 500", whole)}}
	written, want := w.v(writtenDial), w.v(wantDial)
	times := kitchen.Times{Over: int64(want), Under: int64(written)}
	table := leaves.Table{Heads: []string{"What goes in", "for " + whole(want)}, Shares: []float64{1.5, 1.2}, Px: 34, Low: 42, Most: 96}
	if len(of.Amounts) > mostScaled {
		table.Heads, table.Shares = []string{"What goes in for " + whole(want)}, []float64{1}
	}
	for _, a := range of.Amounts {
		made, _ := kitchen.Made(a, times)
		table.Rows = append(table.Rows, []string{a, made}[2-len(table.Heads):])
	}
	w.results = these(leaves.Big{Label: "Times over", Value: times.String()}, leaves.Name{Name: of.Name, Px: 42})
	w.head, w.draw, w.low = "As written and as you want", twoBatches(int(written), int(want)), 110
	w.table = these(table)
	if n := (len(table.Rows) + 1) / 2; len(table.Rows) > crowded {
		first, second := table, table
		first.Rows, second.Rows, second.Heads = table.Rows[:n], table.Rows[n:], []string{"The rest of it"}
		w.table = these(pair(1, these(first), these(second)))
	}
	w.apart, w.long = true, len(of.Amounts) > mostScaled
	w.below = these(says("Time, temperature and tin do not grow with it. Eggs come out in parts: the part is shown. What it makes stands on the recipe's own page, where its cook wrote it."))
	w.foot = []leaves.Button{way("Choose a recipe", Laboratory, scalesView, ""), {Label: "The recipe", Act: leaves.To(leaves.At(Kitchen, recipeView, of.ID))}}
	w.resets = []string{scaleDial}
}

// twoBatches are as many cookies as were written for and as many as are wanted.
func twoBatches(written, want int) leaves.Drawing {
	const foot, least = 60, 5
	return func(r leaves.Room) (out []leaves.Mark) {
		many := max(written, want)
		across := 1
		for {
			each := r.W * .46 / float64(across)
			if rows := (many + across - 1) / across; float64(rows)*each <= r.H-foot {
				break
			}
			across++
		}
		each := r.W * .46 / float64(across)
		size := max(each*.4, least)
		for k, n := range []int{written, want} {
			x := r.W * .54 * float64(k)
			for i := range n {
				a, c := x+each*(float64(i%across)+.5), each*(float64(i/across)+.5)
				out = append(out, leaves.Disc{X: a, Y: c, R: size, Fill: yellow, Edge: 3})
				if size > foot/4 {
					out = append(out, egg(a, c, size*.5, size*.28, orange, 3))
				}
			}
			said := map[int]string{0: "as written: ", 1: "you want: "}[k]
			out = append(out, word(said+figure(n), x+r.W*.23, r.H-8, 38, leaves.Bold, leaves.Middle, r.W*.46))
		}
		return out
	}
}

// scales are the recipes that can be made for another number.
func (b *Book) scales(from int, d leaves.Reckoner) leaves.Leaf {
	l := compendium.List{Title: "Choose a recipe", Kind: compendium.Sourced, Credit: cookbooks, Middle: way("The tool", Laboratory, scaleView, "")}
	for i, r := range b.pages.Scales() {
		name := r.Name
		if i == d.At(scaleDial) {
			name += " (showing)"
		}
		l.Rows = append(l.Rows, leaves.Item{Name: name, Under: r.Book, End: count(len(r.Amounts), "lines"), Act: leaves.To(leaves.At(Laboratory, scaleView, ""), leaves.Preset{Dial: scaleDial, To: i})})
	}
	slices.SortStableFunc(l.Rows, func(x, y leaves.Item) int { return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)) })
	return l.Leaf(from)
}

package application

import (
	"cmp"
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"

	"inkkernel/internal/domain/foods"
	"inkkernel/internal/domain/measured"
)

// bends are the kinds of tail a fat has, each with its fill (FR-039).
var bends = []struct {
	holds, words string
	fill         leaves.Fill
}{
	{"saturated", "straight: saturated", white}, {"monounsaturated", "one bend: monounsaturated", yellow}, {"polyunsaturated", "two bends or more: polyunsaturated", leaves.Fill{Hue: leaves.Orange, Pattern: "up"}},
}

// leastFat is the fat of a kernel, in grams of a hundred, below which its tails are left off the page.
const leastFat = 10

// bendDial sorts the ten nuts by the fat that bends twice or more where it is 1.
const bendDial = "tails.sort"

func scienceRack(r dials.Rack) { r[bendDial] = upTo(1) }

// fatty are the kernels of the American table that hold much fat, those with the most of a kind of it first.
func (b *Book) fatty(by string) []foods.Kernel {
	of := slices.DeleteFunc(slices.Clone(b.Larder.Kernels), func(k foods.Kernel) bool { return b.food(k).Holds["fat"] < leastFat })
	slices.SortStableFunc(of, func(x, y foods.Kernel) int { return cmp.Compare(b.food(y).Holds[by], b.food(x).Holds[by]) })
	return of
}

// food is what a table says a kernel holds.
func (b *Book) food(k foods.Kernel) *almanac.Food { return b.Almanac.Foods.One(k.Food) }

// tails is the fat of ten nuts by how its tails bend (FR-039).
func (b *Book) tails(d leaves.Reckoner) leaves.Leaf {
	by, turn := "fat", leaves.Button{Label: "Sort by bend", Act: leaves.Put(leaves.Preset{Dial: bendDial, To: 1})}
	if d.At(bendDial) > 0 {
		by, turn = "polyunsaturated", leaves.Button{Label: "Sort by fat", Act: leaves.Put(leaves.Preset{Dial: bendDial})}
	}
	chart := these(bar("Fat in ten nuts, by its tails", "g in 100 g"), leaves.Draw{What: b.fats(b.fatty(by)), Low: 620, Weight: 1})
	key := leaves.Key{}
	for _, o := range bends {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: o.fill, Words: o.words})
	}
	note := says("The figure is all the fat; the bar is what the table tells of its tails. Coconut's fat is nearly all straight; half or more of the fat in macadamia, hazelnut and almond bends once; walnut's bends twice or more.")
	note.Plus = 1
	three := these(bar("Three tails on one molecule", ""), leaves.Draw{What: tailed(true), Low: 380, Most: 520, Weight: .4}, leaves.Say{Words: b.of(tailsView, "Saturated fats", "The rigidity")})
	return b.noted(tailsView, leaves.Leaf{
		Title: sciencePages[2].name, Kind: compendium.Measured, Credit: usda + ": grams in 100 g of kernel. Words: " + wiki + ".", Middle: back(Science),
		Wide: []leaves.Column{{Share: 1.35, Blocks: chart}, {Share: 1, Blocks: flat(these(key, note), three)}}, Tall: flat(these(note), chart, these(key), three),
		Foot: []leaves.Button{turn, way("Every nut", Nuts, "", "")},
	})
}

func (b *Book) fats(of []foods.Kernel) leaves.Drawing {
	const left, right, foot, most, step, px, drop = 250, 130, 54, 80, 20, 38, 13
	return func(r leaves.Room) (out []leaves.Mark) {
		base, room := r.H-foot, r.W-left-right
		each := base / float64(len(of))
		for v := 0; v <= most; v += step {
			x, wide, ink, said := left+room*float64(v)/most, 2.0, leaves.Grey, figure(v)+" g"
			if v == 0 {
				wide, ink, said = outline, leaves.Black, "0"
			}
			out = append(out, leaves.Line(x, 0, x, base, wide, ink), word(said, x, base+42, 32, leaves.Plain, leaves.Middle, left))
		}
		for i, k := range of {
			f, y, x := b.food(k), each*float64(i), float64(left)
			out = append(out, word(k.Name, 0, y+each/2+drop, px, leaves.Bold, leaves.Start, left-drop))
			for _, o := range bends {
				long := f.Holds[o.holds] * room / most
				out = append(out, leaves.Box(x, y+each*.16, long, each*.68, o.fill, fine))
				x += long
			}
			said := word(leaves.Digits(f.Holds["fat"], 3), x+drop, y+each/2+drop, 36, leaves.Bold, leaves.Start, right)
			said.Halo = true
			out = append(out, said)
		}
		return out
	}
}

// tailed is one molecule of fat with three tails: straight, one bend and two bends.
func tailed(names bool) leaves.Drawing {
	const (
		left, top, reach, foot = 60, 60, 60, 90
		carbons, knee, second  = 18, 9, 12
		swing                  = 9.0
	)
	kinds := []struct {
		words string
		at    []int
		hue   string
	}{{"palmitic acid: no double bond", nil, leaves.White}, {"oleic acid: one", []int{knee}, leaves.Yellow}, {"linoleic acid: two", []int{knee, second}, leaves.Orange}}
	return func(r leaves.Room) (out []leaves.Mark) {
		step, each := (r.H-top-foot)/2, (r.W-170)/(carbons-1)
		bend := min(.24, math.Atan(min(step, 170)*.5/(each*knee)))
		out = append(out, leaves.Line(left, top, left, top+2*step, 12, leaves.Black))
		for i, k := range kinds {
			y := top + step*float64(i)
			out = append(out, leaves.Line(left, y, left+reach, y, 10, leaves.Black))
			x, at, lean, last := float64(left+reach), y, 0.0, carbons
			if len(k.at) == 0 {
				last = carbons - 2
			}
			var line [][2]float64
			for n := 1; n <= last; n++ {
				line = append(line, [2]float64{x, at + swing*float64(n%2*2-1)})
				if slices.Contains(k.at, n) {
					lean += bend * map[bool]float64{true: 1, false: .8}[len(k.at) == 1]
				}
				x += each * math.Cos(lean) * .92
				at += each * math.Sin(lean)
			}
			out = append(out, leaves.Poly{At: line, Edge: 7})
			for _, n := range k.at {
				a, b := line[n-1], line[n]
				out = append(out, leaves.Line(a[0]+2, a[1]-14, b[0]+2, b[1]-14, 8, leaves.Red))
			}
			for _, p := range line {
				out = append(out, leaves.Disc{X: p[0], Y: p[1], R: 9, Fill: leaves.Fill{Hue: k.hue}, Edge: fine})
			}
			out = append(out, leaves.Disc{X: left, Y: y, R: 20, Fill: cyan, Edge: inner})
			if names {
				said := word(k.words, left+80, y-32, 34, leaves.Bold, leaves.Start, r.W-left-80)
				said.Halo = true
				out = append(out, said)
			}
		}
		return out
	}
}

// oilcell is how much of the fat of an almond comes free, chewed and ground (FR-039).
func (b *Book) oilcell() leaves.Leaf {
	chart := these(bar("Fat set free by chewing", ""), leaves.Draw{What: b.reached(), Low: 760, Weight: 1})
	more := says("The same nut, ground to a butter before it was eaten, gave up 94 parts in a hundred.")
	more.Plus = 1
	on := these(leaves.Name{Name: "Nine parts in a hundred", Under: "fat that chewing set free from raw almonds"}, leaves.Say{Words: b.of(oilcellView)}, leaves.Facts{Rows: [][2]string{{"Oil bodies, across", b.oilBody()}, {"Samples of each", "4, chewed by people"}}},
		more, leaves.Key{Rows: []leaves.Keyed{{Fill: yellow, Words: "oil shut in, a drop drawn far too large"}, {Fill: white, Words: "cell opened, its oil gone"}}},
		says("The bars were measured, with their spread as a line. The nine cells are drawn to explain: one is opened for each ninth of the fat."), ways("See also", way("From nut to butter", Making, millView, ""), way("Almond", Nuts, nutView, "almond")))
	out := beside(leaves.Leaf{Title: sciencePages[3].name, Kind: compendium.Measured, Credit: b.papers("almond-fat-released", "almond-oil-bodies") + ". Words: " + wiki + ".", Middle: back(Science)}, 1.5, chart, on)
	out.Foot = []leaves.Button{way("The studies", Science, aboutView, "Oil")}
	return b.noted(oilcellView, out)
}

// oilBody is how wide the oil bodies of an almond are, as their paper prints it.
func (b *Book) oilBody() string {
	return b.tablesOf("almond-oil-bodies")[0].Rows[0][1] + " nm"
}

func (b *Book) reached() leaves.Drawing {
	const left, right, foot, cells, wide, whole, px = 300, 40, 60, 9, 220, 100, 40
	return func(r leaves.Room) (out []leaves.Mark) {
		each, room := (r.H-foot)/float64(len(b.Sets.Freed)), r.W-left-right
		for i, f := range b.Sets.Freed {
			y := each * float64(i)
			out = append(out, leaves.Shifted(nineCells(wide, each-22, int(math.Round(f.Percent/whole*cells))), 0, y+8)...)
			at := func(v float64) float64 { return left + room*v/whole }
			mid := y + each*.59
			out = append(out, word(f.Name, left, y+each*.3, px, leaves.Bold, leaves.Start, room-wide), leaves.Box(left, y+each*.42, room, each*.34, white, fine), leaves.Box(left, y+each*.42, at(f.Percent)-left, each*.34, yellow, inner),
				leaves.Line(at(f.Percent-f.Spread), mid, at(f.Percent+f.Spread), mid, outline, leaves.Black), word(leaves.Num(f.Percent)+"%", r.W-right, y+each*.3, 44, leaves.Bold, leaves.End, wide), leaves.Line(0, y+each, r.W, y+each, 2, leaves.Grey))
		}
		return append(out, word("the whole bar: all the fat in what was eaten", left, r.H-14, 32, leaves.Plain, leaves.Start, r.W-left))
	}
}

// nineCells are cells full of oil; the opened ones have let it out.
func nineCells(wide, high float64, opened int) (out []leaves.Mark) {
	order := []int{2, 6, 0, 8, 4, 1, 3, 5, 7}
	drops := [][2]float64{{.28, .3}, {.7, .28}, {.5, .52}, {.27, .74}, {.73, .74}}
	size := min(wide, high) / 3
	left, top := (wide-3*size)/2, (high-3*size)/2
	for i := range order {
		x, y, open := left+size*float64(i%3), top+size*float64(i/3), slices.Contains(order[:opened], i)
		edge := outline
		if open {
			edge = 2
		}
		out = append(out, leaves.Box(x, y, size, size, white, float64(edge)))
		for _, d := range drops {
			if open {
				out = append(out, leaves.Poly{At: oval(x+size*d[0], y+size*d[1], size*.08, size*.08, 0), Edge: fine, Ink: leaves.Grey})
				continue
			}
			out = append(out, leaves.Disc{X: x + size*d[0], Y: y + size*d[1], R: size * .13, Fill: yellow, Edge: fine})
		}
	}
	return out
}

// spanned is a figure nut by nut as bars, a row for each batch.
func spanned(of []measured.Batch, fills []leaves.Fill) leaves.Drawing {
	const left, head, foot, most, step, px, gap, drop = 80, 60, 70, 80, 40, 38, 16, 11
	return func(r leaves.Room) (out []leaves.Mark) {
		high := (r.H - foot) / float64(len(of))
		for k, o := range of {
			base := high*float64(k+1) - gap
			tall := high - head - gap - 40
			each := (r.W - left) / float64(len(o.Values))
			out = append(out, word(o.Name+": "+count(len(o.Values), "nuts"), 0, base-tall-34, px, leaves.Bold, leaves.Start, r.W))
			for v := 0; v <= most; v += step {
				y, wide, ink := base-tall*float64(v)/most, 2.0, leaves.Grey
				if v == 0 {
					wide, ink = outline, leaves.Black
				}
				out = append(out, leaves.Line(left, y, r.W, y, wide, ink), word(figure(v), left-12, y+drop, 32, leaves.Plain, leaves.End, left-12))
			}
			for i, v := range o.Values {
				x, deep := left+each*float64(i), tall*v/most
				said := word(leaves.Digits(v, 2), x+each/2, base-deep-10, 32, leaves.Bold, leaves.Middle, each)
				said.Halo = true
				out = append(out, leaves.Box(x+gap/2, base-deep, each-gap, deep, fills[k], inner), said)
			}
		}
		return append(out, word("one bar is one nut; mg of selenium in a kilogram", r.W, r.H-12, 34, leaves.Plain, leaves.End, r.W))
	}
}

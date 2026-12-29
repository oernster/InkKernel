package application

import (
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

// puzzle is how the cells of two shells lock into each other (FR-033).
func (b *Book) puzzle() leaves.Leaf {
	const low = 700
	fills := []leaves.Fill{yellow, green}
	sizes := []float64{.34, .36}
	facts := leaves.Facts{Rows: [][2]string{{"Neighbours of one cell", "about 14"}}}
	var cards []leaves.Card
	refs := []told.Ref{}
	for i, l := range b.Sets.Lobes {
		cards = append(cards, leaves.Card{Name: l.Name, Under: []string{fmt.Sprintf("%d lobes on a cell, give or take %d", l.Lobes, l.Spread)}, Draw: locked(l.Lobes, sizes[i], fills[i])})
		facts.Rows = append(facts.Rows, [2]string{"Lobes, " + low1(l.Name), fmt.Sprintf("%d ± %d", l.Lobes, l.Spread)})
		refs = append(refs, l.Nut)
	}
	words := slices.Concat(b.of("wall", "Sclereids are a reduced"), b.of(puzzleView))
	return b.noted(puzzleView, beside(leaves.Leaf{
		Title: toPuzzle.Label, Kind: compendium.Schematic, Credit: drawn + " Counts: " + puzzlePaper + ". " + b.credited("wall", puzzleView), Middle: back(Cracking),
		Foot: []leaves.Button{{Label: "Brazil nut's shell", Act: b.pages.Act("nut/brazil-nut")}},
	}, 1.9, these(leaves.Grid{Cards: cards, Across: len(cards), Gap: 16, Low: low, Px: 46}), flat(these(leaves.Name{Name: "A jigsaw in three dimensions"}, leaves.Say{Words: words, Plus: 1}, facts,
		says("Each cell's fingers fit the gaps of the next one. The counts were measured; the shapes are drawn to explain, flat, with seven neighbours in view.")), b.named("See also", refs...), these(ways("", toForce)))))
}

// low1 is a name with its first letter small.
func low1(s string) string { return string(s[0]|' ') + s[1:] }

// locked is one cell of a shell with its lobes among the walls of its neighbours.
func locked(lobes int, size float64, fill leaves.Fill) leaves.Drawing {
	const (
		neighbours = 7
		many       = 20 // from so many lobes each is shallow
		deep       = .22
		shallow    = .12
		turned     = .2
		core       = 5
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		x, y, of := r.W/2, r.H/2, min(r.W, r.H)*size
		out = append(out, leaves.Box(0, 0, r.W, r.H, leaves.Fill{Hue: leaves.White, Pattern: "dots"}, inner))
		for i := range neighbours {
			a := 2*math.Pi*float64(i)/neighbours + turned
			dx, dy := math.Cos(a), math.Sin(a)
			far := min(r.W/2/max(math.Abs(dx), .001), r.H/2/max(math.Abs(dy), .001))
			out = append(out, leaves.Line(x+of*.8*dx, y+of*.8*dy, x+far*dx, y+far*dy, 8, leaves.Black))
		}
		lobe := deep
		if lobes >= many {
			lobe = shallow
		}
		return append(out, filled(lobed(x, y, of, lobes, lobe), fill, 9), filled(lobed(x, y, of*.3, core, .1), white, inner))
	}
}

// lobed is a round shape with so many lobes, each as deep as a share of its half width.
func lobed(x, y, r float64, lobes int, deep float64) (out [][2]float64) {
	const steps, blunt = 16, .55
	n := lobes * steps
	for i := range n + 1 {
		a := 2 * math.Pi * float64(i) / float64(n)
		k := math.Sin(float64(lobes) * a)
		q := r * (1 + math.Copysign(deep*math.Pow(math.Abs(k), blunt), k))
		out = append(out, [2]float64{x + q*math.Cos(a), y + q*math.Sin(a)})
	}
	return out
}

// shaken is why the Brazil nuts come to the top of a box (FR-034).
func (b *Book) shaken() leaves.Leaf {
	const px = 38
	cards := []leaves.Card{
		{Name: "At the start", Under: []string{"all three low down"}, Draw: boxOf([3]float64{.82, .88, .78})}, {Name: "After 70 shakes", Under: []string{"the first is at the top"}, Draw: boxOf([3]float64{.1, .6, .55})},
		{Name: "After 150 shakes", Under: []string{"the other two are there"}, Draw: boxOf([3]float64{.1, .11, .1})},
	}
	grid := func(low, px int) leaves.Grid {
		return leaves.Grid{Cards: cards, Across: len(cards), Gap: 14, Low: low, Px: px}
	}
	seen, why := leaves.Say{Words: b.of(shakenView, "Peanuts are seen", "The first Brazil nut"), Plus: 1}, leaves.Say{Words: b.of(shakenView, "Granular convection")}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: orange, Words: "Brazil nut, numbered"}, {Fill: yellow, Words: "peanut"}}}
	more := says("Not every Brazil nut in the box rose: the others stayed low. The heights in the middle box are drawn to explain.")
	see := b.named("See also", "nut/brazil-nut", "nut/peanut")
	return b.noted(shakenView, leaves.Leaf{
		Title: "Why the big ones rise", Kind: compendium.Schematic, Credit: "Counts and first words: " + shakenPaper + ". Others: " + wiki + ".", Middle: back(Cracking), Foot: []leaves.Button{toForce, way("Gathered, not grown", World, gatheredView, "")},
		Wide: []leaves.Column{{Share: 1, Blocks: these(grid(600, 46), pair(1, these(seen, key), these(why, more)))}}, Tall: flat(these(grid(560, px), seen, why, key, more), see),
	})
}

// boxOf is a box of peanuts with three Brazil nuts in it, each as far down as asked.
func boxOf(down [3]float64) leaves.Drawing {
	places := [3]float64{.21, .53, .8}
	const across, lid, inside, px, drop = 15, .06, .88, 42, 14
	return func(r leaves.Room) (out []leaves.Mark) {
		size := r.W / across
		out = append(out, leaves.Box(0, 0, r.W, r.H, white, 6))
		var big [3][2]float64
		for i := range big {
			big[i] = [2]float64{places[i] * r.W, (lid + down[i]*inside) * r.H}
		}
		row := 0
		for y := r.H*lid + size*.6; y < r.H-size*.5; y += size * 1.08 {
			x := size
			if row%2 > 0 {
				x = size * 1.75
			}
			for ; x < r.W-size*.8; x += size * 1.55 {
				if slices.ContainsFunc(big[:], func(p [2]float64) bool { return math.Hypot((x-p[0])/1.5, y-p[1]) <= size*1.45 }) {
					continue
				}
				const turns, least = 60, 30
				turn := float64((row*37+int(x))%turns-least) * math.Pi / 180
				out = append(out, filled(oval(x, y, size*.68, size*.46, turn), yellow, fine))
			}
			row++
		}
		for i, p := range big {
			at := func(dx, dy float64) [2]float64 { return [2]float64{p[0] + size*dx, p[1] + size*dy} }
			shape := joined(swung(at(-1.55, .3), at(-1.2, -1.2), at(.9, -1.5), at(1.55, -.1)), swung(at(1.55, -.1), at(1.7, .5), at(.9, .75), at(0, .7)), swung(at(0, .7), at(-.8, .75), at(-1.6, .9), at(-1.55, .3)))
			out = append(out, filled(shape, orange, 6), word(figure(i+1), p[0], p[1]+drop, px, leaves.Bold, leaves.Middle, size*2))
		}
		return out
	}
}

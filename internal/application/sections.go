package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

// The walls of a nut cut across, by what made them.
var (
	softWall = leaves.Fill{Hue: leaves.Green, Pattern: "dots"}
	hardWall = leaves.Fill{Hue: leaves.Green, Pattern: "up"}
	seedCoat = leaves.Fill{Hue: leaves.Red, Pattern: "up"}
	seedSkin = red
	kernelIn = yellow
)

// The edges of a drawing: the outline of a thing, a wall within it and a fine line.
const (
	outline = 5
	inner   = 4
	fine    = 3
)

// sections are four nuts cut across, each with the wall that is its shell (FR-023).
var sections = []struct {
	name, shell string
	of          func(x, y, r float64) []leaves.Mark
}{
	{"Hazelnut", "shell: the whole wall of the fruit", cutHazelnut}, {"Almond", "shell: only the inmost wall", cutAlmond}, {"Peanut", "shell: a pod with two seeds", cutPeanut}, {"Macadamia", "shell: the coat of the seed itself", cutMacadamia},
}

func (b *Book) shells() leaves.Leaf {
	var cards []leaves.Card
	for _, s := range sections {
		cards = append(cards, leaves.Card{Name: s.name, Under: []string{s.shell}, Draw: func(r leaves.Room) []leaves.Mark {
			const wide, tall = .3, .46
			return s.of(r.W/2, r.H/2, min(r.W*wide, r.H*tall))
		}})
	}
	head := these(leaves.Name{Name: "Four shells, four answers"}, says("Green was made by the fruit, red by the seed. A slanted fill is hard."))
	grid := leaves.Grid{Cards: cards, Across: 2, Gap: 14, Low: 400, Px: 44}
	key := func(across int) leaves.Key {
		return leaves.Key{Across: across, Rows: []leaves.Keyed{
			{Fill: softWall, Words: "soft wall of the fruit"}, {Fill: hardWall, Words: "hard wall of the fruit"}, {Fill: seedCoat, Words: "hard coat of the seed"}, {Fill: seedSkin, Words: "thin skin of the seed"},
			{Fill: kernelIn, Words: "kernel, in two halves"}, {Fill: white, Words: "gap or leafy husk"},
		}}
	}
	told := flat(these(leaves.Say{Words: b.of(shellsView)}), b.named("See also", "nut/hazelnut", "nut/almond", "nut/peanut", "nut/macadamia"))
	return b.about(shellsView, leaves.Leaf{
		Title: "Whose shell is it?", Kind: compendium.Schematic, Credit: drawn + " Not to scale. " + b.credited(shellsView), Middle: back(IsNut),
		Wide: []leaves.Column{{Share: 2, Blocks: these(grid)}, {Share: 1, Blocks: flat(head, these(key(1)), told)}}, Tall: flat(head, these(grid, key(2)), told),
		Foot: []leaves.Button{{Label: "Class by class", Act: b.pages.Act(refer(kind, nut))}},
	})
}

// halves is the line between the two halves of a kernel.
func halves(x, y, half float64) leaves.Mark {
	return leaves.Line(x-half, y, x+half, y, fine, leaves.Black)
}

func cutHazelnut(x, y, r float64) (out []leaves.Mark) {
	for _, s := range []float64{-1, 1} {
		at := func(dx, dy float64) [2]float64 { return [2]float64{x + s*r*dx, y + r*dy} }
		husk := joined(bent(at(.25, .98), at(1.35, .7), at(1.16, -.5)), [][2]float64{at(1, -.28), at(.98, -.58)}, bent(at(.98, -.58), at(1.1, .6), at(.25, .9)), [][2]float64{at(.25, .98)})
		out = append(out, filled(husk, white, inner))
	}
	return append(out, egg(x, y, r*.92, r*.92, hardWall, outline), egg(x, y, r*.74, r*.74, white, inner), egg(x, y+r*.03, r*.66, r*.66, seedSkin, fine), egg(x, y+r*.03, r*.61, r*.61, kernelIn, 2),
		leaves.Line(x, y-r*.5, x, y+r*.58, fine, leaves.Black))
}

func cutAlmond(x, y, r float64) []leaves.Mark {
	return []leaves.Mark{egg(x, y, r*1.06, r*.98, softWall, outline), egg(x, y, r*.78, r*.68, hardWall, outline), egg(x, y, r*.58, r*.48, white, inner), egg(x, y, r*.52, r*.42, seedSkin, fine), egg(x, y, r*.47, r*.37, kernelIn, 2), halves(x, y, r*.42)}
}

func cutPeanut(x, y, r float64) []leaves.Mark {
	a := r * .62
	at := func(dx, dy float64) [2]float64 { return [2]float64{x + a*dx, y + a*dy} }
	pod := joined(swung(at(-2.3, 0), at(-2.3, -1.5), at(-.5, -1.4), at(0, -.82)), swung(at(0, -.82), at(.5, -1.4), at(2.3, -1.5), at(2.3, 0)), swung(at(2.3, 0), at(2.3, 1.5), at(.5, 1.4), at(0, .82)), swung(at(0, .82), at(-.5, 1.4), at(-2.3, 1.5), at(-2.3, 0)))
	out := []leaves.Mark{filled(pod, hardWall, outline)}
	for _, s := range []float64{-1, 1} {
		seed := x + s*a*1.1
		out = append(out, egg(seed, y, a*.98, a*.92, white, inner), egg(seed, y, a*.84, a*.72, seedSkin, fine), egg(seed, y, a*.76, a*.64, kernelIn, 2), halves(seed, y, a*.7))
	}
	return out
}

func cutMacadamia(x, y, r float64) []leaves.Mark {
	return []leaves.Mark{egg(x, y, r*.98, r*.98, softWall, outline), egg(x, y, r*.82, r*.82, white, inner), egg(x, y, r*.78, r*.78, seedCoat, inner), egg(x, y, r*.56, r*.56, white, fine), egg(x, y, r*.52, r*.52, kernelIn, fine), halves(x, y, r*.5)}
}

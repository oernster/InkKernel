package application

import (
	"slices"

	"remarkablepro-common/application/leaves"
)

// courses are the pages of a subject that the arrows go through, each in its order.
var courses = [][]leaves.Link{
	{leaves.At(IsNut, shellsView, ""), leaves.At(IsNut, quarrelView, "")},
	{leaves.At(Nuts, compareView, ""), leaves.At(Nuts, namesView, "")},
	{leaves.At(Cracking, forceView, ""), leaves.At(Cracking, wallView, ""), leaves.At(Cracking, puzzleView, ""), leaves.At(Cracking, shakenView, "")},
	{leaves.At(Science, dryView, ""), leaves.At(Science, waterView, ""), leaves.At(Science, tailsView, ""), leaves.At(Science, oilcellView, ""), leaves.At(Science, rancidView, ""), leaves.At(Science, roastView, ""), leaves.At(Science, oiltopView, ""), leaves.At(Science, seleniumView, "")},
	{leaves.At(Making, millView, ""), leaves.At(Making, marzipanView, "")},
	{leaves.At(World, harvestView, ""), leaves.At(World, bunyaView, ""), leaves.At(World, pehuenView, ""), leaves.At(World, gatheredView, "")},
	{leaves.At(Orchard, flowersView, ""), leaves.At(Orchard, beastsView, "")},
	{leaves.At(Care, allergyView, ""), leaves.At(Care, horseView, ""), leaves.At(Care, mouldView, ""), leaves.At(Care, cashewView, "")},
}

// turned gives a page the arrows of the course that it is in; one at an end of it has nothing before or after it.
func turned(at leaves.Link, of leaves.Leaf) leaves.Leaf {
	for _, course := range courses {
		i := slices.Index(course, at)
		if i < 0 {
			continue
		}
		of.Arrows = true
		if i > 0 {
			of.Before = leaves.To(course[i-1])
		}
		if i < len(course)-1 {
			of.After = leaves.To(course[i+1])
		}
	}
	return of
}

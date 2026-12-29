package application

import (
	"remarkablepro-common/application/leaves"
)

// noNetwork is what the front page says of the network. It never says that the whole app needs none.
const noNetwork = "Built in: words, figures and drawings need no network. A full article is fetched only when you ask for it."

// The photographs of the tiles that show one, by their IDs.
const (
	shotIsNut    = "hazelnuts-whole-and-as-kernels"
	shotNuts     = "pistachios-in-split-shells"
	shotCracking = "lever-nutcracker-among-broken-shells"
	shotMaking   = "mill-letting-out-peanut-butter"
	shotOrchard  = "male-catkins-of-the-hazel"
	shotKitchen  = "nougat-bars-with-almonds-and-hazelnuts"
	shotCare     = "horse-chestnuts-with-their-husks"
	shotHistory  = "two-walnuts-adriaen-coorte-1702"
)

// Front is the nut of the day over the thirteen subjects (FR-001, FR-018).
func (b *Book) Front() leaves.Front {
	ref, of := b.pages.Daily(b.today(), nut)
	f := leaves.Front{Heading: "Nut of the day", Note: noNetwork}
	if of != nil {
		to, _ := b.pages.Link(ref)
		f.Name, f.Under, f.Words, f.Picture, f.Link = of.Name, of.Under, of.Says(), b.pages.Face(of), to.Link
	}
	face := func(id string) leaves.Drawing { return b.pages.Beside(id) }
	for i, d := range []struct {
		count string
		draw  leaves.Drawing
	}{
		{b.many(kind, "classes of shell"), face(shotIsNut)}, {b.many(nut, "kinds"), face(shotNuts)}, {"six nuts measured", face(shotCracking)}, {"oil, water, roasting", b.signCurve},
		{b.many(product, "products"), face(shotMaking)}, {b.many(place, "places"), b.signMap}, {"blossom to blight", face(shotOrchard)}, {count(len(b.Almanac.Recipes.All()), "recipes"), face(shotKitchen)},
		{count(len(b.Almanac.Foods.All()), "foods"), b.signBars}, {"lists and warnings", face(shotCare)}, {count(len(b.Almanac.Moments.All()), "moments"), face(shotHistory)}, {count(len(toolCards), "tools"), signLever},
		{"yours to write", leaves.Slip("cracked today", "seam first, then", "it came out whole")},
	} {
		f.Tiles = append(f.Tiles, leaves.Tile{Name: subjects[i], Count: d.count, Draw: d.draw})
	}
	return f
}

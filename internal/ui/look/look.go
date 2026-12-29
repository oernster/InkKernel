// Package look is what the app hands to the shared painters: its size, its two painters and what About says of
// its sources.
package look

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkkernel/internal/application"
)

// Credits are the sources in short; SOURCES.md has every one (FR-004).
var Credits = []screens.Credit{
	{Project: "Words of every subject: Wikipedia", Terms: "CC BY-SA 4.0"},
	{Project: "Recipes: Wikibooks; old books", Terms: "CC BY-SA 4.0; public domain"},
	{Project: "Harvests: FAO, FAOSTAT; names: Kew", Terms: "CC BY 4.0; CC BY 3.0"},
	{Project: "Food tables of nine countries; papers", Terms: "Named on each page"},
	{Project: "Warnings: NHS, FSA; laws: UK, EU", Terms: "OGL v3.0; EUR-Lex"},
	{Project: "Photographs: Wikimedia Commons", Terms: "Credited with each"},
}

// Size is that of the panel held upright (FR-008).
func Size() image.Point {
	g := atlas.For(surface.Portrait)
	return image.Pt(g.Width, g.Height)
}

// Painters are the app's, one for each layout.
func Painters(fonts *canvas.Fonts, about screens.About, pictures atlas.Pictures) loop.Painters[*leaf.Painter] {
	of := func(l surface.Layout) *leaf.Painter { return leaf.New(l, fonts, about, application.Motto, pictures) }
	return loop.Painters[*leaf.Painter]{Landscape: of(surface.Landscape), Portrait: of(surface.Portrait)}
}

// Package fit goes everywhere in the app that a tap leads and holds what stands there to its place.
package fit

import (
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkkernel"
	"inkkernel/internal/application"
	"inkkernel/internal/ui/look"
	"inkkernel/testkit"
)

// leastPages is how many pages there are at the least, so that a way that was lost is seen.
const leastPages = 1000

// FR-005, FR-015, FR-018, NFR-LEGIBLE-001: every page in both layouts holds its words, none is a dead end and
// nothing leads to nowhere.
func TestEveryPageFits(t *testing.T) {
	leafkit.Crawl{Book: testkit.Book(), Name: application.Name, Motto: application.Motto, Kinds: []string{"Sources", "Measured", "Worked out", "Schematic", diary.Yours}, Least: leastPages, Fronts: testkit.Fronts()}.Everywhere(t)
}

// FR-004: what About says of the app and its sources ends above Back, with a blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkkernel.Manifest, Logo: inkkernel.Logo, Subtitle: application.Motto, Version: inkkernel.Version,
		Licence: inkkernel.Licence, Address: inkkernel.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(leaf.New(l, f.Fonts, info.About, application.Motto, leafkit.Grey).Painter, info.About)
	})
}

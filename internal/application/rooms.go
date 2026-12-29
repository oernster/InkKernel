package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/told"
)

func room(name string, s leaves.Subject, view, id string) compendium.Room {
	return compendium.Room{Name: name, Link: leaves.At(s, view, id)}
}

// rooms are the pages that are of no one thing, by the names that the data gives them.
var rooms = map[string]compendium.Room{
	"shells":      room("Whose shell is it?", IsNut, shellsView, ""),
	"bunya":       room("The bunya gatherings", World, bunyaView, ""),
	"pehuen":      room("The pehuén forest", World, pehuenView, ""),
	"butter":      room("Peanut butter: whose?", History, butterView, ""),
	"disputes":    room("Dates in dispute", History, disputesView, ""),
	"customs":     room("Customs", World, customsView, ""),
	"two-walnuts": room("Two walnuts, painted", History, tombsView, ""),
	"marzipan":    room("Marzipan", Making, marzipanView, ""),
	"mould":       room("Mould", Care, mouldView, ""),
	"nutcrackers": room("Nutcrackers", Cracking, crackersView, ""),
}

// Pages are the names of the app's own pages, for the check of what the data leads to.
func Pages() (out []string) {
	for name := range rooms {
		out = append(out, name)
	}
	return out
}

// Leads is the way to a page by what the data calls it; the front page for what there is not.
func (b *Book) Leads(ref told.Ref) leaves.Link {
	to, _ := b.pages.Link(ref)
	return to.Link
}

// papersNamed stands for the studies, each of which names its paper on its own page.
const papersNamed = "The papers that Studies names, CC BY"

// behind is, for each subject, whose words and figures it is told by, for About these figures (FR-004). The classes that
// rest on no sentence say so here as well as on their pages (FR-024, FR-004).
var behind = [][]string{
	{wiki, kewWhole, "Sorted into ten classes by the maker of this app"},
	{wiki, kewWhole, usda, "Not here: every nut there is"},
	{"PMC4125148, CC BY 4.0", papersNamed, wiki},
	{papersNamed, pubchem, usda},
	{wiki, "US Department of Agriculture, Nuts in Family Meals, 1970, public domain"},
	{wiki, fao, registers, countries.Told},
	{wiki},
	{cookbooks, "Allergens: read twice, line by line, from what goes in", "NHS website and Food Standards Agency, Open Government Licence v3.0"},
	{tables, usda, cofid},
	{"Regulation 1169/2011 and Regulation 1881/2006, OGL v3.0 and EUR-Lex", "US Food and Drug Administration, public domain", "Food Standards Australia New Zealand, names only", "NHS website and Food Standards Agency, Open Government Licence v3.0"},
	{wiki, "Papers under CC BY 4.0"},
	{"Figures that you set", cofid},
	{"You: what you wrote, weighed and chose", "Shares of kernel beside yours: UK CoFID 2021; Norway 2026; US Department of Agriculture"},
}

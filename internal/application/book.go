// Package application is what InkKernel tells: a book of twelve subjects over what is built in, each subject in
// files of its own, with a thirteenth that is the reader's.
package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/allergens"
	"inkkernel/internal/domain/crops"
	"inkkernel/internal/domain/foods"
	"inkkernel/internal/domain/laws"
	"inkkernel/internal/domain/measured"
)

// Name and Motto are what the app is called and what stands under it.
const (
	Name  = "InkKernel"
	Motto = "From shell to seed"
)

// The subjects, in the order of the front page (FR-001).
const (
	IsNut leaves.Subject = iota + 1
	Nuts
	Cracking
	Science
	Making
	World
	Orchard
	Kitchen
	Inside
	Care
	History
	Laboratory
	Mine // My nuts, the reader's own
)

// The sorts of the things.
const (
	kind      = "kind"
	part      = "part"
	nut       = "nut"
	cracker   = "cracker"
	molecule  = "molecule"
	study     = "study"
	step      = "step"
	product   = "product"
	byproduct = "byproduct"
	tool      = "tool"
	fault     = "fault"
	place     = "place"
	protected = "protected"
	custom    = "custom"
	orchard   = "orchard"
	alike     = "alike"
	topic     = "topic"
)

// Whose the words, the outlines and the figures are.
const (
	wiki     = "Wikipedia, CC BY-SA 4.0"
	outlines = "Outlines: Natural Earth, public domain."
	eachOwn  = "Pictures: on their own pages."
	drawn    = "Drawn for InkKernel."
	kew      = "Kew, CC BY 3.0"
	kewWhole = "Royal Botanic Gardens, Kew, World Checklist of Vascular Plants, CC BY 3.0"
	pubchem  = "PubChem, public domain"
	fao      = "FAO, FAOSTAT, CC BY 4.0"
	byTheCC  = "CC BY 4.0"
	cofid    = "UK CoFID 2021, Crown copyright, OGL v3.0"
	usda     = "USDA SR Legacy, public domain"
)

// Settings are the dials as the reader left them, which the tablet keeps.
type Settings = dials.Set

// Held is what is built in.
type Held struct {
	Almanac   *almanac.Almanac
	Outlines  *countries.Outlines
	Dots      []crops.Dot
	Crops     []*crops.Crop
	Larder    *foods.Larder
	Sets      *measured.Sets
	Tables    []measured.Table
	Laws      *laws.Book
	Molecules []*molecules.Molecule
	Rests     []allergens.Rest
	Readings  []allergens.Reading
	Credits   []cited.Source
}

// Book is the app. It answers leaves.Book.
type Book struct {
	Held
	pages   compendium.Pages
	history *compendium.History
	today   func() dates.Date
	read    map[string]*allergens.Reading
	rests   map[string]*allergens.Rest
	mine    *diary.Diary
	nutsBy  map[string]told.Ref // the nuts that an entry may be of, by the names it offers
}

// New is the app over what is built in, with what keeps the reader's own entries; keeps says the day as well.
func New(held Held, keeps diary.Deps) *Book {
	b := &Book{Held: held, today: keeps.Today, read: map[string]*allergens.Reading{}, rests: map[string]*allergens.Rest{}}
	for i := range held.Readings {
		b.read[held.Readings[i].ID] = &held.Readings[i]
	}
	for i := range held.Rests {
		b.rests[held.Rests[i].ID] = &held.Rests[i]
	}
	b.pages = compendium.Pages{Of: held.Almanac, Rooms: rooms, Also: b.holds, Whose: whose}
	h := b.told()
	b.pages.Homes = h.Stands()
	for sort, home := range homes {
		b.pages.Homes[sort] = home
	}
	h.Pages = b.pages
	b.history = h.Opened()
	b.mine = b.diary(keeps)
	return b
}

// home is where the pages of a sort are and what one of them is called, with the way back to the page that lists them.
func home(one string, subject leaves.Subject, view, back string, to leaves.Link) compendium.Home {
	return compendium.Home{One: one, Subject: subject, View: view, Back: leaves.Button{Label: back, Act: leaves.To(to)}}
}

// opened is the page a subject opens on.
func opened(s leaves.Subject) leaves.Link { return leaves.At(s, "", "") }

// back is the way back to the page a subject opens on.
func back(s leaves.Subject) leaves.Button {
	return leaves.Button{Label: subjects[s-1], Act: leaves.To(opened(s))}
}

// way is a button that leads to a page.
func way(label string, s leaves.Subject, view, id string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(s, view, id))}
}

// allOf is the way from the page a subject opens on to the list of them all.
var allOf = way("All subjects", IsNut, contentsView, "")

// theList is the way back where the name of the list has no room at the foot of the portrait layout.
const theList = "The list"

var homes = map[string]compendium.Home{
	kind:               home("the class", IsNut, classView, "Classes", opened(IsNut)),
	part:               home("the part", IsNut, partView, "Parts", leaves.At(IsNut, partsView, "")),
	nut:                home("the nut", Nuts, nutView, subjects[Nuts-1], opened(Nuts)),
	cracker:            home("the nutcracker", Cracking, crackerView, theList, leaves.At(Cracking, crackersView, "")),
	molecule:           home("the molecule", Science, moleculeView, theList, leaves.At(Science, moleculesView, "")),
	study:              home("the study", Science, studyView, "Studies", leaves.At(Science, studiesView, "")),
	step:               home("the step", Making, stepView, subjects[Making-1], opened(Making)),
	product:            home("the product", Making, productView, "Products", leaves.At(Making, productsView, "")),
	byproduct:          home("what is left over", Making, leftView, "Left over", leaves.At(Making, leftsView, "")),
	tool:               home("the tool", Making, toolView, "Tools", leaves.At(Making, toolsView, "")),
	fault:              home("the fault", Making, faultView, "Faults", leaves.At(Making, faultsView, "")),
	place:              home("the place", World, placeView, "Places", leaves.At(World, placesView, "")),
	protected:          home("the protected name", World, protectedView, "Names", leaves.At(World, protectedsView, "")),
	custom:             home("the custom", World, customView, "Customs", leaves.At(World, customsView, "")),
	orchard:            home("the orchard page", Orchard, orchardView, theList, leaves.At(Orchard, orchardsView, "")),
	alike:              home("not a food", Care, alikeView, theList, leaves.At(Care, alikesView, "")),
	almanac.RecipeSort: home("the recipe", Kitchen, recipeView, "Recipes", leaves.At(Kitchen, recipesView, "")),
}

var subjects = []string{"Is it a nut?", "Nuts", "Cracking", "Science", "Making", "World", "Orchard", "Kitchen", "What is in it", "Care and law", "History", "Laboratory", "My nuts"}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return subjects }

// NotFor is why there is nothing to write on a page (FR-016).
func (*Book) NotFor() string { return "Notes are for a page about one thing." }

// Rack is the dials of the whole app.
func (b *Book) Rack() dials.Rack {
	r := dials.Rack{}
	b.nutsRack(r)
	crackRack(r)
	scienceRack(r)
	b.worldRack(r)
	b.insideRack(r)
	b.toolsRack(r)
	return r
}

// Settled puts right what the dial turned has upset.
func (b *Book) Settled(set dials.Set, turned string) dials.Set {
	return b.kept(b.worldSettled(set, turned), turned)
}

// Leaf is a page, whose ways on can be told apart (FR-001 to FR-088).
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	of, has := b.leaf(at, leaves.Reckoner{Rack: b.Rack(), Set: set})
	if !has {
		return leaves.Leaf{}, false
	}
	if at.View == "" && !of.Middle.Act.Does() {
		of.Middle = allOf
	}
	of.Clear = true
	return b.pages.Apart(at, turned(at, of)), true
}

func (b *Book) leaf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.Subject {
	case IsNut:
		return b.isNut(at)
	case Nuts:
		return b.nuts(at, d)
	case Cracking:
		return b.cracking(at, d)
	case Science:
		return b.science(at, d)
	case Making:
		return b.making(at)
	case World:
		return b.world(at, d)
	case Orchard:
		return b.orchard(at)
	case Kitchen:
		return b.kitchen(at)
	case Inside:
		return b.inside(at, d)
	case Care:
		return b.care(at)
	case History:
		return b.past(at)
	case Laboratory:
		return b.laboratory(at, d)
	case Mine:
		return b.ours(at)
	}
	return leaves.Leaf{}, false
}

// Behind are the subjects' sources that About these figures names besides those on their pages (FR-004).
func (b *Book) Behind(of leaves.Subject) []string { return behind[of-1] }

// finds are the sorts that Find finds under each subject.
var finds = map[leaves.Subject][]string{
	IsNut: {kind, part}, Nuts: {nut}, Cracking: {cracker}, Science: {molecule, study}, Making: {step, product, byproduct, tool, fault}, World: {place, protected, custom}, Orchard: {orchard}, Kitchen: {almanac.RecipeSort},
	Care: {alike}, History: {almanac.MomentSort, almanac.PersonSort},
}

// alone are the pages under each subject that are of no one thing, which Find finds by their titles.
var alone = map[leaves.Subject][]string{
	IsNut: {shellsView, quarrelView}, Nuts: {namesView, compareView}, Cracking: {forceView, wallView, puzzleView, shakenView}, Science: {dryView, waterView, tailsView, oilcellView, rancidView, roastView, oiltopView, seleniumView},
	Making: {millView, marzipanView}, World: {harvestView, bunyaView, pehuenView, gatheredView}, Orchard: {flowersView, beastsView}, Kitchen: {measuresView}, Inside: {pairView}, Care: {allergyView, horseView, mouldView, cashewView},
	History: {butterView, disputesView, tombsView}, Laboratory: {shareView, buyView, leverView, pointView, dryingView, scaleView, tempsView, landView},
}

// notFood is said in Find of what is no food (FR-014, FR-071).
const notFood = "NOT FOOD: look-alike"

// Entries are what Find finds under a subject (FR-014).
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	if of == Mine {
		return b.mine.Entries()
	}
	out := append(leaves.PagesOf(b, of, alone[of]...), b.pages.Entries(finds[of]...)...)
	switch of {
	case Care:
		for i := range out {
			if out[i].Link.View == alikeView {
				out[i].Under = notFood
			}
		}
	case Inside:
		out = append(out, b.foodEntries()...)
	}
	return out
}

// one is a thing by its sort and ID; nil for none.
func (b *Book) one(sort, id string) *almanac.Thing { return b.Almanac.Of(sort).One(id) }

// all are the things of a sort.
func (b *Book) all(sort string) []*almanac.Thing {
	return b.Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true })
}

func (b *Book) many(sort, what string) string { return count(len(b.all(sort)), what) }

// refer is the Ref of a thing of a sort.
func refer(sort, id string) told.Ref { return told.Ref(sort + "/" + id) }

// thing is the page of one of a sort, with what stands beside it in the list it is from.
func (b *Book) thing(sort, id string, beside []*almanac.Thing, more func(*almanac.Thing, *compendium.Page)) (leaves.Leaf, bool) {
	t := b.one(sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	p := compendium.Page{Ref: refer(sort, id), Thing: t, Beside: compendium.Refs(sort, beside)}
	if more != nil {
		more(t, &p)
	}
	return b.portrait(b.cautioned(p)), true
}

// about gives a page the article that its topic is from.
func (b *Book) about(id string, out leaves.Leaf) leaves.Leaf {
	t := b.one(topic, id)
	if out.Article = t.Article(); out.Article != "" {
		out.Foot = append(out.Foot, leaves.Button{Label: compendium.ReadAbout, Act: leaves.Read()})
	}
	return out
}

// noted is about for a page of one thing, which has notes to write on it.
func (b *Book) noted(id string, out leaves.Leaf) leaves.Leaf {
	out = b.about(id, out)
	out.Matter.Key, out.Matter.Name = topic+"/"+id, out.Title
	return out
}

// list is a page of things as rows.
func (b *Book) list(title, sort string, of []*almanac.Thing, from int, middle leaves.Button, over ...leaves.Block) leaves.Leaf {
	return compendium.List{Title: title, Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(sort, of), Wide: listWide, Tall: listTall, Over: over, Middle: middle}.Leaf(from)
}

// listWide and listTall are how many rows a list has on a page of each layout.
const listWide, listTall = 14, 14

// FindTitle stands over the search.
func (b *Book) FindTitle() string { return "Find anything in InkKernel" }

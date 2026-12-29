package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"

	"inkkernel/internal/application"
	"inkkernel/internal/domain/allergens"
	"inkkernel/testkit"
)

const (
	readTwice = "Read twice, line by line, from what goes in. Ready-made ingredients differ: read their labels. What is not named is not promised."
	wholeNuts = "Whole nuts should not be given to children under 5 years old"
)

// FR-058, FR-059: every recipe has its page with its source; none was cooked here.
func TestTheRecipes(t *testing.T) {
	t.Parallel()
	a := testkit.Held().Almanac
	holds(t, page(t, at(application.Kitchen, "")), "116", "InkKernel has cooked none of them.")
	groups := map[string]bool{}
	for _, r := range a.Recipes.All() {
		p := see(t, "recipe/"+r.ID)
		holds(t, p, r.From.Name, "Not cooked by us.")
		groups[r.Group] = true
	}
	if len(groups) != 8 {
		t.Errorf("%d groups", len(groups))
	}
	for _, left := range []string{"granola", "baked-chestnuts-farmer", "toasted-baguette-slices-with-pecan-butter-brie-and-apples"} {
		if a.Recipes.One(left) != nil {
			t.Errorf("%s is there, though what it holds could not be settled", left)
		}
	}
	for _, id := range []string{"", "source", "marzipan", "group-0"} {
		every(t, leaves.At(application.Kitchen, "recipes", id))
	}
	for _, id := range []string{"almond", "several"} {
		every(t, leaves.At(application.Kitchen, "of", id))
	}
}

// reading is what was read in a recipe; nil for none.
func reading(h application.Held, id string) *allergens.Reading {
	for i := range h.Readings {
		if h.Readings[i].ID == id {
			return &h.Readings[i]
		}
	}
	return nil
}

// FR-060: every allergen that was read in a recipe stands on its page and on that of its reading, with its line; no
// recipe is called free of anything.
func TestTheAllergens(t *testing.T) {
	t.Parallel()
	h := testkit.Held()
	for _, r := range h.Almanac.Recipes.All() {
		read := reading(h, r.ID)
		if read == nil {
			t.Fatalf("%s was not read", r.ID)
		}
		p, lines := see(t, "recipe/"+r.ID), every(t, leaves.At(application.Kitchen, "read", r.ID))
		var all strings.Builder
		for _, one := range lines {
			all.WriteString(one.Says())
		}
		if !strings.Contains(all.String(), readTwice) {
			t.Errorf("%s does not say how it was read", r.ID)
		}
		for _, of := range read.Told {
			holds(t, p, of.Allergen)
			if !strings.Contains(all.String(), of.Allergen) {
				t.Errorf("the reading of %s has no %s", r.ID, of.Allergen)
			}
		}
		for _, never := range []string{"read by a person", "free of", "allergen free", "contains no "} {
			lacks(t, p, never)
			if strings.Contains(strings.ToLower(all.String()), never) {
				t.Errorf("the reading of %s says %q", r.ID, never)
			}
		}
	}
	holds(t, see(t, "recipe/basic-french-macarons"), "filling")
}

// FR-060: an allergen of the whole recipe, which no one line brings, is told with its reason.
func TestAnAllergenOfNoLine(t *testing.T) {
	t.Parallel()
	const id = "almond-soup"
	p := drawnWith(t, func(h *application.Held) {
		read := reading(*h, id)
		read.Told = append([]allergens.Told{{Allergen: "Celery", What: "celery", Why: []string{"the stock of the book is not named"}}}, read.Told...)
	}, leaves.At(application.Kitchen, "read", id))
	holds(t, p, "Celery", "The whole recipe", "the stock of the book is not named")
}

// FR-061 to FR-063: hot sugar, raw egg and whole nuts have the authority's words on the recipes they are in.
func TestTheWarnings(t *testing.T) {
	t.Parallel()
	a := testkit.Held().Almanac
	many := 0
	for _, r := range a.Recipes.All() {
		p := see(t, "recipe/"+r.ID)
		for _, id := range r.Warns {
			many++
			holds(t, p, a.Warnings.One(id).Words[0])
		}
		for _, line := range append(r.Amounts, r.Steps...) {
			for _, never := range []string{"bitter almond", "apricot kernel"} {
				if strings.Contains(strings.ToLower(line), never) && !strings.Contains(strings.ToLower(line), "extract") {
					t.Errorf("%s says %q", r.ID, line)
				}
			}
		}
	}
	if many == 0 {
		t.Error("no recipe warns")
	}
	holds(t, see(t, "recipe/ghraiba-bil-loz-libyan-almond-ghraiba"), wholeNuts)
	holds(t, page(t, at(application.Care, "children")), wholeNuts, "Do not give nut butter on its own")
}

// FR-064: what a cup weighs by how the nut was cut; there is no list of measures called none.
func TestTheCups(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Kitchen, "measures")), "143 g", "92 g", "InkKernel gives none")
	for _, id := range []string{"", "butters-and-oils"} {
		if len(every(t, leaves.At(application.Kitchen, "cups", id))) == 0 {
			t.Errorf("no measures in %q", id)
		}
	}
	if _, has := testkit.Book().Leaf(leaves.At(application.Kitchen, "cups", "none"), nil); has {
		t.Error("there are measures called none")
	}
}

// FR-066, FR-067: ten tables, never mixed; five of them stand side by side and the page says so.
func TestTheTables(t *testing.T) {
	t.Parallel()
	d := testkit.Book().Rack()
	if got := d["inside.table"].Most - d["inside.table"].Least + 1; got != 10 {
		t.Errorf("%d tables", got)
	}
	for i := d["inside.table"].Least; i <= d["inside.table"].Most; i++ {
		page(t, at(application.Inside, ""), to("inside.table", i))
	}
	for i := d["inside.left"].Least; i <= d["inside.left"].Most; i++ {
		page(t, at(application.Inside, "pair"), to("inside.left", i), to("inside.right", d["inside.right"].Most-i))
	}
}

// FR-069, FR-070: four lists that are never one; the words of the National Health Service stand beside them.
func TestTheLists(t *testing.T) {
	t.Parallel()
	p := page(t, at(application.Care, "allergy"))
	holds(t, p, "Great Britain", "European Union", "United States", "Australia, New Zealand", "A nut off a list is not said to be safe.", "Canada's list is not here", "Call 999", "999 is the number in the United Kingdom")
	pine := page(t, leaves.At(application.Care, "named", "stone-pine")).Says()
	if !strings.Contains(pine, "Pine nut") {
		t.Errorf("the pine nut's page says %.400s", pine)
	}
}

// FR-069: a name too long for its box goes on under itself, whole.
func TestALongNameInItsBox(t *testing.T) {
	t.Parallel()
	of, _ := testkit.Book().Leaf(at(application.Care, "allergy"), nil)
	boxes := 0
	for _, block := range of.Tall {
		split, is := block.(leaves.Split)
		if !is {
			continue
		}
		for _, part := range split.Parts {
			for _, b := range part.Blocks {
				if drawn, is := b.(leaves.Draw); is {
					boxes++
					said := strings.Join(leafkit.Of(drawn.What(leafkit.Room(400, 900))).Words, " ")
					for _, name := range testkit.Held().Laws.Lists[boxes-1].Names {
						if !strings.Contains(strings.ToLower(said), strings.ToLower(name)) {
							t.Errorf("%q is not whole in: %s", name, said)
						}
					}
				}
			}
		}
	}
	if boxes != len(testkit.Held().Laws.Lists) {
		t.Errorf("%d boxes", boxes)
	}
}

// FR-071, FR-072, FR-074: ten look-alikes that are no food, none of them among the nuts, the recipes or the figures.
func TestTheLookAlikes(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	if got := len(ids("alike")); got != 10 {
		t.Errorf("%d look-alikes", got)
	}
	for _, id := range ids("alike") {
		if to := b.Leads(told.Ref("alike/" + id)); to.Subject != application.Care {
			t.Errorf("%s stands under %d", id, to.Subject)
		}
		holds(t, see(t, "alike/"+id), "not a food")
		if b.Almanac.One(told.Ref("nut/"+id)) != nil {
			t.Errorf("%s is among the nuts", id)
		}
	}
	holds(t, page(t, at(application.Care, "horse")), "Sapindaceae", "Fagaceae")
	lacks(t, page(t, at(application.Care, "horse")), "Spanish chestnut")
}

// FR-073: mould is told without a figure for a reader's own nuts.
func TestTheMould(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Care, "mould")), "one mould of many")
}

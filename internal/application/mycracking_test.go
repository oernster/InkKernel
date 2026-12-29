package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"

	"inkkernel/internal/application"
	"inkkernel/testkit"
)

// FR-091: 112 g of kernels out of 250 g are 44.8%; without one of the weights or with the two the wrong way round there
// is no share and the reason is told.
func TestACrackingHasItsShare(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("New cracking").Sees("A share needs both weights").Misses("How they came out")
	if !r.Offers("Edible share") || r.Offers("My shares") {
		t.Error("a cracking of nothing leads to shares there are not")
	}
	r.Tap("In the shell").Types("250").Sees("A share needs both weights").Tap("The kernels").Types("112").Sees("44.8%", "138 g")
	r.Tap("Cracked clean").Types("17").Sees("in pieces: not written down").Tap("Came out in pieces").Types("6").Sees("23 nuts", "17 clean", "6 in pieces")
	r.Tap("The kernels").Types("251").Sees("Kernels: no share", "the wrong way round", "17 clean")
	if e := m.Store.All[0]; e.Facts[application.InShell] != "250" || e.Facts[application.Kernels] != "251" {
		t.Errorf("the weights are kept as %v", e.Facts)
	}
	r.Tap("Came out in pieces").Types("9999").Misses("How they came out")
	r.Tap("Which nut", "Hazelnut", "Done").Tap("About the hazelnut").Sees("Hazelnut")
}

// FR-091: "Keep this" in the Laboratory keeps the two weights on its dials, not that of the shell; what gives no share is
// not offered to be kept.
func TestKeepThisMakesACracking(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, leaves.At(application.Laboratory, "share", "")).Tap("Keep this").Sees("40%", "250 g", "100 g").Misses("142 g")
	if e := m.Store.All[0]; len(e.Facts) != 2 || e.Facts[application.InShell] != "250" || e.Facts[application.Kernels] != "100" || r.At != mine(application.MyCracking, e.No, "") {
		t.Errorf("kept is %+v at %v", e, r.At)
	}
	r.At, r.Set = leaves.At(application.Laboratory, "share", ""), m.Rack().With(dials.Set{}, "share.kernels", 251)
	if r.Offers("Keep this") {
		t.Error("kernels that weigh more than their nuts can be kept")
	}
}

// FR-091: a mark for each cracking and each table, never a mean; what gives no share is counted under the chart.
func TestMySharesBesideTheTables(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MySharesView, 0, "")).Sees("yours 42%, 44.8%", "tables 43%, 45%, 45.3%", "yours 22.5%", "in no table here", "Not on the chart: 1 cracking", "5 nuts").Misses("43.4%")
	marks, rows := 0, 0
	for _, b := range r.Leaf().Wide[0].Blocks {
		drawn, is := b.(leaves.Draw)
		if !is || drawn.Weight == 0 {
			continue
		}
		for _, one := range drawn.What(leafkit.Room(1400, 700)) {
			switch one.(type) {
			case leaves.Tap:
				rows++
			case leaves.Disc, leaves.Poly:
				marks++
			}
		}
	}
	const nuts, crackings, printed, inks = 5, 7, 11, 2          // a mark is drawn with two inks
	if rows != nuts || marks-rows != inks*(crackings+printed) { // a row has its arrow as well
		t.Errorf("%d nuts can be tapped, %d marks", rows, marks-rows)
	}
	many := []record.Entry{}
	for i := range 6 {
		many = append(many, entry(i+1, application.MyCracking, application.OfNut, "Walnut", application.InShell, "100", application.Kernels, []string{"40", "41", "42", "43", "44", "45"}[i]))
	}
	of := reads(t, testkit.Wrote(many...), mine(application.MySharesView, 0, "")).Sees("yours 40% to 45%").Misses("Not on the chart")
	on(of, mine(application.MySharesView, 0, "")).Tap("New cracking")
	same := []record.Entry{many[0], many[0].Numbered(2)}
	reads(t, testkit.Wrote(same...), mine(application.MySharesView, 0, "")).Sees("yours 40% each")
	none := reads(t, testkit.Wrote(entry(1, application.MyCracking, application.OfNut, "Walnut")), mine(application.MySharesView, 0, "")).Sees("No share yet")
	if none.Offers("Side by side") {
		t.Error("one cracking is offered to be set beside others")
	}
}

// FR-092: every recipe of the reader's opens with the statement that nobody has read it for allergens and leads to no
// page of allergens; the one it was begun from stays as it is.
func TestARecipeOfOnesOwn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("A recipe").Sees("No recipe of yours yet").Tap("Copy one held here").Tap("Almond soup").Sees("Begun from Almond soup", "This recipe is your copy.")
	copied := m.Store.All[0]
	from := m.Almanac.Recipes.One(copied.Facts[diary.FromHeld])
	if from == nil || len(from.Amounts) != len(copied.Lines) {
		t.Fatalf("%+v is no copy", copied)
	}
	on(r, mine(application.CookedView, 0, "")).Sees("begun from Almond soup", "Nobody has read these for allergens").Tap("New recipe").Sees("Nothing in it yet", "This recipe is yours.")
	if r.Offers("What it costs") || r.Offers("Make more or less") {
		t.Error("what a recipe of nothing cannot do is offered")
	}
	r.Tap("Add an ingredient").Types("ALMONDS").Tap("Done").Sees("ALMONDS")
	on(r, mine(application.CookedView, 0, "")).Sees("your own from the start", "1 thing")
	all := testkit.Wrote(testkit.SomeWeeks()...)
	for _, no := range []int{biscuit, salad} {
		of := reads(t, all, mine(application.MyRecipe, no, "")).Leaf()
		if warn, is := of.Tall[0].(leaves.Warn); !is || !strings.HasPrefix(warn.Title, "Nobody has read") {
			t.Errorf("the recipe %d opens with %+v", no, of.Tall[0])
		}
		for label := range leafkit.Of(of).Ways {
			if strings.Contains(strings.ToLower(label), "allergen") {
				t.Errorf("the recipe %d has a way %q", no, label)
			}
		}
	}
}

// FR-092: a recipe of many ingredients has them on a page of their own; every page about it says that nobody has read
// it for allergens.
func TestALongRecipe(t *testing.T) {
	t.Parallel()
	long := entry(1, application.MyRecipe, diary.Pieces, "12")
	for _, name := range strings.Fields("Flour Butter Sugar Almonds Eggs Salt Lemon Honey Milk") {
		long.Lines = append(long.Lines, record.Ingredient{Name: name, Grams: "100", Price: "2"})
	}
	m := testkit.Wrote(long)
	r := reads(t, m, mine(application.MyRecipe, 1, "")).Sees("9 things", "900 g").Misses("Honey", "Not counted")
	r.Tap("What goes in").Sees("Honey", "Nobody has read it for allergens.")
	on(r, mine(application.MyRecipe, 1, "")).Tap("What it costs").Sees("The recipe", "1.80", "One of 12 pieces", "0.15", "Nobody has read it for allergens.")
	on(r, mine(application.MyRecipe, 1, "")).Tap("Make more or less", "2").Sees("200 g", "Nobody has read it for allergens.").Tap("Keep it as another recipe").Sees("1,800 g")
	if len(m.Store.All) != 2 || kept(t, m, 1).Lines[0].Grams != "100" {
		t.Errorf("the first recipe is %+v", kept(t, m, 1))
	}
}

// FR-089: only nuts that a food table held here has are offered; no look-alike is among them. Another may be written.
func TestWhichNutsAreOffered(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(entry(1, application.MyTasting))
	r := reads(t, m, mine(diary.ChoiceView, 1, application.OfNut))
	var names []string
	for _, b := range r.Leaf().Tall {
		if of, is := b.(leaves.Choices); is {
			for _, c := range of.Of {
				names = append(names, c.Label)
			}
		}
	}
	if !slices.IsSorted(names) || !slices.Contains(names, "Hazelnut") || len(slices.Compact(slices.Clone(names))) != len(names) {
		t.Errorf("offered are %v", names)
	}
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == "alike" && slices.Contains(names, one.Name) {
			t.Errorf("%s is offered", one.Name)
		}
	}
	r.Tap("Write another").Types("CANDLE NUT").Sees("CANDLE NUT")
	if r.Offers("About the cANDLE NUT") {
		t.Error("a nut of the reader's own has a page")
	}
}

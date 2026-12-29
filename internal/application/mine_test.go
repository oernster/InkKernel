package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkkernel/internal/application"
	"inkkernel/testkit"
)

// The entries of the pictures by their numbers.
const (
	halves  = 1
	cobs    = 2
	walnuts = 6
	hazels  = 7
	brazils = 13
	biscuit = 15
	salad   = 16
)

// mine is a page of My nuts.
func mine(view string, no int, with string) leaves.Link {
	id := ""
	if no > 0 {
		id = strconv.Itoa(no)
	}
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
}

// ofSort is a page of My nuts about a sort of entries.
func ofSort(view, sort, with string) leaves.Link {
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: sort, With: with}}
}

// reads is a reader on a page.
func reads(t *testing.T, m *testkit.Mine, at leaves.Link) *leafkit.Reader {
	t.Helper()
	return &leafkit.Reader{TB: t, Book: m, At: at}
}

// on takes a reader to a page.
func on(r *leafkit.Reader, to leaves.Link) *leafkit.Reader {
	r.At = to
	return r
}

// kept is an entry as the store has it.
func kept(t *testing.T, m *testkit.Mine, no int) record.Entry {
	t.Helper()
	i := slices.IndexFunc(m.Store.All, func(e record.Entry) bool { return e.No == no })
	if i < 0 {
		t.Fatalf("there is no entry %d", no)
	}
	return m.Store.All[i]
}

// entry is one of a sort with facts, given as pairs.
func entry(no int, sort string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// nowhere fails where a page is there that should not be.
func nowhere(t *testing.T, m *testkit.Mine, to ...leaves.Link) {
	t.Helper()
	for _, at := range to {
		if of, has := m.Leaf(at, nil); has {
			t.Errorf("%v: there is %q", at, of.Title)
		}
	}
}

// FR-089 to FR-096: whatever the pages over the entries of the pictures lead to is there and each of their drawings
// can be drawn.
func TestEveryPageOfMineLeadsSomewhere(t *testing.T) {
	const least = 100
	leafkit.Walk{Book: testkit.Wrote(testkit.SomeWeeks()...), Least: least}.Everywhere(t)
}

// FR-089: My nuts opens on what can be written while nothing is; then on the latest of each sort. It names only ways
// that lead somewhere.
func TestThePageMyNutsOpensOn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Sees("Nothing written down yet").Tap("A tasting")
	if len(m.Store.All) != 0 {
		t.Error("an entry with nothing in it is kept")
	}
	r.Rates(3)
	on(r, mine("", 0, "")).Sees("Tastings", "Crackings | None yet.", "copy one or begin one").Misses("My shares", "Side by side", "All crackings")
	r.Tap("New cracking", "Which nut", "Walnut", "Done")
	on(r, mine("", 0, "")).Sees("no share: it needs two weights that agree").Misses("My shares", "Side by side")
	r = reads(t, testkit.Wrote(testkit.SomeWeeks()...), mine("", 0, "")).Sees("the latest 4 of 5", "the latest 3 of 8", "112 g of kernels out of 250 g", "44.8%", "4 of your own")
	r.Tap("My shares").Sees("Each mark is one lot of nuts, never a mean.")
	reads(t, testkit.Wrote(entry(1, application.MyRecipe)), mine("", 0, "")).Sees("Tastings | None yet.", "1 of your own")
	two := testkit.Wrote(entry(1, application.MyCracking), entry(2, application.MyCracking))
	reads(t, two, mine("", 0, "")).Tap("Side by side").Sees("0 chosen").Misses("Crackings")
	if !m.Penned(application.Mine) || m.Penned(application.Nuts) {
		t.Error("the pen writes elsewhere than in My nuts")
	}
}

// FR-095: what was written before and cannot be read is said to be so.
func TestWhatCouldNotBeRead(t *testing.T) {
	t.Parallel()
	lost := testkit.Opened(&ledger.Store{ReadErr: ledger.ErrFull, Err: ledger.ErrFull})
	r := reads(t, lost, mine("", 0, "")).Tap("A tasting", "What it is").Types("COBS").Tap("Go back to it")
	on(r, mine("", 0, "")).Sees(diary.NotRead, "COBS")
}

// FR-090: a tasting keeps what is written about it by pen or by keys. It is there after a restart.
func TestATastingIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("New tasting").Sees("No taste words chosen yet.")
	if r.Offers("Side by side") || r.Offers("Delete") || r.Offers("About the pecan") {
		t.Error("what an empty tasting cannot do is offered")
	}
	r.Tap("What it is").Types("HALVES").Tap("Which nut", "Pecan", "Done", "How it came", "roasted", "Done").Rates(4).Writes("Taste", ledger.Stroke(20, 20))
	r.Sees("HALVES", "Pecan", "roasted")
	again := reads(t, testkit.Wrote(m.Store.All...), r.At).Sees("HALVES")
	if e := again.Leaf(); len(e.Pens()) != 5 {
		t.Errorf("there are %d boxes", len(e.Pens()))
	}
	r.Tap("About the pecan").Sees("Pecan")
	if of := m.Store.All[0]; of.Rating != 4 || of.Words[application.Taste].Empty() || of.Facts[application.Form] != "roasted" {
		t.Errorf("kept is %+v", of)
	}
}

// FR-090: the latest first or the best; a list with one entry is neither sorted nor set beside others.
func TestTheListsOfEntries(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	first := func(r *leafkit.Reader) string {
		for _, a := range leafkit.Of(r.Leaf()).Acts {
			if a.Link.View == application.MyTasting {
				return a.Link.ID
			}
		}
		return ""
	}
	best := entry(30, application.MyTasting).Rated(5)
	best.Day = best.Day.AddDays(-90)
	r := reads(t, testkit.Wrote(append(testkit.SomeWeeks()[1:], best)...), ofSort(application.EachView, application.MyTasting, "")).Sees("5, latest first")
	if first(r) != "2" {
		t.Errorf("by day %s is the first", first(r))
	}
	if r.Tap("Sort by rating").Sees("best first"); first(r) != "30" {
		t.Errorf("by rating %s is the first", first(r))
	}
	r.Tap("Sort by day").Sees("latest first")
	if on(reads(t, m, r.At), ofSort(application.EachView, application.MyCracking, "")).Offers("Sort by rating") {
		t.Error("crackings have no rating to be sorted by")
	}
	one := reads(t, testkit.Wrote(entry(1, application.MyTasting).Rated(1)), ofSort(application.EachView, application.MyTasting, ""))
	if one.Offers("Sort by rating") || one.Offers("Side by side") {
		t.Error("one tasting is offered to be sorted or set beside others")
	}
	on(one, ofSort(application.EachView, application.MyCracking, "")).Sees("Nothing written down yet")
	nowhere(t, m, ofSort(application.EachView, application.MyRecipe, ""), ofSort(application.EachView, "none", ""))
}

// FR-090: taste words are chosen with a tap and taken back with another; the pen's words from after the page was drawn
// stay.
func TestTasteWords(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyTasting, halves, "")).Sees("Tasted of milk, butter, skin and crisp.").Tap("Choose taste words").Sees("no standard", "Sweet 2")
	page := leafkit.Of(r.Leaf())
	m.Put("1/"+application.Crunch, ledger.Stroke(5, 5))
	page.Ways["hay"].Do()
	e := kept(t, m, halves)
	if !slices.Contains(e.Marks, "hay") || len(e.Words[application.Crunch].Strokes) != len(ledger.Stroke(5, 5).Strokes) {
		t.Errorf("kept is %v with %d strokes", e.Marks, len(e.Words[application.Crunch].Strokes))
	}
	if r.Tap("hay", "Clear them all"); len(kept(t, m, halves).Marks) != 0 || r.Offers("Clear them all") {
		t.Errorf("after Clear them all there are %v", kept(t, m, halves).Marks)
	}
	r.Tap("Done").Sees("No taste words chosen yet.")
	nowhere(t, m, mine(application.WordsView, walnuts, ""), mine(application.WordsView, 99, ""))
}

// FR-093: entries side by side; what one lacks is said to be missing and is never filled in.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(append(testkit.SomeWeeks(), entry(30, application.MyCracking))...)
	r := reads(t, m, mine(application.MyTasting, halves, "")).Tap("Side by side").Sees("1 chosen")
	on(r, ofSort(diary.PickView, application.MyTasting, "1,2")).Tap("Put them side by side").Sees("toast, butter", "milk, butter, skin, crisp").Tap("Choose others").Sees("2 chosen")
	r.Tap("Crackings").Sees("0 chosen").Tap("Tastings")
	on(r, mine(application.MyCracking, walnuts, "")).Tap("Side by side").Sees("1 chosen")
	on(r, ofSort(application.SideView, application.MyCracking, "6,13,30")).Sees("44.8%", "no share: its weights give none", "a cracking", "shell, skin, dust and loss together")
	nowhere(t, m, ofSort(application.SideView, application.MyTasting, ""), ofSort(application.SideView, application.MyRecipe, "15,16"), ofSort(diary.PickView, application.MyRecipe, ""))
}

// FR-094, FR-095: a copy holds every entry; one brought in twice adds nothing. An entry that is not as the one here
// comes in beside it and says where it is from.
func TestACopyOutAndIn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine("", 0, "")).Tap("A copy").Sees("The pages under Notes are not part of a copy.").Tap("Write a copy")
	day := testkit.Today.Format(diary.DayFolder)
	if of := m.Copies.Kept[day]; len(of) != len(testkit.SomeWeeks()) || len(m.Copies.Tables) != 3 {
		t.Fatalf("the copy has %d entries and %d tables", len(of), len(m.Copies.Tables))
	}
	on(r, mine(diary.CopyView, 0, "")).Tap("Bring a copy in").Sees("Nothing in it is new: all of it is here.")
	on(r, mine(application.MyTasting, halves, "")).Rates(2)
	on(r, mine(diary.CopyView, 0, "")).Tap("Bring a copy in").Sees("here with other words").Tap("Add the new ones")
	if len(m.Store.All) != len(testkit.SomeWeeks())+1 {
		t.Errorf("there are %d entries", len(m.Store.All))
	}
	on(r, ofSort(application.EachView, application.MyTasting, "")).Sees("27 December 2026, from the copy", "6, latest first")
	of := entry(1, application.MyCracking, application.OfNut, "Walnut", application.InShell, "100")
	one := testkit.Wrote(of)
	one.Copies.Kept = map[string][]record.Entry{day: {of.With(application.Kernels, "44")}} // known by its nut alone
	on(reads(t, one, mine("", 0, "")), mine(diary.CopyView, 0, "")).Tap("Bring a copy in").Sees("One cracking is here with other words, 'Walnut'").Tap("Add the new ones").Sees("Walnut, from the copy")
}

// FR-096: an entry goes only after a yes; all else stays.
func TestDeletingACracking(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	var gone []string
	m.Unwrites(func(key string) error { gone = append(gone, key); return nil })
	r := reads(t, m, mine(application.MyCracking, walnuts, "")).Tap("Delete").Sees("It cannot be brought back unless it is in a copy.").Tap("No, keep it")
	kept(t, m, walnuts)
	r.Tap("Delete", "Yes, delete it")
	if len(m.Store.All) != len(testkit.SomeWeeks())-1 || !slices.Equal(gone, []string{"mine-6"}) {
		t.Errorf("%d entries are left and the notes %v went", len(m.Store.All), gone)
	}
	if m.Keep() {
		t.Error("nothing was there to keep, yet it says something")
	}
}

// FR-019: what an entry of another sort or none at all would lead to is no page.
func TestNoSuchPageOfMine(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	nowhere(t, m, mine(application.MyTasting, 99, ""), mine(application.MyTasting, walnuts, ""), mine(application.MyRecipe, cobs, ""), mine("none", hazels, ""))
}

// NFR-HONEST-001: no page of the reader's own says that a person read its allergens, that it is free of any or that a
// nut is safe.
func TestNoPromiseInMyNuts(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	pages := []leaves.Link{mine("", 0, ""), mine(application.CookedView, 0, ""), mine(diary.CostView, salad, ""), mine(diary.HeldView, 0, ""), mine(diary.ChoiceView, halves, application.OfNut)}
	for _, e := range m.Store.All {
		pages = append(pages, mine(e.Sort, e.No, ""))
	}
	for _, at := range pages {
		said := strings.ToLower(leafkit.Of(reads(t, m, at).Leaf()).Says())
		for _, never := range []string{"read by a person", "free of", "is safe", "are safe", "healthy"} {
			if strings.Contains(said, never) {
				t.Errorf("%v says %q", at, never)
			}
		}
	}
}

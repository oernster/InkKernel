package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"

	"inkkernel/internal/application"
	"inkkernel/testkit"
)

func at(s leaves.Subject, view string) leaves.Link { return leaves.At(s, view, "") }

func to(dial string, at int) leaves.Preset { return leaves.Preset{Dial: dial, To: at} }

// page is one of the app's own with some dials put.
func page(t *testing.T, at leaves.Link, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	b := testkit.Book()
	set := dials.Set{}
	for _, p := range puts {
		set = b.Settled(b.Rack().With(set, p.Dial, p.To), p.Dial)
	}
	of, has := b.Leaf(at, set)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// see is the page that a name in the data leads to.
func see(t *testing.T, ref string) leafkit.Page {
	t.Helper()
	return page(t, leads(ref))
}

func leads(ref string) leaves.Link { return testkit.Book().Leads(told.Ref(ref)) }

// holds says which of some words a page has not.
func holds(t *testing.T, p leafkit.Page, want ...string) {
	t.Helper()
	said := p.Says()
	for _, w := range want {
		if !strings.Contains(said, w) {
			t.Errorf("%q is not in: %.900s", w, said)
		}
	}
}

func lacks(t *testing.T, p leafkit.Page, never ...string) {
	t.Helper()
	for _, w := range never {
		if strings.Contains(strings.ToLower(p.Says()), strings.ToLower(w)) {
			t.Errorf("%q is on the page: %.900s", w, p.Says())
		}
	}
}

// goes says which of some things a page has no way to.
func goes(t *testing.T, p leafkit.Page, to ...string) {
	t.Helper()
	for _, ref := range to {
		link := leads(ref)
		if link.Subject == 0 || !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Goes && a.Link == link }) {
			t.Errorf("no way to %s from: %.300s", ref, p.Says())
		}
	}
}

// ids are the IDs of the things of a sort.
func ids(sort string) (out []string) {
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == sort {
			out = append(out, one.ID)
		}
	}
	return out
}

// every is each page of a list.
func every(t *testing.T, at leaves.Link, puts ...leaves.Preset) (out []leafkit.Page) {
	t.Helper()
	b := testkit.Book()
	set := dials.Set{}
	for _, p := range puts {
		set = b.Settled(b.Rack().With(set, p.Dial, p.To), p.Dial)
	}
	for {
		of, has := b.Leaf(at, set)
		if !has {
			t.Fatalf("there is no page at %v", at)
		}
		out = append(out, leafkit.Of(of))
		if of.Listing.Tall == 0 || at.From+of.Listing.Tall >= of.Listing.Rows {
			return out
		}
		at.From += of.Listing.Tall
	}
}

const leastPages = 1000

// FR-005, FR-015, FR-020, FR-081: every page that a tap leads to is there and is told by somebody, each dial of it at
// its least and its most as well.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: testkit.Book(), Least: leastPages}.Everywhere(t)
}

// FR-001, FR-018, FR-019: thirteen subjects under the nut of the day, which is another one every day until each has
// come once.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	front := b.Front()
	if len(front.Tiles) != 13 || len(b.Subjects()) != 13 {
		t.Errorf("%d tiles", len(front.Tiles))
	}
	for i, tile := range front.Tiles {
		if tile.Name != b.Subjects()[i] || tile.Count == "" || tile.Draw == nil {
			t.Errorf("the tile %d is %q, %q", i, tile.Name, tile.Count)
		}
	}
	holds(t, leafkit.Of(front), "10 classes of shell", "103 kinds", "64 places", "116 recipes", "510 foods", "88 moments", "8 tools", "yours to write")
	if again := b.Front(); again.Name != front.Name {
		t.Errorf("one day has %q and %q", front.Name, again.Name)
	}
	days, seen := testkit.Fronts(), map[leaves.Link]bool{}
	for i, f := range days {
		if f.Picture.Key == "" || seen[f.Link] || f.Link.View != "nut" {
			t.Errorf("after %d days %s comes again, is no nut or has no photograph", i, f.Name)
		}
		seen[f.Link] = true
	}
	if len(days) == 0 || !seen[front.Link] {
		t.Errorf("%d days without %s", len(days), front.Name)
	}
}

// found are the names of what Find finds by some letters: those of which a word starts with them, with what is under
// each.
func found(letters string) map[string]string {
	b, out := testkit.Book(), map[string]string{}
	for i := range b.Subjects() {
		for _, e := range b.Entries(leaves.Subject(i + 1)) {
			words := strings.Fields(strings.ToLower(strings.Join(append(slices.Clone(e.Also), e.Name, e.Under), " ")))
			if slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, letters) }) {
				out[e.Name] = e.Under
			}
		}
	}
	return out
}

// FR-014: Find finds by other names and by Kew's; a look-alike says that it is no food; everything with a page is found.
func TestFind(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for letters, want := range map[string][]string{
		"chestnut": {"Sweet chestnut", "American chestnut", "Chinese chestnut", "Japanese chestnut", "Horse chestnut", "Japanese horse chestnut", "Moreton Bay chestnut"},
		"dulcis":   {"Almond"}, "groundnut": {"Peanut"}, "aesculus": {"Horse chestnut"},
	} {
		got := found(letters)
		for _, w := range want {
			if _, has := got[w]; !has {
				t.Errorf("%q does not find %s: %v", letters, w, got)
			}
		}
	}
	if got := found("zzz"); len(got) > 0 {
		t.Errorf("zzz finds %v", got)
	}
	for _, id := range ids("alike") {
		for _, e := range b.Entries(application.Care) {
			if e.Link == leads("alike/"+id) && !strings.HasPrefix(e.Under, "NOT FOOD") {
				t.Errorf("%s is found as %q", id, e.Under)
			}
		}
	}
	n := 0
	for i := range b.Subjects() {
		n += len(b.Entries(leaves.Subject(i + 1)))
	}
	a := testkit.Held().Almanac
	if least := len(a.Things) - len(ids("topic")) + len(a.Recipes.All()) + len(a.Moments.All()) + len(a.People.All()); n < least {
		t.Errorf("%d entries, not %d", n, least)
	}
}

// FR-012, FR-016: a page about one thing has its article and its notes; a list has neither.
func TestArticlesAndNotes(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	one, _ := b.Leaf(leads("nut/almond"), nil)
	if one.Article == "" || one.Matter.Key == "" {
		t.Errorf("a nut has the article %q and the notes %v", one.Article, one.Matter)
	}
	list, _ := b.Leaf(at(application.Nuts, ""), nil)
	if list.Article != "" || list.Matter.Key != "" || b.NotFor() == "" {
		t.Errorf("a list has the article %q and the notes %v", list.Article, list.Matter)
	}
	if _, has := see(t, "protected/antep-fistik-ezmesi-eu").Ways["Read about it"]; has {
		t.Error("a page without an article offers one")
	}
}

// FR-019: what there is not has no page, whatever is asked for.
func TestNoSuchPage(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for i, views := range [][]string{
		{"none", "class", "part"}, {"none", "nut", "order", "figures", "choose"}, {"none", "cracker"}, {"none", "molecule", "study", "about", "table"}, {"none", "step", "product", "left", "tool", "fault"},
		{"none", "place", "protected", "custom"}, {"none", "page"}, {"none", "recipe", "recipes", "of", "read", "rest"}, {"none", "food", "foods", "pick"}, {"none", "alike", "named"},
		{"none", "moment", "person"}, {"none"},
	} {
		for _, view := range views {
			if _, has := b.Leaf(leaves.At(leaves.Subject(i+1), view, "none"), nil); has {
				t.Errorf("%s has a %s called none", b.Subjects()[i], view)
			}
		}
	}
	for _, link := range []leaves.Link{leaves.At(application.Kitchen, "recipes", "group-99"), leaves.At(application.Inside, "foods", "99"), leaves.At(application.Nuts, "figures", "yeheb"), leaves.At(application.Care, "named", "yeheb"), {}} {
		if _, has := b.Leaf(link, nil); has {
			t.Errorf("there is a page at %v", link)
		}
	}
	if to := b.Leads("page/none"); to.Subject != 0 {
		t.Errorf("a page there is not leads to %v", to)
	}
}

// FR-011, FR-003: every sentence says whose it is; so does every photograph.
func TestEverySentenceHasItsSource(t *testing.T) {
	t.Parallel()
	a := testkit.Held().Almanac
	for _, one := range a.Things {
		for _, w := range one.Words {
			if w.From.Name == "" || w.From.Address == "" || w.From.Licence == "" {
				t.Errorf("%s/%s: %+v", one.Sort, one.ID, w.From)
			}
		}
	}
	for _, m := range a.Moments.All() {
		for _, w := range m.Words {
			if w.From.Address == "" || w.From.Licence == "" {
				t.Errorf("%s/%s: %+v", almanac.MomentSort, m.ID, w.From)
			}
		}
	}
	for _, p := range a.Gallery.All() {
		if p.Picture.Maker == "" || p.Picture.Licence == "" || p.Picture.Address == "" || p.Shows == "" {
			t.Errorf("%s: %+v", p.ID, p.Picture)
		}
	}
}

// drawnWith is the page of a book over what is built in with something changed, for what the data has no case of.
func drawnWith(t *testing.T, change func(*application.Held), at leaves.Link) leafkit.Page {
	t.Helper()
	h := testkit.Fresh()
	change(&h)
	of, has := testkit.Over(h).Leaf(at, nil)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// NFR-COUNT-001, FR-088: a nut more in the data changes the numbers by itself.
func TestCountsComeFromTheData(t *testing.T) {
	t.Parallel()
	h := testkit.Fresh()
	was := h.Almanac
	things := append(was.Things, almanac.Thing{ID: "new-nut", Sort: "nut", Name: "New nut", Under: "Nux nova", Group: "nut"})
	more := almanac.Held{
		Things: things, Moments: was.Moments.All(), Recipes: was.Recipes.All()[1:], Warnings: was.Warnings.All(), Foods: was.Foods.All(), Photographs: was.Gallery.All(),
	}
	h.Almanac = almanac.New(more)
	holds(t, leafkit.Of(testkit.Over(h).Front()), "104 kinds", "115 recipes", "88 moments")
}

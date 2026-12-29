package application_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkkernel/internal/application"
	"inkkernel/testkit"
)

// FR-044, FR-046: what a mill does and what comes of it; the shell of the cashew with its caution.
func TestTheMaking(t *testing.T) {
	t.Parallel()
	for sort, many := range map[string]int{"step": 10, "product": 17, "byproduct": 4, "tool": 9, "fault": 8} {
		if got := len(ids(sort)); got != many {
			t.Errorf("%d of the sort %s", got, sort)
		}
		for _, id := range ids(sort) {
			see(t, sort+"/"+id)
		}
	}
	holds(t, page(t, at(application.Making, "mill")), "The cells and the gap are drawn to explain.")
	holds(t, page(t, at(application.Making, "marzipan")), "almond")
}

// FR-048: 63 of the 64 places stand on the map; the one with no position says so and has no dot.
func TestTheMap(t *testing.T) {
	t.Parallel()
	if dots, places := len(testkit.Held().Dots), len(ids("place")); dots != 63 || places != 64 {
		t.Errorf("%d of %d places have a dot", dots, places)
	}
	p := page(t, at(application.World, ""))
	holds(t, p, "Dots, not regions")
	keyed, seen := 0, map[string]bool{}
	for _, w := range p.Words {
		m := regexp.MustCompile(`^[A-Za-z, ]+: (\d+)$`).FindStringSubmatch(w)
		if m != nil && !seen[w] {
			n, _ := strconv.Atoi(m[1])
			keyed, seen[w] = keyed+n, true
		}
	}
	if keyed != 63 {
		t.Errorf("the key of the map counts %d: %v", keyed, seen)
	}
}

// FR-049: every crop in every year; a figure FAO has not is told as not known.
func TestTheHarvests(t *testing.T) {
	t.Parallel()
	rack := testkit.Book().Rack()
	for c := rack["world.crop"].Least; c <= rack["world.crop"].Most; c++ {
		d := rack["world.year"]
		for _, y := range []int{d.Least, (d.Least + d.Most) / 2, d.Most} {
			holds(t, page(t, at(application.World, "harvest"), to("world.crop", c), to("world.year", y)), "tonnes", "FAO")
		}
	}
	holds(t, page(t, at(application.World, "harvest")), "717,000", "official figure", "estimated")
}

// FR-050: what is asked for is never told as protected; the registers of the Union and of the United Kingdom stand apart.
func TestTheProtectedNames(t *testing.T) {
	t.Parallel()
	many := map[string]int{}
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == "protected" {
			many[one.Also[0]]++
			p := see(t, "protected/"+one.ID)
			if one.Also[2] != "registered" {
				holds(t, p, "Kind asked for", "not yet: only a registered name is")
			}
		}
	}
	if fmt.Sprint(len(many)) != "2" || len(ids("protected")) != 103 {
		t.Errorf("the registers hold %v", many)
	}
	holds(t, page(t, at(application.World, "protected-names")), "European Union: 61", "registered: 55", "42 names here, all registered", "Only a registered name is protected.")
	for _, id := range []string{"nut", "land", "state"} {
		if _, has := testkit.Book().Leaf(leaves.At(application.World, "protected-names", id), nil); !has {
			t.Errorf("no list by %s", id)
		}
	}
	if _, has := testkit.Book().Leaf(leaves.At(application.World, "protected-names", "nut-none"), nil); has {
		t.Error("there is a list of the names of no nut")
	}
}

// FR-051, FR-052: the customs with their lands; the bunya's three facts are on one page in both layouts.
func TestTheCustoms(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.World, "customs")), "51")
	of, _ := testkit.Book().Leaf(at(application.World, "bunya"), nil)
	for name, blocks := range map[string][]leaves.Block{"landscape": append(of.Wide[0].Blocks, of.Wide[1].Blocks...), "portrait": of.Tall} {
		said := fmt.Sprint(blocks)
		for _, w := range []string{"1842", "1860", "driven out"} {
			if !strings.Contains(said, w) {
				t.Errorf("%q is not on the page in %s", w, name)
			}
		}
	}
	holds(t, see(t, "custom/paan"), "Areca nut causes cancer. This is history, never a use.")
}

// FR-054 to FR-056: growing, its flowers and its beasts.
func TestTheOrchard(t *testing.T) {
	t.Parallel()
	if got := len(ids("orchard")); got != 23 {
		t.Errorf("%d pages on growing", got)
	}
	for _, id := range ids("orchard") {
		see(t, "orchard/"+id)
	}
	holds(t, page(t, at(application.Orchard, "flowers")), "wind")
	holds(t, page(t, at(application.Orchard, "beasts")), "weevil")
}

// FR-076 to FR-080: 88 moments, 23 of them argued over, in three regions of the map; whoever did it has a page.
func TestTheHistory(t *testing.T) {
	t.Parallel()
	a := testkit.Held().Almanac
	argued := 0
	for _, m := range a.Moments.All() {
		p := see(t, "moment/"+m.ID)
		if m.Contested != "" {
			argued++
			holds(t, p, m.Contested)
		}
	}
	if argued != 23 {
		t.Errorf("%d moments are argued over", argued)
	}
	holds(t, page(t, at(application.History, "disputes")), "23 of the 88 moments")
	holds(t, see(t, "moment/bunya-protection-repealed"), "1860")
	holds(t, page(t, at(application.History, "butter")), "Edson", "Kellogg")
	for _, p := range a.People.All() {
		see(t, "person/"+p.ID)
	}
	holds(t, see(t, "person/kellogg"), "eugenics")
	holds(t, see(t, "person/jacky"), "settlers")
}

// The search is headed with the app's own name and a moment with the moment's (FR-074).
func TestWhatPagesAreCalled(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	if title := b.FindTitle(); !strings.Contains(title, application.Name) {
		t.Errorf("the search is headed %q", title)
	}
	for _, m := range b.Almanac.Moments.All() {
		if of, has := b.Leaf(leaves.At(application.History, compendium.MomentView, m.ID), nil); !has || of.Title != m.Name {
			t.Errorf("%s is headed %q", m.ID, of.Title)
		}
	}
}

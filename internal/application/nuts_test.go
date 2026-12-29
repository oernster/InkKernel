package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"inkkernel/internal/application"
	"inkkernel/testkit"
)

// FR-022, FR-024, FR-025: the classes hold every nut once; the quarrel over the walnut is told, not settled.
func TestTheClasses(t *testing.T) {
	t.Parallel()
	sum := map[string]int{}
	for _, n := range testkit.Held().Almanac.Of("nut").Where(func(*almanac.Thing) bool { return true }) {
		sum[n.Group]++
	}
	all := 0
	for _, id := range ids("kind") {
		if sum[id] == 0 {
			t.Errorf("no nut is of the class %s", id)
		}
		all += sum[id]
	}
	if all != 103 || len(ids("kind")) != 10 {
		t.Errorf("%d nuts in %d classes", all, len(ids("kind")))
	}
	p := page(t, at(application.IsNut, ""))
	holds(t, p, "yes: a true nut", "argued over", "no: inside a stone", "no: a seed of a pod", "103")
	goes(t, p, "nut/hazelnut", "nut/persian-walnut", "nut/peanut")
	holds(t, page(t, at(application.IsNut, "quarrel")), "Nut or drupe?")
	for _, id := range ids("kind") {
		p := page(t, leaves.At(application.IsNut, "class", id))
		if len(p.Says()) == 0 {
			t.Errorf("the class %s says nothing", id)
		}
	}
}

// FR-026: the nuts stand in every order and by every class; a figure not held is never one of nought.
func TestTheNuts(t *testing.T) {
	t.Parallel()
	rack := testkit.Book().Rack()
	for sort := rack["nuts.sort"].Least; sort <= rack["nuts.sort"].Most; sort++ {
		for show := rack["nuts.show"].Least; show <= rack["nuts.show"].Most; show++ {
			if pages := every(t, at(application.Nuts, ""), to("nuts.sort", sort), to("nuts.show", show)); len(pages) == 0 {
				t.Errorf("no page in the order %d of the class %d", sort, show)
			}
		}
	}
}

// FR-027: a page of a nut has its class, Kew's name, its family, its home and its figures.
func TestOneNut(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "nut/almond"), "Prunus amygdalus", "Prunus dulcis", "Amygdalus communis", "none wild: a cultigen", "Rosaceae", "kernel of a stone")
	lacks(t, see(t, "alike/horse-chestnut"), "Spanish chestnut")
	for _, id := range ids("nut") {
		if p := see(t, "nut/"+id); !strings.Contains(p.Says(), "Name at Kew") || !strings.Contains(p.Says(), "Class") {
			t.Errorf("%s has no name at Kew or no class", id)
		}
	}
}

// FR-028, FR-029: the names stand under Kew's; two nuts stand side by side.
func TestNamesAndSides(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Nuts, "names")), "Prunus amygdalus", "Prunus dulcis", "POISONOUS", "Horse chestnut")
	p := page(t, at(application.Nuts, "compare"))
	holds(t, p, "378", "431")
	rack := testkit.Book().Rack()
	for i := rack["nuts.left"].Least; i <= rack["nuts.left"].Most; i++ {
		page(t, at(application.Nuts, "compare"), to("nuts.left", i), to("nuts.right", rack["nuts.right"].Most-i))
	}
}

// FR-030, FR-074: whatever has a caution in the data has a red frame on its page: with those words, else with an authority's.
func TestEveryDangerIsTold(t *testing.T) {
	t.Parallel()
	for _, one := range testkit.Held().Almanac.Things {
		to := leads(one.Sort + "/" + one.ID)
		if to.Subject == 0 {
			continue
		}
		of, _ := testkit.Book().Leaf(to, nil)
		framed := slices.ContainsFunc(of.Tall, func(b leaves.Block) bool { _, is := b.(leaves.Warn); return is })
		for _, aside := range one.Asides {
			if strings.HasPrefix(aside.Label, "Caution") && !framed {
				t.Errorf("%s/%s does not warn", one.Sort, one.ID)
			}
		}
	}
	holds(t, see(t, "nut/apricot-kernel"), "Food Standards Agency", "cyanide")
	holds(t, see(t, "nut/cashew"), "Centers for Disease Control")
	holds(t, see(t, "alike/horse-chestnut"), "not a food")
}

// FR-032 to FR-036: six forces of one laboratory; what is not known is said so; a slip of the paper is left out.
func TestCracking(t *testing.T) {
	t.Parallel()
	for _, puts := range [][]leaves.Preset{nil, {to("force.sort", 1)}} {
		p := page(t, at(application.Cracking, "force"), puts...)
		holds(t, p, "76", "323", "378", "431", "895", "2,364", "not known", "standard deviation", "Force alone does not tell how strong a shell is.")
		lacks(t, p, "72 N")
	}
	holds(t, page(t, at(application.Cracking, "wall")), "Seven layers in 2.3 mm", "1,270", "170")
	holds(t, page(t, at(application.Cracking, "puzzle")), "12 ± 5", "37 ± 11", "drawn to explain")
	holds(t, page(t, at(application.Cracking, "shaken")), "After 70 shakes", "After 150 shakes")
	for i, c := range testkit.Held().Sets.Cracked {
		if i > 0 && c.Force < testkit.Held().Sets.Cracked[i-1].Force {
			t.Errorf("%s stands after a harder nut", c.Name)
		}
	}
}

// FR-037 to FR-043: the figures of the studies, each page with the study it is from.
func TestTheScience(t *testing.T) {
	t.Parallel()
	for view, want := range map[string][]string{
		"dry": {"91.6", "nothing was measured between them", "24 hours was the best of seven"}, "water": {"1.46%", "3.6%", "The drier kernel has the freer water."}, "tails": {"65.2", "two bends or more: polyunsaturated"},
		"oilcell": {"oil"}, "rancid": {"Rancid is not mouldy: mould has a page of its own."}, "roast": {"8.47%", "Drawn to explain"}, "oiltop": {"oil"}, "selenium": {"Selenium in 26 Brazil nuts", "78.7 mg/kg", "It says nothing of what is good to eat."},
	} {
		holds(t, page(t, at(application.Science, view)), want...)
	}
	lacks(t, page(t, at(application.Science, "rancid")), "aflatoxin")
	lacks(t, page(t, at(application.Making, "mill")), "emulsion")
	holds(t, page(t, at(application.Science, "tails"), to("tails.sort", 1)), "Walnut")
	for _, one := range ids("molecule") {
		see(t, "molecule/"+one)
	}
}

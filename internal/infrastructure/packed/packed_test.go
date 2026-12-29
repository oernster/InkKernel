package packed

import (
	"errors"
	"os"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/compendium"
)

// What is built in reads and holds together, as many of each as the research has; every photograph is there in
// both sizes and every source of a figure has its terms.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	a := h.Almanac
	sorts := map[string]int{}
	for _, one := range a.Things {
		sorts[one.Sort]++
	}
	for what, want := range map[string]int{
		"nut": 103, "alike": 10, "kind": 10, "part": 27, "cracker": 15, "step": 10, "product": 17, "byproduct": 4, "tool": 9, "fault": 8,
		"place": 64, "protected": 103, "custom": 51, "orchard": 23, "topic": 28, "study": 32, "molecule": 27,
	} {
		if sorts[what] != want {
			t.Errorf("%d of the sort %s, not %d", sorts[what], what, want)
		}
	}
	for what, c := range map[string]struct{ got, want int }{
		"moments": {len(a.Moments.All()), 88}, "people": {len(a.People.All()), 24}, "recipes": {len(a.Recipes.All()), 116}, "photographs": {len(a.Gallery.All()), 212},
		"foods": {len(h.Larder.Eaten), 510}, "places on the map": {len(h.Dots), 63}, "crops": {len(h.Crops), 18}, "molecules": {len(h.Molecules), 27}, "readings": {len(h.Readings), 116},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	for _, p := range a.Gallery.All() {
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
	for _, s := range Figures(h) {
		if s.Name == "" || s.Address == "" || s.Licence == "" {
			t.Errorf("a source of a figure is %+v", s)
		}
	}
}

// FR-060: every recipe is on the settled list of two readings, every allergen of it there is told; one that a
// reading was sure of is never softened. Every one told has a line or a reason.
func TestEveryAllergenOfTheSettledListIsTold(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var settled map[string]map[string]bool
	if err := compendium.File(os.DirFS("testdata"), "settled.json", &settled); err != nil {
		t.Fatal(err)
	}
	for _, r := range h.Readings {
		want, has := settled[r.ID]
		if !has {
			t.Errorf("%s is not on the settled list", r.ID)
		}
		told := map[string]bool{}
		for _, one := range r.Told {
			told[one.Allergen] = one.Holds
			lines := 0
			for _, l := range r.Lines {
				if l.Allergen == one.Allergen {
					lines++
				}
			}
			if lines == 0 && len(one.Why) == 0 && one.What == "" {
				t.Errorf("%s: %s is told with no line and no reason", r.ID, one.Allergen)
			}
			if !one.Holds && len(one.Why) == 0 {
				t.Errorf("%s: why it may hold %s is not said", r.ID, one.Allergen)
			}
		}
		for allergen, holds := range want {
			if says, has := told[allergen]; !has || holds && !says {
				t.Errorf("%s: %s is told %t as %t, not as %t", r.ID, allergen, has, says, holds)
			}
		}
	}
	for _, id := range []string{"granola", "baked-chestnuts-farmer"} { // what cannot be settled is left out
		if h.Almanac.Recipes.One(id) != nil {
			t.Errorf("%s is shown", id)
		}
	}
}

const world = `{"Name": "Walnuts", "Lands": [{"Code": "World", "Name": "World"}]}`

// folder is a whole set of empty lists with some files in the place of their own.
func folder(files map[string]string) fstest.MapFS {
	in := fstest.MapFS{}
	put := func(name, body string) { in[name] = &fstest.MapFile{Data: []byte(body)} }
	for _, f := range append(append([]string{}, Lists...), compendium.Lists...) {
		put(f, "[]")
	}
	for _, f := range Books {
		put(f, "{}")
	}
	for name, body := range files {
		put(name, body)
	}
	return in
}

// crop is the list of crops with one land of some fields after the world.
func crop(fields string) map[string]string {
	return map[string]string{CropsFile: `[{"Name": "Walnuts", ` + fields + `}]`}
}

// Files that are missing, are no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(map[string]string{CropsFile: "[" + world + "]"})); err != nil {
		t.Errorf("good data: %v", err)
	}
	thing := func(sort string) string { return `[{"ID": "a", "Name": "A", "Sort": "` + sort + `"}]` }
	for what, files := range map[string]map[string]string{
		"no data":                      {LawsFile: "["},
		"a misspelt field":             {PlacesFile: `[{"Nmae": "a"}]`},
		"a thing with no name":         {compendium.ThingsFile: `[{"ID": "a", "Sort": "nut"}]`},
		"a crop without the world":     crop(`"Lands": []`),
		"a year without its flag":      crop(`"Lands": [{"Code": "World", "Name": "World", "Harvest": {"Years": [2000], "Values": [1]}}]`),
		"a crop that sees nothing":     crop(`"See": ["nut/none"], "Lands": [{"Code": "World", "Name": "World"}]`),
		"a place there is not":         {PlacesFile: `[{"ID": "a", "Code": "GH"}]`},
		"a place in no country":        {compendium.ThingsFile: thing("place"), PlacesFile: `[{"ID": "a", "Code": "QQ"}]`},
		"a food of no nut":             {EatenFile: `[{"ID": "a", "Nut": "nut/none"}]`},
		"a kernel of no nut":           {KernelsFile: `[{"Name": "a", "Nut": "nut/none"}]`},
		"a cut of no nut":              {CutsFile: `[{"Name": "a", "Nut": "nut/none"}]`},
		"a share of no nut":            {SharesFile: `[{"Name": "a", "Nut": "nut/none"}]`},
		"a force of no nut":            {MeasuredFile: `{"Cracked": [{"Nut": "nut/none"}]}`},
		"a law of no nut":              {LawsFile: `{"Nuts": [{"Nut": "nut/none"}]}`},
		"a name too few":               {LawsFile: `{"Lists": [{"Where": "a"}], "Nuts": [{"Name": "b"}]}`},
		"a molecule not drawn":         {compendium.ThingsFile: thing("molecule")},
		"a table of no study":          {TablesFile: `[{"ID": "a", "Study": "b"}]`},
		"a row longer than its header": {compendium.ThingsFile: thing("study"), TablesFile: `[{"ID": "t", "Study": "a", "Heads": ["c"], "Rows": [["d", "e"]]}]`},
		"a recipe resting on nothing":  {ReadingsFile: `[{"ID": "a", "Rests": ["b"]}]`},
	} {
		_, err := Read(folder(files))
		if !errors.Is(err, compendium.ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
		t.Logf("%s: %v", what, err)
	}
	if _, err := Read(fstest.MapFS{}); err == nil {
		t.Error("nothing at all is read")
	}
}

// FR-060: a recipe whose allergens nobody read is refused.
func TestARecipeNotReadIsRefused(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	h.Readings = h.Readings[1:]
	if faults(h) == nil {
		t.Error("it is let through")
	}
}

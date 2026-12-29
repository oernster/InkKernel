// Package packed holds the data built into the app. The files in data are lists written once from the research;
// cmd/packkernel holds each to the published sources and makes the photographs (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"fmt"
	"image"
	"io/fs"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/countries"

	"inkkernel/internal/application"
	"inkkernel/internal/domain/crops"
	"inkkernel/internal/domain/foods"
	"inkkernel/internal/domain/laws"
	"inkkernel/internal/domain/measured"
)

// The lists that are this app's own.
const (
	PlacesFile    = "places.json"
	CropsFile     = "crops.json"
	EatenFile     = "eaten.json"
	KernelsFile   = "kernels.json"
	CupsFile      = "cups.json"
	CutsFile      = "cuts.json"
	SharesFile    = "shares.json"
	MeasuredFile  = "measured.json"
	TablesFile    = "tables.json"
	LawsFile      = "laws.json"
	MoleculesFile = "molecules.json"
	RestsFile     = "rests.json"
	ReadingsFile  = "readings.json"
	CreditsFile   = "credits.json"
)

// Lists are those of them that are rows; Books are the two that are not.
var (
	Lists = []string{PlacesFile, CropsFile, EatenFile, KernelsFile, CupsFile, CutsFile, SharesFile, TablesFile, MoleculesFile, RestsFile, ReadingsFile, CreditsFile}
	Books = []string{MeasuredFile, LawsFile}
)

//go:embed data
var built embed.FS

// Folder is the data's folder within this one.
const Folder = "data"

func files() fs.FS {
	in, err := fs.Sub(built, Folder)
	if err != nil {
		panic(err) // the folder's name is written here and is a valid one
	}
	return in
}

// Load is everything built in, with the outlines of the countries.
func Load() (application.Held, error) { return Read(files()) }

// Read is everything in some files, held to itself: whatever a page leads to is there.
func Read(in fs.FS) (application.Held, error) {
	h := application.Held{Sets: &measured.Sets{}, Laws: &laws.Book{}}
	var of foods.Larder
	for _, f := range []struct {
		name string
		into any
	}{
		{PlacesFile, &h.Dots}, {CropsFile, &h.Crops}, {EatenFile, &of.Eaten}, {KernelsFile, &of.Kernels}, {CupsFile, &of.Cups}, {CutsFile, &of.Cuts}, {SharesFile, &of.Shares}, {MeasuredFile, h.Sets},
		{TablesFile, &h.Tables}, {LawsFile, h.Laws}, {MoleculesFile, &h.Molecules}, {RestsFile, &h.Rests}, {ReadingsFile, &h.Readings}, {CreditsFile, &h.Credits},
	} {
		if err := compendium.File(in, f.name, f.into); err != nil {
			return h, err
		}
	}
	h.Larder = of.Open()
	var err error
	if h.Almanac, err = compendium.Read(in, application.Pages()...); err != nil {
		return h, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return h, err
	}
	h.Outlines = outlines.Apart()
	return h, faults(h)
}

// check gathers what is wrong.
type check struct{ wrong []error }

func (c *check) unless(right bool, words string, args ...any) {
	if !right {
		c.wrong = append(c.wrong, fmt.Errorf("%w: %s", compendium.ErrData, fmt.Sprintf(words, args...)))
	}
}

// faults are what the app's own lists name that is nowhere.
func faults(h application.Held) error {
	c := &check{}
	has := func(ref told.Ref, who string) { c.unless(h.Almanac.Has(ref), "%s: no %q", who, ref) }
	may := func(ref told.Ref, who string) { c.unless(ref == "" || h.Almanac.Has(ref), "%s: no %q", who, ref) }
	c.harvests(h, has)
	c.recipes(h)
	for _, e := range h.Larder.Eaten {
		may(e.Nut, e.ID)
		c.unless(h.Almanac.Foods.One(e.ID) != nil, "no food %q", e.ID)
	}
	for _, k := range h.Larder.Kernels {
		has(k.Nut, "kernels")
		c.unless(h.Almanac.Foods.One(k.Food) != nil, "%s: no food %q", k.Name, k.Food)
	}
	for _, s := range h.Larder.Shares {
		may(s.Nut, "shares")
	}
	for _, u := range h.Larder.Cuts {
		has(u.Nut, "cuts")
	}
	for _, x := range h.Sets.Cracked {
		has(x.Nut, "cracked")
	}
	for _, n := range h.Laws.Nuts {
		may(n.Nut, "laws")
		c.unless(len(n.Names) == len(h.Laws.Lists), "%s%s has %d names on %d lists", n.Name, n.Nut, len(n.Names), len(h.Laws.Lists))
	}
	drawn := map[string]bool{}
	for _, m := range h.Molecules {
		drawn[m.ID] = true
	}
	for _, t := range h.Almanac.Things {
		c.unless(t.Sort != "molecule" || drawn[t.ID], "the molecule %q is not drawn", t.ID)
	}
	for _, t := range h.Tables {
		has(told.Ref("study/"+t.Study), t.ID)
		for _, row := range t.Rows {
			c.unless(len(row) == len(t.Heads), "%s: a row of %d cells under %d heads", t.ID, len(row), len(t.Heads))
		}
	}
	return errors.Join(c.wrong...)
}

// harvests are the crops with their lands, then the places on the map.
func (c *check) harvests(h application.Held, has func(told.Ref, string)) {
	for _, p := range h.Crops {
		c.unless(p.One(crops.World) != nil, "%s: no row of the whole world", p.Name)
		for _, ref := range p.See {
			has(ref, p.Name)
		}
		for _, l := range p.Lands {
			for _, s := range []*harvests.Series{l.Harvest, l.Area, l.Yield} {
				c.unless(s == nil || s.Holds(), "%s, %s: the years, the figures and their letters are not as many", p.Name, l.Name)
			}
		}
	}
	for _, d := range h.Dots {
		has(told.Ref("place/"+d.ID), "places")
		c.unless(h.Outlines.Land(d.Code) != nil, "%s: no outline of %q", d.ID, d.Code)
	}
}

// recipes are read one by one: each has its reading and whatever it rests on.
func (c *check) recipes(h application.Held) {
	rests, read := map[string]bool{}, map[string]bool{}
	for _, r := range h.Rests {
		rests[r.ID] = true
	}
	for _, r := range h.Readings {
		read[r.ID] = true
		for _, on := range r.Rests {
			c.unless(rests[on], "%s rests on no %q", r.ID, on)
		}
	}
	for _, r := range h.Almanac.Recipes.All() {
		c.unless(read[r.ID], "%s: its allergens were not read", r.ID)
	}
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	return compendium.Picture(files(), id, small)
}

// Figures are the sources of what stands outside the almanac.
func Figures(h application.Held) (out []cited.Source) {
	out = append(out, h.Credits...)
	for _, m := range h.Molecules {
		out = append(out, m.From)
	}
	for _, l := range h.Laws.Lists {
		out = append(out, l.From)
	}
	return append(out, h.Laws.LimitsFrom)
}

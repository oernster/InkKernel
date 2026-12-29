// Package crops is what the lands of the world harvested, crop by crop and year by year, as FAO counts it
// (REQUIREMENTS.md FR-048 and FR-049).
package crops

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"
)

// World is the code of FAO's own row for all of it.
const World = "World"

// Land is one by its two letters; one that is no more, such as the Soviet Union, has a code of its own that starts
// with X and stands on no map. Harvest is in tonnes, Area in hectares and Yield in kilograms from one hectare; one
// that FAO gives nothing for is nil.
type Land struct {
	Code, Name           string
	Harvest, Area, Yield *harvests.Series
}

// Gone says that a land is no more.
func (l *Land) Gone() bool { return l.Code != "" && l.Code[0] == 'X' }

// Figure is one that may not be known.
type Figure struct {
	harvests.Figure
	Known bool
}

func in(s *harvests.Series, year int) Figure {
	if s == nil {
		return Figure{}
	}
	f, known := s.In(year)
	return Figure{f, known}
}

// Row is what a land harvested in a year.
type Row struct {
	Land                 *Land
	Harvest, Area, Yield Figure
}

// In is a land's row of a year.
func (l *Land) In(year int) Row {
	return Row{Land: l, Harvest: in(l.Harvest, year), Area: in(l.Area, year), Yield: in(l.Yield, year)}
}

// Crop is one that FAO counts, with its lands and what is told of it; Item is FAO's name for it.
type Crop struct {
	ID, Name, Item string
	Lands          []*Land
	See            []told.Ref
}

// One is a land by its code; nil for none.
func (c *Crop) One(code string) *Land {
	if i := slices.IndexFunc(c.Lands, func(l *Land) bool { return l.Code == code }); i >= 0 {
		return c.Lands[i]
	}
	return nil
}

// Span is the first year and the last that FAO counts the crop in; 0 where it gives no harvest of the world.
func (c *Crop) Span() (first, last int) {
	w := c.One(World)
	if w == nil || w.Harvest == nil || len(w.Harvest.Years) == 0 {
		return 0, 0
	}
	return w.Harvest.Years[0], w.Harvest.Years[len(w.Harvest.Years)-1]
}

// Grown are the lands that harvested the crop in a year, the greatest first; FAO's row of the whole world is not
// among them.
func (c *Crop) Grown(year int) (out []Row) {
	for _, of := range c.Lands {
		if r := of.In(year); of.Code != World && r.Harvest.Known && r.Harvest.Value > 0 {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b Row) int { return cmp.Compare(b.Harvest.Value, a.Harvest.Value) })
	return out
}

// Dot is a place that is known for a nut, by the ID of what is told of it.
type Dot struct {
	ID, Code string
	Lon, Lat float64
}

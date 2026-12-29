// Package measured is what laboratories measured of nuts, as their papers print it (REQUIREMENTS.md FR-032 to FR-042).
package measured

import (
	"math"
	"slices"

	"remarkablepro-common/domain/told"
)

// Cracked is what it took to crack one nut: the force in newtons with its standard deviation, the wall of its shell
// in millimetres and how many were tried.
type Cracked struct {
	Name                string
	Nut                 told.Ref
	Force, Spread, Wall float64
	Tried               int
}

// Layer is one of a shell's wall. Deep is what it is drawn as, in micrometres; Says and Spread are as printed.
type Layer struct {
	Code, Name, Says, Spread string
	Deep                     float64
}

// Dried is a batch of nuts dried for some hours and then shelled: its water, the halves that came out whole and the
// crumbs, each in a hundred.
type Dried struct{ Hours, Water, Whole, Crumbs float64 }

// Sample is a kernel's water in a hundred of its weight with how free that water is.
type Sample struct {
	Name        string
	Nut         told.Ref
	Water, Free float64
}

// Freed is how much of the fat of an almond comes free, in a hundred, with its standard deviation.
type Freed struct {
	Name            string
	Percent, Spread float64
}

// Roasted is a figure of a kernel before the oven and after it.
type Roasted struct {
	Name, Unit    string
	Before, After float64
}

// OilTop is the oil that rose on two spreads by the day, in millilitres from a jar.
type OilTop struct {
	Days         []int
	Plain, Seeds []float64
}

// Batch is one element nut by nut, in milligrams for each kilogram.
type Batch struct {
	Name   string
	Values []float64
}

// Least, Most and Mean are of a batch.
func (b Batch) Least() float64 { return slices.Min(b.Values) }
func (b Batch) Most() float64  { return slices.Max(b.Values) }
func (b Batch) Mean() float64 {
	sum := 0.0
	for _, v := range b.Values {
		sum += v
	}
	return sum / float64(len(b.Values))
}

// Lobed is how many lobes a cell of a shell has, with the standard deviation.
type Lobed struct {
	Name          string
	Nut           told.Ref
	Lobes, Spread int
}

// Ripe is how many months a nut takes from flower to fall.
type Ripe struct {
	Name     string
	Nut      told.Ref
	From, To int
}

// Eaten is how much of what an animal eats one nut makes up, in a hundred, in the words of its source.
type Eaten struct {
	Who, What, How string
	Percent        float64
	Nut            told.Ref
}

// Sets are the measurements.
type Sets struct {
	Cracked  []Cracked
	Layers   []Layer
	Dried    []Dried
	Samples  []Sample
	Freed    []Freed
	Oven     []Roasted
	OilTop   OilTop
	Selenium []Batch
	Lobes    []Lobed
	Ripe     []Ripe
	Eaten    []Eaten
}

// Deep is the thickness of all the layers together, in millimetres.
func (s *Sets) Deep() float64 {
	const thousand = 1000
	sum := 0.0
	for _, l := range s.Layers {
		sum += l.Deep
	}
	return sum / thousand
}

// Best is the batch of which most came out whole.
func (s *Sets) Best() Dried {
	return slices.MaxFunc(s.Dried, func(a, b Dried) int { return int(math.Copysign(1, a.Whole-b.Whole)) })
}

// CrackedAs is what it took to crack a nut; false for one that was not tried.
func (s *Sets) CrackedAs(nut told.Ref) (Cracked, bool) {
	if i := slices.IndexFunc(s.Cracked, func(c Cracked) bool { return c.Nut == nut }); i >= 0 {
		return s.Cracked[i], true
	}
	return Cracked{}, false
}

// Table is figures of a study as rows under their heads.
type Table struct {
	ID, Study, Name string
	Heads           []string
	Rows            [][]string
}

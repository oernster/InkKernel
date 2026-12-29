// Package foods is the kitchen's side of nuts: which food of a table is of which nut, what a cup of it weighs and what
// is left of it without its shell (REQUIREMENTS.md FR-064, FR-066 and FR-067).
package foods

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/told"
)

// Eaten is a food of a table by its ID: the nut it is of, what was made of it and how it was treated. Nut is empty
// for one that names no kind of the list.
type Eaten struct {
	ID    string
	Nut   told.Ref
	Form  string
	State []string
}

// Kernel is the raw kernel of a familiar nut by the ID of its food in the table that has them all.
type Kernel struct {
	Name, Food string
	Nut        told.Ref
}

// Cup is what a measure of a food weighs in grams; Food is empty where the table of foods has no figures of it.
type Cup struct {
	Food, Name, Measure string
	Amount, Grams       float64
}

// Cut is a nut in a cup, whole or cut up.
type Cut struct {
	Name  string
	Nut   told.Ref
	Forms []Form
}

// Form is one way a nut stands in a cup, in grams.
type Form struct {
	Name  string
	Grams float64
}

// Shelled is the share of kernel in a hundred of a nut in its shell, as a table prints it. Nut is empty for a row that
// names no kind of the list and for a second one of a nut in one table.
type Shelled struct {
	Name, Table string
	Percent     float64
	Nut         told.Ref
}

// Larder is all of it.
type Larder struct {
	Eaten   []Eaten
	Kernels []Kernel
	Cups    []Cup
	Cuts    []Cut
	Shares  []Shelled
	by      map[string]*Eaten
}

// Open makes a larder ready to be asked.
func (l Larder) Open() *Larder {
	l.by = map[string]*Eaten{}
	for i := range l.Eaten {
		l.by[l.Eaten[i].ID] = &l.Eaten[i]
	}
	return &l
}

// One is a food by its ID; nil for none.
func (l *Larder) One(id string) *Eaten { return l.by[id] }

// Of are the IDs of the foods of a nut, in the order of the tables.
func (l *Larder) Of(nut told.Ref) (out []string) {
	for _, e := range l.Eaten {
		if e.Nut == nut {
			out = append(out, e.ID)
		}
	}
	return out
}

// Tables are the tables that print what is left without the shell, each once.
func (l *Larder) Tables() (out []string) {
	for _, s := range l.Shares {
		if !slices.Contains(out, s.Table) {
			out = append(out, s.Table)
		}
	}
	return out
}

// Shelled are the shares of one table, the least kernel first.
func (l *Larder) Shelled(table string) (out []Shelled) {
	for _, s := range l.Shares {
		if s.Table == table {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b Shelled) int { return cmp.Compare(a.Percent, b.Percent) })
	return out
}

// Without are the shares that the tables print of a nut, in their order; none for no nut.
func (l *Larder) Without(nut told.Ref) (out []Shelled) {
	for _, s := range l.Shares {
		if nut != "" && s.Nut == nut {
			out = append(out, s)
		}
	}
	return out
}

// Range is the least and the most of some figures; false for none.
func Range(of []float64) (least, most float64, has bool) {
	if len(of) == 0 {
		return 0, 0, false
	}
	return slices.Min(of), slices.Max(of), true
}

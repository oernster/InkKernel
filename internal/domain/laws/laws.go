// Package laws is what rules say of nuts: the names that a label must give for allergy, land by land, the most of a
// mould's poison and what may be called peanut butter (REQUIREMENTS.md FR-069 to FR-074).
package laws

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
)

// List is the nuts that one land's rule names for allergy, as it names them. Tail is what the page says of it.
type List struct {
	Where, When, Tail string
	Names             []string
	From              cited.Source
}

// Named is one nut with what each list calls it, in the order of the lists; empty where a list does not name it.
// Name stands in for a kind that has no page.
type Named struct {
	Name  string
	Nut   told.Ref
	Names []string
	Note  string
}

// Limit is the most of the poisons of a mould that a food may hold, in micrograms for each kilogram.
type Limit struct {
	Name    string
	B1, All float64
}

// Standard is what a rule asks of a food before it may bear a name.
type Standard struct {
	Name  string
	Words []string
	Facts [][2]string
	From  cited.Source
}

// Book is all of them.
type Book struct {
	Lists      []List
	Nuts       []Named
	Limits     []Limit
	LimitsFrom cited.Source
	Standards  []Standard
}

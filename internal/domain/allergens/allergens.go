// Package allergens is what two readings found in the recipes, line by line, against the fourteen allergens of the
// British list (REQUIREMENTS.md FR-060). It names nothing itself: every allergen of every recipe is in the data.
package allergens

import (
	"strings"

	"remarkablepro-common/domain/cited"
)

// Told is one allergen of a recipe. Holds is false where it may be there: Why says how, the shortest first. What is
// what of it is there; Only says where alone it stands, if that is in a variation, in what may be left out or in what
// it is served with.
type Told struct {
	Allergen string
	Holds    bool
	What     string
	Only     string
	Why      []string
}

// Line is a line of a recipe that brings an allergen: where it stands, the line itself and what is said of it.
type Line struct {
	Allergen         string
	Holds            bool
	Where, Line, Say string
}

// Reading is what was found in one recipe. Rests are the IDs of the recipes that it asks for and does not print; Note
// is what the reader of it must know.
type Reading struct {
	ID    string
	Told  []Told
	Lines []Line
	Rests []string
	Note  string
}

// Found are the allergens that the recipe holds; else those that it may hold.
func (r *Reading) Found(holds bool) (out []Told) {
	for _, t := range r.Told {
		if t.Holds == holds {
			out = append(out, t)
		}
	}
	return out
}

// Words is an allergen in a few words: what of it is there and where alone.
func (t Told) Words() string {
	var in []string
	if t.What != "" && !strings.EqualFold(t.What, t.Allergen) {
		in = append(in, t.What)
	}
	if t.Only != "" {
		in = append(in, t.Only)
	}
	if len(in) == 0 {
		return t.Allergen
	}
	return t.Allergen + " (" + strings.Join(in, "; ") + ")"
}

// Rest is a recipe that another one asks for: what goes into it and how it is made, in the words of its book. Short
// names what goes into a long one.
type Rest struct {
	ID, Name string
	Short    string
	Goes     []string
	How      []string
	From     cited.Source
}

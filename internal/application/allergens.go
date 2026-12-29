package application

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/allergens"
)

// readTwice is what the app says of how the allergens were found (FR-060).
const readTwice = "Read twice, line by line, from what goes in. Ready-made ingredients differ: read their labels. What is not named is not promised."

// nothingNamed is said of a recipe in which neither reading found one. It is never called free of anything.
const nothingNamed = "No line names one of the 14 allergens of the British list. What is not named is not promised."

// The two ways an allergen is told.
const (
	holdsWord   = "Holds"
	mayHoldWord = "May hold"
)

// holds are the allergens of a recipe as facts, over where it is from (FR-060). Every one that either reading found
// is among them.
func (b *Book) holds(r *almanac.Recipe) (out [][2]string) {
	read := b.read[r.ID]
	var in, may, names []string
	for _, t := range read.Found(true) {
		in = append(in, t.Words())
	}
	for _, t := range read.Found(false) {
		names, may = append(names, t.Words()), append(may, t.Words()+": "+shortest(t.Why))
	}
	if len(strings.Join(may, "")) > mostReasons {
		may = []string{leaves.Joined(names) + "; the reasons stand line by line"}
	}
	if len(in) > 0 {
		out = append(out, [2]string{holdsWord, strings.Join(in, "; ")})
	}
	if len(may) > 0 {
		out = append(out, [2]string{mayHoldWord, strings.Join(may, "; ")})
	}
	if len(out) == 0 {
		out = append(out, [2]string{"Allergens", nothingNamed})
	}
	for _, id := range read.Rests {
		on := b.rests[id]
		out = append(out, [2]string{on.Name, "goes in: " + cmp.Or(on.Short, strings.Join(on.Goes, ", "))})
	}
	if read.Note != "" {
		out = append(out, [2]string{"To note", read.Note})
	}
	return out
}

// mostReasons is how many letters the reasons may take on the page of a recipe; longer ones are on the page of its lines.
const mostReasons = 170

func shortest(of []string) string {
	return slices.MinFunc(of, func(x, y string) int { return cmp.Compare(utf8.RuneCountInString(x), utf8.RuneCountInString(y)) })
}

// because is why a line brings an allergen, as two readings said it. Of a long one the shortest reason is kept with
// whatever says that the line is only in a variation, only served with it or optional.
func because(said string) string {
	const most = 90
	if len(said) <= most {
		return said
	}
	var kept, rest []string
	for _, part := range strings.Split(said, "; ") {
		if strings.HasPrefix(part, "only") || strings.HasPrefix(part, "optional") || strings.Contains(part, "served") {
			if !slices.Contains(kept, part) {
				kept = append(kept, part)
			}
		} else {
			rest = append(rest, part)
		}
	}
	if len(rest) > 0 {
		kept = append(kept, shortest(rest))
	}
	return strings.Join(kept, "; ")
}

// lineByLine is every line that brings an allergen into a recipe, with the ways to what the recipe rests on (FR-060).
func (b *Book) lineByLine(id string, from int) (leaves.Leaf, bool) {
	const wide, tall = 6, 9
	read, of := b.read[id], b.Almanac.Recipes.One(id)
	if read == nil || of == nil {
		return leaves.Leaf{}, false
	}
	var foot []leaves.Button
	for _, on := range read.Rests {
		foot = append(foot, way(b.rests[on].Name, Kitchen, restView, on))
	}
	if len(foot) > 2 {
		foot = foot[:2]
	}
	rows := lined(read)
	page := func(each int) []leaves.Block {
		p := leaves.PartOf(max(len(rows), 1), each, from)
		out := these(says(readTwice))
		if read.Note != "" {
			out = append(out, says(read.Note))
		}
		if len(rows) == 0 {
			return append(out, says(nothingNamed))
		}
		table := leaves.Table{Heads: []string{"Allergen", "Told as", "Where", "The line", "Because"}, Shares: []float64{.75, .6, .85, 1.7, 1.5}, Px: 32, Low: 90, Most: 170, Rows: rows[p.From:p.To]}
		return append(out, table)
	}
	return leaves.Leaf{
		Title: "Allergens, line by line", Kind: compendium.Sourced, Credit: "Of the 14 of the British list. " + of.From.Name + ", " + of.From.Licence + ".", Middle: leaves.Button{Label: "The recipe", Act: b.pages.Act(told.Ref(almanac.RecipeSort + "/" + id))},
		Listing: leaves.Listing{Rows: len(rows), Wide: wide, Tall: tall}, Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall), Foot: foot,
	}, true
}

// lined are the rows of the page of a reading. An allergen that no one line brings has a row with its reasons.
func lined(read *allergens.Reading) (rows [][]string) {
	said := map[bool]string{true: holdsWord, false: mayHoldWord}
	for _, t := range read.Told {
		n := len(rows)
		for _, l := range read.Lines {
			if l.Allergen == t.Allergen {
				rows = append(rows, []string{t.Allergen, said[l.Holds], l.Where, l.Line, because(l.Say)})
			}
		}
		if len(rows) == n {
			rows = append(rows, []string{t.Allergen, said[t.Holds], "The whole recipe", t.What, because(strings.Join(t.Why, "; "))})
		}
	}
	return rows
}

// rested is a recipe that another one asks for, as its book prints it.
func (b *Book) rested(id string) (leaves.Leaf, bool) {
	on := b.rests[id]
	if on == nil {
		return leaves.Leaf{}, false
	}
	goes := leaves.Items{Low: 58, Most: 84, Lines: 3}
	for _, g := range on.Goes {
		goes.Rows = append(goes.Rows, leaves.Item{Name: g})
	}
	var asks []told.Ref
	for i := range b.Readings {
		if ref := told.Ref(almanac.RecipeSort + "/" + b.Readings[i].ID); slices.Contains(b.Readings[i].Rests, id) && b.Almanac.Has(ref) {
			asks = append(asks, ref)
		}
	}
	how := these(leaves.Note{Words: compendium.AsHistory})
	if len(on.How) > 0 {
		how = append(these(bar("How", ""), leaves.Steps{Steps: on.How, First: 1}), how...)
	}
	return beside(leaves.Leaf{Title: on.Name, Kind: compendium.Sourced, Credit: "Words: " + compendium.Tellers([]cited.Words{{From: on.From}}) + ".", Middle: back(Kitchen)}, .8, these(bar("What goes in", ""), goes), append(how, b.named("Asked for by", asks...)...)), true
}

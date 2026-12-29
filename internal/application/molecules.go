package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/molecules"
)

// atoms is what the hues of the atoms stand for.
func atoms(across int, signs ...string) leaves.Key {
	names := map[string]leaves.Keyed{"C": {Fill: black, Words: "carbon"}, "N": {Fill: leaves.Fill{Hue: leaves.Blue}, Words: "nitrogen"}, "O": {Fill: leaves.Fill{Hue: leaves.Red}, Words: "oxygen"}, "H": {Fill: white, Words: "hydrogen"}}
	key := leaves.Key{Across: across}
	for _, s := range []string{"C", "N", "O", "H"} {
		if slices.Contains(signs, s) {
			key.Rows = append(key.Rows, names[s])
		}
	}
	return key
}

// held is a molecule by its ID; packed's own check has one for every molecule told of.
func (b *Book) atomsOf(id string) *molecules.Molecule {
	return b.Molecules[slices.IndexFunc(b.Molecules, func(m *molecules.Molecule) bool { return m.ID == id })]
}

// formula is one with its figures set low, as chemistry writes them.
func formula(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '₀' + r - '0'
		}
		return r
	}, s)
}

// signs are the elements of a molecule.
func signs(m *molecules.Molecule) (out []string) {
	for _, a := range m.Atoms {
		out = append(out, a.Sign)
	}
	return out
}

// shape is a molecule as a drawing; the atoms of some numbers are ringed.
func (b *Book) shape(id string, ringed ...int) leaves.Drawing {
	m := b.atomsOf(id)
	var out leaves.Molecule
	place := map[int]int{}
	for i, a := range m.Atoms {
		place[a.N] = i
		out.Atoms = append(out.Atoms, leaves.Atom{Sign: a.Sign, X: a.X, Y: a.Y, Marked: slices.Contains(ringed, a.N)})
	}
	for _, o := range m.Bonds {
		out.Bonds = append(out.Bonds, leaves.Bond{A: place[o.From], B: place[o.To], Order: o.Order})
	}
	return out.Draw
}

func (b *Book) moleculeList(from int) leaves.Leaf {
	const wide, tall = 12, 12
	all := b.all(molecule)
	cards := func(each, across int) []leaves.Block {
		of := leaves.PartOf(len(all), each, from)
		grid := leaves.Grid{Across: across, Low: 240, Px: 34}
		for _, t := range all[of.From:of.To] {
			grid.Cards = append(grid.Cards, leaves.Card{Name: capital(t.Name), Under: []string{formula(b.atomsOf(t.ID).Formula)}, Draw: b.shape(t.ID), Act: b.pages.Act(refer(molecule, t.ID))})
		}
		return []leaves.Block{grid, atoms(4, "C", "N", "O", "H")}
	}
	return leaves.Leaf{
		Title: "Molecules", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ".", Middle: back(Science), Listing: leaves.Listing{Rows: len(all), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: cards(wide, 4)}}, Tall: cards(tall, 3),
	}
}

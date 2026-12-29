package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
)

// shorter are the sources whose whole name has no room in the credit of a page; the list of sources has it whole.
var shorter = map[string]string{
	"World Checklist of Vascular Plants, Royal Botanic Gardens, Kew": "Kew",
	"US Department of Agriculture, Nuts in Family Meals, 1970":       "US Department of Agriculture, 1970",
	"Wikimedia Commons, the file page of the photograph":             "Wikimedia Commons",
}

// shortly is a source as a credit names it. Every article of Wikipedia is told as Wikipedia's.
func shortly(s cited.Source) string {
	if strings.HasPrefix(s.Name, cited.FromWiki) {
		return "Wikipedia"
	}
	return cmp.Or(shorter[s.Name], s.Name)
}

// licensed are the names under one licence.
type licensed struct {
	licence string
	names   []string
}

// whose is whose some words and photographs are, those of one licence together: first the words, then the pictures.
func whose(words []cited.Words, shots []*gallery.Photograph) string {
	var all []licensed
	add := func(name, licence string) {
		i := slices.IndexFunc(all, func(l licensed) bool { return l.licence == licence })
		if i < 0 {
			i = len(all)
			all = append(all, licensed{licence: licence})
		}
		if !slices.Contains(all[i].names, name) {
			all[i].names = append(all[i].names, name)
		}
	}
	for _, s := range cited.Sources(words) {
		add(shortly(s), strings.ReplaceAll(s.Licence, "public domain", "Public domain"))
	}
	for _, s := range shots {
		add(s.Picture.Maker, s.Picture.Licence)
	}
	out := make([]string, len(all))
	for i, l := range all {
		out[i] = strings.Join(l.names, "; ")
		if l.licence != "" {
			out[i] += ": " + l.licence
		}
		out[i] += "."
	}
	return strings.Join(out, " ")
}

// factsFrom is whose the facts of a thing are, where they are not from those who tell its words.
func factsFrom(t *almanac.Thing) string {
	told := map[string]bool{}
	for _, s := range cited.Sources(t.Words) {
		told[shortly(s)] = true
	}
	var facts []cited.Words
	for _, f := range t.Facts {
		if f.From.Name != "" && len(t.Words) > 0 && !told[shortly(f.From)] {
			facts = append(facts, cited.Words{From: f.From})
		}
	}
	if len(facts) == 0 {
		return ""
	}
	return "Facts: " + strings.ReplaceAll(whose(facts, nil), ": ", ", ")
}

// caution begins the label of what a source warns of.
const caution = "Caution"

// instead are the warnings of an authority that stand on the page of a nut in place of what an article warns of (FR-030).
var instead = map[string][]string{"almond": {"bitter-almonds"}, "apricot-kernel": {"apricot-kernels"}, "cashew": {"cashew-shell"}, "horse-chestnut": {"horse-chestnut"}}

// cautioned is the page of a thing with what its sources warn of in a red frame over its words, those of one source in
// one frame. It says whose its facts are (FR-006, FR-030).
func (b *Book) cautioned(p compendium.Page) compendium.Page {
	t := *p.Thing
	t.Asides = nil
	first := b.pages.Warned(instead[t.ID]...)
	var said []string
	var from []cited.Words
	for _, a := range p.Thing.Asides {
		switch {
		case !strings.HasPrefix(a.Label, caution):
			t.Asides = append(t.Asides, a)
		case len(first) == 0:
			said, from = append(said, a.Words.Sentences...), append(from, a.Words)
		}
	}
	if len(said) > 0 {
		first = these(warned(said, from))
	}
	p.First = append(first, p.First...)
	p.Credit = strings.TrimSpace(factsFrom(&t) + " " + p.Credit)
	p.Thing = &t
	return p
}

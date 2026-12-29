package application

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// both are the blocks of a page that has the same in one column of the landscape layout as in the portrait
// one.
func both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// beside is a page of two columns, which the portrait layout has one over the other.
func beside(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = flat(left, right)
	return of
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, b := range of {
		out = append(out, b...)
	}
	return out
}

// these are some blocks as a list of them.
func these(of ...leaves.Block) []leaves.Block { return of }

// pair is two columns within a page.
func pair(share float64, left, right []leaves.Block) leaves.Split {
	return leaves.Split{Parts: []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}}
}

// says is some words of the app's own, whole.
func says(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

func bar(title, right string) leaves.Bar { return leaves.Bar{Title: title, Right: right} }

func figure(n int) string { return strconv.Itoa(n) }

func count(n int, what string) string { return figure(n) + " " + what }

func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// factOf is a fact of a thing by its name; empty where it has none.
func factOf(t *almanac.Thing, name string) string {
	i := slices.IndexFunc(t.Facts, func(f told.Fact) bool { return f.Name == name })
	if i < 0 {
		return ""
	}
	return t.Facts[i].Value
}

// notKnown stands for whatever no source gives (FR-005).
const notKnown = "not known"

// upTo is a dial from 0 to a last one, by steps of one.
func upTo(last int) dials.Dial {
	return dials.Dial{Most: last, Per: 1, Taps: [][2]int{{max(last, 1), 1}}}
}

// of are the sentences of a topic that start with some words, in the order asked; all of them where nothing is
// asked. The shot that stands nowhere else is found by its place in the topic.
func (b *Book) of(id string, starts ...string) (out []string) {
	all := b.one(topic, id).Says()
	if len(starts) == 0 {
		return all
	}
	for _, s := range starts {
		for _, words := range all {
			if strings.HasPrefix(words, s) {
				out = append(out, words)
			}
		}
	}
	return out
}

// asides are what a topic says under labels of its own.
func (b *Book) asides(id string) []leaves.Block {
	return asided(b.one(topic, id))
}

// asided is what is told of a thing under labels of its own.
func asided(t *almanac.Thing) []leaves.Block {
	var parts [][2]string
	for _, a := range t.Asides {
		parts = append(parts, [2]string{a.Label, strings.Join(a.Words.Sentences, " ")})
	}
	if len(parts) == 0 {
		return nil
	}
	return these(leaves.Told{Parts: parts})
}

// shot is the photograph of a topic by its place there.
func (b *Book) shot(id string, n, low, tall int) []leaves.Block {
	return b.pages.Shot(b.one(topic, id).Photographs[n], low, tall, 1)
}

// credited is whose the words and the photographs of some topics are.
func (b *Book) credited(ids ...string) string {
	var words []cited.Words
	var shots []string
	for _, id := range ids {
		t := b.one(topic, id)
		words = append(words, t.Words...)
		for _, a := range t.Asides {
			words = append(words, a.Words)
		}
		shots = append(shots, t.Photographs...)
	}
	return b.pages.Credit(words, shots...)
}

// named are the ways to some things by their Refs under a heading.
func (b *Book) named(title string, refs ...told.Ref) []leaves.Block {
	return b.pages.See(title, refs...)
}

// row is a line of a list that leads to a page of the app.
func row(name, under, end string, to leaves.Link) leaves.Item {
	return leaves.Item{Name: name, Under: under, End: end, Act: leaves.To(to)}
}

// ways are buttons under a heading.
func ways(title string, of ...leaves.Button) leaves.See { return leaves.See{Title: title, Ways: of} }

// cards are things as cards with something of each under its name; one without a photograph says something of itself.
func (b *Book) cards(sort string, all []*almanac.Thing, under func(*almanac.Thing) string) (out []leaves.Card) {
	for _, t := range all {
		c := leaves.Card{Name: t.Name, Picture: b.pages.Face(t), Act: b.pages.Act(refer(sort, t.ID))}
		if u := under(t); u != "" {
			c.Under = []string{u}
		}
		if !c.Picture.Has() {
			c.Says = []string{slices.MinFunc(t.Says(), func(x, y string) int { return cmp.Compare(len(x), len(y)) })}
		}
		out = append(out, c)
	}
	return out
}

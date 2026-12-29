package application

import (
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/laws"
)

// The views of Care and law.
const (
	allergyView  = "allergy"
	namedView    = "named" // one nut land by land; the table of them all without an ID
	alikeView    = "alike"
	alikesView   = "alikes"
	horseView    = "horse"
	mouldView    = "mould"
	cashewView   = "cashewshell"
	kernelsView  = "kernels"
	standardView = "standards"
	childrenView = "children"
)

const official = "NHS and Food Standards Agency: Crown copyright, OGL v3.0."

// toCare is the way back from a page with notes, whose foot has no room for the whole name of the subject.
var toCare = way("Care", Care, "", "")

func (b *Book) care(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.careful(), true
	case allergyView:
		return b.allergy(), true
	case namedView:
		return b.landByLand(at.ID)
	case alikesView:
		return b.alikes(), true
	case alikeView:
		return b.thing(alike, at.ID, b.all(alike), func(t *almanac.Thing, p *compendium.Page) {
			if at.ID == "horse-chestnut" {
				p.Foot = []leaves.Button{way("Sweet or horse chestnut?", Care, horseView, "")}
			}
			p.More = append(p.More, leaves.Note{Words: "Not a food in InkKernel. No page here says how anyone makes it safe."})
		})
	case horseView:
		return b.horse(), true
	case mouldView:
		return b.mould(), true
	case cashewView:
		return b.cashew(), true
	case kernelsView:
		return b.bitter(), true
	case standardView:
		return b.standards(), true
	case childrenView:
		return b.children(), true
	}
	return leaves.Leaf{}, false
}

// careful is the page the subject opens on (FR-069 to FR-074).
func (b *Book) careful() leaves.Leaf {
	pages := leaves.Items{Low: 92, Most: 132, Rows: []leaves.Item{
		row("Named for allergy", count(len(b.Laws.Lists), "lists, each with its date"), "", leaves.At(Care, allergyView, "")), row("Look-alikes", "ten seeds that are not food", "", leaves.At(Care, alikesView, "")), row("Sweet or horse chestnut?", "two trees, two families", "", leaves.At(Care, horseView, "")),
		row("Mould", "and the law's limits", "", leaves.At(Care, mouldView, "")), row("The cashew's shell", "an oil between two layers", "", leaves.At(Care, cashewView, "")), row("Names in law", "peanut butter, mixed nuts", "", leaves.At(Care, standardView, "")),
	}}
	warned := append(these(bar("In an authority's words", "")), b.pages.Warned("small-children", "poisoning", "mycotoxins")...)
	note := leaves.Note{Words: "InkKernel gives no advice of its own: an authority speaks, with its country and its date."}
	first := these(bar("Pages", ""), pages)
	return leaves.Leaf{
		Title: subjects[Care-1], Kind: compendium.Sourced, Credit: official, Wide: []leaves.Column{{Share: 1, Blocks: append(first, note)}, {Share: 1.1, Blocks: warned}}, Tall: flat(first, warned, these(note)),
		Foot: []leaves.Button{way("Apricot kernels", Care, kernelsView, ""), way("Small children", Care, childrenView, "")},
	}
}

// boxed is a law's list in a box of its own: where, since when, its names and what is said of it.
func boxed(l laws.List) leaves.Drawing {
	const head, px, small, line, side, dot, frame = 62, 40, 32, 42, 20, 7, 4
	return func(r leaves.Room) []leaves.Mark {
		room := r.W - 2*side
		out := []leaves.Mark{leaves.Box(0, 0, r.W, r.H, white, frame), leaves.Box(0, 0, r.W, head, black, 0)}
		title := word(l.Where, side, 44, px, leaves.Bold, leaves.Start, room)
		title.Ink = leaves.White
		out = append(out, title)
		y := float64(head + 16)
		for _, words := range r.Broken(l.When, small, leaves.Slanted, room) {
			y += line - 2
			out = append(out, word(words, side, y-10, small, leaves.Slanted, leaves.Start, room))
		}
		tail := r.Broken(l.Tail, 34, leaves.Plain, room)
		foot := r.H - line*float64(len(tail)) - 8
		var names [][]string
		all := 0
		for _, name := range l.Names {
			rows := []string{capital(name)}
			if len(r.Broken(rows[0], smallest, leaves.Plain, room-34)) > 1 { // else its letters are made a little smaller
				rows = r.Broken(rows[0], 36, leaves.Plain, room-34)
			}
			names, all = append(names, rows), all+len(rows)
		}
		each := min(line*1.3, (foot-y-10)/float64(all))
		at := y + each/2
		for _, rows := range names {
			out = append(out, leaves.Disc{X: side + 8, Y: at, R: dot, Fill: black})
			for _, words := range rows {
				out = append(out, word(words, side+28, at+12, 36, leaves.Plain, leaves.Start, room-28))
				at += each
			}
		}
		for i, words := range tail {
			out = append(out, word(words, side, foot+line*float64(i)+34, 34, leaves.Plain, leaves.Start, room))
		}
		return out
	}
}

// allergy are the lists of four laws or authorities, never made into one (FR-069).
func (b *Book) allergy() leaves.Leaf {
	box := func(l laws.List, low int) leaves.Column {
		return leaves.Column{Share: 1, Blocks: these(leaves.Draw{What: boxed(l), Low: low, Weight: 1})}
	}
	in := func(low int, of ...laws.List) leaves.Split {
		s := leaves.Split{Gap: 20, Weight: 1}
		for _, l := range of {
			s.Parts = append(s.Parts, box(l, low))
		}
		return s
	}
	lists := b.Laws.Lists
	words := says("Four lists, never one. A nut off a list is not said to be safe. Canada's list is not here: its words are not cleared for print.")
	warned := b.pages.Warned("anaphylaxis")
	return leaves.Leaf{
		Title: "Named for allergy", Kind: compendium.Sourced, Credit: "Names from each law or authority, read 29 December 2026. NHS: OGL v3.0.", Middle: back(Care),
		Wide: []leaves.Column{{Share: 1, Blocks: these(in(730, lists...), pair(.6, these(words), warned))}}, Tall: flat(these(in(520, lists[:2]...), in(680, lists[2:]...), words), warned),
		Foot: []leaves.Button{way("One nut, land by land", Care, namedView, "")},
	}
}

// lawOf is a nut's row in the lists of the laws; nil for one that no list names.
func (b *Book) lawOf(ref told.Ref) *laws.Named {
	for i := range b.Laws.Nuts {
		if b.Laws.Nuts[i].Nut == ref {
			return &b.Laws.Nuts[i]
		}
	}
	return nil
}

// lawName is what a row of the laws is called: the nut's own name, else that of a kind with no page.
func (b *Book) lawName(n laws.Named) string {
	if n.Nut == "" {
		return n.Name
	}
	return b.Almanac.One(n.Nut).Name
}

const notNamed = "not named"

// landByLand is what each list calls one nut; without one, which of them names each (FR-069).
func (b *Book) landByLand(id string) (leaves.Leaf, bool) {
	out := leaves.Leaf{Title: "One nut, land by land", Kind: compendium.Sourced, Credit: "Names from each law or authority, read 29 December 2026.", Middle: way("The lists", Care, allergyView, "")}
	said := func(name string) string {
		if name == "" {
			return notNamed
		}
		return name
	}
	if id == "" {
		table := leaves.Table{Heads: []string{"Nut"}, Shares: []float64{1.05}, Px: 32, Low: 62, Most: 92}
		for _, l := range b.Laws.Lists {
			table.Heads = append(table.Heads, l.Where)
		}
		table.Shares = append(table.Shares, 1, 1, 1.4, 1.05) // the names of the third list are the longest
		for _, n := range b.Laws.Nuts {
			row := []string{b.lawName(n)}
			for _, name := range n.Names {
				row = append(row, said(name))
			}
			act := leaves.Act{}
			if n.Nut != "" {
				_, nutID := n.Nut.Of()
				act = leaves.To(leaves.At(Care, namedView, nutID))
			}
			table.Rows, table.Acts = append(table.Rows, row), append(table.Acts, act)
		}
		return both(out, table, says("A nut that a list does not name is not said to be safe.")), true
	}
	n := b.lawOf(refer(nut, id))
	if n == nil {
		return leaves.Leaf{}, false
	}
	out.Title = b.lawName(*n) + ", land by land"
	rows := leaves.Table{Heads: []string{"Where", "Its name there", "The law or page"}, Shares: []float64{1, 1.2, 1.8}, Px: 36, Low: 110, Most: 170}
	for i, l := range b.Laws.Lists {
		rows.Rows = append(rows.Rows, []string{l.Where, said(n.Names[i]), l.When})
	}
	blocks := these(rows)
	if n.Note != "" {
		blocks = append(blocks, says(capital(n.Note)+"."))
	}
	blocks = append(blocks, says("Four lists, never one. A nut off a list is not said to be safe."))
	blocks = append(append(blocks, b.pages.Warned("anaphylaxis")...), b.named("The nut", n.Nut)...)
	out.Foot = []leaves.Button{way("All of them", Care, namedView, "")}
	return both(out, blocks...), true
}

// alikes are ten seeds that are not food, each in a red frame (FR-071).
func (b *Book) alikes() leaves.Leaf {
	words := says("None of these ten is a food in InkKernel. Their pages say what they are; no page says how anyone makes one safe. A photograph is no guide for picking.")
	warned := b.pages.Warned("poisoning")
	head := bar("Ten seeds that are not food", "")
	framed := func(across, low int) leaves.Draw { return leaves.Draw{What: b.framed(across), Low: low, Weight: 1} }
	return leaves.Leaf{
		Title: "Look-alikes", Kind: compendium.Sourced, Credit: official + " " + eachOwn, Middle: back(Care), Wide: []leaves.Column{{Share: 1, Blocks: these(head, framed(5, 640), pair(1.2, these(words), warned))}}, Tall: flat(these(head, framed(5, 900), words), warned),
		Foot: []leaves.Button{way("Sweet or horse chestnut?", Care, horseView, ""), way("Apricot kernels", Care, kernelsView, "")},
	}
}

// framed are the ten with their photographs in red frames.
func (b *Book) framed(across int) leaves.Drawing {
	const gap, edge, frame, line, by, air = 14, 4, 8, 36, 40, 18
	return func(r leaves.Room) (out []leaves.Mark) {
		of := b.all(alike)
		rows := (len(of) + across - 1) / across
		wide, high := (r.W-gap*float64(across-1))/float64(across), (r.H-gap*float64(rows-1))/float64(rows)
		names := func(t *almanac.Thing) (name, under []string, deep float64) {
			name, under = r.Broken(t.Name, line, leaves.Bold, wide-2*air), r.Broken(t.Under, smallest, leaves.Slanted, wide-2*air)
			return name, under, float64(by*len(name)+line*len(under)) + air
		}
		words := make([]float64, rows) // the pictures of a row are of one height
		for i, t := range of {
			_, _, deep := names(t)
			words[i/across] = max(words[i/across], deep)
		}
		for i, t := range of {
			x, y, words := (wide+gap)*float64(i%across), (high+gap)*float64(i/across), words[i/across]
			out = append(out, leaves.Poly{At: [][2]float64{{x + edge, y + edge}, {x + wide - edge, y + edge}, {x + wide - edge, y + high - edge}, {x + edge, y + high - edge}, {x + edge, y + edge}}, Edge: frame, Ink: leaves.Red},
				leaves.Photo{Picture: b.pages.Face(t), X: x + air, Y: y + air, W: wide - 2*air, H: high - words - air})
			middle, foot := x+wide/2, y+high-words
			name, under, _ := names(t)
			for _, n := range name {
				foot += by
				out = append(out, word(n, middle, foot-edge, line, leaves.Bold, leaves.Middle, wide-air))
			}
			for _, n := range under {
				foot += line
				out = append(out, word(n, middle, foot-edge, smallest, leaves.Slanted, leaves.Middle, wide-air))
			}
			out = append(out, leaves.Tap{X: x, Y: y, W: wide, H: high, Act: b.pages.Act(refer(alike, t.ID))})
		}
		return out
	}
}

// horse is the sweet chestnut beside the horse chestnut (FR-072).
func (b *Book) horse() leaves.Leaf {
	column := func(n int, t *almanac.Thing, holds string) []leaves.Block {
		return flat(b.shot(horseView, n, 360, 560), these(leaves.Name{Name: t.Name, Under: t.Under, Px: 50}, leaves.Facts{Rows: [][2]string{{"Food", holds}, {familyFact, factOf(t, familyFact)}, {classFact, factOf(t, classFact)}, {homeFact, factOf(t, homeFact)}}}))
	}
	two := pair(1, column(0, b.one(nut, "sweet-chestnut"), "a food"), column(1, b.one(alike, "horse-chestnut"), "not a food"))
	warned := b.pages.Warned("horse-chestnut")
	return b.noted(horseView, leaves.Leaf{
		Title: "Sweet or horse chestnut?", Kind: compendium.Sourced, Credit: b.credited(horseView), Middle: toCare, Wide: []leaves.Column{{Share: 1, Blocks: flat(these(two), warned)}}, Tall: flat(these(two, says(b.of(horseView)...)), warned, b.pages.Warned("poisoning")),
		Foot: []leaves.Button{way("Look-alikes", Care, alikesView, "")},
	})
}

// mould is one mould, what two authorities say of it and the law's limits (FR-073).
func (b *Book) mould() leaves.Leaf {
	seen := pair(1, b.shot(mouldView, 0, 300, 0), b.shot(mouldView, 1, 300, 0))
	seen.Weight = 1
	pictures := these(bar("Aspergillus flavus", "one mould of many"), seen)
	allowed := these(bar("The most the law allows", "µg in a kg, Great Britain"), leaves.Draw{What: b.limits, Low: 330, Most: 560, Weight: .5}, leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: allPoisons, Words: "all aflatoxins together"}, {Fill: red, Words: "aflatoxin B1 alone"}}})
	note := leaves.Note{Words: "A law's limit is for those who sell. Colour does not tell whether there is poison: no page here teaches how to look for it."}
	first, second := b.pages.Warned("mould"), b.pages.Warned("aflatoxin")
	return leaves.Leaf{
		Title: "Mould", Kind: compendium.Sourced, Credit: "British law and FSA: OGL v3.0. FDA: public domain. " + b.credited(mouldView), Middle: back(Care), Wide: []leaves.Column{{Share: 1, Blocks: flat(pictures, first)}, {Share: 1.05, Blocks: flat(allowed, second, these(note))}}, Tall: flat(first, pictures, second, allowed, these(note)),
		Foot: []leaves.Button{way("Small children", Care, childrenView, "")},
	}
}

var allPoisons = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}

func (b *Book) limits(r leaves.Room) (out []leaves.Mark) {
	const left, right, px, drop, edge = 390, 80, 38, 13, 4
	each, top := r.H/float64(len(b.Laws.Limits)), 0.0
	for _, l := range b.Laws.Limits {
		top = max(top, l.All)
	}
	for i, l := range b.Laws.Limits {
		y := each * float64(i)
		out = append(out, word(l.Name, 0, y+each/2+drop, px, leaves.Bold, leaves.Start, left-14))
		for k, v := range []struct {
			of   float64
			fill leaves.Fill
		}{{l.All, allPoisons}, {l.B1, red}} {
			long, at := v.of/top*(r.W-left-right), y+each*(.1+.4*float64(k))
			out = append(out, leaves.Box(left, at, long, each*.38, v.fill, edge), word(leaves.Num(v.of), left+long+12, at+each*.19+drop, 34, leaves.Bold, leaves.Start, right-14))
		}
	}
	return out
}

// cashew is the oil in the shell and what an authority wrote of it (FR-046).
func (b *Book) cashew() leaves.Leaf {
	words := flat(these(says(b.of(cashewView)...)), b.pages.Warned("cashew-shell"), b.named("See also", "nut/cashew", "byproduct/cashew-shell-liquid"))
	return b.noted(cashewView, beside(leaves.Leaf{Title: "The cashew's shell", Kind: compendium.Sourced, Credit: b.credited(cashewView), Middle: toCare}, 1, flat(b.shot(cashewView, 0, 420, 0), b.shot(cashewView, 1, 340, 0)), words))
}

// bitter is what authorities say of apricot kernels and bitter almonds; no page gives a number of kernels (FR-074).
func (b *Book) bitter() leaves.Leaf {
	first, second := b.pages.Warned("apricot-kernels"), b.pages.Warned("bitter-almonds", "poisoning")
	note := leaves.Note{Words: "Each authority speaks for its own land. InkKernel holds no recipe with raw apricot kernels or bitter almonds."}
	return beside(leaves.Leaf{Title: "Apricot kernels, bitter almonds", Kind: compendium.Sourced, Credit: "NHS and FSA: Crown copyright, OGL v3.0. FDA: public domain.", Middle: back(Care), Foot: []leaves.Button{way("Look-alikes", Care, alikesView, "")}}, 1, first,
		flat(second, these(note), b.named("See also", "nut/apricot-kernel", "nut/almond", "molecule/amygdalin")))
}

// standards are what one land's law asks of a food before it may bear a name (FR-069).
func (b *Book) standards() leaves.Leaf {
	part := func(s laws.Standard) []leaves.Block {
		return these(leaves.Name{Name: s.Name, Under: "United States"}, leaves.Facts{Rows: s.Facts}, leaves.Say{Words: partly(s.Words)}, leaves.Note{Words: s.From.Name + "."})
	}
	return beside(leaves.Leaf{Title: "Names in law", Kind: compendium.Sourced, Credit: "Words: US Code of Federal Regulations, edition of 1 April 2025, public domain.", Middle: back(Care), Foot: []leaves.Button{way("Named for allergy", Care, allergyView, "")}}, 1, part(b.Laws.Standards[0]), part(b.Laws.Standards[1]))
}

// partly are the words of a law with "[...]" after each sentence of which only the beginning is shown.
func partly(words []string) (out []string) {
	for _, w := range words {
		if !strings.HasSuffix(w, ".") {
			w += " [...]"
		}
		out = append(out, w)
	}
	return out
}

// children is what the health service says of nuts and small children.
func (b *Book) children() leaves.Leaf {
	return beside(leaves.Leaf{Title: "Small children", Kind: compendium.Sourced, Credit: official, Middle: back(Care), Foot: []leaves.Button{way("Named for allergy", Care, allergyView, "")}}, 1, b.pages.Warned("small-children", "nut-butter"), b.pages.Warned("anaphylaxis", "poisoning"))
}

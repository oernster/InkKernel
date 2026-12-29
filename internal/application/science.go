package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/measured"
)

// The views of Science.
const (
	dryView       = "dry"
	waterView     = "water"
	tailsView     = "tails"
	oilcellView   = "oilcell"
	rancidView    = "rancid"
	roastView     = "roast"
	oiltopView    = "oiltop"
	seleniumView  = "selenium"
	moleculeView  = "molecule"
	moleculesView = "molecules"
	studyView     = "study"
	studiesView   = "studies"
	aboutView     = "about" // the studies of one subject, by its name in the ID
	tableView     = "table"
)

// joinedOnly is said under every dashed line between measured points (FR-021).
const joinedOnly = "The dashed line only joins the points; nothing was measured between them."

// sciencePages are the eight pages of the subject.
var sciencePages = []struct{ view, name, under string }{
	{dryView, "Dry enough to open", "seven batches of pecans"}, {waterView, "How much water, how free", "eight samples on one chart"}, {tailsView, "Three tails", "whose oil bends most"}, {oilcellView, "Oil shut in its cell", "chewed, diced, ground"},
	{rancidView, "How oil goes rancid", "a chain in three steps"}, {roastView, "What the oven does", "before and after"}, {oiltopView, "Oil on top of the butter", "ninety days in a jar"}, {seleniumView, "Nut by nut", "26 Brazil nuts, one element"},
}

// toPage is the way to one of them by its name.
func toPage(view string) leaves.Button {
	i := slices.IndexFunc(sciencePages, func(p struct{ view, name, under string }) bool { return p.view == view })
	return way(sciencePages[i].name, Science, view, "")
}

func (b *Book) science(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	pages := map[string]func() leaves.Leaf{"": b.eightPages, dryView: b.dry, waterView: b.water, tailsView: func() leaves.Leaf { return b.tails(d) }, oilcellView: b.oilcell, rancidView: b.rancid, roastView: b.roast, oiltopView: b.oiltop, seleniumView: b.selenium}
	if page := pages[at.View]; page != nil {
		return page(), true
	}
	switch at.View {
	case moleculesView:
		return b.moleculeList(at.From), true
	case moleculeView:
		return b.molecule(at.ID)
	case studiesView:
		return b.studies("Studies", b.all(study), at.From, back(Science)), true
	case aboutView:
		if of := b.Almanac.Group(study, at.ID); len(of) > 0 {
			return b.studies("Studies: "+low1(at.ID), of, at.From, way("Studies", Science, studiesView, "")), true
		}
	case studyView:
		return b.study(at.ID)
	case tableView:
		return b.tabled(at.ID, at.From)
	}
	return leaves.Leaf{}, false
}

// eightPages is the page Science opens on.
func (b *Book) eightPages() leaves.Leaf {
	rows := leaves.Items{First: 70, Low: 96, Most: 140}
	for i, p := range sciencePages {
		r := row(p.name, p.under, "", leaves.At(Science, p.view, ""))
		r.Before = figure(i + 1)
		rows.Rows = append(rows.Rows, r)
	}
	right := flat(these(bar("Molecules", figure(len(b.all(molecule)))), leaves.Draw{What: tailed(true), Low: 340, Most: 560, Weight: 1}, leaves.Say{Words: b.of(tailsView, "A triglyceride")}),
		these(ways("Look at one", way("Oleic acid", Science, moleculeView, "oleic-acid"), way("Linoleic acid", Science, moleculeView, "linoleic-acid"), way("Vitamin E", Science, moleculeView, "alpha-tocopherol"),
			way("Sucrose", Science, moleculeView, "sucrose"), way("Juglone", Science, moleculeView, "juglone"), way("Hexanal", Science, moleculeView, "hexanal"))))
	out := beside(leaves.Leaf{Title: subjects[Science-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". Papers: " + byTheCC + ", each named on its own page."}, 1.2, these(bar("Eight pages of it", ""), rows), right)
	out.Foot = []leaves.Button{way("Molecules", Science, moleculesView, ""), way("Studies", Science, studiesView, "")}
	return out
}

// paper is what a study is called with its terms.
func (b *Book) paper(id string) string {
	t := b.one(study, id)
	return t.Under + ", " + t.Facts[0].From.Licence
}

// papers are what some studies are called with their terms, said once where these are the same.
func (b *Book) papers(ids ...string) string {
	var names []string
	licence := b.one(study, ids[0]).Facts[0].From.Licence
	for _, id := range ids {
		names = append(names, strings.ReplaceAll(b.one(study, id).Under, " and others", " et al."))
	}
	return strings.Join(names, "; ") + ", " + licence
}

// of1 is a page of one thing with notes to write on it that no article is told of.
func (b *Book) of1(id, name string, out leaves.Leaf) leaves.Leaf {
	out.Matter.Key, out.Matter.Name = topic+"/"+id, name
	return out
}

// studies are papers as rows.
func (b *Book) studies(title string, of []*almanac.Thing, from int, middle leaves.Button) leaves.Leaf {
	l := compendium.List{Title: title, Credit: "Each paper is used on its own terms, which its page names.", Wide: 12, Tall: 14, Middle: middle}
	for _, t := range of {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Under: t.Under, Act: b.pages.Act(refer(study, t.ID))})
	}
	return l.Leaf(from)
}

// shownOf are the pages that draw what a study measured.
var shownOf = map[string][]leaves.Button{
	"shell-forces": {toForce}, "macadamia-shell-layers": {toWall}, "pecan-shelling": {way("Dry enough to open", Science, dryView, "")}, "roast-almond": {way("How much water, how free", Science, waterView, ""), way("What the oven does", Science, roastView, "")},
	"roast-macadamia": {way("How much water, how free", Science, waterView, ""), way("What the oven does", Science, roastView, "")}, "almond-fat-released": {way("Oil shut in its cell", Science, oilcellView, "")}, "almond-oil-bodies": {way("Oil shut in its cell", Science, oilcellView, "")},
	"spread-oil-separation": {way("Oil on top of the butter", Science, oiltopView, "")}, "brazil-nut-by-nut": {way("Nut by nut", Science, seleniumView, "")}, "coconut-shell": {way("Opening a coconut", Cracking, openingView, "")},
}

// study is the page of a paper: how it measured and what of it is kept here (FR-037).
func (b *Book) study(id string) (leaves.Leaf, bool) {
	return b.thing(study, id, b.all(study), func(t *almanac.Thing, p *compendium.Page) {
		p.Credit = "Figures: " + b.paper(id) + "."
		tables := leaves.Items{Low: 74, Most: 110}
		for i, of := range b.tablesOf(id) {
			tables.Rows = append(tables.Rows, row(b.nameOf(of), count(len(of.Rows), "rows"), "", leaves.At(Science, tableView, b.tablesOf(id)[i].ID)))
		}
		p.More = these(bar("Tables of it kept here", figure(len(tables.Rows))), tables)
		if see := shownOf[id]; len(see) > 0 {
			p.More = append(p.More, ways("Drawn in this app", see...))
		}
		p.Foot = []leaves.Button{way("More: "+low1(t.Group), Science, aboutView, t.Group)}
	})
}

func (b *Book) tablesOf(study string) (out []measured.Table) {
	for _, t := range b.Tables {
		if t.Study == study {
			out = append(out, t)
		}
	}
	return out
}

// nameOf is what a table is called: one whose columns take more than a page is told by its part.
func (b *Book) nameOf(t measured.Table) string {
	var parts []string
	for _, o := range b.tablesOf(t.Study) {
		if o.Name == t.Name {
			parts = append(parts, o.ID)
		}
	}
	if len(parts) < 2 {
		return t.Name
	}
	return fmt.Sprintf("%s, part %d of %d", t.Name, slices.Index(parts, t.ID)+1, len(parts))
}

// The sizes of a table's letters: the usual and the least.
const (
	tablePx      = 34
	tableLeastPx = 30
)

// columnShares are how wide the columns of a table are, by their longest words.
func columnShares(t measured.Table) (shares []float64, px int) {
	const longest, air, room, heavy, bold, ten = 26, 3, 76, 15, 12, 10 // in letters; a cell longer than the longest takes two lines
	sum := 0
	for i, head := range t.Heads {
		most := 0
		for _, word := range strings.Fields(head) {
			most = max(most, utf8.RuneCountInString(word)*heavy/ten)
		}
		for _, r := range t.Rows {
			most = max(most, min(utf8.RuneCountInString(r[i]), longest))
			for _, word := range strings.Fields(hyphened(r[i])) {
				letters := utf8.RuneCountInString(word)
				if i == 0 { // names stand in bold letters
					letters = letters * bold / ten
				}
				most = max(most, letters)
			}
		}
		sum += most + air
		shares = append(shares, float64(most+air))
	}
	if sum > room {
		return shares, tableLeastPx
	}
	return shares, tablePx
}

// hyphened is a name of chemistry that is too long for a column, with a place to break it after a hyphen near its middle.
func hyphened(name string) string {
	const longest = 24
	if len(name) <= longest || strings.Contains(name, " ") {
		return name
	}
	at := strings.LastIndex(name[:len(name)*2/3], "-") + 1
	return strings.TrimSpace(name[:at] + " " + name[at:])
}

// tabled is a table of a study as a page.
func (b *Book) tabled(id string, from int) (leaves.Leaf, bool) {
	i := slices.IndexFunc(b.Tables, func(t measured.Table) bool { return t.ID == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	t := b.Tables[i]
	shares, px := columnShares(t)
	each := leaves.Listing{Rows: len(t.Rows), Wide: 11, Tall: 18}
	if px == tableLeastPx {
		each.Wide, each.Tall = 8, 13
	}
	heads := make([]string, len(t.Heads))
	for i, h := range t.Heads {
		heads[i] = strings.ReplaceAll(h, "Ahmad-Aghaei", "Ahmad- Aghaei") // the one word of a head that no column holds
	}
	rows := make([][]string, len(t.Rows))
	for i, r := range t.Rows {
		rows[i] = slices.Clone(r)
		for k, c := range r {
			rows[i][k] = cmp.Or(hyphened(c), "not told")
		}
	}
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(rows), each, from)
		return these(leaves.Table{Heads: heads, Rows: rows[of.From:of.To], Shares: shares, Px: px, Low: 60, Most: 90}, leaves.Note{Words: "The marks of the paper's own tests and notes are left out. What stands after ± is the spread that the page of the study names."})
	}
	return leaves.Leaf{
		Title: b.nameOf(t), Kind: compendium.Measured, Credit: b.one(study, t.Study).Name + ": " + b.paper(t.Study) + ".", Middle: theStudy(t.Study), Listing: each,
		Wide: []leaves.Column{{Share: 1, Blocks: page(each.Wide)}}, Tall: page(each.Tall),
	}, true
}

// toKinds are the ways from a molecule to the page that has to do with it.
var toKinds = map[string]leaves.Button{
	"amygdalin": way("What the authorities say", Care, kernelsView, ""), "aflatoxin-b1": way("Mould", Care, mouldView, ""), "hexanal": way("How oil goes rancid", Science, rancidView, ""),
}

// toThings are the things that have to do with a molecule.
var toThings = map[string][]told.Ref{
	"benzaldehyde": {"nut/almond"}, "juglone": {"nut/black-walnut"}, "caffeine": {"nut/kola-nut"}, "theobromine": {"nut/kola-nut"}, "lauric-acid": {"nut/coconut"}, "palmitoleic-acid": {"nut/macadamia", "study/macadamia-fatty-acids"}, "ellagic-acid": {"nut/persian-walnut"},
	"sotolon": {"nut/persian-walnut", "study/walnut-aroma"}, "5-methylhept-2-en-4-one": {"nut/hazelnut", "study/roast-hazelnut-aroma"}, "2-acetyl-1-pyrroline": {"study/roast-hazelnut-aroma"}, "2-3-diethyl-5-methylpyrazine": {"study/roast-hazelnut-aroma"},
	"3-methylbutanal": {"study/roast-hazelnut-aroma"}, "sucrose": {"study/chestnut-water-sugar"}, "glucose": {"study/chestnut-water-sugar"}, "triolein": {"molecule/oleic-acid", "molecule/glycerol"}, "glycerol": {"molecule/triolein"},
}

func (b *Book) molecule(id string) (leaves.Leaf, bool) {
	t := b.one(molecule, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	m := b.atomsOf(id)
	facts := leaves.Facts{Rows: [][2]string{{"Formula", formula(m.Formula)}}}
	for _, f := range t.Facts {
		facts.Rows = append(facts.Rows, [2]string{f.Name, f.Value})
	}
	to, has := toKinds[id]
	if !has {
		to = toPage(tailsView)
	}
	see := these(ways("See also", to))
	if refs := toThings[id]; len(refs) > 0 {
		see = b.named("See also", refs...)
	}
	words := flat(these(leaves.Name{Name: capital(t.Name), Under: t.Under}, facts, says("The places of its atoms are those PubChem records, laid flat.")), see)
	out := beside(leaves.Leaf{Title: capital(t.Name), Kind: compendium.Sourced, Credit: "Molecule: " + pubchem + "."}, 1.4, these(leaves.Draw{What: b.shape(id), Low: 420, Weight: 1}, atoms(4, signs(m)...)), words)
	like := b.pages.Leaf(compendium.Page{Ref: refer(molecule, id), Thing: t, Beside: compendium.Refs(molecule, b.all(molecule))})
	out.Matter, out.Arrows, out.Before, out.After, out.Middle = like.Matter, like.Arrows, like.Before, like.After, like.Middle
	return out, true
}

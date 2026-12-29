package application

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkkernel/internal/domain/foods"
)

// The views of Kitchen.
const (
	recipeView   = "recipe"
	recipesView  = "recipes"
	ofView       = "of" // the recipes with one nut
	readView     = "read"
	restView     = "rest"
	measuresView = "measures"
	cupsView     = "cups"
)

const cookbooks = "Recipes: Wikibooks, CC BY-SA 4.0; Beeton, Farmer and USDA, public domain."

// notCooked stands in the credit of every recipe (FR-059).
const notCooked = "Not cooked by us."

// The IDs of the lists of recipes: by where they were printed, of a group by its place on the page.
const (
	bySource = "source"
	inGroup  = "group-"
)

// openFirst are the recipes the subject offers to open.
var openFirst = []told.Ref{"recipe/ghraiba-bil-loz-libyan-almond-ghraiba", "recipe/almond-soup", "recipe/kuli-kuli-nigerian-fried-peanut-snack"}

func (b *Book) kitchen(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.recipes(), true
	case recipeView:
		return b.recipe(at.ID, at.From)
	case recipesView:
		return b.recipeList(at.ID, at.From)
	case ofView:
		return b.recipesOf(at.ID, at.From)
	case readView:
		return b.lineByLine(at.ID, at.From)
	case restView:
		return b.rested(at.ID)
	case measuresView:
		return b.measures(), true
	case cupsView:
		return b.cups(at.ID, at.From)
	}
	return leaves.Leaf{}, false
}

// grouped are the groups of the recipes with how many are in each, the largest first.
func (b *Book) grouped() (names []string, many map[string]int) {
	many = map[string]int{}
	for _, r := range b.Almanac.Recipes.All() {
		if many[r.Group]++; many[r.Group] == 1 {
			names = append(names, r.Group)
		}
	}
	slices.SortFunc(names, func(x, y string) int { return cmp.Or(cmp.Compare(many[y], many[x]), cmp.Compare(x, y)) })
	return names, many
}

// severalKinds is what a recipe is of that no one nut leads.
const severalKinds = "several"

// recipes is the page the subject opens on (FR-058).
func (b *Book) recipes() leaves.Leaf {
	all := b.Almanac.Recipes.All()
	names, many := b.grouped()
	groups := leaves.Items{Low: 78, Most: 120}
	for i, name := range names {
		groups.Rows = append(groups.Rows, row(name, "", figure(many[name]), leaves.At(Kitchen, recipesView, inGroup+figure(i))))
	}
	by := map[string]int{}
	var ids []string
	for _, r := range all {
		id := severalKinds
		if r.Of != "" {
			_, id = r.Of.Of()
		}
		if by[id]++; by[id] == 1 {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(x, y string) int { return cmp.Or(cmp.Compare(by[y], by[x]), cmp.Compare(x, y)) })
	var of []across
	for _, id := range ids {
		name := "Several kinds"
		if id != severalKinds {
			name = b.one(nut, id).Name
		}
		of = append(of, across{name: name, said: figure(by[id]), value: float64(by[id]), act: leaves.To(leaves.At(Kitchen, ofView, id))})
	}
	first := these(bar("Recipes", figure(len(all))), groups)
	second := these(bar("By nut", ""), barred{left: 300, right: 120, top: float64(by[ids[0]]), fill: orange, low: 48, most: 62, weight: 1}.of(of), says("InkKernel has cooked none of them. Each keeps the words of its cook, with its own page named."))
	see := b.named("Open one", openFirst...)
	out := leaves.Leaf{
		Title: subjects[Kitchen-1], Kind: compendium.Sourced, Credit: cookbooks, Tall: flat(first, second, see),
		Foot: []leaves.Button{way("A cup of nuts", Kitchen, measuresView, ""), way("Another number", Laboratory, scaleView, ""), way("Find a recipe", Kitchen, recipesView, ""), way("By source", Kitchen, recipesView, bySource)},
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: append(first, says(readTwice))}, {Share: 1, Blocks: flat(second, see)}}
	return out
}

func (b *Book) listOf(title string, of []*almanac.Recipe, from int, back leaves.Button, over ...leaves.Block) leaves.Leaf {
	return compendium.List{Title: title, Credit: cookbooks, Rows: b.pages.RecipeRows(of), Wide: listWide, Tall: listTall, Over: over, Middle: back}.Leaf(from)
}

// recipeList is all the recipes, by name or by where they were printed, those of a group or those with marzipan.
func (b *Book) recipeList(id string, from int) (leaves.Leaf, bool) {
	all := b.Almanac.Recipes.Where(func(*almanac.Recipe) bool { return true })
	slices.SortStableFunc(all, func(x, y *almanac.Recipe) int { return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)) })
	switch id {
	case "":
		return b.listOf("Recipes by name", all, from, back(Kitchen)), true
	case bySource:
		slices.SortStableFunc(all, func(x, y *almanac.Recipe) int { return cmp.Compare(x.Book, y.Book) })
		return b.listOf("Recipes by source", all, from, back(Kitchen)), true
	case marzipanView:
		return b.listOf("Recipes with marzipan", slices.DeleteFunc(all, func(r *almanac.Recipe) bool { return !pasted(r) }), from, way("Marzipan", Making, marzipanView, "")), true
	}
	names, _ := b.grouped()
	i, err := strconv.Atoi(strings.TrimPrefix(id, inGroup))
	if err != nil || i < 0 || i >= len(names) {
		return leaves.Leaf{}, false
	}
	return b.listOf(names[i], slices.DeleteFunc(all, func(r *almanac.Recipe) bool { return r.Group != names[i] }), from, back(Kitchen)), true
}

// pasted says that marzipan or almond paste goes into a recipe.
func pasted(r *almanac.Recipe) bool {
	return slices.ContainsFunc(r.Amounts, func(a string) bool {
		a = strings.ToLower(a)
		return strings.Contains(a, "marzipan") || strings.Contains(a, "almond paste")
	})
}

// recipesOf are the recipes with one nut.
func (b *Book) recipesOf(id string, from int) (leaves.Leaf, bool) {
	if id == severalKinds {
		of := b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool { return r.Of == "" })
		return b.listOf("Recipes: several kinds", of, from, back(Kitchen)), true
	}
	of := b.Almanac.Making(refer(nut, id))
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	return b.listOf("Recipes: "+low1(b.one(nut, id).Name), of, from, back(Kitchen), b.pages.See("The nut", refer(nut, id))...), true
}

// recipe is the page of one, with the ways to its allergens, to what it rests on and to it made for more (FR-059).
func (b *Book) recipe(id string, from int) (leaves.Leaf, bool) {
	foot := []leaves.Button{way("Allergens", Kitchen, readView, id)}
	for i, r := range b.pages.Scales() {
		if r.ID == id {
			foot = append(foot, leaves.Button{Label: "Another number", Act: leaves.To(leaves.At(Laboratory, scaleView, ""), leaves.Preset{Dial: scaleDial, To: i})})
		}
	}
	of, has := b.pages.Recipe(id, from, foot...)
	if has {
		of.Credit = strings.TrimSpace(of.Credit + " " + notCooked)
	}
	return of, has
}

// measures is what a cup of a nut weighs, whole or cut up (FR-064).
func (b *Book) measures() leaves.Leaf {
	whole := b.Larder.Cuts[0].Forms
	most := whole[0]
	least := slices.MinFunc(whole, func(x, y foods.Form) int { return cmp.Compare(x.Grams, y.Grams) })
	name := low1(b.Larder.Cuts[0].Name)
	words := these(leaves.Name{Name: capital(most.Name) + " weighs most", Under: fmt.Sprintf("of the %s's %d cuts", name, len(whole))},
		says(fmt.Sprintf("A cup of %s %ss weighs %s g; a cup of %s ones %s g. Ask how they were cut before a cup is turned into grams.", most.Name, name, leaves.Num(most.Grams), least.Name, leaves.Num(least.Grams))),
		leaves.Facts{Rows: [][2]string{{"Measures held", figure(len(b.Larder.Cups))}, {"The cup", "of the American tables"}}}, says("Where a table has no figure for a cut, InkKernel gives none."),
		ways("See also", way("Oven temperature", Laboratory, tempsView, ""), b.go1("nut/almond"), b.go1("nut/hazelnut")))
	draw := func(low int) []leaves.Block {
		return these(bar("One cup, grams of kernel", ""), leaves.Draw{What: b.inCups, Low: low, Weight: 1})
	}
	return leaves.Leaf{
		Title: "A cup of nuts", Kind: compendium.Measured, Credit: usda + ": grams of the measures in the table.", Middle: back(Kitchen), Wide: []leaves.Column{{Share: 1.7, Blocks: draw(860)}, {Share: 1, Blocks: words}}, Tall: flat(draw(780), words),
		Foot: []leaves.Button{way("Every measure", Kitchen, cupsView, ""), way("Butters and oils", Kitchen, cupsView, buttered)},
	}
}

// go1 is the way to a thing by its Ref.
func (b *Book) go1(ref told.Ref) leaves.Button {
	return leaves.Button{Label: b.Almanac.One(ref).Name, Act: b.pages.Act(ref)}
}

// inCups is a bar for a cup of each nut in each form.
func (b *Book) inCups(r leaves.Room) (out []leaves.Mark) {
	const left, right, apart, px, drop, edge = 460, 130, 26, 38, 13, 4
	fills := []leaves.Fill{{Hue: leaves.Orange, Pattern: "up"}, cyan, carbFill, yellow}
	rows, top := 0, 0.0
	for _, c := range b.Larder.Cuts {
		rows += len(c.Forms)
		for _, f := range c.Forms {
			top = max(top, f.Grams)
		}
	}
	each := (r.H - float64(len(b.Larder.Cuts)-1)*apart) / float64(rows)
	y := 0.0
	for i, c := range b.Larder.Cuts {
		out = append(out, word(c.Name, 0, y+each/2+drop, px+2, leaves.Bold, leaves.Start, left/2))
		for _, f := range c.Forms {
			long := f.Grams / top * (r.W - left - right)
			out = append(out, word(f.Name, left-20, y+each/2+drop, px-2, leaves.Plain, leaves.End, left/2), leaves.Box(left, y+each*.14, long, each*.72, fills[i%len(fills)], edge), word(leaves.Num(f.Grams)+" g", left+long+14, y+each/2+drop, px, leaves.Bold, leaves.Start, right-14))
			y += each
		}
		y += apart
	}
	return out
}

// buttered is the ID of the list of the measures of butters and oils alone.
const buttered = "butters-and-oils"

// cups are the measures that the American table prints, each with what it weighs (FR-064).
func (b *Book) cups(id string, from int) (leaves.Leaf, bool) {
	const wide, tall = 13, 19
	of, title := b.Larder.Cups, "Every measure"
	if id == buttered {
		title = "Butters and oils"
		of = slices.DeleteFunc(slices.Clone(of), func(c foods.Cup) bool {
			name := strings.ToLower(c.Name)
			return !strings.Contains(name, "butter,") && !strings.HasPrefix(name, "oil,")
		})
	} else if id != "" {
		return leaves.Leaf{}, false
	}
	page := func(each int) []leaves.Block {
		p := leaves.PartOf(len(of), each, from)
		table := leaves.Table{Heads: []string{"Food, as the table names it", "Measure", "Grams"}, Shares: []float64{2.6, 1.3, .45}, Px: 34, Low: 56, Most: 84}
		for _, c := range of[p.From:p.To] {
			name, _, _ := strings.Cut(c.Name, " (Includes")
			table.Rows = append(table.Rows, []string{strings.TrimPrefix(name, "Nuts, "), leaves.Num(c.Amount) + " " + c.Measure, leaves.Num(c.Grams)})
		}
		return these(bar(fmt.Sprintf("%d to %d of %d", p.From+1, p.To, len(of)), "grams"), table)
	}
	return leaves.Leaf{
		Title: title, Kind: compendium.Measured, Credit: usda + ".", Middle: way("A cup of nuts", Kitchen, measuresView, ""), Listing: leaves.Listing{Rows: len(of), Wide: wide, Tall: tall}, Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}, true
}

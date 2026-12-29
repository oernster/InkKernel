package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/kitchen"

	"inkkernel/internal/domain/tools"
)

// The views of the Laboratory.
const (
	shareView   = "share"
	sharesView  = "shares"
	buyView     = "buy"
	leverView   = "lever"
	pointView   = "point"
	dryingView  = "drying"
	scaleView   = "scale"
	scalesView  = "scales"
	tempsView   = "temperature"
	landView    = "land"
	soundSuffix = ".sound" // the dial that keeps the last setting that gave a result
)

// The dials of the tools.
const (
	inShellDial  = "share.nuts"
	kernelsDial  = "share.kernels"
	shellDial    = "share.shell"
	wantedDial   = "buy.wanted"
	percentDial  = "buy.share"
	sharesDial   = "buy.table"
	handDial     = "lever.hand"
	nutDial      = "lever.nut"
	squeezeDial  = "lever.squeeze"
	forceDial    = "point.force"
	plateDial    = "point.plate"
	pointDial    = "point.point"
	startDial    = "drying.start"
	beforeDial   = "drying.before"
	afterDial    = "drying.after"
	scaleDial    = "scale.recipe"
	writtenDial  = "scale.written"
	wantDial     = "scale.want"
	fahrenDial   = "temps.fahrenheit"
	celsiusDial  = "temps.celsius"
	ounceDial    = "temps.ounces"
	gramDial     = "temps.grams"
	warmDial     = "temps.warm"  // 1 where Celsius is set
	heavyDial    = "temps.heavy" // 1 where grams are set
	hectareDial  = "land.yield"
	landDial     = "land.area"
	tenth        = 10
	quarterOunce = 4
	half         = 2
)

// asked reads a setting in its unit.
type asked func(dial string) float64

// tried are the dials of each tool with what it refuses of them.
var tried = map[string]struct {
	dials []string
	try   func(asked) tools.Refusal
}{
	shareView: {[]string{inShellDial, kernelsDial, shellDial}, func(v asked) tools.Refusal {
		_, no := tools.Edible(v(inShellDial), v(kernelsDial), v(shellDial))
		return no
	}},
	buyView: {[]string{wantedDial, percentDial}, func(v asked) tools.Refusal {
		_, no := tools.ToCrack(v(wantedDial), v(percentDial))
		return no
	}},
	leverView: {[]string{handDial, nutDial, squeezeDial}, func(v asked) tools.Refusal {
		_, no := tools.Lever(v(handDial), v(nutDial), v(squeezeDial))
		return no
	}},
	pointView: {[]string{forceDial, plateDial, pointDial}, func(v asked) tools.Refusal {
		if _, no := tools.Pressure(v(forceDial), v(plateDial), tools.Plate); no.Is() {
			return no
		}
		_, no := tools.Pressure(v(forceDial), v(pointDial), tools.Point)
		return no
	}},
	dryingView: {[]string{startDial, beforeDial, afterDial}, func(v asked) tools.Refusal {
		_, no := tools.Drying(v(startDial), v(beforeDial), v(afterDial))
		return no
	}},
	scaleView: {[]string{writtenDial, wantDial}, func(v asked) tools.Refusal {
		_, no := tools.Times(v(writtenDial), v(wantDial))
		return no
	}},
	tempsView: {[]string{fahrenDial, celsiusDial, ounceDial, gramDial}, func(v asked) tools.Refusal {
		return firstOf(tools.Cold(kitchen.Celsius(v(fahrenDial)), tools.Fahrenheit), tools.Cold(v(celsiusDial), tools.Celsius), tools.Weight(v(ounceDial), tools.Ounces), tools.Weight(v(gramDial), tools.Grams))
	}},
	landView: {[]string{hectareDial, landDial}, func(v asked) tools.Refusal {
		_, no := tools.Harvest(v(hectareDial), v(landDial))
		return no
	}},
}

func firstOf(of ...tools.Refusal) tools.Refusal {
	for _, no := range of {
		if no.Is() {
			return no
		}
	}
	return tools.Refusal{}
}

// toolsRack is the dials of the tools, each a step past what it can work with, so that the tool can say why, with
// one more for each that keeps the last setting that gave a result (FR-081, FR-082).
func (b *Book) toolsRack(r dials.Rack) {
	const grams = 100_000
	one := func(least, first, most int, taps ...[2]int) dials.Dial {
		return dials.Dial{Least: least, First: first, Most: most, Per: 1, Taps: append(taps, [2]int{most, 5})}
	}
	in := func(per float64, d dials.Dial) dials.Dial {
		d.Per = per
		return d
	}
	mass := func(first int) dials.Dial {
		return dials.Dial{First: first, Most: grams, Per: 1, Taps: append(slices.Clone(compendium.ByWeight), [2]int{grams, 1000})}
	}
	r[inShellDial], r[kernelsDial], r[shellDial] = mass(250), mass(100), mass(142)
	r[wantedDial] = one(1, 200, 10_000, [2]int{100, 5}, [2]int{1000, 10}, [2]int{10_000, 100})
	r[percentDial] = in(tenth, one(0, 400, 1050, [2]int{20, 5}, [2]int{1050, 10}))
	r[sharesDial] = upTo(len(b.Larder.Shares) - 1)
	r[sharesDial] = opening(r[sharesDial], b.openShare())
	r[handDial], r[nutDial] = one(0, 150, 1000), one(0, 30, 1000, [2]int{50, 1})
	r[squeezeDial] = in(half, one(-1, 4, 100, [2]int{100, 1}))
	r[forceDial] = one(0, 100, 10_000, [2]int{100, 5}, [2]int{1000, 20}, [2]int{10_000, 200})
	area := [][2]int{{20, 1}, {100, 5}, {1000, 50}, {10_000, 500}, {100_000, 5000}}
	r[plateDial], r[pointDial] = in(tenth, one(0, 500, 100_000, area...)), in(tenth, one(0, 20, 100_000, area...))
	r[startDial] = mass(1000)
	r[beforeDial], r[afterDial] = in(tenth, one(0, 250, 1000)), in(tenth, one(0, 50, 1000))
	r[scaleDial] = b.firstRecipe()
	r[writtenDial], r[wantDial] = one(0, 24, 500, [2]int{60, 1}), one(1, 36, 500, [2]int{60, 1})
	r[fahrenDial], r[celsiusDial] = one(-460, 350, 1000), one(-274, 175, 540, [2]int{-250, 1})
	r[ounceDial] = in(quarterOunce, one(-1, 29, 4000, [2]int{80, 1}, [2]int{4000, 20}))
	r[gramDial] = one(-1, 200, 28_000, [2]int{20, 1}, [2]int{500, 5}, [2]int{28_000, 50})
	r[warmDial], r[heavyDial] = upTo(1), upTo(1)
	r[hectareDial] = one(-50, 2000, 50_000, [2]int{50_000, 50})
	r[landDial] = in(half, one(-1, 25, 200_000, [2]int{100, 1}, [2]int{2000, 20}, [2]int{200_000, 1000}))
	for _, t := range tried {
		for _, d := range t.dials {
			r[d+soundSuffix] = r[d]
		}
	}
}

// opening is a dial that stands elsewhere at first.
func opening(d dials.Dial, first int) dials.Dial {
	d.First = first
	return d
}

// kept keeps the settings of a tool whenever they give a result, so that the last sound one still shows once a setting
// is refused (FR-082).
func (b *Book) kept(set dials.Set, turned string) dials.Set {
	for _, t := range tried {
		if !slices.Contains(t.dials, turned) {
			continue
		}
		rack := b.Rack()
		if t.try(func(d string) float64 { return rack.In(set, d) }).Is() {
			return set
		}
		for _, d := range t.dials {
			set = rack.With(set, d+soundSuffix, rack.At(set, d))
		}
	}
	return set
}

// toolCards are the eight tools: the name, a few words, the page and its sign.
var toolCards = []struct {
	name, under, view string
	draw              leaves.Drawing
}{
	{"Edible share", "kernel, shell and the rest", shareView, signShare}, {"How much to crack", "for the kernels you want", buyView, signBasket}, {"Lever tool", "the hand's push, multiplied", leverView, signLever}, {"Point and plate", "one force, two spots", pointView, signPoint},
	{"Weight after drying", "when water leaves", dryingView, signDrying}, {"Another number", "a recipe made larger", scaleView, signBatch}, {"Oven temperature", "and ounces to grams", tempsView, signWarm}, {"Harvest from land", "tonnes in the shell", landView, signField},
}

func (b *Book) laboratory(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.eightTools(), true
	case sharesView:
		return b.shares(at.From), true
	case scalesView:
		return b.scales(at.From, d), true
	}
	build, has := map[string]func(*worked){
		shareView: b.share, buyView: b.buy, leverView: b.lever, pointView: b.point, dryingView: b.drying, scaleView: b.scale, tempsView: b.temps, landView: b.land,
	}[at.View]
	if !has {
		return leaves.Leaf{}, false
	}
	return b.worked(at.View, d, build), true
}

func (b *Book) eightTools() leaves.Leaf {
	var cards []leaves.Card
	for _, t := range toolCards {
		cards = append(cards, leaves.Card{Name: t.name, Under: []string{t.under}, Draw: t.draw, Act: leaves.To(leaves.At(Laboratory, t.view, ""))})
	}
	grid := func(across, px int) []leaves.Block {
		return these(leaves.Grid{Cards: cards, Across: across, Gap: 14, Px: px, Low: 260})
	}
	return leaves.Leaf{
		Title: subjects[Laboratory-1], Kind: compendium.WorkedOut, Credit: "Eight tools, 11 pieces of arithmetic, on figures you set. None says what is safe or what to eat.",
		Wide: []leaves.Column{{Share: 1, Blocks: grid(4, 42)}}, Tall: grid(2, 44), Foot: []leaves.Button{way("Shares in food tables", Laboratory, sharesView, ""), way("Choose a recipe", Laboratory, scalesView, "")},
	}
}

// worked is the page of a tool as it is put together. v reads the settings that the result stands on: those that show,
// else the last that were sound.
type worked struct {
	d             leaves.Reckoner
	v             asked
	title, credit string
	set           [][]leaves.Setting
	results       []leaves.Block
	head          string
	draw          leaves.Drawing
	low           int
	below         []leaves.Block
	table         []leaves.Block // of a recipe
	apart, long   bool           // it has a column of its own beside; it leaves no room for the drawing over it
	foot          []leaves.Button
	resets        []string
}

// dial is a setting with its unit and its limits in words.
func (w *worked) dial(name, label, limits string, said func(float64) string) leaves.Setting {
	s := w.d.Setting(name, label, said)
	s.Limits = limits
	return s
}

// worked is the page of a tool. A setting that it cannot work with is named with why, over the last sound result.
func (b *Book) worked(view string, d leaves.Reckoner, build func(*worked)) leaves.Leaf {
	t := tried[view]
	w := &worked{d: d, v: d.In, low: 480}
	no := t.try(d.In)
	if no.Is() {
		w.v = func(dial string) float64 { return d.In(dial + soundSuffix) }
	}
	build(w)
	settings := leaves.Settings{Rows: w.set}
	results := w.results
	if no.Is() {
		results = append(these(leaves.Warn{Title: no.Setting + ": no result", Words: no.Why, Whose: "Below is the last result that could be worked out."}), results...)
	}
	resets := append(slices.Clone(t.dials), w.resets...)
	for _, d := range t.dials {
		resets = append(resets, d+soundSuffix)
	}
	picture := these(bar(w.head, ""), leaves.Draw{What: w.draw, Low: w.low, Weight: 1})
	first, second, over := flat(these(settings), results, w.below), picture, picture
	if w.apart {
		first, second = flat(these(settings), results, picture, w.below), w.table
	}
	under := w.below
	if w.long {
		over = nil
		if no.Is() { // what is wrong takes the room of what is always true
			under = nil
		}
	}
	return leaves.Leaf{
		Title: w.title, Kind: compendium.WorkedOut, Credit: w.credit, Middle: compendium.Lab(Laboratory), Wide: []leaves.Column{{Share: 1, Blocks: first}, {Share: 1.15, Blocks: second}}, Tall: flat(these(settings), results, over, w.table, under),
		Foot: append(w.foot, leaves.Button{Label: compendium.StartAgain, Act: leaves.Reset(resets...)}),
	}
}

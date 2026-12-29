package application

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/harvests"

	"inkkernel/internal/domain/crops"
)

// The dials of the harvests: the crop and the year.
const (
	cropDial = "world.crop"
	yearDial = "world.year"
)

// firstCrop is the crop that the page opens with.
const firstCrop = "hazelnut"

// estimated is the fill of a figure that no land gave FAO as its own.
var estimated = leaves.Fill{Hue: leaves.White, Pattern: "up"}

const notOfficial = "estimated, worked out or from another body"

// span is the first year and the last that FAO counts any of the crops in.
func (b *Book) span() (first, last int) {
	for _, c := range b.Crops {
		from, to := c.Span()
		if first == 0 || from < first {
			first = from
		}
		last = max(last, to)
	}
	return first, last
}

// worldSettled keeps the year within the years of the crop that was chosen.
func (b *Book) worldSettled(set dials.Set, turned string) dials.Set {
	if turned != cropDial && turned != yearDial {
		return set
	}
	rack := b.Rack()
	_, last := b.Crops[rack.At(set, cropDial)].Span()
	if rack.At(set, yearDial) > last {
		return rack.With(set, yearDial, last)
	}
	return set
}

func asYear(v float64) string { return strconv.Itoa(int(v)) }

// million is the number of tonnes from which a chart is told in millions of them.
const million = 1e6

// tonnes is a harvest in whole tonnes: FAO's hundredths tell nothing.
func tonnes(f crops.Figure) string {
	const large = 100
	if f.Value >= large {
		return leaves.Exact(math.Round(f.Value))
	}
	return leaves.Exact(f.Value)
}

// harvest is what the world gathered of a crop year by year and which lands gave most (FR-049).
func (b *Book) harvest(d leaves.Reckoner) leaves.Leaf {
	const most, hue = 7, leaves.Green
	c := b.Crops[d.At(cropDial)]
	first, last := c.Span()
	world := c.One(crops.World)
	var years []leaves.Year
	unit, each := "tonnes", 1.0
	if world.In(last).Harvest.Value >= million {
		unit, each = "million tonnes", million
	}
	for y := first; y <= last; y++ {
		if f := world.In(y).Harvest; f.Known {
			years = append(years, leaves.Year{Year: y, Value: f.Value / each, Estimate: f.Flag != harvests.Official})
		}
	}
	name := low1(c.Name)
	left := these(bar(c.Name+", the world", unit), leaves.Draw{What: leaves.Years(years, hue, first, last), Low: 460, Weight: 1},
		says(fmt.Sprintf("In %d the world gave %s tonnes; in %d it gave %s. FAO counts them as: %s.", first, tonnes(world.In(first).Harvest), last, tonnes(world.In(last).Harvest), low1(c.Item))),
		leaves.Note{Words: "A total for the world adds official figures and estimates. China is the mainland alone. A land that no longer is has its own row."})
	grown := c.Grown(last)
	grown = grown[:min(most, len(grown))]
	rows := make([]across, len(grown))
	for i, r := range grown {
		fill := green
		if r.Harvest.Flag != harvests.Official {
			fill = estimated
		}
		rows[i] = across{name: r.Land.Name, said: tonnes(r.Harvest), value: r.Harvest.Value, fill: &fill}
	}
	lands := map[bool]string{true: "The lands that gave most", false: "Every land that gave any"}[len(c.Grown(last)) > most]
	right := these(bar(lands, fmt.Sprintf("%d, tonnes", last)), barred{left: 340, right: 250, top: grown[0].Harvest.Value, low: 58, most: 100, weight: 1}.of(rows), leaves.Key{Rows: []leaves.Keyed{{Fill: green, Words: "official figure"}, {Fill: estimated, Words: notOfficial}}})
	see := []leaves.Button{way("Harvest from land", Laboratory, landView, "")}
	for _, ref := range c.See {
		if to, has := b.pages.Link(ref); has {
			see = append(see, leaves.Button{Label: b.Almanac.One(ref).Name, Act: leaves.To(to.Link)})
		}
	}
	out := beside(leaves.Leaf{Title: "Harvests", Kind: compendium.Measured, Credit: fao + ". Tonnes of " + name + ".", Middle: back(World)}, 1.4, left, append(right, ways("See also", see...)))
	out.Foot = []leaves.Button{way("Every land", World, landsView, ""), way("Another crop", World, cropsView, "")}
	return out
}

// lands is every land that gathered a crop in a year with how FAO came by the figure.
func (b *Book) lands(from int, d leaves.Reckoner) leaves.Leaf {
	const wide, tall = 11, 18
	c, year := b.Crops[d.At(cropDial)], d.At(yearDial)
	first, last := c.Span()
	year = min(max(year, first), last)
	grown := c.Grown(year)
	dial := d.Setting(yearDial, "Year", asYear)
	dial.Value, dial.Limits = figure(year), fmt.Sprintf("%d to %d", first, last)
	if year == last {
		dial.More = leaves.Act{}
	}
	kg := func(f crops.Figure) string {
		if !f.Known {
			return notKnown
		}
		return leaves.Num(math.Round(f.Value))
	}
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(grown), each, from)
		table := leaves.Table{Heads: []string{"Land", "Tonnes", "How FAO came by it", "Hectares", "kg per hectare"}, Shares: []float64{1.25, .9, 1.1, .85, .9}, Px: 34, Low: 56, Most: 84}
		for _, r := range grown[of.From:of.To] {
			table.Rows = append(table.Rows, []string{r.Land.Name, tonnes(r.Harvest), r.Harvest.Flag.Said(), kg(r.Area), kg(r.Yield)})
		}
		return these(leaves.Settings{Rows: [][]leaves.Setting{{dial}}}, bar(fmt.Sprintf("%s, %d", c.Name, year), count(len(grown), "lands")), table)
	}
	return leaves.Leaf{
		Title: "Every land", Kind: compendium.Measured, Credit: fao + ". Counted as: " + low1(c.Item) + ".", Middle: way("Harvests", World, harvestView, ""), Listing: leaves.Listing{Rows: len(grown), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall), Foot: []leaves.Button{way("Another crop", World, cropsView, "")},
	}
}

// choice are the crops that FAO counts.
func (b *Book) choice(from int) leaves.Leaf {
	l := compendium.List{Title: "Crops that FAO counts", Kind: compendium.Measured, Credit: fao + ".", Wide: listWide + 4, Tall: listTall + 4, Middle: way("Harvests", World, harvestView, "")}
	for i, c := range b.Crops {
		_, last := c.Span()
		l.Rows = append(l.Rows, leaves.Item{Name: c.Name, Under: fmt.Sprintf("%s t in %d", tonnes(c.One(crops.World).In(last).Harvest), last), Act: leaves.To(leaves.At(World, harvestView, ""), leaves.Preset{Dial: cropDial, To: i})})
	}
	slices.SortStableFunc(l.Rows, func(x, y leaves.Item) int { return strings.Compare(x.Name, y.Name) })
	return l.Leaf(from)
}

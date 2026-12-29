package application

import (
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/kitchen"

	"inkkernel/internal/domain/tools"
)

var (
	asMillimetres = leaves.With("mm")
	asNewtons     = leaves.With("N")
	asArea        = leaves.With("mm²")
	asPressure    = leaves.With("MPa")
)

// lever is Lever tool: how a nutcracker multiplies a push (FR-035, FR-081 to FR-083).
func (b *Book) lever(w *worked) {
	w.title, w.credit = "Lever tool", "Advantage = hinge to hand ÷ hinge to nut. Stiff arms, no friction."
	w.set = [][]leaves.Setting{{w.dial(handDial, tools.ToHand, "1 to 1,000 mm", asMillimetres)}, {w.dial(nutDial, tools.ToNut, "1 to 1,000 mm", asMillimetres)}, {w.dial(squeezeDial, tools.Squeeze, "0 to 50 mm", asMillimetres)}}
	hand, nut, squeeze := w.v(handDial), w.v(nutDial), w.v(squeezeDial)
	of, _ := tools.Lever(hand, nut, squeeze)
	w.results = these(leaves.Big{Label: "Your push, multiplied", Value: leaves.Num(of.Times) + " times"}, leaves.Big{Label: "Your hand moves", Value: asMillimetres(of.Travel), Fill: leaves.Cyan})
	w.head, w.draw, w.low = "Both arms start at the hinge", arms(hand, nut), 540
	w.below = these(says("With the hand nearer than the nut the push is made smaller. No page says what force a nut needs of a hand."))
	w.foot = []leaves.Button{toForce}
}

// arms are the two arms of a nutcracker from its hinge, the nut and the hand where they were set.
func arms(hand, nut float64) leaves.Drawing {
	const side, foot, shaft, head, gap, px = 60, 150, 90, 34, 14, 36
	return func(r leaves.Room) (out []leaves.Mark) {
		long := max(hand, nut)
		scale := (r.W - 2*side) / (long * 1.08)
		hinge, middle := float64(side), (r.H-foot)/2
		size := min(max(nut*scale*.42, 16), (middle-shaft-head-30)*.75)
		at := func(mm float64) float64 { return hinge + mm*scale }
		open := func(x float64) float64 {
			return min(size, size*(x-hinge)/max(at(nut)-hinge, 1)) + max(x-at(nut), 0)*.06
		}
		out = append(out, leaves.Disc{X: at(nut), Y: middle, R: size, Fill: yellow, Edge: inner})
		for _, d := range []float64{-1, 1} {
			tip := at(long * 1.06)
			out = append(out, leaves.Poly{At: [][2]float64{{hinge, middle}, {at(nut), middle + d*(size+8)}, {tip, middle + d*(open(tip)+8)}}, Edge: 16})
		}
		out = append(out, leaves.Disc{X: hinge, Y: middle, R: 18, Fill: white, Edge: 7})
		for _, d := range []float64{-1, 1} {
			h, n := at(hand), at(nut)
			y, z := middle+d*(open(h)+22), middle+d*(size+22)
			out = append(out, arrow([][2]float64{{h, y + d*(shaft+head)}, {h, y}}, leaves.Red, 12)...)
			out = append(out, arrow([][2]float64{{n, z + d*(shaft+head)}, {n, z}}, leaves.Red, 26)...)
		}
		for i, m := range []struct {
			mm   float64
			said string
		}{{nut, "hinge to nut: "}, {hand, "hinge to hand: "}} {
			y := r.H - foot + 20 + 76*float64(i)
			out = append(out, leaves.Line(hinge, y, at(m.mm), y, inner, leaves.Black), leaves.Line(hinge, y-gap, hinge, y+gap, inner, leaves.Black), leaves.Line(at(m.mm), y-gap, at(m.mm), y+gap, inner, leaves.Black), word(m.said+asMillimetres(m.mm), hinge+10, y+44, px, leaves.Bold, leaves.Start, r.W-side))
		}
		return append(out, leaves.Line(hinge, middle+24, hinge, r.H-foot+96, 3, leaves.Grey))
	}
}

// point is Point and plate: one force on two spots (FR-081 to FR-083).
func (b *Book) point(w *worked) {
	w.title, w.credit = "Point and plate", "Pressure = force ÷ area. 1 N on 1 mm² is 1 MPa."
	w.set = [][]leaves.Setting{{w.dial(forceDial, tools.Force, "0 to 10,000 N", asNewtons)}, {w.dial(plateDial, tools.Plate, "0.1 to 10,000 mm²", asArea)}, {w.dial(pointDial, tools.Point, "0.1 to 10,000 mm²", asArea)}}
	force, plate, point := w.v(forceDial), w.v(plateDial), w.v(pointDial)
	wide, _ := tools.Pressure(force, plate, tools.Plate)
	sharp, _ := tools.Pressure(force, point, tools.Point)
	w.results = these(leaves.Big{Label: "On the plate", Value: asPressure(wide)}, leaves.Big{Label: "On the point", Value: asPressure(sharp), Fill: leaves.Orange})
	w.head, w.draw, w.low = "One force on two spots", twoSpots(force, plate, point, wide, sharp), 540
	words := "The same push is as hard on the shell where the spot is as large."
	if plate > point {
		words = "The same push is " + leaves.Num(plate/point) + " times as hard on the shell where the spot is as many times as small."
	}
	w.below = these(says(words + " The areas are yours, not a tool's."))
	w.foot = []leaves.Button{toLever}
}

func twoSpots(force, plate, point, onPlate, onPoint float64) leaves.Drawing {
	const foot, block, least, widest = 150, 150, 14, 260
	return func(r leaves.Room) (out []leaves.Mark) {
		for i, s := range []struct{ area, press float64 }{{plate, onPlate}, {point, onPoint}} {
			x, top := r.W*(.26+.49*float64(i)), r.H*.22
			wide := max(widest*math.Sqrt(s.area/max(plate, point)), least)
			out = append(out, word(asNewtons(force), x, 34, 40, leaves.Bold, leaves.Middle, r.W*.4))
			out = append(out, arrow([][2]float64{{x, 50}, {x, top - 14}}, leaves.Red, 18)...)
			base := r.H * .56
			out = append(out, filled([][2]float64{{x - block, top}, {x + block, top}, {x + block, top + 60}, {x + wide/2, base}, {x - wide/2, base}, {x - block, top + 60}, {x - block, top}}, shellF, 6),
				leaves.Box(x-block-40, base, 2*block+80, r.H-foot-base, leaves.Fill{Hue: leaves.Orange, Pattern: "dots"}, 6), word("on "+asArea(s.area), x, r.H-foot+50, 38, leaves.Plain, leaves.Middle, r.W*.44), word(asPressure(s.press), x, r.H-24, 54, leaves.Bold, leaves.Middle, r.W*.44))
		}
		return out
	}
}

// temps is Oven temperature: two scales on one tube and ounces beside grams (FR-081 to FR-084).
func (b *Book) temps(w *worked) {
	w.title, w.credit = "Oven temperature", "°C = (°F - 32) × 5 ÷ 9. 1 oz = 28.349523125 g, exactly."
	asF, asC, asOunces := near("°F"), near("°C"), near("oz")
	warm := w.dial(fahrenDial, tools.Fahrenheit, "-459 to 1,000 °F", asF)
	f := w.v(fahrenDial)
	c := kitchen.Celsius(f)
	result, other := leaves.Big{Label: tools.Celsius, Value: asC(c)}, leaves.Button{Label: "Set Celsius", Act: leaves.Put(leaves.Preset{Dial: warmDial, To: 1})}
	if w.d.At(warmDial) > 0 {
		warm = w.dial(celsiusDial, tools.Celsius, "-273 to 540 °C", asC)
		c = w.v(celsiusDial)
		f = kitchen.Fahrenheit(c)
		result, other = leaves.Big{Label: tools.Fahrenheit, Value: asF(f)}, leaves.Button{Label: "Set Fahrenheit", Act: leaves.Put(leaves.Preset{Dial: warmDial})}
	}
	heavy := w.dial(ounceDial, tools.Ounces, "0 to 1,000 oz", asOunces)
	weight, scale := leaves.Big{Label: tools.Grams, Value: weighs(w.v(ounceDial) * tools.Ounce), Fill: leaves.Cyan}, leaves.Button{Label: "Set grams", Act: leaves.Put(leaves.Preset{Dial: heavyDial, To: 1})}
	if w.d.At(heavyDial) > 0 {
		heavy = w.dial(gramDial, tools.Grams, "0 to 28,000 g", asGrams)
		weight, scale = leaves.Big{Label: tools.Ounces, Value: asOunces(w.v(gramDial) / tools.Ounce), Fill: leaves.Cyan}, leaves.Button{Label: "Set ounces", Act: leaves.Put(leaves.Preset{Dial: heavyDial})}
	}
	w.set = [][]leaves.Setting{{warm}, {heavy}}
	w.results = these(result, weight)
	w.head, w.draw, w.low = "Two scales on one tube", tube(c, asC(c), asF(f)), 560
	w.below = these(says("A recipe keeps the figure its source printed, often rounded; this one is shown beside it. No colour of roast is read from it."))
	w.foot, w.resets = []leaves.Button{other, scale}, []string{warmDial, heavyDial}
}

// near is a result of four digits at the most with its unit.
func near(unit string) func(float64) string {
	return func(v float64) string { return leaves.Num(v) + " " + unit }
}

// tube is a thermometer with both scales. It runs from 0 to 250 °C, further where what was set is hotter or colder.
func tube(c float64, inC, inF string) leaves.Drawing {
	const half, bore, tick, far, px, step, parts, hottest = 36, 20, 60, 250, 36, 50, 5, 250
	return func(r leaves.Room) (out []leaves.Mark) {
		cold, hot := min(0, math.Floor(c/step)*step), max(hottest, math.Ceil(c/step)*step)
		each := math.Ceil((hot-cold)/parts/step) * step
		at := func(v float64) float64 { return r.H - 50 - (v-cold)/(hot-cold)*(r.H-90) }
		x := r.W / 2
		out = append(out, leaves.Box(x-half, 10, 2*half, r.H-20, white, inner), leaves.Box(x-bore, at(c), 2*bore, r.H-14-at(c), red, 0))
		for v := cold; v <= hot; v += each {
			out = append(out, leaves.Line(x-tick, at(v), x-half, at(v), inner, leaves.Black), leaves.Line(x+half, at(v), x+tick, at(v), inner, leaves.Black))
			if math.Abs(at(v)-at(c)) < px+8 {
				continue
			}
			out = append(out, word(leaves.Num(v)+" °C", x-tick-14, at(v)+13, px, leaves.Plain, leaves.End, x-tick-20), word(leaves.Num(kitchen.Fahrenheit(v))+" °F", x+tick+14, at(v)+13, px, leaves.Plain, leaves.Start, x-tick-20))
		}
		wide := min(far, x-200)
		return append(out, leaves.Line(x-half, at(c), x-wide, at(c), 6, leaves.Red), leaves.Line(x+half, at(c), x+wide, at(c), 6, leaves.Red), word(inC, x-wide-12, at(c)+13, 40, leaves.Bold, leaves.End, x-wide-14), word(inF, x+wide+12, at(c)+13, 40, leaves.Bold, leaves.Start, x-wide-14))
	}
}

// land is Harvest from land: tonnes in the shell from some hectares (FR-081 to FR-083).
func (b *Book) land(w *worked) {
	asHectares := leaves.With("ha")
	w.title, w.credit = "Harvest from land", "Tonnes = kg from a hectare × hectares ÷ 1,000."
	w.set = [][]leaves.Setting{{w.dial(hectareDial, tools.FromHectare, "0 to 50,000 kg", leaves.With("kg"))}, {w.dial(landDial, tools.Land, "0 to 100,000 ha", asHectares)}}
	yield, area := w.v(hectareDial), w.v(landDial)
	of, _ := tools.Harvest(yield, area)
	w.results = these(leaves.Big{Label: "Harvest", Value: leaves.Num(of) + " t"})
	w.head, w.draw = asHectares(area)+" of trees", orchards(yield, area)
	w.below = these(says("These are nuts in the shell, as FAO counts them. To turn them into kernels, take a share that names its source."), leaves.Note{Words: "The figures are the reader's own; the trees are drawn to explain."})
	w.foot = []leaves.Button{way("Harvests", World, harvestView, ""), way("Edible share", Laboratory, shareView, "")}
}

// orchards are squares of land with trees on them: one for each hectare, for more of them where there are many.
func orchards(yield, area float64) leaves.Drawing {
	const across, down, foot, gap, trees, rows, ten = 5, 3, 60, 5, 4, 2, 10
	return func(r leaves.Room) (out []leaves.Mark) {
		one := 1.0
		for area/one > across*down {
			one *= ten
		}
		size := min(r.W/across, (r.H-foot)/down)
		left := (r.W - across*size) / 2
		for i := 0; float64(i) < area/one; i++ {
			part := min(area/one-float64(i), 1)
			x, y, wide := left+size*float64(i%across), size*float64(i/across), size*part
			out = append(out, leaves.Box(x+gap, y+gap, max(wide-2*gap, 2), size-2*gap, white, 4))
			columns := int(math.Floor(trees * part))
			for k := range columns * rows {
				out = append(out, leaves.Disc{X: x + 14 + (wide-28)/float64(columns)*(float64(k%columns)+.5), Y: y + 14 + (size-28)/rows*(float64(k/columns)+.5), R: size * .08, Fill: green, Edge: 3})
			}
		}
		square := "one square: 1 hectare, "
		if one > 1 {
			square = "one square: " + leaves.Num(one) + " hectares, "
		}
		return append(out, word(square+leaves.Num(yield*one/1000)+" tonnes", r.W/2, r.H-8, 38, leaves.Bold, leaves.Middle, r.W))
	}
}

package tools

import (
	"math"
	"testing"
)

const near = 1e-9

func same(a, b float64) bool { return math.Abs(a-b) < near }

// FR-081: the reference case of every tool.
func TestTheReferenceCases(t *testing.T) {
	t.Parallel()
	is := func(what string, got, want float64, r Refusal) {
		t.Helper()
		if !same(got, want) || r.Is() {
			t.Errorf("%s is %v, not %v (%+v)", what, got, want, r)
		}
	}
	p, r := Edible(250, 100, 0)
	is("the share", p.Share, 40, r)
	is("the rest", p.Rest, 150, r)
	p, r = Edible(250, 100, 142)
	is("what was not weighed", p.Rest, 8, r)
	g, r := ToCrack(200, 40)
	is("at 40%", g, 500, r)
	g, r = ToCrack(200, 37)
	is("at 37%", g, 541, r)
	l, r := Lever(150, 30, 2)
	is("the push", l.Times, 5, r)
	is("the hand", l.Travel, 10, r)
	l, r = Lever(40, 80, 0)
	is("the hand nearer", l.Times, .5, r)
	m, r := Pressure(100, 50, Plate)
	is("the plate", m, 2, r)
	m, r = Pressure(100, 2, Point)
	is("the point", m, 50, r)
	d, r := Drying(1000, 25, 5)
	is("after drying", math.Round(d.Left*10)/10, 789.5, r)
	is("the water", math.Round(d.Gone*10)/10, 210.5, r)
	n, r := Times(24, 36)
	is("36 for 24", n, 1.5, r)
	h, r := Harvest(2000, 12.5)
	is("the harvest", h, 25, r)
	is("7¼ ounces", math.Round(7.25*Ounce*10)/10, 205.5, Refusal{})
}

// FR-082: what a tool cannot work with is named with the reason; the limits themselves are taken.
func TestTheRefusals(t *testing.T) {
	t.Parallel()
	edible := func(a, b, c float64) Refusal { _, r := Edible(a, b, c); return r }
	crack := func(a, b float64) Refusal { _, r := ToCrack(a, b); return r }
	lever := func(a, b, c float64) Refusal { _, r := Lever(a, b, c); return r }
	press := func(a, b float64) Refusal { _, r := Pressure(a, b, Point); return r }
	dry := func(a, b, c float64) Refusal { _, r := Drying(a, b, c); return r }
	times := func(a, b float64) Refusal { _, r := Times(a, b); return r }
	field := func(a, b float64) Refusal { _, r := Harvest(a, b); return r }
	for i, c := range []struct {
		got  Refusal
		want string
	}{
		{edible(0, 0, 0), InShell}, {edible(250, -1, 0), Kernels}, {edible(250, 260, 0), Kernels}, {edible(250, 100, -1), Shell}, {edible(250, 100, 151), Shell}, {edible(250, 250, 0), ""}, {edible(250, 0, 250), ""},
		{crack(-1, 40), Wanted}, {crack(200, 0), Share}, {crack(200, 101), Share}, {crack(200, 100), ""},
		{lever(0, 30, 2), ToHand}, {lever(150, 0, 2), ToNut}, {lever(150, 30, -1), Squeeze},
		{press(-1, 2), Force}, {press(100, 0), Point}, {press(0, 2), ""},
		{dry(-1, 25, 5), Start}, {dry(1000, 100, 5), WaterBefore}, {dry(1000, -1, 0), WaterBefore}, {dry(1000, 25, -1), WaterAfter}, {dry(1000, 25, 30), WaterAfter}, {dry(1000, 25, 25), ""},
		{times(0, 36), Written}, {times(24, -1), YouWant},
		{Cold(Coldest-1, Celsius), Celsius}, {Cold(Coldest-1, Fahrenheit), Fahrenheit}, {Cold(Coldest, Celsius), ""},
		{Weight(-1, Ounces), Ounces}, {Weight(0, Grams), ""},
		{field(-1, 1), FromHectare}, {field(1, -3), Land}, {field(0, 0), ""},
	} {
		if c.got.Setting != c.want || (c.got.Why == "") == c.got.Is() {
			t.Errorf("case %d is refused as %+v, not for %q", i, c.got, c.want)
		}
	}
}

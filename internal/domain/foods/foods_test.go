package foods

import (
	"slices"
	"testing"
)

func TestTheLarder(t *testing.T) {
	t.Parallel()
	l := Larder{
		Eaten:  []Eaten{{ID: "a", Nut: "nut/almond"}, {ID: "b", Nut: "nut/pecan"}, {ID: "c", Nut: "nut/almond"}, {ID: "d"}},
		Shares: []Shelled{{Name: "Walnuts", Table: "One", Percent: 43}, {Name: "Almonds", Table: "One", Percent: 37}, {Name: "Almonds", Table: "Two", Percent: 39.6}},
	}.Open()
	if l.One("b").Nut != "nut/pecan" || l.One("none") != nil {
		t.Error("a food is not found by its ID")
	}
	if of := l.Of("nut/almond"); !slices.Equal(of, []string{"a", "c"}) {
		t.Errorf("the foods of the almond are %v", of)
	}
	if of := l.Tables(); !slices.Equal(of, []string{"One", "Two"}) {
		t.Errorf("the tables are %v", of)
	}
	if of := l.Shelled("One"); len(of) != 2 || of[0].Name != "Almonds" {
		t.Errorf("one table has %v", of)
	}
}

// FR-066: several tables make a spread, never a mean.
func TestARange(t *testing.T) {
	t.Parallel()
	if least, most, has := Range([]float64{65, 60.71, 70.6}); least != 60.71 || most != 70.6 || !has {
		t.Errorf("from %v to %v, %v", least, most, has)
	}
	if _, _, has := Range(nil); has {
		t.Error("nothing has a range")
	}
}

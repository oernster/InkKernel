package crops

import (
	"testing"

	"remarkablepro-common/domain/harvests"
)

func series(flags string, from int, values ...float64) *harvests.Series {
	s := &harvests.Series{Flags: flags, Values: values}
	for i := range values {
		s.Years = append(s.Years, from+i)
	}
	return s
}

func almonds() *Crop {
	return &Crop{ID: "almond", Lands: []*Land{
		{Code: "AA", Name: "A", Harvest: series("AE", 2000, 5, 6), Area: series("AA", 2000, 1, 1)},
		{Code: "BB", Name: "B", Harvest: series("AA", 2000, 9, 0)},
		{Code: World, Name: "World", Harvest: series("AA", 2000, 14, 6)},
		{Code: "X810", Name: "Gone", Yield: series("A", 2000, 1)},
	}}
}

// FR-049: the greatest stands first; the world and those that harvested nothing are left out.
func TestWhoHarvests(t *testing.T) {
	t.Parallel()
	c := almonds()
	if first, last := c.Span(); first != 2000 || last != 2001 {
		t.Errorf("counted from %d to %d", first, last)
	}
	rows := c.Grown(2000)
	if len(rows) != 2 || rows[0].Land.Code != "BB" || rows[1].Harvest.Value != 5 {
		t.Errorf("2000: %+v", rows)
	}
	if rows = c.Grown(2001); len(rows) != 1 || rows[0].Harvest.Flag != harvests.Estimated || rows[0].Yield.Known {
		t.Errorf("2001: %+v", rows)
	}
	if len(c.Grown(1990)) != 0 {
		t.Error("there are harvests from before the count")
	}
}

// A land that is no more says so; what there is not is nil.
func TestLands(t *testing.T) {
	t.Parallel()
	c := almonds()
	if c.One("X810").Gone() != true || c.One("AA").Gone() || (&Land{}).Gone() {
		t.Error("which land is no more is wrong")
	}
	if c.One("ZZ") != nil {
		t.Error("there is a land ZZ")
	}
	for _, none := range []*Crop{{}, {Lands: []*Land{{Code: World}}}, {Lands: []*Land{{Code: World, Harvest: &harvests.Series{}}}}} {
		if first, last := none.Span(); first != 0 || last != 0 {
			t.Errorf("a crop without a world is counted from %d to %d", first, last)
		}
	}
}

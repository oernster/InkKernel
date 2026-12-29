package allergens

import "testing"

// FR-060: what is held and what may be held stand apart, each with what of it is there and where alone.
func TestAReading(t *testing.T) {
	t.Parallel()
	r := Reading{Told: []Told{
		{Allergen: "Nuts", Holds: true, What: "cashew"},
		{Allergen: "Peanuts", Holds: true, Only: "only in a printed variation"},
		{Allergen: "Celery", Holds: true},
		{Allergen: "Milk", Holds: true, What: "milk"},
		{Allergen: "Gluten", Holds: true, What: "wheat", Only: "optional"},
		{Allergen: "Fish", Why: []string{"some sauces hold anchovy"}},
	}}
	held := r.Found(true)
	want := []string{"Nuts (cashew)", "Peanuts (only in a printed variation)", "Celery", "Milk", "Gluten (wheat; optional)"}
	if len(held) != len(want) {
		t.Fatalf("%d are held, not %d", len(held), len(want))
	}
	for i, w := range want {
		if got := held[i].Words(); got != w {
			t.Errorf("%q, not %q", got, w)
		}
	}
	if may := r.Found(false); len(may) != 1 || may[0].Allergen != "Fish" {
		t.Errorf("may be held: %+v", may)
	}
}

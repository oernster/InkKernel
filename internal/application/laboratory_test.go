package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"

	"inkkernel/internal/application"
	"inkkernel/testkit"
)

var tools = []string{"share", "buy", "lever", "point", "drying", "scale", "temperature", "land"}

func lab(t *testing.T, view string, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	return page(t, at(application.Laboratory, view), puts...)
}

// FR-081: eight tools, each with its formula, its limits and a way back to its first settings.
func TestTheTools(t *testing.T) {
	t.Parallel()
	var views []string
	for _, a := range lab(t, "").Acts {
		if a.Link.Subject == application.Laboratory && a.Link.View != "" && !slices.Contains(views, a.Link.View) {
			views = append(views, a.Link.View)
		}
	}
	for _, v := range tools {
		if !slices.Contains(views, v) {
			t.Errorf("no way to %s", v)
		}
		p := lab(t, v)
		holds(t, p, "Worked out")
		if !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Resets }) {
			t.Errorf("%s does not start again", v)
		}
	}
	rack := testkit.Book().Rack()
	for dial, d := range rack {
		for _, to := range []int{d.Least - 1, d.Most + 1} {
			if now := rack.At(rack.With(dials.Set{}, dial, to), dial); now < d.Least || now > d.Most {
				t.Errorf("%s goes to %d", dial, now)
			}
		}
	}
}

// FR-081, FR-084: the reference cases of the requirements, told on the pages.
func TestTheWorkedExamples(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		view string
		puts []leaves.Preset
		want []string
	}{
		{"share", nil, []string{"250 g", "100 g", "40%", "142 g", "8 g"}},
		{"share", []leaves.Preset{to("share.shell", 0)}, []string{"150 g"}},
		{"buy", nil, []string{"500 g", "37%", "541 g"}},
		{"lever", nil, []string{"5 times", "10 mm"}},
		{"lever", []leaves.Preset{to("lever.hand", 40), to("lever.nut", 80)}, []string{"0.5"}},
		{"point", nil, []string{"2 MPa", "50 MPa"}},
		{"drying", nil, []string{"789.5 g"}},
		{"scale", nil, []string{"½ cup finely ground almonds", "¾ cup finely ground almonds", "Whole almonds, for decoration"}},
		{"temperature", nil, []string{"350 °F", "176.7 °C", "205.5 g"}},
		{"land", nil, []string{"25 t"}},
	} {
		holds(t, lab(t, c.view, c.puts...), c.want...)
	}
	holds(t, see(t, "recipe/ghraiba-bil-loz-libyan-almond-ghraiba"), "350°F (175°C)")
}

// longest is the recipe with the most to go in of those that the tool can make for more.
func longest() leaves.Preset {
	rack, most, of := testkit.Book().Rack(), 0, 0
	for i := range rack["scale.recipe"].Most + 1 {
		p, _ := testkit.Book().Leaf(at(application.Laboratory, "scale"), rack.With(dials.Set{}, "scale.recipe", i))
		for _, b := range p.Wide[1].Blocks {
			if table, is := b.(leaves.Table); is && len(table.Rows) > most {
				most, of = len(table.Rows), i
			}
		}
	}
	return to("scale.recipe", of)
}

// FR-082: what cannot be worked out is told with its reason over the last sound result.
func TestTheToolsRefuse(t *testing.T) {
	t.Parallel()
	rack := testkit.Book().Rack()
	least := func(dial string) leaves.Preset { return to(dial, rack[dial].Least) }
	for _, c := range []struct {
		view string
		puts []leaves.Preset
		kept string
	}{
		{"share", []leaves.Preset{to("share.nuts", 0)}, "40%"},
		{"share", []leaves.Preset{to("share.kernels", 251)}, "40%"},
		{"share", []leaves.Preset{to("share.shell", 151)}, "40%"},
		{"buy", []leaves.Preset{to("buy.share", 0)}, "500 g"},
		{"buy", []leaves.Preset{to("buy.share", 1001)}, "500 g"},
		{"lever", []leaves.Preset{to("lever.nut", 0)}, "5 times"},
		{"lever", []leaves.Preset{to("lever.squeeze", -1)}, "10 mm"},
		{"point", []leaves.Preset{to("point.point", 0)}, "50 MPa"},
		{"drying", []leaves.Preset{to("drying.before", 1000)}, "789.5 g"},
		{"drying", []leaves.Preset{to("drying.after", 260)}, "789.5 g"},
		{"scale", []leaves.Preset{to("scale.written", 0)}, "¾ cup"},
		{"scale", []leaves.Preset{longest(), to("scale.written", 0)}, "What goes in"},
		{"temperature", []leaves.Preset{to("temps.warm", 1), least("temps.celsius")}, "347 °F"},
		{"temperature", []leaves.Preset{to("temps.heavy", 1), least("temps.grams")}, "7.055 oz"},
		{"land", []leaves.Preset{least("land.area")}, "25 t"},
	} {
		p := lab(t, c.view, c.puts...)
		holds(t, p, "no result", "Below is the last result that could be worked out.", c.kept)
		lacks(t, p, "NaN", "Inf")
	}
}

// FR-009: a setting stays while other pages are looked at; Start again brings the first ones back.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	kept := &commonkit.Kept[dials.Set]{}
	desk := leafkit.Desk(testkit.Book(), kept)
	for _, a := range []leaves.Act{leaves.To(at(application.Laboratory, "share")), leaves.Put(to("share.nuts", 500)), leaves.To(at(application.Nuts, "")), leaves.To(at(application.Laboratory, "share"))} {
		desk.Do(a)
	}
	rack := testkit.Book().Rack()
	if now := rack.At(kept.State, "share.nuts"); now != 500 {
		t.Errorf("the nuts are %d", now)
	}
	p := lab(t, "share", to("share.nuts", 500))
	holds(t, p, "20%")
	desk.Do(p.Ways["Start again"])
	if now := rack.At(kept.State, "share.nuts"); now != 250 {
		t.Errorf("after Start again the nuts are %d", now)
	}
}

// FR-064, FR-084: each recipe that can be made for more has its page in the tool; what is hot or cold has its marks.
func TestEveryRecipeInTheTool(t *testing.T) {
	t.Parallel()
	d := testkit.Book().Rack()["scale.recipe"]
	for i := d.Least; i <= d.Most; i++ {
		if said := lab(t, "scale", to("scale.recipe", i)).Says(); strings.Contains(said, "no result") {
			t.Errorf("the recipe %d has no result: %.300s", i, said)
		}
	}
	for _, f := range []int{-300, 0, 32, 212, 500} {
		lab(t, "temperature", to("temps.fahrenheit", f))
	}
}

// FR-066: the shares of ten nuts are of one table at a time.
func TestTheShares(t *testing.T) {
	t.Parallel()
	d := testkit.Book().Rack()["buy.table"]
	for i := d.Least; i <= d.Most; i++ {
		lab(t, "buy", to("buy.table", i))
	}
	for _, p := range every(t, at(application.Laboratory, "shares")) {
		holds(t, p, "%")
	}
}

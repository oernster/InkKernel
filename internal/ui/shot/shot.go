// Package shot draws the app's screens as the tablet shows them, one of each in both layouts. They are the
// pictures in the README and on the project site, written by cmd/screenshot; they are also how a change to a
// screen is looked at.
package shot

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkkernel/internal/application"
	"inkkernel/internal/ui/look"
)

// Screen is a page by the name of its drawing.
type Screen struct {
	Name string
	At   leaves.Link
}

// All are the screens that were drawn before the app was written.
func All() []Screen {
	at := func(name string, s leaves.Subject, view, id string) Screen {
		return Screen{name, leaves.At(s, view, id)}
	}
	return []Screen{
		{Name: "front"}, at("contents", application.IsNut, "contents", ""),
		at("isnut", application.IsNut, "", ""), at("shellcut", application.IsNut, "shells", ""), at("class", application.IsNut, "class", "nut"), at("quarrel", application.IsNut, "quarrel", ""),
		at("nuts", application.Nuts, "", ""), at("nut", application.Nuts, "nut", "almond"), at("names", application.Nuts, "names", ""), at("compare", application.Nuts, "compare", ""),
		at("cracking", application.Cracking, "", ""), at("force", application.Cracking, "force", ""), at("wall", application.Cracking, "wall", ""), at("puzzle", application.Cracking, "puzzle", ""), at("shaken", application.Cracking, "shaken", ""),
		at("science", application.Science, "", ""), at("dry", application.Science, "dry", ""), at("water", application.Science, "water", ""), at("tails", application.Science, "tails", ""), at("oilcell", application.Science, "oilcell", ""),
		at("rancid", application.Science, "rancid", ""), at("roast", application.Science, "roast", ""), at("oiltop", application.Science, "oiltop", ""), at("selenium", application.Science, "selenium", ""),
		at("making", application.Making, "", ""), at("mill", application.Making, "mill", ""), at("marzipan", application.Making, "marzipan", ""),
		at("world", application.World, "", ""), at("harvest", application.World, "harvest", ""), at("protected", application.World, "protected-names", ""), at("customs", application.World, "customs", ""), at("bunya", application.World, "bunya", ""), at("pehuen", application.World, "pehuen", ""),
		at("orchard", application.Orchard, "", ""), at("flowers", application.Orchard, "flowers", ""), at("beasts", application.Orchard, "beasts", ""),
		at("kitchen", application.Kitchen, "", ""), at("recipe", application.Kitchen, "recipe", "ghraiba-bil-loz-libyan-almond-ghraiba"), at("allergens", application.Kitchen, "read", "ghraiba-bil-loz-libyan-almond-ghraiba"), at("measures", application.Kitchen, "measures", ""),
		at("inside", application.Inside, "", ""),
		at("care", application.Care, "", ""), at("allergy", application.Care, "allergy", ""), at("lookalike", application.Care, "alikes", ""), at("horse", application.Care, "horse", ""), at("mould", application.Care, "mould", ""),
		at("history", application.History, "", ""), at("moment", application.History, compendium.MomentView, "antoine-grafts-the-paper-shell-pecan"), at("people", application.History, compendium.PeopleView, ""),
		at("laboratory", application.Laboratory, "", ""), at("share", application.Laboratory, "share", ""), at("buy", application.Laboratory, "buy", ""), at("lever", application.Laboratory, "lever", ""), at("point", application.Laboratory, "point", ""),
		at("drying", application.Laboratory, "drying", ""), at("scale", application.Laboratory, "scale", ""), at("temperature", application.Laboratory, "temperature", ""), at("land", application.Laboratory, "land", ""),
	}
}

// Fresh are the experiments as they first start.
type Fresh struct{}

func (Fresh) Read() (application.Settings, error) { return nil, nil }
func (Fresh) Write(application.Settings) error    { return nil }

// Draw draws every screen over what is built in.
func Draw(held application.Held, today func() dates.Date, about screens.About, pictures atlas.Pictures, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		for _, s := range All() {
			out = append(out, shots.Of("inkkernel", s.Name, l, leaf.Shown(s.Desk(application.New(held, today), log), p, "").Frame))
		}
	}
	return out, nil
}

// Desk is a desk with the screen's page open.
func (s Screen) Desk(book *application.Book, log logging.Logger) *leaves.Desk {
	d := leaves.Open(book, Fresh{}, shots.Nowhere[leaves.Page]{}, &shots.Notebooks{}, log)
	if s.At.Subject != 0 {
		d.Do(leaves.To(s.At))
	}
	return d
}

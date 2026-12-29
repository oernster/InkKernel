package shot

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"inkkernel/internal/application"
)

// Written is what the pages of My nuts are drawn over: some entries with the copies there are.
type Written struct {
	All    []record.Entry
	Copies map[string][]record.Entry
}

// copiesIn is the folder that copies are said to be in.
const copiesIn = "/home/root/inkkernel-journal"

// Keeps is a diary that holds what was written for as long as the pictures are drawn.
func Keeps(w Written, today func() dates.Date, log logging.Logger) diary.Deps {
	return diary.Deps{
		Store: &shots.Entries{All: slices.Clone(w.All)}, Books: &shots.Notebooks{}, Copies: &shots.Copies{In: copiesIn, Kept: maps.Clone(w.Copies)}, Today: today, Log: log,
	}
}

// ownNames is what the names of the pictures of My nuts begin with.
const ownNames = "mine-"

// Mine are the screens of My nuts, in the order that a reader meets them.
func Mine() []Screen {
	sample := Written{All: Entries()}
	over := func(w Written, name, view, id, with string, taps ...string) Screen {
		return Screen{Name: ownNames + name, At: leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}, Over: w, Taps: taps}
	}
	at := func(name, view, id, with string, taps ...string) Screen {
		return over(sample, name, view, id, with, taps...)
	}
	one := func(name, view string, no int, taps ...string) Screen {
		return at(name, view, strconv.Itoa(no), "", taps...)
	}
	of := func(name, view string, no int, with string) Screen { return at(name, view, strconv.Itoa(no), with) }
	copied := Written{All: Entries(), Copies: map[string][]record.Entry{"2026-12-20": Entries()[hazels-1:]}}
	return []Screen{
		over(Written{}, "empty", "", "", ""), at("home", "", "", ""), at("tastings", application.EachView, application.MyTasting, ""), at("crackings", application.EachView, application.MyCracking, ""),
		one("tasting", application.MyTasting, halves), one("words", application.WordsView, halves), of("which", diary.ChoiceView, halves, application.OfNut), of("came", diary.ChoiceView, halves, application.Form),
		one("cracking", application.MyCracking, walnuts), over(Written{All: wrongWay()}, "refused", application.MyCracking, strconv.Itoa(swapped), ""), of("tool", diary.ChoiceView, walnuts, application.With), of("figure", diary.FigureView, walnuts, application.Kernels),
		at("shares", application.MySharesView, "", ""),
		at("recipes", application.CookedView, "", ""), one("recipe", application.MyRecipe, biscuit), at("begun", application.CookedView, "", "", "New recipe"), at("held", diary.HeldView, "", ""),
		of("line", diary.LineView, biscuit, "0"), one("cost", diary.CostView, butter), of("scale", diary.ScaleView, biscuit, "0"),
		at("pick", diary.PickView, application.MyTasting, fmt.Sprintf("%d,%d", halves, salted)),
		at("side", application.SideView, application.MyTasting, fmt.Sprintf("%d,%d,%d", halves, cobs, salted)), at("beside", application.SideView, application.MyCracking, fmt.Sprintf("%d,%d,%d", walnuts, hammered, hazels)),
		over(copied, "copy", diary.CopyView, "", ""), over(copied, "coming", diary.CopyView, "", "", "Bring a copy in"), one("remove", diary.RemoveView, walnuts),
	}
}

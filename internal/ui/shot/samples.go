package shot

import (
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"inkkernel/internal/application"
)

// The numbers of the entries of the pictures that a drawing is of.
const (
	halves   = 1
	cobs     = 2
	salted   = 3
	walnuts  = 6
	hazels   = 7
	hammered = 8
	swapped  = 14
	biscuit  = 15
	butter   = 18
)

func typed(words string) ink.Words { return ink.Words{Typed: words} }

func on(no int, sort string, month time.Month, day int) record.Entry {
	return record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: month, Day: day}}
}

// with is an entry with some facts, each after its field.
func with(e record.Entry, facts ...string) record.Entry {
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// by is an entry with some words by hand, each after its field.
func by(e record.Entry, slots ...string) record.Entry {
	for i := 0; i < len(slots); i += 2 {
		e = e.Writing(slots[i], shots.ByHand(slots[i+1]))
	}
	return e
}

func marked(e record.Entry, words ...string) record.Entry {
	for _, w := range words {
		e = e.Marked(w)
	}
	return e
}

func holding(e record.Entry, of ...record.Ingredient) record.Entry {
	for i, one := range of {
		e = e.Holding(i, one)
	}
	return e
}

// lot is a cracking: its nut and its two weights, the second empty where it was not written down.
func lot(no int, month time.Month, day int, nut, inShell, kernels string) record.Entry {
	return with(on(no, application.MyCracking, month, day), application.OfNut, nut, application.InShell, inShell, application.Kernels, kernels)
}

// Entries are the diary of some weeks that the pictures show.
func Entries() []record.Entry {
	const dec, nov = time.December, time.November
	const name, nut, form, source, look, crunch, taste, tool, clean, broken, noticed = diary.Name, application.OfNut, application.Form, application.Source, application.Look, application.Crunch, application.Taste, application.With, application.Clean, application.Broken, application.Noticed
	tasting := func(no int, month time.Month, day, rating int, facts ...string) record.Entry {
		return with(on(no, application.MyTasting, month, day), facts...).Rated(rating)
	}
	return []record.Entry{
		marked(by(tasting(halves, dec, 27, 5, nut, "Walnut", form, "in the shell"), name, "new season halves", source, "the market stall", look, "pale, no dark skin", crunch, "crisp, then soft", taste, "milky, a little bitter"), "milk", "butter", "skin", "crisp"),
		marked(by(tasting(cobs, dec, 24, 4, nut, "Hazelnut", form, "roasted"), name, "cobs, oven roast", taste, "toast and caramel", crunch, "loud", look, "skins half off"), "toast", "butter"),
		by(tasting(salted, dec, 21, 3, nut, "Pistachio", form, "roasted and salted"), name, "salted, in the shell", look, "green and brown", taste, "salt first, then green"),
		marked(by(tasting(4, dec, 12, 2, nut, "Pecan", form, "raw as sold"), name, "the last of the bag", taste, "flat, like old card"), "cardboard"),
		by(tasting(5, nov, 29, leaves.NoRating, nut, "Almond", form, "blanched").Writing(name, typed("Blanched almonds")), taste, "mild, wet"),
		by(with(lot(walnuts, dec, 27, "Walnut", "250", "112"), clean, "17", broken, "6", tool, "a lever nutcracker"), noticed, "press on the seam"),
		by(with(lot(hazels, dec, 20, "Hazelnut", "200", "82"), clean, "51", broken, "9", tool, "a screw nutcracker"), noticed, "slow but clean"),
		by(with(lot(hammered, dec, 14, "Walnut", "300", "126"), clean, "11", broken, "17", tool, "a hammer"), noticed, "too hard, all bits"),
		lot(9, dec, 13, "Almond", "150", "54"),
		with(lot(10, dec, 6, "Hazelnut", "180", "70"), tool, "a lever nutcracker"),
		by(lot(11, nov, 30, "Pine nut", "120", "27"), noticed, "tiny, one at a time"),
		lot(12, nov, 28, "Pecan", "220", "112"),
		lot(13, nov, 22, "Brazil nut", "300", ""),
		holding(with(on(biscuit, application.MyRecipe, dec, 18), diary.Pieces, "36", diary.FromHeld, "carquinyoli-catalan-almond-cookies").Writing(name, typed("Almond biscuits, less sugar")).Writing(diary.How, shots.ByHand("bake the log, slice it", "while it is warm, then", "back in to dry")),
			record.Ingredient{Name: "Flour", Grams: "150"}, record.Ingredient{Name: "1 teaspoon cinnamon"}, record.Ingredient{Name: "1 teaspoon baking powder"}, record.Ingredient{Name: "1 egg"}, record.Ingredient{Name: "Granulated sugar", Grams: "70"}, record.Ingredient{Name: "1 lemon, zested"}, record.Ingredient{Name: "Whole raw almonds", Grams: "125"}, record.Ingredient{Name: "1 egg, beaten"}),
		holding(on(biscuit+1, application.MyRecipe, dec, 2).Writing(name, typed("Walnut and pear salad")), record.Ingredient{Name: "Walnuts", Grams: "60"}, record.Ingredient{Name: "2 pears"}, record.Ingredient{Name: "Watercress", Grams: "80"}),
		holding(with(on(biscuit+2, application.MyRecipe, nov, 28), diary.Pieces, "24", diary.FromHeld, "maltese-almond-cookies-biskuttini-tal-lewz").Writing(name, typed("Almond rounds")), record.Ingredient{Name: "Ground almonds", Grams: "250"}, record.Ingredient{Name: "Sugar", Grams: "180"}, record.Ingredient{Name: "2 egg whites"}, record.Ingredient{Name: "Rice paper"}),
		holding(on(butter, application.MyRecipe, nov, 15).Writing(name, typed("Hazelnut butter, coarse")), record.Ingredient{Name: "Roasted hazelnuts", Grams: "300", Price: "18"}, record.Ingredient{Name: "Salt", Grams: "2"}),
	}
}

// wrongWay is Entries with a cracking whose two weights were written the wrong way round.
func wrongWay() []record.Entry {
	return append(Entries(), by(with(lot(swapped, time.December, 28, "Walnut", "112", "250"), application.Clean, "17"), application.Noticed, "press on the seam"))
}

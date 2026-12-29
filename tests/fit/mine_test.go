package fit

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkkernel/internal/application"
	"inkkernel/internal/ui/shot"
	"inkkernel/testkit"
)

// longest is more than any line holds: what a reader types may be of any length.
var longest = testkit.Typed(strings.TrimSpace(strings.Repeat("WIDE WORDS ", 9)))

// oneWord is a name with no place to part it.
var oneWord = testkit.Typed(strings.Repeat("W", 14))

// The numbers of the wordy entries begin at these.
const (
	wordyRecipe = 1000 * (iota + 1)
	wordyTasting
	wordyCracking
	wordyLot
)

func figure(n int) string { return strconv.Itoa(n) }

// written is an entry of a sort with the same words in some boxes and with its facts, given as pairs.
func written(no int, sort string, words ink.Words, boxes []string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	for _, box := range boxes {
		e = e.Writing(box, words)
	}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// parts are so many of a recipe, each with the widest name and figures; the first few have less written of them.
func parts(many int) (out []record.Ingredient) {
	for i := range many {
		out = append(out, record.Ingredient{Name: figure(i) + " " + longest.Typed, Grams: "9999.9", Price: "99.99"})
	}
	if many > 4 {
		out[1].Grams, out[2].Price, out[3].Name = "", "", ""
		out[4].Name = oneWord.Typed
	}
	return out
}

// full are entries in which everything is as long as it gets, written with the same words in every box; more of each
// than a page has.
func full(words ink.Words) (all []record.Entry) {
	const tastings, crackings, lots = 11, 12, 6
	nuts := []string{longest.Typed, "Macadamia nut", oneWord.Typed, "Peanut", ""}
	weights := [][2]string{{"100000", "99999.9"}, {"250", "251"}, {"0.1", "0"}, {"250", ""}, {"300", "150.05"}}
	for i, many := range []int{0, 1, 5, 7, 8, 9, 22} {
		e := written(wordyRecipe+i, application.MyRecipe, words, []string{diary.Name, diary.How}, diary.Pieces, "10000")
		if i%2 == 1 {
			e = e.With(diary.FromHeld, "carquinyoli-catalan-almond-cookies")
		}
		e.Lines = parts(many)
		all = append(all, e)
	}
	for i := range tastings {
		e := written(wordyTasting+i, application.MyTasting, words, []string{diary.Name, application.Source, application.Look, application.Crunch, application.Taste}, application.OfNut, nuts[i%len(nuts)], application.Form, longest.Typed).Rated(i % 6)
		for _, w := range strings.Fields("milk butter honey toast coffee popcorn grass leaf plum raisin citrus skin pith wood hay mushroom crisp creamy chewy cardboard paint") {
			e = e.Marked(w)
		}
		all = append(all, e)
	}
	for i := range crackings {
		nut := nuts[i%len(nuts)]
		if i >= len(nuts) {
			nut = figure(i) + " " + nut
		}
		w := weights[i%len(weights)]
		all = append(all, written(wordyCracking+i, application.MyCracking, words, []string{application.Noticed}, application.OfNut, nut, application.InShell, w[0], application.Kernels, w[1], application.With, longest.Typed, application.Clean, "10000", application.Broken, figure(i%2*10000)))
	}
	for i := range lots { // one nut cracked again and again, with the same share
		all = append(all, written(wordyLot+i, application.MyCracking, words, nil, application.OfNut, "Walnut", application.InShell, "100", application.Kernels, "45"))
	}
	return append(all, record.Entry{No: wordyTasting + tastings, Sort: application.MyTasting, Day: testkit.Today})
}

// copies are those of two days, the latest with entries that are new and one that is here with other words.
func copies(of []record.Entry) map[string][]record.Entry {
	other := of[0]
	other.Rating = 1
	return map[string][]record.Entry{"2026-12-20": nil, "2026-12-24": append(of[1:len(of):len(of)], other, record.Entry{No: 9000, Sort: application.MyRecipe, Day: testkit.Today})}
}

// others leaves out the pages side by side that are others over again: those of any but the first few.
func others(at leaves.Link) bool {
	if at.With == "" || at.View != diary.PickView && at.View != application.SideView {
		return false
	}
	return slices.ContainsFunc(strings.Split(at.With, ","), func(no string) bool {
		return !slices.Contains([]string{"1", "2", "3", "6", "7", "14", "2000", "2001", "2002", "3000", "3001", "3002"}, no)
	})
}

// only leaves out whatever the pages looked at lead to.
func only(leaves.Link) bool { return true }

// goes through My nuts alone, from its own first page and from some further ones.
func goes(t *testing.T, name string, m *testkit.Mine, without func(leaves.Link) bool, further ...leaves.Link) {
	t.Run(name, func(t *testing.T) {
		leafkit.Crawl{Book: reached{m, further}, Name: application.Name, Motto: application.Motto, Kinds: []string{diary.Yours}, Least: 1 + len(further), Only: application.Mine, Leaves: without}.Everywhere(t)
	})
}

// reached is the app with pages that only an act leads to among those to look at.
type reached struct {
	*testkit.Mine
	further []leaves.Link
}

func (r reached) Entries(of leaves.Subject) []leaves.Entry {
	out := r.Mine.Entries(of)
	if of == application.Mine {
		for _, to := range r.further {
			out = append(out, leaves.Entry{Name: to.View, Link: to})
		}
	}
	return out
}

// beside is a page of some entries side by side.
func beside(sort, numbers string) leaves.Link {
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: application.SideView, ID: sort, With: numbers}}
}

// besides are two such pages, one of tastings and one of crackings.
func besides(tastings, crackings string) []leaves.Link {
	return []leaves.Link{beside(application.MyTasting, tastings), beside(application.MyCracking, crackings)}
}

// byHand is writing on three lines of a box.
func byHand() ink.Words {
	return ink.Words{Strokes: slices.Concat(ledger.Stroke(20, 30).Strokes, ledger.Stroke(900, 90).Strokes, ledger.Stroke(60, 170).Strokes)}
}

// FR-089 to FR-096, NFR-LEGIBLE-001: every page of the reader's own in both layouts, over nothing, over the entries of
// the pictures and over some in which everything is as long as it gets, typed or by hand.
func TestEveryPageOfMineFits(t *testing.T) {
	few := []record.Entry{written(1, application.MyTasting, ink.Words{}, nil).Rated(1), written(2, application.MyCracking, ink.Words{}, nil), written(3, application.MyRecipe, ink.Words{}, nil)}
	of := func(tastings, crackings string, all []record.Entry) (*testkit.Mine, []leaves.Link) {
		m := testkit.Wrote(all...)
		m.Copies.Kept = copies(all)
		return m, besides(tastings, crackings)
	}
	goes(t, "empty", testkit.Wrote(), others)
	goes(t, "of one each", testkit.Wrote(few...), others)
	for _, one := range few {
		goes(t, "of one "+one.Sort, testkit.Wrote(one), others)
	}
	for name, words := range map[string]ink.Words{"wordy": longest, "of one long word": oneWord, "by hand": byHand()} {
		m, further := of("2000,2001,2002", "3000,3001,3002", full(words))
		goes(t, name, m, others, further...)
	}
	m, further := of("1,2,3", "6,7,14", testkit.SomeWeeks())
	goes(t, "of some weeks", m, others, further...)
}

// FR-092: a copy of every recipe held here holds its words.
func TestEveryCopyOfAHeldRecipeFits(t *testing.T) {
	m := testkit.Wrote()
	r := &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, diary.HeldView, "")}
	var further []leaves.Link
	for rows := r.Leaf().Listing.Rows; r.At.From < rows; r.At.From += r.Leaf().Listing.Wide {
		for _, c := range r.Leaf().Wide {
			for _, b := range c.Blocks {
				of, _ := b.(leaves.Items)
				for _, row := range of.Rows {
					copied := row.Act.Do()
					further = append(further, copied, leaves.At(application.Mine, diary.LinesView, copied.ID))
					if slices.ContainsFunc(m.Store.All, func(e record.Entry) bool { return figure(e.No) == copied.ID && len(e.Lines) > 0 }) { // some print no amounts of their own
						line := leaves.At(application.Mine, diary.LineView, copied.ID)
						line.With = "0"
						further = append(further, line, leaves.At(application.Mine, diary.CostView, copied.ID))
					}
				}
			}
		}
	}
	if len(further) == 0 {
		t.Fatal("there is no recipe to copy")
	}
	goes(t, "copied", m, only, further...)
}

// FR-094, FR-095: the pages that stand only while something is under way.
func TestThePagesUnderWayFit(t *testing.T) {
	open := func() (*testkit.Mine, *leafkit.Reader) {
		m := testkit.Wrote(full(longest)...)
		return m, &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, "", "")}
	}
	bad := diary.Broken{File: longest.Typed[:60] + ".csv", Where: "line 1001", Found: strings.Repeat("9", 30) + "...", Wanted: "an entry with a number"}
	for name, broken := range map[string]*diary.Broken{"a copy": nil, "a broken copy": &bad} {
		m, r := open()
		m.Copies.Kept, m.Copies.Bad = copies(m.Store.All), broken
		goes(t, name, m, only, r.Tap("A copy", "Bring a copy in").At)
	}
	m, r := open()
	m.Store.Err = ledger.ErrFull
	r.At = leaves.At(application.Mine, application.MyTasting, figure(wordyTasting))
	r.Rates(2)
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		d := leafkit.Desk(m, &commonkit.Kept[dials.Set]{})
		d.Do(leaves.To(r.At))
		drawn := leaf.Shown(d, leaf.New(l, f.Fonts, screens.About{}, application.Motto, leafkit.Grey), "").Drawn
		f.Boxes("not saved", drawn)
		f.Fits("not saved", drawn)
	})
}

// atOnce does some work twice at one time.
func atOnce(does func(which int)) {
	var done sync.WaitGroup
	for which := range 2 {
		done.Go(func() { does(which) })
	}
	done.Wait()
}

// NFR-FAST-001: a page may be drawn twice at once: no drawing changes what another reads.
func TestPagesAreDrawnAtOnce(t *testing.T) {
	pages := shot.Mine()
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		more, err := canvas.NewFonts()
		if err != nil {
			f.Fatal(err)
		}
		fonts := []*canvas.Fonts{f.Fonts, more}
		for _, s := range pages {
			atOnce(func(which int) {
				leaf.Shown(s.Desk(testkit.Held(), testkit.Now, &commonkit.Log{}), leaf.New(l, fonts[which], screens.About{}, application.Motto, leafkit.Grey), "")
			})
		}
	})
}

// NFR-FAST-001: the same of the drawings alone, over and over: what a frame shares while it is drawn would hide from
// the race detector what two of them write.
func TestDrawingsAreMadeAtOnce(t *testing.T) {
	t.Parallel()
	const times = 40
	for _, s := range shot.Mine() {
		page, has := s.Desk(testkit.Held(), testkit.Now, &commonkit.Log{}).Leaf()
		if !has {
			t.Fatalf("there is no page %s", s.Name)
		}
		atOnce(func(int) {
			for range times {
				leafkit.Of(page)
			}
		})
	}
}

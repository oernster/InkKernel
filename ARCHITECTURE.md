# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `cmd/packkernel` against the sources themselves; `TestAGoodListPasses` in it |
| I-11 | Whatever names another thing names one that is there | `TestBadDataIsRefused` in `internal/infrastructure/packed` |
| I-12 | Every recipe has its two readings for allergens; whatever either found is told | `TestEveryAllergenOfTheSettledListIsTold` and `TestARecipeNotReadIsRefused` in `internal/infrastructure/packed`; `TestTheAllergens` in `internal/application` |
| I-13 | The sums of the laboratory hold; a setting that cannot be is refused | `TestTheReferenceCases` and `TestTheRefusals` in `internal/domain/tools` |
| I-14 | A seed that is not food stands behind no page of food | `TestTheLookAlikes` in `internal/application` |
| I-15 | A photograph that is not the one chosen or whose licence does not let it be passed on stops the packing | `TestEachPartFindsItsFault` in `cmd/packkernel` |
| I-16 | What the reader writes down is kept until the reader deletes it; what cannot be saved stays on the page and is said to be unsaved | the shared `application/diary` tests (`TestDeleting`, `TestASaveThatFails`); `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| I-17 | A share of the reader's is of one cracking and stands as a mark of its own; without two weights that agree there is none | `TestTheShareOfTwoWeights` in `internal/domain/cracked`; `TestMySharesBesideTheTables` in `internal/application` |
| I-18 | A recipe of the reader's opens with the words that nobody has read it for allergens and leads to no allergens, a copy of one held here too | `TestARecipeOfOnesOwn`, `TestALongRecipe` in `internal/application` |
| I-19 | Pages may be drawn at the same time: no drawing keeps anything between two of them | `TestPagesAreDrawnAtOnce`, `TestDrawingsAreMadeAtOnce` in `tests/fit` |

## 2. Layers

```
internal/domain/
  allergens                 what two readings found in the recipes, line by line
  cracked                   the share of kernel in a cracking of the reader's; marks on a scale that keep clear of one another
  crops                     what the lands harvested, crop by crop and year by year; the dots of the map
  foods                     which food of a table is of which nut, what a cup of it weighs, how much of a nut is kernel
  laws                      what rules say of nuts: the names for allergy, the most of a mould poison
  measured                  the sets of measured figures: force, layers, drying, water, roasting, selenium
  tools                     the arithmetic of the Laboratory and what each tool refuses
internal/application        what the app does: Book (the page behind every link and every word it shows), with
                            files for each subject
internal/infrastructure/
  packed                    the data and photographs built in, read and held to itself
internal/ui/
  look                      what the app hands to the shared painters: its size, what About says of its sources
  shot                      one of each kind of screen in both layouts
cmd/inkkernel               the composition root
cmd/packkernel              holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn, no way that leads nowhere
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packkernel` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Read` refuses data that points at something InkKernel does not hold. The outlines of the
countries are the shared module's.

### 3.2 A page is data

InkKernel draws nothing itself. `application.Book` answers a `leaves.Leaf` for each place in the app: a title,
what stands behind the page, its credit, its blocks for each layout and the ways that lead on. The shared `ui/leaf`
measures the blocks, shares the room between them and draws them. What does not fit, a letter the fonts lack and a
word cut short are all told by the painter, so `tests/fit` can hold every page to its place.

### 3.3 A subject

`application/rooms.go` names the pages that are of no one thing; `book.go` names the thirteen subjects and sends a link to the
one it belongs to; `front.go` holds the front page and what has its turn on it. The pages of a thing, a list, a moment, a person,
a study, a recipe and an experiment are those of the shared `application/compendium`; the files of `application` add the pages that
only InkKernel has, such as `cracking.go`, `drying.go`, `inside.go` and `care.go`.

### 3.4 The allergens of a recipe

`readings.json` holds what two readings of each recipe found: the allergen, whether the recipe holds it or may, the line and
the reason. `application/allergens.go` shows them as facts on the recipe's page and line by line on a page of their own. What
goes into a recipe that another one rests on is in `rests.json`. Nothing in the app looks for an allergen among the words of a recipe.

### 3.5 My nuts

What the reader writes down is a `record.Entry` of the shared module: a kind, a number never given again, its fields and its ingredients. `application/mine.go` says which kinds InkKernel
keeps, a tasting, a cracking and a recipe, with the fields of each; the shared `application/diary` writes, changes, deletes and copies them and works out what a recipe costs. The pages that only InkKernel has
are in files of their own: `mytasting.go`, `mycracking.go`, `myshares.go`, `mytogether.go` and `myrecipe.go`.

The nuts offered for an entry are those that a food table held here has. Which shares of the tables stand beside the reader's goes by the nut named in `shares.json`, never by a likeness of names. "Keep this" on the
Edible share tool writes a cracking of the two weights on its dials. A tap that changes an entry is a `leaves.Write`; one that only leads on is a `leaves.To`, so the walk through every page changes nothing.

### 3.6 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. An act on a page is a link to another place, a setting changed or both; no subject has code of its own for a tap.

### 3.7 What is kept

| File | Holds |
|---|---|
| `~/.config/inkkernel/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkkernel/experiments.json` | the settings of the tools |
| `~/.config/inkkernel/notes/` | one file for each thing written about |
| `~/.config/inkkernel/journal.json` | the reader's own entries, handwriting included |
| `~/inkkernel-journal/` | a folder for each day's copy: `entries.json`, `tastings.csv`, `crackings.csv` and `recipes.csv` |
| `~/.cache/inkkernel/articles/` | one file an article, with an index |
| `~/.cache/inkkernel/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and what has its turn on it |
| `domain/almanac`, `infrastructure/compendium`, `application/compendium` | things, moments, people, recipes, warnings and food tables: held, read, held to their sources and shown |
| `domain/kitchen`, `domain/dials` | amounts made more or less, temperatures; the settings of a tool |
| `domain/record`, `domain/ink`, `application/diary`, `infrastructure/records` | the reader's own entries: what one holds, its handwriting, its pages, its file and its copies |
| `application/leaves`, `ui/leaf` | pages as data; the one painter of them; the desk over them |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop` | bookmarks, notes, moves, the head and foot of a page, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/geography`, `domain/countries`, `infrastructure/countries` | the countries of today on a map |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/leafkit`, `testkit/atlaskit`, `archtest` | golden images, the walk through every tap, the fake screen, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| A page | data, laid out by one painter | a layout and a painter for each page | nearly sixty kinds of page in two layouts would be well over a hundred pieces of drawing to keep in step |
| Walnut and pecan | a class of their own with the sentences that disagree | a true nut or a drupe | botanists do not agree |
| A look-alike | a sort of its own | a nut with a mark | no page of food can take it by mistake |
| The allergens of a recipe | data out of two readings | a search for words when the page is drawn | the search gave wrong answers |
| The lists for allergy | each under its own country | one list | they differ; a merged one would be true nowhere |
| Force to crack | the six nuts of one table | figures of several papers on one chart | each laboratory pressed in its own way |
| A curve of squeezing or of roasting | none | a curve that looks measured | no free measured one was found |
| Harvests | in the shell, as FAO counts them | turned into kernels | the share that is kernel differs from nut to nut |
| What is in a nut | one table at a time | a mean of the tables | each table measured nuts of its own |
| A cup | its weight by table and by cut | one weight | whole and ground almonds do not weigh the same |
| The shares of the reader's | a mark for each cracking | a mean | two lots of nuts are not one measurement |
| A share that would be more than all | none, with the reason | a figure over a hundred | the two weights were written the wrong way round |
| The allergens of a recipe of the reader's | none, with the words that nobody has read it | those of the recipe it was copied from | the first change makes them wrong |
| Words for taste | 24 of the app's own beside boxes for the pen | a published wheel | the words are few and nobody else's |
| The counts on the front page | counted from the data | written down | a nut added would make them wrong |
| What has no photograph | a page laid out without one | an empty box or a picture of something else | a picture of something else is a wrong statement |
| The settings of the tools | a file of their own | the bookmarks' file | they outlive the app's run, whatever page it was left on |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.

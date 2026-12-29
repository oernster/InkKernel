# InkKernel: Requirements

Written on 2026-12-29 from the user's plan and the research of the same week. No page was built before its drawings were approved; a page that only a button of a drawn one leads to follows the shape of its kind.

## 1. Introduction

### 1.1 Purpose

From shell to seed: a companion to nuts for the reMarkable Paper Pro. It starts with a question, "Is it a nut?", then opens the
shells class by class. It shows what it took to crack six nuts in one laboratory, when a pecan is dry enough to open and why a drier
nut may hold freer water. From there it goes to the orchard, the harvests, the kitchen, the lists the law keeps for allergy and the
people who grew, grafted and were driven from the trees. A small laboratory works out what the reader weighs. Each statement
says who makes it. What is built in needs no network; a full Wikipedia article is fetched only when the reader asks for one.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Two phases. **Both are in scope.** Each ends in a release; work on the second starts after the first is out.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Is it a nut?, Nuts, Cracking, Science, Making, World, Orchard, Kitchen, What is in it, Care and law, History, Laboratory (eight tools); handwritten notes, bookmarks, Find, a nut of the day |
| 2 | 1.1.0 | My nuts: tastings, what the reader cracked and weighed, the reader's own recipes, side by side; a copy of it all out and in |

Won't this time:

- Native ranges coloured on a map: they are lists of Kew's botanical regions; nobody has looked for free outlines of them (B-1).
- Trade between countries: the figures from 2010 to 2024 are held; no page for them is drawn.
- The 15 kinds that wait for a sound photograph or a sentence (3.15 names them).
- Canada's list for allergy: its words are not cleared for this use (B-4).
- The seven old recipes with bitter almonds. They wait for nothing: they stay out.

Out of scope (decided, not deferred):

- Named varieties as entries of their own: no free words describe them. A variety enters through history or a protected name.
- How to make a poisonous kernel safe, how to gather wild nuts, how to tell an edible one by its looks.
- A dose, an amount to eat, advice on health, a diet or a tally of what was eaten.
- How long nuts keep, unless a food safety authority says it. The trials and the old bulletin that give days are not used.
- Saying that anything is free of an allergen or that a nut off a list is safe.
- What force a hand needs, what tool to buy, what nuts cost in a shop. The reader may write down prices of their own (FR-092).
- Verdicts on a brand, a farm or a way of growing.
- Text written or summarised by AI, animation, sound, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Nut | In this app: a kind in the list, whatever botany calls it. "True nut" is the botanist's word |
| Class | One of ten answers to "Is it a nut?": true nut, walnut and its kin, stone of a drupe, capsule, follicle, pod, cone seed, seed of a fleshy fruit, grown underground, dry fruit |
| Kernel | The part inside the shell that is eaten |
| Shell | The hard wall. In some nuts the fruit made it, in others the seed did |
| Look-alike | One of ten plants with a nut-like seed that is not food in this app |
| Label | What stands behind a page: Sources, Measured, Worked out (the app's own arithmetic), Schematic (a drawing that explains, not to scale) or Yours (what the reader wrote down) |
| Kew's name | The name Kew's checklist accepts. Papers, cooks and laws may use another |
| Cultigen | A plant Kew knows only in cultivation, with no wild home |
| Measurement | One value a study or a table printed, with its unit, its method and its spread |
| Water activity | How free the water in a food is, from 0 to 1; it is not the amount of water |
| Harvest | Tonnes in the shell grown in a country in a year, as FAO gives them |
| Flag | FAO's word for where a figure comes from: official, estimated, worked out by FAO |
| Edible share | Weight of kernels in 100 g of nuts in the shell |
| Protected name | An entry in a public register of the European Union or the United Kingdom, with its state: registered, applied for or published |
| Moment | One dated event with its sort |
| Custom | A way of making, sharing or playing that belongs to a people or a place |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Kew, World Checklist of Vascular Plants
- FAO, FAOSTAT, crops and livestock products
- PMC4125148, the shells of six nuts (CC BY 4.0)
- Regulation (EU) No 1169/2011, Annex II; the same regulation as kept in British law
- FDA, guidance on allergens, January 2025; Food Standards Australia New Zealand, list of tree nuts
- InkCacao: REQUIREMENTS.md, the nearest app in shape
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. A bag from the corner shop is as welcome as a tree in the garden.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in RGB565, taps in
surface pixels and a rotation code on connecting and on every turn.

### 2.4 What the app holds

Counted in the data built in:

| What | Count | What it covers and leaves out |
|---|---|---|
| Kinds | 103 nuts and 10 look-alikes; 15 more wait (3.15) | Species or groups of species with a free page of their own; not every nut there is. No named varieties |
| Classes | 10 | stone of a drupe 29, cone seed 15, true nut 14, fleshy fruit 11, walnut and its kin 10, follicle 8, pod 7, capsule 5, underground 2, dry fruit 2 |
| Studies | 32 open papers with 42 tables | Each holds for its own samples |
| Molecules | 27 | From PubChem |
| Foods | 510 from ten national tables | Canada 115, USDA SR Legacy 113, France 52, Germany 45, United Kingdom 39, Australia 38, Norway 33, Switzerland 29, USDA Foundation 23, Denmark 23. A food may be in several tables |
| Harvests | 18 crops, 1961 to 2024 | Tree nuts and groundnuts are counted in the shell; two rows are oils and one is cashew apples. No row for pecan, macadamia or pine nut: FAO counts them among other nuts |
| Recipes | 116 | Wikibooks 61, Farmer 32, USDA 17, Beeton 6. None cooked by us. Three were left out (FR-058) |
| Moments | 88 | Europe 22, Asia 19, North America 16, Oceania 13, Africa 9, South America 9; 23 are contested. Not a full history |
| People | 24 | Of those with free words |
| Customs | 51 | Those with a free sentence of their own; each names its country |
| Places | 64 | 63 have a position; Khost, Afghanistan, has none in its source |
| Protected names | 103 entries, 69 different names | European Union 61 (55 registered, 5 applied for, 1 published), United Kingdom 42, all registered; 33 names are in both. Other countries' registers are not covered |
| Orchard | 23 subjects | Growing 7, blight and fungus 8, lands and work 6, who takes them 2 |
| Making | 10 steps, 17 products, 4 by-products, 9 tools, 8 faults | |
| Cup weights and shares | 115 and 31 | From food tables |
| Photographs | 212 | One that names a private person, shows a label or shows another plant is not among them |

No free curve of force against squeezing was found, nor one of a nut's warmth while it roasts. No free photograph was found of the work
on pistachio, pecan, macadamia or Brazil nut. No authority's words were found on what rancid oil does to a person.

### 2.5 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkKernel"; its folder is `/home/root/xovi/exthome/appload/inkkernel`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a piece a second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Mass and volume are never exchanged for one another.

### 2.6 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The shared pages for World, History, studies, recipes and the laboratory carry this app without changing how the others look | The other apps' golden images | Before the first page is built |
| A-2 | The authorities' words of 29 December 2026 still stand on the day of release | Reading each address again (FR-086) | The day of release |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every Must is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkKernel shall show a front page with the nut of the day and one tile for each subject of the release; a tap on a tile opens its subject.
Acceptance: 1.0.0 shows twelve tiles; 1.1.0 shows thirteen, My nuts among them, which says "yours to write".

**FR-002 Label of a page** (Must, phase 1)
InkKernel shall show on every page of a subject the word Sources, Measured, Worked out, Schematic or Yours for what is showing.
Acceptance: inspection of the golden images in both layouts.

**FR-003 Credit** (Must, phase 1)
InkKernel shall name on every page the source of its figures, words and pictures with their licence; a photograph also names its maker. A page with
many small pictures may send the reader to each picture's own page for the maker.
Acceptance: a test finds the maker and the licence of every photograph on a page the reader can reach.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkKernel shall show the subject's sources with their licences and what the
subject leaves out. The page of a study, a law or a warning says itself which version it is of or on which day it was read.
Acceptance: each subject names whose words and figures it is told by.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkKernel shall write "not known" in its place.
Acceptance: the walnut's greatest force reads "not known", never 72 N.

**FR-006 Bookmarks** (Must, phase 1)
InkKernel shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkKernel shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkKernel shall draw whatever is showing again in the landscape layout for codes 1 and 2 and in the portrait
layout for codes 0 and 3, keeping the choices, the settings of a tool and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkKernel starts, it shall show the front page. Until it is closed, the choices made and the settings of each tool stay as they were left.
Acceptance: set the kernels to 120 g, go to the front page, open Edible share: it is still 120.

**FR-010 Corner menu** (Must, phase 1)
InkKernel shall offer in the shared corner menu: Back, About these figures, About, Licence and Close InkKernel.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkKernel shall describe each thing with whole sentences of its source, unchanged, from a recorded revision or page. Its own words are kept to
labels, headings, buttons, the short lines these requirements ask for and what it says of its own drawings.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkKernel shall show the Wikipedia article of what is showing in the shared reader and keep it with its
pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkKernel shall say whether Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkKernel shall list what matches: a word of a name starting with them, Kew's name, the cook's
name or a name in its own language. Accents count for nothing. A look-alike shall say NOT FOOD wherever it is found.
Acceptance: "chestnut" lists every nut and every look-alike with the word in one of its names, the three look-alikes marked; "dulcis" lists the almond, "groundnut" the peanut.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkKernel shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, InkKernel shall open the shared notebook for it. A page about no one thing offers no Notes.
Acceptance: a note on a recipe is there after a restart; the list of nuts has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkKernel shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Nut of the day** (Must, phase 1)
InkKernel shall show on the front page one nut that has a photograph of itself. It shall be the same all day, change at midnight by the tablet's
clock and never be a look-alike.
Acceptance: the same date gives the same one on every start; none comes twice before each has come once.

**FR-019 No empty box, no way to nowhere** (Must, phase 1)
If no free picture of a thing is held, then InkKernel shall lay the page out without a place for one. If there is nothing behind a button, then
InkKernel shall leave the button out; an arrow at the end of its row goes grey.
Acceptance: a test finds no empty box and something behind every button.

**FR-020 Key on the page** (Must, phase 1)
InkKernel shall explain on the same page every number, mark, hue and pattern of a map, a chart or a drawing.
Acceptance: each page is looked at beside its key in both layouts; a test holds the numbers of the key of the map to its dots.

**FR-021 Drawn to explain** (Must, phase 1)
Where InkKernel draws a curve, a molecule or a cut that was not measured, it shall write "drawn to explain" or Schematic on the page. It shall draw
no curve of force against squeezing and no curve of roasting as if it were measured.
Acceptance: inspection of the golden images; no such curve is in the data.

### 3.2 Phase 1: Is it a nut?

**FR-022 The question** (Must)
Is it a nut? shall open on five nuts photographed whole, opened and peeled: hazelnut, almond, peanut, Persian walnut, coconut. Each says what it is. It leads to the ten
classes with their numbers.
Acceptance: the five pictures are of one studio series; the numbers of the classes add up to 103.

**FR-023 Whose shell is it?** (Must)
InkKernel shall show four shells cut through, marked Schematic, with what the fruit made and what the seed made told apart by hue and hard parts by
pattern.
Acceptance: the macadamia's shell stands as made by the seed, the hazelnut's as made by the fruit.

**FR-024 One class** (Must)
InkKernel shall show for a class its words, every nut of it with its name and Kew's and the way to the next class.
Acceptance: each of the 103 is in one class. Where the class rests on no sentence, About these figures says that the maker of the app sorted it.

**FR-025 Walnut and pecan left open** (Must)
InkKernel shall give walnuts, hickories and pecans a class of their own, show the sentences that disagree and take no side.
Acceptance: no page calls a walnut or a pecan a true nut or a drupe in the app's own words.

### 3.3 Phase 1: Nuts

**FR-026 The nuts** (Must)
Nuts shall list the 103 with a photograph where one is held; the reader may sort by name, class, place or fat and show one class alone.
Acceptance: each is in the list once; a nut with no figure for fat comes last and says "not known"; no look-alike is in the list.

**FR-027 One nut** (Must)
InkKernel shall show a nut's photograph, class, family, names, home as Kew gives it, words and what it leads to: its figures, recipes, protected
names, moments, places and force, each only where held.
Acceptance: the almond's home reads "none wild: a cultigen".

**FR-028 Two names** (Must)
Where Kew's name differs from the one cooks, papers or a law use, InkKernel shall show both and say whose each is.
Acceptance: the almond shows Prunus amygdalus, Prunus dulcis and Amygdalus communis; the heartnut, argan and paradise nut show two each.

**FR-029 Two nuts side by side** (Must)
When the reader chooses two nuts, InkKernel shall show them side by side, each pair of figures on its own scale and from one table or one laboratory.
Acceptance: walnut and hazelnut show 378 and 431 N; a figure one of them lacks reads "not known".

**FR-030 A danger goes with its nut** (Must)
Where the research holds a caution on a kernel, InkKernel shall show the words of an authority (of the source where no authority's are held) on that nut's
page and on each recipe that uses it.
Acceptance: the apricot kernel carries the warning of the Food Standards Agency; a test finds a caution on every entry whose data has one.

### 3.4 Phase 1: Cracking

**FR-032 What it took to crack them** (Must)
InkKernel shall chart the mean force that cracked six nuts beside the thickness of their shells, from one paper's one table: peanut 76 N, pecan 323,
walnut 378, hazelnut 431, almond 895, macadamia 2,364. No other paper's force stands on that chart.
Acceptance: the almond is the thickest at 3.2 mm; the walnut's greatest force reads "not known"; the page says that force is not strength.

**FR-033 Inside a shell** (Must)
InkKernel shall draw the seven layers of a macadamia's shell to scale with their measured widths; it shall show how the stone cells of a walnut lock together as a
drawing marked Schematic beside what was measured.
Acceptance: the seven widths add up to 2.34 mm and the page gives the paper's own wall of 2.3 mm.

**FR-034 Why the big ones rise** (Must)
InkKernel shall draw a shaken box of nuts at the three counts one study gives, marked Schematic; it shall say which heights are drawn to explain.
Acceptance: 70 and 150 shakes are on the page.

**FR-035 The lever** (Must)
InkKernel shall draw a nutcracker as a lever with both arms measured from the hinge and lead to the lever tool.
Acceptance: no page says what force a hand has or a nut needs.

### 3.5 Phase 1: Science

**FR-037 Dry enough to open** (Must)
InkKernel shall chart the pecans of one study dried for up to 48 hours: whole halves, broken ones and what stayed shut. It shall say that this is one study's nuts.
Acceptance: whole halves read 31 in 100 at the start, 92 at 24 hours and 76 at 48.

**FR-038 How much water, how free** (Must)
InkKernel shall show amount of water and water activity as two scales side by side.
Acceptance: a raw macadamia with 1.46% water reads 0.62; an oven roasted almond with 3.6% reads 0.49.

**FR-039 Fat** (Must)
InkKernel shall chart the fat of nuts by its kinds from one table and draw one molecule of each kind marked as drawn.
Acceptance: the parts of a bar never pass the table's whole fat.

**FR-040 Oil and air, oil and mould** (Must)
InkKernel shall tell rancid oil and mould on two pages; neither shall say that one is a sign of the other.
Acceptance: a test finds no word of aflatoxin on the page on rancid oil.

**FR-041 The oven** (Must)
InkKernel shall show nuts before and after roasting from the studies that measured both, study by study, beside a drawing of heat going in and water coming
out marked Schematic.
Acceptance: no curve of warmth against time is drawn; acrylamide is shown with its method or not at all.

**FR-042 Not every nut** (Must)
InkKernel shall write on every page of measurements whose samples they are.
Acceptance: the page on selenium shows 26 nuts one by one and says nothing of how many to eat.

### 3.6 Phase 1: Making

**FR-044 The steps and the products** (Must)
Making shall open on the ten steps in order, the products, by-products, tools and faults, each opening its page.
Acceptance: the numbers equal those a test counts: 10, 17, 4, 9 and 8.

**FR-045 A machine** (Must)
InkKernel shall draw how a nut becomes butter one stage at a time, marked not to scale and of no one maker's machine.
Acceptance: the page says that nut butter is bits in oil; it never calls it an emulsion.

**FR-046 Cashew shell** (Must)
InkKernel shall say that the shell of the cashew holds a liquid that burns the skin; it shall never tell how to take it out.
Acceptance: the words of the Centers for Disease Control are on the cashew's page.

### 3.7 Phase 1: World

**FR-048 The places** (Must)
World shall open on a map with a dot for each place known for a nut, shape and hue by group, with the key and the numbers on the page.
Acceptance: 63 dots; the page says that Khost has no position; it says "Dots, not regions".

**FR-049 Harvests** (Must)
InkKernel shall chart a crop's harvest by year and by country in tonnes in the shell; a figure that is not official shall say so by pattern and by word. China is the mainland alone.
Acceptance: no page puts tonnes in the shell and grams of kernel on one axis; the page of a nut FAO does not count has no chart.

**FR-050 Protected names** (Must)
InkKernel shall list the protected names with their register, country, sort and state; an application is never shown as protected.
Acceptance: 61 and 42 entries, 5 marked "applied for" and 1 "published". The page says that 31 December 2020 in the British register is the day the older names were carried over.

**FR-051 Customs** (Must)
InkKernel shall list the customs with their country and show one with its words. No picture of a ceremony is shown.
Acceptance: 51; betel chewing is told as history, never as a custom to try.

**FR-052 The bunya gatherings and the pehuén forest** (Must)
InkKernel shall give each a page of its own. The page of the bunya shall say on one page that the gatherings were protected in 1842, that this was repealed in 1860 and that the
Aboriginal people were driven out.
Acceptance: the three facts are visible at once in both layouts.

### 3.8 Phase 1: Orchard

**FR-054 From blossom to blight** (Must)
Orchard shall open on its 23 subjects in groups: growing, blight and fungus, lands and work, who takes them. It shall give no way of treating a trouble with chemicals.
Acceptance: each is reached once.

**FR-055 From catkin to nut** (Must)
InkKernel shall show the two sorts of flower and chart the months from pollen to ripe seed for the nuts whose source gives them.
Acceptance: beech 5 to 6, hazelnut 7 to 8, Korean pine 18.

**FR-056 Who takes them** (Must)
InkKernel shall show the animals that eat and spread nuts with the shares their sources give, "about" and "up to" written as the source writes them.
Acceptance: each share equals its sentence.

### 3.9 Phase 1: Kitchen

**FR-058 The recipes** (Must)
InkKernel shall list the recipes by group, nut or source with the year and the source.
Acceptance: 119 were gathered and 116 are shown; the front page and Kitchen count what is there. Left out are "Granola", whose "Indian walnuts" do not say which nut they are;
"Baked Chestnuts", which rests on a stock that its book has no recipe for; "Toasted Baguette Slices with Pecan Butter, Brie and Apples", which gives one oven two heats that are not the same.

**FR-059 One recipe** (Must)
InkKernel shall show a recipe's amounts and steps as printed, its yield, its source and the words "Not cooked by us". It leads to the tool that makes it larger. The one change
allowed is a range written with a dash, which reads "to".
Acceptance: the command that packs the data finds every line in its source.

**FR-060 Allergens of a recipe, read twice** (Must)
InkKernel shall show with each recipe the allergens of the British list that two readings of what goes in found, line by line, each with the line it stands in. Neither reading was made by a person.
It shall write "Read twice, line by line, from what goes in. Ready-made ingredients differ: read their labels. What is not named is not promised." No word search shall name an allergen: one was tried
and gave wrong answers. No recipe is called free of anything.
Rule: whatever either reading found is told. An ingredient that may hold one (flour, stock, a sauce from a bottle, sprinkles) stands under "May hold" with the reason. What is only in a printed variation, an optional
ingredient or what the dish is served with says so. A recipe that rests on another one shows what goes into that one and takes its allergens over; where that one is not held, the recipe is left out.
Acceptance: a test holds the data to the settled list of the two readings: every recipe shipped is on it and every allergen of it is told; it fails if one is missing.

**FR-061 Food that can hurt** (Must; the failure path of FR-058)
If a recipe holds raw egg, boiling sugar, hot fat or nuts left in water for hours, then InkKernel shall show the words of a food safety or health authority on its page; if none is held for that danger, then
InkKernel shall leave the recipe out.
Acceptance: 33 recipes with hot sugar or hot fat, 7 with egg raw or hardly cooked and 4 with nuts left in water carry the words; a test finds them on each.

**FR-062 Recipes that are never shown** (Must)
InkKernel shall hold no recipe with bitter almonds, raw apricot kernels or a look-alike.
Acceptance: a test over every line of every recipe.

**FR-063 Whole nuts and small children** (Must)
Where a recipe or a product leaves nuts whole, InkKernel shall show the words of the National Health Service on children under five.
Acceptance: the drawn recipe carries them.

**FR-064 A cup of nuts** (Must)
InkKernel shall show what a cup of nuts weighs, by table and by cut; it shall never turn a cup into grams where no table gives it.
Acceptance: whole and ground almonds show two weights.

### 3.10 Phase 1: What is in it

**FR-066 One table at a time** (Must)
InkKernel shall show a food's make-up as one table prints it with the table's name; a trace reads "trace" and a gap "not known". Where several tables hold a nut, it
shall show the spread and never a mean.
Acceptance: the walnut's fat runs from 60.71 to 70.6 g by table.

**FR-067 No verdict** (Must)
InkKernel shall never sort nuts by how good they are for anyone, set a target or name a daily amount.
Acceptance: the only orders offered are by name and by an amount.

### 3.11 Phase 1: Care and law

**FR-069 Lists for allergy, country by country** (Must)
InkKernel shall show the nuts each law or authority names under its own country with its date, for Great Britain, the European Union, the United States and Australia with New Zealand. It shall
never merge two lists and never offer one as advice. It shall say that a nut off a list is not said to be safe.
Acceptance: pine nut stands under the United States and under Australia with New Zealand alone; the American list is that of January 2025; the page says that Canada's list is not here.

**FR-070 A severe reaction** (Must)
InkKernel shall show the words of the National Health Service on a severe reaction with the day of their review and say that 999 is the British number.
Acceptance: the words are visible beside the lists in both layouts.

**FR-071 The look-alikes** (Must)
InkKernel shall show the ten look-alikes as warnings: red frame, NOT FOOD, what they are and what is known of the harm. It shall not say that anyone makes one safe, show it as a food or count it among the nuts.
Acceptance: areca nut, horse chestnut, Japanese horse chestnut, California buckeye, Moreton Bay chestnut, physic nut, tung nut, marking nut, strychnine tree, sago cycad; a test finds none of them behind Nuts, Kitchen or What is in it.

**FR-072 Sweet or horse chestnut** (Must)
InkKernel shall show the two side by side with the warning of the American health institute. It shall never call the horse chestnut "Spanish chestnut".
Acceptance: a test over its pages.

**FR-073 Mould** (Must)
InkKernel shall say in the words of the Food Standards Agency that mouldy food is not to be eaten and show what British law allows, marked as a limit for those who sell.
Acceptance: no page tells how to look for the poison or how to save part of a mouldy nut.

**FR-074 Kernels that hold a poison** (Must)
InkKernel shall give bitter almonds and apricot kernels a warning in an authority's words. It shall give no number of kernels, no dose and no way to make them safe.
Acceptance: a test finds the warning on both; no such number is in the data built in.

### 3.12 Phase 1: History

**FR-076 Through time** (Must)
History shall open on the moments in order below one line of time for each part of the world; the line changes its pace where it is marked. Marks with no room are drawn as one with their number.
Acceptance: the oldest moment stands near 770,000 BC; the 88 add up over the six parts.

**FR-077 One moment** (Must)
InkKernel shall show a moment's date as its source writes it, place, words and source. A contested claim says that it is contested and by whom.
Acceptance: 23 moments carry that word; the cashew in India shows both 1505 and the years 1560 to 1565.

**FR-078 Who did it** (Must)
InkKernel shall say first that Antoine was enslaved, before what he grafted; that the prize of 1876 names him nowhere in the page held; that no one person invented peanut butter; that Carver did not.
Acceptance: inspection of the four pages.

**FR-079 The people** (Must)
InkKernel shall list the people roughly in the order they lived, with a portrait where a sound one is held. Kellogg is never shown without the sentence on eugenics; Vavilov's death in prison and the murder of Mendes are told in plain words.
Acceptance: 24 people; those whose dates are not known say so.

### 3.13 Phase 1: Laboratory

**FR-081 Every tool** (Must)
InkKernel shall list eight tools for 11 pieces of arithmetic and show on each its settings with units and limits, its result, a drawing, its formula, what it takes for granted and Start again; the label is Worked out.
Acceptance: Start again gives the settings of the first start.

**FR-082 What a tool refuses** (Must; the failure path of FR-081)
If a setting is impossible, then InkKernel shall keep the last sound result, name the setting and say why in one line.
Acceptance: each refusal of the table below is shown.

| Tool | Works out | Reference | Refuses |
|---|---|---|---|
| Edible share | kernels ÷ nuts in the shell × 100; what is left over | 250 g and 100 g: 40% and 150 g; with 142 g of shell, 8 g "not weighed" | 0 g in the shell; kernels or parts above the whole |
| How much to crack | kernels ÷ share, rounded up | 200 g at 40%: 500 g; at 37%: 541 g | a share of 0% or above 100% |
| Lever tool | hinge to hand ÷ hinge to nut; how far the hand moves | 150 and 30 mm: 5 times; 2 mm becomes 10 mm; 40 and 80 mm: 0.5 | an arm of 0; a squeeze below 0 |
| Point and plate | force ÷ area | 100 N on 50 mm²: 2 MPa; on 2 mm²: 50 MPa | an area of 0 |
| Weight after drying | start × (100 - water before) ÷ (100 - water after) | 1,000 g from 25% to 5%: 789.5 g | 100% water; more water after than before |
| Another number | amount × wanted ÷ written | ½ cup for 24 is ¾ cup for 36 | a recipe written for 0 |
| Oven temperature | °F to °C and back; ounces to grams | 350 °F: 176.7 °C; 7¼ oz: 205.5 g | below -273.15 °C; a weight below 0 |
| Harvest from land | kg from a hectare × hectares ÷ 1,000 | 2,000 kg and 12.5 ha: 25 t | less than 0 of either |

**FR-083 What a tool does not say** (Must)
InkKernel shall never call what is left over "shell", a water content safe, a lever strong enough or a temperature a colour of roast. Time, temperature and tin do not grow with a recipe; "as desired" stays as it is.
Acceptance: inspection of the golden images.

**FR-084 The source's own temperature** (Must)
Where a recipe prints a temperature in both scales, InkKernel shall keep the source's figures and show its own beside them.
Acceptance: the drawn recipe keeps 175 °C; the tool shows 176.7 °C.

### 3.14 Phase 1: before a release

**FR-086 The law is read again** (Must; a task before each release)
Before a release the maintainer shall read every address behind Care and law again and record the day; a page that has changed is mended before the release.
Acceptance: no date older than 30 days on the day of release; a later review of the National Health Service page on severe reactions is looked for, since the one shown was due again on 21 June 2026.

**FR-087 A picture is looked at** (Must; a task before release)
Before a release each photograph shall be looked at at the size shown; one that names a person, shows a shop's label or another plant is taken out.
Acceptance: the maintainer looks through them all; the caption of one that does not show its nut says so.

### 3.15 The kinds that wait

California walnut, Chinese hickory, castanopsis, matebashii, Siberian pine, African walnut, njangsa, egg nut, bitter kola, okari nut, Malabar chestnut, wild karuka, perah nut, pumpkin seed and sesame.
**FR-088** (Should, phase 1): when a sound photograph and a free sentence are held for one of them, InkKernel shall add it to Nuts; every count on every page is taken from the data. Acceptance: adding one changes the numbers by itself.

### 3.16 Phase 2: My nuts

Each page is drawn in both layouts for the user's approval before it is built.

**FR-089 What My nuts opens on** (Must, phase 2)
When the reader opens My nuts, InkKernel shall show the latest entries of each sort with the ways to all else; while nothing is written, it shall show what can be. The nuts offered for an entry are those that a food table held here has; the reader may write another.
Acceptance: no way leads to a page with nothing on it; no look-alike is among the nuts offered.

**FR-090 A tasting** (Must, phase 2)
When the reader writes down a tasting, InkKernel shall keep it by hand first, by keys where wanted: nut, form, source, date, look, crunch, taste; a rating if wanted. The 24 words offered are the app's own and the page says that they are no standard.
Acceptance: an entry is there after a restart and after an update.

**FR-091 What I cracked** (Must, phase 2)
When the reader keeps a result of Edible share or writes down a cracking, InkKernel shall store the weights, the nut and the day and chart the reader's own shares beside those of the tables. The weight of the shell on the tool is not kept.
Acceptance: 112 g of kernels out of 250 g are 44.8%; two entries of one nut show two marks and never a mean; kernels that weigh more than their nuts give no share and the page says why.

**FR-092 My recipes** (Must, phase 2)
When the reader takes a copy of a recipe or starts one, InkKernel shall keep it apart from those built in and make no statement on its allergens. It shall make the recipe larger or smaller and show what it cost by the reader's own prices, with what has none named.
Acceptance: the copy says that nobody has read it for allergens, on its own page and on every page about it; nine things at 2.00 a kg and 100 g each cost 1.80; the recipe it was copied from stays as it was.

**FR-093 Side by side** (Must, phase 2)
When the reader chooses two or three entries, InkKernel shall show them side by side; what one lacks reads "not written down".
Acceptance: a test with an entry that has only a name.

**FR-094 A copy out and in** (Must, phase 2)
When the reader asks for a copy, InkKernel shall write all entries as JSON and as CSV into one folder on the tablet and name it; when a copy is brought in, it shall say what is new before it adds anything.
Acceptance: a copy brought in twice adds nothing the second time.

**FR-095 A copy or an entry that fails** (Must, phase 2; the failure path of FR-090 to FR-094)
If a copy cannot be read or an entry cannot be saved, then InkKernel shall say so, keep what was entered on the screen and change nothing else.
Acceptance: a file cut short leaves the entries as they were.

**FR-096 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, InkKernel shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

The tests behind them:

| Requirement | The test that fails when it breaks |
|---|---|
| FR-089 | `application`: `TestThePageMyNutsOpensOn`, `TestWhichNutsAreOffered`, `TestEveryPageOfMineLeadsSomewhere` |
| FR-090 | `application`: `TestATastingIsWrittenDown`, `TestTheListsOfEntries`, `TestTasteWords`; `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| FR-091 | `domain/cracked`: `TestTheShareOfTwoWeights`, `TestMarksThatWouldLieOnOneAnother`; `application`: `TestACrackingHasItsShare`, `TestKeepThisMakesACracking`, `TestMySharesBesideTheTables` |
| FR-092 | `application`: `TestARecipeOfOnesOwn`, `TestALongRecipe`, `TestNoPromiseInMyNuts`; `tests/fit`: `TestEveryCopyOfAHeldRecipeFits` |
| FR-093 | `application`: `TestSideBySide` |
| FR-094 | `application`: `TestACopyOutAndIn`; `TestCopies` in the shared `infrastructure/records` |
| FR-095 | `application`: `TestWhatCouldNotBeRead`; `tests/fit`: `TestThePagesUnderWayFit`; `TestCopiesThatAreBroken` and `TestASaveThatFails` in the shared module |
| FR-096 | `application`: `TestDeletingACracking`; `TestDeleting` in the shared `application/diary` |

### 3.17 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | The command that packs the data, run over the kept sources |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with the reference values of FR-082 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | The reference cases of the tools; the data keeps each value as printed |
| NFR-COUNT-001 | Every count shown is taken from the data when it is drawn | A test that adds an entry and finds the new number |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: areas differ in pattern, dots in shape, parts carry names | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px; what is tapped is at least 78 px high, its gap included | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every nut, recipe, custom or protected name; that a study's figures are those of the reader's nuts. Both are said in About these figures.

### 3.18 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.19 Data requirements

- **Nuts and look-alikes:** a stable name, class with the sentence behind it, Kew's name and home, other names with whose they are, words, caution, photograph. A look-alike is a type of its own, so that no page of food can take one.
- **Measurements:** the value as printed, unit, method, samples, spread; whether it is held back and why.
- **Foods:** the table's text and the number read from it, kept apart.
- **Harvests:** crop, country, year, tonnes, flag.
- **Recipes:** amounts and steps as printed, source and revision, cautions, the two readings for allergens (FR-060).
- **Laws and warnings:** the words, the body, the country, the day of its review and the day it was read.
- **Moments, people, customs, places, protected names, orchard, making:** words with their source and what each leads to.
- **State kept on the tablet:** bookmarks, notes, settings of the tools and articles; from 1.1.0 the reader's own entries. They stay until the reader deletes them; no update removes them.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia, Wikibooks | CC BY-SA 4.0 | Sentences, 61 recipes and articles, each from a recorded revision |
| Open papers | CC BY 4.0; two are CC BY 3.0 | Measurements and sentences |
| Kew, World Checklist of Vascular Plants | CC BY 3.0 | Names and homes |
| FAOSTAT | CC BY 4.0 with terms of FAO's own (B-6) | Harvests |
| USDA food tables, bulletin of 1970 | CC0 or a work of the United States government | Foods, cups, 17 recipes, sentences |
| Food tables of the United Kingdom, Canada, France, Germany, Denmark, Australia, Norway, Switzerland | Open government licences; CC BY 4.0; Switzerland's own terms with the source named | Foods, edible shares |
| Farmer (died 1915), Beeton (died 1865) | Out of copyright | 38 recipes |
| British law, Food Standards Agency, National Health Service, British register | Open Government Licence v3.0 | Lists, limits, warnings, 42 entries |
| European Union law and register | Free reuse with the source named; CC BY 4.0 | List, 61 entries |
| FDA, CDC, American health institutes | Works of the United States government | List, warnings |
| Food Standards Australia New Zealand | The list as facts; the licence of its page was not found | Names alone, never its sentences |
| PubChem | Free to use | Shapes of molecules |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with maker, licence and links to both |
| Natural Earth | Public domain | Maps |

A photograph that was cropped says so in About these figures and keeps its licence. The law shown is that of 29 December 2026. An agreement between the United Kingdom and the
European Union on food rules was signed on 20 November 2026; British figures may move with it. InkKernel is not connected with any of these bodies nor with any maker; it uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling and its marks. Names in other languages keep their accents; those in letters the type does not hold are written in Latin letters.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is an allergen missed: FR-060, FR-069 and FR-070 answer it. The next is a poisonous seed taken for food: FR-014, FR-071, FR-072 and FR-074. The next is a choking child:
FR-063. Then hot sugar, hot fat and raw egg: FR-061. Then a study's figure taken for the reader's own nuts: FR-042.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Species and cultivars, with walnut and hazelnut varieties | Species alone; varieties through protected names and moments | No free words describe varieties |
| 20 to 30 profiles at launch, 60 to 100 later | 103 at launch | The research found them; each has a free page |
| Measured force curves | One table of peak forces for six nuts | No free paper prints a curve as numbers |
| An interactive roasting curve | Before and after, from two studies | No free curve of warmth against time |
| Nut butter as an emulsion | Bits in oil that settle | The research corrected it |
| Layers for native range, growing and use | Dots for places, tonnes by country | Outlines of Kew's regions were not looked for |
| One official definition of tree nuts, jurisdiction by jurisdiction | Four lists side by side, never one | The lists differ and the American one changed in 2025 |
| Tested recipes in masses | Recipes as their sources print them, not cooked by us | None could be tested; most are in cups |
| Allergens for every ingredient | Read twice, line by line, before release; neither reading by a person (FR-060) | A word search got it wrong |
| Pairing guide, flavour vocabulary | Left out | No free source; not to be written by AI |
| Production, water and emissions compared | Harvests alone | No comparable free figures were found |
| Storage and shelf life | What rancid oil and mould are | No keeping time without an authority |
| Discover, Botany, Reference as sections | Twelve tiles, thirteen with My nuts, named for what they hold | As the other apps |
| My Notes as a section of the first release | Notes on every page now, My nuts as 1.1.0 | The book need not wait for the journal |
| Shell browns, parchment, olive | Pure colours on white | Muted shades read as grey on this panel |
| Original editorial prose | Sentences of the sources, unchanged | No text written by AI |

The research also found slips in its sources: the walnut's greatest force is a misprint; a government page wrongly calls the horse chestnut "Spanish chestnut"; one recipe gives 400 °F as 250 °C and is left out.

## Appendix B: Questions that were settled

| ID | Question | Settled |
|---|---|---|
| B-1 | Free outlines of Kew's botanical regions, for maps of where nuts are at home | Not looked for in this release; dots and names serve |
| B-2 | Who reads the recipes for allergens | Two readings were made apart from one another, neither by a person; whatever either found is told (FR-060) |
| B-3 | The words on burns, raw egg and nuts left in water | Read afresh from the National Health Service and the Food Standards Agency |
| B-4 | Leave to show Canada's list | Not asked for; the page says that the list is not here |
| B-5 | The list of Australia and New Zealand, whose page's licence was not found | The names of the nuts are shown, since they are facts; no sentence of the page is copied |
| B-6 | FAO's own terms on commercial use | Accepted, as for InkBrew and InkCacao |
| B-7 | The areca nut | A look-alike: a warning with its history, never a food |

## Appendix C: Page by requirement

Every page is drawn in both layouts. FR-002, FR-003, FR-008, FR-010, FR-011 and FR-019 to FR-021 hold for each. FR-006, FR-007, FR-012, FR-013, FR-016 and FR-017 use the shared pages of the other apps and were not drawn again.

| Page | Drawing | Requirements |
|---|---|---|
| Front page | FRONT | FR-001, FR-009, FR-018 |
| Contents | CONTENTS | FR-001 |
| Is it a nut? | ISNUT | FR-022 |
| Whose shell is it? | SHELLCUT | FR-023 |
| True nuts, one class | CLASS | FR-024 |
| The walnut quarrel | WALNUTQ | FR-025 |
| Nuts | NUTS | FR-026, FR-088 |
| Almond, one nut | NUT | FR-027, FR-028, FR-030, FR-074 |
| Two nuts side by side | COMPARE | FR-005, FR-029 |
| Whose name is it? | NAMES | FR-028 |
| Cracking | CRACKING | FR-035 |
| What it took to crack them | FORCE | FR-005, FR-032 |
| Inside a macadamia's shell | WALL | FR-033 |
| A jigsaw of stone cells | PUZZLE | FR-033 |
| Why the big ones rise | SHAKEN | FR-034 |
| Science | SCIENCE | FR-042 |
| Dry enough to open | DRYPECAN | FR-037 |
| How much water, how free | WATER | FR-038 |
| Three tails | TAILS | FR-039 |
| Oil shut in its cell | OILCELL | FR-042 |
| How oil goes rancid | RANCID | FR-040 |
| What the oven does | ROAST | FR-041 |
| Oil on top of the butter | OILTOP | FR-042, FR-045 |
| Nut by nut | SELEN | FR-042 |
| Making | MAKING | FR-044, FR-046 |
| From nut to butter | MILL | FR-045 |
| Marzipan, one product | MARZIPAN | FR-044, FR-050 |
| World | WORLD | FR-020, FR-048 |
| Harvests | HARVEST | FR-049 |
| Protected names | PROTECT | FR-050 |
| Customs | CUSTOM | FR-051 |
| The bunya gatherings | BUNYA | FR-052 |
| The pehuén forest | PEHUEN | FR-052 |
| Orchard | ORCHARD | FR-054 |
| From catkin to nut | FLOWERS | FR-055 |
| Who takes them | BEASTS | FR-056 |
| Kitchen | KITCHEN | FR-058, FR-061, FR-062 |
| Libyan almond ghraiba, one recipe | RECIPE | FR-059, FR-060, FR-063, FR-084 |
| Allergens, line by line | not drawn before it was built | FR-060 |
| A cup of nuts | MEASURES | FR-064 |
| What is in it | INSIDE | FR-066, FR-067 |
| Care and law | CARE | FR-074, FR-086 |
| Named for allergy | ALLERGY | FR-069, FR-070 |
| Look-alikes | LOOKALIKE | FR-071 |
| Sweet or horse chestnut? | HORSE | FR-072 |
| Mould | MOULD | FR-040, FR-073 |
| History | HISTORY | FR-076 |
| The paper shell pecan, one moment | MOMENT | FR-077, FR-078 |
| People | PEOPLE | FR-079 |
| Laboratory | LABORATORY | FR-081 |
| Edible share | SHARE | FR-081 to FR-083 |
| How much to crack | BUY | FR-081 to FR-083 |
| Lever tool | LEVER | FR-035, FR-081 to FR-083 |
| Point and plate | POINT | FR-081 to FR-083 |
| Weight after drying | DRY | FR-081 to FR-083 |
| Another number | SCALE | FR-081 to FR-083 |
| Oven temperature | TEMPS | FR-081 to FR-084 |
| Harvest from land | LAND | FR-081 to FR-083 |
| My nuts, at a glance and while nothing is written | MINE | FR-089 |
| All tastings, all crackings | LISTS | FR-090, FR-091 |
| A tasting; its taste words | TASTING, WORDS | FR-090 |
| A cracking; one kept from the tool | CRACKED | FR-091 |
| My shares and the tables | MYSHARES | FR-091 |
| My recipes; one; one of its ingredients; made larger or smaller; what it cost | MYRECIPES, MYRECIPE | FR-092 |
| Choosing entries; two or three side by side | PICK, BESIDE | FR-093 |
| A copy out; a copy in | COPY, COMING | FR-094, FR-095 |
| Asking before an entry goes | DELETE | FR-096 |
| Find | FIND | FR-014, FR-015 |
| About InkKernel | ABOUT | FR-004, FR-087 |

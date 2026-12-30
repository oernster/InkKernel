# InkKernel

From shell to seed: a companion to nuts for the eInk reMarkable Paper Pro device

![The front page in landscape: the nut of the day beside the thirteen subjects](docs/inkkernel-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkkernel-front-portrait.png).*

It starts with a question: is it a nut? From there it opens the shells class by class, shows what it took to crack six of them, follows a
pecan while it dries, then goes to the orchard, the harvests, the kitchen, the lists that laws keep for allergy and the people who grew and grafted the
trees. My nuts is for what you tasted, cracked and cooked yourself. What is built in needs no network; a full Wikipedia article is fetched only when you ask for one.

> **Commercial licences available.** InkKernel is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
cracks nuts, cooks with them, grows them or wonders what they are. A bag from the corner shop is as welcome as a tree in the garden.

![The portrait front page: the nut of the day over the thirteen subjects](docs/inkkernel-front-portrait.png)

![My shares and the tables in landscape: five nuts in rows, each cracking a yellow disc of its own beside the marks of the food tables](docs/screens/inkkernel-mine-shares-landscape.png)

*My nuts, with entries made up for the picture. Each cracking is a mark of its own, never a mean.*

## Who it is not for

- An unmodified tablet.
- Anyone who wants advice on health, a diet or how many nuts to eat: the app gives none.
- Anyone who has to avoid an allergen and needs a promise: no recipe is called free of anything and no nut off a list is called safe.
- Anyone who wants to gather wild nuts, tell an edible one by its looks or make a poisonous one safe: it says nothing on any of them.
- Anyone who wants to know how long nuts keep, what they cost in a shop, which brand to buy or which nutcracker is strong enough. The only prices are those you write down yourself.

## What it does

- **Is it a nut?** 103 kinds in ten classes, from true nuts to seeds of cones. Walnut and pecan keep a class of their own, since botanists disagree.
- **Nuts:** each with its class, its names, its home as the Royal Botanic Gardens, Kew, gives it and what it leads to. Two of them side by side.
- **Cracking:** the force that broke six nuts in one laboratory, the seven layers of a macadamia's shell drawn to scale, how the stone cells
  of a walnut lock together, a nutcracker as a lever and 15 kinds of cracker.
- **Science:** when a pecan is dry enough to open, how free the water in a nut is, its fats, rancid oil, the oven, 32 studies and 27 molecules.
- **Making:** 10 steps, 17 products, 4 by-products, 9 tools and 8 faults.
- **World:** 64 places known for a nut, harvests of 18 crops from 1961 to 2024 as FAO counts them, 103 entries of protected names in two registers, 51 customs.
- **Orchard:** 23 subjects, from the catkin to the blights and the animals that carry nuts away.
- **Kitchen:** 116 recipes as they were printed, each with its source. None was cooked for the app. What a cup of nuts weighs, by table and by cut.
- **What is in it:** 510 foods in ten tables of nine countries, one table at a time.
- **Care and law:** the nuts that Great Britain, the European Union, the United States and Australia with New Zealand name for allergy, each list under its own country; mould;
  ten look-alikes that are not food, shown as warnings.
- **History:** 88 dated moments, 23 of them contested, with 24 people. Slavery, dispossession and eugenics are told plainly.
- **Laboratory:** eight tools: edible share, how much to crack, a lever, a point and a plate, weight after drying, a recipe for another number, oven temperature, harvest from land.
- **My nuts:** your own, by hand or by keys. Tastings with look, crunch and taste, a rating and 24 taste words of the app's own list; crackings with their two weights, the share of kernel
  worked out and that share beside the food tables; recipes of your own or copied from one held here, made larger or smaller, with what they cost by your own prices. Set two or three tastings
  or crackings side by side. One button writes a copy of it all on the tablet; it can be brought in again.
- **Nut of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out, Schematic or Yours. What no source gives is
written "not known". A study's figures are those of its own nuts, not of yours. InkKernel
does not hold every nut, recipe, custom or protected name.

What you write in My nuts is kept until you delete it. InkKernel does not check it. It does not run while it is closed, so it reminds you of nothing. Its 24 taste words are no standard and a stale
word is no test of a nut. A share of yours beside that of a table proves little: the nuts were not the same. A copy holds no page of Notes.

### Allergens

Each recipe shows the allergens found in it, line by line, with what it may hold and why. The recipes were read twice, line by line, from what goes in; neither reading was
made by a person. Ready-made ingredients differ: read their labels. What is not named is not promised.

Nobody has read a recipe of your own, not even one copied from a recipe held here: its page says so at the top and InkKernel tells you nothing of the allergens in it.

### What leaves the tablet

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
its public page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; open papers; a bulletin of the U.S. Department of Agriculture |
| Names and homes | [World Checklist of Vascular Plants](https://powo.science.kew.org/) of the Royal Botanic Gardens, Kew |
| Recipes | [Wikibooks](https://en.wikibooks.org); two old cookery books; the same bulletin |
| Harvests | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Force, shells, drying, roasting | open papers under CC BY 4.0 |
| Food tables | of the United States (two), Canada, Britain, Germany, France, Denmark, Switzerland, Norway and Australia |
| Laws and lists | [legislation.gov.uk](https://www.legislation.gov.uk); EUR-Lex; the U.S. Food and Drug Administration; Food Standards Australia New Zealand |
| Protected names | the registers of the European Union and the United Kingdom |
| Warnings | the NHS website; the Food Standards Agency; health authorities of the United States |
| Molecules | [PubChem](https://pubchem.ncbi.nlm.nih.gov) |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | 212 of [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkKernel/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkKernel and press Install.
4. Open AppLoad on the tablet and start InkKernel.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkKernel.git
Set-Location InkKernel
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkKernel.git
cd InkKernel
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## More screens

- [A cracking of your own](docs/screens/inkkernel-mine-cracking-landscape.png)
- [A tasting](docs/screens/inkkernel-mine-tasting-portrait.png)
- [A recipe of your own](docs/screens/inkkernel-mine-recipe-portrait.png)
- [Three tastings side by side](docs/screens/inkkernel-mine-side-landscape.png)

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does, with how each rule is checked
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkKernel takes about 61 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, My nuts, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkKernel is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkKernel" width="120"></a>

## Licence

© Oliver Ernster. InkKernel's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.

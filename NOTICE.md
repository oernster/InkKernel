# What each licence covers

InkKernel's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkKernel.

The files are in `internal/infrastructure/packed/data`.

## Words

`things.json`, `moments.json` and `people.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **Open papers:** under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). [SOURCES.md](SOURCES.md) names each.
- **Nuts in Family Meals, 1970**, of the U.S. Department of Agriculture: a work of the government of the United States.

The app names the source beside what it gave.

## Recipes

`recipes.json` holds recipes of Wikibooks (CC BY-SA 4.0), of the bulletin of 1970 named above and of two books out of copyright:
Fannie Merritt Farmer's Boston Cooking-School Cook Book and Isabella Beeton's Book of Household Management. Each names its source. The amounts and the
steps are as printed; a range written with a dash reads "to". What goes into the recipes that some of them rest on is in `rests.json`, from the same
books.

`readings.json` holds what two readings of the recipes found of allergens. It is part of the app's own work.

## Warnings

`warnings.json` holds words of the NHS website and of the Food Standards Agency. Contains public sector information licensed under the
[Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). The words of the U.S. Food and Drug
Administration, of the Centers for Disease Control and of the National Center for Complementary and Integrative Health are works of the government of
the United States.

## Laws

`laws.json` holds names, limits and words of rules:

- Regulations (EU) No 1169/2011 and (EC) No 1881/2006 as kept in British law, from legislation.gov.uk: Open Government Licence v3.0.
- Regulation (EU) No 1169/2011 from EUR-Lex: reuse is allowed with the source named.
- 21 CFR 164 and the guidance on allergens of the U.S. Food and Drug Administration: works of the government of the United States.
- The list of Food Standards Australia New Zealand: the names of the nuts alone. The licence of its page was not found, so no sentence of it is used.

The law shown is that of the day it was read.

## Names and homes of the plants

The botanical names and the native lands are those of the World Checklist of Vascular Plants of the Royal Botanic Gardens, Kew,
under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).

## Protected names

The entries come from the European Union's register of geographical indications (CC BY 4.0) and from the United Kingdom's register of protected
food names (Open Government Licence v3.0).

## Harvests

`crops.json` holds figures taken from FAO. FAOSTAT: Production, Crops and livestock products. Licence:
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of nuts alone are kept, each with its flag. No figure is changed. FAO does not
  endorse InkKernel, its views or its use of the figures.

## Measured figures

`measured.json` and `tables.json` hold figures of open papers as they were printed, under CC BY 4.0.
[SOURCES.md](SOURCES.md) names each with its address.

## Food tables

`foods.json`, `cups.json`, `cuts.json` and `shares.json` hold rows of ten tables of nine countries. No value is changed.

- [Ciqual 2025](https://ciqual.anses.fr/), France; [Bundeslebensmittelschlüssel 4.0](https://blsdb.de/), Germany;
  [Frida 6.1](https://frida.fooddata.dk/), Denmark; the [Norwegian Food Composition Table 2026](https://www.matvaretabellen.no/); the
  [Australian Food Composition Database 3](https://www.foodstandards.gov.au/science-data/food-composition-databases): CC BY 4.0.
- McCance and Widdowson's The Composition of Foods Integrated Dataset 2021 (CoFID): Open Government Licence v3.0.
- [Canadian Nutrient File](https://open.canada.ca/en/open-government-licence-canada): contains information licensed under the Open
  Government Licence of Canada.
- [Swiss Food Composition Database 7.1](https://naehrwertdaten.ch/): free to use with its source named.
- U.S. Department of Agriculture, Agricultural Research Service, FoodData Central, SR Legacy and Foundation Foods:
  [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Molecules

The atoms of `molecules.json` stand where [PubChem](https://pubchem.ncbi.nlm.nih.gov/) has them.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made to fit the page; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

InkKernel is not connected with any of these bodies, nor with any maker of nuts, foods or tools; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.

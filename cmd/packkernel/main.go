// Command packkernel holds the data built into the app to its published sources (REQUIREMENTS.md 6) and makes the
// photographs. The lists it reads are the ones built in, in internal/infrastructure/packed/data: it changes
// none of them and says what is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packkernel
//	go run ./cmd/packkernel -only photographs
//	go run ./cmd/packkernel -kept
package main

import (
	"regexp"

	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkkernel/internal/application"
	"inkkernel/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "InkKernel-research/0.1 (https://paperdev.ink/)"

var heads = sources.Heads{
	Photographs: "# Sources of what is built in\n\n`cmd/packkernel` writes this file from the data built into InkKernel, so the two always agree.\n[NOTICE.md](NOTICE.md) says what each licence covers.\n\n## Photographs and pictures\n\nEach is made to fit the page and is otherwise unchanged; one marked \"cropped\" shows a part of the picture alone.\n\n| What | Picture | Maker | Licence |\n|---|---|---|---|\n",
	Articles:    "\n## Articles of Wikipedia\n\nQuoted sentences, each held to the revision named.\n\n",
	Pages:       "\n## Books, papers, tables and other pages\n\n| Source | Terms |\n|---|---|\n",
	Foot:        "\nThe harvests are those of FAO, FAOSTAT, Production: Crops and livestock products, CC BY 4.0. The outlines of the countries are those of Natural Earth, public domain.\n",
}

// kept is an address that names a page by another in which its words stand whole.
type kept struct {
	named *regexp.Regexp
	at    string
}

// elsewhere is where the words of an address are: those of a book of Project Gutenberg in its own page, those of a
// paper and of a law of the United Kingdom or of the Union in the text their publishers hand to machines. Three papers
// are held whole by their first keeper alone.
var elsewhere = []kept{
	{regexp.MustCompile(`^https://www\.gutenberg\.org/ebooks/(\d+)$`), "https://www.gutenberg.org/cache/epub/${1}/pg${1}-images.html"},
	{regexp.MustCompile(`^https://pmc\.ncbi\.nlm\.nih\.gov/articles/PMC(7026095|12737836|10203267)/$`), "https://eutils.ncbi.nlm.nih.gov/entrez/eutils/efetch.fcgi?db=pmc&retmode=xml&id=${1}"},
	{regexp.MustCompile(`^https://pmc\.ncbi\.nlm\.nih\.gov/articles/(PMC\d+)/$`), "https://www.ebi.ac.uk/europepmc/webservices/rest/${1}/fullTextXML"},
	{regexp.MustCompile(`^https://www\.legislation\.gov\.uk/eur/(2011/1169/annex/II|2006/1881/annex)$`), "https://www.legislation.gov.uk/eur/${1}/data.xht?view=snippet&wrap=true"},
	{regexp.MustCompile(`^https://eur-lex\.europa\.eu/eli/reg/2011/1169/oj$`), "http://publications.europa.eu/resource/cellar/519f20de-6cb8-46d0-b02f-412e34d5a653.0018.03/DOC_1"},
	{regexp.MustCompile(`^https://eur-lex\.europa\.eu/eli/reg/2023/915/oj$`), "http://publications.europa.eu/resource/cellar/791311ae-eae0-11ed-a05c-01aa75ed71a1.0006.03/DOC_1"},
}

func at(address string) (string, error) {
	for _, k := range elsewhere {
		if k.named.MatchString(address) {
			return k.named.ReplaceAllString(address, k.at), nil
		}
	}
	return address, nil
}

// quoted is what of the app is in the words of others.
func quoted(h application.Held) compendium.Quoted {
	return compendium.Quoted{Of: h.Almanac, Words: packed.Words(h), Also: packed.Figures(h), Heads: heads, Within: compendium.Photographs}
}

func parts(h application.Held, by sources.Holding) []sources.Part {
	return quoted(h).Parts(by, sources.Reading{At: at}, canvas.Whole)
}

func main() {
	sources.Command(agent, func(by sources.Holding) ([]sources.Part, error) {
		h, err := packed.Load()
		if err != nil {
			return nil, err
		}
		return parts(h, by), nil
	})
}

package packed

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"inkkernel/internal/application"
)

// Words are the sentences of others that stand outside the almanac: what goes into the recipes that others rest on and
// what a law asks of a food. cmd/packkernel holds each to its source.
func Words(h application.Held) (out []sources.Told) {
	add := func(of string, from cited.Source, some ...[]string) {
		for _, s := range some {
			out = append(out, sources.Told{Of: of, Words: cited.Words{Sentences: s, From: from}})
		}
	}
	for _, r := range h.Rests {
		add(r.ID, r.From, r.Goes, r.How)
	}
	for _, s := range h.Laws.Standards {
		add(s.Name, s.From, s.Words)
	}
	return out
}

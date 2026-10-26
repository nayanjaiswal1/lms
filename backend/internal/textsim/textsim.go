// Package textsim scores how alike two short strings are, the same way
// Postgres pg_trgm's similarity() does, for matches made in Go rather than SQL.
package textsim

import (
	"strings"
	"unicode"
)

// Similarity is pg_trgm's similarity(a, b): the Jaccard index of the two
// strings' trigram sets, where each lower-cased alphanumeric word is padded
// with two leading spaces and one trailing space. 1 is identical, 0 shares nothing.
func Similarity(a, b string) float64 {
	ta, tb := trigrams(a), trigrams(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	shared := 0
	for t := range ta {
		if _, ok := tb[t]; ok {
			shared++
		}
	}
	return float64(shared) / float64(len(ta)+len(tb)-shared)
}

func trigrams(s string) map[string]struct{} {
	out := map[string]struct{}{}
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, w := range words {
		padded := []rune("  " + w + " ")
		for i := 0; i+3 <= len(padded); i++ {
			out[string(padded[i:i+3])] = struct{}{}
		}
	}
	return out
}

package mistakes

import (
	"regexp"
	"slices"
	"strings"

	"github.com/mindforge/backend/internal/textsim"
)

// snapSimilarity is the knowledge layer's snap threshold, so a label snaps the
// way a concept does.
const snapSimilarity = 0.6

// CategoryCount is one existing category label and how many mistakes carry it.
type CategoryCount struct {
	Label string
	N     int
}

var nonAlnum = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func labelKey(s string) string { return nonAlnum.ReplaceAllString(strings.ToLower(s), "") }

// sameCategory says two labels name one kind of mistake: equal ignoring case and
// punctuation, or trigram-similar. A label that merely contains another's word
// ("SQL injection" / "SQL") is a distinct topic and never merges.
func sameCategory(a, b string) bool {
	if ka := labelKey(a); ka != "" && ka == labelKey(b) {
		return true
	}
	return textsim.Similarity(a, b) >= snapSimilarity
}

// SnapCategory returns the existing label that category collapses into (the most
// used, then the shortest), or category itself when none matches.
func SnapCategory(category string, existing []CategoryCount) string {
	var best *CategoryCount
	for i := range existing {
		if !sameCategory(category, existing[i].Label) {
			continue
		}
		if best == nil || better(existing[i], *best) {
			best = &existing[i]
		}
	}
	if best == nil {
		return category
	}
	return best.Label
}

// better orders candidates: higher count, then shorter label, then alphabetical.
func better(a, b CategoryCount) bool {
	if a.N != b.N {
		return a.N > b.N
	}
	if len(a.Label) != len(b.Label) {
		return len(a.Label) < len(b.Label)
	}
	return a.Label < b.Label
}

// CanonicalMap clusters a user's labels and maps every label that is not its
// cluster's canonical one to it. Labels are taken most used first, each joining
// the first canonical it matches, so the result is stable across runs.
func CanonicalMap(labels []CategoryCount) map[string]string {
	sorted := slices.Clone(labels)
	slices.SortFunc(sorted, func(a, b CategoryCount) int {
		if better(a, b) {
			return -1
		}
		if better(b, a) {
			return 1
		}
		return 0
	})
	var canon []CategoryCount
	out := map[string]string{}
	for _, l := range sorted {
		if c := SnapCategory(l.Label, canon); c != l.Label {
			out[l.Label] = c
			continue
		}
		canon = append(canon, l)
	}
	return out
}

package mistakes

import (
	"regexp"
	"slices"
	"strings"

	"github.com/nayanjaiswal1/kit/textsim"
)

const snapSimilarity = 0.6

type CategoryCount struct {
	Label string
	N     int
}

var nonAlnum = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func labelKey(s string) string { return nonAlnum.ReplaceAllString(strings.ToLower(s), "") }

func sameCategory(a, b string) bool {
	if ka := labelKey(a); ka != "" && ka == labelKey(b) {
		return true
	}
	return textsim.Similarity(a, b) >= snapSimilarity
}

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

func better(a, b CategoryCount) bool {
	if a.N != b.N {
		return a.N > b.N
	}
	if len(a.Label) != len(b.Label) {
		return len(a.Label) < len(b.Label)
	}
	return a.Label < b.Label
}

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

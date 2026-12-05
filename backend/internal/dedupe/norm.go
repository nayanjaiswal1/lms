package dedupe

import (
	"slices"
	"strings"
	"unicode"
)

func Norm(s string) string { return strings.Join(words(s), " ") }

func words(s string) []string {
	s = strings.NewReplacer("&", " and ", "+", " and ").Replace(strings.ToLower(s))
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, w := range f {
		f[i] = singular(w)
	}
	return f
}

func singular(w string) string {
	if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") &&
		!strings.HasSuffix(w, "us") && !strings.HasSuffix(w, "is") {
		return w[:len(w)-1]
	}
	return w
}

var stopWords = map[string]bool{
	"a": true, "an": true, "and": true, "the": true, "of": true, "for": true, "to": true, "in": true, "on": true,
	"with": true, "vs": true, "v": true, "is": true, "are": true, "how": true, "what": true, "why": true, "my": true,
	"part": true, "note": true, "day": true,
}

func terms(s string) []string {
	var out []string
	for _, w := range words(s) {
		if len(w) < 2 || stopWords[w] || isDigits(w) || slices.Contains(out, w) {
			continue
		}
		out = append(out, w)
	}
	return out
}

func isDigits(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
}

func numbers(s string) []string {
	var out []string
	for _, n := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsDigit(r) }) {
		n = strings.TrimLeft(n, "0")
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

func numbersDiffer(a, b string) bool {
	na, nb := numbers(a), numbers(b)
	return len(na) > 0 && len(nb) > 0 && !slices.Equal(na, nb)
}

func sameName(a, b string) (exact, similar bool) {
	wa, wb := words(a), words(b)
	if strings.Join(wa, " ") == strings.Join(wb, " ") {
		return true, false
	}
	if len(wa) > len(wb) {
		wa, wb = wb, wa
	}
	if len(wa) == 0 {
		return false, false
	}
	for _, s := range wa {
		if s == "and" {
			continue
		}
		if !slices.ContainsFunc(wb, func(l string) bool { return l == s || (len(s) >= 4 && strings.HasPrefix(l, s)) }) {
			return false, false
		}
	}
	return false, true
}

package codesim

import (
	"hash/fnv"
	"slices"
	"strings"
	"unicode"
)

const (
	shingleTokens = 5
	minTokens     = 25
)

var hashCommentLanguages = map[string]bool{
	"python": true, "python3": true, "ruby": true, "bash": true, "sh": true, "shell": true, "perl": true, "r": true,
}

func Fingerprint(language, src string) []int64 {
	toks := Tokens(language, src)
	if len(toks) < minTokens {
		return nil
	}
	set := make([]int64, 0, len(toks)-shingleTokens+1)
	for i := 0; i+shingleTokens <= len(toks); i++ {
		h := fnv.New64a()
		for _, t := range toks[i : i+shingleTokens] {
			_, _ = h.Write([]byte(t))
			_, _ = h.Write([]byte{0})
		}
		set = append(set, int64(h.Sum64()))
	}
	slices.Sort(set)
	return slices.Compact(set)
}

func Tokens(language, src string) []string {
	hashComments := hashCommentLanguages[strings.ToLower(language)]
	rs := []rune(src)
	var out []string
	for i := 0; i < len(rs); {
		c := rs[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case hashComments && c == '#':
			i = skipLine(rs, i)
		case !hashComments && c == '/' && i+1 < len(rs) && rs[i+1] == '/':
			i = skipLine(rs, i)
		case !hashComments && c == '/' && i+1 < len(rs) && rs[i+1] == '*':
			end := indexFrom(rs, i+2, "*/")
			if end < 0 {
				i = len(rs)
			} else {
				i = end + 2
			}
		case c == '"' || c == '\'' || c == '`':
			j := stringEnd(rs, i)
			out = append(out, string(rs[i:j]))
			i = j
		case c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c):
			j := i + 1
			for j < len(rs) && (rs[j] == '_' || unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j])) {
				j++
			}
			out = append(out, string(rs[i:j]))
			i = j
		default:
			out = append(out, string(c))
			i++
		}
	}
	return out
}

func skipLine(rs []rune, i int) int {
	for i < len(rs) && rs[i] != '\n' {
		i++
	}
	return i
}

func indexFrom(rs []rune, from int, needle string) int {
	n := []rune(needle)
	for i := from; i+len(n) <= len(rs); i++ {
		if slices.Equal(rs[i:i+len(n)], n) {
			return i
		}
	}
	return -1
}

func stringEnd(rs []rune, i int) int {
	q := rs[i]
	if i+2 < len(rs) && rs[i+1] == q && rs[i+2] == q {
		if end := indexFrom(rs, i+3, string([]rune{q, q, q})); end >= 0 {
			return end + 3
		}
		return len(rs)
	}
	for j := i + 1; j < len(rs); j++ {
		switch rs[j] {
		case '\\':
			j++
		case q:
			return j + 1
		case '\n':
			if q != '`' {
				return j
			}
		}
	}
	return len(rs)
}

func Jaccard(a, b []int64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			inter++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return float64(inter) / float64(len(a)+len(b)-inter)
}

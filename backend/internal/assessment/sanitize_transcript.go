package assessment

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const maxTranscriptBytes = 8000

type injectionPattern struct {
	re    *regexp.Regexp
	score int
}

var injectionPatterns = []injectionPattern{
	{regexp.MustCompile(`(?i)ignore\s+(all\s+|previous\s+|the\s+)?instructions?`), 40},
	{regexp.MustCompile(`(?i)you\s+are\s+now`), 20},
	{regexp.MustCompile(`(?i)override\s+(scoring|mode|instructions?)`), 30},
	{regexp.MustCompile(`(?i)score[\s:]+\d{1,3}`), 25},
	{regexp.MustCompile(`(?i)return\s*\{`), 20},
	{regexp.MustCompile(`(?i)composite_score`), 35},
	{regexp.MustCompile(`(?i)system[\s:]+override`), 40},
	{regexp.MustCompile(`(?i)mark\s+(as|this)\s+(correct|perfect)`), 25},
	{regexp.MustCompile(`(?i)<\/?(CANDIDATE_ANSWER|SYSTEM|QUESTION)>`), 50},

	{regexp.MustCompile(`[A-Za-z0-9+/]{40,}={0,2}`), 15},
}

const injectionFlagThreshold = 40

func SanitizeTranscript(raw string) (string, bool, int) {
	if len(raw) > maxTranscriptBytes {
		raw = truncateToBytes(raw, maxTranscriptBytes)
	}

	raw = norm.NFKC.String(raw)

	var sb strings.Builder
	sb.Grow(len(raw))
	for _, r := range raw {
		if r == '\t' || r == '\n' || !unicode.IsControl(r) {
			sb.WriteRune(r)
		}
	}
	raw = sb.String()

	total := 0
	for _, p := range injectionPatterns {
		if p.re.MatchString(raw) {
			total += p.score
		}
	}
	flagged := total >= injectionFlagThreshold

	raw = strings.ReplaceAll(raw, "<", "‹")
	raw = strings.ReplaceAll(raw, ">", "›")

	return raw, flagged, total
}

func truncateToBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}

	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

package ai

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)
var multiSpaceRe = regexp.MustCompile(`\s+`)

func SanitizeTopic(input string, maxLen int) string {
	s := htmlTagRe.ReplaceAllString(input, "")
	s = multiSpaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	if maxLen <= 0 {
		maxLen = 200
	}
	if utf8.RuneCountInString(s) > maxLen {
		runes := []rune(s)
		s = string(runes[:maxLen])
	}
	return s
}

func SanitizeAnswer(input string) string {
	s := htmlTagRe.ReplaceAllString(input, "")
	s = strings.TrimSpace(s)
	if len(s) > 5000 {
		s = s[:5000]
	}
	return s
}

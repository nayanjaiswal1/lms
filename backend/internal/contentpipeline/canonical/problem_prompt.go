package canonical

import (
	"regexp"
	"strings"
)

const maxPracticeProblems = 100

var (
	problemTitleRe      = regexp.MustCompile(`^\*\*(.+?)\*\*$`)
	problemDifficultyRe = regexp.MustCompile(`^(?i:easy|medium|hard|expert):\s*`)
)

func SplitProblemPrompt(prompt string) (title, description string, ok bool) {
	first, rest, _ := strings.Cut(strings.TrimSpace(prompt), "\n")
	m := problemTitleRe.FindStringSubmatch(strings.TrimSpace(first))
	if m == nil {
		return "", "", false
	}
	title = strings.TrimSuffix(problemDifficultyRe.ReplaceAllString(strings.TrimSpace(m[1]), ""), ".")
	description = strings.TrimSpace(rest)
	return title, description, title != "" && description != ""
}

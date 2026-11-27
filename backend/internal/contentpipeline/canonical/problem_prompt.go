package canonical

import (
	"regexp"
	"strings"
)

// maxPracticeProblems bounds one practice module's problem list.
const maxPracticeProblems = 100

var (
	problemTitleRe      = regexp.MustCompile(`^\*\*(.+?)\*\*$`)
	problemDifficultyRe = regexp.MustCompile(`^(?i:easy|medium|hard|expert):\s*`)
)

// SplitProblemPrompt splits a practice problem prompt into the title (its
// leading bold line, without an "Easy:"-style prefix) and the description.
// ok is false when either part is missing.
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

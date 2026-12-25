package assessment

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/mindforge/backend/internal/objective"
)

const (
	QuestionTypeFillBlank = objective.FillBlank
	QuestionTypeCodeOrder = objective.CodeOrder
)

func isObjective(questionType string) bool {
	return questionType == QuestionTypeMCQ || questionType == QuestionTypeFillBlank || questionType == QuestionTypeCodeOrder
}

func gradeObjective(questionType string, content, answer json.RawMessage, maxPoints float64) (bool, float64, error) {
	switch questionType {
	case QuestionTypeFillBlank:
		return objective.GradeFillBlank(content, answer, maxPoints)
	case QuestionTypeCodeOrder:
		return objective.GradeCodeOrder(content, answer, maxPoints)
	default:
		return gradeMCQ(content, answer, maxPoints)
	}
}

func shuffleBlocks[T any](attemptID, questionID string, blocks []T, text func(T) string) []T {
	out := slices.Clone(blocks)
	shuffleFor(attemptID, questionID).Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	if len(out) > 1 && slices.EqualFunc(out, blocks, func(a, b T) bool { return text(a) == text(b) }) {
		out = append(out[1:], out[0])
	}
	return out
}

func reviewObjective(it *ReviewItem, content []byte) {
	switch it.Type {
	case QuestionTypeFillBlank:
		var c objective.FillBlankContent
		if json.Unmarshal(content, &c) != nil {
			return
		}
		answers := make([]string, len(c.Blanks))
		for i, b := range c.Blanks {
			answers[i] = strings.Join(b.Answers, " or ")
		}
		it.CorrectAnswer, _ = json.Marshal(objective.FillBlankAnswer{Blanks: answers})
		it.Explanation, it.Prompt = c.Explanation, c.Prompt
	case QuestionTypeCodeOrder:
		var c objective.CodeOrderContent
		if json.Unmarshal(content, &c) != nil {
			return
		}
		order := make([]string, len(c.Blocks))
		for i, b := range c.Blocks {
			order[i] = b.ID
			it.Options = append(it.Options, ReviewOption(b))
		}
		it.CorrectAnswer, _ = json.Marshal(objective.CodeOrderAnswer{Order: order})
		it.Explanation, it.Prompt = c.Explanation, c.Prompt
	}
}

func objectiveSRSBack(ans AnswerRow) string {
	it := ReviewItem{Type: ans.Type}
	reviewObjective(&it, ans.Content)
	if it.Explanation != "" {
		return it.Explanation
	}
	if ans.Type == QuestionTypeFillBlank {
		var a objective.FillBlankAnswer
		if json.Unmarshal(it.CorrectAnswer, &a) == nil && len(a.Blanks) > 0 {
			return "Correct: " + strings.Join(a.Blanks, "; ")
		}
	}
	lines := make([]string, len(it.Options))
	for i, o := range it.Options {
		lines[i] = o.Text
	}
	if len(lines) == 0 {
		return "Review the correct answer."
	}
	return strings.Join(lines, "\n")
}

package assessment

import (
	"context"

	"github.com/mindforge/backend/internal/ai"
)

type EvalQuestionRow = evalQuestionRow

type CandidateContext = candidateContext

func EvalQuestion(ctx context.Context, provider ai.LLMProvider, q EvalQuestionRow, cand CandidateContext, flagged bool, injScore int) (EvaluationResult, error) {
	return evalQuestion(ctx, provider, q, cand, flagged, injScore)
}

func EvalOverall(ctx context.Context, provider ai.LLMProvider, questions []EvalQuestionRow, perQuestion []EvaluationResult) (EvaluationResult, error) {
	return evalOverall(ctx, provider, questions, perQuestion)
}

func BuildSkillScores(questions []EvalQuestionRow, results []EvaluationResult) []SkillScore {
	type acc struct {
		total float64
		count int
	}
	bySkill := map[string]*acc{}
	for i, q := range questions {
		if i >= len(results) {
			break
		}
		for _, skill := range q.Content.Skills {
			if skill == "" {
				continue
			}
			if bySkill[skill] == nil {
				bySkill[skill] = &acc{}
			}
			bySkill[skill].total += results[i].CompositeScore
			bySkill[skill].count++
		}
	}
	out := make([]SkillScore, 0, len(bySkill))
	for skill, a := range bySkill {
		out = append(out, SkillScore{
			Skill:          skill,
			CompositeScore: a.total / float64(a.count),
			QuestionCount:  a.count,
		})
	}
	return out
}

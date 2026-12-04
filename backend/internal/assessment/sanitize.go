package assessment

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

type StudentQuestion struct {
	AssessmentQuestionID string          `json:"assessment_question_id"`
	QuestionID           string          `json:"question_id"`
	Type                 string          `json:"type"`
	Title                string          `json:"title"`
	Difficulty           string          `json:"difficulty"`
	Position             int             `json:"position"`
	Points               float64         `json:"points"`
	Content              json.RawMessage `json:"content"`
}

func toStudentView(aq AssessmentQuestion, shuffleOptions bool) (StudentQuestion, error) {
	sq := StudentQuestion{
		AssessmentQuestionID: aq.ID,
		QuestionID:           aq.QuestionID,
		Type:                 aq.Type,
		Title:                aq.Title,
		Difficulty:           aq.Difficulty,
		Position:             aq.Position,
		Points:               aq.Points,
	}

	switch aq.Type {
	case QuestionTypeMCQ:
		var c MCQContent
		if err := json.Unmarshal(aq.Content, &c); err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		opts := make([]map[string]string, 0, len(c.Options))
		for _, o := range c.Options {
			opts = append(opts, map[string]string{"id": o.ID, "text": o.Text})
		}
		if shuffleOptions {
			rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		}
		safe := map[string]any{
			"prompt":   c.Prompt,
			"multiple": c.Multiple,
			"options":  opts,
		}
		raw, err := json.Marshal(safe)
		if err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		sq.Content = raw

	case QuestionTypeCoding:
		var c CodingContent
		if err := json.Unmarshal(aq.Content, &c); err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		safe := StudentCodingView(c)
		raw, err := json.Marshal(safe)
		if err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		sq.Content = raw

	case QuestionTypeSubjective:
		var c SubjectiveContent
		if err := json.Unmarshal(aq.Content, &c); err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}

		safe := map[string]any{
			"prompt": c.Prompt,
		}
		raw, err := json.Marshal(safe)
		if err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		sq.Content = raw

	default:
		sq.Content = json.RawMessage(`{}`)
	}

	return sq, nil
}

func StudentCodingView(c CodingContent) map[string]any {
	samples := make([]map[string]string, 0)
	for _, tc := range c.SampleOnly().TestCases {
		if c.Runtime == RuntimeSandbox {
			samples = append(samples, map[string]string{"name": tc.ID})
		} else {
			samples = append(samples, map[string]string{"stdin": tc.Stdin, "expected": tc.Expected})
		}
	}
	return map[string]any{
		"prompt":          c.Prompt,
		"languages":       c.Languages,
		"starter_code":    c.StarterCode,
		"time_limit_ms":   c.TimeLimitMs,
		"memory_limit_kb": c.MemoryLimitKb,
		"sample_cases":    samples,
		"hidden_count":    len(c.TestCases) - len(samples),
	}
}

func (c CodingContent) SampleOnly() CodingContent {
	visible := make([]TestCase, 0, len(c.TestCases))
	for _, tc := range c.TestCases {
		if !tc.Hidden {
			visible = append(visible, tc)
		}
	}
	c.TestCases = visible
	return c
}

package assessment

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"slices"

	"github.com/mindforge/backend/internal/objective"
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

func optionSeed(a Assessment, attemptID string) string {
	if !a.ShuffleOptions {
		return ""
	}
	return attemptID
}

func shuffleFor(seed, questionID string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(seed + ":" + questionID))
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

func orderReview(items []ReviewItem, snapshot []byte, shuffleSeed, attemptID string) []ReviewItem {
	var snap struct {
		Order []string `json:"order"`
	}
	_ = json.Unmarshal(snapshot, &snap)
	rank := make(map[string]int, len(snap.Order))
	for i, id := range snap.Order {
		rank[id] = i
	}
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b ReviewItem) int {
		ra, okA := rank[a.AssessmentQuestionID]
		rb, okB := rank[b.AssessmentQuestionID]
		switch {
		case okA && okB:
			return ra - rb
		case okA:
			return -1
		case okB:
			return 1
		}
		return a.Position - b.Position
	})
	for i := range out {
		out[i].Position = i
		if out[i].Type == QuestionTypeCodeOrder {
			out[i].Options = shuffleBlocks(attemptID, out[i].AssessmentQuestionID, out[i].Options, func(o ReviewOption) string { return o.Text })
			continue
		}
		if shuffleSeed != "" && len(out[i].Options) > 1 {
			opts := slices.Clone(out[i].Options)
			shuffleFor(shuffleSeed, out[i].AssessmentQuestionID).Shuffle(len(opts), func(x, y int) { opts[x], opts[y] = opts[y], opts[x] })
			out[i].Options = opts
		}
	}
	return out
}

func toStudentView(aq AssessmentQuestion, shuffleSeed, attemptID string) (StudentQuestion, error) {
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
		if shuffleSeed != "" {
			shuffleFor(shuffleSeed, aq.ID).Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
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

	case QuestionTypeFillBlank:
		var c objective.FillBlankContent
		if err := json.Unmarshal(aq.Content, &c); err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		raw, err := json.Marshal(map[string]any{"prompt": c.Prompt, "blank_count": len(c.Blanks)})
		if err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		sq.Content = raw

	case QuestionTypeCodeOrder:
		var c objective.CodeOrderContent
		if err := json.Unmarshal(aq.Content, &c); err != nil {
			return StudentQuestion{}, fmt.Errorf("assessment.toStudentView: %w", err)
		}
		blocks := shuffleBlocks(attemptID, aq.ID, c.Blocks, func(b objective.CodeBlock) string { return b.Text })
		raw, err := json.Marshal(map[string]any{"prompt": c.Prompt, "language": c.Language, "blocks": blocks})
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

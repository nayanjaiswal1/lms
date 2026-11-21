package courses

import (
	"encoding/json"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/generator"
)

// A lesson's ```knowledge-check block is authored with its answer key
// (`correct`) and per-question `explanation`. Neither may reach a learner
// before they answer: mcq grading is server-side (RecordCheckAttempt), and the
// explanation is returned with a correct attempt. Learner-facing reads rebuild
// every block from the allowlist views below instead of stripping known keys,
// so a field added to the authoring format stays server-side by default.
//
// ponytail: sql questions are graded in the browser (no server SQL executor),
// so their starter/solution/explanation must ship; revisit when one exists.

type knowledgeCheckBlockSource struct {
	Questions []struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Prompt  string `json:"prompt"`
		Options []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"options"`
		Starter     string `json:"starter"`
		Solution    string `json:"solution"`
		Explanation string `json:"explanation"`
	} `json:"questions"`
}

type knowledgeCheckOptionView struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type knowledgeCheckQuestionView struct {
	ID          string                     `json:"id"`
	Type        string                     `json:"type"`
	Prompt      string                     `json:"prompt"`
	Options     []knowledgeCheckOptionView `json:"options,omitempty"`
	Starter     string                     `json:"starter,omitempty"`
	Solution    string                     `json:"solution,omitempty"`
	Explanation string                     `json:"explanation,omitempty"`
}

// RedactKnowledgeChecks rebuilds every knowledge-check block of a lesson body
// from the learner-safe allowlist. A block that cannot be parsed is dropped:
// failing closed beats shipping an unreviewed answer key.
func RedactKnowledgeChecks(body string) string {
	return generator.KnowledgeCheckBlockPattern.ReplaceAllStringFunc(body, func(block string) string {
		m := generator.KnowledgeCheckBlockPattern.FindStringSubmatch(block)
		var src knowledgeCheckBlockSource
		if json.Unmarshal([]byte(m[1]), &src) != nil {
			return ""
		}
		views := make([]knowledgeCheckQuestionView, 0, len(src.Questions))
		for _, q := range src.Questions {
			v := knowledgeCheckQuestionView{ID: q.ID, Type: q.Type, Prompt: q.Prompt}
			for _, o := range q.Options {
				v.Options = append(v.Options, knowledgeCheckOptionView{ID: o.ID, Text: o.Text})
			}
			if q.Type == "sql" {
				v.Starter, v.Solution, v.Explanation = q.Starter, q.Solution, q.Explanation
			}
			views = append(views, v)
		}
		out, err := json.Marshal(map[string]any{"questions": views})
		if err != nil {
			return ""
		}
		return "```knowledge-check\n" + string(out) + "\n```"
	})
}

// knowledgeCheckExplanation returns the authored explanation of one question,
// or "" when the body has none.
func knowledgeCheckExplanation(body, questionID string) string {
	for _, m := range generator.KnowledgeCheckBlockPattern.FindAllStringSubmatch(body, -1) {
		var src knowledgeCheckBlockSource
		if json.Unmarshal([]byte(m[1]), &src) != nil {
			continue
		}
		for _, q := range src.Questions {
			if q.ID == questionID {
				return strings.TrimSpace(q.Explanation)
			}
		}
	}
	return ""
}

// redactModuleForLearner applies RedactKnowledgeChecks to a module's body.
func redactModuleForLearner(m *CourseModule) {
	if m.ContentBody != nil {
		redacted := RedactKnowledgeChecks(*m.ContentBody)
		m.ContentBody = &redacted
	}
}

// redactTranslationsForLearner is redactModuleForLearner for translations.
func redactTranslationsForLearner(ts []ModuleTranslation) {
	for i := range ts {
		ts[i].ContentBody = RedactKnowledgeChecks(ts[i].ContentBody)
	}
}

// MarshalJSON is the wire allowlist of a module's knowledge-check entry: the
// id and type only, never the answer key. Storage and grading keep using the
// full struct through storedKnowledgeCheck.
func (q KnowledgeCheckQuestion) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}{q.ID, q.Type})
}

// storedKnowledgeCheck has KnowledgeCheckQuestion's fields without its
// MarshalJSON, for the persisted question version that grading reads back.
type storedKnowledgeCheck KnowledgeCheckQuestion

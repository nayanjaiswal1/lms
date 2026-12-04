package revisionplan

import (
	"encoding/json"
	"fmt"
	"strings"
)

type aiTopic struct {
	ModuleID       *string `json:"module_id"`
	Title          string  `json:"title"`
	Reason         string  `json:"reason"`
	Recommendation string  `json:"recommendation"`
	Priority       int     `json:"priority"`
}

type aiResponse struct {
	Topics []aiTopic `json:"topics"`
}

func ParseTopics(content string, validModuleIDs map[string]bool) ([]Topic, error) {
	var parsed aiResponse
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("revisionplan: parse ai response: %w", err)
	}

	topics := make([]Topic, 0, len(parsed.Topics))
	for i, t := range parsed.Topics {
		title := strings.TrimSpace(t.Title)
		reason := strings.TrimSpace(t.Reason)
		rec := strings.TrimSpace(t.Recommendation)
		if title == "" || reason == "" || rec == "" {
			continue
		}
		if len(title) > 200 {
			title = title[:200]
		}
		priority := t.Priority
		if priority < 1 {
			priority = 1
		}
		if priority > 5 {
			priority = 5
		}
		moduleID := t.ModuleID
		if moduleID != nil && !validModuleIDs[*moduleID] {
			moduleID = nil
		}
		topics = append(topics, Topic{
			ModuleID:       moduleID,
			Title:          title,
			Reason:         reason,
			Recommendation: rec,
			Priority:       priority,
			Position:       i,
		})
	}
	if len(topics) == 0 {
		return nil, fmt.Errorf("revisionplan: ai returned no usable topics")
	}
	return topics, nil
}

func BuildPrompt(signals CourseSignals) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Course: %s\n\n", signals.CourseTitle)
	for _, m := range signals.Modules {
		fmt.Fprintf(&b, "Lesson (module_id=%s): %s — %s\n", m.ModuleID, m.SectionTitle, m.Title)
		fmt.Fprintf(&b, "  Knowledge-check: %d/%d questions ever answered correctly, %d wrong attempts total\n",
			m.QuestionsEverCorrect, m.QuestionsTotal, m.WrongAttempts)
		if m.Reflection != "" {
			fmt.Fprintf(&b, "  Student's reflection: %q\n", m.Reflection)
		}
		b.WriteString("\n")
	}
	return b.String()
}

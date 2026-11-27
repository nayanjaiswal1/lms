package generator

import (
	"fmt"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

// renderPractice emits a LeetCode-style practice module: the course_modules row
// first (coding_problems references it), then its problems. A problem the
// document no longer declares is retired, never deleted, in both render modes,
// so submission history survives a republish.
func renderPractice(out *strings.Builder, courseID, sectionID string, quiz *canonical.Quiz) error {
	moduleID := canonical.ID(quiz.IDKey, "module")
	fmt.Fprintf(out,
		"INSERT INTO course_modules (id, course_id, section_id, title, type, position, estimated_minutes, assessment_id)\nVALUES (%s, %s, %s, %s, 'coding', %s, %s, NULL)\nON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, assessment_id=NULL, updated_at=now();\n\n",
		sqlString(moduleID), sqlString(courseID), sqlString(sectionID), sqlString(quiz.Title), sqlInt(quiz.Position), sqlInt(quiz.EstimatedMinutes),
	)

	ids := make([]string, 0, len(quiz.Questions))
	rows := make([]string, 0, len(quiz.Questions))
	for i, q := range quiz.Questions {
		title, description, ok := canonical.SplitProblemPrompt(q.Prompt)
		if !ok {
			return fmt.Errorf("renderPractice: problem %q has no bold title line and description", q.IDKey)
		}
		q.Prompt = description
		content, err := renderQuestionContent(q)
		if err != nil {
			return fmt.Errorf("renderPractice: problem %q: %w", q.IDKey, err)
		}
		id := sqlString(canonical.ID(quiz.IDKey, "problem:"+q.IDKey))
		ids = append(ids, id)
		rows = append(rows, fmt.Sprintf("(%s, %s, %s, %s, %s, %s, NULL)",
			id, sqlString(moduleID), sqlInt(i), sqlString(title), sqlString(nonEmpty(q.Difficulty, "intermediate")), content))
	}

	fmt.Fprintf(out, "UPDATE coding_problems SET retired_at=now() WHERE module_id = %s AND retired_at IS NULL%s;\n\n",
		sqlString(moduleID), notInClause("id", ids))
	out.WriteString("INSERT INTO coding_problems (id, module_id, position, title, difficulty, content, retired_at)\nVALUES\n")
	out.WriteString(strings.Join(rows, ",\n"))
	out.WriteString("\nON CONFLICT (id) DO UPDATE SET module_id=EXCLUDED.module_id, position=EXCLUDED.position, title=EXCLUDED.title, difficulty=EXCLUDED.difficulty, content=EXCLUDED.content, retired_at=NULL;\n\n")
	return nil
}

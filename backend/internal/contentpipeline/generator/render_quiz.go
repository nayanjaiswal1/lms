package generator

import (
	"fmt"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

const questionIDLetters = "abcdefghijklmnopqrstuvwxyz"

func renderQuiz(out *strings.Builder, o Options, courseID, sectionID string, quiz *canonical.Quiz, courseTags []string) error {
	if quiz.Practice {
		return renderPractice(out, courseID, sectionID, quiz)
	}
	assessmentID := canonical.ID(quiz.IDKey, "assessment")
	moduleID := canonical.ID(quiz.IDKey, "module")

	totalPoints := 0
	typesSeen := map[string]bool{}
	for _, q := range quiz.Questions {
		totalPoints += q.Points
		typesSeen[q.Type] = true
	}
	assessmentType := "mixed"
	if len(typesSeen) == 1 {
		for t := range typesSeen {
			if t == "mcq" || t == "coding" {
				assessmentType = t
			}
		}
	}

	durationMinutes := quiz.DurationMinutes
	if durationMinutes <= 0 {
		durationMinutes = 20
	}
	passPct := quiz.PassPercentage
	if passPct <= 0 {
		passPct = 60
	}

	versioned := o.LabVersion > 0
	version := 1
	versionSuffix := ""
	if versioned {
		version = o.LabVersion
		versionSuffix = fmt.Sprintf(":v%d", version)
	}

	assessmentQuestionRows := make([]string, 0, len(quiz.Questions))
	for i, q := range quiz.Questions {
		questionID := canonical.ID(quiz.IDKey, "question:"+q.IDKey)
		versionID := canonical.ID(quiz.IDKey, "qversion:"+q.IDKey+versionSuffix)
		aqID := canonical.ID(quiz.IDKey, "aq:"+q.IDKey)

		fmt.Fprintf(out,
			"INSERT INTO questions (id, org_id, type, title, difficulty, default_points, tags, current_version, created_by)\nVALUES (%s, %s, %s, %s, %s, %s, %s, %d, %s)\nON CONFLICT (id) DO UPDATE SET type=EXCLUDED.type, title=EXCLUDED.title, difficulty=EXCLUDED.difficulty, default_points=EXCLUDED.default_points, tags=EXCLUDED.tags, current_version=GREATEST(questions.current_version, EXCLUDED.current_version), updated_at=now();\n\n",
			sqlString(questionID), sqlString(o.OrgID), sqlString(q.Type),
			sqlString(questionTitle(q)), sqlString(nonEmpty(q.Difficulty, "intermediate")),
			sqlInt(q.Points), sqlStringArray(courseTags), version, sqlString(o.CreatorID),
		)

		content, err := renderQuestionContent(q)
		if err != nil {
			return fmt.Errorf("renderQuiz: question %q: %w", q.IDKey, err)
		}
		onConflict := "DO UPDATE SET content=EXCLUDED.content"
		if versioned {
			onConflict = "DO NOTHING"
		}
		fmt.Fprintf(out,
			"INSERT INTO question_versions (id, question_id, version, content, created_by)\nVALUES (%s, %s, %d, %s, %s)\nON CONFLICT (id) %s;\n\n",
			sqlString(versionID), sqlString(questionID), version, content, sqlString(o.CreatorID), onConflict,
		)

		assessmentQuestionRows = append(assessmentQuestionRows, fmt.Sprintf(
			"(%s, %s, %s, %s, %s, %s)",
			sqlString(aqID), sqlString(assessmentID), sqlString(questionID), sqlString(versionID), sqlInt(i), sqlInt(q.Points),
		))
	}

	fmt.Fprintf(out,
		"INSERT INTO assessments (id, org_id, title, slug, description, type, status, parent_type, parent_id, duration_minutes, pass_percentage, max_attempts, total_points, shuffle_questions, shuffle_options, allow_backtrack, show_results, created_by, published_at)\nVALUES (%s, %s, %s, %s, %s, %s, 'published', 'module', %s, %s, %s, 5, %s, true, true, true, true, %s, now())\nON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description, type=EXCLUDED.type, duration_minutes=EXCLUDED.duration_minutes, pass_percentage=EXCLUDED.pass_percentage, total_points=EXCLUDED.total_points, updated_at=now();\n\n",
		sqlString(assessmentID), sqlString(o.OrgID), sqlString(quiz.Title),
		sqlString(assessmentSlug(quiz)), sqlString(fmt.Sprintf("Quiz covering %s.", quiz.SectionTitle)),
		sqlString(assessmentType), sqlString(moduleID),
		sqlInt(durationMinutes), sqlInt(passPct), sqlInt(totalPoints),
		sqlString(o.CreatorID),
	)

	questionIDs := make([]string, 0, len(quiz.Questions))
	for _, q := range quiz.Questions {
		questionIDs = append(questionIDs, sqlString(canonical.ID(quiz.IDKey, "question:"+q.IDKey)))
	}
	if !o.Additive {
		fmt.Fprintf(out, "DELETE FROM assessment_questions WHERE assessment_id = %s%s;\n\n",
			sqlString(assessmentID), notInClause("question_id", questionIDs))
	} else {
		fmt.Fprintf(out, "DELETE FROM assessment_questions aq WHERE aq.assessment_id = %s%s AND NOT EXISTS (SELECT 1 FROM attempt_answers ans WHERE ans.assessment_question_id = aq.id);\n\n",
			sqlString(assessmentID), notInClause("aq.question_id", questionIDs))
	}
	if len(assessmentQuestionRows) > 0 {
		out.WriteString("INSERT INTO assessment_questions (id, assessment_id, question_id, version_id, position, points)\nVALUES\n")
		out.WriteString(strings.Join(assessmentQuestionRows, ",\n"))
		out.WriteString("\nON CONFLICT (assessment_id, question_id) DO UPDATE SET version_id=EXCLUDED.version_id, position=EXCLUDED.position, points=EXCLUDED.points;\n\n")
	}
	if o.Additive {
		fmt.Fprintf(out, "UPDATE assessments SET total_points = (SELECT COALESCE(SUM(points), 0) FROM assessment_questions WHERE assessment_id = %s) WHERE id = %s;\n\n",
			sqlString(assessmentID), sqlString(assessmentID))
	}

	estMinutes := quiz.EstimatedMinutes
	if estMinutes <= 0 {
		estMinutes = durationMinutes
	}
	fmt.Fprintf(out,
		"INSERT INTO course_modules (id, course_id, section_id, title, type, position, estimated_minutes, assessment_id)\nVALUES (%s, %s, %s, %s, 'assessment', %s, %s, %s)\nON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, assessment_id=EXCLUDED.assessment_id, updated_at=now();\n\n",
		sqlString(moduleID), sqlString(courseID), sqlString(sectionID), sqlString(quiz.Title), sqlInt(quiz.Position), sqlInt(estMinutes), sqlString(assessmentID),
	)

	return nil
}

func renderQuestionContent(q canonical.Question) (string, error) {
	switch q.Type {
	case "mcq":
		options := make([]mcqOptionJSON, 0, len(q.Options))
		for i, opt := range q.Options {
			letter := "opt" + sqlInt(i)
			if i < len(questionIDLetters) {
				letter = string(questionIDLetters[i])
			}
			options = append(options, mcqOptionJSON{ID: letter, Text: opt.Text, IsCorrect: opt.Correct})
		}
		return sqlJSONB(mcqContentJSON{
			Prompt: q.Prompt, Multiple: q.Multiple, Options: options, Explanation: q.Explanation,
		})

	case "coding":
		return sqlJSONB(codingContentJSON{
			Prompt: q.Prompt, Languages: q.Languages, StarterCode: q.StarterCode,
			TimeLimitMs: defaultCodingTimeLimitMs, MemoryLimitKB: defaultCodingMemoryLimitKB,
			TestCases: mapTestCases(q.TestCases),
			Editorial: q.Editorial, Hints: q.Hints, HintPenaltyPct: q.HintPenaltyPct,
		})

	case "subjective":
		return sqlJSONB(subjectiveContentJSON{
			Prompt: q.Prompt, WordLimit: defaultSubjectiveWordLimit,
			Rubric: []subjectiveRubricCriterionJSON{
				{Criterion: "Overall correctness", Weight: 1.0, Description: nonEmpty(q.Explanation, "Answer addresses the prompt accurately and completely.")},
			},
		})

	case "fill_blank":
		return sqlJSONB(q.FillBlank())

	case "code_order":
		return sqlJSONB(q.CodeOrder())

	default:
		return "", fmt.Errorf("unsupported question type %q", q.Type)
	}
}

func mapTestCases(cases []canonical.QuizTestCase) []codingTestCaseJSON {
	out := make([]codingTestCaseJSON, 0, len(cases))
	for i, tc := range cases {
		id := "t" + sqlInt(i+1)
		out = append(out, codingTestCaseJSON{ID: id, Stdin: tc.Stdin, Expected: tc.Expected, Hidden: tc.Hidden, Weight: tc.Weight})
	}
	return out
}

func questionTitle(q canonical.Question) string {
	if len(q.Prompt) <= 80 {
		return q.Prompt
	}
	return strings.ToValidUTF8(q.Prompt[:77], "") + "..."
}

func renderQuestionCategory(out *strings.Builder, o Options, courseID, slug, title string) {
	fmt.Fprintf(out,
		"INSERT INTO question_categories (org_id, name, slug)\nVALUES (%s, %s, %s)\nON CONFLICT (org_id, slug) DO NOTHING;\n",
		sqlString(o.OrgID), sqlString(title), sqlString(slug),
	)
	fmt.Fprintf(out,
		"UPDATE questions SET category_id = (SELECT id FROM question_categories WHERE org_id = %s AND slug = %s)\nWHERE org_id = %s AND category_id IS NULL AND id IN (SELECT aq.question_id FROM assessment_questions aq JOIN course_modules m ON m.assessment_id = aq.assessment_id WHERE m.course_id = %s);\n\n",
		sqlString(o.OrgID), sqlString(slug), sqlString(o.OrgID), sqlString(courseID),
	)
}

func assessmentSlug(quiz *canonical.Quiz) string {
	return strings.ToLower(strings.ReplaceAll(quiz.IDKey, "/", "-"))
}

func nonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

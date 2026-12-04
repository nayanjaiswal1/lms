package generator

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

var KnowledgeCheckBlockPattern = regexp.MustCompile("(?s)```knowledge-check\\s*\\n(.*?)\\n```")

func parseKnowledgeCheck(body string) ([]knowledgeCheckEntryJSON, error) {
	entries := []knowledgeCheckEntryJSON{}
	seen := map[string]bool{}
	for _, match := range KnowledgeCheckBlockPattern.FindAllStringSubmatch(body, -1) {
		var src knowledgeCheckSourceJSON
		if err := json.Unmarshal([]byte(match[1]), &src); err != nil {
			return nil, fmt.Errorf("parse knowledge-check block: %w", err)
		}
		for _, q := range src.Questions {
			if seen[q.ID] {
				return nil, fmt.Errorf("duplicate knowledge-check question id %q", q.ID)
			}
			seen[q.ID] = true
			entry := knowledgeCheckEntryJSON{ID: q.ID, Type: q.Type}
			if q.Type == "mcq" {
				entry.Correct = q.Correct
			}
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func renderLesson(out *strings.Builder, o Options, courseID, sectionID string, lesson *canonical.Lesson) error {
	moduleID := canonical.ID(lesson.IDKey, "module")
	estMinutes := lesson.EstimatedMinutes
	if estMinutes <= 0 {
		estMinutes = 20
	}
	moduleType := lesson.ModuleType
	if moduleType == "" {
		moduleType = "notes"
	}

	knowledgeCheck, err := parseKnowledgeCheck(lesson.Body)
	if err != nil {
		return fmt.Errorf("lesson %s: %w", lesson.IDKey, err)
	}
	knowledgeCheckJSON, err := sqlJSONB(knowledgeCheck)
	if err != nil {
		return fmt.Errorf("lesson %s: %w", lesson.IDKey, err)
	}

	fmt.Fprintf(out,
		"INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)\nVALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s)\nON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();\n\n",
		sqlString(moduleID), sqlString(courseID), sqlString(sectionID),
		sqlString(lesson.Title), sqlString(moduleType), sqlInt(lesson.Position),
		dollarQuote("md", lesson.Body), sqlInt(estMinutes), knowledgeCheckJSON,
	)

	if lesson.Lab != nil {
		if err := renderLabRows(out, o, courseID, moduleID, lesson.IDKey, lesson.Title, lesson.Lab); err != nil {
			return err
		}

		fmt.Fprintf(out, "UPDATE course_modules SET lab_id=%s, lab_is_required=%s WHERE id=%s;\n\n",
			sqlString(canonical.ID(lesson.IDKey, "lab")), sqlBool(lesson.Lab.IsRequired), sqlString(moduleID))
	}
	return nil
}

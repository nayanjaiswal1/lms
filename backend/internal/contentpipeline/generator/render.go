package generator

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

type sectionMeta struct {
	slug       string
	title      string
	position   int
	groupTitle string
}

func Render(docs []*canonical.Document, meta canonical.CourseMeta, opts Options) (string, error) {
	o := opts.withDefaults()
	docs = namespaceDocs(docs, o.IDNamespace)
	if len(docs) == 0 {
		return "", fmt.Errorf("generator.Render: no documents to render")
	}

	byCourse := map[string][]*canonical.Document{}
	var courseSlugs []string
	for _, doc := range docs {
		c := doc.Common().Course
		if _, seen := byCourse[c]; !seen {
			courseSlugs = append(courseSlugs, c)
		}
		byCourse[c] = append(byCourse[c], doc)
	}
	sort.Strings(courseSlugs)

	var out strings.Builder
	out.WriteString("-- ══════════════════════════════════════════════════════════════════════════\n")
	out.WriteString("-- GENERATED FILE — DO NOT EDIT.\n")
	out.WriteString("-- Source: a course bundle (content/bundles/<course>/), rendered by `mf build` / `mf publish`.\n")
	out.WriteString(fmt.Sprintf("-- Generated at: %s\n", time.Now().UTC().Format(time.RFC3339)))
	out.WriteString("-- ══════════════════════════════════════════════════════════════════════════\n\n")

	if !o.Additive {
		out.WriteString("BEGIN;\n\n")
	}

	for _, slug := range courseSlugs {
		if err := renderCourse(&out, o, slug, byCourse[slug], meta); err != nil {
			return "", fmt.Errorf("generator.Render: course %q: %w", slug, err)
		}
	}

	if !o.Additive {
		out.WriteString("COMMIT;\n")
	}
	return out.String(), nil
}

func renderCourse(out *strings.Builder, o Options, slug string, docs []*canonical.Document, meta canonical.CourseMeta) error {
	courseID := canonical.ID(o.IDNamespace+slug, "course")

	title := meta.Title
	if title == "" {
		title = titleCase(slug)
	}
	description := meta.Description
	if description == "" {
		description = fmt.Sprintf("Course content imported and generated from the canonical markdown content pipeline for %q.", title)
	}
	difficulty := meta.Difficulty
	if difficulty == "" {
		difficulty = "intermediate"
	}
	tags := meta.Tags
	if tags == nil {
		tags = []string{}
	}
	isFree := true
	if meta.IsFree != nil {
		isFree = *meta.IsFree
	}
	isPublic := meta.IsPublic != nil && *meta.IsPublic

	totalMinutes := 0
	for _, doc := range docs {
		totalMinutes += doc.Common().EstimatedMinutes
	}
	estimatedHours := float64(totalMinutes) / 60.0
	if estimatedHours <= 0 {
		estimatedHours = 1.0
	}

	out.WriteString("-- ─── Course ─────────────────────────────────────────────\n")
	fmt.Fprintf(out,
		"INSERT INTO courses (id, org_id, creator_id, title, slug, description, cover_url, difficulty, tags, status, is_free, is_public, estimated_hours, enforce_sequential)\nVALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %.2f, %s)\nON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description, cover_url=EXCLUDED.cover_url, tags=EXCLUDED.tags, is_public=EXCLUDED.is_public, estimated_hours=EXCLUDED.estimated_hours, enforce_sequential=EXCLUDED.enforce_sequential, updated_at=now();\n\n",
		sqlString(courseID),
		sqlString(o.OrgID),
		sqlString(o.CreatorID),
		sqlString(title),
		sqlString(slug),
		sqlString(description),
		sqlNullableString(meta.CoverURL),
		sqlString(difficulty),
		sqlStringArray(tags),
		sqlString("published"),
		sqlBool(isFree),
		sqlBool(isPublic),
		estimatedHours,
		sqlBool(meta.EnforceSequential),
	)

	sectionsBySlug := map[string]sectionMeta{}
	for _, doc := range docs {
		c := doc.Common()
		if _, ok := sectionsBySlug[c.Section]; !ok {
			sectionsBySlug[c.Section] = sectionMeta{slug: c.Section, title: c.SectionTitle, position: c.SectionPosition, groupTitle: c.SectionGroup}
		}
	}
	sections := make([]sectionMeta, 0, len(sectionsBySlug))
	for _, sm := range sectionsBySlug {
		sections = append(sections, sm)
	}
	sort.Slice(sections, func(i, j int) bool { return sections[i].position < sections[j].position })

	sectionIDs := make([]string, 0, len(sections))
	for _, sec := range sections {
		sectionIDs = append(sectionIDs, sqlString(canonical.ID(o.IDNamespace+slug+"/"+sec.slug, "section")))
	}
	moduleIDs := make([]string, 0, len(docs))
	for _, doc := range docs {
		moduleIDs = append(moduleIDs, sqlString(canonical.ID(doc.Common().IDKey, "module")))
	}

	fmt.Fprintf(out,
		"UPDATE course_sections SET position = position + 100000 WHERE course_id = %s;\nUPDATE course_modules SET position = position + 100000 WHERE course_id = %s;\n\n",
		sqlString(courseID), sqlString(courseID),
	)

	docsBySection := map[string][]*canonical.Document{}
	for _, doc := range docs {
		sec := doc.Common().Section
		docsBySection[sec] = append(docsBySection[sec], doc)
	}

	for _, sec := range sections {
		sectionID := canonical.ID(o.IDNamespace+slug+"/"+sec.slug, "section")
		out.WriteString("-- Section\n")
		fmt.Fprintf(out,
			"INSERT INTO course_sections (id, course_id, title, position, group_title)\nVALUES (%s, %s, %s, %s, %s)\nON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;\n\n",
			sqlString(sectionID), sqlString(courseID), sqlString(sec.title), sqlInt(sec.position), sqlNullableString(sec.groupTitle),
		)

		secDocs := docsBySection[sec.slug]
		sort.Slice(secDocs, func(i, j int) bool { return secDocs[i].Common().Position < secDocs[j].Common().Position })

		for _, doc := range secDocs {
			var err error
			switch doc.Kind {
			case canonical.KindLesson:
				err = renderLesson(out, o, courseID, sectionID, doc.Lesson)
			case canonical.KindLab:
				err = renderLab(out, o, courseID, sectionID, doc.Lab)
			case canonical.KindQuiz:
				err = renderQuiz(out, o, courseID, sectionID, doc.Quiz, tags)
			default:
				err = fmt.Errorf("unknown document kind %q at %s", doc.Kind, doc.Path)
			}
			if err != nil {
				return fmt.Errorf("generator.renderCourse: %w", err)
			}
		}
	}

	if slices.ContainsFunc(docs, func(d *canonical.Document) bool { return d.Kind == canonical.KindQuiz && !d.Quiz.Practice }) {
		renderQuestionCategory(out, o, courseID, slug, title)
	}

	if o.Additive {
		return nil
	}

	enrollmentID := canonical.ID(slug, "enrollment:"+seededStudentID)
	fmt.Fprintf(out,
		"INSERT INTO enrollments (id, user_id, course_id, enrolled_by)\nVALUES (%s, %s, %s, %s)\nON CONFLICT (user_id, course_id) DO NOTHING;\n\n",
		sqlString(enrollmentID), sqlString(seededStudentID), sqlString(courseID), sqlString(o.CreatorID),
	)

	fmt.Fprintf(out, "UPDATE course_modules SET type = 'notes', lab_id = NULL WHERE course_id = %s AND id NOT IN (%s) AND lab_id IS NOT NULL;\n",
		sqlString(courseID), strings.Join(moduleIDs, ", "))
	fmt.Fprintf(out, "DELETE FROM lab_definitions WHERE module_id IN (SELECT id FROM course_modules WHERE course_id = %s AND id NOT IN (%s)) AND NOT EXISTS (SELECT 1 FROM lab_sessions s WHERE s.lab_id = lab_definitions.id);\n",
		sqlString(courseID), strings.Join(moduleIDs, ", "))
	fmt.Fprintf(out, "DELETE FROM course_modules WHERE course_id = %s AND id NOT IN (%s);\n",
		sqlString(courseID), strings.Join(moduleIDs, ", "))
	fmt.Fprintf(out, "DELETE FROM course_sections WHERE course_id = %s AND id NOT IN (%s);\n\n",
		sqlString(courseID), strings.Join(sectionIDs, ", "))

	return nil
}

func titleCase(slug string) string {
	words := strings.Split(slug, "-")
	for i, w := range words {
		if w == "" {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

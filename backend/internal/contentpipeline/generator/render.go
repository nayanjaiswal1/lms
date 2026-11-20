package generator

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

// sectionMeta accumulates a course section's identity the first time any
// document in that section is seen, so it only needs to be inserted once.
type sectionMeta struct {
	slug       string
	title      string
	position   int
	groupTitle string // optional; empty means ungrouped (course_sections.group_title NULL)
}

// Render renders every document (already loaded, validated, and sorted by
// Load) into one idempotent SQL script: one INSERT/UPDATE block per course,
// section, and module, using deterministic canonical.ID-derived UUIDs so
// re-running Render on unchanged input produces byte-identical SQL, and
// re-running it on edited input updates existing rows via ON CONFLICT ...
// DO UPDATE rather than duplicating them.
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
	out.WriteString("-- Source: canonical markdown content (content/courses/**).\n")
	out.WriteString("-- Regenerate via: cd backend && go run ./cmd/coursegen generate\n")
	out.WriteString(fmt.Sprintf("-- Generated at: %s\n", time.Now().UTC().Format(time.RFC3339)))
	out.WriteString("-- ══════════════════════════════════════════════════════════════════════════\n\n")
	// One transaction per file: course_modules.lab_id is DEFERRABLE INITIALLY
	// DEFERRED and the module row is written before its lab_definitions row, so
	// a runner in autocommit mode (plain `psql < file`) fails the FK check at
	// the first module. Wrapping here makes every runner safe.
	if !o.Additive { // additive scripts run inside the caller's transaction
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

	// Comments never carry bundle values: a line break in one would end the
	// comment and run the rest of the value as SQL.
	out.WriteString("-- ─── Course ─────────────────────────────────────────────\n")
	fmt.Fprintf(out,
		"INSERT INTO courses (id, org_id, creator_id, title, slug, description, cover_url, difficulty, tags, status, is_free, is_public, estimated_hours, enforce_sequential)\nVALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %.1f, %s)\nON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description, cover_url=EXCLUDED.cover_url, tags=EXCLUDED.tags, is_public=EXCLUDED.is_public, estimated_hours=EXCLUDED.estimated_hours, enforce_sequential=EXCLUDED.enforce_sequential, updated_at=now();\n\n",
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

	// Collect and order sections.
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

	// This run's full generated id set for the course — everything the
	// pruning DELETEs at the end keep, and everything not in it gets removed.
	sectionIDs := make([]string, 0, len(sections))
	for _, sec := range sections {
		sectionIDs = append(sectionIDs, sqlString(canonical.ID(o.IDNamespace+slug+"/"+sec.slug, "section")))
	}
	moduleIDs := make([]string, 0, len(docs))
	for _, doc := range docs {
		moduleIDs = append(moduleIDs, sqlString(canonical.ID(doc.Common().IDKey, "module")))
	}

	// Park every existing row for this course above the low target positions
	// this run is about to assign, so the upserts below never collide with a
	// stale row that's still present (it's only deleted at the very end,
	// after modules have been re-homed onto their live sections) — same fix
	// as render_lab.go's lab_task position parking.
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

	if o.Additive {
		return nil
	}

	// Auto-enroll the seeded dev student in every generated course.
	enrollmentID := canonical.ID(slug, "enrollment:"+seededStudentID)
	fmt.Fprintf(out,
		"INSERT INTO enrollments (id, user_id, course_id, enrolled_by)\nVALUES (%s, %s, %s, %s)\nON CONFLICT (user_id, course_id) DO NOTHING;\n\n",
		sqlString(enrollmentID), sqlString(seededStudentID), sqlString(courseID), sqlString(o.CreatorID),
	)

	// Prune sections/modules this course no longer authors — a merged or
	// removed lesson/lab/quiz must disappear on reseed, not linger forever
	// (upserts above never delete). Modules first: every surviving module
	// was just re-homed onto its live section by the upserts above, so by
	// the time stale sections are deleted next, no live module can still be
	// pointing at one.
	// A pruned module's own lab (lab_definitions.module_id has no cascade) goes
	// with it, but only when no learner session ever used it: a lab with
	// history keeps the delete failing loudly instead of erasing that history.
	// course_modules.lab_id is ON DELETE RESTRICT (checked immediately even
	// though DEFERRABLE), so the stale modules are un-linked from their lab first.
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

// titleCase turns a kebab-case slug ("fast-kubernetes") into a display title
// ("Fast Kubernetes"). Used only as a sensible default course title derived
// from the slug the canonical markdown declares — this package has no
// separate "course" document kind to source a title from.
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

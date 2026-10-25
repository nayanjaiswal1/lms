package revisionplan

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const skillDateLayout = "2006-01-02"

// SkillCourse is the course header of a revision skill: what it is and where the learner stands.
type SkillCourse struct {
	Title          string
	Slug           string
	Description    string
	Difficulty     string
	Tags           []string
	EstimatedHours *float64
	EnrolledAt     *time.Time
	CompletedAt    *time.Time
}

// SkillModule is one lesson with the learner's completion and knowledge-check result.
type SkillModule struct {
	ID            string
	Section       string
	Title         string
	Type          string
	Status        string
	CompletedAt   *time.Time
	Questions     int
	EverCorrect   int
	WrongAttempts int
	Content       string
}

// SkillAnnotation is one thing the learner wrote or logged against a lesson: note, reflection, highlight or mistake.
type SkillAnnotation struct {
	Kind       string
	ModuleID   string
	Text       string
	Corrected  string
	Category   string
	CreatedAt  time.Time
	ResolvedAt *time.Time
}

// SkillData is everything RenderSkill turns into one markdown file.
type SkillData struct {
	Course      SkillCourse
	Modules     []SkillModule
	Annotations []SkillAnnotation
	Plan        []Topic
}

// SkillData loads a learner's whole picture of one course. ErrNotFound when they are not enrolled.
func (r *Repo) SkillData(ctx context.Context, userID, courseID string) (SkillData, error) {
	var d SkillData
	err := r.pool.QueryRow(ctx,
		`SELECT c.title, c.slug, COALESCE(c.description, ''), c.difficulty, c.tags, c.estimated_hours, e.enrolled_at, e.completed_at
		   FROM courses c
		   JOIN enrollments e ON e.course_id = c.id AND e.user_id = $2
		  WHERE c.id = $1`, courseID, userID,
	).Scan(&d.Course.Title, &d.Course.Slug, &d.Course.Description, &d.Course.Difficulty, &d.Course.Tags,
		&d.Course.EstimatedHours, &d.Course.EnrolledAt, &d.Course.CompletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SkillData{}, ErrNotFound
		}
		return SkillData{}, fmt.Errorf("revisionplan: skill course: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT cm.id, cs.title, cm.title, cm.type, COALESCE(mp.status, 'not_started'), mp.completed_at,
		        COUNT(DISTINCT aa.assessment_question_id),
		        COUNT(DISTINCT aa.assessment_question_id) FILTER (WHERE aa.is_correct),
		        COUNT(aa.id) FILTER (WHERE aa.is_correct = false),
		        CASE WHEN cm.type = 'notes' THEN COALESCE(cm.content_body, '') ELSE '' END
		   FROM course_modules cm
		   JOIN course_sections cs ON cs.id = cm.section_id
		   LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = $2
		   LEFT JOIN assessments a ON a.parent_type = 'module' AND a.parent_id = cm.id AND a.type = 'knowledge_check'
		   LEFT JOIN assessment_attempts aat ON aat.assessment_id = a.id AND aat.user_id = $2
		   LEFT JOIN attempt_answers aa ON aa.attempt_id = aat.id
		  WHERE cm.course_id = $1 AND cm.deleted_at IS NULL
		  GROUP BY cm.id, cs.title, cs.position, cm.position, mp.status, mp.completed_at
		  ORDER BY cs.position, cm.position`, courseID, userID)
	if err != nil {
		return SkillData{}, fmt.Errorf("revisionplan: skill modules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m SkillModule
		if err := rows.Scan(&m.ID, &m.Section, &m.Title, &m.Type, &m.Status, &m.CompletedAt,
			&m.Questions, &m.EverCorrect, &m.WrongAttempts, &m.Content); err != nil {
			return SkillData{}, fmt.Errorf("revisionplan: skill scan module: %w", err)
		}
		d.Modules = append(d.Modules, m)
	}
	if err := rows.Err(); err != nil {
		return SkillData{}, fmt.Errorf("revisionplan: skill modules: %w", err)
	}

	arows, err := r.pool.Query(ctx,
		`SELECT la.annotation_type, la.source_id, la.text, COALESCE(la.meta->>'corrected_text', ''),
		        COALESCE(la.meta->>'category', ''), la.created_at, la.resolved_at
		   FROM learning_annotations la
		   JOIN course_modules cm ON cm.id = la.source_id AND cm.course_id = $1
		  WHERE la.user_id = $2 AND la.source_type = 'module'
		  ORDER BY la.created_at`, courseID, userID)
	if err != nil {
		return SkillData{}, fmt.Errorf("revisionplan: skill annotations: %w", err)
	}
	defer arows.Close()
	for arows.Next() {
		var a SkillAnnotation
		if err := arows.Scan(&a.Kind, &a.ModuleID, &a.Text, &a.Corrected, &a.Category, &a.CreatedAt, &a.ResolvedAt); err != nil {
			return SkillData{}, fmt.Errorf("revisionplan: skill scan annotation: %w", err)
		}
		d.Annotations = append(d.Annotations, a)
	}
	if err := arows.Err(); err != nil {
		return SkillData{}, fmt.Errorf("revisionplan: skill annotations: %w", err)
	}

	if plan, err := r.GetForUser(ctx, userID, courseID); err == nil && plan.Status == StatusReady {
		d.Plan = plan.Topics
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return SkillData{}, err
	}
	return d, nil
}

func day(t *time.Time) string {
	if t == nil {
		return "not yet"
	}
	return t.Format(skillDateLayout)
}

// SkillFilename is the download name for a course's revision skill.
func SkillFilename(slug string) string { return slug + "-tutor.zip" }

// SkillFile is one file of the skill folder, path relative to the zip root.
type SkillFile struct {
	Path string
	Body string
}

// RenderSkill lays the learner's course data out as an Agent Skill folder: a short SKILL.md with the
// coaching instructions and reference files the assistant opens on demand.
func RenderSkill(d SkillData, now time.Time) []SkillFile {
	c := d.Course
	root := c.Slug + "-tutor/"
	done := 0
	titles := make(map[string]string, len(d.Modules))
	for _, m := range d.Modules {
		titles[m.ID] = m.Title
		if m.Status == "completed" {
			done++
		}
	}

	var skill strings.Builder
	fmt.Fprintf(&skill, "---\nname: %s-tutor\ndescription: Teach, revise and test me on the %s course from my progress, notes, mistakes and weak topics. Use when I ask to learn, revise, practise, quiz or be tested on %s.\n---\n\n", c.Slug, c.Title, c.Title)
	fmt.Fprintf(&skill, "# %s tutor\n\nExported %s. %d/%d lessons done.\n\n", c.Title, now.Format(skillDateLayout), done, len(d.Modules))
	skill.WriteString("Act as my tutor. Use my data, not general knowledge. Read `references/progress.md` first, then `weak-topics.md` and `mistakes.md` if present. Ask which mode, or pick from the data.\n\n" +
		"- **Teach**: unfinished or low-scoring lessons. Explain from `course-material.md` in small steps with an example, then have me say it back.\n" +
		"- **Revise**: weak topics, failed checks, repeat mistakes, oldest completions first. Short recaps, spaced over days.\n" +
		"- **Test**: one question at a time (recall, scenario, hands-on). Mark it, explain, keep a score. Mock exam on request, scored per lesson.\n" +
		"- **Fix mistakes**: turn `mistakes.md` entries into new questions; re-ask wrong ones later.\n\n" +
		"Check facts against `course-material.md`; say when it is not covered. End with strengths, what to revisit and when. My notes: `notes.md` if present.\n")

	var prog strings.Builder
	fmt.Fprintf(&prog, "%s | %s", c.Title, c.Difficulty)
	if c.EstimatedHours != nil {
		fmt.Fprintf(&prog, " | %.0fh", *c.EstimatedHours)
	}
	if len(c.Tags) > 0 {
		fmt.Fprintf(&prog, " | %s", strings.Join(c.Tags, ","))
	}
	fmt.Fprintf(&prog, "\nEnrolled %s, completed %s\n", day(c.EnrolledAt), day(c.CompletedAt))
	if c.Description != "" {
		fmt.Fprintf(&prog, "Goal: %s\n", oneLine(c.Description))
	}
	prog.WriteString("Lesson: done date, check = right/asked (wrong tries); todo/doing otherwise\n")
	section := ""
	for _, m := range d.Modules {
		if m.Section != section {
			section = m.Section
			fmt.Fprintf(&prog, "\n## %s\n", oneLine(section))
		}
		state := "todo"
		switch {
		case m.Status == "completed":
			state = day(m.CompletedAt)
		case m.Status == "in_progress":
			state = "doing"
		}
		fmt.Fprintf(&prog, "- %s: %s", oneLine(m.Title), state)
		if m.Questions > 0 {
			fmt.Fprintf(&prog, ", check %d/%d (%d wrong)", m.EverCorrect, m.Questions, m.WrongAttempts)
		}
		prog.WriteString("\n")
	}
	files := []SkillFile{{root + "SKILL.md", skill.String()}, {root + "references/progress.md", prog.String()}}

	if len(d.Plan) > 0 {
		var b strings.Builder
		b.WriteString("Weak topics, priority 1 = first\n")
		for _, t := range d.Plan {
			fmt.Fprintf(&b, "%d. %s: %s Do: %s\n", t.Priority, t.Title, t.Reason, t.Recommendation)
		}
		files = append(files, SkillFile{root + "references/weak-topics.md", b.String()})
	}

	annotated := func(file, heading string, kinds []string, line func(SkillAnnotation) string) {
		var b strings.Builder
		for _, a := range d.Annotations {
			if slices.Contains(kinds, a.Kind) {
				b.WriteString(line(a) + "\n")
			}
		}
		if b.Len() > 0 {
			files = append(files, SkillFile{root + "references/" + file, heading + "\n" + b.String()})
		}
	}
	about := func(a SkillAnnotation) string {
		return fmt.Sprintf("- %s %s", a.CreatedAt.Format(skillDateLayout), titles[a.ModuleID])
	}
	annotated("mistakes.md", "Mistakes: date lesson [category] wrote -> correct", []string{"mistake"}, func(a SkillAnnotation) string {
		s := fmt.Sprintf("%s [%s] %s", about(a), a.Category, oneLine(a.Text))
		if a.Corrected != "" {
			s += " -> " + oneLine(a.Corrected)
		}
		if a.ResolvedAt != nil {
			s += " (resolved " + day(a.ResolvedAt) + ")"
		}
		return s
	})
	annotated("notes.md", "My notes, reflections, highlights", []string{"note", "reflection", "highlight"},
		func(a SkillAnnotation) string { return about(a) + ": " + oneLine(a.Text) })

	var mat strings.Builder
	for _, m := range d.Modules {
		if body := compactBody(m.Content); body != "" {
			fmt.Fprintf(&mat, "\n## %s / %s\n%s\n", oneLine(m.Section), oneLine(m.Title), body)
		}
	}
	return append(files, SkillFile{root + "references/course-material.md", "Course material" + mat.String()})
}

var blankRuns = regexp.MustCompile(`\n[ \t]*\n(?:[ \t]*\n)+`)

// compactBody trims lesson text and squeezes blank-line runs so the file costs fewer tokens.
func compactBody(s string) string {
	return strings.TrimSpace(blankRuns.ReplaceAllString(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n"))
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

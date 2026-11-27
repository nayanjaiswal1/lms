package canonical

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// labTaskMarkerPattern matches a `[[lab-task:N]]` marker paragraph inside a
// lesson body (see frontend/lib/courses/markdown.ts's identical regex) — the
// inline anchor that renders a LessonLabTaskCard for task N (1-based) of the
// lesson's attached lab.
// MaxVerifyTimeoutSeconds caps Task.VerifyTimeoutSeconds. Must equal
// labs.MaxVerifyTimeoutSeconds (asserted in labs tests).
const MaxVerifyTimeoutSeconds = 120

var labTaskMarkerPattern = regexp.MustCompile(`(?m)^\[\[lab-task:(\d+)\]\]\s*$`)

// Allowed enum values, mirrored from the real DB CHECK constraints
// (backend/db/migrations/008_labs_core.sql lab_definitions.lab_type,
// backend/internal/assessment/models.go QuestionType*) so this leaf package
// never imports the domain packages that own those constraints.
var (
	validLabTypes = map[string]bool{
		"terminal":   true,
		"code":       true,
		"playground": true,
		"guided":     true,
		"sandbox":    true,
	}
	// validWorkspaceLayouts mirrors lab_definitions_workspace_layout_check
	// (backend/db/migrations/001_baseline.sql). Empty is also accepted here —
	// the generator defaults it to "split".
	validWorkspaceLayouts = map[string]bool{
		"":        true,
		"split":   true,
		"console": true,
	}
	validQuestionTypes = map[string]bool{
		"mcq":        true,
		"coding":     true,
		"subjective": true,
	}
	// validLessonModuleTypeOverrides mirrors course_modules_type_check
	// (backend/db/migrations/011_system_design.sql) minus 'notes', which is
	// the Lesson default and never needs to be stated explicitly.
	validLessonModuleTypeOverrides = map[string]bool{
		"system_design": true,
	}
)

// context identifies a document for error messages: prefer id_key (stable,
// always intended to be present) and fall back to title so a document
// missing id_key still produces a locatable error instead of an empty label.
func (c Common) context(kind string) string {
	label := c.IDKey
	if label == "" {
		label = c.Title
	}
	if label == "" {
		label = "(unidentified)"
	}
	return fmt.Sprintf("%s %q", kind, label)
}

func (c Common) validate(kind string) []error {
	ctx := c.context(kind)
	var errs []error
	if strings.TrimSpace(c.IDKey) == "" {
		errs = append(errs, fmt.Errorf("%s: id_key is required", ctx))
	}
	if strings.TrimSpace(c.Course) == "" {
		errs = append(errs, fmt.Errorf("%s: course is required", ctx))
	}
	if strings.TrimSpace(c.Section) == "" {
		errs = append(errs, fmt.Errorf("%s: section is required", ctx))
	}
	if strings.TrimSpace(c.Title) == "" {
		errs = append(errs, fmt.Errorf("%s: title is required", ctx))
	}
	if c.Position < 0 {
		errs = append(errs, fmt.Errorf("%s: position must be >= 0, got %d", ctx, c.Position))
	}
	tc := textCheck{ctx: ctx}
	tc.line("id_key", c.IDKey)
	tc.line("course", c.Course)
	tc.line("section", c.Section)
	tc.line("section_title", c.SectionTitle)
	tc.line("section_group", c.SectionGroup)
	tc.line("title", c.Title)
	tc.lines("source", c.Source)
	return append(errs, tc.errs...)
}

// Validate checks Lesson against the canonical schema rules. It returns a
// joined error (errors.Join) covering every violation found, not just the
// first, since this runs as a batch audit over dozens of authored files.
func (l *Lesson) Validate() error {
	ctx := l.Common.context("lesson")
	errs := l.Common.validate("lesson")
	if strings.TrimSpace(l.Body) == "" {
		errs = append(errs, fmt.Errorf("%s: body is empty", ctx))
	}
	tb := textCheck{ctx: ctx}
	tb.body("body", l.Body)
	errs = append(errs, tb.errs...)
	if l.ModuleType != "" && !validLessonModuleTypeOverrides[l.ModuleType] {
		errs = append(errs, fmt.Errorf("%s: invalid type override %q", ctx, l.ModuleType))
	}

	markers := labTaskMarkerPattern.FindAllStringSubmatch(l.Body, -1)

	if l.Lab != nil {
		errs = append(errs, l.Lab.validate(ctx)...)

		// A lab attached to a lesson is reached via its first [[lab-task:N]]
		// marker's Launch-Lab hero (frontend/components/courses/module-notes.tsx
		// only renders it at the first marker's position) — a lab with tasks
		// but no marker in the body is silently unreachable in the app.
		if len(l.Lab.Tasks) > 0 && len(markers) == 0 {
			errs = append(errs, fmt.Errorf("%s: has a lab with tasks but no [[lab-task:N]] marker in the body — the lab would be unreachable", ctx))
		}
		for _, m := range markers {
			n, err := strconv.Atoi(m[1])
			if err != nil || n < 1 || n > len(l.Lab.Tasks) {
				errs = append(errs, fmt.Errorf("%s: [[lab-task:%s]] does not match any of the lab's %d task(s) — LessonLabTaskCard renders nothing for an out-of-range position", ctx, m[1], len(l.Lab.Tasks)))
			}
		}
	} else if len(markers) > 0 {
		errs = append(errs, fmt.Errorf("%s: body has [[lab-task:N]] marker(s) but no lab: block is attached", ctx))
	}

	return errors.Join(errs...)
}

// Validate checks Quiz against the canonical schema rules, including every
// question's type-specific requirements. Returns a joined error covering
// every violation found.
func (q *Quiz) Validate() error {
	ctx := q.Common.context("quiz")
	errs := q.Common.validate("quiz")

	if q.PassPercentage < 0 || q.PassPercentage > 100 {
		errs = append(errs, fmt.Errorf("%s: pass_percentage must be in [0,100], got %d", ctx, q.PassPercentage))
	}
	if len(q.Questions) == 0 {
		errs = append(errs, fmt.Errorf("%s: at least one question is required", ctx))
	}
	if q.Practice && len(q.Questions) > maxPracticeProblems {
		errs = append(errs, fmt.Errorf("%s: a practice quiz holds at most %d problems, got %d", ctx, maxPracticeProblems, len(q.Questions)))
	}

	for i, question := range q.Questions {
		qctx := fmt.Sprintf("%s: question[%d] (id_key=%q)", ctx, i, question.IDKey)
		qt := textCheck{ctx: qctx}
		qt.line("id_key", question.IDKey)
		qt.line("type", question.Type)
		qt.line("difficulty", question.Difficulty)
		qt.body("prompt", question.Prompt)
		qt.body("explanation", question.Explanation)
		qt.lines("languages", question.Languages)
		for _, o := range question.Options {
			qt.body("option text", o.Text)
		}
		for lang, code := range question.StarterCode {
			qt.line("starter_code language", lang)
			qt.body("starter_code", code)
		}
		for _, tcase := range question.TestCases {
			qt.body("test case stdin", tcase.Stdin)
			qt.body("test case expected", tcase.Expected)
		}
		errs = append(errs, qt.errs...)

		if !validQuestionTypes[question.Type] {
			errs = append(errs, fmt.Errorf("%s: invalid type %q", qctx, question.Type))
			continue
		}

		if q.Practice {
			if question.Type != "coding" {
				errs = append(errs, fmt.Errorf("%s: a practice quiz holds only coding questions", qctx))
			} else if _, _, ok := SplitProblemPrompt(question.Prompt); !ok {
				errs = append(errs, fmt.Errorf("%s: a practice prompt starts with a bold title line followed by the description", qctx))
			}
		}

		switch question.Type {
		case "mcq":
			if len(question.Options) < 2 {
				errs = append(errs, fmt.Errorf("%s: mcq requires at least 2 options, got %d", qctx, len(question.Options)))
			}
			correctCount := 0
			for _, opt := range question.Options {
				if opt.Correct {
					correctCount++
				}
			}
			if correctCount == 0 {
				errs = append(errs, fmt.Errorf("%s: mcq requires at least one correct option", qctx))
			} else if !question.Multiple && correctCount != 1 {
				errs = append(errs, fmt.Errorf("%s: mcq with multiple=false requires exactly one correct option, got %d", qctx, correctCount))
			}

		case "coding":
			if len(question.TestCases) == 0 {
				errs = append(errs, fmt.Errorf("%s: coding requires at least one test case", qctx))
			}
		}
	}

	return errors.Join(errs...)
}

// validate checks a LabSpec against the canonical schema rules, including the
// publish-time invariants mirrored from docs/labs.md's "Required lab blocks
// section unlock" rule (a required lab must have at least one non-optional
// task, or it could never be completed). ctx identifies the owning document
// (a standalone lab doc, or a lesson doc's attached lab) in error messages.
// Returns the individual errors found — callers join them.
func (s *LabSpec) validate(ctx string) []error {
	var errs []error
	errs = append(errs, s.checkText(ctx)...)

	if s.Recipe != "" {
		if s.RecipeSpec == nil {
			errs = append(errs, fmt.Errorf("%s: recipe %q was not loaded", ctx, s.Recipe))
			return errs
		}
		if s.LabType != "" || s.Environment != "" || len(s.Tasks) > 0 || len(s.Files) > 0 || strings.TrimSpace(s.SetupScript) != "" {
			errs = append(errs, fmt.Errorf("%s: a recipe lab takes its lab type, environment, setup and tasks from the lab kind; omit lab_type, environment, tasks, files and setup_script", ctx))
		}
		return append(errs, s.RecipeSpec.validate(ctx)...)
	}
	if !validLabTypes[s.LabType] {
		errs = append(errs, fmt.Errorf("%s: invalid lab_type %q", ctx, s.LabType))
	}
	if !validWorkspaceLayouts[s.WorkspaceLayout] {
		errs = append(errs, fmt.Errorf("%s: invalid workspace_layout %q", ctx, s.WorkspaceLayout))
	}
	if strings.TrimSpace(s.Environment) == "" {
		errs = append(errs, fmt.Errorf("%s: environment is required", ctx))
	}
	// playground and sandbox labs may have zero tasks — free exploration; a
	// sandbox with tasks is graded via batch Submit instead of per-task Check.
	if s.LabType != "playground" && s.LabType != "sandbox" && len(s.Tasks) == 0 {
		errs = append(errs, fmt.Errorf("%s: at least one task is required (lab_type != playground|sandbox)", ctx))
	}
	if s.PreviewPort < 0 || s.PreviewPort > 65535 {
		errs = append(errs, fmt.Errorf("%s: preview_port must be in [0,65535], got %d", ctx, s.PreviewPort))
	}

	if s.IsRequired {
		hasNonOptional := false
		for _, t := range s.Tasks {
			if !t.IsOptional {
				hasNonOptional = true
				break
			}
		}
		if !hasNonOptional {
			errs = append(errs, fmt.Errorf("%s: is_required labs need at least one non-optional task", ctx))
		}
	}

	for i, task := range s.Tasks {
		tctx := fmt.Sprintf("%s: task[%d] (id_key=%q)", ctx, i, task.IDKey)
		if strings.TrimSpace(task.Title) == "" {
			errs = append(errs, fmt.Errorf("%s: title is required", tctx))
		}
		if strings.TrimSpace(task.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", tctx))
		}
		if strings.TrimSpace(task.VerificationScript) == "" {
			errs = append(errs, fmt.Errorf("%s: verification_script is required", tctx))
		}
		if task.VerifyTimeoutSeconds < 0 || task.VerifyTimeoutSeconds > MaxVerifyTimeoutSeconds {
			errs = append(errs, fmt.Errorf("%s: verify_timeout_seconds must be 0 (default) or 1..%d, got %d", tctx, MaxVerifyTimeoutSeconds, task.VerifyTimeoutSeconds))
		}
	}

	return errs
}

// labFilePathRE keeps a starter-file path inert in the unquoted shell lines
// buildSetupScript writes: plain segments only, no spaces or metacharacters.
var labFilePathRE = regexp.MustCompile(`^[A-Za-z0-9._@+-]+(/[A-Za-z0-9._@+-]+)*$`)

// checkText applies the control-character rules to every free-text field of
// the lab and the shell-safety rule to starter-file paths.
func (s *LabSpec) checkText(ctx string) []error {
	tc := textCheck{ctx: ctx}
	tc.line("lab_type", s.LabType)
	tc.line("environment", s.Environment)
	tc.line("workspace_layout", s.WorkspaceLayout)
	tc.line("recipe", s.Recipe)
	tc.body("run_script", s.RunScript)
	tc.body("setup_script", s.SetupScript)
	for i, f := range s.Files {
		fctx := fmt.Sprintf("file[%d]", i)
		tc.line(fctx+" path", f.Path)
		tc.body(fctx+" content", f.Content)
		if !labFilePathRE.MatchString(f.Path) || slicesContains(strings.Split(f.Path, "/"), "..") {
			tc.errs = append(tc.errs, fmt.Errorf("%s: %s: path %q must be a plain relative path of [A-Za-z0-9._@+-] segments without ..", ctx, fctx, f.Path))
		}
	}
	for i, t := range s.Tasks {
		tctx := fmt.Sprintf("task[%d]", i)
		tc.line(tctx+" id_key", t.IDKey)
		tc.line(tctx+" title", t.Title)
		tc.body(tctx+" description", t.Description)
		tc.body(tctx+" verification_script", t.VerificationScript)
		tc.body(tctx+" hint_context", t.HintContext)
		tc.body(tctx+" explanation_context", t.ExplanationContext)
		tc.body(tctx+" solution_script", t.SolutionScript)
	}
	if r := s.RecipeSpec; r != nil {
		tc.line("recipe lab_kind", r.LabKind)
		tc.line("recipe app_range", r.AppRange)
		tc.line("recipe difficulty_override", r.DifficultyOverride)
		for i, b := range r.Blocks {
			tc.line(fmt.Sprintf("recipe block[%d]", i), b.Block)
			tc.line(fmt.Sprintf("recipe block[%d] role", i), b.Role)
			tc.line(fmt.Sprintf("recipe block[%d] pool", i), b.Pool)
		}
	}
	return tc.errs
}

func slicesContains(items []string, want string) bool {
	for _, it := range items {
		if it == want {
			return true
		}
	}
	return false
}

// Validate checks Lab against the canonical schema rules. Returns a joined
// error covering every violation found.
func (l *Lab) Validate() error {
	ctx := l.Common.context("lab")
	errs := l.Common.validate("lab")
	errs = append(errs, l.LabSpec.validate(ctx)...)
	return errors.Join(errs...)
}

// Validate dispatches to the concrete document's Validate method based on
// Kind.
func (d *Document) Validate() error {
	switch d.Kind {
	case KindLesson:
		if d.Lesson == nil {
			return fmt.Errorf("canonical.Document.Validate: %s: kind is lesson but Lesson is nil", d.Path)
		}
		return d.Lesson.Validate()
	case KindQuiz:
		if d.Quiz == nil {
			return fmt.Errorf("canonical.Document.Validate: %s: kind is quiz but Quiz is nil", d.Path)
		}
		return d.Quiz.Validate()
	case KindLab:
		if d.Lab == nil {
			return fmt.Errorf("canonical.Document.Validate: %s: kind is lab but Lab is nil", d.Path)
		}
		return d.Lab.Validate()
	default:
		return fmt.Errorf("canonical.Document.Validate: %s: unknown kind %q", d.Path, d.Kind)
	}
}

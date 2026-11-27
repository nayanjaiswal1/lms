package courses

import (
	"encoding/json"
	"time"
)

const (
	StatusDraft     = "draft"
	StatusReview    = "review"
	StatusPublished = "published"
	StatusArchived  = "archived"

	ModuleTypeVideo        = "video"
	ModuleTypePDF          = "pdf"
	ModuleTypeNotes        = "notes"
	ModuleTypeAssessment   = "assessment"
	ModuleTypeSystemDesign = "system_design"
	// ModuleTypeCoding modules hold LeetCode-style practice problems
	// (internal/codingpractice). The content pipeline creates them and only an
	// accepted submission for every problem completes them.
	ModuleTypeCoding = "coding"
	// ModuleTypeLab modules are provisioned through the labs domain (see
	// db/fixtures + internal/labs), never created via the generic
	// CreateModule endpoint — only UpdateModule needs to recognize it so
	// existing lab modules stay editable.
	ModuleTypeLab = "lab"

	ProgressNotStarted = "not_started"
	ProgressInProgress = "in_progress"
	ProgressCompleted  = "completed"

	DifficultyBeginner     = "beginner"
	DifficultyIntermediate = "intermediate"
	DifficultyAdvanced     = "advanced"

	titleMinLen       = 3
	titleMaxLen       = 200
	moduleTitleMinLen = 1
	moduleTitleMaxLen = 200
	descriptionMaxLen = 2000
)

var validDifficulties = map[string]bool{
	DifficultyBeginner: true, DifficultyIntermediate: true, DifficultyAdvanced: true,
}

// IsValidDifficulty is the single source of truth for the allowed difficulty values.
func IsValidDifficulty(d string) bool { return validDifficulties[d] }

type Course struct {
	ID             string   `json:"id"`
	OrgID          string   `json:"org_id"`
	CreatorID      string   `json:"creator_id"`
	Title          string   `json:"title"`
	Slug           string   `json:"slug"`
	Description    *string  `json:"description"`
	CoverURL       *string  `json:"cover_url"`
	Difficulty     string   `json:"difficulty"`
	Tags           []string `json:"tags"`
	Status         string   `json:"status"`
	ForkedFromID   *string  `json:"forked_from_id"`
	PriceCents     int      `json:"price_cents"`
	IsFree         bool     `json:"is_free"`
	IsPublic       bool     `json:"is_public"`
	EstimatedHours *float64 `json:"estimated_hours"`
	// DurationDays is how many days the course runs or takes; nil = self-paced.
	DurationDays   *int   `json:"duration_days"`
	InstructorName string `json:"instructor_name"`
	// Instructor is the hover-card preview; only set by the catalog and
	// enrollment list queries, omitted elsewhere.
	Instructor  *InstructorPreview `json:"instructor,omitempty"`
	AvgRating   *float64           `json:"avg_rating"`
	ReviewCount int                `json:"review_count"`
	// EnrollmentCount powers the catalog "popular" sort; only set by the list queries.
	EnrollmentCount             int        `json:"enrollment_count"`
	StartsAt                    *time.Time `json:"starts_at"`
	EndsAt                      *time.Time `json:"ends_at"`
	CertificateThresholdPercent *int       `json:"certificate_threshold_percent,omitempty"`
	// DisableCodeRun locks the in-lesson code runner for every code block in
	// this course — the instructor's kill switch when a language's Piston
	// execution isn't appropriate for the material (e.g. security exercises
	// that show exploit code students shouldn't get a free sandbox to run).
	// Static code blocks and the language switcher itself are unaffected.
	DisableCodeRun bool `json:"disable_code_run"`
	// DisableReflection hides the "Reflect" box on every notes lesson in this
	// course and lifts ModuleCompleteButton's gate on it — mirrors
	// DisableCodeRun (default false = reflection shown and required before a
	// notes lesson can be marked complete). Instructors flip this on for
	// courses where the free-form reflection doesn't fit (e.g. reference/skim
	// material).
	DisableReflection bool `json:"disable_reflection"`
	// DisableKnowledgeCheck hides the embedded knowledge check on every notes
	// lesson in this course and lifts its Mark Complete gate (UpdateProgress).
	DisableKnowledgeCheck bool `json:"disable_knowledge_check"`
	// EnforceSequential locks each module until every earlier required module
	// is complete (see Service.CheckModuleAccess).
	EnforceSequential bool      `json:"enforce_sequential"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// CourseReview is one student's star rating (1-5) for a course. A user may
// have at most one review per course (see UNIQUE constraint) — resubmitting
// updates the existing row rather than creating a new one.
type CourseReview struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	UserID    string    `json:"user_id"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"` // optional written review; "" when none
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CourseSection struct {
	ID         string         `json:"id"`
	CourseID   string         `json:"course_id"`
	Title      string         `json:"title"`
	Position   int            `json:"position"`
	GroupTitle *string        `json:"group_title"` // optional group heading (canonical section_group); nil = ungrouped
	CreatedAt  time.Time      `json:"created_at"`
	Modules    []CourseModule `json:"modules,omitempty"`
}

type CourseModule struct {
	ID               string                   `json:"id"`
	CourseID         string                   `json:"course_id"`
	SectionID        string                   `json:"section_id"`
	Title            string                   `json:"title"`
	Type             string                   `json:"type"`
	Position         int                      `json:"position"`
	IsFreePreview    bool                     `json:"is_free_preview"`
	StorageKey       *string                  `json:"storage_key,omitempty"`
	DurationSeconds  *int                     `json:"duration_seconds,omitempty"`
	ContentBody      *string                  `json:"content_body,omitempty"`
	AssessmentID     *string                  `json:"assessment_id,omitempty"`
	EstimatedMinutes *int                     `json:"estimated_minutes,omitempty"`
	KnowledgeCheck   []KnowledgeCheckQuestion `json:"knowledge_check,omitempty"`
	// LabID links a type='lab' module to its lab_definitions row (see
	// migration 044_course_library.sql). Resolution/completion go through
	// this, never lab_definitions.module_id, so one published lab can be
	// placed (referenced) in more than one module/course — see
	// labs.Repo.GetLabByModuleID.
	LabID *string `json:"lab_id,omitempty"`
	// LabIsRequired gates "required to complete this section" per placement
	// — the same lab can be required in one course and optional in another.
	LabIsRequired bool `json:"lab_is_required,omitempty"`
	// Locked marks a module hidden by an enforce_sequential course; set on read.
	Locked bool `json:"locked,omitempty"`
	// CopiedFromModuleID is set on a notes module inserted by
	// library.Service.Attach as a copy of another module's content_body
	// (docs/debug-labs.md L1 "Notes lesson: Copy"). nil for every other kind
	// of module, including referenced labs/quizzes.
	CopiedFromModuleID *string `json:"copied_from_module_id,omitempty"`
	// Problems names what a type='coding' module holds, so the course outline can list them.
	Problems  []ModuleProblem `json:"problems,omitempty"`
	StartsAt  *time.Time      `json:"starts_at"`
	EndsAt    *time.Time      `json:"ends_at"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ModuleProblem is one practice problem as the course outline lists it.
type ModuleProblem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
}

// KnowledgeCheckQuestion is one entry of a notes module's knowledge_check
// jsonb column — the server-side grading/gating key for an embedded question
// authored via a lesson's ```knowledge-check fenced block (see
// contentpipeline/generator/render_lesson.go). Correct is populated only for
// "mcq" questions; "sql" questions have no server-side executor to verify
// against (see backend/internal/assessment/executor.go), so they carry no
// answer key and stay client-graded like the pre-existing sql-challenge
// lesson segment already does.
type KnowledgeCheckQuestion struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Correct string `json:"correct,omitempty"`
}

// LessonCheckAttempt is one row of lesson_check_attempts — a single submit of
// one knowledge-check question, correct or wrong.
type LessonCheckAttempt struct {
	ID           string          `json:"id"`
	OrgID        string          `json:"-"`
	UserID       string          `json:"-"`
	ModuleID     string          `json:"module_id"`
	QuestionID   string          `json:"question_id"`
	QuestionType string          `json:"question_type"`
	Answer       json.RawMessage `json:"answer"`
	IsCorrect    bool            `json:"is_correct"`
	CreatedAt    time.Time       `json:"created_at"`
}

// LessonReflection is one student's free-text "what did you understand from
// this lesson" reflection for a notes module — captured at the bottom of
// every lesson page, below the mcq knowledge-check. Ungraded, one row per
// (user, module); resubmitting replaces the previous answer rather than
// accumulating a history, since only the student's current stated
// understanding matters to a future revision-plan / concept-dependency-graph
// reader, which does not exist yet — this table only captures the raw input.
type LessonReflection struct {
	ID       string `json:"id"`
	OrgID    string `json:"-"`
	UserID   string `json:"-"`
	ModuleID string `json:"module_id"`
	Response string `json:"response"`
	// Source distinguishes a student-typed reflection ("manual", the default)
	// from one written by their connected AI client via the log_understanding
	// MCP tool ("ai") — revisionplan can weight the two differently.
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LessonNote is a student's personal, editable overlay on a lesson — separate
// from the graded/ungraded module content itself. One row per (user, module);
// saving replaces the previous note. Source distinguishes a manual edit from
// one written by the student's connected AI client via the save_my_lesson_note
// MCP tool.
type LessonNote struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"-"`
	UserID    string    `json:"-"`
	ModuleID  string    `json:"module_id"`
	Content   string    `json:"content"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CourseTree struct {
	Course
	Sections []SectionWithModules `json:"sections"`
}

// CourseDetailForViewer is CourseTree plus the caller's own relationship to
// the course — enrollment status, progress, and star rating — folded into
// one response. Backs GET /api/courses/by-slug/{slug}, so the course detail
// page doesn't need to fetch the whole catalog + full enrollment list just
// to resolve one course by slug, nor issue separate round trips for data
// that's already scoped to (user, course). Progress and MyRating stay nil
// when the viewer isn't enrolled, since neither concept applies yet.
type CourseDetailForViewer struct {
	CourseTree
	IsEnrolled bool                   `json:"is_enrolled"`
	Progress   *CourseProgressSummary `json:"progress"`
	MyRating   *int                   `json:"my_rating"`
	MyComment  string                 `json:"my_comment"`
	Bundles    []BundleRef            `json:"bundles"` // published bundles this course is part of
}

type SectionWithModules struct {
	CourseSection
	Modules []CourseModule `json:"modules"`
}

type Enrollment struct {
	ID          string             `json:"id"`
	UserID      string             `json:"user_id"`
	CourseID    string             `json:"course_id"`
	GroupID     *string            `json:"group_id"`
	EnrolledBy  *string            `json:"enrolled_by"`
	EnrolledAt  time.Time          `json:"enrolled_at"`
	CompletedAt *time.Time         `json:"completed_at"`
	ArchivedAt  *time.Time         `json:"archived_at"`
	Course      Course             `json:"course"`
	Progress    EnrollmentProgress `json:"progress"`
}

// EnrollmentProgress is one enrolled course's completion snapshot, embedded
// directly on Enrollment so GET /api/enrollments/me returns everything the
// dashboard needs in a single call instead of a per-course progress fetch
// (see Repo.GetMyEnrollments's LATERAL join). LastActivityAt is the most
// recent module_progress.updated_at for this user in this course — nil when
// no module has been touched yet, in which case callers fall back to
// EnrolledAt.
type EnrollmentProgress struct {
	Completed      int        `json:"completed"`
	Total          int        `json:"total"`
	Pct            float64    `json:"pct"`
	LastActivityAt *time.Time `json:"last_activity_at"`
}

type ModuleProgress struct {
	ID                  string     `json:"id"`
	UserID              string     `json:"user_id"`
	ModuleID            string     `json:"module_id"`
	CourseID            string     `json:"course_id"`
	Status              string     `json:"status"`
	LastPositionSeconds int        `json:"last_position_seconds"`
	CompletedAt         *time.Time `json:"completed_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type CourseProgress struct {
	Completed int     `json:"completed"`
	Total     int     `json:"total"`
	Pct       float64 `json:"pct"`
}

// CourseProgressSummary is the response shape for GET /api/courses/{id}/progress/me —
// aggregate completion plus the per-module rows the frontend needs to render
// completion badges and resume-at-the-right-module navigation.
type CourseProgressSummary struct {
	Completed int              `json:"completed"`
	Total     int              `json:"total"`
	Pct       float64          `json:"pct"`
	Modules   []ModuleProgress `json:"modules"`
}

type ModuleContent struct {
	Module     CourseModule `json:"module"`
	ContentURL *string      `json:"content_url,omitempty"`
}

// LearningContext is a single, pre-aggregated snapshot of where a student
// currently stands — the answer to "what does my connected AI already know
// without me re-explaining it." It exists because an MCP tool call only ever
// returns what it's asked for; without one call that summarizes everything
// relevant, an AI client would need to make several separate lookups (and
// often wouldn't bother, defaulting back to asking the student to recap).
type LearningContext struct {
	Courses           []CourseProgressBrief `json:"courses"`
	RecentReflections []ReflectionSummary   `json:"recent_reflections"`
}

// CourseProgressBrief is one enrolled course's completion state — enough to
// answer "what am I enrolled in and how far along am I" without loading each
// course's full section/module tree.
type CourseProgressBrief struct {
	CourseID  string  `json:"course_id"`
	Title     string  `json:"title"`
	Completed int     `json:"completed_modules"`
	Total     int     `json:"total_modules"`
	Pct       float64 `json:"pct"`
}

// ReflectionSummary is one lesson_reflections row with its lesson/course
// title joined in, so a reader doesn't need a second lookup per reflection
// to know what it's about.
type ReflectionSummary struct {
	CourseTitle string    `json:"course_title"`
	ModuleTitle string    `json:"module_title"`
	ModuleID    string    `json:"module_id"`
	Response    string    `json:"response"`
	Source      string    `json:"source"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NextTopic is the response shape for the "what to learn next" card
// (GET /api/courses/next-topic and the get_next_topic MCP tool): one course,
// chosen by rule from the student's own progress and interests, never at
// random. Reason says which rule picked it.
type NextTopic struct {
	Course   Course              `json:"course"`
	Reason   string              `json:"reason"`
	Progress *EnrollmentProgress `json:"progress"` // set only when Reason is NextReasonContinue
}

type StudentProgress struct {
	UserID    string  `json:"user_id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Completed int     `json:"completed"`
	Total     int     `json:"total"`
	Pct       float64 `json:"pct"`
}

// Bundle clubs several existing courses together in an order. It references
// courses rather than copying them, so enrollment, progress and certificates
// all stay per course — a bundle is a curated path plus one "enroll in all"
// action (docs/courses.md "Bundles").
type Bundle struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	CreatorID   string    `json:"creator_id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	CoverURL    *string   `json:"cover_url"`
	Status      string    `json:"status"` // draft | published
	CourseCount int       `json:"course_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// BundleCourse is one course inside a bundle plus the viewer's relationship
// to it — enough to render the bundle page without a per-course round trip.
type BundleCourse struct {
	ID             string         `json:"id"`
	Slug           string         `json:"slug"`
	Title          string         `json:"title"`
	Description    *string        `json:"description"`
	CoverURL       *string        `json:"cover_url"`
	Difficulty     string         `json:"difficulty"`
	Status         string         `json:"status"`
	IsFree         bool           `json:"is_free"`
	PriceCents     int            `json:"price_cents"`
	EstimatedHours *float64       `json:"estimated_hours"`
	DurationDays   *int           `json:"duration_days"`
	Position       int            `json:"position"`
	IsEnrolled     bool           `json:"is_enrolled"`
	Progress       CourseProgress `json:"progress"`
}

// BundleDetail is a bundle with its ordered courses. Progress aggregates
// completed/total modules across every course in the bundle.
type BundleDetail struct {
	Bundle
	Courses  []BundleCourse `json:"courses"`
	Progress CourseProgress `json:"progress"`
}

// BundleRef is the minimal bundle identity shown as a "Part of" chip on a
// course page.
type BundleRef struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// BundleEnrollResult reports what "enroll in all" did: free courses are
// enrolled in one transaction; paid ones are listed so the client can send
// the student through each course's own checkout.
type BundleEnrollResult struct {
	EnrolledCourseIDs         []string `json:"enrolled_course_ids"`
	RequiresPurchaseCourseIDs []string `json:"requires_purchase_course_ids"`
}

// InstructorPreview is the student-safe slice of an instructor shown in the
// course-card hover. Headline/Bio/ProfileSlug are nil unless the instructor
// enabled a public profile.
type InstructorPreview struct {
	AvatarURL   *string `json:"avatar_url"`
	Headline    *string `json:"headline"`
	Bio         *string `json:"bio"`
	ProfileSlug *string `json:"profile_slug"`
	CourseCount int     `json:"course_count"`
}

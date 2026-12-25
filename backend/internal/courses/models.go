package courses

import (
	"encoding/json"
	"github.com/mindforge/backend/internal/ppp"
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

	ModuleTypeCoding = "coding"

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

	DurationDays   *int   `json:"duration_days"`
	InstructorName string `json:"instructor_name"`

	Instructor  *InstructorPreview `json:"instructor,omitempty"`
	AvgRating   *float64           `json:"avg_rating"`
	ReviewCount int                `json:"review_count"`

	EnrollmentCount             int        `json:"enrollment_count"`
	StartsAt                    *time.Time `json:"starts_at"`
	EndsAt                      *time.Time `json:"ends_at"`
	CertificateThresholdPercent *int       `json:"certificate_threshold_percent,omitempty"`

	DisableCodeRun bool `json:"disable_code_run"`

	DisableReflection bool `json:"disable_reflection"`

	DisableKnowledgeCheck bool `json:"disable_knowledge_check"`

	EnforceSequential bool      `json:"enforce_sequential"`
	PPPEnabled        bool      `json:"ppp_enabled"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type CourseReview struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	UserID    string    `json:"user_id"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CourseSection struct {
	ID         string         `json:"id"`
	CourseID   string         `json:"course_id"`
	Title      string         `json:"title"`
	Position   int            `json:"position"`
	GroupTitle *string        `json:"group_title"`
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

	LabID *string `json:"lab_id,omitempty"`

	LabIsRequired bool `json:"lab_is_required,omitempty"`

	Locked     bool       `json:"locked,omitempty"`
	LockReason string     `json:"lock_reason,omitempty"`
	UnlocksAt  *time.Time `json:"unlocks_at,omitempty"`

	CopiedFromModuleID *string `json:"copied_from_module_id,omitempty"`

	Problems  []ModuleProblem `json:"problems,omitempty"`
	StartsAt  *time.Time      `json:"starts_at"`
	EndsAt    *time.Time      `json:"ends_at"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type ModuleProblem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
}

type KnowledgeCheckQuestion struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Correct string `json:"correct,omitempty"`
}

type LessonCheckAttempt struct {
	ID           string          `json:"id"`
	OrgID        string          `json:"-"`
	UserID       string          `json:"-"`
	ModuleID     string          `json:"module_id"`
	QuestionID   string          `json:"question_id"`
	QuestionType string          `json:"question_type"`
	Answer       json.RawMessage `json:"answer"`
	IsCorrect    bool            `json:"is_correct"`
	WrongTries   int             `json:"-"`
	CreatedAt    time.Time       `json:"created_at"`
}

type LessonReflection struct {
	ID       string `json:"id"`
	OrgID    string `json:"-"`
	UserID   string `json:"-"`
	ModuleID string `json:"module_id"`
	Response string `json:"response"`

	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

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

type CourseDetailForViewer struct {
	CourseTree
	IsEnrolled bool                   `json:"is_enrolled"`
	Progress   *CourseProgressSummary `json:"progress"`
	MyRating   *int                   `json:"my_rating"`
	MyComment  string                 `json:"my_comment"`
	Bundles    []BundleRef            `json:"bundles"`

	RegionalPrice *ppp.Quote `json:"regional_price,omitempty"`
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

type LearningContext struct {
	Courses           []CourseProgressBrief `json:"courses"`
	RecentReflections []ReflectionSummary   `json:"recent_reflections"`
}

type CourseProgressBrief struct {
	CourseID  string  `json:"course_id"`
	Title     string  `json:"title"`
	Completed int     `json:"completed_modules"`
	Total     int     `json:"total_modules"`
	Pct       float64 `json:"pct"`
}

type ReflectionSummary struct {
	CourseTitle string    `json:"course_title"`
	ModuleTitle string    `json:"module_title"`
	ModuleID    string    `json:"module_id"`
	Response    string    `json:"response"`
	Source      string    `json:"source"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type NextTopic struct {
	Course   Course              `json:"course"`
	Reason   string              `json:"reason"`
	Progress *EnrollmentProgress `json:"progress"`
}

type StudentProgress struct {
	UserID    string  `json:"user_id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Completed int     `json:"completed"`
	Total     int     `json:"total"`
	Pct       float64 `json:"pct"`
}

type Bundle struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	CreatorID   string    `json:"creator_id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	CoverURL    *string   `json:"cover_url"`
	Status      string    `json:"status"`
	CourseCount int       `json:"course_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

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

type BundleDetail struct {
	Bundle
	Courses  []BundleCourse `json:"courses"`
	Progress CourseProgress `json:"progress"`
}

type BundleRef struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type BundleEnrollResult struct {
	EnrolledCourseIDs         []string `json:"enrolled_course_ids"`
	RequiresPurchaseCourseIDs []string `json:"requires_purchase_course_ids"`
	GeoRestrictedCourseIDs    []string `json:"geo_restricted_course_ids"`
}

type InstructorPreview struct {
	AvatarURL   *string `json:"avatar_url"`
	Headline    *string `json:"headline"`
	Bio         *string `json:"bio"`
	ProfileSlug *string `json:"profile_slug"`
	CourseCount int     `json:"course_count"`
}

package assessment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/groups"
)

const (
	QuestionTypeMCQ        = "mcq"
	QuestionTypeCoding     = "coding"
	QuestionTypeSubjective = "subjective"

	AssessmentTypeMCQ            = "mcq"
	AssessmentTypeCoding         = "coding"
	AssessmentTypeMixed          = "mixed"
	AssessmentTypeFinalTest      = "final_test"
	AssessmentTypeOffline        = "offline"
	AssessmentTypePractice       = "practice"
	AssessmentTypeKnowledgeCheck = "knowledge_check"

	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusScheduled = "scheduled"
	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusArchived  = "archived"

	AttemptCreated    = "created"
	AttemptInProgress = "in_progress"
	AttemptSubmitted  = "submitted"
	AttemptEvaluating = "evaluating"
	AttemptEvaluated  = "evaluated"
	AttemptEvalFailed = "eval_failed"
	AttemptExpired    = "expired"

	AssigneeStudent = "student"
	AssigneeGroup   = groups.AssigneeGroup

	ParentStandalone = "standalone"
	ParentHiring     = "hiring"
)

var (
	ValidDifficulties = []string{"beginner", "intermediate", "advanced", "expert"}
	ValidParentTypes  = []string{"standalone", "course", "module", "roadmap", groups.AssigneeGroup, "bootcamp", "hiring"}
)

const (
	FullscreenExitPause      = "pause"
	FullscreenExitContinue   = "continue"
	FullscreenExitAutoSubmit = "auto_submit"
)

type ProctoringConfig struct {
	RequireFullscreen     bool   `json:"require_fullscreen"`
	FullscreenExitAction  string `json:"fullscreen_exit_action"`
	BlockCopyPaste        bool   `json:"block_copy_paste"`
	BlockRightClick       bool   `json:"block_right_click"`
	BlockDevtools         bool   `json:"block_devtools"`
	MaxTabSwitches        int    `json:"max_tab_switches"`
	MaxFocusLoss          int    `json:"max_focus_loss"`
	AutoSubmitOnViolation bool   `json:"auto_submit_on_violation"`
	HeartbeatSeconds      int    `json:"heartbeat_seconds"`
	RequireCamera         bool   `json:"require_camera"`
	AllowSecondaryCamera  bool   `json:"allow_secondary_camera"`
}

func DefaultProctoring() ProctoringConfig {
	return ProctoringConfig{
		RequireFullscreen:     true,
		FullscreenExitAction:  FullscreenExitPause,
		BlockCopyPaste:        true,
		BlockRightClick:       true,
		BlockDevtools:         true,
		MaxTabSwitches:        3,
		MaxFocusLoss:          5,
		AutoSubmitOnViolation: true,
		HeartbeatSeconds:      15,
		RequireCamera:         true,
		AllowSecondaryCamera:  true,
	}
}

func PracticeProctoring() ProctoringConfig {
	return ProctoringConfig{FullscreenExitAction: FullscreenExitContinue, HeartbeatSeconds: 15}
}

func defaultProctoringFor(parentType string) ProctoringConfig {
	if parentType == "course" || parentType == "module" {
		return PracticeProctoring()
	}
	return DefaultProctoring()
}

func decodeProctoring(parentType, assessmentType string, raw []byte) (ProctoringConfig, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("{}")) || bytes.Equal(trimmed, []byte("null")) {
		return defaultProctoringFor(parentType), nil
	}
	p := defaultProctoringFor(parentType)
	if err := json.Unmarshal(trimmed, &p); err != nil {
		return ProctoringConfig{}, fmt.Errorf("decode proctoring: %w", err)
	}
	if isSectionQuiz(parentType, assessmentType) {
		p.RequireCamera = false
		p.AllowSecondaryCamera = false
	}
	return p, nil
}

func isSectionQuiz(parentType, assessmentType string) bool {
	return (parentType == "course" || parentType == "module") && assessmentType != "final_test"
}

type MCQOption struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct,omitempty"`
}

type MCQContent struct {
	Prompt      string      `json:"prompt"`
	Multiple    bool        `json:"multiple"`
	Options     []MCQOption `json:"options"`
	Explanation string      `json:"explanation,omitempty"`
}

type TestCase struct {
	ID       string  `json:"id"`
	Stdin    string  `json:"stdin"`
	Expected string  `json:"expected"`
	Hidden   bool    `json:"hidden"`
	Weight   float64 `json:"weight"`
}

type CodingContent struct {
	Prompt        string            `json:"prompt"`
	Languages     []string          `json:"languages"`
	StarterCode   map[string]string `json:"starter_code"`
	TimeLimitMs   int               `json:"time_limit_ms"`
	MemoryLimitKb int               `json:"memory_limit_kb"`
	TestCases     []TestCase        `json:"test_cases"`

	Runtime      string            `json:"runtime,omitempty"`
	SandboxImage string            `json:"sandbox_image,omitempty"`
	SubmitPath   string            `json:"submit_path,omitempty"`
	VerifyFiles  map[string]string `json:"verify_files,omitempty"`

	VerifyCommand string `json:"verify_command,omitempty"`

	Editorial      string   `json:"editorial,omitempty"`
	Hints          []string `json:"hints,omitempty"`
	HintPenaltyPct int      `json:"hint_penalty_pct,omitempty"`
}

const RuntimeSandbox = "sandbox"

type SubjectiveContent struct {
	Prompt          string   `json:"prompt"`
	ExpectedTopics  []string `json:"expected_topics"`
	ReferenceAnswer string   `json:"reference_answer"`
	Skills          []string `json:"skills"`
}

type Category struct {
	ID       string  `json:"id"`
	OrgID    string  `json:"org_id"`
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
}

type Question struct {
	ID             string          `json:"id"`
	OrgID          string          `json:"org_id"`
	CategoryID     *string         `json:"category_id"`
	Type           string          `json:"type"`
	Title          string          `json:"title"`
	Difficulty     string          `json:"difficulty"`
	DefaultPoints  float64         `json:"default_points"`
	Tags           []string        `json:"tags"`
	Status         string          `json:"status"`
	CurrentVersion int             `json:"current_version"`
	Content        json.RawMessage `json:"content,omitempty"`
	CreatedBy      string          `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type QuestionUsage struct {
	QuestionID      string  `json:"question_id"`
	AssessmentID    string  `json:"assessment_id"`
	AssessmentTitle string  `json:"assessment_title"`
	CourseID        *string `json:"course_id"`
	CourseTitle     *string `json:"course_title"`
}

type Assessment struct {
	ID               string           `json:"id"`
	OrgID            string           `json:"org_id"`
	Title            string           `json:"title"`
	Slug             string           `json:"slug"`
	Description      *string          `json:"description"`
	Type             string           `json:"type"`
	Status           string           `json:"status"`
	ParentType       string           `json:"parent_type"`
	ParentID         *string          `json:"parent_id"`
	DurationMinutes  int              `json:"duration_minutes"`
	PassPercentage   float64          `json:"pass_percentage"`
	MaxAttempts      int              `json:"max_attempts"`
	TotalPoints      float64          `json:"total_points"`
	MockMode         bool             `json:"mock_mode"`
	ShortCode        *string          `json:"short_code,omitempty"`
	ShuffleQuestions bool             `json:"shuffle_questions"`
	ShuffleOptions   bool             `json:"shuffle_options"`
	AllowBacktrack   bool             `json:"allow_backtrack"`
	ShowResults      bool             `json:"show_results"`
	StartsAt         *time.Time       `json:"starts_at"`
	EndsAt           *time.Time       `json:"ends_at"`
	Proctoring       ProctoringConfig `json:"proctoring"`
	QuestionCount    int              `json:"question_count"`
	CreatedBy        string           `json:"created_by"`
	PublishedAt      *time.Time       `json:"published_at"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	CourseID    *string `json:"course_id"`
	CourseTitle *string `json:"course_title"`
	CourseSlug  *string `json:"course_slug"`
}

type Attempt struct {
	ID                string          `json:"id"`
	AssessmentID      string          `json:"assessment_id"`
	UserID            string          `json:"user_id"`
	OrgID             string          `json:"org_id"`
	AttemptNumber     int             `json:"attempt_number"`
	Status            string          `json:"status"`
	StartedAt         *time.Time      `json:"started_at"`
	SubmittedAt       *time.Time      `json:"submitted_at"`
	EvaluatedAt       *time.Time      `json:"evaluated_at"`
	ExpiresAt         *time.Time      `json:"expires_at"`
	DurationSeconds   int             `json:"duration_seconds"`
	Score             *float64        `json:"score"`
	MaxScore          *float64        `json:"max_score"`
	Percentage        *float64        `json:"percentage"`
	Passed            *bool           `json:"passed"`
	AutoSubmitted     bool            `json:"auto_submitted"`
	Snapshot          json.RawMessage `json:"snapshot,omitempty"`
	ProctoringSummary json.RawMessage `json:"proctoring_summary,omitempty"`
	RewardResult      json.RawMessage `json:"reward_result,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`

	ActiveSessionToken *string `json:"-"`
}

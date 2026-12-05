package paths

import (
	"encoding/json"
	"regexp"
	"time"
)

type Path struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   *string   `json:"description,omitempty"`
	Category      *string   `json:"category,omitempty"`
	IsSystem      bool      `json:"is_system"`
	CreatedBy     *string   `json:"created_by,omitempty"`
	SourcePathIDs []string  `json:"source_path_ids,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	ItemCount   int      `json:"item_count"`
	SolvedCount int      `json:"solved_count"`
	Topics      []string `json:"topics,omitempty"`

	OrgID           *string              `json:"org_id,omitempty"`
	IsPublic        bool                 `json:"is_public"`
	Mode            *string              `json:"mode,omitempty"`
	Status          string               `json:"status"`
	GoalDescription *string              `json:"goal_description,omitempty"`
	TargetRole      *string              `json:"target_role,omitempty"`
	SkillLevel      *string              `json:"skill_level,omitempty"`
	TimeframeWeeks  *int                 `json:"timeframe_weeks,omitempty"`
	FocusAreas      []string             `json:"focus_areas"`
	GenerationError *string              `json:"generation_error,omitempty"`
	GeneratedAt     *time.Time           `json:"generated_at,omitempty"`
	GroupMeta       map[string]GroupMeta `json:"group_meta"`
	Icon            *string              `json:"icon,omitempty"`

	DurationDays *int `json:"duration_days,omitempty"`

	ExpectedPct    float64 `json:"expected_pct"`
	ProgressPct    float64 `json:"progress_pct"`
	IsBehind       bool    `json:"is_behind"`
	WeeksRemaining int     `json:"weeks_remaining"`

	StartedOn *string `json:"started_on,omitempty"`

	CurrentDay   *int          `json:"current_day,omitempty"`
	PausedSince  *string       `json:"paused_since"`
	DaysBehind   int           `json:"days_behind"`
	PauseSummary *PauseSummary `json:"pause_summary,omitempty"`

	RemindTime *string `json:"remind_time,omitempty"`
}

type GroupMeta struct {
	Description    *string `json:"description,omitempty"`
	EstimatedWeeks *int    `json:"estimated_weeks,omitempty"`
	EstimatedHours *int    `json:"estimated_hours,omitempty"`
	Icon           *string `json:"icon,omitempty"`
}

func (s Path) Generated() bool { return s.GoalDescription != nil }

const (
	ModeGenerated = "generated"
	ModeDefined   = "defined"

	StatusGenerating = "generating"
	StatusActive     = "active"
	StatusCompleted  = "completed"
	StatusArchived   = "archived"
	StatusFailed     = "failed"

	ItemTypeCourse     = "course"
	ItemTypeLab        = "lab"
	ItemTypeDSAProblem = "dsa_problem"
	ItemTypeProject    = "project"
	ItemTypeReading    = "reading"
	ItemTypeQuiz       = "quiz"

	ResourceTypeCourse   = "course"
	ResourceTypeLab      = "lab"
	ResourceTypeQuestion = "question"
)

type GenerateRequest struct {
	Title           string   `json:"title"`
	GoalDescription string   `json:"goal_description"`
	TargetRole      string   `json:"target_role"`
	SkillLevel      string   `json:"skill_level"`
	TimeframeWeeks  int      `json:"timeframe_weeks"`
	FocusAreas      []string `json:"focus_areas"`
}

type UserPathSummary struct {
	Path
	Role string `json:"role"`
}

type PathPreview struct {
	Path
	IsSubscribed bool `json:"is_subscribed"`
}

type UpdatePathRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
	IsPublic    *bool   `json:"is_public,omitempty"`

	Icon       *string           `json:"icon,omitempty"`
	GroupIcons map[string]string `json:"group_icons,omitempty"`

	DurationDays *int `json:"duration_days,omitempty"`

	TargetRole *string `json:"target_role,omitempty"`
	SkillLevel *string `json:"skill_level,omitempty"`
}

type PathItem struct {
	ID              string          `json:"id"`
	PathID          string          `json:"path_id"`
	Title           string          `json:"title"`
	TopicTag        string          `json:"topic_tag"`
	Category        *string         `json:"category,omitempty"`
	Difficulty      *string         `json:"difficulty,omitempty"`
	ExternalURL     *string         `json:"external_url,omitempty"`
	OrderIndex      int             `json:"order_index"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
	Status          string          `json:"status"`
	SolvedAt        *time.Time      `json:"solved_at,omitempty"`
	RevisionAt      *time.Time      `json:"revision_at,omitempty"`
	ReviewCount     int             `json:"review_count"`
	Reviews         []time.Time     `json:"reviews"`
	Notes           json.RawMessage `json:"notes"`
	IsStarred       bool            `json:"is_starred"`
	NoRevision      bool            `json:"no_revision"`
	SolvedElsewhere bool            `json:"solved_elsewhere"`
	AlsoIn          []PathRef       `json:"also_in,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`

	GroupPath        []string `json:"group_path"`
	Description      *string  `json:"description,omitempty"`
	ItemType         *string  `json:"item_type,omitempty"`
	ResourceType     *string  `json:"resource_type,omitempty"`
	ResourceID       *string  `json:"resource_id,omitempty"`
	ResourceTitle    *string  `json:"resource_title,omitempty"`
	ResourceSlug     *string  `json:"resource_slug,omitempty"`
	EstimatedMinutes *int     `json:"estimated_minutes,omitempty"`

	DayOffset *int    `json:"day_offset,omitempty"`
	CueText   *string `json:"cue_text,omitempty"`
	DueOn     *string `json:"due_on,omitempty"`
}

type CreatePathRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Category    *string `json:"category,omitempty"`
	Icon        *string `json:"icon,omitempty"`

	DurationDays *int `json:"duration_days,omitempty"`

	ForceNew bool `json:"force_new,omitempty"`
}

type CombinePathsRequest struct {
	Name             string   `json:"name"`
	PathIDs          []string `json:"path_ids"`
	ExcludeTopicTags []string `json:"exclude_topic_tags,omitempty"`
}

type AddItemRequest struct {
	Title            string  `json:"title"`
	Category         *string `json:"category,omitempty"`
	Difficulty       *string `json:"difficulty,omitempty"`
	ExternalURL      *string `json:"external_url,omitempty"`
	DayOffset        *int    `json:"day_offset,omitempty"`
	CueText          *string `json:"cue_text,omitempty"`
	EstimatedMinutes *int    `json:"estimated_minutes,omitempty"`
	Skill            *string `json:"skill,omitempty"`
	Description      *string `json:"description,omitempty"`
	ItemType         *string `json:"item_type,omitempty"`

	GroupPath *[]string `json:"group_path,omitempty"`
}

const MaxBatchItems = 100

type ItemUpdate struct {
	ItemID string `json:"item_id"`
	UpdateItemRequest
}

type UpdateItemRequest struct {
	Title            *string       `json:"title,omitempty"`
	Category         *string       `json:"category,omitempty"`
	Difficulty       *string       `json:"difficulty,omitempty"`
	ExternalURL      Patch[string] `json:"external_url"`
	Description      *string       `json:"description,omitempty"`
	DayOffset        Patch[int]    `json:"day_offset"`
	CueText          Patch[string] `json:"cue_text"`
	EstimatedMinutes Patch[int]    `json:"estimated_minutes"`
	ItemType         *string       `json:"item_type,omitempty"`

	GroupPath *[]string `json:"group_path,omitempty"`
}

type SetStartRequest struct {
	StartedOn string `json:"started_on"`
}

type ProgressPatchRequest struct {
	Status     *string          `json:"status"`
	PathID     string           `json:"path_id"`
	RevisionAt *time.Time       `json:"revision_at"`
	Notes      *json.RawMessage `json:"notes"`
	Starred    *bool            `json:"starred"`
	NoRevision *bool            `json:"no_revision"`
}

type RecordReviewRequest struct {
	PathID     string     `json:"path_id"`
	ReviewedAt *time.Time `json:"reviewed_at"`
}

type ReviewDateRequest struct {
	PathID     string    `json:"path_id"`
	ReviewedAt time.Time `json:"reviewed_at"`
}

const (
	OpStatus      = "status"
	OpStarred     = "starred"
	OpNoRevision  = "no_revision"
	OpRevisionAt  = "revision_at"
	OpSolvedAt    = "solved_at"
	OpReviewAdd   = "review_add"
	OpReviewDate  = "review_date"
	OpReviewUndo  = "review_undo"
	OpReviewReset = "review_reset"
)

type ProgressOp struct {
	Type       string     `json:"type"`
	Status     *string    `json:"status,omitempty"`
	Starred    *bool      `json:"starred,omitempty"`
	NoRevision *bool      `json:"no_revision,omitempty"`
	RevisionAt *time.Time `json:"revision_at,omitempty"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
	SolvedAt   *time.Time `json:"solved_at,omitempty"`
	ReviewNo   int        `json:"review_no,omitempty"`
}

type ProgressUpdate struct {
	TopicTag string       `json:"topic_tag"`
	Ops      []ProgressOp `json:"ops"`
}

type BulkProgressRequest struct {
	PathID  string           `json:"path_id"`
	Updates []ProgressUpdate `json:"updates"`

	GuestID string `json:"guest_id,omitempty"`
}

type ResetProgressResponse struct {
	KeptShared int `json:"kept_shared"`
}

type BulkProgressResponse struct {
	Items []PathItem `json:"items"`
}

type UserPathSettings struct {
	RevisionIntervals []int `json:"revision_intervals"`
}

type UpdatePathSettingsRequest struct {
	PathID            string `json:"path_id"`
	RevisionIntervals []int  `json:"revision_intervals"`
}

type PathItemsResponse struct {
	Path              Path       `json:"path"`
	Items             []PathItem `json:"items"`
	RevisionIntervals []int      `json:"revision_intervals"`
}

var (
	validPathViews  = map[string]bool{"list": true, "table": true}
	validIndexViews = map[string]bool{"cards": true, "sheet": true}

	validPathGroupBy = regexp.MustCompile(`^(none|topic|difficulty|meta:[a-z][a-z0-9_]{0,31})$`)
)

type UserPathPreferences struct {
	View    *string `json:"view"`
	GroupBy *string `json:"group_by"`

	IndexView *string `json:"index_view"`

	ShowBuddies *bool `json:"show_buddies"`

	DismissedNotices []string `json:"dismissed_notices"`
}

var PathNotices = map[string]bool{"preview": true, "how-to-learn": true}

type UpdatePathPreferencesRequest struct {
	View        *string `json:"view"`
	GroupBy     *string `json:"group_by"`
	IndexView   *string `json:"index_view"`
	ShowBuddies *bool   `json:"show_buddies"`

	DismissNotice *string `json:"dismiss_notice"`
}

type PathRef struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

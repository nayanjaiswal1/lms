package paths

import (
	"encoding/json"
	"regexp"
	"time"
)

// Path is a curated problem list — either system-seeded (Striver's A2Z,
// NeetCode 150, Blind 75, Grind 169) or created by a user.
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
	// ItemCount, SolvedCount and Topics are only populated by the listing queries and by GetPathItems
	// on a roadmap — zero-value elsewhere. SolvedCount is the caller's done items.
	ItemCount   int      `json:"item_count"`
	SolvedCount int      `json:"solved_count"`
	Topics      []string `json:"topics,omitempty"`

	// Status is one of the Status* constants. The goal fields below are set together on a path generated from a
	// goal (see Generated) and nil on a hand-made one. IsPublic opts any path into the Discover gallery.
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
	Icon            *string              `json:"icon,omitempty"` // allow-listed icon name; nil = the default for the path
	// DurationDays is how long the path takes; a roadmap without one reports timeframe_weeks * 7. Nil = open ended.
	DurationDays *int `json:"duration_days,omitempty"`
	// Schedule status, computed per response by applyPace (active roadmaps with a timeframe only).
	ExpectedPct    float64 `json:"expected_pct"`
	ProgressPct    float64 `json:"progress_pct"`
	IsBehind       bool    `json:"is_behind"`
	WeeksRemaining int     `json:"weeks_remaining"`
	// StartedOn ("YYYY-MM-DD") is the caller's own start date for this path; due_on of each item counts from it.
	StartedOn *string `json:"started_on,omitempty"`
	// CurrentDay (1-based) is the day the caller is on; day arrival is progress-based, see day.go. PausedSince
	// ("YYYY-MM-DD") is set while that day is waiting on open items, DaysBehind counts calendar days elapsed
	// since started_on beyond it, PauseSummary is the history of waits. All unset for a path the caller doesn't track.
	CurrentDay   *int          `json:"current_day,omitempty"`
	PausedSince  *string       `json:"paused_since"`
	DaysBehind   int           `json:"days_behind"`
	PauseSummary *PauseSummary `json:"pause_summary,omitempty"`
	// RemindTime ("HH:MM", the caller's local time) is their opt-in daily reminder for this path.
	RemindTime *string `json:"remind_time,omitempty"`
}

// GroupMeta describes one grouping level of a roadmap, keyed in Path.GroupMeta by the group path joined with "/".
type GroupMeta struct {
	Description    *string `json:"description,omitempty"`
	EstimatedWeeks *int    `json:"estimated_weeks,omitempty"` // phases (level 1)
	EstimatedHours *int    `json:"estimated_hours,omitempty"` // milestones (level 2)
	Icon           *string `json:"icon,omitempty"`            // allow-listed icon name
}

// Generated reports whether the path was built from a goal (by the AI or from a template), as opposed to hand-made.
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

// GenerateRequest is the body for POST /api/paths/generate.
type GenerateRequest struct {
	Title           string   `json:"title"`
	GoalDescription string   `json:"goal_description"`
	TargetRole      string   `json:"target_role"`
	SkillLevel      string   `json:"skill_level"`
	TimeframeWeeks  int      `json:"timeframe_weeks"`
	FocusAreas      []string `json:"focus_areas"`
}

// UserPathSummary is one row in the current user's path tab bar — a Path
// plus the role that put it there and how many of its items the user has
// marked done, for a per-path progress indicator.
type UserPathSummary struct {
	Path
	Role string `json:"role"` // "owner" | "subscriber"
}

// PathPreview is the minimal metadata shown on the share/join page before a
// user decides to subscribe — visible to any authenticated user regardless
// of ownership, unlike GetPathItems which enforces real access.
type PathPreview struct {
	Path
	IsSubscribed bool `json:"is_subscribed"`
}

// UpdatePathRequest is the body for PATCH /api/paths/:id. Nil fields are
// left unchanged. Status (active | archived) and IsPublic apply to roadmaps only.
type UpdatePathRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
	IsPublic    *bool   `json:"is_public,omitempty"`
	// Icon sets the path's icon ("" clears it). GroupIcons maps a group key (see GroupMeta) to an icon name
	// ("" clears); groups not listed keep theirs.
	Icon       *string           `json:"icon,omitempty"`
	GroupIcons map[string]string `json:"group_icons,omitempty"`
	// DurationDays sets the duration in days (0 clears it).
	DurationDays *int `json:"duration_days,omitempty"`
	// TargetRole and SkillLevel describe who the path is for ("" clears).
	TargetRole *string `json:"target_role,omitempty"`
	SkillLevel *string `json:"skill_level,omitempty"`
}

// PathItem is one problem within a path, joined with the requesting user's
// cross-path progress for its topic_tag.
type PathItem struct {
	ID              string          `json:"id"`
	PathID          string          `json:"path_id"`
	Title           string          `json:"title"`
	TopicTag        string          `json:"topic_tag"`
	Category        *string         `json:"category,omitempty"`
	Difficulty      *string         `json:"difficulty,omitempty"`
	ExternalURL     *string         `json:"external_url,omitempty"`
	OrderIndex      int             `json:"order_index"`
	Metadata        json.RawMessage `json:"metadata,omitempty"` // free-form per-item JSON (e.g. {"day": 3}); only ListItemsWithProgress fills it
	Status          string          `json:"status"`             // "todo" | "done" | "revisit"
	SolvedAt        *time.Time      `json:"solved_at,omitempty"`
	RevisionAt      *time.Time      `json:"revision_at,omitempty"`
	ReviewCount     int             `json:"review_count"`     // revisions done since last freshly marked done (= len(Reviews))
	Reviews         []time.Time     `json:"reviews"`          // date of each revision done, oldest first; only ListItemsWithProgress and the progress endpoints fill it
	Notes           json.RawMessage `json:"notes"`            // opaque TipTap JSON, same shape as wiki_pages.content
	IsStarred       bool            `json:"is_starred"`       // per-user bookmark, independent of status
	NoRevision      bool            `json:"no_revision"`      // the user opted this solved problem out of revising: it never comes due
	SolvedElsewhere bool            `json:"solved_elsewhere"` // done on another sheet the user tracks but not confirmed here: shown unticked until they mark it done here
	CreatedAt       time.Time       `json:"created_at"`

	// Roadmap items (zero on a plain path). GroupPath is [] / [phase] / [phase, milestone]. ResourceTitle and
	// ResourceSlug are resolved from the catalog at read time, never persisted.
	GroupPath        []string `json:"group_path"`
	Description      *string  `json:"description,omitempty"`
	ItemType         *string  `json:"item_type,omitempty"`
	ResourceType     *string  `json:"resource_type,omitempty"`
	ResourceID       *string  `json:"resource_id,omitempty"`
	ResourceTitle    *string  `json:"resource_title,omitempty"`
	ResourceSlug     *string  `json:"resource_slug,omitempty"`
	EstimatedMinutes *int     `json:"estimated_minutes,omitempty"`

	// Schedule (user-authored lists): the item falls DayOffset days after the path's start date. DueOn
	// ("YYYY-MM-DD") is that date for the requesting user, nil when either is unset.
	DayOffset *int    `json:"day_offset,omitempty"`
	CueText   *string `json:"cue_text,omitempty"`
	DueOn     *string `json:"due_on,omitempty"`
}

// CreatePathRequest is the body for POST /api/paths.
type CreatePathRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Category    *string `json:"category,omitempty"`
	Icon        *string `json:"icon,omitempty"`
	// DurationDays is optional; 0 or absent means open ended.
	DurationDays *int `json:"duration_days,omitempty"`
	// ForceNew creates the path even when one the caller owns has a near-identical title (see CreatePathUnique).
	ForceNew bool `json:"force_new,omitempty"`
}

// CombinePathsRequest is the body for POST /api/paths/combine. The new
// path's items are the union of every listed path's items, deduped by
// topic_tag (first occurrence, in PathIDs order, wins), minus anything in
// ExcludeTopicTags. A single path ID is allowed — that clones one path
// with specific problems left out.
type CombinePathsRequest struct {
	Name             string   `json:"name"`
	PathIDs          []string `json:"path_ids"`
	ExcludeTopicTags []string `json:"exclude_topic_tags,omitempty"`
}

// AddItemRequest is the body for POST /api/paths/:id/items.
type AddItemRequest struct {
	Title            string  `json:"title"`
	Category         *string `json:"category,omitempty"`
	Difficulty       *string `json:"difficulty,omitempty"`
	ExternalURL      *string `json:"external_url,omitempty"`
	DayOffset        *int    `json:"day_offset,omitempty"`
	CueText          *string `json:"cue_text,omitempty"`
	EstimatedMinutes *int    `json:"estimated_minutes,omitempty"`
	Skill            *string `json:"skill,omitempty"` // free text stored in metadata.skill; any language, never an enum
	Description      *string `json:"description,omitempty"`
	ItemType         *string `json:"item_type,omitempty"`
	// GroupPath is [], [phase] or [phase, milestone]; nil puts the item outside any group.
	GroupPath *[]string `json:"group_path,omitempty"`
}

// MaxBatchItems caps how many items one bulk add, update or delete touches.
const MaxBatchItems = 100

// ItemUpdate is one entry of a bulk item update: the item and the fields to change.
type ItemUpdate struct {
	ItemID string `json:"item_id"`
	UpdateItemRequest
}

// UpdateItemRequest is the body for PATCH /api/paths/:id/items/:itemId.
// Nil fields are left unchanged. DayOffset, CueText and EstimatedMinutes are Patches: an absent key
// leaves the column alone, an explicit null clears it (ExternalURL and CueText "" clear too).
type UpdateItemRequest struct {
	Title            *string       `json:"title,omitempty"`
	Category         *string       `json:"category,omitempty"`
	Difficulty       *string       `json:"difficulty,omitempty"`
	ExternalURL      Patch[string] `json:"external_url"`
	Description      *string       `json:"description,omitempty"` // roadmap items only
	DayOffset        Patch[int]    `json:"day_offset"`
	CueText          Patch[string] `json:"cue_text"`
	EstimatedMinutes Patch[int]    `json:"estimated_minutes"`
	ItemType         *string       `json:"item_type,omitempty"`
	// GroupPath is [], [phase] or [phase, milestone]; nil leaves the item's group alone.
	GroupPath *[]string `json:"group_path,omitempty"`
}

// SetStartRequest is the body for PATCH /api/paths/:id/start.
type SetStartRequest struct {
	StartedOn string `json:"started_on"` // YYYY-MM-DD
}

// ProgressPatchRequest is the body for PATCH /api/progress/{topic_tag}; every
// field is optional. PathID picks the growth scheme when Status is "done".
type ProgressPatchRequest struct {
	Status     *string          `json:"status"`
	PathID     string           `json:"path_id"`
	RevisionAt *time.Time       `json:"revision_at"`
	Notes      *json.RawMessage `json:"notes"`
	Starred    *bool            `json:"starred"`
	NoRevision *bool            `json:"no_revision"` // true = no revision needed; false resumes the schedule (needs path_id)
}

// RecordReviewRequest is the body for POST /api/progress/{topic_tag}/reviews —
// "I revised this". PathID selects whose revision schedule applies;
// ReviewedAt defaults to now and may be a past date.
type RecordReviewRequest struct {
	PathID     string     `json:"path_id"`
	ReviewedAt *time.Time `json:"reviewed_at"`
}

// ReviewDateRequest is the body for PATCH /api/progress/{topic_tag}/reviews/{review_no}.
type ReviewDateRequest struct {
	PathID     string    `json:"path_id"`
	ReviewedAt time.Time `json:"reviewed_at"`
}

// The change types of POST /api/progress/bulk; each is applied exactly like its single-change endpoint.
const (
	OpStatus      = "status"       // Status: todo | done | revisit
	OpStarred     = "starred"      // Starred
	OpNoRevision  = "no_revision"  // NoRevision: true = no revision needed, false resumes the schedule
	OpRevisionAt  = "revision_at"  // RevisionAt: move the next due date
	OpSolvedAt    = "solved_at"    // SolvedAt: change the day the problem was solved
	OpReviewAdd   = "review_add"   // ReviewedAt (optional, default now): one more revision done
	OpReviewDate  = "review_date"  // ReviewNo + ReviewedAt: change the date of revision ReviewNo
	OpReviewUndo  = "review_undo"  // remove the latest revision
	OpReviewReset = "review_reset" // remove every revision
)

// ProgressOp is one change to one problem's progress; only the fields its Type names are read.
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

// ProgressUpdate is an ordered list of changes to one problem.
type ProgressUpdate struct {
	TopicTag string       `json:"topic_tag"`
	Ops      []ProgressOp `json:"ops"`
}

// BulkProgressRequest is the body for POST /api/progress/bulk: many changes to many problems, applied in
// order in one transaction (all or nothing). PathID selects the revision schedule.
type BulkProgressRequest struct {
	PathID  string           `json:"path_id"`
	Updates []ProgressUpdate `json:"updates"`
	// GuestID is the caller's old anonymous community-stats id when this request imports their guest progress;
	// the server drops that id's learner row so they are not counted twice.
	GuestID string `json:"guest_id,omitempty"`
}

// ResetProgressResponse says how many of the sheet's problems are also on another sheet and stay solved there.
type ResetProgressResponse struct {
	KeptShared int `json:"kept_shared"`
}

// BulkProgressResponse carries the resulting progress of every problem the request touched.
type BulkProgressResponse struct {
	Items []PathItem `json:"items"`
}

// UserPathSettings is the current user's revision schedule for one path:
// the days to wait after the solve (then after each revision) before the next
// revision — for example [1, 3, 5, 7].
type UserPathSettings struct {
	RevisionIntervals []int `json:"revision_intervals"`
}

// UpdatePathSettingsRequest is the body for PUT /api/paths/settings.
type UpdatePathSettingsRequest struct {
	PathID            string `json:"path_id"`
	RevisionIntervals []int  `json:"revision_intervals"`
}

// PathItemsResponse is the payload for GET /api/paths/:slug/items.
type PathItemsResponse struct {
	Path              Path       `json:"path"`
	Items             []PathItem `json:"items"`
	RevisionIntervals []int      `json:"revision_intervals"` // the caller's revision schedule for this path
}

// Values of UserPathPreferences.View and .GroupBy; mirror the user_path_preferences CHECK constraints.
var (
	validPathViews  = map[string]bool{"list": true, "table": true}
	validIndexViews = map[string]bool{"cards": true, "sheet": true}
	// "none", "topic", "difficulty", or "meta:<key>" to group by a path-item metadata key.
	validPathGroupBy = regexp.MustCompile(`^(none|topic|difficulty|meta:[a-z][a-z0-9_]{0,31})$`)
)

// UserPathPreferences is how the user likes to see paths, kept on the account so it follows them across
// browsers. A nil field means they never chose; the app's default applies.
type UserPathPreferences struct {
	View    *string `json:"view"`     // "list" | "table"
	GroupBy *string `json:"group_by"` // "none" | "topic" | "difficulty" | "meta:<key>"
	// IndexView is the layout of the /paths index.
	IndexView *string `json:"index_view"` // "cards" | "sheet"
	// ShowBuddies puts buddies' progress on the path page rows.
	ShowBuddies *bool `json:"show_buddies"`
	// DismissedNotices are the path-page notices (PathNotices) the user closed.
	DismissedNotices []string `json:"dismissed_notices"`
}

// PathNotices are the closable notices on path pages; DismissNotice must name one.
var PathNotices = map[string]bool{"preview": true, "how-to-learn": true}

// UpdatePathPreferencesRequest is the body for PUT /api/paths/preferences; only the fields sent change.
type UpdatePathPreferencesRequest struct {
	View        *string `json:"view"`
	GroupBy     *string `json:"group_by"`
	IndexView   *string `json:"index_view"`
	ShowBuddies *bool   `json:"show_buddies"`
	// DismissNotice adds one notice to the closed ones.
	DismissNotice *string `json:"dismiss_notice"`
}

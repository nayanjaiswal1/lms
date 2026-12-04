package workspace

import (
	"errors"
	"time"
)

const (
	EventCreate   = "create"
	EventStatus   = "status"
	EventField    = "field"
	EventAssign   = "assign"
	EventUnassign = "unassign"
	EventLink     = "link"
	EventUnlink   = "unlink"
	EventParent   = "parent"
	EventSeverity = "severity"
	EventDoc      = "doc"
	EventReview   = "review"
	EventSprint   = "sprint"
	EventRelease  = "release"
	EventArchive  = "archive"

	SourceUser   = "user"
	SourceGitlab = "gitlab"
	SourceSystem = "system"
)

var (
	ItemPriorities = []string{"low", "medium", "high", "urgent"}
	BugSeverities  = []string{"S1", "S2", "S3", "S4"}

	SeverityNone = "none"
)

const (
	ItemTitleMaxLen       = 300
	ItemDescriptionMaxLen = 50000
	ReasonMaxLen          = 2000
	SimilarQueryMaxLen    = 200
	SimilarLimit          = 5

	SimilarityThreshold = 0.4
)

var (
	ErrStaleVersion         = errors.New("this item was changed by someone else — reload to see the latest version")
	ErrIllegalHierarchy     = errors.New("that parent/child type combination is not allowed")
	ErrIllegalTransition    = errors.New("that status change is not allowed from the current status")
	ErrBlockedByOpen        = errors.New("an open blocking item must be finished first")
	ErrWipLimit             = errors.New("WIP limit reached — finish or hand off an in-progress item first")
	ErrLinkCycle            = errors.New("that blocks link would create a cycle")
	ErrSoD                  = errors.New("separation of duties: you can't review, approve or test your own work")
	ErrBriefNotAgreed       = errors.New("the project brief isn't agreed yet — items can't move past todo")
	ErrDocNotApproved       = errors.New("the feature spec isn't approved yet")
	ErrOnboardingIncomplete = errors.New("finish the required onboarding steps before taking work")
	ErrNotDeletable         = errors.New("only todo items with no history can be deleted — archive it instead")
	ErrReasonRequired       = errors.New("a reason is required for this change")
	ErrTrackLeaderless      = errors.New("this track has no lead — a manager must assign one before new assignments")
)

type WorkItem struct {
	ID        string  `json:"id"`
	ProjectID string  `json:"project_id"`
	Key       string  `json:"key"`
	KeyNum    int     `json:"key_num"`
	Type      string  `json:"type"`
	ParentID  *string `json:"parent_id"`
	EpicID    *string `json:"epic_id"`
	FeatureID *string `json:"feature_id"`
	TrackID   *string `json:"track_id"`

	ReleaseID          *string    `json:"release_id"`
	SprintID           *string    `json:"sprint_id"`
	Title              string     `json:"title"`
	Description        *string    `json:"description"`
	Status             string     `json:"status"`
	Priority           string     `json:"priority"`
	Severity           *string    `json:"severity"`
	IsRegression       bool       `json:"is_regression"`
	EstimateMinutes    *int       `json:"estimate_minutes"`
	DocWikiPageID      *string    `json:"doc_wiki_page_id"`
	DocStatus          *string    `json:"doc_status"`
	ApprovedDocVersion *int       `json:"approved_doc_version"`
	SpecChangedAt      *time.Time `json:"spec_changed_at"`
	BlockedReason      *string    `json:"blocked_reason"`
	ReopenCount        int        `json:"reopen_count"`
	Version            int        `json:"version"`
	DueAt              *time.Time `json:"due_at"`
	CreatedBy          *string    `json:"created_by"`
	ArchivedAt         *time.Time `json:"archived_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Assignees []Assignee `json:"assignees"`
}

type Assignee struct {
	UserID     string    `json:"user_id"`
	Name       string    `json:"name"`
	Role       string    `json:"role"`
	AssignedBy *string   `json:"assigned_by"`
	AssignedAt time.Time `json:"assigned_at"`
}

type ItemRef struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type ItemLink struct {
	Kind      string    `json:"kind"`
	Direction string    `json:"direction"`
	Other     ItemRef   `json:"other"`
	CreatedBy *string   `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type ItemEvent struct {
	ID        int64     `json:"id"`
	ItemID    string    `json:"item_id"`
	ActorID   *string   `json:"actor_id"`
	ActorName string    `json:"actor_name"`
	Source    string    `json:"source"`
	Kind      string    `json:"kind"`
	Field     *string   `json:"field"`
	FromValue *string   `json:"from_value"`
	ToValue   *string   `json:"to_value"`
	Reason    *string   `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type ItemDetail struct {
	WorkItem
	Parent           *ItemRef   `json:"parent"`
	Children         []ItemRef  `json:"children"`
	Links            []ItemLink `json:"links"`
	LegalTransitions []string   `json:"legal_transitions"`

	LockedTransitions map[string]string `json:"locked_transitions"`
	CanEdit           bool              `json:"can_edit"`
	CanDelete         bool              `json:"can_delete"`
}

type SimilarItem struct {
	ID         string  `json:"id"`
	Key        string  `json:"key"`
	Title      string  `json:"title"`
	Type       string  `json:"type"`
	Status     string  `json:"status"`
	Similarity float64 `json:"similarity"`
}

type ItemFilter struct {
	Type       string
	Status     string
	TrackID    string
	AssigneeID string
	ParentID   string
	FeatureID  string
	EpicID     string
	ReleaseID  string
	SprintID   string

	Severity        string
	Q               string
	IncludeArchived bool
	Cursor          string
	Limit           int
}

type CreateWorkItemRequest struct {
	Type            string     `json:"type"`
	ParentID        *string    `json:"parent_id"`
	TrackID         *string    `json:"track_id"`
	Title           string     `json:"title"`
	Description     *string    `json:"description"`
	Priority        string     `json:"priority"`
	Severity        *string    `json:"severity"`
	EstimateMinutes *int       `json:"estimate_minutes"`
	DueAt           *time.Time `json:"due_at"`
}

type CreateWorkItemResult struct {
	Item    WorkItem      `json:"item"`
	Similar []SimilarItem `json:"similar"`
}

type UpdateWorkItemRequest struct {
	Version         int        `json:"version"`
	Title           *string    `json:"title"`
	Description     *string    `json:"description"`
	Priority        *string    `json:"priority"`
	Severity        *string    `json:"severity"`
	IsRegression    *bool      `json:"is_regression"`
	EstimateMinutes *int       `json:"estimate_minutes"`
	ClearEstimate   bool       `json:"clear_estimate"`
	DueAt           *time.Time `json:"due_at"`
	ClearDueAt      bool       `json:"clear_due_at"`
	TrackID         *string    `json:"track_id"`
	ClearTrack      bool       `json:"clear_track"`
}

type MoveWorkItemRequest struct {
	Version  int     `json:"version"`
	ParentID *string `json:"parent_id"`
}

type TransitionRequest struct {
	Version       int     `json:"version"`
	To            string  `json:"to"`
	Reason        *string `json:"reason"`
	BlockerItemID *string `json:"blocker_item_id"`
}

type AssigneeInput struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

type SetAssigneesRequest struct {
	Assignees []AssigneeInput `json:"assignees"`
}

type CreateLinkRequest struct {
	ToItemID string `json:"to_item_id"`
	Kind     string `json:"kind"`
}

type ConflictError struct {
	Current *WorkItem
}

func (e *ConflictError) Error() string { return ErrStaleVersion.Error() }
func (e *ConflictError) Unwrap() error { return ErrStaleVersion }

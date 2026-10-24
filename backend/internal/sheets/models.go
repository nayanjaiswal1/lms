package sheets

import (
	"encoding/json"
	"time"
)

// Sheet is a curated problem list — either system-seeded (Striver's A2Z,
// NeetCode 150, Blind 75, Grind 169) or created by a user.
type Sheet struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	Description    *string   `json:"description,omitempty"`
	Category       *string   `json:"category,omitempty"`
	IsSystem       bool      `json:"is_system"`
	CreatedBy      *string   `json:"created_by,omitempty"`
	SourceSheetIDs []string  `json:"source_sheet_ids,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	// ItemCount and Topics are only populated by the listing queries
	// (ListPublicSheets, ListUserSheets) — zero-value elsewhere.
	ItemCount int      `json:"item_count"`
	Topics    []string `json:"topics,omitempty"`
}

// UserSheetSummary is one row in the current user's sheet tab bar — a Sheet
// plus the role that put it there and how many of its items the user has
// marked done, for a per-sheet progress indicator.
type UserSheetSummary struct {
	Sheet
	Role        string `json:"role"` // "owner" | "subscriber"
	SolvedCount int    `json:"solved_count"`
}

// SheetPreview is the minimal metadata shown on the share/join page before a
// user decides to subscribe — visible to any authenticated user regardless
// of ownership, unlike GetSheetItems which enforces real access.
type SheetPreview struct {
	Sheet
	IsSubscribed bool `json:"is_subscribed"`
}

// UpdateSheetRequest is the body for PATCH /api/sheets/:id. Nil fields are
// left unchanged.
type UpdateSheetRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// SheetItem is one problem within a sheet, joined with the requesting user's
// cross-sheet progress for its topic_tag.
type SheetItem struct {
	ID          string          `json:"id"`
	SheetID     string          `json:"sheet_id"`
	Title       string          `json:"title"`
	TopicTag    string          `json:"topic_tag"`
	Category    *string         `json:"category,omitempty"`
	Difficulty  *string         `json:"difficulty,omitempty"`
	ExternalURL *string         `json:"external_url,omitempty"`
	OrderIndex  int             `json:"order_index"`
	Metadata    json.RawMessage `json:"metadata,omitempty"` // free-form per-item JSON (e.g. {"day": 3}); only ListItemsWithProgress fills it
	Status      string          `json:"status"`             // "todo" | "done" | "revisit"
	SolvedAt    *time.Time      `json:"solved_at,omitempty"`
	RevisionAt  *time.Time      `json:"revision_at,omitempty"`
	ReviewCount int             `json:"review_count"` // revisions done since last freshly marked done (= len(Reviews))
	Reviews     []time.Time     `json:"reviews"`      // date of each revision done, oldest first; only ListItemsWithProgress and the progress endpoints fill it
	Notes       json.RawMessage `json:"notes"`        // opaque TipTap JSON, same shape as wiki_pages.content
	IsStarred   bool            `json:"is_starred"`   // per-user bookmark, independent of status
	NoRevision  bool            `json:"no_revision"`  // the user opted this solved problem out of revising: it never comes due
	CreatedAt   time.Time       `json:"created_at"`
}

// CreateSheetRequest is the body for POST /api/sheets.
type CreateSheetRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Category    *string `json:"category,omitempty"`
}

// CombineSheetsRequest is the body for POST /api/sheets/combine. The new
// sheet's items are the union of every listed sheet's items, deduped by
// topic_tag (first occurrence, in SheetIDs order, wins), minus anything in
// ExcludeTopicTags. A single sheet ID is allowed — that clones one sheet
// with specific problems left out.
type CombineSheetsRequest struct {
	Name             string   `json:"name"`
	SheetIDs         []string `json:"sheet_ids"`
	ExcludeTopicTags []string `json:"exclude_topic_tags,omitempty"`
}

// AddItemRequest is the body for POST /api/sheets/:id/items.
type AddItemRequest struct {
	Title       string  `json:"title"`
	Category    *string `json:"category,omitempty"`
	Difficulty  *string `json:"difficulty,omitempty"`
	ExternalURL *string `json:"external_url,omitempty"`
}

// UpdateItemRequest is the body for PATCH /api/sheets/:id/items/:itemId.
// Nil fields are left unchanged.
type UpdateItemRequest struct {
	Title       *string `json:"title,omitempty"`
	Category    *string `json:"category,omitempty"`
	Difficulty  *string `json:"difficulty,omitempty"`
	ExternalURL *string `json:"external_url,omitempty"`
}

// ProgressPatchRequest is the body for PATCH /api/progress/{topic_tag}; every
// field is optional. SheetID picks the growth scheme when Status is "done".
type ProgressPatchRequest struct {
	Status     *string          `json:"status"`
	SheetID    string           `json:"sheet_id"`
	RevisionAt *time.Time       `json:"revision_at"`
	Notes      *json.RawMessage `json:"notes"`
	Starred    *bool            `json:"starred"`
	NoRevision *bool            `json:"no_revision"` // true = no revision needed; false resumes the schedule (needs sheet_id)
}

// RecordReviewRequest is the body for POST /api/progress/{topic_tag}/reviews —
// "I revised this". SheetID selects whose revision schedule applies;
// ReviewedAt defaults to now and may be a past date.
type RecordReviewRequest struct {
	SheetID    string     `json:"sheet_id"`
	ReviewedAt *time.Time `json:"reviewed_at"`
}

// ReviewDateRequest is the body for PATCH /api/progress/{topic_tag}/reviews/{review_no}.
type ReviewDateRequest struct {
	SheetID    string    `json:"sheet_id"`
	ReviewedAt time.Time `json:"reviewed_at"`
}

// The change types of POST /api/progress/bulk; each is applied exactly like its single-change endpoint.
const (
	OpStatus      = "status"       // Status: todo | done | revisit
	OpStarred     = "starred"      // Starred
	OpNoRevision  = "no_revision"  // NoRevision: true = no revision needed, false resumes the schedule
	OpRevisionAt  = "revision_at"  // RevisionAt: move the next due date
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
	ReviewNo   int        `json:"review_no,omitempty"`
}

// ProgressUpdate is an ordered list of changes to one problem.
type ProgressUpdate struct {
	TopicTag string       `json:"topic_tag"`
	Ops      []ProgressOp `json:"ops"`
}

// BulkProgressRequest is the body for POST /api/progress/bulk: many changes to many problems, applied in
// order in one transaction (all or nothing). SheetID selects the revision schedule.
type BulkProgressRequest struct {
	SheetID string           `json:"sheet_id"`
	Updates []ProgressUpdate `json:"updates"`
}

// BulkProgressResponse carries the resulting progress of every problem the request touched.
type BulkProgressResponse struct {
	Items []SheetItem `json:"items"`
}

// UserSheetSettings is the current user's revision schedule for one sheet:
// the days to wait after the solve (then after each revision) before the next
// revision — for example [1, 3, 5, 7].
type UserSheetSettings struct {
	RevisionIntervals []int `json:"revision_intervals"`
}

// UpdateSheetSettingsRequest is the body for PUT /api/sheets/settings.
type UpdateSheetSettingsRequest struct {
	SheetID           string `json:"sheet_id"`
	RevisionIntervals []int  `json:"revision_intervals"`
}

// SheetItemsResponse is the payload for GET /api/sheets/:slug/items.
type SheetItemsResponse struct {
	Sheet             Sheet       `json:"sheet"`
	Items             []SheetItem `json:"items"`
	RevisionIntervals []int       `json:"revision_intervals"` // the caller's revision schedule for this sheet
}

// Values of UserSheetPreferences.View and .GroupBy; mirror the user_sheet_preferences CHECK constraints.
var (
	validSheetViews    = map[string]bool{"list": true, "table": true}
	validSheetGroupBys = map[string]bool{"none": true, "topic": true, "difficulty": true}
)

// UserSheetPreferences is how the user likes to see sheets, kept on the account so it follows them across
// browsers. A nil field means they never chose; the app's default applies.
type UserSheetPreferences struct {
	View    *string `json:"view"`     // "list" | "table"
	GroupBy *string `json:"group_by"` // "none" | "topic" | "difficulty"
}

// UpdateSheetPreferencesRequest is the body for PUT /api/sheets/preferences; only the fields sent change.
type UpdateSheetPreferencesRequest struct {
	View    *string `json:"view"`
	GroupBy *string `json:"group_by"`
}

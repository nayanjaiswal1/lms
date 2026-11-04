package journal

import "time"

// Entry is one day's logged learning under a free-typed category ->
// subcategory path (e.g. Backend / Redis).
type Entry struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	EntryDate   string `json:"entry_date"` // "2006-01-02"
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	// PathID links the entry to a learning path it logs study for; nil for a plain journal entry.
	PathID    *string   `json:"path_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// Source distinguishes a real journal row ("journal") from a completed
	// What Now? task projected onto the day it was finished ("task") — see
	// Handler.ListEntries. Always "journal" for anything read via the repo.
	Source string `json:"source"`
	// SourceTaskID is the originating whatnow_tasks.id when Source == "task",
	// empty otherwise.
	SourceTaskID string `json:"source_task_id,omitempty"`
}

// CreateEntryRequest is the body for POST /api/journal. EntryDate nil/empty
// defaults to today.
type CreateEntryRequest struct {
	EntryDate   *string `json:"entry_date,omitempty"`
	Category    string  `json:"category"`
	Subcategory string  `json:"subcategory"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	// PathID must be a path the caller tracks; omitted for a plain entry.
	PathID *string `json:"path_id,omitempty"`
}

// UpdateEntryRequest is the body for PATCH /api/journal/:id. Nil fields are
// left unchanged.
type UpdateEntryRequest struct {
	EntryDate   *string `json:"entry_date,omitempty"`
	Category    *string `json:"category,omitempty"`
	Subcategory *string `json:"subcategory,omitempty"`
	Title       *string `json:"title,omitempty"`
	Content     *string `json:"content,omitempty"`
}

// ListEntriesFilter narrows GET /api/journal / list_journal_entries.
type ListEntriesFilter struct {
	Category    string // exact match, "" = all
	Subcategory string // exact match, "" = all; only meaningful alongside Category
	Search      string // ILIKE over title+content, "" = no filter
	// Limit caps the returned rows; zero means DefaultListLimit.
	Limit int
}

// DefaultListLimit and MaxListLimit bound Repo.ListEntries — a daily journal
// kept for years has no natural ceiling, and this is a most-recent-first
// feed with no page UI, so a fixed cap is enough (not offset pagination).
// MaxContentLength bounds an entry body, in bytes.
const MaxContentLength = 20000

const DefaultListLimit = 365
const MaxListLimit = 1000

// MaxCategoryLength (category and subcategory) and MaxTitleLength are the
// entry field limits CreateEntry/UpdateEntry enforce and AI-filled fields
// clamp to.
const (
	MaxCategoryLength = 60
	MaxTitleLength    = 200
)

// CategoryNode is one entry in the caller's category -> subcategories tree,
// backing GET /api/journal/categories and the frontend's nested filter chips.
type CategoryNode struct {
	Category      string   `json:"category"`
	Subcategories []string `json:"subcategories"`
}

// CreateEntryResponse wraps a newly created entry with any similarly-titled
// entries already in the journal (see Repo.FindSimilarEntries), so the
// caller can surface "you've learned something like this before" without a
// second round trip.
type CreateEntryResponse struct {
	Entry          Entry   `json:"entry"`
	SimilarEntries []Entry `json:"similar_entries"`
}

// MergeEntriesRequest is the body for POST /api/journal/{id}/merge — {id} is
// the entry kept (and appended to), OtherID is the entry removed.
type MergeEntriesRequest struct {
	OtherID string `json:"other_id"`
}

// MergeEntriesResponse returns both the kept (updated) entry and the full
// removed entry, so the caller can hold the removed row for a Ctrl+Z undo
// without a second round trip.
type MergeEntriesResponse struct {
	Entry   Entry `json:"entry"`
	Removed Entry `json:"removed"`
}

// StructureRequest is the body for POST /api/journal/structure — raw text
// the caller pasted, not yet a journal entry.
type StructureRequest struct {
	Text string `json:"text"`
}

// StructureResponse is the AI's suggested category/subcategory/title, plus
// a cleaned-up/restructured rewrite of the pasted text, for
// StructureRequest.Text — a suggestion only, nothing is saved. The caller
// reviews/edits it and creates the entry via the normal POST /api/journal.
type StructureResponse struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

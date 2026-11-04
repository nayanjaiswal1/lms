package entries

import "time"

// Entry kinds: a journal entry is a titled, categorised log of learning (many
// per day); a diary entry is one free-form page per day.
const (
	TypeJournal = "journal"
	TypeDiary   = "diary"
)

// Entry is one row of the generic entries store. A journal entry carries a
// free-typed category -> subcategory path (e.g. Backend / Redis) and a title;
// a diary entry only has the day's prose plus its AI analysis.
type Entry struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	EntryType   string `json:"entry_type"`
	EntryDate   string `json:"entry_date"` // "2006-01-02"
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	// PathID links the entry to a learning path it logs study for; nil for a plain entry.
	PathID *string `json:"path_id"`
	// Highlights and AnalyzedAt are the diary AI analysis; empty/nil for journal entries.
	Highlights []Highlight `json:"highlights"`
	AnalyzedAt *time.Time  `json:"analyzed_at"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
	// AnalyzedHash is the sha256(content) as of the last completed analysis
	// pass — internal bookkeeping only, never serialized to the API.
	AnalyzedHash string `json:"-"`
	// Source distinguishes a real entry row ("entry") from a completed
	// What Now? task projected onto the day it was finished ("task") — see
	// Handler.ListEntries. Always "entry" for anything read via the repo.
	Source string `json:"source"`
	// SourceTaskID is the originating tasks.id when Source == "task",
	// empty otherwise.
	SourceTaskID string `json:"source_task_id,omitempty"`
}

// CreateEntryRequest is the body for POST /api/entries. EntryDate nil/empty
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

// UpdateEntryRequest is the body for PATCH /api/entries/:id. Nil fields are
// left unchanged.
type UpdateEntryRequest struct {
	EntryDate   *string `json:"entry_date,omitempty"`
	Category    *string `json:"category,omitempty"`
	Subcategory *string `json:"subcategory,omitempty"`
	Title       *string `json:"title,omitempty"`
	Content     *string `json:"content,omitempty"`
}

// ListEntriesFilter narrows GET /api/entries / list_journal_entries.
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
// backing GET /api/entries/categories and the frontend's nested filter chips.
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

// MergeEntriesRequest is the body for POST /api/entries/{id}/merge — {id} is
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

// StructureRequest is the body for POST /api/entries/structure — raw text
// the caller pasted, not yet a journal entry.
type StructureRequest struct {
	Text string `json:"text"`
}

// StructureResponse is the AI's suggested category/subcategory/title, plus
// a cleaned-up/restructured rewrite of the pasted text, for
// StructureRequest.Text — a suggestion only, nothing is saved. The caller
// reviews/edits it and creates the entry via the normal POST /api/entries.
type StructureResponse struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

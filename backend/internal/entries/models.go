package entries

import "time"

const (
	TypeJournal = "journal"
	TypeDiary   = "diary"
)

type Entry struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	EntryType   string `json:"entry_type"`
	EntryDate   string `json:"entry_date"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`

	PathID *string `json:"path_id"`

	Highlights []Highlight `json:"highlights"`
	AnalyzedAt *time.Time  `json:"analyzed_at"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`

	AnalyzedHash string `json:"-"`

	Source string `json:"source"`

	SourceTaskID string `json:"source_task_id,omitempty"`
}

type CreateEntryRequest struct {
	EntryDate   *string `json:"entry_date,omitempty"`
	Category    string  `json:"category"`
	Subcategory string  `json:"subcategory"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`

	PathID *string `json:"path_id,omitempty"`

	AllowDuplicate bool `json:"allow_duplicate,omitempty"`
}

type UpdateEntryRequest struct {
	EntryDate   *string `json:"entry_date,omitempty"`
	Category    *string `json:"category,omitempty"`
	Subcategory *string `json:"subcategory,omitempty"`
	Title       *string `json:"title,omitempty"`
	Content     *string `json:"content,omitempty"`
}

type ListEntriesFilter struct {
	Category    string
	Subcategory string
	Search      string

	Limit int
}

const MaxContentLength = 20000

const DefaultListLimit = 365
const MaxListLimit = 1000

const (
	MaxCategoryLength = 60
	MaxTitleLength    = 200
)

type CategoryNode struct {
	Category      string   `json:"category"`
	Subcategories []string `json:"subcategories"`
}

type CreateEntryResponse struct {
	Entry          Entry   `json:"entry"`
	SimilarEntries []Entry `json:"similar_entries"`
}

type MergeEntriesRequest struct {
	OtherID string `json:"other_id"`
}

type MergeEntriesResponse struct {
	Entry Entry  `json:"entry"`
	Batch string `json:"batch"`
}

type StructureRequest struct {
	Text string `json:"text"`
}

type StructureResponse struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

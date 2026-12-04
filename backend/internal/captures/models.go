package captures

import "time"

type Capture struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	Type           string     `json:"type"`
	StorageKey     *string    `json:"storage_key,omitempty"`
	SourceURL      *string    `json:"source_url,omitempty"`
	Status         string     `json:"status"`
	ExtractedText  *string    `json:"extracted_text,omitempty"`
	Kind           *string    `json:"kind,omitempty"`
	Category       *string    `json:"category,omitempty"`
	Subcategory    *string    `json:"subcategory,omitempty"`
	Title          *string    `json:"title,omitempty"`
	Content        *string    `json:"content,omitempty"`
	JournalEntryID *string    `json:"journal_entry_id,omitempty"`
	SRSCardID      *string    `json:"srs_card_id,omitempty"`
	ErrorMessage   *string    `json:"error_message,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
}

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusReady      = "ready"
	StatusFailed     = "failed"
	StatusPromoted   = "promoted"
	StatusDismissed  = "dismissed"
)

const (
	TypeImage = "image"
	TypePDF   = "pdf"
	TypeLink  = "link"

	TypeHTML = "html"
)

const (
	KindNote     = "note"
	KindQuestion = "question"
)

type ListFilter struct {
	Status string
	Limit  int
}

const DefaultListLimit = 100
const MaxListLimit = 500

type CreateJSONRequest struct {
	URLs []string `json:"urls,omitempty"`
	HTML []string `json:"html,omitempty"`
}

const MaxItemsPerRequest = 20

type StructuredSuggestion struct {
	Kind        string `json:"kind"`
	Category    string `json:"category,omitempty"`
	Subcategory string `json:"subcategory,omitempty"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

type CaptureDetail struct {
	Capture        Capture        `json:"capture"`
	SimilarEntries []SimilarMatch `json:"similar_entries"`
}

type SimilarMatch struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

type PromoteRequest struct {
	Category    *string `json:"category,omitempty"`
	Subcategory *string `json:"subcategory,omitempty"`
	Title       *string `json:"title,omitempty"`
	Content     *string `json:"content,omitempty"`
	MergeIntoID string  `json:"merge_into_id,omitempty"`
}

package highlights

import "time"

type SourceType string

const (
	SourceTypeWikiPage SourceType = "wiki_page"
	SourceTypeLesson   SourceType = "lesson"
	SourceTypeProblem  SourceType = "problem"
)

func validSourceType(s SourceType) bool {
	return s == SourceTypeWikiPage || s == SourceTypeLesson || s == SourceTypeProblem
}

type ListFilter struct {
	SourceType *string
	SourceID   *string
	SavedOnly  bool
}

type Highlight struct {
	ID               string       `json:"id"`
	UserID           string       `json:"user_id"`
	SourceType       SourceType   `json:"source_type"`
	SourceID         string       `json:"source_id"`
	SelectedText     string       `json:"selected_text"`
	TextHash         string       `json:"text_hash"`
	SavedForRevision bool         `json:"saved_for_revision"`
	Note             *string      `json:"note,omitempty"`
	Explanation      *Explanation `json:"explanation,omitempty"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

type Explanation struct {
	ID           string    `json:"id"`
	TextHash     string    `json:"text_hash"`
	SelectedText string    `json:"selected_text"`
	SourceType   string    `json:"source_type"`
	Explanation  string    `json:"explanation"`
	Diagram      *string   `json:"diagram,omitempty"`
	ModelUsed    string    `json:"model_used"`
	ServeCount   int       `json:"serve_count"`
	FromCache    bool      `json:"from_cache"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateRequest struct {
	SourceType      SourceType `json:"source_type"`
	SourceID        string     `json:"source_id"`
	SelectedText    string     `json:"selected_text"`
	SaveForRevision bool       `json:"save_for_revision"`
	Note            *string    `json:"note,omitempty"`
}

type ExplainRequest struct {
	SelectedText string     `json:"selected_text"`
	SourceType   SourceType `json:"source_type"`
	SourceID     string     `json:"source_id"`
}

type ExplainResponse struct {
	HighlightID string       `json:"highlight_id"`
	Explanation *Explanation `json:"explanation"`
}

type ToggleRevisionRequest struct {
	SaveForRevision bool    `json:"save_for_revision"`
	Note            *string `json:"note,omitempty"`
}

type AnalyticsEntry struct {
	TextHash     string    `json:"text_hash"`
	SelectedText string    `json:"selected_text"`
	SourceType   string    `json:"source_type"`
	ServeCount   int       `json:"serve_count"`
	ModelUsed    string    `json:"model_used"`
	CreatedAt    time.Time `json:"created_at"`
}

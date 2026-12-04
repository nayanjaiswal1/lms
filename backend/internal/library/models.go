package library

import "time"

const (
	KindLab   = "lab"
	KindDebug = "debug"
	KindQuiz  = "quiz"
	KindNotes = "notes"
)

var validKinds = map[string]bool{KindLab: true, KindDebug: true, KindQuiz: true, KindNotes: true}

func isLabKind(kind string) bool { return kind == KindLab || kind == KindDebug }

type Item struct {
	Kind        string    `json:"kind"`
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Mode        string    `json:"mode"`
	Platform    bool      `json:"platform"`
	CreatedAt   time.Time `json:"created_at"`
}

const (
	ModeReference = "reference"
	ModeCopy      = "copy"
)

type ItemPage struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

type ListFilter struct {
	Kinds  []string
	Search string
	Cursor string
	Limit  int

	Stack, Category, Difficulty string
}

type AttachReq struct {
	SectionID string

	Position *int
	Kind     string
	ItemID   string

	Title *string

	IsRequired bool
}

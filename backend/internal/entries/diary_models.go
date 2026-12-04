package entries

type HighlightKind string

const (
	HighlightHabit HighlightKind = "habit"

	HighlightTaskDone HighlightKind = "task_done"

	HighlightTaskNew HighlightKind = "task_new"

	HighlightBuyNew HighlightKind = "buy_new"

	HighlightGoal HighlightKind = "goal"

	HighlightLearned HighlightKind = "learned"
)

type Highlight struct {
	Start int           `json:"start"`
	End   int           `json:"end"`
	Text  string        `json:"text"`
	Kind  HighlightKind `json:"kind"`

	RefID string `json:"ref_id,omitempty"`

	Metadata map[string]any `json:"metadata,omitempty"`

	Title string `json:"title,omitempty"`

	Category    string `json:"category,omitempty"`
	Subcategory string `json:"subcategory,omitempty"`

	Cadence string `json:"cadence,omitempty"`
}

type aiAnalysis struct {
	Highlights []Highlight `json:"highlights"`
}

const previewLength = 150

type EntryPreview struct {
	ID        string `json:"id"`
	EntryDate string `json:"entry_date"`
	Preview   string `json:"preview"`
}

type ListEntriesResponse struct {
	Entries    []EntryPreview `json:"entries"`
	NextCursor *string        `json:"next_cursor"`
}

type UpdateContentRequest struct {
	Content string `json:"content"`
}

type AnalyzePreviewRequest struct {
	Content string `json:"content"`
}

type AnalyzePreviewResponse struct {
	Highlights []Highlight `json:"highlights"`
}

type ApplyAnalysisRequest struct {
	Highlights []Highlight `json:"highlights"`
}

type FixEnglishRequest struct {
	Content string `json:"content"`
}

type FixEnglishSegmentKind string

const (
	SegmentSame FixEnglishSegmentKind = "same"
	SegmentDel  FixEnglishSegmentKind = "del"
	SegmentAdd  FixEnglishSegmentKind = "add"
)

type FixEnglishSegment struct {
	Kind FixEnglishSegmentKind `json:"kind"`
	Text string                `json:"text"`
}

type FixEnglishResponse struct {
	Segments []FixEnglishSegment `json:"segments"`
}

type GoalStatus struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Cadence string `json:"cadence"`
	Done    bool   `json:"done"`
	Period  string `json:"period"`
}

type DiaryDayResponse struct {
	Entry
	Goals []GoalStatus `json:"goals"`
}

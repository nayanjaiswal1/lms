package qbank

import "time"

const (
	StatusNotAttempted  = "not_attempted"
	StatusInProgress    = "in_progress"
	StatusNeedsRevision = "needs_revision"
	StatusMastered      = "mastered"

	SourceApp        = "app"
	SourceClaude     = "claude"
	SourceClaudeCode = "claude_code"

	KindMatched = "matched"
	KindCreated = "created"
)

var (
	importances = []string{"low", "medium", "high", "critical"}
	statuses    = []string{StatusNotAttempted, StatusInProgress, StatusNeedsRevision, StatusMastered}
	sources     = []string{SourceApp, SourceClaude, SourceClaudeCode}
)

type Question struct {
	ID            string     `json:"id"`
	Topic         string     `json:"topic"`
	Title         string     `json:"title"`
	Answer        string     `json:"answer"`
	Takeaways     []string   `json:"takeaways"`
	Importance    string     `json:"importance"`
	Status        string     `json:"status"`
	Mastery       int        `json:"mastery"`
	AttemptCount  int        `json:"attempt_count"`
	LastAttemptAt *time.Time `json:"last_attempt_at"`
	Starred       bool       `json:"starred"`
	Notes         string     `json:"notes"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Attempt struct {
	ID        string    `json:"id"`
	Answer    string    `json:"answer"`
	Code      *string   `json:"code"`
	Score     int       `json:"score"`
	Feedback  string    `json:"feedback"`
	Gaps      []string  `json:"gaps"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

type QuestionDetail struct {
	Question
	Attempts []Attempt  `json:"attempts"`
	Related  []Question `json:"related"`
}

type TopicStat struct {
	Topic         string `json:"topic"`
	Total         int    `json:"total"`
	Attempted     int    `json:"attempted"`
	NeedsRevision int    `json:"needs_revision"`
	Mastery       int    `json:"mastery"`
}

type Overview struct {
	Total          int         `json:"total"`
	AddedThisWeek  int         `json:"added_this_week"`
	Attempted      int         `json:"attempted"`
	NeedsRevision  int         `json:"needs_revision"`
	MasteredTopics int         `json:"mastered_topics"`
	Readiness      int         `json:"readiness"`
	Topics         []TopicStat `json:"topics"`
	Priority       []Question  `json:"priority"`
}

type SaveResult struct {
	Question  Question `json:"question"`
	Duplicate bool     `json:"duplicate"`
}

type Analysis struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Company   string    `json:"company"`
	JDText    string    `json:"jd_text,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type LinkedQuestion struct {
	Question
	Kind string `json:"kind"`
}

type Gap struct {
	Topic      string `json:"topic"`
	Coverage   int    `json:"coverage"`
	Missing    int    `json:"missing"`
	Importance string `json:"importance"`
}

type AnalysisDetail struct {
	Analysis
	Readiness int              `json:"readiness"`
	Matched   int              `json:"matched"`
	Created   int              `json:"created"`
	Topics    []TopicStat      `json:"topics"`
	Gaps      []Gap            `json:"gaps"`
	Questions []LinkedQuestion `json:"questions"`
}

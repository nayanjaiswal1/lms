package qbank

import (
	"time"

	"github.com/mindforge/backend/internal/knowledge"
)

const (
	SourceApp        = "app"
	SourceSelf       = "self"
	SourceClaude     = "claude"
	SourceClaudeCode = "claude_code"

	KindMatched = "matched"
	KindCreated = "created"

	StateNew      = "new"
	StateLearning = "learning"
	StateWeak     = "weak"
	StateDue      = "due"
	StateMastered = "mastered"
	StateHidden   = "hidden"
)

var (
	importances = []string{"low", "medium", "high", "critical"}
	sources     = []string{SourceApp, SourceSelf, SourceClaude, SourceClaudeCode}
	states      = []string{StateNew, StateLearning, StateWeak, StateDue, StateMastered, StateHidden}
)

type Question struct {
	ID           string           `json:"id"`
	Concept      string           `json:"concept"`
	Subject      string           `json:"subject"`
	PointKey     string           `json:"point_key"`
	Title        string           `json:"title"`
	Answer       string           `json:"answer"`
	Takeaways    []string         `json:"takeaways"`
	Importance   string           `json:"importance"`
	Status       knowledge.Status `json:"status"`
	Level        int              `json:"level"`
	Mastery      int              `json:"mastery"`
	AttemptCount int              `json:"attempt_count"`
	LastSeenAt   *time.Time       `json:"last_seen_at"`
	DueAt        *time.Time       `json:"due_at"`
	Starred      bool             `json:"starred"`
	Notes        string           `json:"notes"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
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
	Concept   string `json:"concept"`
	Subject   string `json:"subject"`
	Total     int    `json:"total"`
	Attempted int    `json:"attempted"`
	Weak      int    `json:"weak"`
	Due       int    `json:"due"`
	Mastery   int    `json:"mastery"`
}

type Overview struct {
	Total         int         `json:"total"`
	AddedThisWeek int         `json:"added_this_week"`
	Attempted     int         `json:"attempted"`
	Weak          int         `json:"weak"`
	Due           int         `json:"due"`
	Mastered      int         `json:"mastered"`
	Readiness     int         `json:"readiness"`
	Topics        []TopicStat `json:"topics"`
	Priority      []Question  `json:"priority"`
	LatestJD      *Analysis   `json:"latest_jd"`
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
	Concept    string `json:"concept"`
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

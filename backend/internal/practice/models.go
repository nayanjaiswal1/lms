package practice

import (
	"encoding/json"
	"time"
)

type SessionStatus string

const (
	StatusActive    SessionStatus = "active"
	StatusCompleted SessionStatus = "completed"
	StatusAbandoned SessionStatus = "abandoned"

	CategoryTechnical  = "technical"
	CategoryBehavioral = "behavioral"
)

type PracticeSession struct {
	ID            string         `json:"id"`
	UserID        string         `json:"user_id"`
	OrgID         *string        `json:"org_id"`
	Technology    string         `json:"technology"`
	Difficulty    string         `json:"difficulty"`
	Category      string         `json:"category"`
	QuestionCount int            `json:"question_count"`
	Status        SessionStatus  `json:"status"`
	AIModel       *string        `json:"ai_model"`
	CreatedAt     time.Time      `json:"created_at"`
	CompletedAt   *time.Time     `json:"completed_at"`
	Items         []PracticeItem `json:"items,omitempty"`
}

type AIFeedback struct {
	Score             int      `json:"score"`
	MaxScore          int      `json:"max_score"`
	Strengths         []string `json:"strengths"`
	Gaps              []string `json:"gaps"`
	SuggestedAnswer   string   `json:"suggested_answer"`
	FollowUpResources []string `json:"follow_up_resources"`
	// PointsHit / PointsMissed name the key points the answer got right or wrong;
	// they feed the knowledge ledger and cost no extra LLM call.
	PointsHit    []string `json:"points_hit"`
	PointsMissed []string `json:"points_missed"`
	Model        string   `json:"model"`
}

// Question is a generated question and the knowledge point it tests. It is also
// the JSON shape the LLM returns and the one stored in attempt_answers.answer.
type Question struct {
	Text    string `json:"question_text"`
	Concept string `json:"concept,omitempty"`
	Point   string `json:"point,omitempty"`
	Level   int    `json:"level,omitempty"`
}

type PracticeItem struct {
	ID           string          `json:"id"`
	SessionID    string          `json:"session_id"`
	Position     int             `json:"position"`
	QuestionText string          `json:"question_text"`
	UserAnswer   *string         `json:"user_answer"`
	AIFeedback   *AIFeedback     `json:"ai_feedback"`
	AnsweredAt   *time.Time      `json:"answered_at"`
	FeedbackAt   *time.Time      `json:"feedback_at"`
	CreatedAt    time.Time       `json:"created_at"`
	rawFeedback  json.RawMessage `json:"-"`
	tag          Question        // concept/point the question was generated for
}

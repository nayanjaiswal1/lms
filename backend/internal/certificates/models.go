package certificates

import (
	"encoding/json"
	"time"

	"github.com/mindforge/backend/internal/assessment"
)

type Question struct {
	ID     string                    `json:"id"`
	Type   string                    `json:"type"`
	Points float64                   `json:"points"`
	MCQ    *assessment.MCQContent    `json:"mcq,omitempty"`
	Coding *assessment.CodingContent `json:"coding,omitempty"`
}

const (
	QuestionMCQ    = "mcq"
	QuestionCoding = "coding"
)

type FinalTest struct {
	ID                  string     `json:"id"`
	CourseID            string     `json:"course_id"`
	Questions           []Question `json:"questions"`
	TimeLimitMinutes    int        `json:"time_limit_minutes"`
	PassingScorePercent int        `json:"passing_score_percent"`
	MaxAttempts         int        `json:"max_attempts"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type Attempt struct {
	ID           string          `json:"id"`
	UserID       string          `json:"user_id"`
	AssessmentID string          `json:"assessment_id"`
	Answers      json.RawMessage `json:"answers"`
	Score        int             `json:"score"`
	Total        int             `json:"total"`
	Passed       bool            `json:"passed"`
	CompletedAt  time.Time       `json:"completed_at"`
}

const (
	IssueTypeFinalTest = "final_test"
	IssueTypeManual    = "manual"
	IssueTypeThreshold = "threshold"

	IssueTypeProjectCompletion = "project_completion"
)

type Certificate struct {
	ID                  string    `json:"id"`
	UserID              string    `json:"user_id"`
	CourseID            string    `json:"course_id,omitempty"`
	ProjectID           *string   `json:"project_id,omitempty"`
	AssessmentAttemptID *string   `json:"assessment_attempt_id,omitempty"`
	IssuedAt            time.Time `json:"issued_at"`
	CertUUID            string    `json:"cert_uuid"`
	IssueType           string    `json:"issue_type"`
	IssuedBy            *string   `json:"issued_by,omitempty"`

	Note *string `json:"note,omitempty"`
}

type CertificateView struct {
	Certificate
	CourseTitle string `json:"course_title"`
	LearnerName string `json:"learner_name"`

	RevokedAt *time.Time `json:"-"`
}

const (
	StatusValid   = "valid"
	StatusRevoked = "revoked"
)

type PublicCertificate struct {
	CertUUID    string     `json:"cert_uuid"`
	CourseTitle string     `json:"course_title"`
	LearnerName string     `json:"learner_name"`
	IssuedAt    time.Time  `json:"issued_at"`
	IssueType   string     `json:"issue_type"`
	Status      string     `json:"status"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`
}

type RevokeCertificateRequest struct {
	Reason string `json:"reason"`
}

type UpsertFinalTestRequest struct {
	Questions           []Question `json:"questions"`
	TimeLimitMinutes    int        `json:"time_limit_minutes"`
	PassingScorePercent int        `json:"passing_score_percent"`
	MaxAttempts         int        `json:"max_attempts"`
}

type IssueCertificateRequest struct {
	StudentID string `json:"student_id"`
}

type UpsertCertificateRuleRequest struct {
	ThresholdPercent int `json:"threshold_percent"`
}

type SubmitAttemptRequest struct {
	Answers map[string]json.RawMessage `json:"answers"`
}

type SubmitAttemptResponse struct {
	Attempt     Attempt      `json:"attempt"`
	Certificate *Certificate `json:"certificate,omitempty"`
}

type StudentQuestion struct {
	ID     string                    `json:"id"`
	Type   string                    `json:"type"`
	Points float64                   `json:"points"`
	MCQ    *assessment.MCQContent    `json:"mcq,omitempty"`
	Coding *assessment.CodingContent `json:"coding,omitempty"`
}

type StudentFinalTest struct {
	ID                  string            `json:"id"`
	CourseID            string            `json:"course_id"`
	Questions           []StudentQuestion `json:"questions"`
	TimeLimitMinutes    int               `json:"time_limit_minutes"`
	PassingScorePercent int               `json:"passing_score_percent"`
	MaxAttempts         int               `json:"max_attempts"`
	AttemptsUsed        int               `json:"attempts_used"`
	AlreadyPassed       bool              `json:"already_passed"`
	CertUUID            *string           `json:"cert_uuid,omitempty"`
}

package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/rewards"
)

// ─── Student: assigned list ──────────────────────────────────────────────────

// ListMyAssessments returns assessments assigned to the authenticated student
// with their attempt progress.
func (h *Handler) ListMyAssessments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.repo.ListAssignedForUser(r.Context(), claims.OrgID, claims.UserID, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// attemptPayload is the response shape for starting or resuming an attempt.
// SessionToken is returned once here and must be echoed back on every
// mutating call (save answer, run code, record event, submit) — it proves
// this device is the attempt's current active session. Opening the attempt
// again (another tab, another device) rotates it and supersedes this one.
type attemptPayload struct {
	Attempt      Attempt           `json:"attempt"`
	Questions    []StudentQuestion `json:"questions"`
	Proctoring   ProctoringConfig  `json:"proctoring"`
	Meta         attemptMeta       `json:"meta"`
	SessionToken string            `json:"session_token"`
}

type attemptMeta struct {
	Title           string  `json:"title"`
	DurationMinutes int     `json:"duration_minutes"`
	AllowBacktrack  bool    `json:"allow_backtrack"`
	MockMode        bool    `json:"mock_mode"`
	TotalPoints     float64 `json:"total_points"`
	PassPercentage  float64 `json:"pass_percentage"`
}

// StartAttempt creates or resumes the student's attempt and returns the
// sanitized question set plus proctoring policy.
func (h *Handler) StartAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	att, questions, a, err := h.service.StartAttempt(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "assessmentID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	sessionToken := ""
	if att.ActiveSessionToken != nil {
		sessionToken = *att.ActiveSessionToken
	}
	httputil.WriteJSON(w, http.StatusOK, attemptPayload{
		Attempt:    att,
		Questions:  questions,
		Proctoring: a.Proctoring,
		Meta: attemptMeta{
			Title:           a.Title,
			DurationMinutes: a.DurationMinutes,
			AllowBacktrack:  a.AllowBacktrack,
			MockMode:        a.MockMode,
			TotalPoints:     a.TotalPoints,
			PassPercentage:  a.PassPercentage,
		},
		SessionToken: sessionToken,
	})
}

// ResumeAttempt returns the current state of an owned in-flight attempt.
func (h *Handler) ResumeAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	att, questions, a, err := h.service.ResumeAttempt(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "attemptID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	sessionToken := ""
	if att.ActiveSessionToken != nil {
		sessionToken = *att.ActiveSessionToken
	}
	httputil.WriteJSON(w, http.StatusOK, attemptPayload{
		Attempt:    att,
		Questions:  questions,
		Proctoring: a.Proctoring,
		Meta: attemptMeta{
			Title:           a.Title,
			DurationMinutes: a.DurationMinutes,
			AllowBacktrack:  a.AllowBacktrack,
			MockMode:        a.MockMode,
			TotalPoints:     a.TotalPoints,
			PassPercentage:  a.PassPercentage,
		},
		SessionToken: sessionToken,
	})
}

type saveAnswerRequest struct {
	AssessmentQuestionID string          `json:"assessment_question_id"`
	Answer               json.RawMessage `json:"answer"`
	Transcript           *string         `json:"transcript,omitempty"`
	TimeSpentSeconds     int             `json:"time_spent_seconds"`
	SessionToken         string          `json:"session_token"`
}

// SaveAnswer stores a draft answer mid-attempt. For subjective questions the
// client sends transcript; for MCQ/coding it sends the answer JSON payload.
func (h *Handler) SaveAnswer(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req saveAnswerRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.AssessmentQuestionID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"assessment_question_id": "Question is required."})
		return
	}
	err := h.service.SaveAnswer(r.Context(), claims.UserID, httputil.URLParam(r, "attemptID"), req.SessionToken,
		req.AssessmentQuestionID, req.Answer, req.Transcript, req.TimeSpentSeconds)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Saved."})
}

type submitAttemptRequest struct {
	SessionToken string `json:"session_token"`
}

// SubmitAttempt grades and finalizes the attempt. Returns 202 when the attempt
// contains subjective questions that require AI evaluation.
func (h *Handler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req submitAttemptRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	att, needsEval, err := h.service.Submit(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "attemptID"), req.SessionToken)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if needsEval {
		h.enqueueEval(r.Context(), att.ID)
		httputil.WriteJSON(w, http.StatusAccepted, att)
		return
	}
	// Sync graded path (MCQ/coding): award XP, complete the embedding module.
	if att.Passed != nil && *att.Passed {
		if h.rewardsSvc != nil {
			att = h.awardAttemptXP(r.Context(), att)
		}
		h.completeEmbeddingModule(r.Context(), att)
	}
	httputil.WriteJSON(w, http.StatusOK, att)
}

type overrideAnswerScoreRequest struct {
	Score float64 `json:"score"`
	Note  string  `json:"note"`
}

// OverrideAnswerScore lets staff manually adjust one auto-graded answer's
// score during hiring-assessment review — e.g. a sandbox-graded FastAPI/React
// submission passed its tests but a reviewer wants to dock points for code
// quality, or a borderline failure deserves partial credit. Recomputes the
// attempt's aggregate score/percentage/passed from the answers table.
func (h *Handler) OverrideAnswerScore(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req overrideAnswerScoreRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Score < 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"score": "Score cannot be negative."})
		return
	}
	att, err := h.repo.OverrideAnswerScore(r.Context(), claims.OrgID,
		httputil.URLParam(r, "attemptID"), httputil.URLParam(r, "answerID"), claims.UserID, req.Score, req.Note)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, att)
}

// awardAttemptXP awards XP for a synchronously graded passed attempt, stores the
// reward result in the DB, and returns the attempt with RewardResult populated.
// All errors are logged and swallowed — reward failures must not break the response.
func (h *Handler) awardAttemptXP(ctx context.Context, att Attempt) Attempt {
	xp := rewards.XPQuizPassedRepeat
	if att.AttemptNumber == 1 {
		xp = rewards.XPQuizPassedFirst
	}
	refType := "attempt"
	result := h.rewardsSvc.AwardXP(ctx, rewards.AwardXPRequest{
		UserID:  att.UserID,
		OrgID:   att.OrgID,
		Reason:  "quiz_passed",
		RefID:   &att.ID,
		RefType: &refType,
		XP:      xp,
	})
	// Perfect score bonus: additional XP + badge check.
	if att.Percentage != nil && *att.Percentage == 100 {
		perfect := h.rewardsSvc.AwardXP(ctx, rewards.AwardXPRequest{
			UserID:  att.UserID,
			OrgID:   att.OrgID,
			Reason:  "quiz_perfect",
			RefID:   &att.ID,
			RefType: &refType,
			XP:      rewards.XPQuizPerfectBonus,
		})
		result.XPGained += perfect.XPGained
		result.NewAchievements = append(result.NewAchievements, perfect.NewAchievements...)
		if perfect.NewLevel != nil {
			result.NewLevel = perfect.NewLevel
		}
	}
	// Streak update — every passed quiz counts as a learning activity.
	streakResult := h.rewardsSvc.UpdateStreakAndCheckMilestones(ctx, att.UserID, att.OrgID)
	result.XPGained += streakResult.XPGained
	result.NewAchievements = append(result.NewAchievements, streakResult.NewAchievements...)
	if streakResult.NewLevel != nil {
		result.NewLevel = streakResult.NewLevel
	}

	if err := h.repo.SetAttemptRewardResult(ctx, att.ID, result); err != nil {
		slog.Error("assessment: persist reward result", "attempt", att.ID, "err", err)
		return att
	}

	raw, _ := json.Marshal(result)
	att.RewardResult = raw
	return att
}

// completeEmbeddingModule marks the course module wrapping this assessment
// (if any) completed once the attempt has passed. Non-fatal: a course-module
// linkage failure must not break the attempt response the student is waiting on.
func (h *Handler) completeEmbeddingModule(ctx context.Context, att Attempt) {
	if h.coursesSvc == nil {
		return
	}
	if _, err := h.coursesSvc.CompleteModuleForAssessment(ctx, att.OrgID, att.UserID, att.AssessmentID); err != nil {
		slog.Error("assessment: complete embedding module", "attempt", att.ID, "assessment", att.AssessmentID, "err", err)
	}
}

// enqueueEval enqueues an eval.subjective job via the Job Management System.
// Errors are logged but not returned — the attempt is already saved and can be
// retried manually or via the admin jobs UI.
func (h *Handler) enqueueEval(ctx context.Context, attemptID string) {
	// Load the attempt to get orgID for quota enforcement and tenant isolation.
	att, err := h.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		slog.Error("eval: get attempt for enqueue", "attempt", attemptID, "error", err)
		return
	}
	orgID := att.OrgID
	idempKey := "eval:" + attemptID
	_, enqErr := jobs.Enqueue(ctx, h.pool, h.jobRegistry, jobs.EnqueueParams{
		Handler:        "eval.subjective",
		Priority:       jobs.PriorityHigh,
		Payload:        map[string]string{"attempt_id": attemptID},
		OrgID:          &orgID,
		IdempotencyKey: &idempKey,
	})
	if enqErr != nil && !errors.Is(enqErr, jobs.ErrDuplicateKey) {
		slog.Error("failed to enqueue eval job", "attempt_id", attemptID, "error", enqErr)
		// non-fatal: attempt is saved, eval will be retried manually
	}
}

type runCodeRequest struct {
	Language     string `json:"language"`
	Code         string `json:"code"`
	SessionToken string `json:"session_token"`
}

// RunCode executes the student's current code against the coding question's
// sample (non-hidden) test cases for pre-submit feedback. It never touches
// grading — final scoring only happens in SubmitAttempt.
func (h *Handler) RunCode(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req runCodeRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Language == "" || req.Code == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"code": "Write some code before running.",
		})
		return
	}
	result, err := h.service.RunSample(r.Context(), claims.UserID,
		httputil.URLParam(r, "attemptID"), req.SessionToken, httputil.URLParam(r, "assessmentQuestionID"), req.Language, req.Code)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}

type eventRequest struct {
	EventType    string          `json:"event_type"`
	Severity     string          `json:"severity"`
	Metadata     json.RawMessage `json:"metadata"`
	ClientTS     *time.Time      `json:"client_ts"`
	SessionToken string          `json:"session_token"`
}

var validEventTypes = map[string]bool{
	"tab_switch": true, "focus_loss": true, "focus_gain": true, "fullscreen_exit": true,
	"fullscreen_enter": true, "copy": true, "paste": true, "cut": true, "right_click": true,
	"devtools_open": true, "visibility_hidden": true, "visibility_visible": true,
	"window_resize": true, "network_offline": true, "heartbeat": true,
}

// RecordEvent ingests a proctoring signal. If a hard cap is breached and
// auto-submit is on, the attempt is force-submitted and the response signals it.
func (h *Handler) RecordEvent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req eventRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if !validEventTypes[req.EventType] {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Unknown event type.")
		return
	}
	if req.Severity == "" {
		req.Severity = "info"
	}
	forced, err := h.service.RecordEvent(r.Context(), claims.OrgID, claims.UserID,
		httputil.URLParam(r, "attemptID"), req.SessionToken, req.EventType, req.Severity, req.Metadata, req.ClientTS)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"auto_submitted": forced})
}

// attemptReviewable reports whether an attempt has ended, so its correct
// answers may be shown. An allowlist: a status added later stays hidden.
func attemptReviewable(status string) bool {
	switch status {
	case AttemptSubmitted, AttemptEvaluating, AttemptEvaluated, AttemptEvalFailed, AttemptExpired:
		return true
	}
	return false
}

// GetAttemptResult returns the graded result for an owned attempt. Per-question
// review (correct answers, explanations) is included only when the assessment
// permits showing results.
func (h *Handler) GetAttemptResult(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	attemptID := httputil.URLParam(r, "attemptID")
	att, err := h.repo.GetAttempt(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if att.UserID != claims.UserID {
		writeDomainError(w, ErrNotAttemptOwner)
		return
	}
	a, err := h.repo.GetAssessment(r.Context(), claims.OrgID, att.AssessmentID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	// The review carries correct answers and explanations, so it exists only
	// once the attempt is over; an open attempt has its answer rows seeded.
	showReview := a.ShowResults && attemptReviewable(att.Status)
	resp := map[string]any{"attempt": att, "show_review": showReview}
	if showReview {
		review, err := h.repo.AttemptReview(r.Context(), attemptID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		resp["review"] = review
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

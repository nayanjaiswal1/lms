package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/nayanjaiswal1/kit/httputil"
)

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

type attemptPayload struct {
	Attempt      Attempt           `json:"attempt"`
	Questions    []StudentQuestion `json:"questions"`
	Answers      []SavedAnswer     `json:"answers"`
	Resumed      bool              `json:"resumed"`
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

func writeAttemptPayload(w http.ResponseWriter, v AttemptView, err error) {
	if err != nil {
		writeDomainError(w, err)
		return
	}
	sessionToken := ""
	if v.Attempt.ActiveSessionToken != nil {
		sessionToken = *v.Attempt.ActiveSessionToken
	}
	a := v.Assessment
	httputil.WriteJSON(w, http.StatusOK, attemptPayload{
		Attempt:    v.Attempt,
		Questions:  v.Questions,
		Answers:    v.Answers,
		Resumed:    v.Resumed,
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

func (h *Handler) StartAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	v, err := h.service.StartAttempt(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "assessmentID"))
	writeAttemptPayload(w, v, err)
}

func (h *Handler) ResumeAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	v, err := h.service.ResumeAttempt(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "attemptID"))
	writeAttemptPayload(w, v, err)
}

type saveMarksRequest struct {
	Marks        map[string]bool `json:"marks"`
	SessionToken string          `json:"session_token"`
}

const maxMarksPerRequest = 500

func (h *Handler) SaveMarks(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req saveMarksRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Marks) == 0 || len(req.Marks) > maxMarksPerRequest {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"marks": "Send between 1 and 500 marks."})
		return
	}
	for id := range req.Marks {
		if uuid.Validate(id) != nil {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"marks": "Each mark needs a question id."})
			return
		}
	}
	if err := h.service.SaveMarks(r.Context(), claims.UserID, httputil.URLParam(r, "attemptID"), req.SessionToken, req.Marks); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Saved."})
}

type saveAnswerRequest struct {
	AssessmentQuestionID string          `json:"assessment_question_id"`
	Answer               json.RawMessage `json:"answer"`
	Transcript           *string         `json:"transcript,omitempty"`
	TimeSpentSeconds     int             `json:"time_spent_seconds"`
	SessionToken         string          `json:"session_token"`
}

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

func (h *Handler) completeEmbeddingModule(ctx context.Context, att Attempt) {
	if h.coursesSvc == nil {
		return
	}
	if _, err := h.coursesSvc.CompleteModuleForAssessment(ctx, att.OrgID, att.UserID, att.AssessmentID); err != nil {
		slog.Error("assessment: complete embedding module", "attempt", att.ID, "assessment", att.AssessmentID, "err", err)
	}
}

func (h *Handler) enqueueEval(ctx context.Context, attemptID string) {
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
	}
}

type runCodeRequest struct {
	Language     string `json:"language"`
	Code         string `json:"code"`
	SessionToken string `json:"session_token"`
}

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

func attemptReviewable(status string) bool {
	switch status {
	case AttemptSubmitted, AttemptEvaluating, AttemptEvaluated, AttemptEvalFailed, AttemptExpired:
		return true
	}
	return false
}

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

	showReview := a.ShowResults && attemptReviewable(att.Status)
	resp := map[string]any{"attempt": att, "show_review": showReview, "assessment_title": a.Title}
	if a.CourseSlug != nil && a.CourseTitle != nil {
		resp["course"] = map[string]string{"slug": *a.CourseSlug, "title": *a.CourseTitle}
	}
	if showReview {
		review, err := h.repo.AttemptReview(r.Context(), attemptID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		resp["review"] = orderReview(review, att.Snapshot, optionSeed(a, att.ID), att.ID)
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

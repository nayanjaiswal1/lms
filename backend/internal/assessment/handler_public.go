package assessment

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

type publicTestInfo struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     *string `json:"description,omitempty"`
	DurationMinutes int     `json:"duration_minutes"`
	QuestionCount   int     `json:"question_count"`
	PassPercentage  float64 `json:"pass_percentage"`
}

func (h *Handler) GetPublicTest(w http.ResponseWriter, r *http.Request) {
	code := httputil.URLParam(r, "code")
	a, err := h.repo.GetAssessmentByShortCode(r.Context(), code)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, publicTestInfo{
		ID:              a.ID,
		Title:           a.Title,
		Description:     a.Description,
		DurationMinutes: a.DurationMinutes,
		QuestionCount:   a.QuestionCount,
		PassPercentage:  a.PassPercentage,
	})
}

const (
	maxPublicStartBytes  = 4 << 10
	maxPublicSubmitBytes = 1 << 20
	maxPublicNameLen     = 120
	maxPublicEmailLen    = 254
	maxPublicPhoneLen    = 32

	publicSubmitGrace = 2 * time.Minute

	publicTokenTTLAfterEnd = 24 * time.Hour
	attemptTokenHeader     = "X-Attempt-Token"
)

func attemptToken(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get(attemptTokenHeader))
}

func tokenExpired(att PublicAttempt, a Assessment) bool {
	return time.Now().After(att.StartedAt.Add(time.Duration(a.DurationMinutes)*time.Minute + publicTokenTTLAfterEnd))
}

type startPublicAttemptRequest struct {
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Phone *string `json:"phone,omitempty"`
}

func (h *Handler) StartPublicAttempt(w http.ResponseWriter, r *http.Request) {
	code := httputil.URLParam(r, "code")
	r.Body = http.MaxBytesReader(w, r.Body, maxPublicStartBytes)
	var req startPublicAttemptRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	fields := validatePublicCandidate(req)
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	a, err := h.repo.GetAssessmentByShortCode(r.Context(), code)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if err := assertOpen(a); err != nil {
		writeDomainError(w, err)
		return
	}

	att, err := h.repo.CreatePublicAttempt(r.Context(), a.ID, req.Name, req.Email, req.Phone, a.MaxAttempts)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	questions, err := h.repo.ListAssessmentQuestions(r.Context(), a.ID, AssessmentQuestionFilter{})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	studentQuestions := make([]StudentQuestion, 0, len(questions))
	for _, q := range questions {
		sq, err := toStudentView(q, optionSeed(a, att.ID), att.ID)
		if err != nil {
			continue
		}
		studentQuestions = append(studentQuestions, sq)
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"session_token": att.SessionToken,
		"questions":     studentQuestions,
		"meta": map[string]any{
			"title":            a.Title,
			"duration_minutes": a.DurationMinutes,
			"allow_backtrack":  a.AllowBacktrack,
			"total_points":     a.TotalPoints,
			"pass_percentage":  a.PassPercentage,
		},
	})
}

type submitPublicAttemptRequest struct {
	Answers json.RawMessage `json:"answers"`
}

func (h *Handler) SubmitPublicAttempt(w http.ResponseWriter, r *http.Request) {
	code := httputil.URLParam(r, "code")
	token := attemptToken(r)

	r.Body = http.MaxBytesReader(w, r.Body, maxPublicSubmitBytes)
	var req submitPublicAttemptRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	a, err := h.repo.GetAssessmentByShortCode(r.Context(), code)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	pending, err := h.repo.GetPublicAttemptByToken(r.Context(), token)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if pending.AssessmentID != a.ID || tokenExpired(pending, a) {
		writeDomainError(w, ErrNotFound)
		return
	}
	if pending.Status != "submitted" && time.Now().After(pending.StartedAt.Add(time.Duration(a.DurationMinutes)*time.Minute+publicSubmitGrace)) {
		writeDomainError(w, ErrAttemptExpired)
		return
	}
	questions, err := h.repo.ListAssessmentQuestions(r.Context(), a.ID, AssessmentQuestionFilter{})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	att, err := h.service.SubmitPublicAttempt(r.Context(), token, req.Answers, questions, a.PassPercentage)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, publicResultBody(att, a.ShowResults))
}

func (h *Handler) GetPublicResult(w http.ResponseWriter, r *http.Request) {
	a, err := h.repo.GetAssessmentByShortCode(r.Context(), httputil.URLParam(r, "code"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	att, err := h.repo.GetPublicAttemptByToken(r.Context(), attemptToken(r))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if att.AssessmentID != a.ID || tokenExpired(att, a) {
		writeDomainError(w, ErrNotFound)
		return
	}
	if att.Status != "submitted" {
		httputil.WriteError(w, http.StatusConflict, "Test has not been submitted yet.")
		return
	}
	body := publicResultBody(att, a.ShowResults)
	body["name"] = att.Name
	body["submitted_at"] = att.SubmittedAt
	httputil.WriteJSON(w, http.StatusOK, body)
}

func publicResultBody(att PublicAttempt, showResults bool) map[string]any {
	body := map[string]any{
		"show_results": showResults,
		"duration_sec": att.DurationSec,
	}
	if showResults {
		body["score"] = att.Score
		body["max_score"] = att.MaxScore
		body["percentage"] = att.Percentage
		body["passed"] = att.Passed
	}
	return body
}

func validatePublicCandidate(req startPublicAttemptRequest) map[string]string {
	fields := map[string]string{}
	if req.Name == "" {
		fields["name"] = "Name is required."
	} else if len(req.Name) > maxPublicNameLen {
		fields["name"] = "Name is too long."
	}
	if req.Email == "" {
		fields["email"] = "Email is required."
	} else if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email || len(req.Email) > maxPublicEmailLen {
		fields["email"] = "Enter a valid email address."
	}
	if req.Phone != nil && len(*req.Phone) > maxPublicPhoneLen {
		fields["phone"] = "Phone number is too long."
	}
	return fields
}

type overridePublicAttemptRequest struct {
	Score float64 `json:"score"`
	Note  string  `json:"note"`
}

func (h *Handler) OverridePublicCandidateScore(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req overridePublicAttemptRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Score < 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"score": "Score cannot be negative."})
		return
	}
	att, err := h.repo.OverridePublicAttemptScore(r.Context(), claims.OrgID,
		httputil.URLParam(r, "candidateID"), claims.UserID, req.Score, req.Note)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, att)
}

func (h *Handler) GetPublicCandidates(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	params, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	id := httputil.URLParam(r, "assessmentID")

	if _, err := h.repo.GetAssessment(r.Context(), claims.OrgID, id); err != nil {
		writeDomainError(w, err)
		return
	}
	page, err := h.repo.ListPublicAttempts(r.Context(), id, params)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

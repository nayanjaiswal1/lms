package assessment

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/validate"
	"github.com/nayanjaiswal1/kit/httputil"
)

type assessmentRequest struct {
	Title            string            `json:"title"`
	Description      *string           `json:"description"`
	MockMode         bool              `json:"mock_mode"`
	ParentType       string            `json:"parent_type"`
	ParentID         *string           `json:"parent_id"`
	DurationMinutes  int               `json:"duration_minutes"`
	PassPercentage   float64           `json:"pass_percentage"`
	MaxAttempts      int               `json:"max_attempts"`
	ShuffleQuestions bool              `json:"shuffle_questions"`
	ShuffleOptions   bool              `json:"shuffle_options"`
	AllowBacktrack   bool              `json:"allow_backtrack"`
	ShowResults      bool              `json:"show_results"`
	StartsAt         *time.Time        `json:"starts_at"`
	EndsAt           *time.Time        `json:"ends_at"`
	Proctoring       *ProctoringConfig `json:"proctoring"`
}

func (req *assessmentRequest) normalise() map[string]string {
	fields := map[string]string{}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "Title is required."
	}
	if req.ParentType == "" {
		req.ParentType = ParentStandalone
	} else if !contains(ValidParentTypes, req.ParentType) {
		fields["parent_type"] = "Invalid parent type."
	}
	if req.ParentType == ParentStandalone || req.ParentType == ParentHiring {
		req.ParentID = nil
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 30
	}
	if req.DurationMinutes > 1440 {
		fields["duration_minutes"] = "Duration cannot exceed 24 hours."
	}
	if req.PassPercentage < 0 || req.PassPercentage > 100 {
		fields["pass_percentage"] = "Pass percentage must be between 0 and 100."
	}
	if req.MaxAttempts <= 0 {
		req.MaxAttempts = 1
	}
	if req.MaxAttempts > 100 {
		fields["max_attempts"] = "Allow at most 100 attempts."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	return fields
}

func (req *assessmentRequest) proctoringConfig() ProctoringConfig {
	if req.Proctoring == nil {
		return defaultProctoringFor(req.ParentType)
	}
	p := *req.Proctoring
	validExitActions := []string{FullscreenExitPause, FullscreenExitContinue, FullscreenExitAutoSubmit}
	if p.FullscreenExitAction == "" || !contains(validExitActions, p.FullscreenExitAction) {
		p.FullscreenExitAction = FullscreenExitPause
	}
	if p.HeartbeatSeconds <= 0 {
		p.HeartbeatSeconds = 15
	}
	return p
}

func generateShortCode() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
	buf := make([]byte, 10)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("assessment.generateShortCode: %w", err)
	}
	out := make([]byte, 10)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}

func (h *Handler) CreateAssessment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req assessmentRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := req.normalise(); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	a := Assessment{
		OrgID:            claims.OrgID,
		Title:            req.Title,
		Slug:             slugify(req.Title),
		Description:      req.Description,
		Type:             AssessmentTypeMCQ,
		MockMode:         req.MockMode,
		ParentType:       req.ParentType,
		ParentID:         req.ParentID,
		DurationMinutes:  req.DurationMinutes,
		PassPercentage:   req.PassPercentage,
		MaxAttempts:      req.MaxAttempts,
		ShuffleQuestions: req.ShuffleQuestions,
		ShuffleOptions:   req.ShuffleOptions,
		AllowBacktrack:   req.AllowBacktrack,
		ShowResults:      req.ShowResults,
		StartsAt:         req.StartsAt,
		EndsAt:           req.EndsAt,
		Proctoring:       req.proctoringConfig(),
		CreatedBy:        claims.UserID,
	}
	if req.ParentType == ParentHiring {
		code, err := generateShortCode()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not generate public link.")
			return
		}
		a.ShortCode = &code
	}
	created, err := h.repo.CreateAssessment(r.Context(), a)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateAssessment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req assessmentRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := req.normalise(); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	a := Assessment{
		ID:               httputil.URLParam(r, "assessmentID"),
		Title:            req.Title,
		Description:      req.Description,
		MockMode:         req.MockMode,
		ParentType:       req.ParentType,
		ParentID:         req.ParentID,
		DurationMinutes:  req.DurationMinutes,
		PassPercentage:   req.PassPercentage,
		MaxAttempts:      req.MaxAttempts,
		ShuffleQuestions: req.ShuffleQuestions,
		ShuffleOptions:   req.ShuffleOptions,
		AllowBacktrack:   req.AllowBacktrack,
		ShowResults:      req.ShowResults,
		StartsAt:         req.StartsAt,
		EndsAt:           req.EndsAt,
		Proctoring:       req.proctoringConfig(),
	}

	if req.ParentType == ParentHiring {
		code, err := generateShortCode()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not generate public link.")
			return
		}
		a.ShortCode = &code
	}
	updated, err := h.repo.UpdateAssessment(r.Context(), claims.OrgID, a)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) ListAssessments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	filter := AssessmentFilter{
		Status:     q.Get("status"),
		Type:       q.Get("type"),
		ParentType: q.Get("parent_type"),
		ParentID:   q.Get("parent_id"),
		Search:     q.Get("search"),
		Limit:      httputil.QueryInt(r, "limit", 50),
		Offset:     httputil.QueryInt(r, "offset", 0),
	}
	items, err := h.repo.ListAssessments(r.Context(), claims.OrgID, filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assessments": items})
}

func (h *Handler) GetAssessment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := httputil.URLParam(r, "assessmentID")
	a, err := h.repo.GetAssessment(r.Context(), claims.OrgID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	q := r.URL.Query()
	var tags []string
	if t := q.Get("tags"); t != "" {
		tags = strings.Split(t, ",")
	}
	filter := AssessmentQuestionFilter{
		Type:       q.Get("type"),
		Difficulty: q.Get("difficulty"),
		Tags:       tags,
		Search:     q.Get("search"),
	}
	questions, err := h.repo.ListAssessmentQuestions(r.Context(), id, filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assessment": a, "questions": questions})
}

type addQuestionRequest struct {
	QuestionID string   `json:"question_id"`
	Points     *float64 `json:"points"`
}

func (h *Handler) AddAssessmentQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req addQuestionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.QuestionID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"question_id": "Question is required."})
		return
	}
	aq, err := h.repo.AddQuestion(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"), req.QuestionID, req.Points)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, aq)
}

type autoSelectQuestionsRequest struct {
	CategoryID string   `json:"category_id"`
	Difficulty string   `json:"difficulty"`
	Tags       []string `json:"tags"`
	Type       string   `json:"type"`
	Count      int      `json:"count"`
}

func (h *Handler) AutoSelectAssessmentQuestions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req autoSelectQuestionsRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Count <= 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"count": "Count must be a positive number."})
		return
	}
	filter := QuestionFilter{
		CategoryID: req.CategoryID,
		Difficulty: req.Difficulty,
		Tags:       req.Tags,
		Type:       req.Type,
	}
	added, err := h.repo.AutoSelectQuestions(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"), filter, req.Count)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"questions": added, "added_count": len(added)})
}

func (h *Handler) RemoveAssessmentQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	err := h.repo.RemoveQuestion(r.Context(), claims.OrgID,
		httputil.URLParam(r, "assessmentID"), httputil.URLParam(r, "aqID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type statusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) SetAssessmentStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req statusRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	a, err := h.service.SetStatus(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"), req.Status)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, a)
}

type assignmentRequest struct {
	AssigneeType string   `json:"assignee_type"`
	AssigneeIDs  []string `json:"assignee_ids"`
	DueAt        *string  `json:"due_at"`
}

func (h *Handler) CreateAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req assignmentRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.AssigneeType != AssigneeUser && req.AssigneeType != AssigneeGroup {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"assignee_type": "Must be 'user' or 'group'."})
		return
	}
	if len(req.AssigneeIDs) == 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"assignee_ids": "Select at least one assignee."})
		return
	}
	assessmentID := httputil.URLParam(r, "assessmentID")
	created, err := h.repo.CreateAssignments(r.Context(), claims.OrgID, assessmentID, req.AssigneeType, req.AssigneeIDs, claims.UserID, req.DueAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"assignment_ids": created})
}

func (h *Handler) ListAssignments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	items, err := h.repo.ListAssignments(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
}

func (h *Handler) DeleteAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	err := h.repo.DeleteAssignment(r.Context(), claims.OrgID,
		httputil.URLParam(r, "assessmentID"), httputil.URLParam(r, "assignmentID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

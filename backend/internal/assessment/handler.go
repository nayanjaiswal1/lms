package assessment

import (
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"regexp"
	"strings"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/objective"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	repo        *Repo
	service     *Service
	pool        *pgxpool.Pool
	jobRegistry *jobs.Registry
	rewardsSvc  *rewards.Service
	coursesSvc  *courses.Service
	groupsSvc   *groups.Service

	authzSvc *authz.Service
}

func NewHandler(repo *Repo, service *Service, pool *pgxpool.Pool, jobRegistry *jobs.Registry, rewardsSvc *rewards.Service, coursesSvc *courses.Service, groupsSvc *groups.Service) *Handler {
	return &Handler{repo: repo, service: service, pool: pool, jobRegistry: jobRegistry, rewardsSvc: rewardsSvc, coursesSvc: coursesSvc, groupsSvc: groupsSvc}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:            {Status: http.StatusNotFound, Message: "Not found."},
	groups.ErrNotFound:     {Status: http.StatusNotFound, Message: "Not found."},
	ErrNotDraft:            {Status: http.StatusConflict, Message: "Only draft assessments can be edited."},
	ErrConflict:            {Status: http.StatusConflict, Message: "This action conflicts with the current state."},
	ErrInvalidScore:        {Status: http.StatusUnprocessableEntity, Message: "Score must be between 0 and the test's max score."},
	ErrNotAssigned:         {Status: http.StatusForbidden, Message: "This assessment is not assigned to you."},
	ErrNotAttemptOwner:     {Status: http.StatusForbidden, Message: "This attempt belongs to another user."},
	ErrNotOpen:             {Status: http.StatusConflict, Message: "This assessment is not open for attempts."},
	ErrNoAttemptsLeft:      {Status: http.StatusConflict, Message: "You have no attempts remaining."},
	ErrAttemptClosed:       {Status: http.StatusConflict, Message: "This attempt has already been submitted."},
	ErrAttemptExpired:      {Status: http.StatusConflict, Message: "Your time for this attempt has expired."},
	ErrNoQuestions:         {Status: http.StatusUnprocessableEntity, Message: "Add at least one question first."},
	ErrInvalidStatus:       {Status: http.StatusUnprocessableEntity, Message: "Invalid status transition."},
	ErrNotCodingQuestion:   {Status: http.StatusUnprocessableEntity, Message: "This question does not support running code."},
	ErrExecutorUnavailable: {Status: http.StatusServiceUnavailable, Message: "Code execution is not available right now."},
	ErrSessionSuperseded:   {Status: http.StatusConflict, Message: "Your session moved to another device or tab. This window is no longer active."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong. Please try again.")

var slugInvalid = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	base := slugInvalid.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "item"
	}
	if len(base) > 60 {
		base = base[:60]
	}
	return base + "-" + shortID()
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

type categoryRequest struct {
	Name     string  `json:"name"`
	ParentID *string `json:"parent_id"`
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req categoryRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"name": "Name is required."})
		return
	}
	cat, err := h.repo.CreateCategory(r.Context(), claims.OrgID, req.ParentID, req.Name, slugify(req.Name))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, cat)
}

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	cats, err := h.repo.ListCategories(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

func (h *Handler) ListQuestionUsage(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	usage, err := h.repo.ListQuestionUsage(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"usage": usage})
}

type questionRequest struct {
	CategoryID    *string         `json:"category_id"`
	Type          string          `json:"type"`
	Title         string          `json:"title"`
	Difficulty    string          `json:"difficulty"`
	DefaultPoints float64         `json:"default_points"`
	Tags          []string        `json:"tags"`
	Content       json.RawMessage `json:"content"`
}

func ValidateQuestion(q Question, content json.RawMessage) (Question, json.RawMessage, map[string]string) {
	req := questionRequest{Type: q.Type, Title: q.Title, Difficulty: q.Difficulty, DefaultPoints: q.DefaultPoints, Content: content}
	clean, fields := req.validate()
	q.Difficulty, q.DefaultPoints, q.Tags = req.Difficulty, req.DefaultPoints, normaliseTags(q.Tags)
	return q, clean, fields
}

func (req *questionRequest) validate() (json.RawMessage, map[string]string) {
	fields := map[string]string{}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "Title is required."
	}
	validQTypes := map[string]bool{QuestionTypeMCQ: true, QuestionTypeCoding: true, QuestionTypeSubjective: true,
		QuestionTypeFillBlank: true, QuestionTypeCodeOrder: true}
	if !validQTypes[req.Type] {
		fields["type"] = "Choose a valid question type."
	}
	if req.Difficulty == "" {
		req.Difficulty = "intermediate"
	} else if !contains(ValidDifficulties, req.Difficulty) {
		fields["difficulty"] = "Invalid difficulty."
	}
	if req.DefaultPoints < 0 {
		fields["default_points"] = "Points cannot be negative."
	}
	if req.DefaultPoints == 0 {
		req.DefaultPoints = 1
	}
	if len(fields) > 0 {
		return nil, fields
	}

	switch req.Type {
	case QuestionTypeMCQ:
		var c MCQContent
		if err := json.Unmarshal(req.Content, &c); err != nil {
			fields["content"] = "Invalid MCQ content."
			return nil, fields
		}
		if len(c.Options) < 2 {
			fields["content"] = "Provide at least two options."
			return nil, fields
		}
		hasCorrect := false
		for i := range c.Options {
			if strings.TrimSpace(c.Options[i].ID) == "" {
				c.Options[i].ID = newID()
			}
			if c.Options[i].IsCorrect {
				hasCorrect = true
			}
		}
		if !hasCorrect {
			fields["content"] = "Mark at least one correct option."
			return nil, fields
		}
		raw, _ := json.Marshal(c)
		return raw, nil

	case QuestionTypeCoding:
		var c CodingContent
		if err := json.Unmarshal(req.Content, &c); err != nil {
			fields["content"] = "Invalid coding content."
			return nil, fields
		}
		if len(c.TestCases) == 0 {
			fields["content"] = "Provide at least one test case."
			return nil, fields
		}
		if len(c.Languages) == 0 {
			fields["content"] = "Specify at least one allowed language."
			return nil, fields
		}
		for i := range c.TestCases {
			if strings.TrimSpace(c.TestCases[i].ID) == "" {
				c.TestCases[i].ID = newID()
			}
			if c.TestCases[i].Weight <= 0 {
				c.TestCases[i].Weight = 1
			}
		}
		if c.TimeLimitMs <= 0 {
			c.TimeLimitMs = 2000
		}
		if c.MemoryLimitKb <= 0 {
			c.MemoryLimitKb = 262144
		}
		raw, _ := json.Marshal(c)
		return raw, nil

	case QuestionTypeSubjective:
		var c SubjectiveContent
		if err := json.Unmarshal(req.Content, &c); err != nil {
			fields["content"] = "Invalid subjective content."
			return nil, fields
		}
		if strings.TrimSpace(c.Prompt) == "" {
			fields["content"] = "Prompt is required."
			return nil, fields
		}
		if c.ExpectedTopics == nil {
			c.ExpectedTopics = []string{}
		}
		if c.Skills == nil {
			c.Skills = []string{}
		}
		raw, _ := json.Marshal(c)
		return raw, nil

	case QuestionTypeFillBlank:
		var c objective.FillBlankContent
		if err := json.Unmarshal(req.Content, &c); err != nil {
			fields["content"] = "Invalid fill-in-the-blank content."
			return nil, fields
		}
		if err := c.Validate(); err != nil {
			fields["content"] = "Check the blanks: " + err.Error() + "."
			return nil, fields
		}
		raw, _ := json.Marshal(c)
		return raw, nil

	case QuestionTypeCodeOrder:
		var c objective.CodeOrderContent
		if err := json.Unmarshal(req.Content, &c); err != nil {
			fields["content"] = "Invalid code ordering content."
			return nil, fields
		}
		for i := range c.Blocks {
			c.Blocks[i].ID = newID()
		}
		if err := c.Validate(); err != nil {
			fields["content"] = "Check the code blocks: " + err.Error() + "."
			return nil, fields
		}
		raw, _ := json.Marshal(c)
		return raw, nil
	}
	return nil, fields
}

func (h *Handler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req questionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	content, fields := req.validate()
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	q := Question{
		OrgID:         claims.OrgID,
		CategoryID:    req.CategoryID,
		Type:          req.Type,
		Title:         req.Title,
		Difficulty:    req.Difficulty,
		DefaultPoints: req.DefaultPoints,
		Tags:          normaliseTags(req.Tags),
		CreatedBy:     claims.UserID,
	}
	created, err := h.repo.CreateQuestion(r.Context(), q, content)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := httputil.URLParam(r, "questionID")
	var req questionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	existing, err := h.repo.GetQuestion(r.Context(), claims.OrgID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	req.Type = existing.Type

	var content json.RawMessage
	if len(req.Content) > 0 {
		c, fields := req.validate()
		if len(fields) > 0 {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
			return
		}
		content = c
	}

	q := Question{
		ID:            id,
		CategoryID:    req.CategoryID,
		Title:         req.Title,
		Difficulty:    req.Difficulty,
		DefaultPoints: req.DefaultPoints,
		Tags:          normaliseTags(req.Tags),
	}
	updated, err := h.repo.UpdateQuestion(r.Context(), claims.OrgID, q, content)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) GetQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q, err := h.repo.GetQuestion(r.Context(), claims.OrgID, httputil.URLParam(r, "questionID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, q)
}

func (h *Handler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	var tags []string
	if t := q.Get("tags"); t != "" {
		tags = strings.Split(t, ",")
	}
	filter := QuestionFilter{
		Type:                q.Get("type"),
		CategoryID:          q.Get("category_id"),
		Difficulty:          q.Get("difficulty"),
		Tags:                tags,
		Search:              q.Get("search"),
		Status:              q.Get("status"),
		Limit:               httputil.QueryInt(r, "limit", 50),
		Offset:              httputil.QueryInt(r, "offset", 0),
		ExcludeAssessmentID: q.Get("exclude_assessment_id"),
	}
	items, total, err := h.repo.ListQuestions(r.Context(), claims.OrgID, filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"questions": items, "total": total})
}

func (h *Handler) ListQuestionTags(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	tags, err := h.repo.ListQuestionTags(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"tags": tags})
}

func (h *Handler) ArchiveQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.repo.ArchiveQuestion(r.Context(), claims.OrgID, httputil.URLParam(r, "questionID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func normaliseTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

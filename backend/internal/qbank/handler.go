package qbank

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/llm"
)

const (
	defaultPageSize = 50
	maxPageSize     = 100
	analysesLimit   = 50
)

type Handler struct{ Service *Service }

func New(pool *pgxpool.Pool, cfg *config.Config, provider llm.LLMProvider, practiceSvc *practice.Service, know *knowledge.Service) *Handler {
	return &Handler{Service: NewService(pool, cfg, provider, practiceSvc, know)}
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service, requireAI func(http.Handler) http.Handler) {
	r = r.With(authz.RequirePermission(authzSvc, practice.PermUse))
	idem := middleware.Idempotency(h.Service.pool)
	ai := r.With(requireAI)
	r.Get("/api/learning/questions", h.list)
	r.With(idem).Post("/api/learning/questions", h.save)
	r.Get("/api/learning/questions/overview", h.overview)
	r.Get("/api/learning/questions/duplicates", h.duplicates)
	r.Post("/api/learning/questions/merge-duplicates", h.mergeDuplicates)
	r.Get("/api/learning/questions/{id}", h.detail)
	r.Patch("/api/learning/questions/{id}", h.update)
	r.Delete("/api/learning/questions/{id}", h.delete)
	r.With(idem).Post("/api/learning/questions/{id}/attempts", h.selfAttempt)
	ai.With(idem).Post("/api/learning/questions/{id}/grade", h.gradedAttempt)
	ai.Post("/api/learning/questions/{id}/answer", h.generate)
	r.Get("/api/learning/jd", h.listAnalyses)
	ai.With(idem).Post("/api/learning/jd", h.analyze)
	r.Get("/api/learning/jd/{id}", h.analysis)
}

func WriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, ErrInvalid):
		httputil.WriteError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": "))
	case errors.Is(err, ErrDuplicateTitle):
		httputil.WriteError(w, http.StatusConflict, "Another question already has this title.")
	case errors.Is(err, ErrTooMany):
		httputil.WriteError(w, http.StatusConflict, "You have reached the question limit. Delete some questions first.")
	case errors.Is(err, ErrDailyLimit):
		httputil.WriteError(w, http.StatusTooManyRequests, "You've reached today's limit for JD analyses. Please try again tomorrow.")
	case errors.Is(err, ErrAIUnavailable):
		httputil.WriteError(w, http.StatusServiceUnavailable, "AI is temporarily unavailable. Please try again later.")
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		httputil.WriteError(w, http.StatusServiceUnavailable, "AI response timed out. Please try again.")
	default:
		slog.Error("qbank: unhandled error", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
	}
}

func respond(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		WriteError(w, err)
		return
	}
	httputil.WriteJSON(w, status, v)
}

func orgOf(c *auth.Claims) *string {
	if c.OrgID == "" {
		return nil
	}
	return &c.OrgID
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if limit < 1 || limit > maxPageSize {
		limit = defaultPageSize
	}
	f := ListFilter{Topic: q.Get("topic"), Subject: q.Get("subject"), State: q.Get("state"), Importance: q.Get("importance"),
		Query: q.Get("q"), Starred: q.Get("starred") == "true", Limit: limit + 1, Offset: max(0, offset)}
	qs, err := h.Service.List(r.Context(), c.UserID, f)
	if err != nil {
		WriteError(w, err)
		return
	}
	more := len(qs) > limit
	if more {
		qs = qs[:limit]
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"questions": qs, "has_more": more})
}

func (h *Handler) save(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var in SaveInput
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	res, err := h.Service.Save(r.Context(), c.UserID, orgOf(c), in)
	status := http.StatusCreated
	if res.Duplicate {
		status = http.StatusOK
	}
	respond(w, status, res, err)
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	o, err := h.Service.Overview(r.Context(), c.UserID)
	respond(w, http.StatusOK, o, err)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	d, err := h.Service.Detail(r.Context(), c.UserID, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, d, err)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var p Patch
	if !httputil.DecodeJSON(w, r, &p) {
		return
	}
	q, err := h.Service.Update(r.Context(), c.UserID, chi.URLParam(r, "id"), p)
	respond(w, http.StatusOK, q, err)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.Service.Delete(r.Context(), c.UserID, chi.URLParam(r, "id")); err != nil {
		WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type attemptBody struct {
	Answer string  `json:"answer"`
	Code   *string `json:"code"`
	Score  *int    `json:"score"`
}

func (h *Handler) selfAttempt(w http.ResponseWriter, r *http.Request) {
	h.attempt(w, r, SourceSelf)
}

func (h *Handler) gradedAttempt(w http.ResponseWriter, r *http.Request) {
	h.attempt(w, r, SourceApp)
}

func (h *Handler) attempt(w http.ResponseWriter, r *http.Request, source string) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var body attemptBody
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	in := AttemptInput{Answer: body.Answer, Code: body.Code, Source: source}
	if source == SourceSelf {
		in.Score = body.Score
	}
	q, a, err := h.Service.Attempt(r.Context(), c.UserID, chi.URLParam(r, "id"), in)
	respond(w, http.StatusCreated, map[string]any{"question": q, "attempt": a}, err)
}

func (h *Handler) generate(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q, err := h.Service.GenerateAnswer(r.Context(), c.UserID, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, q, err)
}

func (h *Handler) listAnalyses(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	as, err := h.Service.Analyses(r.Context(), c.UserID)
	respond(w, http.StatusOK, map[string]any{"analyses": as}, err)
}

func (h *Handler) analyze(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var in JDInput
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	d, err := h.Service.AnalyzeJD(r.Context(), c.UserID, orgOf(c), in)
	respond(w, http.StatusCreated, d, err)
}

func (h *Handler) analysis(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	d, err := h.Service.Analysis(r.Context(), c.UserID, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, d, err)
}

func (h *Handler) duplicates(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	g, err := h.Service.Duplicates(r.Context(), c.UserID)
	respond(w, http.StatusOK, map[string]any{"groups": g}, err)
}

func (h *Handler) mergeDuplicates(w http.ResponseWriter, r *http.Request) {
	c, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	m, err := h.Service.MergeAllDuplicates(r.Context(), c.UserID)
	respond(w, http.StatusOK, m, err)
}

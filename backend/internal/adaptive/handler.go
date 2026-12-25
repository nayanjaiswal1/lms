package adaptive

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	HandlerRefresh = "adaptive.refresh"

	PermPaths    = "content.paths"
	PermSettings = "admin.manage_org"

	maxSkipTopics = 200
)

type Handler struct{ svc *Service }

func New(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r chi.Router, perms *authz.Service) {
	r.Get("/api/me/recommendations", h.today)
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, PermPaths))
		r.Get("/api/paths/{id}/placement", h.status)
		r.Post("/api/paths/{id}/placement", h.start)
		r.Post("/api/paths/{id}/placement/submit", h.submit)
		r.Post("/api/paths/{id}/placement/skip", h.skip)
		r.Put("/api/paths/{id}/adaptive", h.setAdaptive)
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, PermSettings))
		r.Get("/api/org/placement-settings", h.getSettings)
		r.Put("/api/org/placement-settings", h.putSettings)
	})
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:    {Status: http.StatusNotFound, Message: "Not found."},
	ErrNoQuestions: {Status: http.StatusConflict, Message: "There are not enough questions on this path's topics for a placement test yet."},
	ErrBadTopics:   {Status: http.StatusUnprocessableEntity, Message: "Some of these topics can't be skipped."},
}, "Something went wrong.", func(w http.ResponseWriter, err error) bool {
	var wait CooldownError
	if !errors.As(err, &wait) {
		return false
	}
	httputil.WriteError(w, http.StatusConflict, "You can take this test again on "+wait.Until.UTC().Format("2 January 2006")+".")
	return true
})

func respond(w http.ResponseWriter, data any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}

func (h *Handler) today(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	items, err := h.svc.Today(r.Context(), claims.OrgID, claims.UserID)
	respond(w, map[string]any{"items": items}, err)
}

func pathRequest(w http.ResponseWriter, r *http.Request) (*auth.Claims, string, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return nil, "", false
	}
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		writeErr(w, ErrNotFound)
		return nil, "", false
	}
	return claims, id, true
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := pathRequest(w, r)
	if !ok {
		return
	}
	st, err := h.svc.Status(r.Context(), claims.OrgID, claims.UserID, id)
	respond(w, st, err)
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := pathRequest(w, r)
	if !ok {
		return
	}
	qs, err := h.svc.Start(r.Context(), claims.OrgID, claims.UserID, id)
	respond(w, map[string]any{"questions": qs}, err)
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := pathRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		Answers map[string][]string `json:"answers"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	st, err := h.svc.Submit(r.Context(), claims.OrgID, claims.UserID, id, req.Answers)
	respond(w, st, err)
}

func (h *Handler) skip(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := pathRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		TopicTags []string `json:"topic_tags"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.TopicTags) == 0 || len(req.TopicTags) > maxSkipTopics {
		writeErr(w, ErrBadTopics)
		return
	}
	st, err := h.svc.Skip(r.Context(), claims.OrgID, claims.UserID, id, req.TopicTags)
	respond(w, st, err)
}

func (h *Handler) setAdaptive(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := pathRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		Adaptive bool `json:"adaptive"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	err := h.svc.SetAdaptive(r.Context(), claims.UserID, id, req.Adaptive)
	respond(w, map[string]bool{"adaptive": req.Adaptive}, err)
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	st, err := h.svc.Settings(r.Context(), claims.OrgID)
	respond(w, st, err)
}

func (h *Handler) putSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req Settings
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := req.Validate(); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	respond(w, req, h.svc.SaveSettings(r.Context(), claims.OrgID, req))
}

type RefreshHandler struct{ svc *Service }

func NewRefreshHandler(svc *Service) *RefreshHandler { return &RefreshHandler{svc: svc} }

func (h *RefreshHandler) Handle(ctx context.Context, _ jobs.Job) error {
	n, err := h.svc.RefreshActive(ctx)
	slog.InfoContext(ctx, "adaptive: recommendations refreshed", "learners", n)
	return err
}

package aidraft

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	callsPerHour = 30
	callTimeout  = 100 * time.Second
)

var kindPermission = map[string]string{
	KindQuestions: "assessments.manage_questions",
	KindCoding:    "assessments.manage_questions",
	KindOutline:   "courses.create",
	KindLab:       "labauthor.compose",
}

type Handler struct {
	svc     *Service
	perms   *authz.Service
	limiter *ratelimit.Limiter
}

func New(svc *Service, perms *authz.Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, perms: perms, limiter: limiter}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/ai-drafts", func(r chi.Router) {
		r.Use(authz.RequireAnyPermission(h.perms, "assessments.manage_questions", "courses.create", "labauthor.compose"))
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Get("/status", func(w http.ResponseWriter, _ *http.Request) {
			httputil.WriteJSON(w, http.StatusOK, map[string]bool{"available": h.svc.ai.Available()})
		})
		r.Get("/{id}", h.one(false, func(ctx context.Context, c *auth.Claims, id string, _ input) (Draft, error) {
			return h.svc.Get(ctx, c.OrgID, c.UserID, id)
		}))
		r.Put("/{id}", h.one(true, func(ctx context.Context, c *auth.Claims, id string, in input) (Draft, error) {
			return h.svc.Edit(ctx, c.OrgID, c.UserID, id, in.Content)
		}))
		r.Post("/{id}/refine", h.one(true, func(ctx context.Context, c *auth.Claims, id string, in input) (Draft, error) {
			return h.svc.Refine(ctx, c.OrgID, c.UserID, id, in.Instructions)
		}))
		r.Post("/{id}/undo", h.one(true, func(ctx context.Context, c *auth.Claims, id string, _ input) (Draft, error) {
			return h.svc.Undo(ctx, c.OrgID, c.UserID, id)
		}))
		r.Post("/{id}/publish", h.publish)
		r.Delete("/{id}", h.remove)
		r.Get("/{id}/lab.zip", h.archive)
	})
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:              {Status: http.StatusNotFound, Message: "Draft not found."},
	ErrPublished:             {Status: http.StatusConflict, Message: "This draft changed or is already published. Reload the page."},
	ErrFlagged:               {Status: http.StatusConflict, Message: "The safety check flagged this draft. Read it and confirm before you publish."},
	ErrUnverified:            {Status: http.StatusConflict, Message: "The solution was not proven against its test cases. Fix it or confirm before you publish."},
	ErrNoUndo:                {Status: http.StatusConflict, Message: "There is no earlier version."},
	ErrUnavailable:           {Status: http.StatusServiceUnavailable, Message: "AI features are not configured."},
	ErrBadOutput:             {Status: http.StatusBadGateway, Message: "The AI answer was incomplete, so nothing was saved. Please try again."},
	context.DeadlineExceeded: {Status: http.StatusServiceUnavailable, Message: "The AI took too long. Please try again."},
}, "The AI service is unavailable. Please try again.", func(w http.ResponseWriter, err error) bool {
	var f FieldError
	if !errors.As(err, &f) {
		return false
	}
	httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, f)
	return true
})

type input struct {
	Content        json.RawMessage `json:"content"`
	Instructions   string          `json:"instructions"`
	AcceptWarnings bool            `json:"accept_warnings"`
}

func (h *Handler) allowed(w http.ResponseWriter, r *http.Request, c *auth.Claims, kind string) bool {
	code, known := kindPermission[kind]
	if !known {
		writeErr(w, FieldError{"kind": "Choose what to draft."})
		return false
	}
	ok, err := h.perms.HasPermission(r.Context(), c.UserID, c.OrgID, code)
	if err != nil {
		writeErr(w, err)
		return false
	}
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "You do not have permission to do this.")
	}
	return ok
}

func (h *Handler) spend(w http.ResponseWriter, r *http.Request, c *auth.Claims) bool {
	ok, wait := h.limiter.Allow(r.Context(), "rl:aidraft:"+c.UserID, callsPerHour, time.Hour)
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "You reached the hourly limit for AI drafts. Please try again later.")
	}
	return ok
}

func (h *Handler) draft(w http.ResponseWriter, r *http.Request) (*auth.Claims, Draft, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return nil, Draft{}, false
	}
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		writeErr(w, ErrNotFound)
		return nil, Draft{}, false
	}
	d, err := h.svc.Get(r.Context(), claims.OrgID, claims.UserID, id)
	if err != nil {
		writeErr(w, err)
		return nil, Draft{}, false
	}
	return claims, d, h.allowed(w, r, claims, d.Kind)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.svc.List(r.Context(), claims.OrgID, claims.UserID, p)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req Request
	if !httputil.DecodeJSON(w, r, &req) || !h.allowed(w, r, claims, req.Kind) || !h.spend(w, r, claims) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
	defer cancel()
	d, err := h.svc.Create(ctx, claims.OrgID, claims.UserID, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, d)
}

func (h *Handler) one(change bool, fn func(context.Context, *auth.Claims, string, input) (Draft, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, d, ok := h.draft(w, r)
		if !ok {
			return
		}
		var in input
		if change && (!httputil.DecodeJSON(w, r, &in) || !h.spend(w, r, claims)) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
		defer cancel()
		out, err := fn(ctx, claims, d.ID, in)
		if err != nil {
			writeErr(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, out)
	}
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	claims, d, ok := h.draft(w, r)
	if !ok {
		return
	}
	var in input
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	out, err := h.svc.Publish(r.Context(), claims.OrgID, claims.UserID, d.ID, in.AcceptWarnings)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	claims, d, ok := h.draft(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), claims.OrgID, claims.UserID, d.ID); err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	claims, d, ok := h.draft(w, r)
	if !ok {
		return
	}
	body, err := h.svc.LabArchive(r.Context(), claims.OrgID, claims.UserID, d.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="lab-draft.zip"`)
	_, _ = w.Write(body)
}

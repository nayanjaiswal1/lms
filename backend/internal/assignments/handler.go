package assignments

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/ratelimit"
)

// Permission gates every admin route.
const Permission = "admin.manage_assignments"

// exportsPerHour bounds CSV exports per user: each one scans an assignment's recipients.
const exportsPerHour = 20

// Handler serves the assignment routes.
type Handler struct {
	svc     *Service
	limiter *ratelimit.Limiter
}

// NewHandler builds the handler.
func NewHandler(svc *Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, limiter: limiter}
}

// RegisterRoutes mounts /api/org/assignments (admin) and /api/me/assignments (any signed-in learner).
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Route("/api/org/assignments", func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, Permission))
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Get("/options", h.options)
		r.Get("/{id}", h.get)
		r.Put("/{id}", h.update)
		r.Delete("/{id}", h.remove)
		r.Get("/{id}/recipients", h.recipients)
		r.Get("/{id}/export.csv", h.exportCSV)
	})
	// Any member sees their own assignments; the query only reads rows for the caller in their org.
	r.Get("/api/me/assignments", h.mine)
}

type scheduleBody struct {
	DueAt            *time.Time `json:"due_at"`
	RemindDaysBefore *int       `json:"remind_days_before"`
}

type createBody struct {
	ContentType  string   `json:"content_type"`
	ContentID    string   `json:"content_id"`
	AssigneeType string   `json:"assignee_type"`
	AssigneeIDs  []string `json:"assignee_ids"`
	scheduleBody
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, ErrNotServable):
		httputil.WriteError(w, http.StatusConflict, "That course is not published yet, so learners cannot open it.")
	case errors.Is(err, ErrInvalid):
		httputil.WriteError(w, http.StatusBadRequest, errMessage(err))
	default:
		slog.Error("assignments: request failed", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not complete the request.")
	}
}

// errMessage is the text after "assignments: invalid: ".
func errMessage(err error) string {
	msg := err.Error()
	prefix := ErrInvalid.Error() + ": "
	if len(msg) > len(prefix) && msg[:len(prefix)] == prefix {
		return msg[len(prefix):]
	}
	return "Invalid request."
}

func validUUIDs(ids ...string) bool {
	for _, id := range ids {
		if _, err := uuid.Parse(id); err != nil {
			return false
		}
	}
	return true
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	page, err := h.svc.List(r.Context(), claims.OrgID, p)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) options(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Options(r.Context(), claims.OrgID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, o)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var body createBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}
	if !validUUIDs(append([]string{body.ContentID}, body.AssigneeIDs...)...) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid id.")
		return
	}
	ids, err := h.svc.Create(r.Context(), claims.OrgID, claims.UserID, CreateInput{
		ContentType: body.ContentType, ContentID: body.ContentID, AssigneeType: body.AssigneeType,
		AssigneeIDs: body.AssigneeIDs, DueAt: body.DueAt, RemindDaysBefore: body.RemindDaysBefore,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"ids": ids})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if !validUUIDs(id) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid id.")
		return
	}
	a, err := h.svc.Get(r.Context(), claims.OrgID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, a)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	var body scheduleBody
	if !validUUIDs(id) || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&body) != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	remind := DefaultRemindDays
	if body.RemindDaysBefore != nil {
		remind = *body.RemindDaysBefore
	}
	if err := h.svc.Update(r.Context(), claims.OrgID, id, body.DueAt, remind); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if !validUUIDs(id) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid id.")
		return
	}
	if err := h.svc.Delete(r.Context(), claims.OrgID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) recipients(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil || !validUUIDs(id) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	page, err := h.svc.Recipients(r.Context(), claims.OrgID, id, p)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) exportCSV(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if !validUUIDs(id) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid id.")
		return
	}
	// Checked before any byte is written: a streamed 200 cannot be un-sent.
	if allowed, retry := h.limiter.Allow(r.Context(), "rl:assignments:export:"+claims.UserID, exportsPerHour, time.Hour); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retry)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many exports. Please try again later.")
		return
	}
	if _, err := h.svc.Get(r.Context(), claims.OrgID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="assignment-%s.csv"`, time.Now().UTC().Format(time.DateOnly)))
	if err := h.svc.ExportCSV(r.Context(), claims.OrgID, id, w); err != nil {
		slog.ErrorContext(r.Context(), "assignments: csv export failed mid-stream", "org_id", claims.OrgID, "error", err)
	}
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	items, err := h.svc.MyAssignments(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

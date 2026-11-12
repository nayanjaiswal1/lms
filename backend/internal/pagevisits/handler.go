package pagevisits

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

type Handler struct {
	repo *Repo
}

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNoVisits:     {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"visits": "is required"}},
	ErrTooManyItems: {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"visits": "must not exceed 20 items"}},
	ErrBadPath:      {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"path": "must be an app page path"}},
	ErrBadCount:     {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"count": "must be between 1 and 100"}},
}, "Something went wrong.")

// Record handles POST /api/me/page-visits
func (h *Handler) Record(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req RecordRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		writeDomainError(w, err)
		return
	}
	if err := h.repo.Record(r.Context(), claims.UserID, req.Visits); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// List handles GET /api/me/page-visits
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	lists, err := h.repo.Lists(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, lists)
}

// Router wires the pagevisits domain into the main chi router.
type Router struct {
	handler *Handler
}

func New(pool *pgxpool.Pool) *Router {
	return &Router{handler: &Handler{repo: NewRepo(pool)}}
}

// RegisterRoutes mounts the endpoints under the caller's authenticated group (requireAuth + requireCSRF already applied).
func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Post("/api/me/page-visits", rt.handler.Record)
	r.Get("/api/me/page-visits", rt.handler.List)
}

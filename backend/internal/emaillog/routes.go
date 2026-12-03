package emaillog

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
)

const searchMax = 200

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:       {Status: http.StatusNotFound, Message: "Not found."},
	ErrNotResendable:  {Status: http.StatusConflict, Message: "Only a failed email can be resent."},
	ErrAlreadyBlocked: {Status: http.StatusConflict, Message: "That address is already suppressed."},
}, "Something went wrong.")

// Router mounts the platform staff email endpoints.
type Router struct {
	pool *pgxpool.Pool
	log  *Log
}

func NewRouter(pool *pgxpool.Pool, log *Log) *Router { return &Router{pool: pool, log: log} }

// RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
// authenticated group (RequireAuth + RequireCSRF). Platform staff only.
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/platform/email", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))
		r.Get("/log", rt.list)
		r.Post("/log/{id}/resend", rt.resend)
		r.Get("/suppressions", rt.listSuppressions)
		r.Post("/suppressions", rt.addSuppression)
		r.Delete("/suppressions/{id}", rt.removeSuppression)
	})
}

func (rt *Router) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, err := pagination.ParseParams(q)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	f := Filter{Search: q.Get("search"), Status: q.Get("status"), Category: q.Get("category")}
	switch {
	case len(f.Search) > searchMax:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"search": "Search is too long."})
		return
	case f.Status != "" && !ValidStatus[f.Status]:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Unknown status."})
		return
	case f.Category != "" && !ValidCategory[f.Category]:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"category": "Unknown category."})
		return
	}
	page, err := rt.log.List(r.Context(), p, f)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (rt *Router) resend(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if err := rt.log.Resend(r.Context(), claims.UserID, chi.URLParam(r, "id")); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": StatusQueued})
}

func (rt *Router) listSuppressions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, err := pagination.ParseParams(q)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	if len(q.Get("search")) > searchMax {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"search": "Search is too long."})
		return
	}
	page, err := rt.log.ListSuppressions(r.Context(), p, q.Get("search"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (rt *Router) addSuppression(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var req struct {
		Email string `json:"email"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	s, err := rt.log.AddSuppression(r.Context(), claims.UserID, req.Email)
	if errors.Is(err, ErrInvalidAddress) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"email": "Enter a valid email address."})
		return
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, s)
}

func (rt *Router) removeSuppression(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if err := rt.log.RemoveSuppression(r.Context(), claims.UserID, chi.URLParam(r, "id")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

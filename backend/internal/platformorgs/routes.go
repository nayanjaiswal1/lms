package platformorgs

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
)

const (
	reasonMax = 500
	searchMax = 100
)

// validStatuses are the org statuses the list may filter on.
var validStatuses = map[string]bool{
	"pending_verification": true, "onboarding": true, "active": true, "suspended": true, "archived": true,
}

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:        {Status: http.StatusNotFound, Message: "Organization not found."},
	ErrAlreadyArchived: {Status: http.StatusConflict, Message: "That organization is pending deletion. Restore it first."},
	ErrNotMember:       {Status: http.StatusUnprocessableEntity, Message: "The new owner must be an active member of the organization."},
	ErrAlreadyOwner:    {Status: http.StatusConflict, Message: "That member is already the organization's only owner."},
	ErrOrgHeld:         {Status: http.StatusConflict, Message: "Restore the organization before transferring ownership."},
}, "Something went wrong.")

// Router mounts the owner-only org management endpoints.
type Router struct {
	pool *pgxpool.Pool
	svc  *Service
}

func NewRouter(pool *pgxpool.Pool, svc *Service) *Router { return &Router{pool: pool, svc: svc} }

// RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
// authenticated group (RequireAuth + RequireCSRF).
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/platform/orgs", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/", rt.list)
		r.Route("/{orgID}", func(r chi.Router) {
			r.Get("/", rt.get)
			r.Post("/suspend", rt.suspend)
			r.Post("/restore", rt.restore)
			r.Post("/transfer-ownership", rt.transfer)
			r.Post("/delete", rt.remove)
		})
	})
}

func (rt *Router) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, err := pagination.ParseParams(q)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	f := ListFilter{Search: q.Get("search"), Status: q.Get("status"), Tier: q.Get("tier")}
	if len(f.Search) > searchMax {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"search": "Search is too long."})
		return
	}
	if f.Status != "" && !validStatuses[f.Status] {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Unknown status."})
		return
	}
	page, err := rt.svc.List(r.Context(), p, f)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// target validates the {orgID} path segment and the caller's claims.
func target(w http.ResponseWriter, r *http.Request) (actorID, orgID string, ok bool) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return "", "", false
	}
	orgID = chi.URLParam(r, "orgID")
	if _, err := uuid.Parse(orgID); err != nil {
		writeDomainError(w, ErrNotFound)
		return "", "", false
	}
	return claims.UserID, orgID, true
}

func (rt *Router) get(w http.ResponseWriter, r *http.Request) {
	_, orgID, ok := target(w, r)
	if !ok {
		return
	}
	d, err := rt.svc.Get(r.Context(), orgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}

// reasonBody decodes {"reason": "..."} and enforces the length cap.
func reasonBody(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return "", false
	}
	if len(req.Reason) > reasonMax {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reason": "Keep the reason under 500 characters."})
		return "", false
	}
	return req.Reason, true
}

func (rt *Router) suspend(w http.ResponseWriter, r *http.Request) {
	actorID, orgID, ok := target(w, r)
	if !ok {
		return
	}
	reason, ok := reasonBody(w, r)
	if !ok {
		return
	}
	if err := rt.svc.Suspend(r.Context(), actorID, orgID, reason); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (rt *Router) restore(w http.ResponseWriter, r *http.Request) {
	actorID, orgID, ok := target(w, r)
	if !ok {
		return
	}
	if err := rt.svc.Restore(r.Context(), actorID, orgID); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (rt *Router) transfer(w http.ResponseWriter, r *http.Request) {
	actorID, orgID, ok := target(w, r)
	if !ok {
		return
	}
	var req struct {
		UserID string `json:"user_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if _, err := uuid.Parse(req.UserID); err != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"user_id": "Choose a member."})
		return
	}
	if err := rt.svc.TransferOwnership(r.Context(), actorID, orgID, req.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (rt *Router) remove(w http.ResponseWriter, r *http.Request) {
	actorID, orgID, ok := target(w, r)
	if !ok {
		return
	}
	reason, ok := reasonBody(w, r)
	if !ok {
		return
	}
	deleteAfter, err := rt.svc.ScheduleDeletion(r.Context(), actorID, orgID, reason)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"delete_after": deleteAfter})
}

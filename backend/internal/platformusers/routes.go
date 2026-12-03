package platformusers

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
)

const reasonMax = 500

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:        {Status: http.StatusNotFound, Message: "User not found."},
	ErrSelf:            {Status: http.StatusForbidden, Message: "You cannot do that to your own account."},
	ErrOwner:           {Status: http.StatusForbidden, Message: "The platform owner's account cannot be changed here."},
	ErrNoMFA:           {Status: http.StatusConflict, Message: "That user has no authenticator app set up."},
	ErrNoPasskey:       {Status: http.StatusNotFound, Message: "Passkey not found."},
	ErrAlreadyVerified: {Status: http.StatusConflict, Message: "That user has already verified their email."},
	ErrNotActive:       {Status: http.StatusConflict, Message: "That account is not active."},
	ErrBadStatus:       {Status: http.StatusUnprocessableEntity, Message: "Status must be active or suspended."},
}, "Something went wrong.")

// Router mounts the owner-only user support endpoints.
type Router struct {
	pool *pgxpool.Pool
	svc  *Service
}

func NewRouter(pool *pgxpool.Pool, svc *Service) *Router { return &Router{pool: pool, svc: svc} }

// RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
// authenticated group (RequireAuth + RequireCSRF).
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/platform/users", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/erased", rt.erased)
		r.Route("/{userID}", func(r chi.Router) {
			r.Get("/", rt.get)
			r.Post("/status", rt.setStatus)
			r.Post("/mfa/reset", rt.act(rt.svc.ResetMFA))
			r.Post("/sessions/revoke", rt.act(rt.svc.RevokeSessions))
			r.Post("/resend-verification", rt.act(rt.svc.ResendVerification))
			r.Delete("/passkeys/{credentialID}", rt.removePasskey)
		})
	})
}

// target validates the {userID} path segment and the caller's claims.
func target(w http.ResponseWriter, r *http.Request) (actorID, userID string, ok bool) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return "", "", false
	}
	userID = chi.URLParam(r, "userID")
	if _, err := uuid.Parse(userID); err != nil {
		writeDomainError(w, ErrNotFound)
		return "", "", false
	}
	return claims.UserID, userID, true
}

func (rt *Router) get(w http.ResponseWriter, r *http.Request) {
	_, userID, ok := target(w, r)
	if !ok {
		return
	}
	d, err := rt.svc.Get(r.Context(), userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}

func (rt *Router) setStatus(w http.ResponseWriter, r *http.Request) {
	actorID, userID, ok := target(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Reason) > reasonMax {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reason": "Keep the reason under 500 characters."})
		return
	}
	if err := rt.svc.SetStatus(r.Context(), actorID, userID, req.Status, req.Reason); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

// act adapts a body-less action to a handler.
func (rt *Router) act(fn func(ctx context.Context, actorID, targetID string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorID, userID, ok := target(w, r)
		if !ok {
			return
		}
		if err := fn(r.Context(), actorID, userID); err != nil {
			writeDomainError(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func (rt *Router) removePasskey(w http.ResponseWriter, r *http.Request) {
	actorID, userID, ok := target(w, r)
	if !ok {
		return
	}
	credID := chi.URLParam(r, "credentialID")
	if _, err := uuid.Parse(credID); err != nil {
		writeDomainError(w, ErrNoPasskey)
		return
	}
	if err := rt.svc.RemovePasskey(r.Context(), actorID, userID, credID); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (rt *Router) erased(w http.ResponseWriter, r *http.Request) {
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	page, err := rt.svc.ListErased(r.Context(), p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// Package impersonationapi mounts the HTTP endpoints of the read-only "view as
// user" feature. It lives apart from package impersonation because the auth
// middleware imports that store, and these routes import the middleware.
package impersonationapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/impersonation"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
)

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	impersonation.ErrNotFound:    {Status: http.StatusNotFound, Message: "User not found."},
	impersonation.ErrSelf:        {Status: http.StatusForbidden, Message: "You cannot view your own account."},
	impersonation.ErrStaffTarget: {Status: http.StatusForbidden, Message: "Platform staff accounts cannot be viewed."},
	impersonation.ErrErased:      {Status: http.StatusConflict, Message: "That account has been erased."},
}, "Something went wrong.")

// Router mounts the view-as endpoints.
type Router struct {
	cfg   *config.Config
	pool  *pgxpool.Pool
	store *impersonation.Store
}

func NewRouter(cfg *config.Config, pool *pgxpool.Pool, store *impersonation.Store) *Router {
	return &Router{cfg: cfg, pool: pool, store: store}
}

// RegisterRoutes mounts the endpoints. Caller must already be inside an
// authenticated group (RequireAuth + RequireCSRF).
func (rt *Router) RegisterRoutes(r chi.Router) {
	r.With(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin)).
		Post("/api/admin/platform/users/{userID}/view-as", rt.start)
	r.Post(impersonation.EndPath, rt.end)
	r.Get("/api/auth/view-as/history", rt.history)
}

func (rt *Router) start(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	targetID := chi.URLParam(r, "userID")
	if _, err := uuid.Parse(targetID); err != nil {
		writeDomainError(w, impersonation.ErrNotFound)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	sess, err := rt.store.Start(r.Context(), claims.UserID, targetID, req.Reason)
	switch {
	case err == nil:
	case isReasonError(err):
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reason": reasonMessage(err)})
		return
	default:
		writeDomainError(w, err)
		return
	}
	rt.setCookie(w, sess.ID, int(impersonation.TTL.Seconds()))
	httputil.WriteJSON(w, http.StatusOK, sess)
}

// end closes the caller's session named by the cookie and always clears it, so
// a stale or already-ended cookie never leaves the browser stuck in the view.
func (rt *Router) end(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	actorID := claims.UserID
	if claims.ViewAs != nil {
		actorID = claims.ViewAs.ActorID
	}
	if c, err := r.Cookie(impersonation.CookieName); err == nil {
		if _, err := uuid.Parse(c.Value); err == nil {
			if err := rt.store.End(r.Context(), actorID, c.Value); err != nil && !errors.Is(err, impersonation.ErrNoSession) {
				writeDomainError(w, err)
				return
			}
		}
	}
	rt.setCookie(w, "", -1)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// history lists past views of the caller's own account.
func (rt *Router) history(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	items, err := rt.store.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (rt *Router) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     impersonation.CookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   rt.cfg.IsProd(),
	})
}

func isReasonError(err error) bool {
	return errors.Is(err, impersonation.ErrReason) || errors.Is(err, impersonation.ErrReasonLength)
}

func reasonMessage(err error) string {
	if errors.Is(err, impersonation.ErrReasonLength) {
		return "Keep the reason under 500 characters."
	}
	return "Give a reason for viewing this account."
}

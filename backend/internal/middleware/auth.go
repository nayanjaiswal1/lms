package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/session"
)

// ReadOnlyViewMessage is the 403 body for a write attempted while a platform
// owner is viewing an account.
const ReadOnlyViewMessage = "You are viewing this account read-only. Exit the view to make changes."

// AccountHeader is sent by browser clients with the id of the account the page
// was rendered for. A mismatch means the browser switched accounts in another
// tab, so a stale tab must not act as the new account.
const AccountHeader = "X-Account-Id"

// AccountMismatchMessage is the 409 body for an AccountHeader mismatch.
const AccountMismatchMessage = "You switched accounts in another tab. Reload this page."

// lastActiveTouchTimeout bounds the background last_active_at write.
const lastActiveTouchTimeout = 5 * time.Second

// validateSession runs the cookie → JWT → JTI-block → session-version →
// session-family checks
// shared by RequireAuth and OptionalAuth. Returns the validated claims, or an
// error describing which check failed (never written to the response here —
// callers decide whether that's fatal).
func validateSession(r *http.Request, cfg *config.Config, cache *session.Cache) (*auth.Claims, error) {
	cookie, err := r.Cookie("access_token")
	if err != nil {
		return nil, fmt.Errorf("no access_token cookie: %w", err)
	}

	claims, err := auth.ParseToken(cfg, cookie.Value)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired token: %w", err)
	}

	if err := cache.CheckSession(r.Context(), claims.ID, claims.UserID, claims.SessionID, claims.SessionVersion); err != nil {
		return nil, fmt.Errorf("session revoked: %w", err)
	}

	return claims, nil
}

// RequireAuth validates the access_token cookie and injects Claims into ctx.
// Checks (in order): cookie present → JWT valid → JTI not blocked →
// session_version matches DB value → the token's session is not revoked.
// Returns 401 on any failure.
//
// Also touches users.last_active_at — the WHERE clause skips the write
// unless the stored value is stale by more than 5 minutes, so a user
// clicking around the app doesn't turn every request into a write. Best
// effort: a failed touch is logged but never fails the request, since
// presence tracking isn't worth rejecting an otherwise-valid session over.
//
// When the request also carries a live view_as cookie owned by the caller (a
// platform owner viewing an ordinary account), the claims are swapped for the
// viewed account's and every request that is not a safe method is refused with
// 403, except the one that ends the view.
func RequireAuth(cfg *config.Config, cache *session.Cache, pool *pgxpool.Pool, viewAs *impersonation.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := validateSession(r, cfg, cache)
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}

			viewing, err := applyViewAs(r, cfg, viewAs, claims)
			if err != nil {
				slog.ErrorContext(r.Context(), "RequireAuth: view-as lookup failed", "user_id", claims.UserID, "err", err)
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify the account view.")
				return
			}
			if viewing && !impersonation.SafeMethod(r.Method) && r.URL.Path != impersonation.EndPath {
				httputil.WriteError(w, http.StatusForbidden, ReadOnlyViewMessage)
				return
			}

			if id := r.Header.Get(AccountHeader); id != "" && id != claims.UserID {
				httputil.WriteError(w, http.StatusConflict, AccountMismatchMessage)
				return
			}

			// Viewing must not make the viewed user look active.
			if !viewing {
				go touchLastActive(r.Context(), pool, claims.UserID)
			}

			ctx := auth.SetClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// applyViewAs rewrites claims in place to the viewed account when the request
// carries a live view_as cookie of this caller; a missing, foreign, ended or
// expired cookie is ignored and the caller stays themselves.
func applyViewAs(r *http.Request, cfg *config.Config, store *impersonation.Store, claims *auth.Claims) (bool, error) {
	c, err := r.Cookie(impersonation.CookieName)
	if err != nil || c.Value == "" || store == nil {
		return false, nil
	}
	a, err := store.Lookup(r.Context(), claims.UserID, c.Value, cfg.DefaultOrgID)
	if err != nil || a == nil {
		return false, err
	}
	claims.ViewAs = &auth.ViewAs{SessionID: a.ID, ActorID: a.ActorID, Reason: a.Reason, ExpiresAt: a.ExpiresAt}
	claims.UserID = a.TargetID
	claims.OrgID = a.TargetOrgID
	claims.OrgRole = a.TargetOrgRole
	return true, nil
}

// touchLastActive stamps users.last_active_at off the request path. Presence
// tracking must not add a DB round trip to every authenticated call;
// WithoutCancel keeps the write alive after the response is sent and the
// timeout bounds it.
func touchLastActive(reqCtx context.Context, pool *pgxpool.Pool, userID string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(reqCtx), lastActiveTouchTimeout)
	defer cancel()
	if _, err := pool.Exec(ctx,
		`UPDATE users SET last_active_at = now()
		 WHERE id = $1 AND (last_active_at IS NULL OR last_active_at < now() - interval '5 minutes')`,
		userID,
	); err != nil {
		slog.ErrorContext(ctx, "RequireAuth: failed to touch last_active_at", "user_id", userID, "err", err)
	}
}

// OptionalAuth validates the access_token cookie the same way RequireAuth
// does, but never rejects the request — a missing, invalid, or revoked
// cookie just means the request proceeds with no Claims in ctx. For routes
// that serve both an owner's full view and a public read-only view from the
// same URL (e.g. a roadmap that's either yours or shared is_public), so the
// handler itself branches on auth.GetClaims instead of the URL carrying a
// separate "public" path.
func OptionalAuth(cfg *config.Config, cache *session.Cache) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := validateSession(r, cfg, cache)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			ctx := auth.SetClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

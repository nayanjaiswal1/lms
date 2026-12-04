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
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
)

const ReadOnlyViewMessage = "You are viewing this account read-only. Exit the view to make changes."

const AccountHeader = "X-Account-Id"

const AccountMismatchMessage = "You switched accounts in another tab. Reload this page."

const lastActiveTouchTimeout = 5 * time.Second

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

			if !viewing {
				go touchLastActive(r.Context(), pool, claims.UserID)
			}

			ctx := auth.SetClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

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

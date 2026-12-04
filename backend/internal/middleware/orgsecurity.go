package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	kitmw "github.com/nayanjaiswal1/kit/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
)

// orgSecurityExempt are the paths a user blocked by their org's policy still
// needs: to see who they are, sign out, set up MFA, manage their own sessions,
// or leave for another org. Everything else in the org is refused.
func orgSecurityExempt(path string) bool {
	return path == "/api/me" || path == "/api/orgs/switch" || strings.HasPrefix(path, "/api/auth/")
}

// RequireOrgSecurity enforces the active org's security policy on every
// request: the IP allowlist, required MFA once its grace period is over, and the
// session's maximum lifetime and idle timeout. It runs after RequireAuth, keyed
// on the org the token is scoped to, so switching org switches the policy; the
// switch handler applies the target org's access rules before it moves anyone.
// A platform staff member viewing an account is not bound by that org's policy.
func RequireOrgSecurity(store *orgpolicy.Store, cache *session.Cache, pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok || claims.OrgID == "" || claims.ViewAs != nil {
				next.ServeHTTP(w, r)
				return
			}
			ctx := r.Context()
			p, err := store.Get(ctx, claims.OrgID)
			if err != nil {
				slog.ErrorContext(ctx, "RequireOrgSecurity: load policy", "org_id", claims.OrgID, "err", err)
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify organization security policy.")
				return
			}
			if p.None() {
				next.ServeHTTP(w, r)
				return
			}

			// Session limits first, and on exempt paths too: an expired session
			// must end, not linger because it hit /api/me.
			if claims.SessionID != "" && (p.SessionMaxMin != nil || p.SessionIdleMin != nil) {
				now := time.Now()
				started, seen, err := store.SessionTimes(ctx, claims.SessionID, now)
				if err != nil {
					slog.ErrorContext(ctx, "RequireOrgSecurity: session times", "user_id", claims.UserID, "err", err)
					httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify organization security policy.")
					return
				}
				if p.SessionExpired(started, seen, now) {
					endSession(r, pool, cache, claims.UserID, claims.SessionID)
					httputil.WriteErrorCode(w, http.StatusUnauthorized, orgpolicy.CodeSessionExpired, orgpolicy.Message(orgpolicy.CodeSessionExpired))
					return
				}
			}

			if orgSecurityExempt(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			code, err := orgpolicy.CheckAccess(ctx, pool, p, claims.UserID, kitmw.ClientIP(r), time.Now())
			if err != nil {
				slog.ErrorContext(ctx, "RequireOrgSecurity: check access", "user_id", claims.UserID, "err", err)
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify organization security policy.")
				return
			}
			if code != "" {
				httputil.WriteErrorCode(w, http.StatusForbidden, code, orgpolicy.Message(code))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// endSession revokes one session family and tells every replica. Best effort:
// the request is refused either way, and a failure here is retried by the next.
func endSession(r *http.Request, pool *pgxpool.Pool, cache *session.Cache, userID, familyID string) {
	ctx := r.Context()
	tx, err := pool.Begin(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "RequireOrgSecurity: end session begin", "err", err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	revoked, err := session.RevokeFamilies(ctx, tx, userID, []string{familyID})
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		slog.ErrorContext(ctx, "RequireOrgSecurity: end session", "user_id", userID, "err", err)
		return
	}
	cache.EndFamilies(ctx, revoked...)
}

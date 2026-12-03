package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/mindforge/backend/internal/session"
)

// maintenanceExempt are the write paths that keep working in maintenance mode:
// signing in (password, MFA step and forced enrolment, passkey, social),
// refreshing, switching and signing out of sessions (staff must be able to log
// in, and anyone may leave), ending a view-as, the browser error report, and
// machine callers (payment and GitLab webhooks, OAuth and MCP, whose POSTs are
// mostly reads) authenticated by their own credentials. Account changes under
// /api/auth (register, verify, password reset or change, MFA and passkey setup)
// are writes like any other and pause too.
// ponytail: MCP tool calls that write are not blocked; ceiling is per-tool
// write gating inside internal/mcp.
var maintenanceExempt = []string{
	"/api/auth/login", "/api/auth/mfa/verify", "/api/auth/mfa/enroll/", "/api/auth/webauthn/login/",
	"/api/auth/social/exchange", "/api/auth/refresh", "/api/auth/logout", "/api/auth/sessions/",
	"/api/auth/accounts/", impersonation.EndPath,
	"/api/client-errors", "/api/payments/webhooks/", "/api/gitlab/webhook", "/oauth/", "/mcp",
}

// Maintenance makes the API read-only while the platform maintenance switch is
// on: every non-safe request gets 503 with the staff-written message, except
// the exempt paths above and callers who are platform staff. It runs before
// the auth groups, so it resolves the session itself; a request with no valid
// session is not staff and is refused like any other writer. The switch is a
// primary-key lookup, read only for writes; if it cannot be read the request
// goes through, since a settings outage must not take the whole API down.
func Maintenance(cfg *config.Config, cache *session.Cache, pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if impersonation.SafeMethod(r.Method) || maintenancePathExempt(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			m, err := platformsettings.MaintenanceOn(r.Context(), pool)
			if err != nil {
				slog.ErrorContext(r.Context(), "Maintenance: switch lookup failed, letting the request through", "err", err)
				next.ServeHTTP(w, r)
				return
			}
			if !m.Enabled {
				next.ServeHTTP(w, r)
				return
			}
			if claims, err := validateSession(r, cfg, cache); err == nil && IsPlatformStaff(r.Context(), pool, claims.UserID) {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Retry-After", "300")
			httputil.WriteError(w, http.StatusServiceUnavailable, m.Message)
		})
	}
}

func maintenancePathExempt(path string) bool {
	for _, p := range maintenanceExempt {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

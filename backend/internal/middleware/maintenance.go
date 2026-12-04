package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
)

var maintenanceExempt = []string{
	"/api/auth/login", "/api/auth/mfa/verify", "/api/auth/mfa/enroll/", "/api/auth/webauthn/login/",
	"/api/auth/social/exchange", "/api/auth/refresh", "/api/auth/logout", "/api/auth/sessions/",
	"/api/auth/accounts/", impersonation.EndPath,
	"/api/client-errors", "/api/payments/webhooks/", "/api/gitlab/webhook", "/oauth/", "/mcp",
}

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

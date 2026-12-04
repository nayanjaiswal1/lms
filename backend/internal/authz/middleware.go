package authz

import (
	"context"
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
)

type permCheck func(ctx context.Context, userID, orgID string, codes ...string) (bool, error)

func RequirePermission(svc *Service, codes ...string) func(http.Handler) http.Handler {
	return guard(svc.HasAllPermissions, codes)
}

func RequireAnyPermission(svc *Service, codes ...string) func(http.Handler) http.Handler {
	return guard(svc.HasAnyPermission, codes)
}

func RequireOrgCtxPermission(svc *Service, code string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			orgCtx, ok := middleware.GetOrgCtx(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
				return
			}
			allowed, err := svc.HasPermission(r.Context(), claims.UserID, orgCtx.OrgID, code)
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "permission check failed")
				return
			}
			if !allowed {
				httputil.WriteError(w, http.StatusForbidden, "insufficient permissions")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func guard(check permCheck, codes []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
				return
			}

			allowed, err := check(r.Context(), claims.UserID, claims.OrgID, codes...)

			if err == nil && allowed {
				if orgCtx, ok := middleware.GetOrgCtx(r.Context()); ok && orgCtx.OrgID != claims.OrgID {
					allowed, err = check(r.Context(), claims.UserID, orgCtx.OrgID, codes...)
				}
			}
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "permission check failed")
				return
			}
			if !allowed {
				httputil.WriteError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

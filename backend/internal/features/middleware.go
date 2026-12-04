package features

import (
	"context"
	"net/http"
	"slices"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

type resolveFunc func(ctx context.Context, userID, orgID string) (FeatureConfig, error)

func (s *Service) RequireFeature(key string) func(http.Handler) http.Handler {
	return requireFeature(s.Resolve, key)
}

func requireFeature(resolve resolveFunc, key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.RequireClaims(w, r)
			if !ok {
				return
			}
			cfg, err := resolve(r.Context(), claims.UserID, claims.OrgID)
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "Could not check feature access.")
				return
			}
			if !slices.Contains(cfg.Entitlements, key) {
				httputil.WriteError(w, http.StatusForbidden, "This feature is not available on your plan.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

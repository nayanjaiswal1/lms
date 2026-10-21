package features

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// resolveFunc is Service.Resolve's shape, so the gate can be tested without a DB.
type resolveFunc func(ctx context.Context, userID, orgID string) (FeatureConfig, error)

// Has reports whether key is in the caller's resolved entitlements: the same
// answer the UI uses to show or lock the feature (org toggle, pricing tier,
// per-member override and permission grants).
func (s *Service) Has(ctx context.Context, userID, orgID, key string) (bool, error) {
	cfg, err := s.Resolve(ctx, userID, orgID)
	if err != nil {
		return false, fmt.Errorf("features: has %s: %w", key, err)
	}
	return slices.Contains(cfg.Entitlements, key), nil
}

// RequireFeature rejects the request with 403 unless the caller is entitled to
// key. Mount it on a route group after auth middleware so a feature that is
// hidden or locked in the UI cannot be reached by calling the API directly.
//
// ponytail: resolves the full feature config per request (a handful of small
// reads); cache per (user, org) if a gated route becomes hot.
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

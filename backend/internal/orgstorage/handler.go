package orgstorage

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Standing struct {
	Key   string `json:"key"`
	Used  int64  `json:"used"`
	Limit *int64 `json:"limit"`
}

type Usage struct {
	TierID   string     `json:"tier_id"`
	TierName string     `json:"tier_name"`
	Usage    []Standing `json:"usage"`
}

func (l *Ledger) Usage(ctx context.Context, orgID string) (Usage, error) {
	tierID, tierName, err := l.ent.OrgTierInfo(ctx, orgID)
	if err != nil {
		return Usage{}, fmt.Errorf("orgstorage: usage: %w", err)
	}
	used, err := l.Used(ctx, orgID)
	if err != nil {
		return Usage{}, err
	}
	s := Standing{Key: entitlements.StorageQuotaKey, Used: used}
	if orgID != l.defaultOrgID {
		limit, found, err := l.ent.OrgQuotaLimit(ctx, orgID, entitlements.StorageQuotaKey)
		if err != nil {
			return Usage{}, fmt.Errorf("orgstorage: usage: %w", err)
		}
		if found {
			s.Limit = &limit
		}
	}
	return Usage{TierID: tierID, TierName: tierName, Usage: []Standing{s}}, nil
}

func WriteLimitError(w http.ResponseWriter, err error) bool {
	var le *LimitError
	if !errors.As(err, &le) {
		return false
	}
	httputil.WriteErrorCodeWithData(w, http.StatusRequestEntityTooLarge, LimitCode,
		"Your plan's storage limit is reached. Free up space or upgrade your plan.",
		map[string]any{"key": le.Key, "used": le.Used, "limit": le.Limit})
	return true
}

func RegisterRoutes(r chi.Router, l *Ledger, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, "admin.manage_org")).Get("/api/org/usage", func(w http.ResponseWriter, req *http.Request) {
		claims, ok := auth.RequireClaims(w, req)
		if !ok {
			return
		}
		u, err := l.Usage(req.Context(), claims.OrgID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load usage.")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, u)
	})
}

package auth

import (
	"context"
	"net/http"

	"github.com/mindforge/backend/internal/tenant"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/llm"
)

type contextKey int

const claimsKey contextKey = 0

func GetClaims(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(claimsKey).(*Claims)
	return c, ok
}

func RequireClaims(w http.ResponseWriter, r *http.Request) (*Claims, bool) {
	claims, ok := GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return nil, false
	}
	return claims, true
}

func SetClaims(ctx context.Context, claims *Claims) context.Context {
	return llm.WithOrg(tenant.WithOrg(context.WithValue(ctx, claimsKey, claims), claims.OrgID), claims.OrgID)
}

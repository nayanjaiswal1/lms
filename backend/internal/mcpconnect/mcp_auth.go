package mcpconnect

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/mindforge/backend/internal/ai"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

type contextKey int

const connectionContextKey contextKey = iota

type mcpIdentity struct {
	OrgID        string
	UserID       string
	ConnectionID string
	Scopes       map[string]bool
}

func (id mcpIdentity) hasScope(scope string) bool {
	return id.Scopes[scope]
}

func (rt *Router) setChallenge(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate",
		`Bearer realm="mindforge", resource_metadata="`+rt.cfg.MCPPublicURL+`/.well-known/oauth-protected-resource"`)
}

func (rt *Router) requireMCPAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(authHeader, "Bearer ")
		if !ok || token == "" {
			rt.setChallenge(w)
			writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "Missing or malformed bearer token.")
			return
		}

		conn, err := rt.repo.GetConnectionByAccessHash(r.Context(), authtoken.Hash(token))
		if err != nil {
			if errors.Is(err, ErrInvalidGrant) {
				rt.setChallenge(w)
				writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "Access token is invalid, expired, or revoked.")
				return
			}

			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Temporarily unable to verify the access token.")
			return
		}

		enabled, err := rt.repo.OrgAIConnectorEnabled(r.Context(), conn.OrgID)
		if err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Failed to check AI connector status.")
			return
		}
		if !enabled {
			writeOAuthError(w, http.StatusForbidden, "access_denied", "The AI Connector is turned off for your organization.")
			return
		}

		if rt.limiter != nil {
			if ok, wait := rt.limiter.Allow(r.Context(), "mcp:conn:"+conn.ID, rt.cfg.PublicRateLimitMax, rt.cfg.PublicRateLimitWindow); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
				writeOAuthError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests. Please try again later.")
				return
			}
		}

		scopeSet := make(map[string]bool, len(conn.Scopes))
		for _, s := range conn.Scopes {
			scopeSet[s] = true
		}
		ctx := context.WithValue(r.Context(), connectionContextKey, mcpIdentity{
			OrgID: conn.OrgID, UserID: conn.UserID, ConnectionID: conn.ID, Scopes: scopeSet,
		})

		ctx, _ = ai.WithQuotaUser(ai.WithOrg(ctx, conn.OrgID), conn.UserID)
		next(w, r.WithContext(ctx))
	}
}

func mcpIdentityFrom(ctx context.Context) (mcpIdentity, bool) {
	id, ok := ctx.Value(connectionContextKey).(mcpIdentity)
	return id, ok
}

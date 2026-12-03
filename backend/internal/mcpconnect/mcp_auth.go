package mcpconnect

import (
	"context"
	"errors"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/ratelimit"
	"net/http"
	"strconv"
	"strings"

	"github.com/mindforge/backend/internal/auth"
)

type contextKey int

const connectionContextKey contextKey = iota

// mcpIdentity is the resolved caller of an /mcp request — the student who
// approved the connection, plus the scopes they granted it.
type mcpIdentity struct {
	OrgID        string
	UserID       string
	ConnectionID string
	Scopes       map[string]bool
}

func (id mcpIdentity) hasScope(scope string) bool {
	return id.Scopes[scope]
}

// setChallenge sets the 401 WWW-Authenticate header with the RFC 9728 resource_metadata pointer, so a client whose
// token was lost (e.g. across a deploy) can rediscover the authorization server and re-auth by itself.
func (rt *Router) setChallenge(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate",
		`Bearer realm="mindforge", resource_metadata="`+rt.cfg.MCPPublicURL+`/.well-known/oauth-protected-resource"`)
}

// requireMCPAuth validates the Authorization: Bearer <access_token> header
// against mcp_access_tokens — this is deliberately separate from the
// cookie-based apimiddleware.RequireAuth used everywhere else, since the
// caller here is an external server (Claude/ChatGPT's backend), never a
// browser, and never carries our session cookie.
func (rt *Router) requireMCPAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(authHeader, "Bearer ")
		if !ok || token == "" {
			rt.setChallenge(w)
			writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "Missing or malformed bearer token.")
			return
		}

		conn, err := rt.repo.GetConnectionByAccessHash(r.Context(), auth.HashToken(token))
		if err != nil {
			if errors.Is(err, ErrInvalidGrant) {
				rt.setChallenge(w)
				writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "Access token is invalid, expired, or revoked.")
				return
			}
			// A transient DB error (e.g. a stale pooled connection after
			// Render's free-tier process wakes from idle) must never be
			// reported as invalid_token: MCP clients treat that as "discard
			// this token and re-run the OAuth flow," forcing an unnecessary
			// reauth for what a retry would have fixed.
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Temporarily unable to verify the access token.")
			return
		}

		// Checked on every call (not just at connect time) so an admin
		// turning the org's AI Connector off immediately blocks tool
		// calls from already-connected clients too — without revoking
		// the underlying connection/tokens, so re-enabling needs no
		// reconnect.
		enabled, err := rt.repo.OrgAIConnectorEnabled(r.Context(), conn.OrgID)
		if err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Failed to check AI connector status.")
			return
		}
		if !enabled {
			writeOAuthError(w, http.StatusForbidden, "access_denied", "The AI Connector is turned off for your organization.")
			return
		}

		// Limited per connection: every user of one AI vendor arrives from the
		// same few addresses, so the per-IP limit alone cannot be tight.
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
		// AI calls made by tools spend the caller's quota, as on the web API.
		ctx, _ = ai.WithQuotaUser(ai.WithOrg(ctx, conn.OrgID), conn.UserID)
		next(w, r.WithContext(ctx))
	}
}

func mcpIdentityFrom(ctx context.Context) (mcpIdentity, bool) {
	id, ok := ctx.Value(connectionContextKey).(mcpIdentity)
	return id, ok
}

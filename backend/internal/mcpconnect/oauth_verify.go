package mcpconnect

import (
	"net/http"
	"slices"
)

// HandleVerify lets a gateway in front of another resource server (nginx auth_request
// for the Memory notes server) check a bearer token lms issued: 204 when the token is
// live and holds ?scope=, else the same 401/403/429 that /mcp would give. It only tells
// the token's holder about their own token, so it needs no gateway secret.
// ponytail: one lms round trip per gated request; cache by token hash in the gateway if
// that ever shows up in latency.
func (rt *Router) HandleVerify(w http.ResponseWriter, r *http.Request) {
	scope := r.URL.Query().Get("scope")
	if !slices.Contains(ExternalScopes, scope) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "scope must name a scope issued for another resource server.")
		return
	}
	conn, ok := rt.authenticate(w, r)
	if !ok {
		return
	}
	if !slices.Contains(conn.Scopes, scope) {
		writeOAuthError(w, http.StatusForbidden, "insufficient_scope", "This token was not granted "+scope+".")
		return
	}
	w.Header().Set("X-Auth-User", conn.UserID)
	w.WriteHeader(http.StatusNoContent)
}

package mcpconnect

import "net/http"

func (rt *Router) HandleAuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	base := rt.cfg.MCPPublicURL
	writeSpecJSON(w, http.StatusOK, map[string]any{
		"issuer":                 base,
		"authorization_endpoint": base + "/oauth/authorize",
		"token_endpoint":         base + "/oauth/token",
		"registration_endpoint":  base + "/oauth/register",
		"revocation_endpoint":    base + "/oauth/revoke",
		"revocation_endpoint_auth_methods_supported": []string{"none"},
		"scopes_supported":                           AllScopes,
		"response_types_supported":                   []string{"code"},
		"grant_types_supported":                      []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":           []string{"S256"},
		"token_endpoint_auth_methods_supported":      []string{"none"},
	})
}

func (rt *Router) canonicalResource() string {
	return rt.cfg.MCPPublicURL + "/mcp"
}

func (rt *Router) validResource(resource string) bool {
	return resource == "" || resource == rt.canonicalResource()
}

func (rt *Router) HandleProtectedResourceMetadata(w http.ResponseWriter, r *http.Request) {
	base := rt.cfg.MCPPublicURL
	writeSpecJSON(w, http.StatusOK, map[string]any{
		"resource":              base + "/mcp",
		"authorization_servers": []string{base},
		"scopes_supported":      AllScopes,
	})
}

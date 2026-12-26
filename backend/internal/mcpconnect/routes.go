package mcpconnect

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/tenant"
)

func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.Get("/.well-known/oauth-authorization-server", rt.HandleAuthServerMetadata)
	r.Get("/.well-known/oauth-protected-resource", rt.HandleProtectedResourceMetadata)

	r.Get("/.well-known/oauth-protected-resource/mcp", rt.HandleProtectedResourceMetadata)
	r.Post("/oauth/register", rt.HandleRegister)
	r.Get("/oauth/authorize", rt.HandleAuthorize)
	r.Post("/oauth/token", rt.HandleToken)
	r.Post("/oauth/revoke", rt.HandleRevoke)
	r.Post("/mcp", rt.requireMCPAuth(rt.HandleMCP))

	r.Get("/mcp", rt.requireMCPAuth(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/oauth/authorize/details", rt.HandleAuthorizeDetails)
	r.Post("/oauth/authorize/approve", rt.HandleAuthorizeApprove)
	r.Post("/oauth/authorize/deny", rt.HandleAuthorizeDeny)

	r.Get("/api/mcp-connections", rt.ListMyConnections)
	r.Post("/api/mcp-connections/revoke", rt.RevokeConnections)

	r.With(tenant.AllOrgsHandler).Get("/api/mcp-action-log", rt.ListMyActionLog)
	r.With(tenant.AllOrgsHandler).Post("/api/mcp-action-log/{entryID}/revert", rt.RevertActionLogEntry)
}

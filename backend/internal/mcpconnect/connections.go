package mcpconnect

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/httputil"
)

// ListMyConnections handles GET /api/mcp-connections — the settings page's
// list of currently-approved external clients.
func (rt *Router) ListMyConnections(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	conns, err := rt.repo.ListMyConnections(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, conns)
}

// maxRevokeBatch caps one bulk revoke; the settings page lists far fewer connections than this.
const maxRevokeBatch = 100

// RevokeConnections handles POST /api/mcp-connections/revoke {"ids": [...]} — immediately invalidates each
// connection's refresh token and current access token: GetConnectionByAccessHash joins on mc.status = 'active',
// so a revoked connection's in-flight access token stops authorizing /mcp requests right away rather than
// lingering for the rest of its 1h TTL.
func (rt *Router) RevokeConnections(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		IDs []string `json:"ids"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > maxRevokeBatch {
		httputil.WriteError(w, http.StatusBadRequest, "Select between 1 and 100 connections.")
		return
	}
	for _, id := range req.IDs {
		if _, err := uuid.Parse(id); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Invalid connection id.")
			return
		}
	}
	n, err := rt.repo.RevokeConnections(r.Context(), claims.UserID, req.IDs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}
	if n == 0 {
		httputil.WriteError(w, http.StatusNotFound, "Connection not found.")
		return
	}
	authevents.Emit(r.Context(), rt.pool, r, claims.UserID, authevents.MCPRevoked)
	httputil.WriteJSON(w, http.StatusOK, map[string]int64{"revoked": n})
}

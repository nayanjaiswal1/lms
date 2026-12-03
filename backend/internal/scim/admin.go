package scim

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
)

// Permission is held by org owners only (see migration 011).
const Permission = "admin.manage_security"

// AdminHandler lets an org owner manage the org's SCIM token from the app.
type AdminHandler struct {
	tokens *Tokens
	url    string
}

// NewAdminHandler builds it. baseURL is the public SCIM root shown to the owner.
func NewAdminHandler(tokens *Tokens, baseURL string) *AdminHandler {
	return &AdminHandler{tokens: tokens, url: baseURL}
}

// RegisterRoutes mounts the owner routes under /api/org/scim.
func (h *AdminHandler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Route("/api/org/scim", func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, Permission))
		r.Get("/", h.get)
		r.Post("/token", h.issue)
		r.Delete("/token", h.revoke)
	})
}

type tokenResponse struct {
	BaseURL string     `json:"base_url"`
	Token   *TokenInfo `json:"token"`
	// Secret is the plaintext token, present only in the response that created it.
	Secret string `json:"secret,omitempty"`
}

func (h *AdminHandler) get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	info, err := h.tokens.Current(r.Context(), claims.OrgID)
	if err != nil {
		slog.ErrorContext(r.Context(), "scim: load token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load the SCIM token.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, tokenResponse{BaseURL: h.url, Token: info})
}

// issue creates the org's token, rotating (revoking) any existing one.
func (h *AdminHandler) issue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	secret, info, err := h.tokens.Issue(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		slog.ErrorContext(r.Context(), "scim: issue token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not create the SCIM token.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httputil.WriteJSON(w, http.StatusCreated, tokenResponse{BaseURL: h.url, Token: &info, Secret: secret})
}

func (h *AdminHandler) revoke(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if _, err := h.tokens.Revoke(r.Context(), claims.OrgID, claims.UserID); err != nil {
		slog.ErrorContext(r.Context(), "scim: revoke token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not revoke the SCIM token.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

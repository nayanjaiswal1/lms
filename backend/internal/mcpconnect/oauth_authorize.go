package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
)

var errUnknownRedirect = errors.New("mcpconnect: redirect_uri not registered for this client")

func (rt *Router) resolveAuthRequest(ctx context.Context, clientID, redirectURI, scopeParam string) (Client, []string, error) {
	client, err := rt.repo.GetClient(ctx, clientID)
	if err != nil {
		return Client{}, nil, fmt.Errorf("mcpconnect.resolveAuthRequest: %w", err)
	}
	redirectOK := false
	for _, u := range client.RedirectURIs {
		if u == redirectURI {
			redirectOK = true
			break
		}
	}
	if !redirectOK {
		return Client{}, nil, errUnknownRedirect
	}

	var scopes []string
	for _, s := range strings.Fields(scopeParam) {
		if slices.Contains(retiredScopes, s) {
			continue
		}
		if !validScope(s) {
			return Client{}, nil, fmt.Errorf("mcpconnect: unknown scope %q", s)
		}
		scopes = append(scopes, s)
	}
	if len(scopes) == 0 {
		scopes = DefaultScopes
	}
	return client, scopes, nil
}

func (rt *Router) HandleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	if q.Get("response_type") != "code" {
		writeOAuthError(w, http.StatusBadRequest, "unsupported_response_type", "Only response_type=code is supported.")
		return
	}
	if q.Get("code_challenge_method") != "S256" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "code_challenge_method=S256 is required.")
		return
	}
	if !validCodeChallenge(q.Get("code_challenge")) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "A base64url S256 code_challenge of 43-128 characters is required.")
		return
	}

	_, _, err := rt.resolveAuthRequest(r.Context(), q.Get("client_id"), q.Get("redirect_uri"), q.Get("scope"))
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Unknown client or unregistered redirect_uri.")
		return
	}
	if !rt.validResource(q.Get("resource")) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_target", "resource must be "+rt.canonicalResource()+".")
		return
	}

	dest := rt.cfg.FrontendURL + "/settings/integrations/authorize?" + q.Encode()
	http.Redirect(w, r, dest, http.StatusFound)
}

func (rt *Router) HandleAuthorizeDetails(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	client, scopes, err := rt.resolveAuthRequest(r.Context(), q.Get("client_id"), q.Get("redirect_uri"), q.Get("scope"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Unknown client or unregistered redirect_uri.")
		return
	}
	descriptions := make([]string, 0, len(scopes))
	for _, s := range scopes {
		descriptions = append(descriptions, ScopeDescriptions[s])
	}

	existing, err := rt.repo.ActiveConnectionScopes(r.Context(), claims.UserID, client.ClientID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}
	added := []string{}
	if existing != nil {
		added = addedScopes(scopes, existing)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"client_name":        client.ClientName,
		"scope_keys":         scopes,
		"new_scopes":         added,
		"reapproval":         existing != nil,
		"redirect_host":      redirectHost(q.Get("redirect_uri")),
		"scopes":             scopes,
		"scope_descriptions": descriptions,
	})
}

type authorizeDecisionRequest struct {
	ClientID      string `json:"client_id"`
	RedirectURI   string `json:"redirect_uri"`
	Scope         string `json:"scope"`
	State         string `json:"state"`
	CodeChallenge string `json:"code_challenge"`

	GrantedScopes []string `json:"granted_scopes"`

	ConfirmNewScopes bool `json:"confirm_new_scopes"`
}

func addedScopes(requested, existing []string) []string {
	have := make(map[string]bool, len(existing))
	for _, s := range existing {
		have[s] = true
	}
	added := []string{}
	for _, s := range requested {
		if !have[s] {
			added = append(added, s)
		}
	}
	return added
}

func grantedSubset(requested, selected []string) ([]string, error) {
	if selected == nil {
		return requested, nil
	}
	if len(selected) == 0 {
		return nil, errors.New("mcpconnect: no scopes granted")
	}
	if extra := addedScopes(selected, requested); len(extra) > 0 {
		return nil, fmt.Errorf("mcpconnect: scope %q was not requested", extra[0])
	}
	return selected, nil
}

func (rt *Router) HandleAuthorizeApprove(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	if _, member := middleware.LiveOrgRole(r.Context(), rt.pool, claims.UserID, claims.OrgID); !member {
		httputil.WriteError(w, http.StatusForbidden, "You are not an active member of this organization.")
		return
	}

	if enabled, err := rt.repo.OrgAIConnectorEnabled(r.Context(), claims.OrgID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to check AI connector status.")
		return
	} else if !enabled {
		httputil.WriteError(w, http.StatusForbidden, "The AI Connector is turned off for your organization.")
		return
	}

	var req authorizeDecisionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	_, scopes, err := rt.resolveAuthRequest(r.Context(), req.ClientID, req.RedirectURI, req.Scope)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Unknown client or unregistered redirect_uri.")
		return
	}
	if !validCodeChallenge(req.CodeChallenge) {
		httputil.WriteError(w, http.StatusBadRequest, "Missing or malformed code_challenge.")
		return
	}
	scopes, err = grantedSubset(scopes, req.GrantedScopes)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Select at least one valid permission to grant.")
		return
	}
	existing, err := rt.repo.ActiveConnectionScopes(r.Context(), claims.UserID, req.ClientID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to approve connection.")
		return
	}
	if added := addedScopes(scopes, existing); existing != nil && len(added) > 0 && !req.ConfirmNewScopes {
		httputil.WriteError(w, http.StatusConflict, "This client is asking for permissions it does not have yet. Confirm the new permissions to continue.")
		return
	}

	code := authtoken.RandomHex(32)

	if err := rt.repo.InsertAuthCode(r.Context(), AuthCode{
		Code:          code,
		ClientID:      req.ClientID,
		OrgID:         claims.OrgID,
		UserID:        claims.UserID,
		Scopes:        scopes,
		CodeChallenge: req.CodeChallenge,
		RedirectURI:   req.RedirectURI,
		ExpiresAt:     time.Now().Add(authCodeTTL),
	}); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to approve connection.")
		return
	}

	params := map[string]string{"code": code}
	if req.State != "" {
		params["state"] = req.State
	}
	redirectURL, err := appendRedirectParams(req.RedirectURI, params)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to approve connection.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"redirect_url": redirectURL})
}

func appendRedirectParams(rawURL string, params map[string]string) (string, error) {
	dest, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("mcpconnect: parse redirect_uri: %w", err)
	}
	qs := dest.Query()
	for k, v := range params {
		qs.Set(k, v)
	}
	dest.RawQuery = qs.Encode()
	return dest.String(), nil
}

func (rt *Router) HandleAuthorizeDeny(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.RequireClaims(w, r); !ok {
		return
	}
	var req authorizeDecisionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if _, _, err := rt.resolveAuthRequest(r.Context(), req.ClientID, req.RedirectURI, req.Scope); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Unknown client or unregistered redirect_uri.")
		return
	}

	params := map[string]string{"error": "access_denied"}
	if req.State != "" {
		params["state"] = req.State
	}
	redirectURL, err := appendRedirectParams(req.RedirectURI, params)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to record denial.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"redirect_url": redirectURL})
}

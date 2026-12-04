package gitlab

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/netguard"
)

type installationRequest struct {
	Name                string `json:"name"`
	AuthKind            string `json:"auth_kind"`
	BaseURL             string `json:"base_url"`
	PersonalAccessToken string `json:"personal_access_token"`
	OAuthClientID       string `json:"oauth_client_id"`
	OAuthClientSecret   string `json:"oauth_client_secret"`
}

const dnsLookupTimeout = 5 * time.Second

func validateBaseURL(ctx context.Context, raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	host := u.Hostname()
	if host == "" {
		return false
	}

	lookupCtx, cancel := context.WithTimeout(ctx, dnsLookupTimeout)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(lookupCtx, "ip", host)
	if err != nil || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if netguard.IsDenylisted(ip) {
			return false
		}
	}
	return true
}

func (h *Handler) InstallationsList(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	installations, err := h.service.ListInstallations(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	views := make([]InstallationStatusView, 0, len(installations))
	for _, inst := range installations {
		views = append(views, toInstallationView(&inst))
	}
	httputil.WriteJSON(w, http.StatusOK, views)
}

func validateInstallationRequest(ctx context.Context, req installationRequest, requireName bool) map[string]string {
	fields := map[string]string{}
	if requireName && strings.TrimSpace(req.Name) == "" {
		fields["name"] = "A name is required."
	}
	if !validateBaseURL(ctx, req.BaseURL) {
		fields["base_url"] = "A valid http(s) GitLab instance URL is required."
	}
	switch req.AuthKind {
	case AuthKindPAT:
		if strings.TrimSpace(req.PersonalAccessToken) == "" {
			fields["personal_access_token"] = "A personal access token is required."
		}
	case AuthKindOAuth:
		if strings.TrimSpace(req.OAuthClientID) == "" {
			fields["oauth_client_id"] = "An OAuth application client ID is required."
		}
	default:
		fields["auth_kind"] = "auth_kind must be 'pat' or 'oauth'."
	}
	return fields
}

func (h *Handler) InstallationsCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req installationRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := validateInstallationRequest(r.Context(), req, true); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	if req.AuthKind == AuthKindPAT {
		inst, err := h.service.CreateInstallationPAT(r.Context(), claims.OrgID, claims.UserID, req.Name, req.BaseURL, req.PersonalAccessToken, req.OAuthClientID, req.OAuthClientSecret)
		if err != nil {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Could not verify that token against the GitLab instance. Check the URL and token and try again.")
			return
		}
		httputil.WriteJSON(w, http.StatusCreated, toInstallationView(inst))
		return
	}

	authorizeURL, err := h.service.StartInstallOAuth(r.Context(), claims.OrgID, claims.UserID, nil, req.Name, req.BaseURL, req.OAuthClientID, req.OAuthClientSecret)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"authorize_url": authorizeURL, "pending": true})
}

func (h *Handler) InstallationUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "installationID")
	var req installationRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := validateInstallationRequest(r.Context(), req, false); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	if req.AuthKind == AuthKindPAT {
		inst, err := h.service.UpdateInstallationPAT(r.Context(), claims.OrgID, id, req.BaseURL, req.PersonalAccessToken, req.OAuthClientID, req.OAuthClientSecret)
		if err != nil {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Could not verify that token against the GitLab instance. Check the URL and token and try again.")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, toInstallationView(inst))
		return
	}

	idCopy := id
	authorizeURL, err := h.service.StartInstallOAuth(r.Context(), claims.OrgID, claims.UserID, &idCopy, "", req.BaseURL, req.OAuthClientID, req.OAuthClientSecret)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"authorize_url": authorizeURL, "pending": true})
}

func (h *Handler) InstallationDelete(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteInstallation(r.Context(), claims.OrgID, chi.URLParam(r, "installationID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) InstallationVerify(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	inst, err := h.service.VerifyInstallation(r.Context(), claims.OrgID, chi.URLParam(r, "installationID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toInstallationView(inst))
}

func (h *Handler) InstallationSetDefault(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	inst, err := h.service.SetDefaultInstallation(r.Context(), claims.OrgID, chi.URLParam(r, "installationID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toInstallationView(inst))
}

func (h *Handler) OrgConfigGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	cfg, err := h.service.GetOrgConfig(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cfg)
}

type orgConfigRequest struct {
	AllowProjectOverride bool `json:"allow_project_override"`
}

func (h *Handler) OrgConfigPut(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req orgConfigRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	cfg, err := h.service.SetOrgConfig(r.Context(), claims.OrgID, req.AllowProjectOverride)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cfg)
}

func (h *Handler) Connect(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	authorizeURL, err := h.service.StartConnect(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	http.Redirect(w, r, authorizeURL, http.StatusFound)
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	status, err := h.service.GetStatus(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, status)
}

func (h *Handler) Disconnect(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.Disconnect(r.Context(), claims.OrgID, claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"disconnected": true})
}

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	state := q.Get("state")
	code := q.Get("code")

	errRedirect := func(reason string) {
		http.Redirect(w, r, h.service.cfg.FrontendURL+"/settings/integrations?gitlab_error="+url.QueryEscape(reason), http.StatusTemporaryRedirect)
	}

	if q.Get("error") != "" {
		errRedirect(q.Get("error"))
		return
	}
	if state == "" || code == "" {
		errRedirect("missing_code_or_state")
		return
	}

	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		errRedirect("login_required")
		return
	}

	purpose, err := h.service.CompleteCallback(r.Context(), claims.UserID, state, code)
	if err != nil {
		reason := "connection_failed"
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrStateExpired) {
			reason = "expired_or_invalid_request"
		}
		errRedirect(reason)
		return
	}

	param := "gitlab_connected"
	if purpose == OAuthPurposeInstallation {
		param = "gitlab_installed"
	}
	http.Redirect(w, r, h.service.cfg.FrontendURL+"/settings/integrations?"+param+"=1", http.StatusTemporaryRedirect)
}

func toInstallationView(inst *GitlabInstallation) InstallationStatusView {
	view := InstallationStatusView{
		ID:             inst.ID,
		Name:           inst.Name,
		IsDefault:      inst.IsDefault,
		Connected:      true,
		BaseURL:        inst.BaseURL,
		Tier:           inst.Tier,
		AuthKind:       inst.AuthKind,
		Status:         inst.Status,
		HasOAuthApp:    inst.OAuthClientID != nil && *inst.OAuthClientID != "",
		LastError:      inst.LastError,
		LastVerifiedAt: inst.LastVerifiedAt,
		CreatedAt:      &inst.CreatedAt,
	}
	if inst.GitlabUsername != nil {
		view.GitlabUsername = *inst.GitlabUsername
	}
	return view
}

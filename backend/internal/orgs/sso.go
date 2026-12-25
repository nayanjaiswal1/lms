package orgs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/crewjam/saml/samlsp"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
	kitmw "github.com/nayanjaiswal1/kit/middleware"
)

const (
	auditSSOUpdated = "org_sso.updated"
	maxSAMLMetadata = 200_000
	maxRoleMappings = 100
)

var ssoRoles = map[string]bool{"learner": true, "mentor": true, "instructor": true}

type ssoConfig struct {
	IssuerURL    string            `json:"issuer_url"`
	ClientID     string            `json:"client_id"`
	SAMLMetadata string            `json:"saml_metadata_xml"`
	RoleClaim    string            `json:"role_claim"`
	RoleMap      map[string]string `json:"role_map"`
	RequireSSO   bool              `json:"require_sso"`
}

type ssoView struct {
	ssoConfig
	HasSecret   bool   `json:"has_secret"`
	Tested      bool   `json:"tested"`
	LoginURL    string `json:"login_url"`
	CallbackURL string `json:"callback_url"`
	ACSURL      string `json:"acs_url"`
	EntityID    string `json:"entity_id"`
}

type ssoRequest struct {
	ssoConfig
	ClientSecret string `json:"client_secret"`
}

func (in *ssoRequest) validate() map[string]string {
	fields := map[string]string{}
	in.IssuerURL, in.ClientID = strings.TrimSpace(in.IssuerURL), strings.TrimSpace(in.ClientID)
	in.SAMLMetadata, in.RoleClaim = strings.TrimSpace(in.SAMLMetadata), strings.TrimSpace(in.RoleClaim)
	if in.IssuerURL != "" {
		if u, err := url.Parse(in.IssuerURL); err != nil || u.Scheme != "https" || u.Host == "" || len(in.IssuerURL) > 500 {
			fields["issuer_url"] = "Use a full https address."
		}
	}
	if len(in.ClientID) > 500 {
		fields["client_id"] = "Use up to 500 characters."
	}
	if len(in.ClientSecret) > 2000 {
		fields["client_secret"] = "Use up to 2000 characters."
	}
	if in.SAMLMetadata != "" {
		if len(in.SAMLMetadata) > maxSAMLMetadata {
			fields["saml_metadata_xml"] = "This file is too large."
		} else if md, err := samlsp.ParseMetadata([]byte(in.SAMLMetadata)); err != nil || len(md.IDPSSODescriptors) == 0 {
			fields["saml_metadata_xml"] = "Paste the metadata XML from your identity provider."
		}
	}
	if len(in.RoleClaim) > 200 {
		fields["role_claim"] = "Use up to 200 characters."
	}
	if in.RoleMap == nil {
		in.RoleMap = map[string]string{}
	}
	if len(in.RoleMap) > maxRoleMappings {
		fields["role_map"] = fmt.Sprintf("Use up to %d rows.", maxRoleMappings)
	}
	for value, role := range in.RoleMap {
		if value == "" || len(value) > 200 || !ssoRoles[role] {
			fields["role_map"] = "Each row needs a value and the learner, mentor or instructor role."
		}
	}
	return fields
}

func (h *Handler) loadSSO(ctx context.Context, db dbx, orgID string) (ssoView, error) {
	v := ssoView{}
	var slug string
	var roleMap []byte
	err := db.QueryRow(ctx,
		`SELECT o.slug, COALESCE(c.oidc_issuer_url, ''), COALESCE(c.oidc_client_id, ''), COALESCE(c.saml_metadata_xml, ''),
		        COALESCE(c.role_claim, ''), COALESCE(c.role_map, '{}'::jsonb), COALESCE(c.require_sso, false), c.oidc_client_secret_enc IS NOT NULL,
		        EXISTS (SELECT 1 FROM social_accounts WHERE provider = $2)
		 FROM organizations o LEFT JOIN org_auth_config c ON c.org_id = o.id WHERE o.id = $1`, orgID, auth.SSOProviderKey(orgID),
	).Scan(&slug, &v.IssuerURL, &v.ClientID, &v.SAMLMetadata, &v.RoleClaim, &roleMap, &v.RequireSSO, &v.HasSecret, &v.Tested)
	if err != nil {
		return v, fmt.Errorf("orgs: load sso: %w", err)
	}
	if err := json.Unmarshal(roleMap, &v.RoleMap); err != nil {
		return v, fmt.Errorf("orgs: decode role map: %w", err)
	}
	base := h.cfg.BackendURL + "/api/auth/sso/" + url.PathEscape(slug) + "/"
	v.LoginURL, v.CallbackURL, v.ACSURL, v.EntityID = base+"login", base+"callback", base+"acs", base+"metadata"
	return v, nil
}

func (h *Handler) handleGetSSO(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	v, err := h.loadSSO(r.Context(), h.pool, orgCtx.OrgID)
	if err != nil {
		slog.ErrorContext(r.Context(), "orgs: get sso", "err", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load single sign-on settings.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

var errSSOUntested = errors.New("orgs: sso was never used")

func (h *Handler) handlePutSSO(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	var in ssoRequest
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	if fields := in.validate(); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	v, err := h.saveSSO(r.Context(), orgCtx.OrgID, claims.UserID, kitmw.ClientIP(r), in)
	if errors.Is(err, errSSOUntested) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"require_sso": "Sign in once with SSO first, so nobody gets locked out."})
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "orgs: save sso", "err", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not save single sign-on settings.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *Handler) saveSSO(ctx context.Context, orgID, actorID, ip string, in ssoRequest) (ssoView, error) {
	var secret []byte
	if in.ClientSecret != "" {
		var err error
		if secret, err = h.vault.Encrypt([]byte(in.ClientSecret)); err != nil {
			return ssoView{}, fmt.Errorf("orgs: encrypt sso secret: %w", err)
		}
	}
	roleMap, err := json.Marshal(in.RoleMap)
	if err != nil {
		return ssoView{}, fmt.Errorf("orgs: encode role map: %w", err)
	}
	var after ssoView
	err = withTx(ctx, h.pool, func(tx pgx.Tx) error {
		before, err := h.loadSSO(ctx, tx, orgID)
		if err != nil {
			return err
		}
		if in.RequireSSO && !before.Tested {
			return errSSOUntested
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO org_auth_config (org_id, oidc_issuer_url, oidc_client_id, oidc_client_secret_enc, saml_metadata_xml, role_claim, role_map, require_sso)
			 VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), $4, NULLIF($5, ''), NULLIF($6, ''), $7, $8)
			 ON CONFLICT (org_id) DO UPDATE SET oidc_issuer_url = EXCLUDED.oidc_issuer_url, oidc_client_id = EXCLUDED.oidc_client_id,
			   oidc_client_secret_enc = COALESCE(EXCLUDED.oidc_client_secret_enc, org_auth_config.oidc_client_secret_enc),
			   saml_metadata_xml = EXCLUDED.saml_metadata_xml, role_claim = EXCLUDED.role_claim, role_map = EXCLUDED.role_map,
			   require_sso = EXCLUDED.require_sso, updated_at = now()`,
			orgID, in.IssuerURL, in.ClientID, secret, in.SAMLMetadata, in.RoleClaim, roleMap, in.RequireSSO); err != nil {
			return fmt.Errorf("orgs: save sso: %w", err)
		}
		if after, err = h.loadSSO(ctx, tx, orgID); err != nil {
			return err
		}
		writeAuditLog(ctx, tx, auditEntry{OrgID: orgID, ActorUserID: &actorID, Action: auditSSOUpdated, TargetType: "org_auth_config",
			TargetID: &orgID, BeforeState: before, AfterState: after, IPAddress: &ip})
		return nil
	})
	return after, err
}

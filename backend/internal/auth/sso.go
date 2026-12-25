package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/netguard"
)

const (
	ssoStateTTL    = 10 * time.Minute
	ssoHTTPTimeout = 10 * time.Second
	ssoMethod      = "sso"
	ssoSAML        = "saml"

	ssoRequiredMessage = "Your organization signs in with single sign-on. Use \"Sign in with SSO\" below."
)

type ssoError string

func (e ssoError) Error() string { return "sso: " + string(e) }

const (
	errSSOUnavailable = ssoError("sso_unavailable")
	errSSORejected    = ssoError("sso_rejected")
	errSSOState       = ssoError("state_mismatch")
	errSSOSeats       = ssoError("sso_seats")
)

type ssoOrg struct {
	ID, Slug, Provider string
	Issuer, ClientID   string
	Secret             []byte
	Metadata           string
	RoleClaim          string
	RoleMap            map[string]string
}

type ssoState struct {
	OrgID     string `json:"org_id"`
	NonceHash string `json:"nonce_hash"`
	Nonce     string `json:"nonce,omitempty"`
	Verifier  string `json:"verifier,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

type ssoIdentity struct {
	UID, Email, Name string
	Roles            []string
}

func SSOProviderKey(orgID string) string { return "sso:" + orgID }

func (h *Handler) loadSSOOrg(ctx context.Context, slug string) (ssoOrg, error) {
	o := ssoOrg{Slug: slug}
	var roleMap []byte
	err := h.pool.QueryRow(ctx,
		`SELECT o.id::text, COALESCE(c.sso_provider, 'oidc'), COALESCE(c.oidc_issuer_url, ''), COALESCE(c.oidc_client_id, ''),
		        COALESCE(c.oidc_client_secret_enc, ''), COALESCE(c.saml_metadata_xml, ''), COALESCE(c.role_claim, ''), c.role_map
		 FROM organizations o JOIN org_auth_config c ON c.org_id = o.id
		 WHERE o.slug = $1 AND o.status = 'active' AND c.sso_enabled`, slug,
	).Scan(&o.ID, &o.Provider, &o.Issuer, &o.ClientID, &o.Secret, &o.Metadata, &o.RoleClaim, &roleMap)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, errSSOUnavailable
	}
	if err != nil {
		return o, fmt.Errorf("sso: load organization: %w", err)
	}
	if err := json.Unmarshal(roleMap, &o.RoleMap); err != nil {
		return o, fmt.Errorf("sso: decode role map: %w", err)
	}
	if o.Provider == ssoSAML {
		if o.Metadata == "" {
			return o, errSSOUnavailable
		}
		return o, nil
	}
	if o.Issuer == "" || o.ClientID == "" || len(o.Secret) == 0 {
		return o, errSSOUnavailable
	}
	if o.Secret, err = h.vault.Decrypt(o.Secret); err != nil {
		return o, fmt.Errorf("sso: decrypt client secret: %w", err)
	}
	return o, nil
}

func (h *Handler) ssoClient() *http.Client {
	if h.ssoHTTP != nil {
		return h.ssoHTTP
	}
	return netguard.NewHTTPClient(ssoHTTPTimeout)
}

func (h *Handler) ssoURL(slug, leaf string) string {
	return h.cfg.BackendURL + "/api/auth/sso/" + url.PathEscape(slug) + "/" + leaf
}

func (h *Handler) oidcFor(ctx context.Context, o ssoOrg) (*oauth2.Config, *oidc.IDTokenVerifier, error) {
	provider, err := oidc.NewProvider(ctx, o.Issuer)
	if err != nil {
		return nil, nil, fmt.Errorf("sso: discover %s: %w", o.Issuer, err)
	}
	return &oauth2.Config{
		ClientID:     o.ClientID,
		ClientSecret: string(o.Secret),
		RedirectURL:  h.ssoURL(o.Slug, "callback"),
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		Endpoint:     provider.Endpoint(),
	}, provider.Verifier(&oidc.Config{ClientID: o.ClientID}), nil
}

func (h *Handler) saveSSOState(ctx context.Context, token string, s ssoState) error {
	payload, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("sso: encode state: %w", err)
	}
	if _, err := h.pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, org_id, payload, expires_at) VALUES ('sso_state', $1, $2, $3, $4)`,
		authtoken.Hash(token), s.OrgID, payload, time.Now().Add(ssoStateTTL)); err != nil {
		return fmt.Errorf("sso: save state: %w", err)
	}
	return nil
}

func (h *Handler) takeSSOState(ctx context.Context, token, orgID string) (ssoState, error) {
	var s ssoState
	var payload []byte
	err := h.pool.QueryRow(ctx,
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'sso_state' AND token_hash = $1 AND org_id = $2 AND consumed_at IS NULL AND expires_at > now()
		 RETURNING payload`, authtoken.Hash(token), orgID).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, errSSOState
	}
	if err != nil {
		return s, fmt.Errorf("sso: take state: %w", err)
	}
	if err := json.Unmarshal(payload, &s); err != nil {
		return s, fmt.Errorf("sso: decode state: %w", err)
	}
	return s, nil
}

func (h *Handler) failSSO(w http.ResponseWriter, r *http.Request, slug string, err error) {
	var known ssoError
	code := "server_error"
	if errors.As(err, &known) {
		code = string(known)
	}
	slog.WarnContext(r.Context(), "auth: sso sign-in refused", "org", slug, "error", err)
	authevents.Emit(r.Context(), h.pool, r, "", authevents.SSORejected)
	http.Redirect(w, r, h.cfg.FrontendURL+"/login?error="+code, http.StatusSeeOther)
}

func (h *Handler) HandleSSOStart(w http.ResponseWriter, r *http.Request) {
	_, domain, _ := strings.Cut(strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email"))), "@")
	var slug string
	err := h.pool.QueryRow(r.Context(),
		`SELECT o.slug FROM org_domains d JOIN organizations o ON o.id = d.org_id JOIN org_auth_config c ON c.org_id = o.id
		 WHERE lower(d.domain) = $1 AND d.verified AND c.sso_enabled AND o.status = 'active'`, domain).Scan(&slug)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errSSOUnavailable
	}
	if err != nil {
		h.failSSO(w, r, "", err)
		return
	}
	http.Redirect(w, r, h.ssoURL(slug, "login"), http.StatusSeeOther)
}

func (h *Handler) HandleSSOLogin(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	o, err := h.loadSSOOrg(r.Context(), slug)
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	browser, token := authtoken.RandomHex(16), authtoken.RandomHex(32)
	st := ssoState{OrgID: o.ID, NonceHash: authtoken.Hash(browser)}
	var target string
	if o.Provider == ssoSAML {
		target, st.RequestID, err = h.samlRedirect(o, token)
	} else {
		ctx := oidc.ClientContext(r.Context(), h.ssoClient())
		var cfg *oauth2.Config
		if cfg, _, err = h.oidcFor(ctx, o); err == nil {
			st.Nonce, st.Verifier = authtoken.RandomHex(16), oauth2.GenerateVerifier()
			target = cfg.AuthCodeURL(token, oidc.Nonce(st.Nonce), oauth2.S256ChallengeOption(st.Verifier))
		}
	}
	if err == nil {
		err = h.saveSSOState(r.Context(), token, st)
	}
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	h.setOAuthCookie(w, oauthNonceCookie, browser, int(ssoStateTTL.Seconds()))
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (h *Handler) HandleSSOCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	slug := chi.URLParam(r, "slug")
	o, err := h.loadSSOOrg(r.Context(), slug)
	if err == nil && o.Provider == ssoSAML {
		err = errSSOUnavailable
	}
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	st, err := h.takeSSOState(r.Context(), r.URL.Query().Get("state"), o.ID)
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	id, err := h.oidcIdentity(r.Context(), o, st, r.URL.Query().Get("code"))
	h.finishSSO(w, r, o, st, id, err)
}

func (h *Handler) oidcIdentity(ctx context.Context, o ssoOrg, st ssoState, code string) (ssoIdentity, error) {
	if code == "" {
		return ssoIdentity{}, errSSORejected
	}
	ctx = oidc.ClientContext(ctx, h.ssoClient())
	cfg, verifier, err := h.oidcFor(ctx, o)
	if err != nil {
		return ssoIdentity{}, err
	}
	token, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(st.Verifier))
	if err != nil {
		return ssoIdentity{}, fmt.Errorf("%w: exchange code: %w", errSSORejected, err)
	}
	raw, _ := token.Extra("id_token").(string)
	idToken, err := verifier.Verify(ctx, raw)
	if err != nil {
		return ssoIdentity{}, fmt.Errorf("%w: verify id token: %w", errSSORejected, err)
	}
	if st.Nonce == "" || idToken.Nonce != st.Nonce {
		return ssoIdentity{}, fmt.Errorf("%w: nonce does not match", errSSORejected)
	}
	claims := map[string]any{}
	if err := idToken.Claims(&claims); err != nil {
		return ssoIdentity{}, fmt.Errorf("%w: read claims: %w", errSSORejected, err)
	}
	if azp, ok := claims["azp"].(string); ok && azp != o.ClientID {
		return ssoIdentity{}, fmt.Errorf("%w: token was issued to another client", errSSORejected)
	}
	if !claimTrue(claims["email_verified"]) && !claimTrue(claims["xms_edov"]) {
		return ssoIdentity{}, fmt.Errorf("%w: email is not verified by the identity provider", errSSORejected)
	}
	id := ssoIdentity{UID: idToken.Subject, Roles: claimValues(claims[o.RoleClaim])}
	id.Email, _ = claims["email"].(string)
	id.Name, _ = claims["name"].(string)
	return id, nil
}

func claimTrue(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	case float64:
		return t == 1
	}
	return false
}

func claimValues(v any) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, x := range t {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func (o ssoOrg) roleFor(values []string) string {
	rank := map[string]int{"learner": 1, "mentor": 2, "instructor": 3}
	role := "learner"
	for _, v := range values {
		if mapped := o.RoleMap[v]; rank[mapped] > rank[role] {
			role = mapped
		}
	}
	return role
}

func (h *Handler) finishSSO(w http.ResponseWriter, r *http.Request, o ssoOrg, st ssoState, id ssoIdentity, err error) {
	var userID string
	if err == nil {
		userID, err = h.provisionSSO(r, o, id)
	}
	var token string
	if err == nil {
		token, err = h.newExchangeToken(r.Context(), userID, st.NonceHash, ssoMethod)
	}
	if err != nil {
		h.failSSO(w, r, o.Slug, err)
		return
	}
	authevents.Emit(r.Context(), h.pool, r, userID, authevents.SSOLogin)
	http.Redirect(w, r, h.cfg.FrontendURL+"/auth/callback?token="+token, http.StatusSeeOther)
}

func (h *Handler) newExchangeToken(ctx context.Context, userID, nonceHash, method string) (string, error) {
	onboarded, err := h.checkOnboardingCompleted(ctx, userID)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(exchangePayload{OnboardingCompleted: onboarded, NonceHash: nonceHash, Method: method})
	if err != nil {
		return "", fmt.Errorf("auth: encode exchange payload: %w", err)
	}
	token := authtoken.RandomHex(32)
	if _, err := h.pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, payload, expires_at) VALUES ('oauth_exchange', $1, $2, $3, $4)`,
		authtoken.Hash(token), userID, payload, time.Now().Add(exchangeTTL)); err != nil {
		return "", fmt.Errorf("auth: save exchange token: %w", err)
	}
	return token, nil
}

func (h *Handler) provisionSSO(r *http.Request, o ssoOrg, id ssoIdentity) (string, error) {
	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(id.Email))
	at := strings.LastIndexByte(email, '@')
	if id.UID == "" || at < 1 || len(email) > MaxEmailLen {
		return "", fmt.Errorf("%w: identity has no usable email", errSSORejected)
	}
	var userID, event string
	reclaimed := false
	err := pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		seat, err := sysrole.SeatAvailable(ctx, tx, o.ID)
		if err != nil {
			return err
		}
		var domainOK bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM org_domains WHERE org_id = $1 AND verified AND lower(domain) = $2)`,
			o.ID, email[at+1:]).Scan(&domainOK); err != nil {
			return fmt.Errorf("sso: check domain: %w", err)
		}
		if !domainOK {
			return fmt.Errorf("%w: email domain is not verified for this organization", errSSORejected)
		}

		linked := true
		var emailVerified bool
		var platformRole string
		err = tx.QueryRow(ctx,
			`SELECT u.id::text, u.email_verified, u.platform_role FROM social_accounts s JOIN users u ON u.id = s.user_id
			 WHERE s.provider = $1 AND s.provider_uid = $2`, SSOProviderKey(o.ID), id.UID).Scan(&userID, &emailVerified, &platformRole)
		if errors.Is(err, pgx.ErrNoRows) {
			linked = false
			err = tx.QueryRow(ctx, `SELECT id::text, email_verified, platform_role FROM users WHERE email = $1 FOR UPDATE`, email).
				Scan(&userID, &emailVerified, &platformRole)
		}
		found := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("sso: find user: %w", err)
		}
		if found && platformRole != "user" {
			return fmt.Errorf("%w: platform staff cannot sign in through an organization", errSSORejected)
		}

		member := false
		if found {
			var status string
			var elsewhere bool
			if err := tx.QueryRow(ctx,
				`SELECT COALESCE((SELECT status FROM org_members WHERE org_id = $1 AND user_id = $2), ''),
				        EXISTS (SELECT 1 FROM org_members WHERE user_id = $2 AND status = 'active' AND org_id <> $1 AND org_id::text <> $3)`,
				o.ID, userID, h.cfg.DefaultOrgID).Scan(&status, &elsewhere); err != nil {
				return fmt.Errorf("sso: check membership: %w", err)
			}
			member = status == "active"
			if !member && (status != "" || linked || elsewhere) {
				return fmt.Errorf("%w: account does not belong to this organization", errSSORejected)
			}
		} else {
			name := strings.TrimSpace(id.Name)
			if name == "" {
				name = email[:at]
			}
			if err := tx.QueryRow(ctx, `INSERT INTO users (email, name, email_verified) VALUES ($1, left($2, 100), true) RETURNING id::text`,
				email, name).Scan(&userID); err != nil {
				return fmt.Errorf("sso: create user: %w", err)
			}
			event = authevents.SSOCreated
		}
		if !member {
			if !seat {
				return errSSOSeats
			}
			role := o.roleFor(id.Roles)
			if _, err := tx.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, $3)`, o.ID, userID, role); err != nil {
				return fmt.Errorf("sso: add membership: %w", err)
			}
			if err := sysrole.Sync(ctx, tx, o.ID, userID, role, ""); err != nil {
				return fmt.Errorf("sso: sync roles: %w", err)
			}
		}
		if !linked {
			if found {
				event = authevents.SSOLinked
				if !emailVerified {
					reclaimed = true
					if err := reclaimUnverified(ctx, tx, userID); err != nil {
						return err
					}
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO social_accounts (user_id, provider, provider_uid, email) VALUES ($1, $2, $3, $4)`,
				userID, SSOProviderKey(o.ID), id.UID, email); err != nil {
				return fmt.Errorf("sso: link identity: %w", err)
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET active_org_id = $2 WHERE id = $1`, userID, o.ID); err != nil {
			return fmt.Errorf("sso: set active organization: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if reclaimed {
		h.cache.InvalidateVersionCache(ctx, userID)
	}
	if event != "" {
		authevents.Emit(ctx, h.pool, r, userID, event)
	}
	return userID, nil
}

func reclaimUnverified(ctx context.Context, tx pgx.Tx, userID string) error {
	if _, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = NULL, email_verified = true, session_version = session_version + 1, updated_at = now()
		 WHERE id = $1`, userID); err != nil {
		return fmt.Errorf("reclaim unverified account: %w", err)
	}
	if err := session.RevokeAllTokens(ctx, tx, userID); err != nil {
		return fmt.Errorf("revoke unverified account sessions: %w", err)
	}
	return nil
}

func (h *Handler) ssoRequired(ctx context.Context, email string) (bool, error) {
	_, domain, _ := strings.Cut(strings.ToLower(email), "@")
	var required bool
	if err := h.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM org_domains d JOIN org_auth_config c ON c.org_id = d.org_id JOIN organizations o ON o.id = d.org_id
		                WHERE lower(d.domain) = $1 AND d.verified AND c.sso_enabled AND c.require_sso AND o.status = 'active')`,
		domain).Scan(&required); err != nil {
		return false, fmt.Errorf("sso: check whether sso is required: %w", err)
	}
	return required, nil
}

func (h *Handler) ssoGate(w http.ResponseWriter, r *http.Request, email string) bool {
	required, err := h.ssoRequired(r.Context(), email)
	if err != nil {
		slog.ErrorContext(r.Context(), "auth: sso gate", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Sign-in failed.")
		return false
	}
	if required {
		httputil.WriteErrorCode(w, http.StatusForbidden, "sso_required", ssoRequiredMessage)
		return false
	}
	return true
}

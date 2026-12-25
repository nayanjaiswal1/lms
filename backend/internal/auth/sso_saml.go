package auth

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/authtoken"
)

const samlClockSkew = time.Minute

type assertionStore struct {
	ctx   context.Context
	pool  *pgxpool.Pool
	orgID string
}

func (s assertionStore) Consume(assertionID string, expiresAt time.Time) error {
	tag, err := s.pool.Exec(s.ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, org_id, expires_at, consumed_at) VALUES ('saml_assertion', $1, $2, $3, now())
		 ON CONFLICT (token_hash) DO NOTHING`, authtoken.Hash(s.orgID+"|"+assertionID), s.orgID, expiresAt)
	if err != nil {
		return fmt.Errorf("sso: record assertion: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return saml.ErrAssertionReplayed
	}
	return nil
}

func (h *Handler) samlProvider(ctx context.Context, o ssoOrg) (*saml.ServiceProvider, error) {
	metadataURL, err := url.Parse(h.ssoURL(o.Slug, "metadata"))
	if err != nil {
		return nil, fmt.Errorf("sso: metadata url: %w", err)
	}
	acs, err := url.Parse(h.ssoURL(o.Slug, "acs"))
	if err != nil {
		return nil, fmt.Errorf("sso: acs url: %w", err)
	}
	sp := &saml.ServiceProvider{
		EntityID:                metadataURL.String(),
		MetadataURL:             *metadataURL,
		AcsURL:                  *acs,
		HTTPClient:              h.ssoClient(),
		AuthnNameIDFormat:       saml.PersistentNameIDFormat,
		MaxClockSkew:            samlClockSkew,
		RejectUnknownConditions: true,
		RejectSHA1Signatures:    true,
		ReplayCache:             assertionStore{ctx: ctx, pool: h.pool, orgID: o.ID},
	}
	if o.Metadata != "" {
		if sp.IDPMetadata, err = samlsp.ParseMetadata([]byte(o.Metadata)); err != nil {
			return nil, fmt.Errorf("%w: read identity provider metadata: %w", errSSOUnavailable, err)
		}
	}
	return sp, nil
}

func (h *Handler) samlRedirect(o ssoOrg, relay string) (target, requestID string, err error) {
	sp, err := h.samlProvider(context.Background(), o)
	if err != nil {
		return "", "", err
	}
	location := sp.GetSSOBindingLocation(saml.HTTPRedirectBinding)
	if location == "" {
		return "", "", fmt.Errorf("%w: identity provider has no redirect sign-in address", errSSOUnavailable)
	}
	req, err := sp.MakeAuthenticationRequest(location, saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		return "", "", fmt.Errorf("sso: build saml request: %w", err)
	}
	u, err := req.Redirect(relay, sp)
	if err != nil {
		return "", "", fmt.Errorf("sso: encode saml request: %w", err)
	}
	return u.String(), req.ID, nil
}

func (h *Handler) HandleSAMLMetadata(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	sp, err := h.samlProvider(r.Context(), ssoOrg{Slug: slug})
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	out, err := xml.MarshalIndent(sp.Metadata(), "", "  ")
	if err != nil {
		h.failSSO(w, r, slug, fmt.Errorf("sso: encode metadata: %w", err))
		return
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml")
	if _, err := w.Write(out); err != nil {
		slog.WarnContext(r.Context(), "auth: write saml metadata", "error", err)
	}
}

func (h *Handler) HandleSAMLACS(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	o, err := h.loadSSOOrg(r.Context(), slug)
	if err == nil && o.Provider != ssoSAML {
		err = errSSOUnavailable
	}
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	if err := r.ParseForm(); err != nil {
		h.failSSO(w, r, slug, fmt.Errorf("%w: read form: %w", errSSORejected, err))
		return
	}
	st, err := h.takeSSOState(r.Context(), r.PostForm.Get("RelayState"), o.ID)
	if err != nil {
		h.failSSO(w, r, slug, err)
		return
	}
	id, err := h.samlIdentity(r, o, st)
	h.finishSSO(w, r, o, st, id, err)
}

func (h *Handler) samlIdentity(r *http.Request, o ssoOrg, st ssoState) (ssoIdentity, error) {
	sp, err := h.samlProvider(r.Context(), o)
	if err != nil {
		return ssoIdentity{}, err
	}
	assertion, err := sp.ParseResponse(r, []string{st.RequestID})
	if err != nil {
		var invalid *saml.InvalidResponseError
		if errors.As(err, &invalid) {
			err = invalid.PrivateErr
		}
		return ssoIdentity{}, fmt.Errorf("%w: %w", errSSORejected, err)
	}
	if assertion.Subject == nil || assertion.Subject.NameID == nil {
		return ssoIdentity{}, fmt.Errorf("%w: assertion has no subject", errSSORejected)
	}
	attrs := map[string][]string{}
	for _, statement := range assertion.AttributeStatements {
		for _, a := range statement.Attributes {
			for _, v := range a.Values {
				attrs[a.Name] = append(attrs[a.Name], v.Value)
				if a.FriendlyName != "" && a.FriendlyName != a.Name {
					attrs[a.FriendlyName] = append(attrs[a.FriendlyName], v.Value)
				}
			}
		}
	}
	first := func(names ...string) string {
		for _, n := range names {
			if v := attrs[n]; len(v) > 0 && v[0] != "" {
				return v[0]
			}
		}
		return ""
	}
	const ws = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/"
	name := assertion.Subject.NameID
	id := ssoIdentity{UID: name.Value, Roles: attrs[o.RoleClaim], Email: first("email", "mail", "emailAddress", ws+"emailaddress")}
	if id.Email == "" && strings.Contains(name.Value, "@") {
		id.Email = name.Value
	}
	if name.Format == string(saml.TransientNameIDFormat) {
		id.UID = strings.ToLower(id.Email)
	}
	if id.Name = first("displayName", "name", "cn"); id.Name == "" {
		id.Name = strings.TrimSpace(first("givenName", "firstName", ws+"givenname") + " " + first("sn", "lastName", ws+"surname"))
	}
	return id, nil
}

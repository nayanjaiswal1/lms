package orgs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateSSOProvider(t *testing.T) {
	saml, okta := "saml", "okta"
	if err := validateSSOProvider(&saml); err != ErrSSOProviderUnavailable {
		t.Fatalf("saml: err=%v, want ErrSSOProviderUnavailable", err)
	}
	if err := validateSSOProvider(&okta); err != nil {
		t.Fatalf("okta: %v", err)
	}
	if err := validateSSOProvider(nil); err != nil {
		t.Fatalf("nil: %v", err)
	}
}

// SAML must be refused before the change gate, so nothing is stored or queued.
func TestUpdateAuthConfig_RejectsSAML(t *testing.T) {
	h := &Handler{}
	req := httptest.NewRequest(http.MethodPatch, "/auth-config",
		strings.NewReader(`{"sso_enabled":true,"sso_provider":"saml"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.handleUpdateAuthConfig(rec, req)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "sso_provider_unavailable") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

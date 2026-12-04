package mcpconnect

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/config"
)

func TestRequireMCPAuthChallengeHasResourceMetadata(t *testing.T) {
	rt := &Router{cfg: &config.Config{MCPPublicURL: "https://sadhaklab.in"}}
	rec := httptest.NewRecorder()
	rt.requireMCPAuth(func(http.ResponseWriter, *http.Request) {})(rec, httptest.NewRequest(http.MethodPost, "/mcp", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := rec.Header().Get("WWW-Authenticate"); !strings.Contains(got, `resource_metadata="https://sadhaklab.in/.well-known/oauth-protected-resource"`) {
		t.Errorf("WWW-Authenticate = %q, missing resource_metadata", got)
	}
}

func TestGetMCPWithoutTokenIsChallenged(t *testing.T) {
	rt := &Router{cfg: &config.Config{MCPPublicURL: "https://sadhaklab.in"}}
	r := chi.NewRouter()
	rt.RegisterPublicRoutes(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))

	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Errorf("GET /mcp = %d %q, want 401 with resource_metadata", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
}

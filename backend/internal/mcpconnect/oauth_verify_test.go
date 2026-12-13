package mcpconnect

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/config"
)

func TestVerifyRejectsBeforeTouchingTheToken(t *testing.T) {
	rt := &Router{cfg: &config.Config{MCPPublicURL: "https://sadhaklab.in"}}
	r := chi.NewRouter()
	rt.RegisterPublicRoutes(r)

	for _, tc := range []struct {
		url  string
		want int
	}{
		{"/oauth/verify?scope=memory:manage", http.StatusUnauthorized}, // no bearer token
		{"/oauth/verify?scope=courses:read", http.StatusBadRequest},    // lms's own scope: use /mcp
		{"/oauth/verify", http.StatusBadRequest},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))
		if rec.Code != tc.want {
			t.Errorf("GET %s = %d, want %d", tc.url, rec.Code, tc.want)
		}
	}
}

func TestMemoryScopeStaysOutOfLmsOwnResource(t *testing.T) {
	if slices.Contains(AllScopes, ScopeMemory) {
		t.Fatal("memory:manage must not be in AllScopes, or every lms connection could ask for notes access")
	}
	if !validScope(ScopeMemory) || ScopeDescriptions[ScopeMemory] == "" {
		t.Fatal("memory:manage must be grantable on the consent screen")
	}
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
)

func TestRequireCSRF(t *testing.T) {
	cfg := &config.Config{CookieSecret: "csrf-test-secret-csrf-test-secret-1"}
	good, err := auth.CreateCSRFToken(cfg)
	if err != nil {
		t.Fatalf("CreateCSRFToken: %v", err)
	}
	other, _ := auth.CreateCSRFToken(cfg)
	h := RequireCSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))

	cases := []struct {
		name           string
		method         string
		cookie, header string
		want           int
	}{
		{"safe method skips the check", http.MethodGet, "", "", http.StatusOK},
		{"missing cookie", http.MethodPost, "", good, http.StatusForbidden},
		{"forged cookie and header", http.MethodPost, "forged.value", "forged.value", http.StatusForbidden},
		{"valid but mismatched pair", http.MethodPost, good, other, http.StatusForbidden},
		{"matching signed pair", http.MethodPost, good, good, http.StatusOK},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/", nil)
		if c.cookie != "" {
			req.AddCookie(&http.Cookie{Name: "csrf_token", Value: c.cookie})
		}
		if c.header != "" {
			req.Header.Set("X-CSRF-Token", c.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

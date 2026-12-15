package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/config"
)

func TestGetOIDCUserKeepsVerifiedFlag(t *testing.T) {
	cases := []struct {
		name, body string
		status     int
		verified   bool
		wantErr    bool
	}{
		{"verified", `{"sub":"li-1","email":"a@b.test","email_verified":true,"name":"A"}`, 200, true, false},
		{"unverified", `{"sub":"li-2","email":"a@b.test","email_verified":false}`, 200, false, false},
		{"no sub", `{"email":"a@b.test","email_verified":true}`, 200, false, true},
		{"provider error", `{"error":"invalid_token"}`, 401, false, true},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		u, err := getOIDCUser(context.Background(), srv.Client(), "linkedin", srv.URL)
		srv.Close()
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", tc.name, err, tc.wantErr)
			continue
		}
		if err == nil && u.EmailVerified != tc.verified {
			t.Errorf("%s: EmailVerified=%v, want %v", tc.name, u.EmailVerified, tc.verified)
		}
	}
}

func TestLinkedInCallbackRejectsForgedState(t *testing.T) {
	h := &Handler{cfg: &config.Config{FrontendURL: "https://app.test", LinkedInClientID: "id"}}
	req := httptest.NewRequest(http.MethodGet, "/api/auth/linkedin/callback?state=forged&code=c", nil)
	req.AddCookie(&http.Cookie{Name: oauthStateCookie("linkedin"), Value: "real"})
	rec := httptest.NewRecorder()
	h.HandleOAuthCallback("linkedin")(rec, req)
	if loc := rec.Header().Get("Location"); !strings.HasSuffix(loc, "/login?error=state_mismatch") {
		t.Fatalf("Location=%q, want a state_mismatch redirect", loc)
	}
}

func TestOAuthRedirectRefusesUnconfiguredProvider(t *testing.T) {
	h := &Handler{cfg: &config.Config{}}
	rec := httptest.NewRecorder()
	h.HandleOAuthRedirect("linkedin")(rec, httptest.NewRequest(http.MethodGet, "/api/auth/linkedin", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404", rec.Code)
	}
}

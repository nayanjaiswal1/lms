package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
)

// TestMaintenance: with the switch on, writes get a 503 carrying the staff
// message, reads and the exempt paths pass, and platform staff may still write;
// with it off nothing is blocked.
func TestMaintenance(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	cfg := &config.Config{JWTSecret: "maintenance-test-secret-maintenance-test-secret", AccessTokenTTL: time.Hour}
	mw := Maintenance(cfg, session.NewCache(testredis.New(t), pool), pool)
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))

	seed := func(name, role string) (id string, version int) {
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, platform_role) VALUES ($1, $3, $2) RETURNING id, session_version`,
			name+"@"+testdomain.Domain, role, name).Scan(&id, &version); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id, version
	}
	staff, staffV := seed("maint-staff", "platform_admin")
	learner, learnerV := seed("maint-learner", "user")

	send := func(method, path, userID string, version int) (int, string) {
		req := httptest.NewRequest(method, path, nil)
		if userID != "" {
			tok, err := auth.CreateAccessToken(cfg, auth.Claims{UserID: userID, SessionVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(&http.Cookie{Name: "access_token", Value: tok})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	if code, _ := send(http.MethodPost, "/api/courses", learner, learnerV); code != http.StatusOK {
		t.Fatalf("switch off: write blocked (%d)", code)
	}

	if _, err := platformsettings.SetMaintenance(ctx, pool, platformsettings.Maintenance{Enabled: true, Message: "Back at 6pm."}, staff); err != nil {
		t.Fatal(err)
	}
	if code, body := send(http.MethodPost, "/api/courses", learner, learnerV); code != http.StatusServiceUnavailable || !strings.Contains(body, "Back at 6pm.") {
		t.Errorf("learner write: %d %s, want 503 with the message", code, body)
	}
	if code, _ := send(http.MethodDelete, "/api/courses/1", "", 0); code != http.StatusServiceUnavailable {
		t.Errorf("anonymous write: %d, want 503", code)
	}
	if code, _ := send(http.MethodGet, "/api/courses", learner, learnerV); code != http.StatusOK {
		t.Errorf("learner read: %d, want 200", code)
	}
	for _, p := range []string{"/api/auth/login", "/api/client-errors", "/api/payments/webhooks/razorpay"} {
		if code, _ := send(http.MethodPost, p, "", 0); code != http.StatusOK {
			t.Errorf("POST %s: %d, want 200 (exempt)", p, code)
		}
	}
	// Only signing in is exempt under /api/auth: account changes pause like any write.
	if code, _ := send(http.MethodPost, "/api/auth/register", "", 0); code != http.StatusServiceUnavailable {
		t.Errorf("POST /api/auth/register: %d, want 503", code)
	}
	if code, _ := send(http.MethodPost, "/api/courses", staff, staffV); code != http.StatusOK {
		t.Errorf("staff write: %d, want 200", code)
	}

	if _, err := platformsettings.SetMaintenance(ctx, pool, platformsettings.Maintenance{Enabled: false}, staff); err != nil {
		t.Fatal(err)
	}
	if code, _ := send(http.MethodPost, "/api/courses", learner, learnerV); code != http.StatusOK {
		t.Errorf("switch turned off: write still blocked (%d)", code)
	}
}
